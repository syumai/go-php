package p30

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p24"
	"math"
	"unsafe"
)

func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aZ, c, a0, d, a1, R, a2, S, a3, A, a4, a5, T, U, a6 int32
	var a7, V, W, X, Y, a8, a9, Z, aa, ba, ab, bb, ac, bc, B, bd int32
	var ad, ae, C, be, af, ag, ah, ai, bf, aj, bg, ak, bh, q, bi, al int32
	var am, an, bj, bk, ao, ap, aq, ar, bl, bm, D, bn, as, at, bo, r int32
	var e, k, au, l, bp, g, bq, br, bs, bt, av, bu, bv, bw, aw, h int32
	var bx, by, bz, bA, ax, bB, ay, bC, az, aA, s, bD, bE, E, aB, bF int32
	var bG, F, G, bH, aC, H, aD, t, u, bI, aE, bJ, bK, aF, I, aG int32
	var J, aH, K, aI, bL, bM, bN, bO, bP, bQ, aJ, bR, aK, aL, bS, bT int32
	var v, i, aM, bU, bV, L, N, bW, aN, O, aO, w, x, bX, aP, bY int32
	var bZ, aQ, P, aR, Q, aS, y, b0, b1, b2, b3, b4, j, z, n, aT int32
	var b5, aU, o, aV, b6, aW, b7, b8, p, aX, b9, aY, ca, cb int32
	_, _ = bF, bU
	f = 0
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if a1 == 4 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if Z == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if 0 <= ba {
		goto g
	}
	ab = 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bb != ab {
		goto x
	}
	B = l0 + 48
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bd == 6 {
		goto y
	}
	ae = 1
	m.StepsLeft = b - 1
	C = Fn689(m, B, ae)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C != 0 {
		r = C
		goto e
	}
	af = 9
	ag = B
	ah = ae
	ai = 4
z:
	m.StepsLeft = b - 1
	Fn672(m, af, ah, 0, ai, ag)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	au = c + 4
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = m.G0
	g = bp - 32
	m.G0 = g
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq != 2 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if br&16 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bs = Fn714(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		j = -1
		goto c
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if av == 0 {
		goto l
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 2 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+av)))
	aw = bw + 12
A:
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	if h != 0 {
		goto B
	}
C:
	if l2 != 0 {
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bL == 4 {
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	m.StepsLeft = b - 1
	Fn4474(m, 8623553, g+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = -1
c:
	m.G0 = g + 32
	if j != -1 {
		goto F
	}
	if k == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aX&64 != 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto b
	}
	if aX&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
e:
	e = r
	k = 0
	goto h
w:
	R = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != R {
		goto H
	}
	A = l0 + 48
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a4 == 4 {
		goto I
	}
	T = 1
	U = 0
	m.StepsLeft = b - 1
	a6 = Fn696(m, A, c+8, T)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		e = U
		k = U
		goto h
	}
	V = A
	W = 9
	X = T
J:
	Y = 0
	m.StepsLeft = b - 1
	Fn672(m, W, X, Y, Y, V)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
H:
	S = 1
	m.StepsLeft = b - 1
	Fn671(m, S, S)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 == 0 {
		V = f
		W = R
		X = f
		goto J
	}
a:
	m.StepsLeft = b
	return
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	r = 0
	goto e
g:
	aj = 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bg != aj {
		goto K
	}
	q = l0 + 48
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bi - 4 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
	an = 1
	m.StepsLeft = b - 1
	bj = Fn703(m, q, c+12, c+8, an)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto N
	}
	ao = 9
	ap = q
	aq = an
	ar = 28
O:
	m.StepsLeft = b - 1
	Fn672(m, ao, aq, 0, ar, ap)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
x:
	ac = 1
	m.StepsLeft = b - 1
	Fn671(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = ab
	ag = f
	ah = f
	ai = 0
	goto z
y:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	r = ad
	goto e
m:
	m.StepsLeft = b - 1
	at = Fn4665(m, as)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	e = at
	k = 1
	goto h
n:
	if D != 0 {
		r = D
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = bn
	goto m
N:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = bm
	goto n
K:
	ak = 1
	m.StepsLeft = b - 1
	Fn671(m, ak, ak)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ao = aj
	ap = f
	aq = f
	ar = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	as = am
	goto m
M:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	D = al
	goto n
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bQ&1 == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if aJ == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, uint32(bR+aJ)))
	if aK != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	bS = Fn711(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	v = bS
p:
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aM == 0 {
		goto S
	}
	L = aM
T:
	N = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(N+(bW|L)<<2)))
	if aN == -1 {
		goto q
	}
	O = aN + N
	aO = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aO == i {
		Q = O
		goto r
	}
	w = O
	x = aO
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bX != L) != 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aP != bY {
		goto s
	}
	m.StepsLeft = b - 1
	bZ = Fn10583(m, x+16, i+16, aP)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		Q = w
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aQ == -1 {
		goto q
	}
	P = aQ + N
	aR = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aR != i {
		w = P
		x = aR
		goto U
	}
	Q = P
r:
	aS = Q
V:
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if b0 == 11 {
		goto W
	}
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	j = 0
	goto c
l:
	aw = d + 312
	goto A
B:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if bx == 4 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB == 0 {
		goto Z
	}
	F = aB
aa:
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(G+(bH|F)<<2)))
	if aC == -1 {
		goto t
	}
	H = aC + G
	aD = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aD == e {
		J = H
		goto u
	}
	t = H
	u = aD
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(bI != F) != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aE != bJ {
		goto v
	}
	m.StepsLeft = b - 1
	bK = Fn10583(m, u+16, e+16, aE)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		J = t
		goto u
	}
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aF == -1 {
		goto t
	}
	I = aF + G
	aG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aG != e {
		t = I
		u = aG
		goto ab
	}
	J = I
u:
	aH = J
ac:
	K = aH
ad:
	if K != 0 {
		goto P
	}
	goto C
Y:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if by&4 != 0 {
		goto ae
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = ay + (bC|l)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == -1 {
		goto i
	}
	s = aA + ay
	bD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == bD {
		goto ag
	}
ah:
	az = s + 12
	goto af
ai:
	K = E
	goto ad
j:
	goto ai
i:
	E = 0
	goto j
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bz) <= uint32(l) {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = bA + l<<4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bB != 0 {
		E = ax
		goto j
	}
	goto i
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bE == 0 {
		E = s
		goto j
	}
	goto ah
Z:
	m.StepsLeft = b - 1
	bF = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = bG
	goto aa
t:
	aH = 0
	goto ac
D:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = aI
	j = aI
	goto c
E:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	m.StepsLeft = b - 1
	Fn4474(m, 8623508, g)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	j = -1
	goto c
o:
	v = d + 132
	goto p
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL != 0 {
		v = aL
		goto p
	}
	goto R
S:
	m.StepsLeft = b - 1
	bU = Fn4485(m, i)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = bV
	goto T
q:
	aS = 0
	goto V
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	m.StepsLeft = b - 1
	b2 = Fn3201(m, y, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == -1 {
		j = -1
		goto c
	}
	goto X
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
aj:
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto d
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == 0 {
		goto ak
	}
	if k == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aV&64 != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto f
	}
	if aV&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
ak:
	if k == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aT&64 != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto d
	}
	if aT&128 == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
	goto d
al:
	m.StepsLeft = b - 1
	Fn10608(m, o)
	a = m.M
	b = m.StepsLeft
	goto f
G:
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aD, g, F, G, aE, s, aF, aG, H, I, aH, l, t, u, aI int32
	var aJ, J, K, L, aK, N, aL, aM, O, P, Q, R, S, T, U, aN int32
	var aO, V, aP, aQ, n, aR, W, aS, X, aT, aU, e, c, aV, aW, aX int32
	var aY, aZ, j, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, a9, ba, Y int32
	var bb, v, Z, aa, w, ab, ac, bc, ad, ae, bd, be, bf, bg, bh, k int32
	var x, o, af, p, y, h, ag, ah, ai, z, aj, ak, A, bi, bj, al int32
	var bk, bl, am, B, bm, bn, bo, bp, bq, an, ao, br, bs, ap, bt, aq int32
	var bu, bv, bw, bx, by, bz, d, ar, bA, bB, as, bC, bD int32
	var bE, bF, at, bG, f, C, au, bH, bI, q, bJ, bK, bL, av, aw, ax int64
	var bM, ay, az, bN, bO, bP, bQ, bR, bS, bT, bU, D, bV, bW, bX, aA int64
	var bY, bZ, E, b0, b1, aB, b2, b3, b4, b5, aC, b6 int64
	_ = bd
	r = 0
	aD = m.G0
	g = aD - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto l
	}
	s = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF == 6 {
		goto m
	}
	H = 1
	m.StepsLeft = b - 1
	I = Fn689(m, s, H)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if I != 0 {
		l = I
		goto d
	}
	O = H
	P = s
	Q = 4
n:
	R = 9
	S = O
	T = P
	U = Q
o:
	m.StepsLeft = b - 1
	Fn672(m, R, S, 0, U, T)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	aU = m.G0
	e = aU - 32
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn972(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	m.StepsLeft = b - 1
	Fn954(m, c, base.I64_extend_i32_s(X))
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aZ - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	bg = Fn948(m, bG, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	k = bg
f:
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	x = e + 24
	o = e + 16
	af = 0
	if f&3 != 0 {
		p = af
		goto g
	}
	bH = base.I64_rem_s(f, int64(100))
	if bH != 0 {
		p = 1
		goto g
	}
	bI = base.I64_rem_s(f, int64(400))
	p = base.B2i32(bI == 0)
g:
	q = f - 1
	if q&3 != 0 {
		y = af
		goto h
	}
	bJ = base.I64_rem_s(q, int64(100))
	if bJ != 0 {
		y = 1
		goto h
	}
	bK = base.I64_rem_s(q, int64(400))
	y = base.B2i32(bK == 0)
h:
	m.StepsLeft = b - 1
	bL = Fn960(m, f, C, au)
	a = m.M
	b = m.StepsLeft
	av = 1
	m.StepsLeft = b - 1
	aw = Fn957(m, f, av, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn957(m, f, C, au)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto r
	}
	h = base.I32_wrap_i64(aw)
s:
	ag = 1
	if p != 0 {
		goto t
	}
	ah = ag
u:
	if C <= 2 {
		goto v
	}
	ai = ah
w:
	z = base.I32_wrap_i64(bL) + ai
	if base.B2i32(h < 5)|base.B2i32(8-h < z) == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = f
i:
	bM = *(*int64)(unsafe.Add(a, uint32(o)))
	if f == bM {
		goto y
	}
z:
	switch aT - 66 {
	case 0:
		goto A
	default:
		ar = 0
	case 5, 6:
		goto B
	case 7:
		goto C
	case 10:
		goto D
	case 12:
		goto E
	case 19:
		goto F
	case 21:
		goto G
	case 23:
		goto H
	case 24:
		goto I
	case 34, 40:
		goto J
	case 37, 38:
		goto K
	case 39:
		goto L
	case 43, 44:
		goto M
	case 45:
		goto N
	case 49:
		goto O
	case 50:
		goto P
	case 53:
		goto Q
	case 55:
		goto R
	case 56:
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn981(m, k)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	m.G0 = e + 32
	if ar == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	goto c
j:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = aS
	goto e
V:
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	m.StepsLeft = b - 1
	aR = Fn10417(m, n)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto W
	}
	bF = *(*int64)(unsafe.Add(a, uint32(n)))
	at = bF
X:
	m.G0 = n + 16
	W = base.I32_wrap_i64(at)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	X = W
	goto e
k:
	V = 0
	m.StepsLeft = b - 1
	Fn10345(m, V, 2, 8476817, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aO == 1 {
		goto j
	}
	goto k
l:
	G = 1
	m.StepsLeft = b - 1
	Fn671(m, G, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		R = G
		S = r
		T = r
		U = 0
		goto o
	}
b:
	m.StepsLeft = b
	return
d:
	t = 1
	if F != t {
		goto Z
	}
	L = t
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aK != 1 {
		goto k
	}
	if L != 0 {
		goto V
	}
	goto j
m:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	l = aG
	goto d
ab:
	N = 2
	m.StepsLeft = b - 1
	aL = Fn696(m, u, g+12, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto Y
	}
	O = N
	P = u
	Q = 1
	goto n
Z:
	u = l0 - -64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aI - 1 {
	case 0:
		J = t
		K = 0
	default:
		goto ab
	case 3:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	L = J
	goto aa
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	J = 0
	K = aJ
	goto ad
W:
	m.StepsLeft = b - 1
	bE = Fn10421(m, 0)
	a = m.M
	b = m.StepsLeft
	at = bE
	goto X
p:
	m.StepsLeft = b - 1
	i = Fn980(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = a8 + a9*3600
	ba = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ba
	m.StepsLeft = b - 1
	Y = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v < 0 {
		goto ae
	}
	Z = 43
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = 3600
	w = base.I32_div_s(v, aa)
	ab = 31
	ac = w >> (uint(ab) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w ^ ac - ac
	bc = base.I32_div_s(base.I32_extend16_s(v-w*aa), int32(60))
	ad = base.I32_extend16_s(bc)
	ae = ad >> (uint(ab) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad ^ ae - ae
	m.StepsLeft = b - 1
	bd = Fn880(m, Y, 9, 8602774, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	k = i
	goto f
q:
	m.StepsLeft = b - 1
	j = Fn980(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = a1 + a2*3600
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	a5 = Fn4987(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	k = j
	goto f
ae:
	Z = 45
	goto af
r:
	h = 7
	goto s
t:
	ah = 2
	goto u
v:
	ai = ag
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(o))) = q
	aj = 0
	if base.B2i32(y&base.B2i32(h == 6) == aj)&base.B2i32(h != 5) != aj {
		*(*int64)(unsafe.Add(a, uint32(x))) = 52
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 53
	goto i
y:
	if p != 0 {
		goto ag
	}
	ak = 365
ah:
	if ax == 0 {
		goto ai
	}
	A = base.I32_wrap_i64(ax)
aj:
	if ak-z < 4-A {
		goto ak
	}
	bi = base.I32_div_s(h+z-A+6, int32(7))
	az = base.I64_extend_i32_s(bi) - base.I64_extend_i32_u(base.B2i32(4 < h))
al:
	*(*int64)(unsafe.Add(a, uint32(x))) = az
	goto z
ag:
	ak = 367
	goto ah
ai:
	A = 7
	goto aj
ak:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = f + ay
	az = ay
	goto al
a:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	ar = 1
	goto T
am:
	d = 0
	goto a
F:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+176))
	d = bz
	goto a
I:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	d = by
	goto a
C:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = bx
	goto a
O:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = bw
	goto a
L:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = bv
	goto a
B:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = bu
	goto a
K:
	ap = 12
	aC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bt = base.I32_rem_s(base.I32_wrap_i64(aC), ap)
	b6 = base.I64_rem_s(aC, int64(12))
	if b6 == 0 {
		goto an
	}
	aq = bt
ao:
	d = aq
	goto a
A:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+176))
	an = base.I32_rem_s(bq, int32(86400))
	if an < -3600 {
		goto ap
	}
	ao = 36000
aq:
	br = base.I32_div_s(ao+an*10, int32(864))
	bs = base.I32_rem_s(base.I32_extend16_s(br), int32(1000))
	d = bs
	goto a
N:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = bp
	goto a
H:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	d = bo
	goto a
R:
	b4 = *(*int64)(unsafe.Add(a, uint32(c)))
	b5 = base.I64_rem_s(b4, int64(100))
	d = base.I32_wrap_i64(b5)
	goto a
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&3 != 0 {
		goto am
	}
	bm = base.I32_rem_s(B, int32(100))
	if bm != 0 {
		d = 1
		goto a
	}
	bn = base.I32_rem_s(B, int32(400))
	d = base.B2i32(bn == 0)
	goto a
P:
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if E&3 == 0 {
		goto ar
	}
as:
	am = 9192704
at:
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(am+base.I32_wrap_i64(b0)<<2))))
	d = base.I32_wrap_i64(b3)
	goto a
M:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = bl
	goto a
G:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = bk
	goto a
S:
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D&3 == 0 {
		goto au
	}
av:
	al = 9192576
aw:
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(al+base.I32_wrap_i64(bV)<<2))))
	d = base.I32_wrap_i64(bW + bZ - 1)
	goto a
Q:
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bU = Fn958(m, bR, bS, bT, 0)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(bU)
	goto a
E:
	bN = *(*int64)(unsafe.Add(a, uint32(c)))
	bO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bQ = Fn958(m, bN, bO, bP, 1)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(bQ)
	goto a
J:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = bj
	goto a
au:
	bX = base.I64_rem_s(D, int64(400))
	aA = 0
	bY = base.I64_rem_s(D, int64(100))
	if base.B2i32(bX == aA)|base.B2i32(bY != aA) != 0 {
		al = 9192512
		goto aw
	}
	goto av
ar:
	b1 = base.I64_rem_s(E, int64(400))
	aB = 0
	b2 = base.I64_rem_s(E, int64(100))
	if base.B2i32(b1 == aB)|base.B2i32(b2 != aB) != 0 {
		am = 9192640
		goto at
	}
	goto as
ap:
	ao = 900000
	goto aq
an:
	aq = ap
	goto ao
U:
	as = 0
	m.StepsLeft = b - 1
	Fn10345(m, as, 2, 8502365, as)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, e, q, g, aJ, z, aK, aL, V, aM, aN, h, A, aO, aP int32
	var W, aQ, aR, B, X, aS, Y, aT, Z, C, D, aU, aa, aV, r, E int32
	var aW, ab, aX, v, F, aY, ac, aZ, i, j, k, w, x, ad, ae, af int32
	var ag, ah, a0, ai, aj, ak, a1, a2, a3, a4, a5, al, a6, f, a7, a8 int32
	var s, a9, ba, bb, am, an, ao, bc, G, ap, bd, be, bf, bg, bh, aq int32
	var ar, as, at, bi, bj, H, I, J, K, bk int32
	var c, L, bl, au, av, N, bm, aw, t, O, bn, ax, y, P, bo, ay float64
	var l, n, o, az, aA, aB, bp, Q, aC, aD, aE, bq, R, br, bs, S float64
	var aF, bt, u, aG, p float64
	var aH, aI, bu, bv, T, bw, bx int64
	U = 0
	c = float64(0)
	d = m.G0
	e = d + -64
	m.G0 = e
	q = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-7) <= 4294967289 {
		goto o
	}
	z = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 4 {
		goto p
	}
	V = 1
	m.StepsLeft = b - 1
	aM = Fn696(m, z, d+-44, V)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		ad = z
		ae = V
		goto f
	}
q:
	h = 1
	if g == h {
		goto g
	}
	A = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO == 4 {
		goto r
	}
	W = 2
	m.StepsLeft = b - 1
	aQ = Fn696(m, A, d+-48, W)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		ad = A
		ae = W
		goto f
	}
s:
	if uint32(g) < 3 {
		goto g
	}
	B = l0 + 80
	X = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aS - X {
	case 0:
		Z = X
		av = c
		goto h
	default:
	case 4:
		goto t
	}
	Y = 3
	m.StepsLeft = b - 1
	L = Fn699(m, B, Y)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if base.F64_eq(L, L) != 0 {
		au = L
		goto i
	}
	w = B
	x = Y
d:
	H = 21
	I = w
	J = x
	K = 9
j:
	m.StepsLeft = b - 1
	Fn672(m, K, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn671(m, 1, 6)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		H = 0
		I = U
		J = U
		K = q
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	if ai != 0 {
		goto u
	}
	R = aD
v:
	if aj == 0 {
		S = aC
		goto l
	}
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn322(m, 8518346, 19)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = bs
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if 3 <= uint32(a4) {
		goto x
	}
	aH = 9223372036854775807
	aI = 9218868437227405311
	if base.B2i32(uint64(base.I64_reinterpret_f64(Q)&aH) <= uint64(aI))&base.B2i32(uint64(base.I64_reinterpret_f64(R)&aH) <= uint64(aI)) == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	al = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn972(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = al
	if ak != 0 {
		goto z
	}
	aF = aE
A:
	bw = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	m.StepsLeft = b - 1
	Fn954(m, f, bw)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn1059(m, f, R, Q, base.F64_sub(float64(90), S), 1, d+-8, d+-16, d+-24, d+-32, d+-40)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn973(m, f)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bf != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	as = d + -8
E:
	bt = *(*float64)(unsafe.Add(a, uint32(as)))
	u = base.F64_add(aF, bt)
	if base.F64_gt(u, float64(24))|base.F64_lt(u, float64(0)) != 0 {
		goto F
	}
	p = u
G:
	if base.F64_le(p, float64(24))&base.F64_ge(p, float64(0)) == 0 {
		goto H
	}
	switch aq - 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto b
	}
m:
	m.StepsLeft = b - 1
	bp = Fn322(m, 8561939, 21)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = af
	aj = ag
	ak = ah
	Q = bp
	aC = az
	aD = aA
	aE = aB
	goto k
g:
	af = q
	ag = 1
	ah = h
	az = c
	aA = c
	aB = c
	goto m
f:
	H = 0
	I = ad
	J = ae
	K = 9
	goto j
p:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	goto q
r:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aP
	goto s
h:
	if g == 3 {
		goto K
	}
	C = l0 + 96
	D = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aU - D {
	case 0:
		r = q
		t = c
		goto L
	default:
	case 4:
		goto M
	}
	aa = 4
	m.StepsLeft = b - 1
	N = Fn699(m, C, aa)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if base.F64_ne(N, N) != 0 {
		w = C
		x = aa
		goto d
	}
	aw = N
N:
	r = 0
	t = aw
L:
	if uint32(g) < 5 {
		i = r
		j = D
		k = h
		l = c
		n = t
		o = c
		goto c
	}
	E = l0 + 112
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aW - 1 {
	case 0:
		v = D
		y = c
		goto O
	default:
	case 4:
		goto P
	}
	ab = 5
	m.StepsLeft = b - 1
	O = Fn699(m, E, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if base.F64_ne(O, O) != 0 {
		w = E
		x = ab
		goto d
	}
	ax = O
Q:
	v = 0
	y = ax
O:
	if g != 6 {
		i = r
		j = v
		k = h
		l = y
		n = t
		o = c
		goto c
	}
	F = l0 + 128
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aY - 1 {
	case 0:
		i = r
		j = v
		k = h
		l = y
		n = t
		o = c
		goto c
	default:
	case 4:
		goto R
	}
	ac = 6
	m.StepsLeft = b - 1
	P = Fn699(m, F, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if base.F64_ne(P, P) != 0 {
		w = F
		x = ac
		goto d
	}
	ay = P
S:
	i = r
	j = v
	k = 0
	l = y
	n = t
	o = ay
c:
	if Z == 0 {
		ai = i
		aj = j
		ak = k
		Q = av
		aC = l
		aD = n
		aE = o
		goto k
	}
	af = i
	ag = j
	ah = k
	az = l
	aA = n
	aB = o
	goto m
i:
	Z = 0
	av = au
	goto h
t:
	bl = *(*float64)(unsafe.Add(a, uint32(B)))
	au = bl
	goto i
K:
	i = q
	j = 1
	k = h
	l = c
	n = c
	o = c
	goto c
M:
	bm = *(*float64)(unsafe.Add(a, uint32(C)))
	aw = bm
	goto N
P:
	bn = *(*float64)(unsafe.Add(a, uint32(E)))
	ax = bn
	goto Q
R:
	bo = *(*float64)(unsafe.Add(a, uint32(F)))
	ay = bo
	goto S
u:
	m.StepsLeft = b - 1
	bq = Fn322(m, 8561961, 22)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = bq
	goto v
w:
	m.StepsLeft = b - 1
	br = Fn322(m, 8518327, 18)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	S = br
	goto l
x:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8643547, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+216))
	switch a9 - 1 {
	case 0, 1:
		goto T
	case 2:
		goto U
	default:
		T = 0
	}
n:
	m.G0 = s + 16
	aF = base.F64_div(base.F64_convert_i64_s(T), float64(3600))
	goto A
U:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = am
	bu = *(*int64)(unsafe.Add(a, uint32(f)+176))
	an = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ao = s + 12
	bc = m.G0
	G = bc - 16
	m.G0 = G
	if an == am {
		goto e
	}
	m.StepsLeft = b - 1
	ap = Fn947(m, an, bu, G+8)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto e
	}
	if ao != 0 {
		goto V
	}
e:
	m.G0 = G + 16
	bv = int64(*(*int32)(unsafe.Add(a, uint32(s)+12)))
	T = bv
	goto n
T:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+68))
	T = base.I64_extend_i32_s(ba + bb*3600)
	goto n
V:
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if l2 != 0 {
		goto W
	}
	ar = d + -24
X:
	bx = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bx)
	goto b
W:
	ar = d + -32
	goto X
D:
	as = d + -16
	goto E
F:
	aG = float64(24)
	p = base.F64_sub(u, base.F64_mul(base.F64_floor(base.F64_div(u, aG)), aG))
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = p
	goto b
I:
	at = base.I32_trunc_sat_f64_s(p)
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(p, base.F64_convert_i32_s(at)), float64(60)))
	m.StepsLeft = b - 1
	bi = Fn4447(m, 0, 8602881, e)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	goto b
}
func Fn1235(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, c, aC, C, aD, n, aE, aF, D, aG, aH, o, aI, E, aJ int32
	var p, aK, F, aL, G, H, I, J, K, L, N, O, P, aM, aN, aO int32
	var Q, aP, e, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, f int32
	var R, S, T, a1, U, V, W, a2, l, X, Y, Z, a3, a4, a5, a6 int32
	var a7, a8, a9, g, aa, ab, ac, ba, ad, ae, af, bb, bc, bd, be, bf int32
	var bg, bh, h, ag, ah, ai, bi, aj, ak, al, bj, bk, bl, bm, bn, bo int32
	var bp, i, am, an, ao, bq, ap, aq, ar, br, bs, bt int32
	var bu, q, j, bv, r, k float64
	var bw, s, bx, as, t, by, at, u, bz, au, v, bA, av, w, bB, aw int64
	var x, bC, ax, y, bD, ay, z, bE, az, A, bF, aA int64
	B = 0
	aB = m.G0
	c = aB - 48
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC != 3 {
		goto i
	}
	n = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 4 {
		goto j
	}
	D = 1
	m.StepsLeft = b - 1
	aG = Fn696(m, n, c+44, D)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto c
	}
	I = n
	J = D
	K = 0
k:
	L = K
	N = I
	O = J
	P = 9
l:
	m.StepsLeft = b - 1
	Fn672(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto m
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(k)&9223372036854775807) {
		goto n
	}
	m.StepsLeft = b - 1
	Q = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn972(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = Q
	bw = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	m.StepsLeft = b - 1
	Fn954(m, e, bw)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn972(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	m.StepsLeft = b - 1
	aV = Fn1059(m, e, k, j, float64(-0.5833333333333334), 1, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	switch aV + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = s
	f = c + 12
	if uint64(s-2147483648) <= 18446744069414584319 {
		goto q
	}
	if f != 0 {
		goto r
	}
	as = s
s:
	S = base.I32_wrap_i64(as)
t:
	T = S
u:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8542438, 7, T)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = t
	if uint64(t-2147483648) <= 18446744069414584319 {
		goto v
	}
	if f != 0 {
		goto w
	}
	at = t
x:
	V = base.I32_wrap_i64(at)
y:
	W = V
z:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8421958, 6, W)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = u
	l = c + 12
	if uint64(u-2147483648) <= 18446744069414584319 {
		goto A
	}
	if l != 0 {
		goto B
	}
	au = u
C:
	Y = base.I32_wrap_i64(au)
D:
	Z = Y
E:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8419988, 7, Z)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn1059(m, e, k, j, float64(-6), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 + 1 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = v
	g = c + 12
	if uint64(v-2147483648) <= 18446744069414584319 {
		goto H
	}
	if g != 0 {
		goto I
	}
	av = v
J:
	ab = base.I32_wrap_i64(av)
K:
	ac = ab
L:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8496117, 20, ac)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = w
	if uint64(w-2147483648) <= 18446744069414584319 {
		goto M
	}
	if g != 0 {
		goto N
	}
	aw = w
O:
	ae = base.I32_wrap_i64(aw)
P:
	af = ae
Q:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8574312, 18, af)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	bc = Fn1059(m, e, k, j, float64(-12), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	switch bc + 1 {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = x
	h = c + 12
	if uint64(x-2147483648) <= 18446744069414584319 {
		goto T
	}
	if h != 0 {
		goto U
	}
	ax = x
V:
	ah = base.I32_wrap_i64(ax)
W:
	ai = ah
X:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8496138, 23, ai)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = y
	if uint64(y-2147483648) <= 18446744069414584319 {
		goto Y
	}
	if h != 0 {
		goto Z
	}
	ay = y
aa:
	ak = base.I32_wrap_i64(ay)
ab:
	al = ak
ac:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8574331, 21, al)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	bk = Fn1059(m, e, k, j, float64(-18), 0, c, c, c+32, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch bk + 1 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = z
	i = c + 12
	if uint64(z-2147483648) <= 18446744069414584319 {
		goto af
	}
	if i != 0 {
		goto ag
	}
	az = z
ah:
	an = base.I32_wrap_i64(az)
ai:
	ao = an
aj:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8496162, 27, ao)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = A
	if uint64(A-2147483648) <= 18446744069414584319 {
		goto ak
	}
	if i != 0 {
		goto al
	}
	aA = A
am:
	aq = base.I32_wrap_i64(aA)
an:
	ar = aq
ao:
	m.StepsLeft = b - 1
	Fn721(m, l1, 8574353, 25, ar)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn973(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn973(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
i:
	C = 3
	m.StepsLeft = b - 1
	Fn671(m, C, C)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		L = 0
		N = B
		O = B
		P = 1
		goto l
	}
a:
	m.StepsLeft = b
	return
c:
	o = l0 - -64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 5 {
		goto ap
	}
	E = 2
	m.StepsLeft = b - 1
	q = Fn699(m, o, E)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if base.F64_ne(q, q) != 0 {
		G = o
		H = E
		goto aq
	}
	j = q
ar:
	p = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aK == 5 {
		goto as
	}
	F = 3
	m.StepsLeft = b - 1
	r = Fn699(m, p, F)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if base.F64_eq(r, r) != 0 {
		k = r
		goto d
	}
	G = p
	H = F
aq:
	I = G
	J = H
	K = 20
	goto k
j:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aF
	goto c
ap:
	bu = *(*float64)(unsafe.Add(a, uint32(o)))
	j = bu
	goto ar
as:
	bv = *(*float64)(unsafe.Add(a, uint32(p)))
	k = bv
	goto d
m:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8539651, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8539651, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8542438, 7, 1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8421958, 6, 1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8542438, 7, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8421958, 6, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
q:
	R = 0
	if f == R {
		S = R
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	T = 0
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bx = *(*int64)(unsafe.Add(a, uint32(d)+176))
	as = bx
	goto s
v:
	U = 0
	if f == U {
		V = U
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	W = 0
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	by = *(*int64)(unsafe.Add(a, uint32(d)+176))
	at = by
	goto x
A:
	X = 0
	if l == X {
		Y = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	Z = 0
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bz = *(*int64)(unsafe.Add(a, uint32(d)+176))
	au = bz
	goto C
G:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8496117, 20, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8574312, 18, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
F:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8496117, 20, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8574312, 18, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto f
H:
	aa = 0
	if g == aa {
		ab = aa
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	ac = 0
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bA = *(*int64)(unsafe.Add(a, uint32(d)+176))
	av = bA
	goto J
M:
	ad = 0
	if g == ad {
		ae = ad
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	af = 0
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bB = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aw = bB
	goto O
S:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8496138, 23, 1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8574331, 21, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto g
R:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8496138, 23, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8574331, 21, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto g
T:
	ag = 0
	if h == ag {
		ah = ag
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	ai = 0
	goto X
U:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bC = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ax = bC
	goto V
Y:
	aj = 0
	if h == aj {
		ak = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	al = 0
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	bD = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ay = bD
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8496162, 27, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8574353, 25, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto h
ad:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8496162, 27, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8574353, 25, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto h
af:
	am = 0
	if i == am {
		an = am
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ao = 0
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bE = *(*int64)(unsafe.Add(a, uint32(d)+176))
	az = bE
	goto ah
ak:
	ap = 0
	if i == ap {
		aq = ap
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ar = 0
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bF = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aA = bF
	goto am
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, C, an, ao, ap, aq, l, D, S, ar, as, n, at, au, u, av int32
	var T, o, aw, ax, U, g, ay, az, aA, aB, aC, aD, c, e, h, E int32
	var i, aE, F, aF, aG, G, V, H, I, aH, J, aI, aJ, aK, v, w int32
	var x, W, X, f, aL, p, q, aM, aN, aO, Y, aP, aQ, Z, aa, ab int32
	var ac, ad, j, d, k, K, L, r, aR, y, aS, aT, ae, aU, aV, N int32
	var z, af, O, ag, ah, aW, A, P, ai, aj, aX, Q, aY, ak, s, B int32
	var t, aZ, a0, al, a1, am, a2, a3 int32
	R = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch C {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	o = C << 3
	if 32769 <= uint32(o) {
		goto l
	}
	U = R - (o+15)&-16
	m.G0 = U
	g = U
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if az&64 == 0 {
		goto n
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = g
	e = 0
	h = aC
	E = aD
	i = ay & 512
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto q
	}
	W = C - 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = Fn4992(m, W, X, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i | 22
	aa = W*X + e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	ab = aa + f
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(Z)
	ac = 16
	ad = l0 + ac
	j = c
	d = ab + ac
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j - 8
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K != 0 {
		goto s
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if 0 <= N {
		goto t
	}
	A = 0 - N
	P = d - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 10
	aj = base.I32_div_u_s(A, ai)
	aX = A - aj*ai | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	Q = P - 1
	if 9 < uint32(A) {
		A = aj
		P = Q
		goto u
	}
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aY)
	ak = Q
v:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	s = ak
b:
	if k != g {
		goto w
	}
	if 32769 <= uint32(o) {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	if am == 0 {
		goto z
	}
	if al&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
d:
	m.G0 = R
	m.StepsLeft = b
	return
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = ap
	D = aq
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if S != 6 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if at&64 != 0 {
		u = n
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
	u = n
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	av = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if av&64 != 0 {
		goto C
	}
	T = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = T
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	goto d
E:
	l = ao<<1&8 ^ 24 + l
	D = D - 1
	goto A
B:
	if S == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ar = Fn4671(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		u = ar
		goto h
	}
a:
	m.StepsLeft = b
	return
C:
	T = 6
	goto D
l:
	m.StepsLeft = b - 1
	aw = Fn4978(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = aw
	goto m
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA + 1
	goto o
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch aE {
	case 0:
		v = c
		w = e
		x = i
		goto g
	default:
	case 4:
		goto F
	case 6:
		goto G
	}
	m.StepsLeft = b - 1
	J = Fn4671(m, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	aK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	v = c + 8
	w = e + aJ
	x = i & aK & 512
g:
	c = v
	e = w
	h = h + (aB<<1&8 ^ 24)
	E = E - 1
	i = x
	goto p
H:
	v = c + 8
	w = H
	x = i
	goto g
F:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	H = e + base.B2i32(G <= V)
	I = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto H
	}
	aH = base.I32_div_s(I, int32(10))
	H = H + 1
	I = aH
	goto I
G:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	v = c + 8
	w = e + aF
	x = i & aG & 512
	goto g
r:
	p = c - 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(p+8) {
		goto K
	}
	if uint32(o) < 32769 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
K:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aM == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aN&64 != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	p = p - 8
	goto J
s:
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = d - L
	if L != 0 {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if aR == 0 {
		s = r
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if aS&64 != 0 {
		s = r
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	ae = aT - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	if ae != 0 {
		s = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, y)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	s = r
	goto b
L:
	base.MemoryCopy(m, r, K+16, L)
	goto M
t:
	z = N
	af = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = af - 1
	ag = 10
	ah = base.I32_div_u_s(z, ag)
	aW = z - ah*ag | 48
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aW)
	if 9 < uint32(z) {
		z = ah
		af = O
		goto N
	}
	ak = O
	goto v
w:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s - B
	if B == 1 {
		goto O
	}
	if B == 0 {
		j = k
		d = t
		goto f
	}
	base.MemoryCopy(m, t, ad, B)
	j = k
	d = t
	goto f
O:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aZ)
	j = k
	d = t
	goto f
x:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4646(m, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1828(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, av, d, R, S, aw, h, T, ax, B, ay, az, U, aA, aB, C int32
	var D, E, F, aC, f, V, aD, W, aE, t, X, aF, aG, aH, G, aI int32
	var aJ, H, c, u, Y, aK, aL, aM, Z, aa, v, ab, ac, i, aN, w int32
	var aO, aP, aQ, ad, aR, aS, aT, aU, aV, o, aW, ae, aX, j, aY, af int32
	var aZ, ag, a0, a1, a2, a3, g, a4, a5, a6, a7, a8, ah, ai, aj, a9 int32
	var ak, ba, bb, bc, bd, be, e, I, al, am, bf, an, x, k, y, ao int32
	var bg, bh, p, ap, aq, l, n, J, bi, z, ar, K, bj, bk, q, r int32
	var bl, A, bm, bn, L, N, bo, O, as, P, at, bp, bq, br, bs, bt int32
	var Q, bu, bv, bw, au, bx int32
	var by, bz, bA, bB int64
	_, _, _, _, _ = a0, a2, bo, bq, bs
	s = 0
	av = m.G0
	d = av - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-3) <= 4294967293 {
		goto m
	}
	h = l0 + 48
	T = 9
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax != 7 {
		goto n
	}
	if R == 1 {
		goto f
	}
	B = l0 - -64
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ay == 4 {
		goto o
	}
	U = 2
	m.StepsLeft = b - 1
	aA = Fn696(m, B, d+44, U)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto f
	}
	C = T
	D = B
	E = U
	F = 0
h:
	m.StepsLeft = b - 1
	Fn672(m, C, E, 0, F, D)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(V) <= 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if t == 2 {
		goto q
	}
	switch t&-9 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 4:
		goto t
	case 5:
		goto u
	}
	g = 625
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if a4 == 0 {
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a5&192 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 != 1 {
		goto g
	}
	ah = f
	ai = 1
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	ak = a9<<5 + 32
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if ba&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bd = Fn4978(m, ak)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = bd
x:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(I)+20))
	am = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bf&4 != 0 {
		goto y
	}
	aq = 0
	l = am
	n = aq
	J = aq
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) <= uint32(J) {
		K = n
		goto i
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bi != 0 {
		goto A
	}
	ar = n
B:
	l = l + 24
	n = ar
	J = J + 1
	goto z
m:
	S = 1
	m.StepsLeft = b - 1
	Fn671(m, S, 2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		C = S
		D = s
		E = s
		F = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
n:
	C = T
	D = h
	E = 1
	F = 6
	goto h
o:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = az
	goto f
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if W&65280 == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
	goto c
q:
	X = 0
	m.StepsLeft = b - 1
	Fn4504(m, d, V, X, X)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = aI
	c = aJ
	u = s
	Y = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4563(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
e:
	H = H - 1
	c = ab
	u = aa
	Y = v
	goto C
d:
	if o == 0 {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW != 10 {
		j = c
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aX != 1 {
		j = c
		goto j
	}
	j = ae + 8
j:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aY != 0 {
		goto E
	}
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a2 = Fn4550(m, ag, Z, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto e
H:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aU = Fn4549(m, d, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = aU
	goto d
D:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aK&4 != 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = aM
	aa = u
	v = aL
	ab = c + 24
J:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac == 6 {
		goto H
	}
	if ac == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn4671(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn4549(m, d, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if i == 0 {
		o = w
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aP&64 != 0 {
		o = w
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		o = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = w
	goto d
I:
	Z = u
	aa = u + 1
	v = Y
	ab = c + 16
	goto J
E:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aZ + 1
	goto F
G:
	m.StepsLeft = b - 1
	a0 = Fn4539(m, ag, v, j)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
t:
	g = 623
	goto b
u:
	if t&8 != 0 {
		goto K
	}
	g = 621
	goto b
s:
	if t&8 != 0 {
		goto L
	}
	g = 617
	goto b
r:
	g = 613
	goto b
L:
	g = 615
	goto b
K:
	g = 619
	goto b
g:
	m.StepsLeft = b - 1
	a7 = Fn4533(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = a7
	ai = 0
	goto v
w:
	m.StepsLeft = b - 1
	bb = Fn4928(m, ak)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = bb
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(e+K<<5)+8)) = 0
	m.StepsLeft = b - 1
	Fn68(m, e, K, 32, g, 611)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	if bk != 0 {
		goto k
	}
	q = e + 56
	r = e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q-16))))
	if bl == 0 {
		goto k
	}
	A = q - 24
	m.StepsLeft = b - 1
	bm = m.T0[g].(func(*base.Module, int32, int32) int32)(m, r, A)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto N
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+24))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto O
	}
	O = r
P:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(N) < uint32(L) {
		goto Q
	}
	P = A
R:
	at = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if at == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bs = Fn4559(m, as, at)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Q = O
l:
	q = q + 32
	r = Q
	goto M
y:
	an = 0
	x = am
	k = an
	y = an
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) <= uint32(y) {
		K = k
		goto i
	}
	ao = x + 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bg != 0 {
		goto U
	}
	ap = k
V:
	x = x + 16
	k = ap
	y = y + 1
	goto T
U:
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	by = *(*int64)(unsafe.Add(a, uint32(x)))
	p = e + k<<5
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(p))) = by
	ap = k + 1
	goto V
A:
	z = e + n<<5
	bz = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(z))) = bB
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	ar = n + 1
	goto B
k:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	if bv&128 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
X:
	if ai == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bx + 1
	goto c
N:
	Q = A
	goto l
O:
	O = A
	goto P
Q:
	P = r
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	bq = Fn4562(m, as, bp)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Q = O
	goto l
W:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto X
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, V, k, g, W, s, t, u, X, Y, Z, p, v int32
	var l, aa, w, x, ab, ac, ad, ae, af, y, ag, ah, z, ai, aj, ak int32
	var q, A, B, al, am, C, an, ao, f, d, ap, r, aq, ar, D, n int32
	var E, as, i, at, F, au, av, aw, ax, ay, G, az, H, aA, aB, aC int32
	var aD, I, J, aE, aF, aG, aH, aI, K, aJ, L, aK, aL, aM, aN, aO int32
	var N, O, aP, aQ, aR, aS, aT, P, aU, aV, Q, R, aW, aX, aY, aZ int32
	var a0, a1, a2, S, a3, a4, T, a5, U, a6, a7, a8, a9, ba, h int32
	if l0 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	c = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	switch j + (e ^ -1) {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = a5
d:
	if h != 0 {
		c = h
		goto p
	}
c:
	m.StepsLeft = b
	return 1
f:
	if l2 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U == a6 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, l3, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = f
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	goto t
u:
	if f != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if a2 != 0 {
		goto w
	}
	S = 0
	if base.B2i32(l2 == S)|base.B2i32(e == j) == S {
		goto x
	}
h:
	T = 8615665
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto y
	}
	if f != 0 {
		goto z
	}
	P = 0
	if base.B2i32(l2 == P)|base.B2i32(e == j) == P {
		goto A
	}
B:
	Q = 8615665
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
C:
	if l2 == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == aW {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32))(m, l3, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = f
	goto d
D:
	if d == 0 {
		goto u
	}
	goto e
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if an != 46 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ao != 46 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == 0 {
		goto D
	}
	if d == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap-r != 2 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq != 46 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ar != 46 {
		goto e
	}
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V != 46 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.B2i32(g == 0)|base.B2i32(c != W) != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == t {
		goto E
	}
F:
	if l1 == 0 {
		goto k
	}
	l = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(l) {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 58 {
		l = l + 1
		goto G
	}
	goto b
H:
	y = 0
	if base.B2i32(l2 == y)|base.B2i32(e == j) == y {
		goto I
	}
J:
	if k == 0 {
		goto K
	}
	C = 8615665
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
M:
	if l2 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == ab {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, l3, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = g
	goto d
j:
	if g == 0 {
		goto H
	}
	goto k
E:
	if l0 == 0 {
		goto N
	}
	u = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		p = u
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		p = u
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(Z != 0)
m:
	v = p
O:
	if v == 0 {
		goto b
	}
	goto F
N:
	v = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	goto M
a:
	m.StepsLeft = b
	return 0
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
K:
	if l0 == 0 {
		goto P
	}
	z = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		q = z
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		q = z
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(ak != 0)
n:
	A = q
Q:
	if A != 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
P:
	A = 0
	goto Q
R:
	B = 8615665
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	I = 8615665
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
U:
	if l2 != 0 {
		goto V
	}
	L = c
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32))(m, l3, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = f
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	goto U
T:
	if l2 != 0 {
		goto Y
	}
	H = c
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, H)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
Y:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != au {
		goto ab
	}
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == az {
		goto aa
	}
	H = G
	goto Z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, l3, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto ac
V:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != aE {
		goto ad
	}
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == aJ {
		goto X
	}
	L = K
	goto W
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32))(m, l3, J)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto ae
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = N
	if l2 == N {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l3, O)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto C
A:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 0
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto f
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2349(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.StepsLeft
	b := m.M
	var X, i, n, Y, w, x, Z, y, aa, z, A, aR, ab, aS, B, ac int64
	var C, ad, ae, D, E, af, f, ag, o, ah, ai, aj, ak, al, F, G int64
	var H, am, I, an, ao, ap, aq, J, ar, as, at, p, q, r, au, av int64
	var aw, ax int64
	var aT, d, s, g, K, L, N, aU, t, h, ay, az, aV, aA, j, O int32
	var k, P, Q, aW, R, aX, aB, aC, aD, S, T, aY, U, aZ, a0, u int32
	var aE, a1, aF, aG, a2, aH, aI, V, aJ, aK, c, W, aL, aM, aN, aO int32
	var aP, l, aQ, v int32
	var e float64
	X = 0
	aT = m.G0
	d = aT - 32
	m.G0 = d
	s = l1 + l2
	g = 0
	K = s<<2 + 9408364
	L = s<<3 + 9408392
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = l0 + g
	if uint32(l0+l1) <= uint32(N) {
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aU != 48 {
		t = N
		goto b
	}
	g = g + 1
	K = K - 4
	L = L - 8
	goto e
g:
	h = l1 - g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = t + h
	az = ay - 1
	if uint32(t) < uint32(az) {
		goto i
	}
j:
	if h == 0 {
		e = float64(0)
		goto a
	}
	aA = s - g
	if 309 < aA {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if aA < -323 {
		e = float64(0)
		goto a
	}
	j = t
	i = X
	O = h
	k = g - s
	P = K
	Q = L
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(ay) <= uint32(j))|base.B2i32(1844674407370955160 < uint64(i)) == 0 {
		goto l
	}
	if O != 0 {
		goto m
	}
	n = i
	Y = 0
n:
	aB = 0 - k
	if n == 0 {
		goto o
	}
	w = n
	x = X
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w < 0 {
		y = x
		goto c
	}
	Z = 1
	w = w << (uint(Z) % 64)
	x = x + Z
	goto p
b:
	goto g
f:
	t = l0
	goto b
i:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if aV == 48 {
		h = h - 1
		goto h
	}
	goto j
a:
	m.G0 = d + 32
	m.StepsLeft = a
	return e
l:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	R = 1
	j = j + R
	i = i*10 + base.I64_extend_i32_u(aW-48)&255
	O = O - R
	k = k + R
	P = P - 4
	Q = Q - 8
	goto k
m:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	n = i + base.I64_extend_i32_u(base.B2i32(52 < uint32(aX)))
	Y = 4
	goto n
c:
	if aB < -348 {
		e = float64(0)
		goto a
	}
	aa = y & 4294967295
	z = Y << (uint(aa) % 64)
	A = n << (uint(aa) % 64)
	aC = base.I32_wrap_i64(y)
	aD = 8
	S = d + aD
	T = 0
	*(*int32)(unsafe.Add(b, uint32(S)+12)) = T
	aY = base.I32_div_s(aB+348, aD)
	U = aY << 4
	aZ = int32(*(*int16)(unsafe.Add(b, uint32(U)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(b, uint32(S)+8)) = aZ
	aR = *(*int64)(unsafe.Add(b, uint32(U)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(b, uint32(S))) = aR
	a0 = int32(*(*int16)(unsafe.Add(b, uint32(U)+uint32(_consts[6]))))
	*(*int32)(unsafe.Add(b, uint32(d+28))) = a0
	ab = *(*int64)(unsafe.Add(b, uint32(d)+8))
	u = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if k == T-u {
		goto q
	}
	aE = 0 - (u + k)
	if uint32(aE) <= 7 {
		goto r
	}
	aF = T
	B = 0
s:
	if 19-h < aE {
		goto t
	}
	ac = z
u:
	C = 32
	ad = B * (A & 4294967295)
	ae = 2147483648
	D = B*int64(uint64(A)>>(uint(C)%64)) + int64(uint64(ad)>>(uint(C)%64)) + int64(uint64(ad&ae+ae)>>(uint(C)%64))
	E = ac
	aG = aF - aC - -64
v:
	a2 = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if E == 0 {
		goto w
	}
	af = 9
x:
	f = 32
	ag = int64(uint64(D) >> (uint(f) % 64))
	o = 4294967295
	ah = ab & o
	ai = ag * ah
	aj = int64(uint64(ab) >> (uint(f) % 64))
	ak = D & o
	al = ak * aj
	F = int64(uint64(ai)>>(uint(f)%64)) + ag*aj + int64(uint64(al)>>(uint(f)%64)) + int64(uint64(ai&o+int64(uint64(ak*ah)>>(uint(f)%64))+al&o+2147483648)>>(uint(f)%64))
	if F == 0 {
		goto y
	}
	G = F
	H = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G < 0 {
		I = H
		goto d
	}
	am = 1
	G = G << (uint(am) % 64)
	H = H + am
	goto z
o:
	y = 64
	goto c
q:
	D = A
	E = z
	aG = 0 - aC
	goto v
r:
	aS = *(*int64)(unsafe.Add(b, uint32(Q-u<<3)))
	a1 = *(*int32)(unsafe.Add(b, uint32(P-u<<2)))
	aF = a1
	B = aS
	goto s
t:
	ac = z + 4
	goto u
w:
	af = 8
	goto x
d:
	an = I & 4294967295
	ao = (af + E) << (uint(an) % 64)
	ap = F << (uint(an) % 64)
	aH = aG + a2
	aI = base.I32_wrap_i64(I)
	V = aH - aI
	aJ = V + 1202
	if uint32(aJ) <= uint32(V+128) {
		goto A
	}
	aK = 0
B:
	if -1086 < V - -64 {
		goto C
	}
	c = aK
D:
	if 3 < uint32(c) {
		goto E
	}
	aq = base.I64_extend_i32_u(4 - c)
	J = int64(uint64(ap) >> (uint(aq) % 64))
	ar = ao>>(uint(aq)%64) + 9
	W = 60
F:
	aL = 4
	if uint32(aL) <= uint32(c) {
		goto G
	}
	aM = c
H:
	aN = 4
	if uint32(c) <= uint32(aN) {
		goto I
	}
	aO = c
J:
	aP = 1
	as = base.I64_extend_i32_u(W)
	at = -1
	l = aH + aM + aO - aI - c<<(uint(aP)%32) + 1198
	p = int64(uint64(J)>>(uint(as)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(W-aP))%64)+ar) <= uint64(J&(at<<(uint(as)%64)^at)<<3)))
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(p) {
		goto L
	}
	aQ = l - 1074
	if 971 < aQ {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if aQ < -1074 {
		e = float64(0)
		goto a
	}
	v = l
	q = p
	r = base.I64_extend_i32_u(l+1) << 52
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = q & 4503599627370496
	if base.B2i32(v-1074 < -1073)|base.B2i32(au != 0) == 0 {
		goto N
	}
	av = 0
	if au == av {
		goto O
	}
	aw = r
P:
	if v != 0 {
		goto Q
	}
	ax = aw
R:
	e = base.F64_reinterpret_i64(q&4503599627370495 | ax)
	goto a
y:
	I = 64
	goto d
A:
	aK = aJ
	goto B
C:
	c = 53
	goto D
E:
	J = ap
	ar = ao
	W = 64 - c
	goto F
G:
	aM = aL
	goto H
I:
	aO = aN
	goto J
L:
	l = l + 1
	p = int64(uint64(p) >> 1)
	goto K
N:
	v = v - 1
	q = q << 1
	r = r - 4503599627370496
	goto M
O:
	aw = av
	goto P
Q:
	ax = r
	goto R
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, S, h, T, U, b, g, i, v, j, V, W, X, k, Y, w int32
	var Z, aa, x, e, ab, ac, ad, ae, y, af, ag, z, ah, l, ai, aj int32
	var ak, n, al, am, an, ao, o, ap, A, aq, ar, B, as, at, p, au int32
	var C, av, aw, D, d, q, E, ax, r, s, ay, F, az, aA, G, aB int32
	var H, I, aC, J, K, L, aD, N, aE, aF, f, aG, t, O, aH, u int32
	var aI, aJ, aK, aL, P, Q int32
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = R
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(h) {
		Q = 0
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	b = U
	g = 0
	i = T
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch i {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(D) < uint32(d+2) {
		f = d
		goto b
	}
	if b == 8722 {
		goto l
	}
	q = b
m:
	E = q - 65377
	if uint32(E) <= 62 {
		goto n
	}
	r = q
o:
	m.StepsLeft = c - 1
	s = Fn10694(m, r, -127570, 12481152, 65510, 63785, 12439344, 40865, -16416, 12429232, 8207, -334, 12427344, 939, 167, 13261)
	a = m.M
	c = m.StepsLeft
	if s == 65535 {
		goto e
	}
	if i != 2 {
		goto p
	}
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + I
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 94
	K = base.I32_div_u_s(s&65535, J)
	L = 33
	aD = K + L
	*(*uint8)(unsafe.Add(a, uint32(aC+d))) = uint8(aD)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N + I
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = s - K*J + L
	*(*uint8)(unsafe.Add(a, uint32(N+aE))) = uint8(aF)
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = aL + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	h = P
	goto g
f:
	m.StepsLeft = c
	return Q
q:
	Q = 15
	goto f
c:
	goto q
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = aG - base.I32_extend8_s(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH) < uint32(u+t) {
		goto c
	}
	if u != 0 {
		goto s
	}
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ + aK
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - base.I32_extend8_s(g)
	goto c
k:
	if uint32(b) <= 127 {
		goto u
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(at) < uint32(p+4) {
		f = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = au + p
	if b == 165 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 2118789147
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + 4
	goto a
j:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto w
	}
	x = 0
x:
	if x != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto y
	}
	if b != 8254 {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == al {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = 126
	*(*uint8)(unsafe.Add(a, uint32(am+n))) = uint8(an)
	goto a
i:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto A
	}
	v = 0
B:
	if v != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto C
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(X) < uint32(k+4) {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Y + k
	if b == 165 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 2118789147
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + 4
	goto a
A:
	v = base.B2i32(uint32(b) <= 27)
	goto B
C:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(W+j))) = uint8(b)
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1548363803
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z + 4
	goto a
w:
	x = base.B2i32(uint32(b) <= 27)
	goto x
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(b == 92)|base.B2i32(b == 126) == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ad) < uint32(e+4) {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = ae + e
	af = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ag)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+ah+3))) = uint8(b)
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == ab {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ac+e))) = uint8(b)
	goto a
z:
	if b != 165 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == ai {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = 92
	*(*uint8)(unsafe.Add(a, uint32(aj+l))) = uint8(ak)
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ao) < uint32(o+4) {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = ap + o
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ar)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 4
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+as+3))) = uint8(b)
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1548363803
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av + 4
	goto a
l:
	q = 65293
	goto m
n:
	ax = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[9])))
	r = ax
	goto o
p:
	if uint32(D) < uint32(d+3) {
		f = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = ay + d
	az = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aA)
	G = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + H
	b = r
	g = g + H
	i = G
	goto h
r:
	m.StepsLeft = c
	return 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aI+t, O, u)
	goto t
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, v, w, aq, k, x, ar, y, z, A, B, as, at, au, l, av int32
	var aw, h, n, ax, ay, az, o, p, q, r, i, d, j, g, C, c int32
	var aA, aB, e, D, aC, E, F, aD, G, H, I, aE, aF, aG, J, aH int32
	var K, L, N, O, aI, s, aJ, P, aK, Q, R, S, T, U, V, aL int32
	var W, aM, X, Y, Z, aa, aN, aO, aP, ab, ac, ad, aQ, ae, af, ag int32
	var ah, aR, aS, aT, ai, t, aj, aU, ak, al, am, an, aV, aW, aX, ao int32
	var aY, ap, u int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if v != 0 {
		goto j
	}
k:
	o = f
	p = f
	q = f
	r = 0
g:
	i = r
	d = o
	j = p
	g = v
	C = q
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch i {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
	T = 255
	U = 161
	V = g&T - U
	if base.B2i32(uint32(V) <= 93)&base.B2i32(uint32(U) < uint32((j+1)&T)) == 0 {
		goto m
	}
	ab = V*94 + j&255
	ac = ab - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	if C == 0 {
		ai = 12059712
		goto h
	}
	if uint32(ab) < 7372 {
		ai = 12030864
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aQ) < uint32(ae+af) {
		goto n
	}
	ah = ae << 2
	if ah != 0 {
		goto o
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS + aT
c:
	i = 0
	goto d
f:
	m.StepsLeft = b
	return u
i:
	ap = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	u = ap
	goto f
a:
	m.StepsLeft = b
	return 15
q:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(l) {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aw) <= uint32(av) {
		goto a
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if ay != h {
		goto r
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(az)
	o = f
	p = n
	q = h
	r = 2
	goto g
j:
	w = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aq != w {
		goto q
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == k {
		u = w
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ar) < uint32(y+z) {
		goto s
	}
	B = y << 2
	if B != 0 {
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + au
	goto k
s:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(A)
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, as+z<<2, x, B)
	goto u
r:
	o = n
	p = n
	q = h
	r = 1
	goto g
v:
	m.StepsLeft = b
	return 1
b:
	goto v
l:
	K = 255
	L = g & K
	N = d + 95
	if base.B2i32(L != 142)|base.B2i32(62 < uint32(N&K)) == 0 {
		goto w
	}
	if base.B2i32(L == 143)&base.B2i32(uint32(N&255) <= 93) != 0 {
		goto x
	}
	Q = g
	R = 0
	S = d
y:
	i = 2
	j = S
	g = Q
	C = R
	goto d
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(c) {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(aA) {
		u = 15
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= e {
		goto A
	}
	E = 255
	if base.B2i32(161 < uint32((e+1)&E))|base.B2i32(253 < uint32((e+112)&E)) == 0 {
		goto B
	}
	if uint32(l2) <= uint32(c+1) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = 1
	d = aH
	g = e
	goto d
z:
	m.StepsLeft = b
	return 0
A:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aC+D<<2))) = e
	goto e
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aD) < uint32(G+H) {
		goto D
	}
	I = G << 2
	if I != 0 {
		goto E
	}
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF + aG
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 15
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aE+H<<2, F, I)
	goto F
C:
	J = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	m.StepsLeft = b
	return J
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aI+O<<2))) = d&255 + 65216
	goto c
x:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) <= uint32(s)) {
		P = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = s + P
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		Q = d
		R = P
		S = aK
		goto y
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	goto i
m:
	if 0 <= base.I32_extend8_s(j) {
		goto G
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aM) < uint32(X+Y) {
		goto I
	}
	aa = X << 2
	if aa != 0 {
		goto J
	}
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO + aP
	goto c
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL - 1
	goto H
I:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	goto a
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aN+Y<<2, W, aa)
	goto K
h:
	t = *(*int32)(unsafe.Add(a, uint32(ai+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t == 2097151 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aY+ao<<2))) = t
	goto c
n:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ag)
	goto a
o:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aR+af<<2, ad, ah)
	goto p
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aU) < uint32(ak+al) {
		goto M
	}
	an = ak << 2
	if an != 0 {
		goto N
	}
O:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW + aX
	goto c
M:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(am)
	goto a
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aV+al<<2, aj, an)
	goto O
}
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, q, r, ac, h, s, ad, t, u, v, w, ae, af, ag, ah, x int32
	var ai, aj, ak, y, z, i, j, A, d, al, am, c, B, an, C, ao int32
	var D, ap, E, F, G, aq, ar, as, H, I, f, J, k, l, g, at int32
	var K, au, L, N, O, P, av, aw, ax, e, ay, Q, az, R, S, T int32
	var U, aA, aB, aC, V, aD, n, aE, W, aF, X, Y, Z, aa, aG, aH int32
	var aI, ab, aJ, o int32
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto g
	}
h:
	y = p
	z = 0
i:
	i = z
	j = y
	A = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = A & 255
	if uint32(J) < 160 {
		goto j
	}
	k = 193
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	if uint32(f) < 127 {
		goto l
	}
	l = 65
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	g = base.I32_extend8_s(f)
	if base.B2i32(g < -3)|base.B2i32(192 < uint32((f-127)&255)) == 0 {
		goto n
	}
	e = f - l + (J-k)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	if 11104 <= uint32(e) {
		goto o
	}
	if uint32(e-8836) <= 1879 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if n == 2097151 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ+ab<<2))) = n
c:
	i = 0
	goto f
e:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 15
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ah) {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aj) <= uint32(ai) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = ak
	z = 1
	goto i
g:
	r = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ac != r {
		goto r
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(h)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == h {
		o = r
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ad) < uint32(t+u) {
		goto t
	}
	w = t << 2
	if w != 0 {
		goto u
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + ag
	goto h
t:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(v)
	goto a
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ae+u<<2, s, w)
	goto v
s:
	x = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	o = x
	goto e
w:
	m.StepsLeft = b
	return 1
d:
	goto w
x:
	i = 1
	j = H
	A = c
	goto f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(d) {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(am) <= uint32(al) {
		o = 15
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(c) <= 128 {
		goto z
	}
	if uint32((c+95)&255) <= 62 {
		goto A
	}
	if base.B2i32(c == 224)|base.B2i32(uint32(c) < 160)|base.B2i32(c == 252) == 0 {
		goto B
	}
	H = d + 1
	if uint32(H) < uint32(l2) {
		goto x
	}
	I = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	m.StepsLeft = b
	return I
y:
	m.StepsLeft = b
	return 0
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+B<<2))) = c
	goto b
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ao+C<<2))) = c + 65216
	goto b
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ap) < uint32(E+F) {
		goto C
	}
	G = E << 2
	if G != 0 {
		goto D
	}
E:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + as
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return 15
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aq+F<<2, D, G)
	goto E
j:
	k = 129
	goto k
l:
	l = 64
	goto m
n:
	if 0 <= g {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < uint32(L+N) {
		goto H
	}
	P = L << 2
	if P != 0 {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto c
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at - 1
	goto G
H:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(O)
	goto a
I:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+N<<2, K, P)
	goto J
o:
	if 0 <= g {
		goto K
	}
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(az) < uint32(R+S) {
		goto M
	}
	U = R << 2
	if U != 0 {
		goto N
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto c
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay - 1
	goto L
M:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(T)
	goto a
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+S<<2, Q, U)
	goto O
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+V<<2))) = e + 48508
	goto c
q:
	if 0 <= g {
		goto P
	}
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aF) < uint32(X+Y) {
		goto R
	}
	aa = X << 2
	if aa != 0 {
		goto S
	}
T:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH + aI
	goto c
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE - 1
	goto Q
R:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	goto a
S:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aG+Y<<2, W, aa)
	goto T
}
func Fn2885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, gO, p, bq, gP, cB, gQ, gR, br, gS, gT, gU, gV, cC, cD, cE int32
	var cF, bs, W, gW, gX, cG, cH, gY, bt, gZ, cI, bu, g0, g1, cJ, g2 int32
	var g3, cK, bv, g4, g5, cL, cM, g6, X, Y, Z, aa, g7, bw, g8, f int32
	var s, g9, bx, ha, cN, x, t, hb, cO, cP, ab, A, ax, hc, ay, by int32
	var az, hd, aA, bz, aB, he, cQ, aC, bA, aD, hf, cR, B, C, ac, hg int32
	var aE, bB, hh, cS, cT, cU, cV, bC, cW, bD, L, N, aF, cX, hi, cY int32
	var cZ, ad, hj, aG, hk, c0, aH, bE, aI, hl, c1, aJ, bF, aK, hm, bG int32
	var aL, bH, aM, hn, c2, c3, D, E, ae, ho, aN, bI, hp, c4, c5, c6 int32
	var c7, bJ, c8, bK, O, P, aO, c9, hq, da, db, aP, bL, dc, dd, F int32
	var hr, e, hs, g, l, ht, u, de, bM, df, hu, dg, aQ, af, dh, hv int32
	var bN, di, dj, dk, aR, hw, dl, dm, bO, dn, hx, do, aS, ag, dp, hy int32
	var bP, dq, dr, ds, aT, hz, dt, du, bQ, dv, hA, dw, aU, ah, dx, hB int32
	var bR, dy, dz, dA, aV, hC, dB, dC, bS, dD, hD, dE, aW, ai, dF, hE int32
	var bT, dG, dH, dI, hF, dJ, hG, dK, q, y, G, bU, dL, dM, dN, dO int32
	var bV, dP, dQ, dR, bW, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, aX, aY, bX, bY, bZ, d7, d8, hH, Q, R, aj, b0 int32
	var d9, b1, ea, eb, ec, ed, ee, ef, h, hI, eg, hJ, eh, hK, ei, hL int32
	var ej, hM, ek, hN, el, hO, em, hP, hQ, en, eo, ep, n, eq, b2, er int32
	var hR, es, aZ, ak, et, hS, b3, eu, ev, ew, a0, hT, ex, ey, b4, ez int32
	var hU, eA, a1, al, eB, hV, b5, eC, eD, eE, a2, hW, eF, eG, b6, eH int32
	var hX, eI, a3, am, eJ, hY, b7, eK, eL, eM, a4, hZ, eN, eO, b8, eP int32
	var h0, eQ, a5, an, eR, h1, b9, eS, eT, eU, h2, c, H, h3, eV, h4 int32
	var i, j, h5, v, eW, ca, eX, h6, eY, a6, ao, eZ, h7, cb, e0, e1 int32
	var e2, a7, h8, e3, e4, cc, e5, h9, e6, a8, ap, e7, ia, cd, e8, e9 int32
	var fa, a9, ib, fb, fc, ce, fd, ic, fe, ba, aq, ff, id, cf, fg, fh int32
	var fi, bb, ie, fj, fk, cg, fl, ig, fm, bc, ar, fn, ih, ch, fo, fp int32
	var fq, ii, fr, ij, fs, r, z, I, ci, ft, fu, fv, fw, cj, fx, fy int32
	var fz, ck, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, bd, be, cl, cm, cn, fP, fQ, ik, S, T, as, co, fR, cp, fS int32
	var fT, fU, fV, fW, fX, k, il, fY, im, fZ, in, f0, io, f1, ip, f2 int32
	var iq, f3, ir, f4, is, it, f5, f6, f7, o, f8, cq, f9, iu, ga, bf int32
	var at, gb, iv, cr, gc, gd, ge, bg, iw, gf, gg, cs, gh, ix, gi, bh int32
	var au, gj, iy, ct, gk, gl, gm, bi, iz, gn, gp, cu, gq, iA, gr, bj int32
	var av, gs, iB, cv, gt, gu, gv, bk, iC, gw, gx, cw, gy, iD, gz, bl int32
	var aw, gA, iE, cx, gB, gC, gD, iF, d, J, iG, gE, iH, iI, iJ, bm int32
	var U, iK, iL, iM, gF, iN, gG, cy, iO, gH, iP, gI, iQ, K, iR, bn int32
	var iS, gJ, bo, gK, iT, w, iU, gL, iV, cz, gM, iW, iX, iY, cA, iZ int32
	var i0, i1, gN int32
	var bp, i2, i3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hy, hB, hE, hS, hV, hY, h1, h7, ia, id, ih, iv, iy, iB, iE
	V = 0
	gO = m.G0
	p = gO - 80
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bq-5) <= 4294967292 {
		goto H
	}
	cB = l0 + 48
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gQ == 9 {
		goto I
	}
J:
	cC = 1
	cD = *(*int32)(unsafe.Add(a, _consts[3]))
	if cD != 0 {
		goto K
	}
	cE = 9
L:
	if cD != 0 {
		goto M
	}
	cF = 14
N:
	X = cE
	Y = cB
	Z = cC
	aa = cF
i:
	m.StepsLeft = b - 1
	Fn672(m, X, Z, 0, aa, Y)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto c
	}
t:
	m.G0 = p + 80
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto c
	}
	if s != 0 {
		goto O
	}
	gJ = V
	bo = 0
P:
	gK = *(*int32)(unsafe.Add(a, uint32(p)+76))
	iT = m.G0
	w = iT - 80
	m.G0 = w
	if gK&1|bo == 0 {
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if iU == 0 {
		goto u
	}
	gL = 0
	m.StepsLeft = b - 1
	Fn3058(m, W, gL, 2, 1, 49, 8508017, gL)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto c
	}
	cA = -1
v:
	m.G0 = w + 80
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	m.StepsLeft = b - 1
	Fn3053(m, W)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto c
	}
	goto t
w:
	g8 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	f = bw + 16
	s = g8
	goto n
H:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP == 0 {
		X = 1
		Y = V
		Z = V
		aa = 0
		goto i
	}
c:
	m.StepsLeft = b
	return
x:
	bs = l0 - -64
	W = *(*int32)(unsafe.Add(a, uint32(br)+16))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gW == 6 {
		goto Q
	}
	cG = 2
	m.StepsLeft = b - 1
	cH = Fn689(m, bs, cG)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto c
	}
	if cH != 0 {
		bt = cH
		goto y
	}
	X = 9
	Y = bs
	Z = cG
	aa = 4
	goto i
I:
	gR = *(*int32)(unsafe.Add(a, _consts[13]))
	br = *(*int32)(unsafe.Add(a, uint32(cB)))
	gS = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gR == gS {
		goto x
	}
	gT = *(*int32)(unsafe.Add(a, _consts[14]))
	gU = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gT == gU {
		goto x
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto c
	}
	goto J
K:
	cE = cC
	goto L
M:
	cF = 0
	goto N
y:
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bq == 2 {
		goto R
	}
	bu = l0 + 80
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if g0 == 4 {
		goto S
	}
	cJ = 3
	m.StepsLeft = b - 1
	g2 = Fn696(m, bu, p+76, cJ)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto c
	}
	if g2 != 0 {
		goto z
	}
	X = 9
	Y = bu
	Z = cJ
	aa = 0
	goto i
Q:
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = gX
	goto y
R:
	cI = 0
	f = cI
	s = cI
	goto n
z:
	if bq != 4 {
		goto T
	}
	bv = l0 + 96
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if g4 == 6 {
		goto U
	}
	cL = 4
	m.StepsLeft = b - 1
	cM = Fn689(m, bv, cL)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto c
	}
	if cM != 0 {
		bw = cM
		goto w
	}
	X = 9
	Y = bv
	Z = cL
	aa = 4
	goto i
S:
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = g1
	goto z
T:
	cK = 0
	f = cK
	s = cK
	goto n
U:
	g5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = g5
	goto w
V:
	m.StepsLeft = b - 1
	Fn3053(m, W)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8435424, p)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto t
O:
	bx = p + 12
	ha = m.G0
	cN = 16
	x = ha - cN
	m.G0 = x
	t = p + cN
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hb == 91 {
		goto W
	}
	aG = 0
	if base.B2i32(f&3 == aG)|base.B2i32(s == aG) == aG {
		goto X
	}
	D = f
	E = s
	ae = base.B2i32(s != aG)
j:
	if ae == 0 {
		goto A
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(58 == ho)|base.B2i32(uint32(E) < 4) == 0 {
		goto Y
	}
	c8 = D
	bK = E
Z:
	if bK == 0 {
		goto A
	}
	O = c8
	P = bK
g:
	aO = O
	c9 = P
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if 58 == hq {
		goto ab
	}
	da = 1
	db = c9 - da
	if db != 0 {
		aO = aO + da
		c9 = db
		goto aa
	}
A:
	aP = 0
ac:
	if aP == 0 {
		goto B
	}
	bL = f
	dc = aP
	dd = aP + 1
ad:
	m.StepsLeft = b - 1
	F = Fn10580(m, dd, 0, 10)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto c
	}
	if 65535 < uint32(F) {
		goto B
	}
	m.StepsLeft = b - 1
	e = Fn4988(m, bL, dc-bL)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto c
	}
	g = p + 24
	l = 0
	ht = m.G0
	u = ht - 16
	switch int32(1) {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 5
	H = -1
d:
	if 0 < H {
		goto ag
	}
	i = p + 20
	j = 0
	h5 = m.G0
	v = h5 - 16
	switch j {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 5
	J = -1
e:
	if 0 < J {
		goto aj
	}
	m.StepsLeft = b - 1
	iI = Fn818(m, e, x+12, x+8)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto c
	}
	if iI == 0 {
		goto ak
	}
	gG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(gG)))
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if iO == 1 {
		goto al
	}
	gI = -1
am:
	m.StepsLeft = b - 1
	Fn817(m, gG)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto c
	}
	K = gI
f:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto c
	}
	bn = K
o:
	m.G0 = x + 16
	if bn == -1 {
		goto V
	}
	iS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gJ = iS
	bo = t
	goto P
B:
	bn = -1
	goto o
W:
	cO = -1
	cP = 1
	ab = f + cP
	A = s - cP
	ax = 0
	if base.B2i32(ab&3 == ax)|base.B2i32(A == ax) == ax {
		goto an
	}
	B = ab
	C = A
	ac = base.B2i32(A != ax)
k:
	if ac == 0 {
		goto C
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(93 == hg)|base.B2i32(uint32(C) < 4) == 0 {
		goto ao
	}
	cW = B
	bD = C
ap:
	if bD == 0 {
		goto C
	}
	L = cW
	N = bD
h:
	aF = L
	cX = N
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if 93 == hi {
		goto ar
	}
	cY = 1
	cZ = cX - cY
	if cZ != 0 {
		aF = aF + cY
		cX = cZ
		goto aq
	}
C:
	ad = 0
as:
	if ad == 0 {
		bn = cO
		goto o
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hj != 58 {
		bn = cO
		goto o
	}
	bL = ab
	dc = ad
	dd = ad + 2
	goto ad
an:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if hc == 93 {
		goto at
	}
	ay = A - 1
	by = 0
	az = f + 2
	if base.B2i32(az&3 == by)|base.B2i32(ay == by) != 0 {
		B = az
		C = ay
		ac = base.B2i32(ay != by)
		goto k
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if hd == 93 {
		L = az
		N = ay
		goto h
	}
	aA = A - 2
	bz = 0
	gN = 3
	aB = f + gN
	if base.B2i32(aB&gN == bz)|base.B2i32(aA == bz) != 0 {
		B = aB
		C = aA
		ac = base.B2i32(aA != bz)
		goto k
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if he == 93 {
		L = aB
		N = aA
		goto h
	}
	cQ = 3
	aC = A - cQ
	bA = 0
	aD = f + 4
	if base.B2i32(aD&cQ == bA)|base.B2i32(aC == bA) != 0 {
		B = aD
		C = aC
		ac = base.B2i32(aC != bA)
		goto k
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if hf == 93 {
		L = aD
		N = aC
		goto h
	}
	cR = A - 4
	B = f + 5
	C = cR
	ac = base.B2i32(cR != 0)
	goto k
at:
	L = ab
	N = A
	goto h
ao:
	aE = B
	bB = C
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aE)))
	cS = hh ^ 1566399837
	cT = -2139062144
	if (16843008-cS|cS)&cT != cT {
		L = aE
		N = bB
		goto h
	}
	cU = 4
	cV = aE + cU
	bC = bB - cU
	if 3 < uint32(bC) {
		aE = cV
		bB = bC
		goto au
	}
	cW = cV
	bD = bC
	goto ap
ar:
	ad = aF
	goto as
X:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hk == 58 {
		goto av
	}
	c0 = 1
	aH = s - c0
	bE = 0
	aI = f + c0
	if base.B2i32(aI&3 == bE)|base.B2i32(aH == bE) != 0 {
		D = aI
		E = aH
		ae = base.B2i32(aH != bE)
		goto j
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if hl == 58 {
		O = aI
		P = aH
		goto g
	}
	c1 = 2
	aJ = s - c1
	bF = 0
	aK = f + c1
	if base.B2i32(aK&3 == bF)|base.B2i32(aJ == bF) != 0 {
		D = aK
		E = aJ
		ae = base.B2i32(aJ != bF)
		goto j
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if hm == 58 {
		O = aK
		P = aJ
		goto g
	}
	bG = 3
	aL = s - bG
	bH = 0
	aM = f + bG
	if base.B2i32(aM&bG == bH)|base.B2i32(aL == bH) != 0 {
		D = aM
		E = aL
		ae = base.B2i32(aL != bH)
		goto j
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hn == 58 {
		O = aM
		P = aL
		goto g
	}
	c2 = 4
	c3 = s - c2
	D = f + c2
	E = c3
	ae = base.B2i32(c3 != 0)
	goto j
av:
	O = f
	P = s
	goto g
Y:
	aN = D
	bI = E
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aN)))
	c4 = hp ^ 976894522
	c5 = -2139062144
	if (16843008-c4|c4)&c5 != c5 {
		O = aN
		P = bI
		goto g
	}
	c6 = 4
	c7 = aN + c6
	bJ = bI - c6
	if 3 < uint32(bJ) {
		aN = c7
		bI = bJ
		goto aw
	}
	c8 = c7
	bK = bJ
	goto Z
ab:
	aP = aO
	goto ac
a:
	H = c
	goto d
af:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dJ == 58 {
		goto ax
	}
	dK = e
ay:
	q = 0
	y = dK
	G = -1
	bU = dJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 0
	if base.B2i32(bU&255 == 58)&base.B2i32(G < dL) == dL {
		goto aA
	}
	bW = 1
	dS = 0
	*(*uint16)(unsafe.Add(a, uint32(u|q&7<<(uint(bW)%32)))) = uint16(dS)
	dT = y + bW
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dU == dS {
		goto aB
	}
	if q != 7 {
		en = dT
		eo = q
		ep = dU
		goto D
	}
aC:
	H = 0
	goto d
ae:
	de = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bM = de - 48
	if 9 < uint32(bM) {
		c = l
		goto a
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(df-48) {
		goto aD
	}
	if de == 48 {
		c = l
		goto a
	}
	hu = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	dg = 48
	aQ = hu - dg
	af = 10
	dh = bM*af + df - dg
	hv = base.B2i32(uint32(aQ) < uint32(af))
	if uint32(aQ) < uint32(af) {
		goto aE
	}
	bN = dh
aF:
	if 255 < uint32(bN) {
		c = l
		goto a
	}
	if uint32(aQ) < uint32(af) {
		goto aG
	}
	di = 2
aH:
	dj = bN
	dk = di
aI:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dj)
	aR = e + dk
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if hw != 46 {
		c = l
		goto a
	}
	dl = aR + 1
	dm = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	bO = dm - 48
	if 9 < uint32(bO) {
		c = l
		goto a
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(aR)+2)))
	if 9 < uint32(dn-48) {
		goto aJ
	}
	if dm == 48 {
		c = l
		goto a
	}
	hx = int32(*(*int8)(unsafe.Add(a, uint32(aR)+3)))
	do = 48
	aS = hx - do
	ag = 10
	dp = bO*ag + dn - do
	hy = base.B2i32(uint32(aS) < uint32(ag))
	if uint32(aS) < uint32(ag) {
		goto aK
	}
	bP = dp
aL:
	if 255 < uint32(bP) {
		c = l
		goto a
	}
	if uint32(aS) < uint32(ag) {
		goto aM
	}
	dq = 2
aN:
	dr = bP
	ds = dq
aO:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dr)
	aT = ds + dl
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if hz != 46 {
		c = l
		goto a
	}
	dt = aT + 1
	du = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	bQ = du - 48
	if 9 < uint32(bQ) {
		c = l
		goto a
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(aT)+2)))
	if 9 < uint32(dv-48) {
		goto aP
	}
	if du == 48 {
		c = l
		goto a
	}
	hA = int32(*(*int8)(unsafe.Add(a, uint32(aT)+3)))
	dw = 48
	aU = hA - dw
	ah = 10
	dx = bQ*ah + dv - dw
	hB = base.B2i32(uint32(aU) < uint32(ah))
	if uint32(aU) < uint32(ah) {
		goto aQ
	}
	bR = dx
aR:
	if 255 < uint32(bR) {
		c = l
		goto a
	}
	if uint32(aU) < uint32(ah) {
		goto aS
	}
	dy = 2
aT:
	dz = bR
	dA = dy
aU:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dz)
	aV = dA + dt
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if hC != 46 {
		c = l
		goto a
	}
	dB = aV + 1
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	bS = dC - 48
	if 9 < uint32(bS) {
		c = l
		goto a
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aV)+2)))
	if uint32(dD-48) <= 9 {
		goto aV
	}
	dH = 1
	dI = bS
aW:
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dI)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dH+dB))))
	H = base.B2i32(hF == 0)
	goto d
aD:
	dj = bM
	dk = 1
	goto aI
aE:
	bN = aQ + dh*af
	goto aF
aG:
	di = 3
	goto aH
aJ:
	dr = bO
	ds = 1
	goto aO
aK:
	bP = aS + dp*ag
	goto aL
aM:
	dq = 3
	goto aN
aP:
	dz = bQ
	dA = 1
	goto aU
aQ:
	bR = aU + dx*ah
	goto aR
aS:
	dy = 3
	goto aT
aV:
	if dC == 48 {
		c = l
		goto a
	}
	hD = int32(*(*int8)(unsafe.Add(a, uint32(aV)+3)))
	dE = 48
	aW = hD - dE
	ai = 10
	dF = bS*ai + dD - dE
	hE = base.B2i32(uint32(aW) < uint32(ai))
	if uint32(aW) < uint32(ai) {
		goto aX
	}
	bT = dF
aY:
	if 255 < uint32(bT) {
		c = l
		goto a
	}
	if uint32(aW) < uint32(ai) {
		goto aZ
	}
	dG = 2
a0:
	dH = dG
	dI = bT
	goto aW
aX:
	bT = aW + dF*ai
	goto aY
aZ:
	dG = 3
	goto a0
ax:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hG == 58 {
		dK = e + 1
		goto ay
	}
	H = 0
	goto d
a1:
	n = 0
	eq = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	b2 = eq - 48
	if 9 < uint32(b2) {
		c = n
		goto a
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	if 9 < uint32(er-48) {
		goto a2
	}
	if eq == 48 {
		c = n
		goto a
	}
	hR = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	es = 48
	aZ = hR - es
	ak = 10
	et = b2*ak + er - es
	hS = base.B2i32(uint32(aZ) < uint32(ak))
	if uint32(aZ) < uint32(ak) {
		goto a3
	}
	b3 = et
a4:
	if 255 < uint32(b3) {
		c = n
		goto a
	}
	if uint32(aZ) < uint32(ak) {
		goto a5
	}
	eu = 2
a6:
	ev = b3
	ew = eu
a7:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ev)
	a0 = R + ew
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hT != 46 {
		c = n
		goto a
	}
	ex = a0 + 1
	ey = int32(*(*int8)(unsafe.Add(a, uint32(ex))))
	b4 = ey - 48
	if 9 < uint32(b4) {
		c = n
		goto a
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(a0)+2)))
	if 9 < uint32(ez-48) {
		goto a8
	}
	if ey == 48 {
		c = n
		goto a
	}
	hU = int32(*(*int8)(unsafe.Add(a, uint32(a0)+3)))
	eA = 48
	a1 = hU - eA
	al = 10
	eB = b4*al + ez - eA
	hV = base.B2i32(uint32(a1) < uint32(al))
	if uint32(a1) < uint32(al) {
		goto a9
	}
	b5 = eB
ba:
	if 255 < uint32(b5) {
		c = n
		goto a
	}
	if uint32(a1) < uint32(al) {
		goto bb
	}
	eC = 2
bc:
	eD = b5
	eE = eC
bd:
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(eD)
	a2 = eE + ex
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if hW != 46 {
		c = n
		goto a
	}
	eF = a2 + 1
	eG = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	b6 = eG - 48
	if 9 < uint32(b6) {
		c = n
		goto a
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(a2)+2)))
	if 9 < uint32(eH-48) {
		goto be
	}
	if eG == 48 {
		c = n
		goto a
	}
	hX = int32(*(*int8)(unsafe.Add(a, uint32(a2)+3)))
	eI = 48
	a3 = hX - eI
	am = 10
	eJ = b6*am + eH - eI
	hY = base.B2i32(uint32(a3) < uint32(am))
	if uint32(a3) < uint32(am) {
		goto bf
	}
	b7 = eJ
bg:
	if 255 < uint32(b7) {
		c = n
		goto a
	}
	if uint32(a3) < uint32(am) {
		goto bh
	}
	eK = 2
bi:
	eL = b7
	eM = eK
bj:
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(eL)
	a4 = eM + eF
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if hZ != 46 {
		c = n
		goto a
	}
	eN = a4 + 1
	eO = int32(*(*int8)(unsafe.Add(a, uint32(eN))))
	b8 = eO - 48
	if 9 < uint32(b8) {
		c = n
		goto a
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(a4)+2)))
	if uint32(eP-48) <= 9 {
		goto bk
	}
	eT = 1
	eU = b8
bl:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(eU)
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+eN))))
	c = base.B2i32(h2 == 0)
	goto a
D:
	q = q + 1
	y = en
	G = eo
	bU = ep
	goto az
bm:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+1)))
	en = bX + 1
	eo = G
	ep = hQ
	goto D
p:
	if aj < 0 {
		goto q
	}
	d9 = 1
	b1 = u + aj<<(uint(d9)%32)
	ea = (Q-aj)<<(uint(d9)%32) + 2
	if ea != 0 {
		goto bn
	}
bo:
	if 6 < Q {
		goto q
	}
	eb = 1
	ec = 7 - Q
	if ec <= eb {
		goto bp
	}
	ed = ec
bq:
	ee = ed << 1
	if ee == 0 {
		goto q
	}
	base.MemoryFill(m, b1, int32(0), ee)
q:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	h = 8
	hI = ef<<(uint(h)%32) | int32(uint32(ef)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(hI)
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	hJ = eg<<(uint(h)%32) | int32(uint32(eg)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(hJ)
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	hK = eh<<(uint(h)%32) | int32(uint32(eh)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hK)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	hL = ei<<(uint(h)%32) | int32(uint32(ei)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(hL)
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(u)+8)))
	hM = ej<<(uint(h)%32) | int32(uint32(ej)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(hM)
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	hN = ek<<(uint(h)%32) | int32(uint32(ek)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(hN)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(u)+12)))
	hO = el<<(uint(h)%32) | int32(uint32(el)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(hO)
	em = int32(*(*uint16)(unsafe.Add(a, uint32(u)+14)))
	hP = em<<(uint(h)%32) | int32(uint32(em)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(hP)
	if b0 == 0 {
		goto a1
	}
	H = 1
	goto d
l:
	*(*uint16)(unsafe.Add(a, uint32(u|q&7<<1))) = uint16(aX)
	bX = y + aY
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if bY == 0 {
		goto br
	}
	bZ = 0
	if q == 7 {
		c = bZ
		goto a
	}
	if bY == 58 {
		goto bm
	}
	if base.B2i32(G < 0)&base.B2i32(uint32(q) <= 5)|base.B2i32(bY != 46) != 0 {
		c = bZ
		goto a
	}
	d7 = 1
	d8 = q + d7
	hH = 0
	*(*uint16)(unsafe.Add(a, uint32(u|d8&7<<(uint(d7)%32)))) = uint16(hH)
	Q = d8
	R = y
	aj = G
	b0 = bZ
	goto p
E:
	dW = 4
	dX = dV + bV<<(uint(dW)%32)
	dY = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	dZ = dY - 48
	if 10 <= uint32(dZ) {
		goto bs
	}
	d1 = dZ
bt:
	d2 = dX<<(uint(dW)%32) + d1
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	d4 = d3 - 48
	if 10 <= uint32(d4) {
		goto bu
	}
	d6 = d4
bv:
	aX = d2<<4 + d6
	aY = 4
	goto l
bw:
	dV = dR - 87
	goto E
aA:
	dM = base.I32_extend8_s(bU)
	dN = dM - 48
	if 10 <= uint32(dN) {
		goto bx
	}
	bV = dN
by:
	dP = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	dQ = dP - 48
	if uint32(dQ) < 10 {
		dV = dQ
		goto E
	}
	dR = dP | 32
	if uint32(dR-97) <= 5 {
		goto bw
	}
	aX = bV
	aY = 1
	goto l
bx:
	dO = dM | 32
	if 5 < uint32(dO-97) {
		goto aC
	}
	bV = dO - 87
	goto by
aB:
	Q = q
	R = dT
	aj = q
	b0 = bW
	goto p
bz:
	aX = d2
	aY = 3
	goto l
bA:
	aX = dX
	aY = 2
	goto l
bs:
	d0 = dY | 32
	if 5 < uint32(d0-97) {
		goto bA
	}
	d1 = d0 - 87
	goto bt
bu:
	d5 = d3 | 32
	if 5 < uint32(d5-97) {
		goto bz
	}
	d6 = d5 - 87
	goto bv
br:
	if base.B2i32(q == 7)|base.B2i32(0 <= G) != 0 {
		Q = q
		R = y
		aj = G
		b0 = 1
		goto p
	}
	H = 0
	goto d
bn:
	base.MemoryCopy(m, b1-Q<<1+14, b1, ea)
	goto bo
bp:
	ed = eb
	goto bq
a2:
	ev = b2
	ew = 1
	goto a7
a3:
	b3 = aZ + et*ak
	goto a4
a5:
	eu = 3
	goto a6
a8:
	eD = b4
	eE = 1
	goto bd
a9:
	b5 = a1 + eB*al
	goto ba
bb:
	eC = 3
	goto bc
be:
	eL = b6
	eM = 1
	goto bj
bf:
	b7 = a3 + eJ*am
	goto bg
bh:
	eK = 3
	goto bi
bk:
	if eO == 48 {
		c = n
		goto a
	}
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(a4)+3)))
	eQ = 48
	a5 = h0 - eQ
	an = 10
	eR = b8*an + eP - eQ
	h1 = base.B2i32(uint32(a5) < uint32(an))
	if uint32(a5) < uint32(an) {
		goto bB
	}
	b9 = eR
bC:
	if 255 < uint32(b9) {
		c = n
		goto a
	}
	if uint32(a5) < uint32(an) {
		goto bD
	}
	eS = 2
bE:
	eT = eS
	eU = b9
	goto bl
bB:
	b9 = a5 + eR*an
	goto bC
bD:
	eS = 3
	goto bE
ag:
	h3 = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(h3)
	eV = 8
	h4 = (F<<(uint(eV)%32) | int32(uint32(F)>>(uint(eV)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(h4)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 32
	K = 0
	goto f
b:
	J = d
	goto e
ai:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fr == 58 {
		goto bF
	}
	fs = e
bG:
	r = 0
	z = fs
	I = -1
	ci = fr
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 0
	if base.B2i32(ci&255 == 58)&base.B2i32(I < ft) == ft {
		goto bI
	}
	ck = 1
	fA = 0
	*(*uint16)(unsafe.Add(a, uint32(v|r&7<<(uint(ck)%32)))) = uint16(fA)
	fB = z + ck
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if fC == fA {
		goto bJ
	}
	if r != 7 {
		f5 = fB
		f6 = r
		f7 = fC
		goto F
	}
bK:
	J = 0
	goto e
ah:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ca = eW - 48
	if 9 < uint32(ca) {
		d = j
		goto b
	}
	eX = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(eX-48) {
		goto bL
	}
	if eW == 48 {
		d = j
		goto b
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	eY = 48
	a6 = h6 - eY
	ao = 10
	eZ = ca*ao + eX - eY
	h7 = base.B2i32(uint32(a6) < uint32(ao))
	if uint32(a6) < uint32(ao) {
		goto bM
	}
	cb = eZ
bN:
	if 255 < uint32(cb) {
		d = j
		goto b
	}
	if uint32(a6) < uint32(ao) {
		goto bO
	}
	e0 = 2
bP:
	e1 = cb
	e2 = e0
bQ:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e1)
	a7 = e + e2
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if h8 != 46 {
		d = j
		goto b
	}
	e3 = a7 + 1
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	cc = e4 - 48
	if 9 < uint32(cc) {
		d = j
		goto b
	}
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(a7)+2)))
	if 9 < uint32(e5-48) {
		goto bR
	}
	if e4 == 48 {
		d = j
		goto b
	}
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(a7)+3)))
	e6 = 48
	a8 = h9 - e6
	ap = 10
	e7 = cc*ap + e5 - e6
	ia = base.B2i32(uint32(a8) < uint32(ap))
	if uint32(a8) < uint32(ap) {
		goto bS
	}
	cd = e7
bT:
	if 255 < uint32(cd) {
		d = j
		goto b
	}
	if uint32(a8) < uint32(ap) {
		goto bU
	}
	e8 = 2
bV:
	e9 = cd
	fa = e8
bW:
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(e9)
	a9 = fa + e3
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ib != 46 {
		d = j
		goto b
	}
	fb = a9 + 1
	fc = int32(*(*int8)(unsafe.Add(a, uint32(fb))))
	ce = fc - 48
	if 9 < uint32(ce) {
		d = j
		goto b
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(a9)+2)))
	if 9 < uint32(fd-48) {
		goto bX
	}
	if fc == 48 {
		d = j
		goto b
	}
	ic = int32(*(*int8)(unsafe.Add(a, uint32(a9)+3)))
	fe = 48
	ba = ic - fe
	aq = 10
	ff = ce*aq + fd - fe
	id = base.B2i32(uint32(ba) < uint32(aq))
	if uint32(ba) < uint32(aq) {
		goto bY
	}
	cf = ff
bZ:
	if 255 < uint32(cf) {
		d = j
		goto b
	}
	if uint32(ba) < uint32(aq) {
		goto b0
	}
	fg = 2
b1:
	fh = cf
	fi = fg
b2:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(fh)
	bb = fi + fb
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ie != 46 {
		d = j
		goto b
	}
	fj = bb + 1
	fk = int32(*(*int8)(unsafe.Add(a, uint32(fj))))
	cg = fk - 48
	if 9 < uint32(cg) {
		d = j
		goto b
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(bb)+2)))
	if uint32(fl-48) <= 9 {
		goto b3
	}
	fp = 1
	fq = cg
b4:
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(fq)
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(fp+fj))))
	J = base.B2i32(ii == 0)
	goto e
bL:
	e1 = ca
	e2 = 1
	goto bQ
bM:
	cb = a6 + eZ*ao
	goto bN
bO:
	e0 = 3
	goto bP
bR:
	e9 = cc
	fa = 1
	goto bW
bS:
	cd = a8 + e7*ap
	goto bT
bU:
	e8 = 3
	goto bV
bX:
	fh = ce
	fi = 1
	goto b2
bY:
	cf = ba + ff*aq
	goto bZ
b0:
	fg = 3
	goto b1
b3:
	if fk == 48 {
		d = j
		goto b
	}
	ig = int32(*(*int8)(unsafe.Add(a, uint32(bb)+3)))
	fm = 48
	bc = ig - fm
	ar = 10
	fn = cg*ar + fl - fm
	ih = base.B2i32(uint32(bc) < uint32(ar))
	if uint32(bc) < uint32(ar) {
		goto b5
	}
	ch = fn
b6:
	if 255 < uint32(ch) {
		d = j
		goto b
	}
	if uint32(bc) < uint32(ar) {
		goto b7
	}
	fo = 2
b8:
	fp = fo
	fq = ch
	goto b4
b5:
	ch = bc + fn*ar
	goto b6
b7:
	fo = 3
	goto b8
bF:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ij == 58 {
		fs = e + 1
		goto bG
	}
	J = 0
	goto e
b9:
	o = 0
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cq = f8 - 48
	if 9 < uint32(cq) {
		d = o
		goto b
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	if 9 < uint32(f9-48) {
		goto ca
	}
	if f8 == 48 {
		d = o
		goto b
	}
	iu = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	ga = 48
	bf = iu - ga
	at = 10
	gb = cq*at + f9 - ga
	iv = base.B2i32(uint32(bf) < uint32(at))
	if uint32(bf) < uint32(at) {
		goto cb
	}
	cr = gb
cc:
	if 255 < uint32(cr) {
		d = o
		goto b
	}
	if uint32(bf) < uint32(at) {
		goto cd
	}
	gc = 2
ce:
	gd = cr
	ge = gc
cf:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(gd)
	bg = T + ge
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iw != 46 {
		d = o
		goto b
	}
	gf = bg + 1
	gg = int32(*(*int8)(unsafe.Add(a, uint32(gf))))
	cs = gg - 48
	if 9 < uint32(cs) {
		d = o
		goto b
	}
	gh = int32(*(*int8)(unsafe.Add(a, uint32(bg)+2)))
	if 9 < uint32(gh-48) {
		goto cg
	}
	if gg == 48 {
		d = o
		goto b
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(bg)+3)))
	gi = 48
	bh = ix - gi
	au = 10
	gj = cs*au + gh - gi
	iy = base.B2i32(uint32(bh) < uint32(au))
	if uint32(bh) < uint32(au) {
		goto ch
	}
	ct = gj
ci:
	if 255 < uint32(ct) {
		d = o
		goto b
	}
	if uint32(bh) < uint32(au) {
		goto cj
	}
	gk = 2
ck:
	gl = ct
	gm = gk
cl:
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(gl)
	bi = gm + gf
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if iz != 46 {
		d = o
		goto b
	}
	gn = bi + 1
	gp = int32(*(*int8)(unsafe.Add(a, uint32(gn))))
	cu = gp - 48
	if 9 < uint32(cu) {
		d = o
		goto b
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(bi)+2)))
	if 9 < uint32(gq-48) {
		goto cm
	}
	if gp == 48 {
		d = o
		goto b
	}
	iA = int32(*(*int8)(unsafe.Add(a, uint32(bi)+3)))
	gr = 48
	bj = iA - gr
	av = 10
	gs = cu*av + gq - gr
	iB = base.B2i32(uint32(bj) < uint32(av))
	if uint32(bj) < uint32(av) {
		goto cn
	}
	cv = gs
co:
	if 255 < uint32(cv) {
		d = o
		goto b
	}
	if uint32(bj) < uint32(av) {
		goto cp
	}
	gt = 2
cq:
	gu = cv
	gv = gt
cr:
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(gu)
	bk = gv + gn
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if iC != 46 {
		d = o
		goto b
	}
	gw = bk + 1
	gx = int32(*(*int8)(unsafe.Add(a, uint32(gw))))
	cw = gx - 48
	if 9 < uint32(cw) {
		d = o
		goto b
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(bk)+2)))
	if uint32(gy-48) <= 9 {
		goto cs
	}
	gC = 1
	gD = cw
ct:
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(gD)
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(gC+gw))))
	d = base.B2i32(iF == 0)
	goto b
F:
	r = r + 1
	z = f5
	I = f6
	ci = f7
	goto bH
cu:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	f5 = cl + 1
	f6 = I
	f7 = it
	goto F
r:
	if as < 0 {
		goto s
	}
	fR = 1
	cp = v + as<<(uint(fR)%32)
	fS = (S-as)<<(uint(fR)%32) + 2
	if fS != 0 {
		goto cv
	}
cw:
	if 6 < S {
		goto s
	}
	fT = 1
	fU = 7 - S
	if fU <= fT {
		goto cx
	}
	fV = fU
cy:
	fW = fV << 1
	if fW == 0 {
		goto s
	}
	base.MemoryFill(m, cp, int32(0), fW)
s:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	k = 8
	il = fX<<(uint(k)%32) | int32(uint32(fX)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(il)
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	im = fY<<(uint(k)%32) | int32(uint32(fY)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(im)
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	in = fZ<<(uint(k)%32) | int32(uint32(fZ)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(in)
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	io = f0<<(uint(k)%32) | int32(uint32(f0)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(io)
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	ip = f1<<(uint(k)%32) | int32(uint32(f1)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ip)
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	iq = f2<<(uint(k)%32) | int32(uint32(f2)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(iq)
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	ir = f3<<(uint(k)%32) | int32(uint32(f3)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ir)
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	is = f4<<(uint(k)%32) | int32(uint32(f4)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(is)
	if co == 0 {
		goto b9
	}
	J = 1
	goto e
m:
	*(*uint16)(unsafe.Add(a, uint32(v|r&7<<1))) = uint16(bd)
	cl = z + be
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if cm == 0 {
		goto cz
	}
	cn = 0
	if r == 7 {
		d = cn
		goto b
	}
	if cm == 58 {
		goto cu
	}
	if base.B2i32(I < 0)&base.B2i32(uint32(r) <= 5)|base.B2i32(cm != 46) != 0 {
		d = cn
		goto b
	}
	fP = 1
	fQ = r + fP
	ik = 0
	*(*uint16)(unsafe.Add(a, uint32(v|fQ&7<<(uint(fP)%32)))) = uint16(ik)
	S = fQ
	T = z
	as = I
	co = cn
	goto r
G:
	fE = 4
	fF = fD + cj<<(uint(fE)%32)
	fG = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	fH = fG - 48
	if 10 <= uint32(fH) {
		goto cA
	}
	fJ = fH
cB:
	fK = fF<<(uint(fE)%32) + fJ
	fL = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	fM = fL - 48
	if 10 <= uint32(fM) {
		goto cC
	}
	fO = fM
cD:
	bd = fK<<4 + fO
	be = 4
	goto m
cE:
	fD = fz - 87
	goto G
bI:
	fu = base.I32_extend8_s(ci)
	fv = fu - 48
	if 10 <= uint32(fv) {
		goto cF
	}
	cj = fv
cG:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	fy = fx - 48
	if uint32(fy) < 10 {
		fD = fy
		goto G
	}
	fz = fx | 32
	if uint32(fz-97) <= 5 {
		goto cE
	}
	bd = cj
	be = 1
	goto m
cF:
	fw = fu | 32
	if 5 < uint32(fw-97) {
		goto bK
	}
	cj = fw - 87
	goto cG
bJ:
	S = r
	T = fB
	as = r
	co = ck
	goto r
cH:
	bd = fK
	be = 3
	goto m
cI:
	bd = fF
	be = 2
	goto m
cA:
	fI = fG | 32
	if 5 < uint32(fI-97) {
		goto cI
	}
	fJ = fI - 87
	goto cB
cC:
	fN = fL | 32
	if 5 < uint32(fN-97) {
		goto cH
	}
	fO = fN - 87
	goto cD
cz:
	if base.B2i32(r == 7)|base.B2i32(0 <= I) != 0 {
		S = r
		T = z
		as = I
		co = 1
		goto r
	}
	J = 0
	goto e
cv:
	base.MemoryCopy(m, cp-S<<1+14, cp, fS)
	goto cw
cx:
	fV = fT
	goto cy
ca:
	gd = cq
	ge = 1
	goto cf
cb:
	cr = bf + gb*at
	goto cc
cd:
	gc = 3
	goto ce
cg:
	gl = cs
	gm = 1
	goto cl
ch:
	ct = bh + gj*au
	goto ci
cj:
	gk = 3
	goto ck
cm:
	gu = cu
	gv = 1
	goto cr
cn:
	cv = bj + gs*av
	goto co
cp:
	gt = 3
	goto cq
cs:
	if gx == 48 {
		d = o
		goto b
	}
	iD = int32(*(*int8)(unsafe.Add(a, uint32(bk)+3)))
	gz = 48
	bl = iD - gz
	aw = 10
	gA = cw*aw + gy - gz
	iE = base.B2i32(uint32(bl) < uint32(aw))
	if uint32(bl) < uint32(aw) {
		goto cJ
	}
	cx = gA
cK:
	if 255 < uint32(cx) {
		d = o
		goto b
	}
	if uint32(bl) < uint32(aw) {
		goto cL
	}
	gB = 2
cM:
	gC = gB
	gD = cx
	goto ct
cJ:
	cx = bl + gA*aw
	goto cK
cL:
	gB = 3
	goto cM
aj:
	iG = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(iG)
	gE = 8
	iH = (F<<(uint(gE)%32) | int32(uint32(F)>>(uint(gE)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(iH)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16
	K = 0
	goto f
ak:
	bm = -1
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if U == 0 {
		K = bm
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U + 16
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8460303, x)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto c
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if iL&64 != 0 {
		K = bm
		goto f
	}
	iM = *(*int32)(unsafe.Add(a, uint32(U)))
	gF = iM - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = gF
	if gF != 0 {
		K = bm
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, U)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto c
	}
	K = bm
	goto f
al:
	i2 = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(t))) = i3
	gH = 8
	iP = (F<<(uint(gH)%32) | int32(uint32(F)>>(uint(gH)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(iP)
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16
	gI = 0
	goto am
u:
	cz = 0
	base.MemoryFill(m, w+12, cz, int32(68))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = gK
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = gZ
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bt + 16
	gM = 8
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = gJ
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = bo
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(base.B2i32(bo != cz))
	m.StepsLeft = b - 1
	iW = Fn3129(m, W, 7, cz, w+gM)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto c
	}
	if iW != 0 {
		cA = -1
		goto v
	}
	iY = *(*int32)(unsafe.Add(a, uint32(w)+72))
	cA = iY
	goto v
}
func Fn3124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, k, bd, be, r, l, bf, af, i, ag, bg, bh, bi, bj, bk, s int32
	var bl, bm, bn, bo, ah, n, bp, ai, aj, ak, bq, al, br, am, an, ao int32
	var ap, h, K, aq, L, o, N, ar, O, t, bs, bt, as, bu, at, bv int32
	var c, p, u, P, bw, v, au, bx, by, bz, av, aw, ax, ay, w, x int32
	var Q, R, az, bA, bB, bC, bD, bE, S, d, aA, aB, T, aC, y, aD int32
	var aE, bF, bG, bH, bI, z, U, bJ, bK, bL, bM, aF, aG, aH, aI, V int32
	var aJ, A, aK, aL, bN, bO, e, aM, aN, W, aO, B, aP, aQ, bP, bQ int32
	var bR, bS, f, aR, aS, X, aT, C, aU, aV, bT, bU, g, aW, aX, Y int32
	var aY, D, aZ, a0, bV, bW, bX, bY, E, Z, F, aa, bZ, b0, b1, b2 int32
	var ab, ac, a1, a2, a3, b3, G, a4, b4, b5, b6, b7, b8, H, a5, a6 int32
	var a7, a8, b9, ca, a9, cb, cc, ad, cd, q, ba, ae, I, J, ce, cf int32
	var cg, ch, j int32
	var bb int64
	bc = m.G0
	k = bc - 16
	m.G0 = k
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if be != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	F = E - Z
	if F < l1 {
		goto v
	}
w:
	j = 0
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
e:
	j = -1
	goto b
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ba == 0 {
		j = q
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if ae == 0 {
		j = q
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(ae)))
	if I == 0 {
		j = q
		goto b
	}
	J = 0
	ce = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(I)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, ae, 8, J, J, J, ce, cf, J)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	j = q
	goto b
g:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (cd^bd)&8 == 0 {
		j = ad
		goto b
	}
	q = ad
	goto f
x:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cc + a9
	ad = 0
	goto g
h:
	ad = -1
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aa == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(bZ) <= uint32(b0-E) {
		goto i
	}
	if Z < E {
		goto y
	}
	ab = F
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ab
	ac = ab
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = a1 - ac
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(a3) <= uint32(a2) {
		goto B
	}
	G = a1 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if b4&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	b7 = Fn4993(m, a4, G)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	H = b7
D:
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = H
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a6 = a5
	a7 = G - a5
	a8 = H
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	a9 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, l0, a6+a8, a7)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if 0 <= a9 {
		goto x
	}
	goto h
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(k))) = bb
	m.StepsLeft = b - 1
	l = Fn4990(m, r)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if uint32(l1) < uint32(r) {
		goto F
	}
	af = r
G:
	i = k + 8
	ag = k
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bg&8 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if af <= bh-bi {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.StepsLeft = b - 1
	s = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, r)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s < 0 {
		goto I
	}
	if s == 0 {
		goto j
	}
	ah = 0
	m.StepsLeft = b - 1
	n = Fn1375(m, l0, l, s, ah, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n != ai {
		goto J
	}
K:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	al = 2
	an = int32(uint32(bq)>>(uint(al)%32)) & al
L:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = 2048
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao | ap
	K = i
	L = l0 + 8
	N = ag
	O = 0
	h = K
	aq = L
	o = N
	ar = O
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if t == 0 {
		at = ar
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	as = m.T0[bt].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, t, h, o, 0, an)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if as != 2 {
		at = as
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	K = o
	L = t + 24
	N = h
	O = 2
	h = K
	aq = L
	o = N
	ar = O
	goto M
a:
	m.StepsLeft = b
	return 0
F:
	af = l1
	goto G
N:
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	q = -1
	goto f
O:
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto w
c:
	goto O
j:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if br&8 != 0 {
		goto P
	}
	am = 1
Q:
	an = am
	goto L
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bm != bn {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aj != 0 {
		goto R
	}
	ak = i
S:
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	goto K
R:
	ak = aj
	goto S
P:
	am = 2
	goto Q
T:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bv&-2049 | ao&ap
	switch at {
	case 0:
		goto U
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
d:
	if 0 < s {
		i = h
		ag = o
		goto H
	}
	goto c
k:
	goto T
U:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bS = bR | 520
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bS)
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto W
	}
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW != 0 {
		goto Y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aY == 0 {
		D = Y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Y
	D = Y
n:
	if D == 0 {
		goto Z
	}
	a0 = D
aa:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bV
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto X
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM != 0 {
		goto ac
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aO == 0 {
		B = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	B = W
o:
	if B == 0 {
		goto ad
	}
	aQ = B
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bP
af:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if P == 0 {
		w = p
		x = u
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bw) <= uint32(u-p) {
		w = p
		x = u
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if v < p {
		goto ag
	}
	av = v
	aw = p
	ax = u
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	ay = aw - av
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ay
	w = ay
	x = ax
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(x-w) < uint32(Q) {
		goto ai
	}
	z = Q
	U = w
aj:
	if z != 0 {
		goto ak
	}
	aF = U
	aG = 0
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aG + aF
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 0 {
		goto am
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ == 0 {
		A = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = V
	A = V
q:
	if A == 0 {
		goto an
	}
	aL = A
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bN
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
ag:
	au = p - v
	if au != 0 {
		goto aq
	}
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	av = bz
	aw = by
	ax = bx
	goto ah
aq:
	base.MemoryCopy(m, P, v+P, au)
	goto ar
ai:
	R = Q + x
	az = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bA&1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	bD = Fn4993(m, az, R)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	S = bD
at:
	if S == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = S
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = bI
	U = bH
	goto aj
as:
	m.StepsLeft = b - 1
	bB = Fn4985(m, az, R)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = bB
	goto at
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto au
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC == 0 {
		y = T
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = T
	y = T
s:
	if y == 0 {
		goto av
	}
	aE = y
aw:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bF
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto r
au:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	y = aB
	goto s
av:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD == 0 {
		goto ax
	}
	aE = aD
	goto aw
ak:
	if z != 0 {
		goto ay
	}
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = bL
	aG = bM
	goto al
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, bJ+U, bK, z)
	goto az
am:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	A = aI
	goto q
an:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK == 0 {
		goto ap
	}
	aL = aK
	goto ao
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	B = aN
	goto o
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto af
	}
	aQ = aP
	goto ae
W:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aT == 0 {
		C = X
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = X
	C = X
t:
	if C == 0 {
		goto aB
	}
	aV = C
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bT
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn1378(m, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto V
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	C = aS
	goto t
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aU == 0 {
		goto aD
	}
	aV = aU
	goto aC
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	D = aX
	goto n
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aZ == 0 {
		goto ab
	}
	a0 = aZ
	goto aa
i:
	ac = E
	goto A
y:
	if F != 0 {
		goto aE
	}
aF:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ab = b1 - b2
	goto z
aE:
	base.MemoryCopy(m, aa, aa+Z, F)
	goto aF
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a6 = ac
	a7 = a2
	a8 = b3
	goto E
C:
	m.StepsLeft = b - 1
	b5 = Fn4985(m, a4, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	H = b5
	goto D
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ab, d, ac, A, x, ad, B, ae, af, ag, ah, ai, aj, ak, al int32
	var q, am, C, D, l, i, e, j, an, E, ao, ap, F, aq, G, ar int32
	var H, as, I, n, at, au, av, aw, r, ax, ay, az, c, aA, aB, aC int32
	var aD, aE, J, aF, aG, aH, K, aI, f, y, aJ, aK, aL, aM, aN, L int32
	var aO, aP, aQ, N, o, aR, aS, aT, aU, aV, aW, t, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, O, a5, a6, u, a7, z, a8, a9, ba, bb, bc, P int32
	var Q, bd, be, bf, bg, R, bh, S, T, bi, U, bj, V, bk, bl, bm int32
	var g, h, W, X, bn, p, k, bo, bp, Y, bq, s, br, bs, Z, bt int32
	var aa, v int32
	_, _, _, _, _ = aG, a0, a2, a5, be
	w = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	if l3 != 0 {
		goto p
	}
	x = w
q:
	if l0 != 0 {
		goto r
	}
s:
	B = 0
	m.StepsLeft = b - 1
	Fn4474(m, 8390163, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = B
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
p:
	if l2&65536 != 0 {
		goto t
	}
	A = w
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	x = A
	goto q
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = ac
	goto u
v:
	if l2&1 != 0 {
		goto w
	}
	l = l0
	i = w
	e = l2
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	m.StepsLeft = b - 1
	j = Fn3155(m, l, d+12, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto y
	}
	if e&256 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ap != 0 {
		goto h
	}
	F = 0
	m.StepsLeft = b - 1
	Fn3057(m, j, l4, e, 2, 1, 44, 8454173, F)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = F
	k = i
c:
	if k == 0 {
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bo&64 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = bp - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
e:
	if base.B2i32(l3 == 0)|p != 0 {
		v = p
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		goto z
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if br&64 != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = bs - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
i:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa
	v = aa
	goto d
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad != 0 {
		goto v
	}
	goto s
a:
	m.StepsLeft = b
	return 0
w:
	if x != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ai = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	ak = Fn1425(m, l0, ai, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = ak
B:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	if am != 0 {
		p = 0
		k = q
		goto c
	}
	if q != 0 {
		goto C
	}
	C = l0
D:
	if q != 0 {
		goto E
	}
	D = l2
F:
	l = C
	i = q
	e = D
	goto x
A:
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = ag
	goto B
C:
	C = q + 16
	goto D
E:
	D = l2&-16386 | 16384
	goto F
y:
	E = 0
	m.StepsLeft = b - 1
	Fn3054(m, 8611321, l4, e, 21, 8573610, E)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = E
	k = i
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if ar == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(G)+20))
	n = l2 & 2048
	if n != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	av = Fn4987(m, I)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = av
I:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	c = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, ax, l1, e&-9, l3, l4)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3063(m, r)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aE&1 != 0 {
		goto j
	}
	J = 0
	m.StepsLeft = b - 1
	Fn3057(m, j, l4, e, 2, 1, 41, 8443684, J)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn3120(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	W = J
	X = i
K:
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
	p = W
	k = X
	goto c
G:
	H = 0
	m.StepsLeft = b - 1
	Fn3057(m, j, l4, e, 2, 1, 40, 8501867, H)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = H
	k = i
	goto c
H:
	m.StepsLeft = b - 1
	at = Fn5009(m, I)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
	goto I
L:
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	p = g
	k = h
	goto c
b:
	if n == 0 {
		goto L
	}
	W = g
	X = h
	goto K
J:
	if e&8 != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn3063(m, r)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = 0
	h = i
	goto b
M:
	m.StepsLeft = b - 1
	Fn3062(m, r, l4, 8507696)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto N
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	K = 0
	if base.B2i32(l3 == K)|base.B2i32(i == K) != 0 {
		f = i
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI != 0 {
		f = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	f = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if y != 0 {
		goto O
	}
	if n == 0 {
		goto l
	}
P:
	m.StepsLeft = b - 1
	aJ = Fn5009(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = aJ
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = L
	if l4 == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aO|n != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[18]))
	if l4 == aP {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3161(m, c, l4)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	if e&16 != 0 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if R == 0 {
		g = c
		h = f
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bh&1 != 0 {
		g = c
		h = f
		goto b
	}
	S = 97
	m.StepsLeft = b - 1
	T = Fn10588(m, l1, S)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bi == S {
		goto S
	}
	U = 0
T:
	if U == 0 {
		g = c
		h = f
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bj != 0 {
		g = c
		h = f
		goto b
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	m.StepsLeft = b - 1
	bk = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, V, 1, d+8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		g = c
		h = f
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bm
	g = c
	h = f
	goto b
l:
	m.StepsLeft = b - 1
	aM = Fn4987(m, l)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = aM
	goto Q
U:
	m.StepsLeft = b - 1
	Fn4930(m, y)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto l
O:
	if n == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10608(m, y)
	a = m.M
	b = m.StepsLeft
	goto P
R:
	N = int32(uint32(e)>>5) & 1
	o = d + 8
	if o == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if N&2 != 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if aS == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	u = 0
g:
	switch u {
	case 0:
		g = c
		h = f
		goto b
	case 1:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn3057(m, j, l4, e, 2, 1, 6, 8460582, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	be = Fn3120(m, c, 3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = 0
	h = f
	goto b
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(a7)+96))
	if z != 0 {
		goto W
	}
	if n == 0 {
		goto o
	}
X:
	m.StepsLeft = b - 1
	a8 = Fn5009(m, l)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = a8
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+96)) = P
	g = Q
	h = f
	goto b
m:
	u = 2
	goto g
n:
	if N != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	aV = Fn931(m, 0, 2097152)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = aV
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	if t == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aX = Fn3146(m, c, t, -1, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	a2 = Fn3120(m, c, 3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	O = 0
	m.StepsLeft = b - 1
	a5 = Fn3139(m, a4, O, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = 1
	goto g
Z:
	m.StepsLeft = b - 1
	aT = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = aT
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	a0 = Fn3120(m, aZ, 3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	u = 3
	goto g
o:
	m.StepsLeft = b - 1
	bb = Fn4987(m, l)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = bb
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto o
W:
	if n == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn10608(m, z)
	a = m.M
	b = m.StepsLeft
	goto X
S:
	U = T
	goto T
z:
	v = 0
	goto d
}
func Fn3213(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Z, b, r, p, B, n, s, e, C, D, t, f, aa, E, F int32
	var ab, ac, ad, ae, o, af, G, H, u, v, I, ag, J, ah, ai, w int32
	var K, L, h, d, g, i, q, N, k, aj, ak, x, al, am, an, ao int32
	var ap, aq, ar, as, at, l, O, P, Q, R, S, T, au, U, av, aw int32
	var ax, V, W, y, X, z, Y, ay, A, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int64
	_, _ = ab, ah
	j = 0
	Z = m.G0
	b = Z - 224
	m.G0 = b
	r = j
	p = j
	B = -1
	n = j
	s = j
	e = j
	C = j
	D = j
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B != 1 {
		goto g
	}
	h = r
	d = p
	g = n
	i = s
	q = C
	N = D
h:
	if N == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	x = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn154(m, d)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4976(m, d)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4455(m)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 224
	m.StepsLeft = c
	return S
a:
	ax = int32(m.ExcTag)
	aH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = c
	return 0
b:
	goto j
d:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if T&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	U = au - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto b
	}
	if T&128 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	av = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(av)
	m.StepsLeft = c - 1
	Fn4930(m, l)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
c:
	aq = 0
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn159(m, d)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn154(m, d)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn4976(m, d)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = h
	O = d
	P = g
	Q = i
	R = q
	S = 0
	goto d
n:
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn4647(m, b+184)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
g:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(t)
	m.StepsLeft = c - 1
	f = Fn4978(m, l1&-8+24)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	E = f + 16
	if l1 != 0 {
		goto p
	}
q:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+E))) = uint8(F)
	ab = 12715544
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = c - 1
	o = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, 8505480, 2)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ac
	if o == 0 {
		l = f
		O = o
		P = n
		Q = f
		R = t
		S = -1
		goto d
	}
	G = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(G)
	H = 12716208
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)))
	if u == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto t
	}
u:
	H = u + 32
	goto r
p:
	base.MemoryCopy(m, E, l0, l1)
	goto q
v:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	ah = 12716144
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	w = b + 16
	*(*int32)(unsafe.Add(a, _consts[19])) = w
	K = b + 12
	L = 0
	if 0|base.B2i32(K == L) == L {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto v
e:
	goto x
s:
	J = 0
	goto e
t:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I|base.B2i32(ag != 1) != 0 {
		J = I
		goto e
	}
	goto u
y:
	h = f
	d = o
	g = ai
	i = f
	q = t
	N = 0
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	goto y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	k = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn3294(m, d, b+184)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if ak != 0 {
		goto n
	}
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, 8)) = 1
	goto c
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, 8)) = ao
	aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, 0)) = aG
	goto c
m:
	m.StepsLeft = c - 1
	Fn10608(m, l)
	a = m.M
	c = m.StepsLeft
	goto b
k:
	V = int32(aH)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 12
	z = 0
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.B2i32(Y == z)|base.B2i32(X == z) == z {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if A != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn10404(m, y, W)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay == X {
		goto C
	}
	A = 0
D:
	goto A
C:
	A = Y
	goto D
B:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	r = aC
	p = aD
	B = A
	n = aE
	s = aB
	e = aA
	C = az
	D = W
	goto f
}
func Fn3290(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, c, d, ag, H, k, v, w, f, l, ah, ai, n, aj, g int32
	var x, o, I, ak, al, J, am, K, y, L, an, ao, N, ap, h, aq int32
	var ar, as, at, z, au, O, av, aw, ax, ay, az, aA, aB, p, aC, aD int32
	var aE, P, aF, aG, Q, aH, R, aI, aJ, S, A, T, aK, B, aL, aM int32
	var U, i, C, D, E, q, aN, aO, aP, aQ, V, aR, aS, aT, r, aU int32
	var aV, aW, W, aX, aY, X, aZ, a0, a1, a2, Y, a3, a4, a5, s, a6 int32
	var a7, a8, Z, a9, ba, bb, bc, bd, be, bf, bg, t, bh, bi, bj, aa int32
	var bk, F, bl, bm, ab, bn, bo, j, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, u, by, bz, bA, ac, bB, ad, ae, G int32
	_, _, _, _, _ = aw, aP, a1, bb, bt
	e = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag == 2 {
		goto o
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aM&4 != 0 {
		G = 0
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = e
	C = 8
	D = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == i {
		ad = e
		goto k
	}
	E = l0 + D
	q = E + 56
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(i) < uint32(aO) {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = aY + C
	m.StepsLeft = b - 1
	aZ = Fn799(m, c, X-8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto r
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ba == 11 {
		goto s
	}
m:
	F = E + 48
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	ab = E + 52
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if bo&2 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	j = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 778
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bq
l:
	i = i + 1
	C = C + 20
	D = D + 16
	goto p
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return G
n:
	G = 0 - ae
	goto d
c:
	ae = base.B2i32(uint32(k) < uint32(H))
	goto n
k:
	G = 0 - ad
	goto d
e:
	ad = base.B2i32(uint32(i) < uint32(U))
	goto k
t:
	bt = 12716208
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	bw = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn682(m, bw, k+1, 8587498, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bv
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	if by == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bA == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if bB == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = 12716576
f:
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = e
	v = e
	w = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == H {
		ae = e
		goto n
	}
	f = l0 + w
	l = f + 56
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+68))
	n = ai + v
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if aj != 64 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(n+8)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x&255 == 11 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(f+52))) = aK
	if x&65280 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
b:
	k = k + 1
	v = v + 28
	w = w + 16
	goto u
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	I = o & 1
	if I != 0 {
		goto w
	}
	J = o
x:
	if J != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+36))
	y = K
	L = K & 1
z:
	if L != 0 {
		goto A
	}
	N = y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = N + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq != 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if O&65280 != 0 {
		goto D
	}
E:
	aw = 12716208
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aA = Fn3201(m, c, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	if aC == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE == 1 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if aF == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = P
	*(*int32)(unsafe.Add(a, uint32(p))) = 12716576
g:
	if aA == -1 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = S
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(f+52))) = T
	if A&65280 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	goto b
w:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
	goto x
y:
	y = o
	L = I
	goto z
a:
	m.StepsLeft = b
	return 0
A:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+y)))
	N = ao
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f+48))) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	*(*int32)(unsafe.Add(a, uint32(f+52))) = ar
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = av + 1
	goto E
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aG == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
q:
	aP = 12716208
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	aS = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn682(m, aS, i+1, 8587498, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW == 1 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aX == 149 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = W
	*(*int32)(unsafe.Add(a, uint32(r))) = 12716576
h:
	goto e
r:
	a1 = 12716208
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	a4 = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn682(m, a4, i+1, 8483357, Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a3
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a6 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a8 == 1 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if a9 == 149 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = Z
	*(*int32)(unsafe.Add(a, uint32(s))) = 12716576
i:
	goto e
s:
	bb = 12716208
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bc
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bf = Fn3201(m, c, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	if bh == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if bk == 149 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = aa
	*(*int32)(unsafe.Add(a, uint32(t))) = 12716576
j:
	if bf == -1 {
		goto e
	}
	goto m
	goto m
}
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, f, aD, x, aE, aF, p, U, V, aG, aH, c, aI, W, aJ, X int32
	var e, Y, aK, aL, r, aM, s, aN, aO, j, aP, y, aQ, aR, d, z int32
	var aS, aT, aU, aV, k, Z, aW, aX, aa, ab, aY, A, B, ac, aZ, ad int32
	var C, ae, t, u, a0, af, a1, a2, ag, D, ah, E, F, ai, a3, a4 int32
	var a5, aj, ak, a6, a7, G, al, a8, l, a9, ba, bb, bc, H, bd, be int32
	var I, am, bf, J, bg, an, bh, bi, bj, ao, K, L, bk, bl, bm, g int32
	var bn, bo, N, bp, bq, br, bs, bt, ap, bu, O, bv, h, bw, bx, v int32
	var P, by, aq, bz, q, bA, Q, bB, bC, R, ar, bD, n, bE, bF, bG int32
	var bH, as, bI, bJ, bK, bL, bM, bN, i, bO, at, au, av, aw, bP, S int32
	var ax, bQ, w, bR, ay, bS, o, bT, az, bU, bV, bW, bX, T, bY, aA int32
	var bZ, aB, b0, b1, b2 int32
	var b3 int64
	_, _ = aU, ba
	aC = m.G0
	f = aC - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aE == 12 {
		goto r
	}
	p = x
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aG == 0 {
		goto t
	}
	c = V
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch aI - 8 {
	case 0:
		X = p
		goto e
	default:
	case 2:
		goto v
	}
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, p, bi, l1, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
x:
	i = 12715888
f:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	at = 0
	if base.B2i32(bO == at)|base.B2i32(i == at) != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if au&65280 == 0 {
		w = i
		goto g
	}
	if au&255 == 10 {
		goto y
	}
	S = i
z:
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bQ + 1
	w = S
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = l0 + bR
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(ay))) = b3
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bT - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az == 0 {
		goto A
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bV&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
d:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = l0 + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if bY == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn4646(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return b2 + 56
r:
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	p = aF
	goto s
t:
	m.StepsLeft = b - 1
	Fn3270(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		c = 12715888
		goto u
	}
a:
	m.StepsLeft = b
	return 0
c:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bG == 10 {
		goto B
	}
	as = c
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bF, as, bI+bJ)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	i = bM
	goto f
i:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bn == 0 {
		h = g
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bo == 10 {
		goto D
	}
	O = g
E:
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bv
	h = O
j:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw == 10 {
		goto F
	}
	v = c
G:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	by = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if aq&65280 == 0 {
		q = h
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bz + 1
	q = h
k:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bA == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + bC
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	if ar&65280 == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 1
	goto b
l:
	L = ao + e
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bk == 0 {
		n = e
		goto c
	}
	if K == 0 {
		g = L
		goto i
	}
	m.StepsLeft = b - 1
	bl = Fn3489(m, K, L, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	i = bl
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aK + aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y != aM {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto H
	}
	if s < 0 {
		goto I
	}
	if s&4 == 0 {
		n = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if bg&33554431 != 0 {
		goto J
	}
	an = 0
K:
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = bh
	K = an
	goto l
v:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if aJ != 8 {
		goto w
	}
	X = W + 8
	goto e
H:
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = s
	K = aN
	goto l
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aP) {
		goto L
	}
	d = e
	z = Y
M:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if aS != 0 {
		goto m
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aT&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto N
	}
O:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	if a3 != 0 {
		n = d
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a4&128 == 0 {
		n = d
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a5 == 10 {
		goto P
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 == 0 {
		l = c
		goto n
	}
	G = c
Q:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
	l = G
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	ba = Fn4539(m, a9, j, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bc == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + be
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if am&65280 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bf + 1
	goto b
L:
	m.StepsLeft = b - 1
	y = Fn4378(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if y == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d = y
	z = aR
	goto M
N:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Z) {
		goto R
	}
	A = k
S:
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(ac|aZ)<<2)))
	if ad == -1 {
		goto o
	}
	C = ad + B
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == j {
		E = C
		goto p
	}
	t = C
	u = ae
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(a0 != ac) != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if af != a1 {
		goto q
	}
	m.StepsLeft = b - 1
	a2 = Fn10583(m, u+16, j+16, af)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		E = t
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag == -1 {
		goto o
	}
	D = ag + B
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != j {
		t = D
		u = ah
		goto T
	}
	E = D
p:
	F = E
U:
	if F != 0 {
		g = F
		goto i
	}
	goto O
R:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aW&64 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z - 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = aX
W:
	m.StepsLeft = b - 1
	ab = Fn4533(m, aa)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	A = ab
	goto S
V:
	aa = k
	goto W
o:
	F = 0
	goto U
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = aj + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if a6 != 0 {
		G = ak
		goto Q
	}
	l = ak
	goto n
J:
	an = J
	goto K
D:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bp != 0 {
		goto X
	}
	ap = N + 8
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if bu == 0 {
		h = ap
		goto j
	}
	O = ap
	goto E
X:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	bs = Fn3273(m, g, c, 8, int32(uint32(br)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = bs
	goto k
F:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bx + 8
	goto G
B:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bH + 8
	goto C
y:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = av + 8
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if bP == 0 {
		w = aw
		goto g
	}
	S = aw
	goto z
A:
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, az, f, aA, q, T, U, aB, aC, c, aD, V, aE, W, e, X int32
	var aF, aG, r, aH, s, aI, aJ, j, aK, x, aL, aM, d, y, aN, aO int32
	var aP, aQ, k, Y, aR, aS, Z, aa, aT, z, A, ab, aU, ac, B, ad int32
	var t, u, aV, ae, aW, aX, af, C, ag, D, E, ah, aY, aZ, a0, ai int32
	var aj, a1, a2, F, ak, a3, l, a4, a5, a6, a7, G, a8, a9, H, al int32
	var ba, I, bb, am, bc, bd, be, an, J, K, bf, bg, bh, g, bi, bj int32
	var L, bk, bl, bm, bn, bo, ao, bp, N, bq, h, br, bs, v, O, bt int32
	var ap, bu, p, bv, P, bw, bx, Q, aq, by, n, bz, bA, bB, bC, ar int32
	var bD, bE, bF, bG, bH, bI, i, bJ, as, at, au, av, bK, R, aw, bL int32
	var w, bM, ax, bN, o, bO, ay, bP, bQ, bR, bS int32
	var bT int64
	_, _ = aP, a5
	S = 0
	az = m.G0
	f = az - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aA
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aB == S {
		goto q
	}
	c = U
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aD - 8 {
	case 0:
		W = q
		goto e
	default:
	case 2:
		goto s
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3488(m, q, bd, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
u:
	i = 12715888
f:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	as = 0
	if base.B2i32(bJ == as)|base.B2i32(i == as) != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at&65280 == 0 {
		w = i
		goto g
	}
	if at&255 == 10 {
		goto v
	}
	R = i
w:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
	w = R
g:
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = l0 + bM
	bN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(ax))) = bT
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = bO - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bQ&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
d:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bS + 56
q:
	m.StepsLeft = b - 1
	Fn3270(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		c = 12715888
		goto r
	}
a:
	m.StepsLeft = b
	return 0
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB == 10 {
		goto y
	}
	ar = c
z:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bA, ar, bD+bE)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = bH
	goto f
h:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bi == 0 {
		h = g
		goto i
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj == 10 {
		goto A
	}
	N = g
B:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bq
	h = N
i:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if br == 10 {
		goto C
	}
	v = c
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if ap&65280 == 0 {
		p = h
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bu + 1
	p = h
j:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bv == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + bx
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if aq&65280 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = by + 1
	goto b
k:
	K = an + e
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bf == 0 {
		n = e
		goto c
	}
	if J == 0 {
		g = K
		goto h
	}
	m.StepsLeft = b - 1
	bg = Fn3489(m, J, K, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = bg
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aF + aG
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if X != aH {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto E
	}
	if s < 0 {
		goto F
	}
	if s&4 == 0 {
		n = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if bb&33554431 != 0 {
		goto G
	}
	am = 0
H:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	an = bc
	J = am
	goto k
s:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aE != 8 {
		goto t
	}
	W = V + 8
	goto e
E:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = s
	J = aI
	goto k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aK) {
		goto I
	}
	d = e
	y = X
J:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if aN != 0 {
		goto l
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aO&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aP = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	if aY != 0 {
		n = d
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aZ&128 == 0 {
		n = d
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0 == 10 {
		goto M
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a2 == 0 {
		l = c
		goto m
	}
	F = c
N:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	l = F
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a5 = Fn4539(m, a4, j, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + a9
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if al&65280 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	goto b
I:
	m.StepsLeft = b - 1
	x = Fn4378(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if x == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d = x
	y = aM
	goto J
K:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Y) {
		goto O
	}
	z = k
P:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A+(ab|aU)<<2)))
	if ac == -1 {
		goto n
	}
	B = ac + A
	ad = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ad == j {
		D = B
		goto o
	}
	t = B
	u = ad
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(aV != ab) != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ae != aW {
		goto p
	}
	m.StepsLeft = b - 1
	aX = Fn10583(m, u+16, j+16, ae)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		D = t
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if af == -1 {
		goto n
	}
	C = af + A
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ag != j {
		t = C
		u = ag
		goto Q
	}
	D = C
o:
	E = D
R:
	if E != 0 {
		g = E
		goto h
	}
	goto L
O:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aR&64 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y - 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Z = aS
T:
	m.StepsLeft = b - 1
	aa = Fn4533(m, Z)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	z = aa
	goto P
S:
	Z = k
	goto T
n:
	E = 0
	goto R
M:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ai + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a1 != 0 {
		F = aj
		goto N
	}
	l = aj
	goto m
G:
	am = I
	goto H
A:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bk != 0 {
		goto U
	}
	ao = L + 8
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if bp == 0 {
		h = ao
		goto i
	}
	N = ao
	goto B
U:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	bn = Fn3273(m, g, c, 8, int32(uint32(bm)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = bn
	goto j
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bs + 8
	goto D
y:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bC + 8
	goto z
v:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = au + 8
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if bK == 0 {
		w = av
		goto g
	}
	R = av
	goto w
x:
	m.StepsLeft = b - 1
	Fn4646(m, o)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3654(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, f, c, d, aq, s, ar, as, z, A, at, au, B, av, C, p int32
	var aw, D, ax, ay, az, aA, aB, aC, E, F, j, aD, t, q, k, aE int32
	var aF, G, aG, aH, H, u, I, aI, J, l, K, L, N, O, P, Q int32
	var R, S, T, aJ, U, v, V, W, w, aK, aL, X, Y, aM, Z, aN int32
	var aO, aP, aa, aQ, ab, aR, aS, aT, ac, n, ad, aU, ae, aV, af, aW int32
	var aX, ag, aY, aZ, a0, a1, g, a2, ah, a3, ai, a4, aj, a5, ak, al int32
	var a6, h, i, a7, o, a8, am, a9, ba, bb, bc, bd, e, x, be, bf int32
	var bg, an, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, y int32
	var bu, ao, r int32
	var bv int64
	_, _, _, _, _ = bd, bi, bk, bo, bq
	ap = m.G0
	f = ap - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&536872960 == 0 {
		goto h
	}
	if s&2048 != 0 {
		goto l
	}
	z = s
m:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A|base.B2i32(z&536870912 == 0) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3249(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	B = au
o:
	if B == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if av&64 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = C - 48
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	D = aw - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if D == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C-44)))
	if ay&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, p)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
s:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac != 0 {
		goto t
	}
u:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aY&8 != 0 {
		goto v
	}
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a1 == 0 {
		h = l0
		i = l1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai == 26 {
		goto y
	}
	ak = g
	al = ai
z:
	if al&-1008 != 0 {
		h = l0
		i = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, ak)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = l0
	i = l1
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a7&32 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	am = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ba&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if bc&4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = c
e:
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	if bt != 0 {
		goto C
	}
	r = i + 28
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return r
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	if aa != 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ab = aQ
F:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if aS == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	goto s
l:
	m.StepsLeft = b - 1
	Fn3247(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(d)+4))
		z = as
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	B = A
	goto o
p:
	m.StepsLeft = b - 1
	Fn4369(m, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	E = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aD) < uint32(j) {
		goto I
	}
	if F&256 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + j*28
g:
	U = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(j) < uint32(U) {
		goto J
	}
K:
	w = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if w&1 != 0 {
		goto L
	}
	X = w
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	if Y == 1720 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO | 131072
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = Z
	i = aN
	goto b
I:
	if F&262144 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aE&1 == 0 {
		goto O
	}
P:
	G = t << 4
	aG = *(*int32)(unsafe.Add(a, uint32(q)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+60))
	H = aG + aH
	if k == H {
		goto Q
	}
	l = c + G
	K = 0
	L = k - t
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = l + (H-k)<<4
	O = 40
	P = l + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = Q
	R = 32
	bv = *(*int64)(unsafe.Add(a, uint32(l+R)))
	*(*int64)(unsafe.Add(a, uint32(N+R))) = bv
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	S = K | Q
	T = L + 1
	if T != 0 {
		l = l - 16
		K = S
		L = T
		goto R
	}
	if S&65280 == 0 {
		goto i
	}
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ | 524288
i:
	goto g
O:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + k*28
	goto P
Q:
	u = c + G + 41
	I = k - t
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aI != 0 {
		goto S
	}
	J = I + 1
	if J != 0 {
		u = u - 16
		I = J
		goto T
	}
	goto i
J:
	v = j<<4 + c + 56
	V = j - U
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	W = V + 1
	if W != 0 {
		v = v + 16
		V = W
		goto U
	}
	goto K
L:
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+w)))
	X = aL
	goto M
N:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aM | 1
	goto f
E:
	ab = aa
	goto F
G:
	m.StepsLeft = b - 1
	Fn3279(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto H
t:
	n = c + 48
	ad = ac
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if aU == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aV - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
j:
	ag = ad - 1
	if ag != 0 {
		n = n + 16
		ad = ag
		goto V
	}
	goto u
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4646(m, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = l0
	i = l1
	goto b
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if a4&2 == 0 {
		h = l0
		i = l1
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	al = a5
	goto z
A:
	m.StepsLeft = b - 1
	Fn4369(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
B:
	bd = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[25])) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[30])) = bf
	*(*int32)(unsafe.Add(a, _consts[29])) = x
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = bg - e
	if an == 16384 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, _consts[31]))
	if 31 < uint32(bm) {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, _consts[32]))
	if an == bn {
		bo = 12717308
		bp = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
		*(*int32)(unsafe.Add(a, _consts[33])) = e
		bq = 12717312
		br = *(*int32)(unsafe.Add(a, _consts[31]))
		*(*int32)(unsafe.Add(a, _consts[31])) = br + 1
		goto e
	}
k:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
W:
	bh = *(*int32)(unsafe.Add(a, _consts[34]))
	if 31 < uint32(bh) {
		goto k
	}
	bi = 12717316
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int32)(unsafe.Add(a, _consts[35])) = e
	bk = 12717320
	bl = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bl + 1
	goto e
C:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if bu == 149 {
		r = y
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = y
	ao = 12716576
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	r = ao
	goto f
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, d, y, c, f, Z, aa, q, ab, ac, z, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, A, am, an, ao, ap, aq, r, ar, B, as int32
	var at, s, au, av, aw, ax, C, ay, az, aA, aB, aC, aD, k, g, D int32
	var E, F, aE, G, aF, H, aG, aH, h, aI, aJ, aK, I, aL, aM, i int32
	var aN, J, K, L, aO, t, N, aP, o, aQ, aR, l, O, aS, aT, u int32
	var v, aU, P, aV, aW, Q, aX, aY, n, aZ, a0, R, S, a1, T, w int32
	var a2, a3, a4, a5, U, p, a6, a7 int32
	var j, V, x, W float64
	var a8, a9 int64
	X = m.G0
	e = X - 48
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = l3 + Y
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch y - 6 {
	case 0:
		goto o
	case 1:
		n = l0
		goto h
	case 2:
		goto p
	default:
	}
	if y != 0 {
		n = l0
		goto h
	}
	m.StepsLeft = b - 1
	Fn3264(m, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	n = 12715888
h:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aZ == 0 {
		goto q
	}
r:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if R == 10 {
		goto s
	}
	T = n
	w = R
t:
	switch w {
	case 0:
		U = 8510066
		goto i
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	a5 = Fn667(m, w)
	a = m.M
	b = m.StepsLeft
	p = a5
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456950, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn3262(m, f, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3263(m, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 12715888
z:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	m.StepsLeft = b - 1
	i = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, I, 0, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if i != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
c:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = aW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Z {
	case 0:
		goto C
	case 1, 2, 3, 5:
		goto D
	case 4:
		goto E
	case 6:
		goto F
	default:
		goto x
	case 10:
		goto G
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
k:
	m.StepsLeft = b - 1
	Fn3262(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = 0
	if g < E {
		goto H
	}
	F = g + 1
I:
	if uint32(D) < uint32(F) {
		goto J
	}
	if g < 0 {
		goto K
	}
	G = g
L:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+G+16))))
	H = aF<<2 + 12714112
M:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = k
	g = k
	goto l
E:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	k = aD
	goto d
N:
	m.StepsLeft = b - 1
	aB = Fn4660(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = aB
	goto d
G:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aA + 8
	goto B
f:
	if s&64 == 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8588507, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ax - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = at
	goto f
C:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn3263(m, l3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&64 != 0 {
		s = r
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		s = r
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
F:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+43)) = uint8(aa)
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < ab {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	z = 0
	m.StepsLeft = b - 1
	ad = Fn4653(m, q+16, ac, e+44, z, 1, z, e+43)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 4 {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if af != 1 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 == 0 {
		goto S
	}
T:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715382, e+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	A = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = an
	goto l
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	goto T
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
	goto R
O:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	goto P
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 5 {
		goto N
	}
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		k = 0
		goto d
	}
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) == 0 {
		k = base.I32_trunc_sat_f64_s(j)
		goto d
	}
	V = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), V)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto U
	}
	W = x
V:
	k = base.I32_trunc_sat_f64_u(W)
	goto d
U:
	W = base.F64_add(base.F64_ceil(x), V)
	goto V
H:
	F = E - g
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8603445, e+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 12714048
	goto M
K:
	G = g + D
	goto L
y:
	I = l1
	goto z
A:
	if i != d {
		goto W
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aR != 10 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O == 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O - 1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if P&65280 == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
	goto c
W:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J&65280 == 0 {
		o = i
		goto n
	}
	if J&255 == 10 {
		goto Y
	}
	t = i
Z:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	o = t
n:
	a8 = *(*int64)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d))) = a8
	goto c
Y:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = K + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if aO == 0 {
		o = L
		goto n
	}
	t = L
	goto Z
X:
	a9 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(d))) = a9
	m.StepsLeft = b - 1
	Fn4974(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn3263(m, l3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto r
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	w = a1
	goto t
i:
	p = U
	goto e
v:
	U = 8535465
	goto i
u:
	p = 8542427
	goto e
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p = a4 + 16
	goto e
}
func Fn3803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, au, c, aa, l, F, G, av, aw, ax, ay, az, j, x, aA int32
	var aB, aC, aD, h, aE, aF, aG, aH, ab, H, aI, aJ, e, aK, aL, aM int32
	var aN, I, J, aO, K, aP, aQ, y, L, aR, aS, aT, z, aU, aV, aW int32
	var t, aX, ac, aY, aZ, n, a0, a1, a2, a3, a4, ad, a5, a6, a7, a8 int32
	var k, u, a9, ba, bb, bc, bd, o, g, ae, be, bf, p, bg, bh, i int32
	var N, O, bi, A, af, v, bj, P, Q, ag, ah, q, B, bk, bl, ai int32
	var r, bm, bn, bo, bp, bq, f, aj, br, bs, R, S, bt, ak, T, al int32
	var C, D, bu, am, bv, bw, an, U, ao, V, W, bx, by, s, bz, bA int32
	var bB, ap, bC, aq, bD, ar, as, E, bE, bF, X, bG, Y, bH, bI, Z int32
	var w int32
	var bJ int64
	_, _ = aB, br
	at = m.G0
	d = at - 48
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + au
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aa - 7 {
	case 0:
		k = l0
		goto k
	default:
		j = l0
		x = aa
	case 3:
		goto w
	}
x:
	switch x - 6 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if uint32(x) <= 2 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 == 0 {
		goto B
	}
	p = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch bg - 4 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	m.StepsLeft = b - 1
	bn = Fn3266(m, g, p, d+32, l4)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	switch bn - 4 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a9) < 2 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	ba = Fn4533(m, u)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bc&64 != 0 {
		o = k
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bd - 1
	o = k
	goto c
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if G == 7 {
		k = F
		goto k
	}
	if 2 < uint32(G) {
		j = F
		x = G
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if av == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aw = Fn3267(m, l)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
J:
	m.StepsLeft = b - 1
	ay = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
		o = F
		goto c
	}
a:
	m.StepsLeft = b
	return
z:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	if l1 == 0 {
		goto l
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 12715888
m:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	m.StepsLeft = b - 1
	e = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, H, 2, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if e == 12715888 {
		goto K
	}
	if e == 0 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 10 {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU != 1 {
		t = e
		goto g
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(e))) = bJ
	m.StepsLeft = b - 1
	Fn4974(m, z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = e
g:
	if t == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
h:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = aX - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
y:
	if l1 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aB = Fn4351(m, l1, 2, l4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3246(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
M:
	m.StepsLeft = b - 1
	Fn3469(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto N
l:
	if l2 != 1 {
		H = l1
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aH == 1 {
		goto O
	}
	ab = 0
P:
	H = l1 + ab
	goto m
O:
	ab = 16
	goto P
K:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8426271, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
L:
	if I == 0 {
		goto n
	}
	if e == c {
		y = e
		L = I
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if K&65280 == 0 {
		y = c
		L = K
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = c
	L = aQ
o:
	if L&255 == 8 {
		t = y
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8426271, d+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	t = y
	goto g
A:
	if x == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	n = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	if a1 != 2 {
		o = j
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		o = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, n)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l1 == 0 {
		goto p
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a6 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3263(m, l4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
Q:
	m.StepsLeft = b - 1
	Fn3264(m, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto R
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto b
B:
	m.StepsLeft = b - 1
	ae = Fn4551(m, g, 12715888)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ae != 0 {
		w = ae
		goto e
	}
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
q:
	if Z != 0 {
		w = Z
		goto e
	}
	goto I
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bz&4 != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = aq + (bD|s)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		goto U
	}
	E = as + aq
	bE = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if s == bE {
		goto V
	}
r:
	ar = E + 12
	goto T
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aj == 0 {
		goto W
	}
	R = aj
X:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(S+(bt|R)<<2)))
	if ak == -1 {
		goto s
	}
	T = ak + S
	al = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if al == f {
		V = T
		goto t
	}
	C = T
	D = al
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(bu != R) != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am != bv {
		goto u
	}
	m.StepsLeft = b - 1
	bw = Fn10583(m, D+16, f+16, am)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		V = C
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if an == -1 {
		goto s
	}
	U = an + S
	ao = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if ao != f {
		C = U
		D = ao
		goto Y
	}
	V = U
t:
	W = V
Z:
	if W != 0 {
		w = W
		goto e
	}
	m.StepsLeft = b - 1
	bx = Fn3255(m, g, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Z = bx
	goto q
F:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bm + 8
	goto C
E:
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	N = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < N {
		f = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N <= 47 {
		goto aa
	}
ab:
	A = i + 16
	af = d + 44
	v = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	P = base.B2i32(bj == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(A+P))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		r = v
		goto d
	}
	ag = O - P
	ah = 10
	if base.B2i32(ah < ag)|base.B2i32(ag == ah)&base.B2i32(51 <= Q) != 0 {
		r = v
		goto d
	}
	q = Q - 48
	B = P + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	if O == B {
		goto ad
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	ai = (bl - 48) & 255
	if 9 < uint32(ai) {
		r = v
		goto d
	}
	q = q*10 + ai
	B = B + 1
	goto ac
D:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bh
	goto i
aa:
	if N != 45 {
		f = i
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((bi-58)&255) < 246 {
		f = i
		goto f
	}
	goto ab
ae:
	if r != 0 {
		goto i
	}
	f = i
	goto f
d:
	goto ae
ad:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 45 {
		goto af
	}
	if q < 0 {
		r = v
		goto d
	}
ag:
	r = 1
	goto d
af:
	if q-1 < 0 {
		r = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0 - q
	goto ag
G:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bq
	goto i
H:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = bp
	goto f
W:
	m.StepsLeft = b - 1
	br = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = bs
	goto X
s:
	W = 0
	goto Z
j:
	m.StepsLeft = b - 1
	bH = Fn3253(m, g, Y)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Z = bH
	goto q
S:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bA) <= uint32(s) {
		Y = s
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = bB + s<<4
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bC == 0 {
		Y = s
		goto j
	}
	w = ap
	goto e
ah:
	if X != 0 {
		w = X
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = bG
	goto j
v:
	goto ah
U:
	X = 0
	goto v
V:
	bF = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bF == 0 {
		X = E
		goto v
	}
	goto r
	goto r
}
func Fn4655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, e, g, C, D, E, k, F, G, H, I, o, J, K, p int32
	var L, N, r, O, l, P, Q, h, R, S, T, U, V, s, W, i int32
	var t, n, X, u, Y, Z, aa, ab, ac, v, ad, ae, w, af, ag, ah int32
	var ai, aj, ak, al, x, y, am, an, ao, c int32
	var d, z, q, A, j float64
	f = 0
	B = m.G0
	e = B - 32
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	g = l0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 3 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4, 6:
		goto o
	case 5:
		goto p
	case 7:
		goto q
	default:
		c = f
	}
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
k:
	c = 1
	goto a
o:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ao)
	c = f
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	c = an
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = x + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if am != 4 {
		g = y
		goto j
	}
	goto r
p:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, w, e+8, 4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != -1 {
		goto s
	}
d:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ak)
	c = f
	goto a
n:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(I)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if J <= 57 {
		goto t
	}
u:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(N)
	c = f
	goto a
m:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto v
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto w
	}
	k = base.I32_trunc_sat_f64_s(d)
e:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(k)) == 0 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if G == 0 {
		c = k
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	c = k
	goto a
v:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		k = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	z = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto z
	}
	A = q
A:
	k = base.I32_trunc_sat_f64_u(A)
	goto e
z:
	A = base.F64_add(base.F64_ceil(q), z)
	goto A
x:
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto y
B:
	r = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if O != 1 {
		i = r
		goto f
	}
	if p == 4 {
		h = r
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		h = l
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	h = l
g:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8589459, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	if S == 0 {
		i = h
		goto f
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(T)
	if h == 0 {
		c = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		c = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	s = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = f
	goto a
t:
	K = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	p = Fn4653(m, o+16, K, e+28, e+8, 1, 0, e+27)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if p != 0 {
		goto B
	}
	goto u
f:
	if p == 4 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		n = 0
		goto h
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto C
	}
	t = -2147483648
D:
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		n = t
		goto h
	}
	n = base.I32_trunc_sat_f64_s(j)
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	if base.F64_eq(j, base.F64_convert_i32_s(n)) != 0 {
		goto i
	}
	if i != 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	u = X
F:
	m.StepsLeft = b - 1
	Fn4658(m, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z == 0 {
		goto i
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aa)
i:
	if i == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ac - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = ae
	goto a
C:
	t = 2147483647
	goto D
E:
	u = i
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = al
	goto a
s:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if aj == 0 {
		goto G
	}
	goto d
	goto d
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, au, L, n, av, i, N, aw, ax, c, ay, h, az, o int32
	var O, aA, t, P, aB, Q, aC, R, S, aD, T, aE, aF, U, aG, aH int32
	var V, aI, W, aJ, X, aK, Y, Z, aa, g, aL, ab, u, v, aM, f int32
	var aN, aO, w, x, p, y, aP, z, A, B, ac, ad, ae, C, af, D int32
	var ag, aQ, aR, aS, aT, ah, aU, ai, aV, aW, aX, aY, aZ, E, aj, a0 int32
	var a1, F, ak, a2, a3, q, G, a4, e, a5, a6, al, a7, j, am, an int32
	var ao, a8, a9, r, s, ba, H, bb, bc, I, J, ap, bd, aq, be, ar int32
	var as, bf, K, bg, at, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	_ = aS
	k = m.G0
	d = k + -64
	m.G0 = d
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) < uint32(au) {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto h
	}
	if l3 == 32 {
		goto q
	}
	m.StepsLeft = b - 1
	a1 = Fn244(m, E, 8491935, 23, 0)
	a = m.M
	b = m.StepsLeft
	F = a1
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	q = a3
	G = a2 << 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if a4 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != l2 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	al = Fn4503(m, 12621112, a6)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	j = a7
u:
	if j == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = l3 & am
	if an|F == 0 {
		goto v
	}
	if am&128 == 0 {
		goto w
	}
x:
	if an == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if as == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	K = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, e, l3, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	if F == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
c:
	at = 16
	q = q + at
	G = G - at
	goto s
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1+12+l<<2)))
	n = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(n) < uint32(av) {
		goto A
	}
	l = l + 1
	goto o
b:
	n = n + 1
	goto z
i:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8415242, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8621369, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8407503, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8415181, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i = *(*int32)(unsafe.Add(a, uint32(L+12+n<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N != 0 {
		goto E
	}
F:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	c = Fn4794(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn4729(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	O = Fn4503(m, 12621112, h)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	t = aA
H:
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = aB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto e
	}
	if P&128 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	if t == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if R&l3|base.B2i32(l4&R == 0) != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&64 != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto b
	}
	if S&128 == 0 {
		goto l
	}
	goto i
E:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aw == 3 {
		goto D
	}
	goto F
a:
	m.StepsLeft = b
	return
G:
	t = 0
	goto H
I:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
l:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
k:
	aE = *(*int32)(unsafe.Add(a, _consts[37]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	U = int32(uint32(aF)>>30) & 2
	if o != 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aS = Fn249(m, l0, c, 0, U, l2, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah&64 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto b
	}
	if ah&128 != 0 {
		goto i
	}
	goto l
J:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	V = Fn249(m, l0, c, aG, U, l2, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&64 != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	if W&128 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	Y = V + 32
	Z = 0
	aa = Z
	g = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aL) <= uint32(g) {
		goto b
	}
	ab = o + 12 + g<<2
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if v == 258 {
		goto C
	}
	if v == 549 {
		goto M
	}
	if aa&1 != 0 {
		goto B
	}
	ag = ab
N:
	m.StepsLeft = b - 1
	Fn4784(m, V+g*24+40, ag, 1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aa = base.B2i32(v == 549)
	g = g + 1
	goto L
K:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
M:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aN&64 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(Y+g*24))) = f
	w = g
	x = Y
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		ag = u + 12
		goto N
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	if p == 0 {
		goto m
	}
	if f == p {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != aP {
		goto m
	}
	z = 0
	if y == z {
		D = z
		goto n
	}
	A = p + 16
	B = f + 16
	ac = y
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ad == ae {
		goto S
	}
	D = ad - ae
n:
	if D == 0 {
		goto j
	}
m:
	w = w - 1
	x = x + 24
	goto Q
O:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
	goto P
S:
	C = 1
	af = ac - C
	if af != 0 {
		A = A + C
		B = B + C
		ac = af
		goto R
	}
	D = z
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = K
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8625854, k+-16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bo
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8583141, k+-32)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	bh = Fn247(m, l3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bk = Fn247(m, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8694190, k+-48)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d - -64
	m.StepsLeft = b
	return
q:
	aj = 1
	m.StepsLeft = b - 1
	a0 = Fn244(m, E, 8491935, 23, l2-aj+aj)
	a = m.M
	b = m.StepsLeft
	F = a0
	goto r
t:
	j = 0
	goto u
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	r = a9
	s = a8 << 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if ba == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == e {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bb != bc {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == J {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ap != bd {
		goto d
	}
	aq = 16
	m.StepsLeft = b - 1
	be = Fn10583(m, I+aq, J+aq, ap)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto g
	}
d:
	ar = 16
	r = r + ar
	s = s - ar
	goto U
V:
	if s != 0 {
		goto T
	}
	goto x
g:
	goto V
}
func Fn4855(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, d, j, g, Z, aa, aV, ab, ac, aW, ad, ae, aX, t, u, aY int32
	var aZ, p, af, v, w, a0, ag, a1, e, ah, k, a2, a3, ai, a4, x int32
	var aj, a5, a6, l, n, a7, ak, a8, a9, ba, bb, c, bc, bd, al, be int32
	var bf, am, h, bg, bh, bi, y, q, z, bj, bk, f, A, o, bl, an int32
	var B, C, D, ao, ap, aq, E, ar, F, as, at, G, H, I, J, bm int32
	var bn, au, av, K, bo, aw, ax, ay, L, N, O, P, bp, bq, az, aA int32
	var Q, R, aB, S, br, aC, T, U, V, aD, aE, aF, W, aG, X, r int32
	var bs, bt, bu, aH, i, bv, aI, Y, aJ, s, aK, bw, bx, by, bz, aL int32
	var bA, bB, aM, aN, bC, aO, bD, bE, aP, bF, aQ, bG, bH, bI, bJ, aR int32
	var bK, bL, bM, bN, bO, aS, bP, bQ, bR, aT, bS, bT, bU, bV int32
	_ = bh
	aU = m.G0
	d = aU - 80
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	switch g - 2 {
	case 0:
		goto r
	case 1:
		goto h
	case 2:
		goto s
	default:
	}
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	if Z != 0 {
		p = Z
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = aa
	t = aa
	u = 12715616
i:
	m.StepsLeft = b - 1
	Fn4504(m, t, 8, 2811, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	p = aZ
e:
	af = j + 16
	v = l0 + 12
	w = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(a0) {
		goto u
	}
	m.G0 = d + 80
	m.StepsLeft = b
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
	if ad != 0 {
		p = ad
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ae
	t = ae
	u = 12715624
	goto i
r:
	ab = *(*int32)(unsafe.Add(a, _consts[41]))
	if ab != 0 {
		p = ab
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		*(*int32)(unsafe.Add(a, _consts[41])) = ac
		t = ac
		u = 12715620
		goto i
	}
a:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32((g-1)&65535<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8541585, d)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553216, d+32)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah != 0 {
		goto x
	}
	ai = e + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	x = Fn10584(m, ai, 92, a4)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto y
	}
z:
	if x != 0 {
		goto A
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a9&64 == 0 {
		goto B
	}
C:
	if j != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8426404, d+48)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = e
b:
	if base.B2i32(g != 4) == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	al = Fn4729(m, c, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if g != 1 {
		f = al
		goto c
	}
	bf = m.G0
	am = 16
	h = bf - am
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + am
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn4740(m, c, h+12, h+8)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = 10398816
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bj == y {
		goto F
	}
G:
	q = q + 8
	goto E
x:
	k = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		c = k
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
	c = k
	goto b
y:
	aj = x + 1
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = aj
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d+60))) = ai + a5 - aj
	goto z
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	l = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	n = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ak = n + 16
	if l != 0 {
		goto H
	}
I:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+l))) = uint8(a8)
	c = n
	goto b
H:
	base.MemoryCopy(m, ak, a6, l)
	goto I
B:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
	goto C
c:
	A = *(*int32)(unsafe.Add(a, _consts[43]))
	if c == A {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if o == bl {
		goto J
	}
K:
	if o == 3 {
		goto L
	}
	aw = o
M:
	if aw != 2 {
		goto d
	}
	ax = c + 16
	ay = 8445122
	if ax == ay {
		goto N
	}
	L = ax
	N = ay
	O = 2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto P
	}
	P = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[44]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[44]))))
	if az == aA {
		L = L + P
		N = N + P
		O = O - P
		goto O
	}
	Q = az - aA
k:
	if Q != 0 {
		goto d
	}
f:
	switch g - 1 - 1 {
	case 0:
		goto Q
	case 1:
		goto h
	case 2:
		goto R
	default:
		r = 8586058
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Fn4464(m, 8192, r, d+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
d:
	if j != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	aP = Fn4503(m, 12715628, f)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = base.B2i32(bF&g != 0)
U:
	if aQ == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4880(m, g, e, c, f)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
l:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bH&64 == 0 {
		goto V
	}
W:
	bJ = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	aR = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aR
	m.StepsLeft = b - 1
	bL = Fn4536(m, p, f, d - -64)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto v
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bN&64 != 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = bO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
m:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bQ&64 != 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
n:
	v = v + 4
	w = w + 1
	goto t
D:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bc&64 != 0 {
		f = c
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	f = c
	goto c
X:
	if z != 0 {
		goto w
	}
	f = al
	goto c
Y:
	m.G0 = h + 16
	goto X
j:
	goto Y
F:
	m.StepsLeft = b - 1
	bk = Fn4695(m, bi, y, z, y)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto j
	}
	goto G
J:
	an = 16
	B = 0
	if o == B {
		F = B
		goto o
	}
	C = c + an
	D = A + an
	ao = o
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap == aq {
		goto aa
	}
	F = ap - aq
o:
	if F == 0 {
		goto f
	}
	goto K
aa:
	E = 1
	ar = ao - E
	if ar != 0 {
		C = C + E
		D = D + E
		ao = ar
		goto Z
	}
	F = B
	goto o
L:
	as = c + 16
	at = 8422981
	if as == at {
		goto ab
	}
	G = as
	H = at
	I = 3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto ad
	}
	J = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[44]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[44]))))
	if au == av {
		G = G + J
		H = H + J
		I = I - J
		goto ac
	}
	K = au - av
p:
	if K == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = bo
	goto M
ab:
	K = 0
	goto p
ad:
	K = 0
	goto p
N:
	Q = 0
	goto k
P:
	Q = 0
	goto k
R:
	r = 8668311
	goto g
Q:
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	if c == R {
		goto d
	}
	aB = 8668366
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S != br {
		r = aB
		goto g
	}
	aC = 16
	T = 0
	if S == T {
		X = T
		goto q
	}
	U = c + aC
	V = R + aC
	aD = S
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE == aF {
		goto af
	}
	X = aE - aF
q:
	if X != 0 {
		r = aB
		goto g
	}
	goto d
af:
	W = 1
	aG = aD - W
	if aG != 0 {
		U = U + W
		V = V + W
		aD = aG
		goto ae
	}
	X = T
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = bt + bu + 1
	m.StepsLeft = b - 1
	i = Fn4978(m, aH&-8+24)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aH
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = aI
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = af + s
	if uint32(aK) < uint32(af+aJ) {
		goto ah
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+aJ))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = Y + bz
	bA = 92
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = bB + 1
	if aM != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	aN = Fn4503(m, 12715628, i)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = base.B2i32(bC&g != 0)
al:
	if aO != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto l
ah:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(Y+s))) = uint8(bx)
	s = s + 1
	goto ag
ai:
	base.MemoryCopy(m, aL+1, f+16, aM)
	goto aj
ak:
	aO = 0
	goto al
am:
	m.StepsLeft = b - 1
	Fn4880(m, g, e, c, i)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto an
T:
	aQ = 0
	goto U
V:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
	goto W
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, p, aa, ab, h, l, q, ac, ad, x, y, z, ae, af, ag int32
	var ah, ai, aj, A, B, ak, al, am, an, i, n, ao, ap, aq, ar, as int32
	var f, C, at, e, D, au, r, E, av, aw, F, ax, ay, j, az, aA int32
	var G, H, s, aB, aC, aD, aE, I, t, g, aF, aG, J, K, u, aH int32
	var aI, aJ, L, d, aK, aL, N, O, P, o, aM, aN, c, v, aO, Q int32
	var aP, aQ, aR, aS, k, aT, R, S, T, U, w, aU, aV, aW, aX, aY int32
	var aZ, V, W, a0 float64
	var X int64
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	i = an
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	f = l0 + 16
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	at = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = at
	D = C
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != D {
		goto j
	}
	if l1 != 0 {
		goto d
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	V = base.F64_mul(base.F64_add(aZ, base.F64_convert_i32_s(aD)), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(l0)+192)) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	I = aE
	W = V
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.B2i32(base.F64_gt(base.F64_add(base.F64_convert_i32_s(I), float64(0.9)), W) == t)|base.B2i32(g == t) == t {
		goto l
	}
	d = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967807
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	base.MemoryFill(m, l0+20, v, int32(120))
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 4294967297
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Q = aO<<21 + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = Q
	base.MemoryFill(m, c+368, v, int32(2112))
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32, int32))(m, l0+256, f, 4)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	k = aS
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = aP ^ aT
	S = k + 12
	T = R ^ S
	U = 16711935
	w = base.I32_rotr(T&U, int32(8)) | base.I32_rotr(T, int32(24))&U
	if w&2097151 != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aU == w {
		aV = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(S))) = aV ^ R
		k = w
		goto o
	}
b:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if Z == 2814 {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l1 != 0 {
		goto r
	}
s:
	if B == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	if l2 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = ab
	l = 0
	q = aa
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ac&4 != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = l
	y = ad
	z = h + 24
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ae != 0 {
		goto w
	}
x:
	h = z
	l = x
	q = q - 1
	goto t
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn4566(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l1 != 0 {
		goto y
	}
z:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	goto q
u:
	x = l + 1
	y = l
	z = h + 16
	goto v
w:
	m.StepsLeft = b - 1
	Fn10608(m, y<<3)
	a = m.M
	b = m.StepsLeft
	goto x
a:
	m.StepsLeft = b
	return
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn4563(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn10608(m, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 2815
	goto z
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto s
h:
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[47]))
	if (ao-1)&n != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(ap) < uint32(n) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4932(m, l0, ar, n)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = aq
	goto g
j:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	E = 16711935
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_rotr(r, int32(24))&E | base.I32_rotr(r&E, int32(8)) ^ (av ^ (e + 12))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aw - F
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = ax + F
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = au
	D = ay
	goto i
A:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	Fn4932(m, l0, aW, 2097152)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if j == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	G = az ^ (aA ^ (j + 12))
	H = 16711935
	s = base.I32_rotr(G&H, int32(8)) | base.I32_rotr(G, int32(24))&H
	if s&2097151 != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aB != s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = s
	m.StepsLeft = b - 1
	Fn4932(m, l0, j, 2097152)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
l:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	J = aF ^ (aG ^ (g + 12))
	K = 16711935
	u = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
	if u&2097151 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aH != u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = u
	m.StepsLeft = b - 1
	Fn4932(m, l0, g, 2097152)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = L
	a0 = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	I = L
	W = a0
	goto k
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = aK ^ aL
	O = N ^ (d + 12)
	P = 16711935
	o = base.I32_rotr(O&P, int32(8)) | base.I32_rotr(O, int32(24))&P
	if o&2097151 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM != o {
		goto b
	}
	base.MemoryFill(m, d, int32(0), int32(2480))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN ^ N
	d = o
	goto m
}
func Fn5105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b6, e, aH, i, aI, aJ, aK, aL, S, aM, aN, aO, T, aP, aQ int32
	var aR, aS, aT, A, U, aU, aV, V, aW, aX, aY, W, aZ, a0, X, a1 int32
	var Y, Z, aa, B, ab, a2, a3, ac, a4, a5, a6, ad, a7, a8, ae, a9 int32
	var af, ag, r, ah, ai, ba, C, s, bb, bc, bd, b7, aj, be, ak, bf int32
	var al, bg, f, b8, bh, b9, ca, cb, am, an, cc, ao, ap, cd, bi, bj int32
	var t, aq, bk, ar, as, u, ce, cf, cg, ch, ci, j, at, cj, g, ck int32
	var au, bl, v, bm, cl, bn, bo, D, cm, bp, bq, k, br, bs, av, cn int32
	var bt, bu, E, co, F, cp, bv, cq, bw, bx, cr, cs, ct, G, by, aw int32
	var cu, ax, bz, bA, w, bB, bC, c, bD, bE, H, bF, I, cv, bG, bH int32
	var ay, bI, bJ, cw, bK, cx, J, az, cy, bL, K, bM, L, cz, bN, bO int32
	var aA, bP, bQ, cA, bR, cB, x, cC, bS, N, bT, O, cD, bU, bV, aB int32
	var bW, bX, cE, bY, cF, cG, aC, cH, h, cI, aD, cJ, aE, cK, P, cL int32
	var cM, cN, l, cO, aF, cP, Q, cQ, cR, cS, cT, cU, n, o, p, cV int32
	var y, cW, bZ, b0, b1, q, cX, b2, aG, R, cY, b3, b4, b5, cZ, d int32
	var c0, c1, c2, c3 int64
	z = 0
	b6 = m.G0
	e = b6 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	if l0 == z {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = e + 16
	aI = base.I32_rotl(aH, int32(15))
	aJ = aH ^ 15104
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK == 0 {
		goto s
	}
	aL = aJ
	S = 0
	aM = aI
	aN = aK
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = S + 1
	T = (aL + aN) * 9
	aP = base.I32_rotl(T+aM, int32(7)) * 5
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S+(l1+1)))))
	if aQ != 0 {
		aL = T
		S = aO
		aM = aP
		aN = aQ
		goto t
	}
	aR = T
	aS = aO
	aT = aP
u:
	if i != 0 {
		goto v
	}
w:
	A = aR * 9
	U = base.I32_rotl(aT+A, int32(7)) * 5
	if l2 == 0 {
		Z = A
		aa = U
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aU == 0 {
		goto x
	}
	aV = A
	V = 0
	aW = U
	aX = aU
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = V + 1
	W = (aV + aX) * 9
	aZ = base.I32_rotl(W+aW, int32(7)) * 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(V+(l2+1)))))
	if a0 != 0 {
		aV = W
		V = aY
		aW = aZ
		aX = a0
		goto y
	}
	X = W
	a1 = aY
	Y = aZ
z:
	if i == 0 {
		Z = X
		aa = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a1
	Z = X
	aa = Y
f:
	B = Z * 9
	ab = base.I32_rotl(aa+B, int32(7)) * 5
	if l3 == 0 {
		ag = B
		r = ab
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a2 == 0 {
		goto A
	}
	a3 = B
	ac = 0
	a4 = ab
	a5 = a2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = ac + 1
	ad = (a3 + a5) * 9
	a7 = base.I32_rotl(ad+a4, int32(7)) * 5
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+(l3+1)))))
	if a8 != 0 {
		a3 = ad
		ac = a6
		a4 = a7
		a5 = a8
		goto B
	}
	ae = ad
	a9 = a6
	af = a7
C:
	if i == 0 {
		ag = ae
		r = af
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a9
	ag = ae
	r = af
g:
	ah = ag ^ r + base.I32_rotl(r, int32(14))
	ai = ah ^ r + base.I32_rotl(ah, int32(26))
	ba = ai ^ ah + base.I32_rotl(ai, int32(5))
	C = ba ^ ai + base.I32_rotl(ba, int32(24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 0 {
		goto D
	}
	j = 8
E:
	at = j * 20
	cj = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	g = m.T0[cj].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if g == 0 {
		goto F
	}
	if at != 0 {
		goto G
	}
H:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == 0 {
		goto I
	}
	bl = 20
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = v + au*bl
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if cl == 0 {
		goto J
	}
	bn = v
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = bn + 20
	if uint32(bo) < uint32(bm) {
		goto L
	}
	D = v
M:
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if cm != 0 {
		bn = D
		goto K
	}
	bp = D
N:
	bq = j - 1
	k = bp
	br = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs != 0 {
		goto P
	}
Q:
	bv = k + 20
	if uint32(bm) <= uint32(bv) {
		goto R
	}
	bw = bv
S:
	bx = br + 1
	if bx != au {
		k = bw
		br = bx
		goto O
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, cr)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	G = bq
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	by = G & C
	aw = g + by*20
	cu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cu == 0 {
		c = aw
		goto e
	}
	ax = 0
	bz = aw
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = by + 1 + ax
	if bA&G != 0 {
		goto V
	}
	w = g
W:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if bB == 0 {
		c = w
		goto e
	}
	bC = ax + 1
	if uint32(bC) <= uint32((bA-bB)&G) {
		ax = bC
		bz = w
		goto U
	}
	c = w
e:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bD != 0 {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = cG + 1
	cH = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	h = m.T0[cH].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if h == 0 {
		goto Y
	}
	if aC != 0 {
		goto Z
	}
aa:
	aD = 0
	if l2 == aD {
		l = aD
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = cJ + 1
	cK = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	P = m.T0[cK].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	if P == 0 {
		goto ab
	}
	if aE == 0 {
		l = P
		goto h
	}
	base.MemoryCopy(m, P, l2, aE)
	l = P
h:
	if l3 == 0 {
		n = aD
		o = h
		p = l
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aF = cO + 1
	cP = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Q = m.T0[cP].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	if Q == 0 {
		goto ac
	}
	if aF == 0 {
		n = Q
		o = h
		p = l
		goto d
	}
	base.MemoryCopy(m, Q, l3, aF)
	n = Q
	o = h
	p = l
d:
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if cV == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = y + cW*20
	b0 = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = b0 + 20
	if uint32(b1) < uint32(bZ) {
		goto ae
	}
	q = y
af:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if cX != 0 {
		b0 = q
		goto ad
	}
	if uint32(q) < uint32(c) {
		goto ag
	}
	b3 = q
ah:
	b4 = b3 - c
	if b4 == 0 {
		goto i
	}
	base.MemoryCopy(m, c+20, c, b4)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = C | -2147483648
	b5 = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ + b5
	d = b5
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return d
q:
	d = -1
	goto a
r:
	d = -1
	goto a
s:
	aR = aJ
	aS = 0
	aT = aI
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	goto w
x:
	X = A
	a1 = 0
	Y = U
	goto z
A:
	ae = B
	a9 = 0
	af = ab
	goto C
D:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	bc = e + 12
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = b7 - 1
	be = aj & C
	ak = bd + be*20
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bf == bb {
		goto ai
	}
	al = 0
	bg = bf
	f = ak
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != C|-2147483648 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(b8 == 0)|base.B2i32(bh != l1) != 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b9 != l2 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ca == l3 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	cb = Fn10589(m, bh, l1)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto c
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(l2 == am)|base.B2i32(an == am) == am {
		goto ak
	}
	if l2|an != 0 {
		goto c
	}
al:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(l3 == ao)|base.B2i32(ap == ao) == ao {
		goto am
	}
	if l3|ap != 0 {
		goto c
	}
k:
	ar = f
	as = 1
l:
	*(*int32)(unsafe.Add(a, uint32(bc))) = as
	u = ar
an:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ce != 0 {
		goto ao
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ci+1) <= uint32(int32(uint32(s)>>3)*7) {
		c = u
		goto e
	}
	if base.B2i32(s < 0)|base.B2i32(107374182 < uint32(s)) != 0 {
		d = -1
		goto a
	}
	j = s << 1
	goto E
ai:
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	u = ak
	goto an
c:
	bi = 0
	bj = al + (be + 1)
	if bj&aj != 0 {
		goto ap
	}
	t = bd
aq:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if aq == 0 {
		ar = t
		as = bi
		goto l
	}
	bk = al + 1
	if uint32(bk) <= uint32((bj-aq)&aj) {
		al = bk
		bg = aq
		f = t
		goto aj
	}
	ar = t
	as = bi
	goto l
ak:
	m.StepsLeft = b - 1
	cc = Fn10589(m, an, l2)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto al
	}
	goto c
am:
	m.StepsLeft = b - 1
	cd = Fn10589(m, ap, l3)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		goto c
	}
	goto k
ap:
	t = f + 20
	goto aq
ao:
	if l6 == 0 {
		d = z
		goto a
	}
	if l5 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l4
	d = z
	goto a
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[l5].(func(*base.Module, int32, int32))(m, cf, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch == 0 {
		goto as
	}
b:
	m.StepsLeft = b
	return 0
F:
	d = -1
	goto a
G:
	base.MemoryFill(m, g, int32(0), at)
	goto H
I:
	G = j - 1
	goto T
J:
	bp = v
	goto N
L:
	D = bo
	goto M
P:
	av = g + bq&bs*20
	cn = *(*int32)(unsafe.Add(a, uint32(av)))
	if cn != 0 {
		goto at
	}
	F = av
au:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cp
	c0 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(F))) = c1
	goto Q
at:
	bt = av
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = bt + 20
	if uint32(bu) < uint32(j*bl+g) {
		goto aw
	}
	E = g
ax:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if co != 0 {
		bt = E
		goto av
	}
	F = E
	goto au
aw:
	E = bu
	goto ax
R:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = cq
	goto S
V:
	w = bz + 20
	goto W
X:
	bE = -1
	if l1 == 0 {
		ay = bE
		goto m
	}
	H = bD
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		ay = bE
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bF != 0 {
		goto az
	}
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if bH != 0 {
		H = bH
		goto ay
	}
	ay = 0
m:
	bI = ay
aB:
	if bI != 0 {
		goto aC
	}
	bJ = -1
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bK = Fn5506(m, cw, l1, bJ)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	if bK == 0 {
		d = bJ
		goto a
	}
	J = bK
aD:
	az = 0
	if l2 == az {
		x = az
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = -1
	if l2 == 0 {
		aA = bL
		goto o
	}
	K = cy
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		aA = bL
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bM != 0 {
		goto aF
	}
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bO != 0 {
		K = bO
		goto aE
	}
	aA = 0
o:
	bP = aA
aH:
	if bP != 0 {
		goto aI
	}
	bQ = -1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bR = Fn5506(m, cA, l2, bQ)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if bR == 0 {
		d = bQ
		goto a
	}
	x = bR
n:
	if l3 == 0 {
		n = az
		o = J
		p = x
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = -1
	if l3 == 0 {
		aB = bS
		goto p
	}
	N = cC
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		aB = bS
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bT != 0 {
		goto aK
	}
aL:
	bV = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bV != 0 {
		N = bV
		goto aJ
	}
	aB = 0
p:
	bW = aB
aM:
	if bW != 0 {
		goto aN
	}
	bX = -1
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bY = Fn5506(m, cE, l3, bX)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if bY != 0 {
		n = bY
		o = J
		p = x
		goto d
	}
	d = bX
	goto a
az:
	I = bF
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) < uint32(I+20) {
		goto aP
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if !(uint32(cv) < uint32(l1)) {
		bI = 1
		goto aB
	}
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG != 0 {
		I = bG
		goto aO
	}
	goto aA
aC:
	J = l1
	goto aD
aF:
	L = bM
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) < uint32(L+20) {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if !(uint32(cz) < uint32(l2)) {
		bP = 1
		goto aH
	}
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if bN != 0 {
		L = bN
		goto aQ
	}
	goto aG
aI:
	x = l2
	goto n
aK:
	O = bT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) < uint32(O+20) {
		goto aT
	}
	cD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if !(uint32(cD) < uint32(l3)) {
		bW = 1
		goto aM
	}
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if bU != 0 {
		O = bU
		goto aS
	}
	goto aL
aN:
	n = l3
	o = J
	p = x
	goto d
Y:
	d = -1
	goto a
Z:
	base.MemoryCopy(m, h, l1, aC)
	goto aa
ab:
	cM = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	d = -1
	goto a
ac:
	cR = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[cT].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	d = -1
	goto a
ae:
	q = b1
	goto af
ag:
	b2 = q - y
	if b2 != 0 {
		goto aU
	}
aV:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = bZ - 20
	cY = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = cY
	c2 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = c3
	b3 = R
	goto ah
aU:
	base.MemoryCopy(m, y+20, y, b2)
	goto aV
}
func Fn5244(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aX, c, u, aY, d, b, H, aZ, a0, a1, v, I, J, K, a2, a3 int32
	var w, L, aj, a4, a5, N, a6, a7, a8, O, P, ak, al, Q, R, a9 int32
	var ba, bb, x, S, bc, bd, y, z, be, bf, bg, bh, bi, bj, T, q int32
	var am, bk, an, bl, bm, ao, bn, bo, ap, aq, bp, bq, br, i, ar, U int32
	var bs, bt, V, W, bu, bv, g, j, X, r, A, B, bw, bx, by, as int32
	var bz, Y, bA, at, bB, bC, au, bD, av, bE, Z, f, bF, aw, ax, ay int32
	var h, l, az, aA, bG, bH, bI, bJ, bK, bL, aB, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, aa, bZ, b0, ab, b1, b2, b3, ac int32
	var ad, ae, b4, b5, b6, C, D, b7, b8, b9, ca, cb, cc, aC, aD, cd int32
	var s, aE, ce, aF, cf, cg, aG, ch, ci, aH, aI, cj, ck, cl, aJ, af int32
	var cm, cn, co, ag, n, cp, aK, cq, cr, aL, cs, ct, aM, aN, cu, cv int32
	var cw, ah, k, p, aO, t, cx, aP, aQ, E, ai, cy, cz, cA, F, G int32
	var cB, aR, cC, cD, aS, cE, aT, cF, cG, aU, cH, cI, aV, aW, cJ, cK int32
	var cL, o int32
	_, _, _ = bZ, cC, cF
	aX = m.G0
	c = aX - 48
	m.G0 = c
	u = -1
	if l0 == 0 {
		o = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aY == 0 {
		o = u
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		o = u
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		o = u
		goto c
	}
	H = 0
	if b == H {
		v = H
		goto q
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aZ&3 != 0 {
		v = H
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = a0 - a1
q:
	if l1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == E {
		F = E
		goto r
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cy&3 != 0 {
		F = E
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = cz + cA
r:
	G = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+24)))
	if cB&2 != 0 {
		goto G
	}
	if G == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	aT = 0
	m.StepsLeft = e - 1
	cF = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, cE, F, c+40, aT, c+44, aT)
	a = m.M
	e = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto g
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cH&7 != 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(cI-aV) < uint32(aU) {
		goto g
	}
	aW = aU + aV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cK+aW))) = uint8(cJ)
g:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = cL
c:
	m.G0 = c + 48
	m.StepsLeft = e
	return o
F:
	I = v
	J = 0
I:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	K = 0
	if d == K {
		w = K
		goto s
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if a2&3 != 0 {
		w = K
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = a3
s:
	if 65536 <= uint32(w) {
		goto J
	}
	L = w
K:
	aj = L << 2
	if uint32(I) <= uint32(aj) {
		goto L
	}
	P = I
M:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	ak = 262144
	if uint32(ak) <= uint32(P) {
		goto N
	}
	al = P
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = al
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = 0
	if b == R {
		x = R
		goto t
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a9&3 != 0 {
		x = R
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = ba + bb
t:
	S = 0
	if d == S {
		y = S
		goto u
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bc&3 != 0 {
		y = S
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	y = bd
u:
	z = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if be&2 != 0 {
		goto P
	}
	if z == 0 {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	m.StepsLeft = e - 1
	bi = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bh, x, c+40, y, c+44, 0)
	a = m.M
	e = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	T = bi
Q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	am = 0
	if base.B2i32(d == am)|base.B2i32(q == am) != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bk&3 != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(an) < uint32(q) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an - q
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + q
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm - q
h:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto i
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bn&7 != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bo-ap) < uint32(ao) {
		goto i
	}
	aq = ao + ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(bq+aq))) = uint8(bp)
i:
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i = br + J
	ar = T >> 31 & T
	switch ar + 3 {
	case 0:
		aJ = i
		goto w
	case 1:
		goto R
	default:
		k = ar
		p = i
	}
e:
	aO = 0
	if base.B2i32(k != aO)&base.B2i32(p <= aO) != 0 {
		t = k
		goto x
	}
	if k != -4 {
		o = p
		goto c
	}
	t = k
x:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cx == 0 {
		goto S
	}
T:
	o = t
	goto c
j:
	k = -1
	p = ah
	goto e
U:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	if base.B2i32(d == n)|1 != 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cp&3 != 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aK) < uint32(n) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK - n
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + n
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cr - n
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto l
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cs&7 != 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ct-aM) < uint32(aL) {
		goto l
	}
	aN = aL + aM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cv+aN))) = uint8(cu)
l:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = cw + J
	goto j
J:
	L = 65536
	goto K
L:
	m.StepsLeft = e - 1
	a4 = Fn5128(m, b, aj)
	a = m.M
	e = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 < 0 {
		goto V
	}
	N = 0
	if b == N {
		O = N
		goto y
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a6&3 != 0 {
		O = N
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = a7 - a8
y:
	P = O
	goto M
b:
	m.StepsLeft = e
	return 0
V:
	t = -4
	goto x
N:
	al = ak
	goto O
v:
	goto U
P:
	if z == 0 {
		goto v
	}
	m.StepsLeft = e - 1
	bf = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, c+40, y, c+44)
	a = m.M
	e = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	T = bf
	goto Q
w:
	af = 0
	if b == af {
		ag = af
		goto z
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cm&3 != 0 {
		ag = af
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = cn - co
z:
	I = ag
	J = aJ
	goto I
R:
	U = 0
	if d == U {
		V = U
		goto A
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bs&3 != 0 {
		V = U
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = bt
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	W = 0
	if d == W {
		g = W
		goto B
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bu&3 != 0 {
		g = W
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	g = bv
B:
	j = c + 12
	X = 0
	if base.B2i32(g == X)|base.B2i32(j == X) == X {
		goto W
	}
	if j == 0 {
		goto X
	}
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
X:
	Z = -1
C:
	f = Z
m:
	if f <= 0 {
		goto Y
	}
	bF = 8998
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bF)
	if uint32(f) < 10 {
		goto Z
	}
	aw = 2
aa:
	if uint32(f) <= 99 {
		h = aw
		goto n
	}
	if uint32(f) < 1000 {
		goto ab
	}
	ax = 4
ac:
	if uint32(f) <= 9999 {
		h = ax
		goto n
	}
	if 999999 < uint32(f) {
		h = 7
		goto n
	}
	if uint32(f) < 100000 {
		goto ad
	}
	ay = 6
ae:
	h = ay
n:
	l = c + 16 | 2 + h
	az = 10
	aA = base.I32_div_u_s(f, az)
	bG = f - aA*az | 48
	*(*uint8)(unsafe.Add(a, uint32(l-1))) = uint8(bG)
	if uint32(h) < 2 {
		goto d
	}
	bH = base.I32_rem_u_s(aA, int32(10))
	bI = bH | 48
	*(*uint8)(unsafe.Add(a, uint32(c+16|h))) = uint8(bI)
	if h == 2 {
		goto d
	}
	bJ = base.I32_div_u_s(f, int32(100))
	bK = base.I32_rem_u_s(bJ, int32(10))
	bL = bK | 48
	*(*uint8)(unsafe.Add(a, uint32(l-3))) = uint8(bL)
	if uint32(h) < 4 {
		goto d
	}
	aB = 4
	bM = base.I32_div_u_s(f, int32(1000))
	bN = base.I32_rem_u_s(bM, int32(10))
	bO = bN | 48
	*(*uint8)(unsafe.Add(a, uint32(l-aB))) = uint8(bO)
	if h == aB {
		goto d
	}
	bP = base.I32_div_u_s(f, int32(10000))
	bQ = base.I32_rem_u_s(bP, int32(10))
	bR = bQ | 48
	*(*uint8)(unsafe.Add(a, uint32(l-5))) = uint8(bR)
	if uint32(h) < 6 {
		goto d
	}
	bS = base.I32_div_u_s(f, int32(100000))
	bT = base.I32_rem_u_s(bS, int32(10))
	bU = bT | 48
	*(*uint8)(unsafe.Add(a, uint32(l-6))) = uint8(bU)
	if h != 7 {
		goto d
	}
	bV = base.I32_div_u_s(f, int32(1000000))
	bW = base.I32_rem_u_s(bV, int32(10))
	bX = bW | 48
	*(*uint8)(unsafe.Add(a, uint32(l-7))) = uint8(bX)
d:
	bY = 59
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bY)
	aa = h + 3
	m.StepsLeft = e - 1
	bZ = Fn5128(m, b, aa<<2)
	a = m.M
	e = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	ab = 0
	if b == ab {
		ac = ab
		goto D
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if b1&3 != 0 {
		ac = ab
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = b2 - b3
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = 0
	if b == ae {
		C = ae
		goto E
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if b4&3 != 0 {
		C = ae
		goto E
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = b5 + b6
E:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	if b7&2 != 0 {
		goto af
	}
	if D == 0 {
		ah = i
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	m.StepsLeft = e - 1
	cb = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ca, C, c+40, c+16, c+44, 0)
	a = m.M
	e = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	aC = cb
ag:
	aD = -1
	if aC < 0 {
		k = aD
		p = i
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cd != aa {
		k = aD
		p = i
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = 0
	if base.B2i32(d == aE)|base.B2i32(s == aE) != 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ce&3 != 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aF) < uint32(s) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aF - s
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + s
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cg - s
o:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto p
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ch&7 != 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ci-aH) < uint32(aG) {
		goto p
	}
	aI = aG + aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(ck+aI))) = uint8(cj)
p:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aJ = cl + i
	goto w
W:
	r = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	A = r & 255
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= r {
		goto ah
	}
	if B < 2 {
		goto a
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if -65 < bw {
		goto a
	}
	if uint32(r) <= 4294967263 {
		goto ai
	}
	if B == 2 {
		goto a
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if -65 < by {
		goto a
	}
	if uint32(r) <= 4294967279 {
		goto aj
	}
	if uint32(B) < 4 {
		goto a
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if -65 < bB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 4
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	au = A<<18&1835008 | bC&63<<12
	if uint32(au-1114112) < 4293918720 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	av = 63
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	f = bD&av | bE&av<<6 | au
	goto m
ah:
	if B <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = A
	goto m
ai:
	if uint32(r) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	f = A<<6&1984 | bx&63
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	as = A << 12 & 61440
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Y = as | bz&63<<6
	if uint32(Y) < 2048 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	at = Y | bA&63
	if uint32(Y) < 55296 {
		Z = at
		goto C
	}
	if uint32(as) < 57344 {
		goto a
	}
	Z = at
	goto C
Y:
	k = -2
	p = i
	goto e
Z:
	aw = 1
	goto aa
ab:
	ax = 3
	goto ac
ad:
	ay = 5
	goto ae
af:
	if D == 0 {
		ah = i
		goto j
	}
	m.StepsLeft = e - 1
	b8 = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, c+40, c+16, c+44)
	a = m.M
	e = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aC = b8
	goto ag
S:
	if t == -2 {
		goto ak
	}
	aP = 1
al:
	if t == -4 {
		goto am
	}
	aQ = aP
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aQ
	goto T
ak:
	aP = 81
	goto al
am:
	aQ = 2
	goto an
G:
	if G == 0 {
		goto ao
	}
	m.StepsLeft = e - 1
	cC = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, c+40, 0, c+44)
	a = m.M
	e = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto f
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aR
	goto f
H:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	goto f
}
func Fn5576(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aj, d, ak, o, al, F, G, H, am, I, J, e, K, an, ao int32
	var ap, f, aq, p, ar, as, at, y, au, L, N, z, av, aw, q, ax int32
	var r, ay, az, aA, aB, O, aC, c, aD, s, aE, aF, aG, A, aH, t int32
	var aI, aJ, aK, P, Q, R, B, k, S, aL, g, aM, T, aN, U, aO int32
	var aP, V, aQ, aR, aS, aT, aU, h, W, aV, X, aW, aX, aY, aZ, a0 int32
	var a1, Y, Z, a2, u, a3, a4, aa, l, i, ab, a5, a6, a7, ac, a8 int32
	var v, a9, ad, ba, bb, bc, ae, bd, C, be, bf, bg, bh, bi, bj, D int32
	var bk, bl, bm, bn, af, n, j, ag, bo, bp, ah, bq, w, ai, br, bs int32
	var bt, x, bu int32
	E = 0
	aj = m.G0
	d = aj - 48
	m.G0 = d
	if l0 == E {
		goto b
	}
	if l1 != 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		goto l
	}
	F = 1
	G = o - F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != F {
		goto m
	}
	I = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	J = H + G<<2
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if e == K {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ao - 1 {
	case 0, 8:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	C = Fn5529(m, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if C == 0 {
		goto q
	}
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, bg, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	D = Fn5577(m, bj, C)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
t:
	bm = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(af)+200))
	if n == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bp - ag
	x = j
e:
	m.StepsLeft = b - 1
	Fn5525(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, d+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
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
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	am = *(*int32)(unsafe.Add(a, uint32(H+o<<2-8)))
	I = am
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	ap = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	f = m.T0[ap].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+132))
	as = *(*int32)(unsafe.Add(a, uint32(p)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ar, 0, as, 12, p+136)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		u = f
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au <= 0 {
		u = f
		goto h
	}
	L = y
	N = f
	z = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(av+z<<2)))
	m.StepsLeft = b - 1
	q = Fn5441(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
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
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = aB
x:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	c = Fn5577(m, aC, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+132))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = b - 1
	Fn5484(m, aE, 0, aF, 12, s+136)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	A = Fn5534(m, N, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+132))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	Fn5484(m, aI, 0, aJ, 12, t+136)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	if c != 0 {
		goto y
	}
z:
	if q != 0 {
		goto A
	}
B:
	Y = z + 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Y < a2 {
		L = Z
		N = A
		z = Y
		goto v
	}
	u = A
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, a3, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(aa)+200))
	if l == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a6 - ab
	m.StepsLeft = b - 1
	Fn5525(m, l0, i)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
w:
	O = r
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto C
	}
D:
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto z
C:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto E
	}
	X = P
F:
	aW = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto D
E:
	R = 0
	B = R
	k = Q
	S = R
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(aL+B)))
	if g == 0 {
		h = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aM != 18 {
		h = k
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 0 {
		h = k
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aN == 18 {
		h = k
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U != 0 {
		goto H
	}
I:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V != 0 {
		goto J
	}
K:
	aS = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aU
c:
	W = S + 1
	if W < h {
		B = B + 4
		k = h
		S = W
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = aV
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto I
J:
	aQ = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto K
A:
	a0 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto B
f:
	m.StepsLeft = b - 1
	ac = Fn5536(m, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ac == 0 {
		goto L
	}
	ae = ac
M:
	m.StepsLeft = b - 1
	Fn5525(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto N
	}
	ad = 0
	ba = *(*int32)(unsafe.Add(a, uint32(v)+132))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ba, ad, bb, 12, v+136)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = ad
	goto M
N:
	m.StepsLeft = b - 1
	Fn5525(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5519(m, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto t
d:
	m.StepsLeft = b - 1
	ah = Fn5536(m, D)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ah != 0 {
		x = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto O
	}
	ai = 0
	br = *(*int32)(unsafe.Add(a, uint32(w)+132))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+128))
	m.StepsLeft = b - 1
	Fn5484(m, br, ai, bs, 12, w+136)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	x = ai
	goto e
O:
	x = 0
	goto e
}
func Fn5814(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, j, k, f, l, c, g, n, o, p, q, r, s int32
	var t, u int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5402(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if e != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if k == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5816(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if c != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn5501(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5815(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto h
i:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto k
	}
d:
	p = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	n = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5815(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ai, r, aj, s, ak, g, t, al, u, am, an, ao, ap, aq, v int32
	var ar, as, w, at, au, x, av, y, h, z, aw, A, B, ax, ay, az int32
	var C, aA, aB, D, aC, aD, E, e, F, G, aE, aF, H, aG, aH, aI int32
	var I, f, J, K, aJ, aK, L, aL, aM, aN, N, i, O, aO, aP, aQ int32
	var P, Q, j, R, aR, c, aS, S, aT, aU, T, aV, aW, aX, U, aY int32
	var aZ, V, a0, W, a1, a2, X, k, Y, a3, a4, a5, a6, Z, a7, a8 int32
	var a9, ba, aa, bb, ab, l, ac, ad, n, bc, bd, be, ae, bf, bg, o int32
	var bh, bi, p, af, bj, bk, bl, bm, ag, bn, ah, bo, bp, bq, br int32
	var d int64
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if s != 0 {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if x != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if E != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if I != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N != 0 {
		goto t
	}
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aQ != 0 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aa != 0 {
		goto x
	}
y:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if p != 0 {
		goto z
	}
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if ag != 0 {
		goto B
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ah != 0 {
		goto D
	}
b:
	bq = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn5987(m, q)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5814(m, r)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto k
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < ak {
		goto E
	}
	w = s
F:
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
E:
	g = 0
	t = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(al+g)))
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	an = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = t + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v < ar {
		g = g + 4
		t = v
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = as
	goto F
n:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 0 < av {
		goto H
	}
	D = x
I:
	aC = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto o
H:
	y = 0
	h = y
	z = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	A = *(*int32)(unsafe.Add(a, uint32(aw+h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B != 0 {
		goto K
	}
L:
	ay = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = z + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if C < aA {
		h = h + 4
		z = C
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	D = aB
	goto I
K:
	m.StepsLeft = b - 1
	Fn5987(m, B)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto L
p:
	e = E
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != 0 {
		goto N
	}
O:
	H = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if H != 0 {
		goto P
	}
Q:
	aH = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if F != 0 {
		e = F
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto q
N:
	aE = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5650(m, H)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto Q
r:
	f = I
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != 0 {
		goto S
	}
T:
	L = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if L != 0 {
		goto U
	}
V:
	aM = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if J != 0 {
		f = J
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto s
S:
	aJ = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5650(m, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto V
t:
	i = N
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if O != 0 {
		i = O
		goto W
	}
	goto u
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if P != 0 {
		goto X
	}
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if 0 < a2 {
		goto Z
	}
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a9 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, a8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto w
X:
	if 0 < P {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto Y
ab:
	Q = 0
	j = Q
	R = Q
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	c = *(*int32)(unsafe.Add(a, uint32(aR+j)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aS&1 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != 0 {
		goto ae
	}
af:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aX&2 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if V != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	W = R + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if W < a1 {
		j = j + 4
		R = W
		goto ad
	}
	goto ac
ae:
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5987(m, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto ah
Z:
	X = 0
	k = X
	Y = X
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+k)))
	a5 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Z = Y + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Z < a7 {
		k = k + 4
		Y = Z
		goto ai
	}
	goto aa
x:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bb <= 0 {
		o = aa
		goto e
	}
	ab = 0
	l = ab
	ac = ab
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = *(*int32)(unsafe.Add(a, uint32(ad+l)))
	if n == 0 {
		o = ad
		goto e
	}
	m.StepsLeft = b - 1
	Fn5817(m, l0, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ae = ac + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ae < bf {
		l = l + 4
		ac = ae
		goto aj
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = bg
e:
	bh = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto y
z:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if af != 0 {
		goto ak
	}
al:
	bl = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto A
ak:
	bj = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto al
B:
	m.StepsLeft = b - 1
	Fn5501(m, ag)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto C
D:
	bo = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aV, c, ab, j, aW, x, ac, y, z, ad, aX, ae, n, af, ag int32
	var aY, aZ, ah, ai, a0, aj, a1, a2, a3, a4, a5, a6, A, ak, a7, d int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, e, bi, k, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, al, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, am, i, an, B, ao, C, D int32
	var ap, bK, aq, o, E, ar, F, G, as, bL, at, p, H, au, I, J int32
	var av, bM, aw, q, bN, ax, ay, l, bO, K, az, L, N, aA, bP, aB int32
	var r, aC, bQ, bR, g, bS, O, aD, P, Q, aE, bT, aF, s, bU, R int32
	var aG, S, T, aH, bV, aI, t, bW, bX, bY, bZ, b0, b1, b2, f, b3 int32
	var U, aJ, V, W, aK, b4, aL, u, b5, X, aM, Y, Z, aN, b6, aO int32
	var v, b7, b8, aP, w, aQ, b9, ca, aR, aS, cb, aT, cc, cd int32
	var h, aU int64
	_, _, _ = aY, bQ, b9
	aa = 0
	aV = m.G0
	c = aV - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ab != 0 {
		goto r
	}
s:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	m.StepsLeft = b - 1
	aY = Fn5831(m, c+44, ag, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ah = 8553823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, 3036, 2, ai, ah, 0, 8755231, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aj == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, aj)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	a3 = Fn5983(m, 22)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a5 = Fn5842(m, l0, j, a3, c+40)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if A == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	d = m.T0[a7].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	be = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if be == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bh = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	e = m.T0[bh].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if e != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bk + 1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, bl, bm, bn, 16, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	bp = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
r:
	j = ab
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if aW == 0 {
		goto y
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if af != 0 {
		j = af
		goto x
	}
	goto s
y:
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = 8553823
	if x == ac {
		goto A
	}
	if x == 0 {
		goto B
	}
	y = x
	z = ac
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ad != aX {
		goto D
	}
	ae = 1
	if ad != 0 {
		y = y + ae
		z = z + ae
		goto C
	}
	n = 1
d:
	if n != 0 {
		goto t
	}
	goto z
A:
	n = 1
	goto d
B:
	n = 0
	goto d
D:
	n = 0
	goto d
a:
	m.StepsLeft = b
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, ba, bb, bc, 16, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
p:
	bs = *(*int32)(unsafe.Add(a, uint32(al)+16))
	m.StepsLeft = b - 1
	bt = Fn5861(m, bs+44, 5, d)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt < 0 {
		goto E
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	bD = Fn5861(m, bC+20, 10, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD < 0 {
		goto F
	}
G:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if am == 0 {
		goto e
	}
	i = am
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if an == 0 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(an)+8))
	au = 8611803
	if H == au {
		goto J
	}
	if H == 0 {
		goto K
	}
	I = H
	J = au
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if av != bM {
		goto M
	}
	aw = 1
	if av != 0 {
		I = I + aw
		J = J + aw
		goto L
	}
	q = 1
f:
	if q == 0 {
		goto g
	}
N:
	m.StepsLeft = b - 1
	Fn5846(m, l0, i)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
g:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ax != 0 {
		i = ax
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ay == 0 {
		goto e
	}
	l = ay
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if bO == 0 {
		goto P
	}
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aC != 0 {
		l = aC
		goto O
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if g == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bS == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = 8490473
	if O == aD {
		goto R
	}
	if O == 0 {
		goto S
	}
	P = O
	Q = aD
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aE != bT {
		goto U
	}
	aF = 1
	if aE != 0 {
		P = P + aF
		Q = Q + aF
		goto T
	}
	s = 1
h:
	if s == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	R = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	aG = 8611803
	if R == aG {
		goto V
	}
	if R == 0 {
		goto W
	}
	S = R
	T = aG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aH != bV {
		goto Y
	}
	aI = 1
	if aH != 0 {
		S = S + aI
		T = T + aI
		goto X
	}
	t = 1
i:
	if t == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bW = Fn5845(m, l0, g, 1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bY
c:
	m.StepsLeft = b - 1
	bZ = Fn5933(m, l0, l1, c+36, d+56, 16, c+32)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b1 != 0 {
		goto Z
	}
aa:
	if bZ == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if f == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b3 == 0 {
		w = f
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = 8538767
	if U == aJ {
		goto ab
	}
	if U == 0 {
		goto ac
	}
	V = U
	W = aJ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aK != b4 {
		goto ae
	}
	aL = 1
	if aK != 0 {
		V = V + aL
		W = W + aL
		goto ad
	}
	u = 1
k:
	if u == 0 {
		w = f
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	X = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	aM = 8611803
	if X == aM {
		goto af
	}
	if X == 0 {
		goto ag
	}
	Y = X
	Z = aM
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aN != b6 {
		goto ai
	}
	aO = 1
	if aN != 0 {
		Y = Y + aO
		Z = Z + aO
		goto ah
	}
	v = 1
l:
	if v == 0 {
		w = f
		goto j
	}
	m.StepsLeft = b - 1
	b7 = Fn5934(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b7
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aP == 0 {
		goto b
	}
	w = aP
j:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aQ
	m.StepsLeft = b - 1
	b9 = Fn5831(m, c+44, aQ, l2)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aR = 8696704
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS
	m.StepsLeft = b - 1
	Fn5839(m, l0, w, 3033, 2, aS, aR, 0, 8754587, c+16)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aT == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
v:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	al = bf
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = e
	al = k
	goto p
aj:
	br = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(br))) = e
	goto q
w:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = aU
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if bj != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = e
	goto q
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, bw, bx, by, 16, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, bG, bH, bI, 16, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto G
I:
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = 8553823
	if B == ao {
		goto ak
	}
	if B == 0 {
		goto al
	}
	C = B
	D = ao
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap != bK {
		goto an
	}
	aq = 1
	if ap != 0 {
		C = C + aq
		D = D + aq
		goto am
	}
	o = 1
m:
	if o != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = 8576377
	if E == ar {
		goto ao
	}
	if E == 0 {
		goto ap
	}
	F = E
	G = ar
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if as != bL {
		goto ar
	}
	at = 1
	if as != 0 {
		F = F + at
		G = G + at
		goto aq
	}
	p = 1
n:
	if p == 0 {
		goto N
	}
	goto g
ak:
	o = 1
	goto m
al:
	o = 0
	goto m
an:
	o = 0
	goto m
ao:
	p = 1
	goto n
ap:
	p = 0
	goto n
ar:
	p = 0
	goto n
J:
	q = 1
	goto f
K:
	q = 0
	goto f
M:
	q = 0
	goto f
as:
	m.StepsLeft = b - 1
	bQ = Fn5841(m, l0, l)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto e
P:
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = 8576377
	if K == az {
		goto at
	}
	if K == 0 {
		goto au
	}
	L = K
	N = az
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aA != bP {
		goto aw
	}
	aB = 1
	if aA != 0 {
		L = L + aB
		N = N + aB
		goto av
	}
	r = 1
o:
	if r != 0 {
		goto as
	}
	goto Q
at:
	r = 1
	goto o
au:
	r = 0
	goto o
aw:
	r = 0
	goto o
R:
	s = 1
	goto h
S:
	s = 0
	goto h
U:
	s = 0
	goto h
V:
	t = 1
	goto i
W:
	t = 0
	goto i
Y:
	t = 0
	goto i
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b2 | 16
	goto aa
ab:
	u = 1
	goto k
ac:
	u = 0
	goto k
ae:
	u = 0
	goto k
af:
	v = 1
	goto l
ag:
	v = 0
	goto l
ai:
	v = 0
	goto l
}
func Fn5860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, d, ar, j, bq, A, as, B, C, at, br, au, n, av, aw, bs int32
	var bt, ax, ay, bu, az, bv, bw, bx, by, bz, bA, D, aA, bB, e, bC int32
	var bD, bE, bF, bG, bH, aB, bI, bJ, bK, bL, f, bM, k, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, aC, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, aD, h, aE, E, aF, F, G int32
	var aG, ce, aH, o, H, aI, I, J, aJ, cf, aK, p, K, aL, L, N int32
	var aM, cg, aN, q, ch, aO, aP, l, ci, O, aQ, P, Q, aR, cj, aS int32
	var r, aT, ck, cl, g, cm, R, aU, S, T, aV, cn, aW, s, co, U int32
	var aX, V, W, aY, cp, aZ, t, cq, cr, a0, c, cs, X, a1, Y, Z int32
	var a2, ct, a3, u, cu, aa, a4, ab, ac, a5, cv, a6, v, cw, ad, a7 int32
	var ae, af, a8, cx, a9, w, cy, ag, ba, ah, ai, bb, cz, bc, x, cA int32
	var aj, bd, ak, al, be, cB, bf, y, cC, am, bg, an, ao, bh, cD, bi int32
	var z, ap, cE, cF, bj, i, bk, cG, cH, bl, bm, cI, bn, cJ, cK int32
	var aq, bo int64
	_, _, _ = bs, ck, cG
	bp = m.G0
	d = bp - 32
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ar != 0 {
		goto y
	}
z:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw
	m.StepsLeft = b - 1
	bs = Fn5831(m, d+28, aw, l2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ax = 8553823
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, 3036, 2, ay, ax, 0, 8755231, d)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if az == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
A:
	m.StepsLeft = b - 1
	bx = Fn5983(m, 22)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn5842(m, l0, j, bx, d+24)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	e = m.T0[bB].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if e == 0 {
		goto B
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = aq
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aB
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aA
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bI == aB {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bL = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	f = m.T0[bL].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if f != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bO + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, bP, bQ, bR, 16, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[bT].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
y:
	j = ar
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if bq == 0 {
		goto F
	}
G:
	av = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if av != 0 {
		j = av
		goto E
	}
	goto z
F:
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = 8553823
	if A == as {
		goto H
	}
	if A == 0 {
		goto I
	}
	B = A
	C = as
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if at != br {
		goto K
	}
	au = 1
	if at != 0 {
		B = B + au
		C = C + au
		goto J
	}
	n = 1
d:
	if n != 0 {
		goto A
	}
	goto G
H:
	n = 1
	goto d
I:
	n = 0
	goto d
K:
	n = 0
	goto d
a:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bD + 1
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, bE, bF, bG, 16, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
t:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	m.StepsLeft = b - 1
	bX = Fn5861(m, bW+44, 5, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX < 0 {
		goto L
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	b7 = Fn5861(m, b6+20, 10, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 < 0 {
		goto M
	}
N:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aD == 0 {
		goto e
	}
	h = aD
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aE == 0 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aL = 8611803
	if K == aL {
		goto Q
	}
	if K == 0 {
		goto R
	}
	L = K
	N = aL
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aM != cg {
		goto T
	}
	aN = 1
	if aM != 0 {
		L = L + aN
		N = N + aN
		goto S
	}
	q = 1
f:
	if q == 0 {
		goto g
	}
U:
	m.StepsLeft = b - 1
	Fn5846(m, l0, h)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
g:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aO != 0 {
		h = aO
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aP == 0 {
		goto e
	}
	l = aP
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if ci == 0 {
		goto W
	}
X:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aT != 0 {
		l = aT
		goto V
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if g == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if cm == 0 {
		c = g
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = 8490473
	if R == aU {
		goto Y
	}
	if R == 0 {
		goto Z
	}
	S = R
	T = aU
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aV != cn {
		goto ab
	}
	aW = 1
	if aV != 0 {
		S = S + aW
		T = T + aW
		goto aa
	}
	s = 1
i:
	if s == 0 {
		c = g
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+36))
	U = *(*int32)(unsafe.Add(a, uint32(co)+8))
	aX = 8611803
	if U == aX {
		goto ac
	}
	if U == 0 {
		goto ad
	}
	V = U
	W = aX
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aY != cp {
		goto af
	}
	aZ = 1
	if aY != 0 {
		V = V + aZ
		W = W + aZ
		goto ae
	}
	t = 1
j:
	if t == 0 {
		c = g
		goto h
	}
	m.StepsLeft = b - 1
	cq = Fn5845(m, l0, g, 1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = cq
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if a0 == 0 {
		goto b
	}
	c = a0
h:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cs == 0 {
		i = c
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = 8510893
	if X == a1 {
		goto ag
	}
	if X == 0 {
		goto ah
	}
	Y = X
	Z = a1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a2 != ct {
		goto aj
	}
	a3 = 1
	if a2 != 0 {
		Y = Y + a3
		Z = Z + a3
		goto ai
	}
	u = 1
k:
	if u == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	a4 = 8611803
	if aa == a4 {
		goto ak
	}
	if aa == 0 {
		goto al
	}
	ab = aa
	ac = a4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a5 != cv {
		goto an
	}
	a6 = 1
	if a5 != 0 {
		ab = ab + a6
		ac = ac + a6
		goto am
	}
	v = 1
l:
	if v == 0 {
		goto u
	}
	ap = 8
v:
	m.StepsLeft = b - 1
	cE = Fn5932(m, l0, l1, c, ap, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cE
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bj == 0 {
		goto b
	}
	i = bj
c:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bk
	m.StepsLeft = b - 1
	cG = Fn5831(m, d+28, bk, l2)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bl = 8695497
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm
	m.StepsLeft = b - 1
	Fn5839(m, l0, i, 3033, 2, bm, bl, 0, 8754587, d+16)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bn == 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[cJ].(func(*base.Module, int32))(m, bn)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aC = bJ
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = f
	aC = k
	goto t
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(bV))) = f
	goto w
D:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = bo
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if bN != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	goto w
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, b0, b1, b2, 16, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b9 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, ca, cb, cc, 16, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto N
P:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = 8553823
	if E == aF {
		goto ap
	}
	if E == 0 {
		goto aq
	}
	F = E
	G = aF
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aG != ce {
		goto as
	}
	aH = 1
	if aG != 0 {
		F = F + aH
		G = G + aH
		goto ar
	}
	o = 1
m:
	if o != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = 8576377
	if H == aI {
		goto at
	}
	if H == 0 {
		goto au
	}
	I = H
	J = aI
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aJ != cf {
		goto aw
	}
	aK = 1
	if aJ != 0 {
		I = I + aK
		J = J + aK
		goto av
	}
	p = 1
n:
	if p == 0 {
		goto U
	}
	goto g
ap:
	o = 1
	goto m
aq:
	o = 0
	goto m
as:
	o = 0
	goto m
at:
	p = 1
	goto n
au:
	p = 0
	goto n
aw:
	p = 0
	goto n
Q:
	q = 1
	goto f
R:
	q = 0
	goto f
T:
	q = 0
	goto f
ax:
	m.StepsLeft = b - 1
	ck = Fn5841(m, l0, l)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto e
W:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = 8576377
	if O == aQ {
		goto ay
	}
	if O == 0 {
		goto az
	}
	P = O
	Q = aQ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aR != cj {
		goto aB
	}
	aS = 1
	if aR != 0 {
		P = P + aS
		Q = Q + aS
		goto aA
	}
	r = 1
o:
	if r != 0 {
		goto ax
	}
	goto X
ay:
	r = 1
	goto o
az:
	r = 0
	goto o
aB:
	r = 0
	goto o
Y:
	s = 1
	goto i
Z:
	s = 0
	goto i
ab:
	s = 0
	goto i
ac:
	t = 1
	goto j
ad:
	t = 0
	goto j
af:
	t = 0
	goto j
u:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cw == 0 {
		i = c
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = 8568250
	if ad == a7 {
		goto aC
	}
	if ad == 0 {
		goto aD
	}
	ae = ad
	af = a7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a8 != cx {
		goto aF
	}
	a9 = 1
	if a8 != 0 {
		ae = ae + a9
		af = af + a9
		goto aE
	}
	w = 1
p:
	if w == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	ba = 8611803
	if ag == ba {
		goto aG
	}
	if ag == 0 {
		goto aH
	}
	ah = ag
	ai = ba
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bb != cz {
		goto aJ
	}
	bc = 1
	if bb != 0 {
		ah = ah + bc
		ai = ai + bc
		goto aI
	}
	x = 1
q:
	if x == 0 {
		goto x
	}
	ap = 7
	goto v
ag:
	u = 1
	goto k
ah:
	u = 0
	goto k
aj:
	u = 0
	goto k
ak:
	v = 1
	goto l
al:
	v = 0
	goto l
an:
	v = 0
	goto l
x:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cA == 0 {
		i = c
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = 8566189
	if aj == bd {
		goto aK
	}
	if aj == 0 {
		goto aL
	}
	ak = aj
	al = bd
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if be != cB {
		goto aN
	}
	bf = 1
	if be != 0 {
		ak = ak + bf
		al = al + bf
		goto aM
	}
	y = 1
r:
	if y == 0 {
		i = c
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bg = 8611803
	if am == bg {
		goto aO
	}
	if am == 0 {
		goto aP
	}
	an = am
	ao = bg
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bh != cD {
		goto aR
	}
	bi = 1
	if bh != 0 {
		an = an + bi
		ao = ao + bi
		goto aQ
	}
	z = 1
s:
	if z == 0 {
		i = c
		goto c
	}
	ap = 6
	goto v
aC:
	w = 1
	goto p
aD:
	w = 0
	goto p
aF:
	w = 0
	goto p
aG:
	x = 1
	goto q
aH:
	x = 0
	goto q
aJ:
	x = 0
	goto q
aK:
	y = 1
	goto r
aL:
	y = 0
	goto r
aN:
	y = 0
	goto r
aO:
	z = 1
	goto s
aP:
	z = 0
	goto s
aR:
	z = 0
	goto s
}
func Fn6230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, l, A, c, s, B, V, C, d, W, q, X, Y, D, Z int32
	var aa, u, E, ab, F, ac, G, ad, h, ae, af, H, I, J, v, K int32
	var ag, e, t, w, g, ah, r, ai, aj, L, ak, N, al, x, O, am int32
	var P, an, Q, ao, i, ap, aq, ar, as, n, at, au, av, f, R, aw int32
	var o, S, p, ax, T, j, k, U int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y + 1
	if l3 != 125 {
		c = z
		goto e
	}
	l = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(l) {
		c = l
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(A != 32)&base.B2i32(A != 9) != 0 {
		c = l
		goto e
	}
	l = l + 1
	goto i
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(l1) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l8)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - V
	C = 0
	if base.B2i32(l2 == C)|base.B2i32(s == 42) == C {
		goto k
	}
	if s == 42 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((as-48)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return k
j:
	if s != 42 {
		goto l
	}
	B = 160
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = B
	j = c
	k = 0
	goto a
l:
	B = 162
	goto m
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(R+128) < uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = f - R
	if s == 42 {
		j = f
		k = 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aw == f {
		goto o
	}
	if l3 != 125 {
		p = f
		goto f
	}
	o = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(o) {
		p = o
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(S != 32)&base.B2i32(S != 9) != 0 {
		p = o
		goto f
	}
	o = o + 1
	goto p
q:
	f = e + 1
	goto d
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 192 {
		h = d
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = W & 63
	if d&32 == 0 {
		goto r
	}
	if d&16 == 0 {
		goto s
	}
	if d&8 == 0 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = 63
	E = aa & u
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	F = ab & u
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	G = ac & u
	if d&4 == 0 {
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	h = ad&63 | (d<<30&1073741824 | q<<24 | G<<18 | F<<12 | E<<6)
b:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[50]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+10513408+h&127<<1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[51]))))
	if H != 13 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
	goto a
r:
	h = d<<6&1984 | q
	goto b
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = X&63 | (d<<12&61440 | q<<6)
	goto b
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	D = 63
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = Y&D | (d<<18&1835008 | q<<12 | Z&D<<6)
	goto b
u:
	h = d<<24&50331648 | q<<18 | G<<12 | F<<6 | E
	goto b
v:
	I = h
	J = H
	v = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J & 255
	if base.B2i32(K == 13)|base.B2i32(I == 95) == 0 {
		goto x
	}
y:
	e = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + 1
	if uint32(l1) <= uint32(t) {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if w < -64 {
		e = t
		goto z
	}
	g = w & 255
	if uint32(w) < 4294967232 {
		i = g
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	r = ah & 63
	if g&32 == 0 {
		i = r | g<<6&1984
		goto c
	}
	if g&16 == 0 {
		goto A
	}
	if g&8 == 0 {
		goto B
	}
	N = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	x = 63
	O = al & x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	P = am & x
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	Q = an & x
	if g&N == 0 {
		i = O | (g<<24&50331648 | r<<18 | P<<12 | Q<<6)
		goto c
	}
	U = 6
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	i = ao&63 | (g<<30&1073741824 | r<<24 | P<<18 | Q<<12 | O<<(uint(U)%32))
c:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&33554430)+uint32(_consts[50]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8+10513408+i&127<<1))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[51]))))
	I = i
	J = ar
	v = t
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[52])))
	if ag != 1 {
		f = v
		goto d
	}
	goto y
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = ai&63 | (g<<12&61440 | r<<6)
	goto c
B:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	L = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = aj&L | (g<<18&1835008 | r<<12 | ak&L<<6)
	goto c
g:
	n = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(n) {
		f = n
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au))))
	if av&16 == 0 {
		f = n
		goto d
	}
	n = n + 1
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 148
	j = f
	k = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 162
	j = f
	k = 0
	goto a
f:
	if uint32(p) < uint32(l1) {
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 142
	j = p
	k = 0
	goto a
E:
	T = 1
	j = p + T
	k = T
	goto a
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l3 == ax {
		goto E
	}
	goto h
	goto h
}
func Fn6255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aj, N, p, ak, O, q, r, o, k, P, x, y, s, al, Q, am int32
	var an, ao, ap, z, c, d, aq, A, e, ar, as, t, at, au, R, av int32
	var aw, B, S, ax, T, ay, U, az, V, f, g, W, h, aA, aB, u int32
	var aC, aD, X, aE, aF, C, Y, aG, Z, aH, aa, aI, ab, aJ, i, j int32
	var l, n, aK, aL, ac, aM, aN, D, ad, aO, E, F, v, aP, aQ, aR int32
	var G, aS, H, I, J, ae, af, ag, K, ah, L, w, ai int32
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(l0) < uint32(aj) {
		goto i
	}
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+129)))
	if ak&2 != 0 {
		ai = 0
		goto g
	}
c:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ai
	m.StepsLeft = b
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	q = O + p
	r = *(*int32)(unsafe.Add(a, uint32(N+92)))
	o = r - p
	k = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if l1 != 0 {
		goto l
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+60)))
	if aO != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aS-k) < uint32(o) {
		goto d
	}
	H = 0
	if o == H {
		L = H
		goto h
	}
	I = q
	J = k
	ae = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af == ag {
		goto o
	}
	L = af - ag
h:
	if L != 0 {
		goto c
	}
	w = k + o
e:
	ai = w - k
	goto g
i:
	N = l2 + l0<<2
	p = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if p != -1 {
		goto k
	}
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	if P&655360 == 0 {
		goto p
	}
	c = q
	d = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+O) <= uint32(c) {
		w = d
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aq) <= uint32(d) {
		goto d
	}
	A = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P&524288 != 0 {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = e
	j = aJ
	l = A
	n = c + 1
a:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[50]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8+10513408+j&127<<1))))
	ac = aL * 12
	if i == j {
		c = n
		d = l
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
	if i == aM+j {
		c = n
		d = l
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[54]))))
	D = aN<<2 + 10475984
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(i) < uint32(ad) {
		goto c
	}
	if i != ad {
		D = D + 4
		goto r
	}
	c = n
	d = l
	goto f
p:
	x = q
	y = p - r
	s = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		w = k + o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(al) <= uint32(s) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q+am))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ao))))
	if an != ap {
		goto c
	}
	z = 1
	x = x + z
	y = y + z
	s = s + z
	goto s
q:
	if uint32(e) < 192 {
		f = e
		g = A
		goto b
	}
	if e&32 == 0 {
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	t = as & 63
	if e&16 == 0 {
		goto u
	}
	if e&8 == 0 {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = 63
	S = aw & B
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	T = ax & B
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	U = ay & B
	if e&4 == 0 {
		goto w
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	V = 6
	f = az&63 | (e<<30&1073741824 | t<<24 | U<<18 | T<<12 | S<<(uint(V)%32))
	g = d + V
b:
	W = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h) < 192 {
		i = f
		j = h
		l = g
		n = W
		goto a
	}
	if h&32 == 0 {
		goto x
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	u = aB & 63
	if h&16 == 0 {
		goto y
	}
	if h&8 == 0 {
		goto z
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = 63
	Y = aF & C
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Z = aG & C
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aa = aH & C
	if h&4 == 0 {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ab = 6
	i = f
	j = aI&63 | (h<<30&1073741824 | u<<24 | aa<<18 | Z<<12 | Y<<(uint(ab)%32))
	l = g
	n = c + ab
	goto a
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	f = e<<6&1984 | ar&63
	g = d + 2
	goto b
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = at&63 | (e<<12&61440 | t<<6)
	g = d + 3
	goto b
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	R = 63
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = au&R | (e<<18&1835008 | t<<12 | av&R<<6)
	g = d + 4
	goto b
w:
	f = e<<24&50331648 | t<<18 | U<<12 | T<<6 | S
	g = d + 5
	goto b
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = f
	j = h<<6&1984 | aA&63
	l = g
	n = c + 2
	goto a
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aC&63 | (h<<12&61440 | u<<6)
	l = g
	n = c + 3
	goto a
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	X = 63
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = f
	j = aD&X | (h<<18&1835008 | u<<12 | aE&X<<6)
	l = g
	n = c + 4
	goto a
A:
	i = f
	j = h<<24&50331648 | u<<18 | aa<<12 | Z<<6 | Y
	l = g
	n = c + 5
	goto a
m:
	E = q
	F = p - r
	v = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		w = k + o
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if uint32(aP) <= uint32(v) {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ != aR {
		goto c
	}
	G = 1
	E = E + G
	F = F + G
	v = v + G
	goto B
o:
	K = 1
	ah = ae - K
	if ah != 0 {
		I = I + K
		J = J + K
		ae = ah
		goto n
	}
	L = H
	goto h
}
func Fn6314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var D, aG, aH, i, aI, E, j, k, F, l, aJ, G, n, H, I, J int32
	var aK, K, aL, aM, L, N, aN, O, o, P, p, aO, Q, q, r, R int32
	var S, aP, T, aQ, aR, U, V, W, f, b, aS, s, t, X, Y, Z int32
	var aT, aa, aU, aV, ab, ac, ad, ae, af, u, g, ag, v, ah, ai, w int32
	var aj, x, ak, y, al, am, aW, an, aX, aY, ao, ap, aq, z, c, aZ int32
	var A, B, ar, as, at, a0, au, a1, a2, av, aw, a3, a4, e, ax, ay int32
	var a5, h, C, a6, az, aA, aB, aC, a7, aD, a8, a9, aE, aF, ba int32
	D = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if aG == D {
		goto b
	}
	i = D
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
	E = aI + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if k == 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))))
	o = O << 2
	P = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	r = int32(int64(aO) | int64(Q<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	f = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = b
	if 236 <= uint32((O-28)&255) {
		goto g
	}
	g = b
	ag = f
h:
	v = k - 1
	if uint32(k) < 257 {
		goto i
	}
	ah = int32(uint32(v)>>7) + 10602880
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	w = ai << 2
	aj = l2 + w
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	y = int32(int64(ag) | int64(ak<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(y)
	if 16-x < g {
		goto k
	}
	z = y
	c = g + x
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	A = v - aZ
	B = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	if 16-B < c {
		goto n
	}
	a4 = int32(int64(z) | int64(A<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(a4)
	e = c + B
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = e
	ax = e
m:
	ay = i + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if uint32(ay) < uint32(a5) {
		i = ay
		goto c
	}
	h = ax
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(aA)
	if 16-C < h {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = C + h
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	h = aH
	goto o
d:
	F = l1 + j<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	H = int32(int64(aJ) | int64(G<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(H)
	if !(16-l < n) {
		e = l + n
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + J
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(I+aK))) = uint8(H)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K + J
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(K+aL))) = uint8(aM)
	L = 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	aN = int32(uint32(G) >> (uint(L-N) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(aN)
	e = l + N - L
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + S
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(R+aP))) = uint8(r)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + S
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(T+aQ))) = uint8(aR)
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	W = int32(uint32(Q) >> (uint(U-V) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(W)
	f = W
	b = p + V - U
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	s = j - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	if 16-t < b {
		goto q
	}
	ae = int32(int64(f) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(ae)
	af = ae
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = u
	g = u
	ag = af
	goto h
q:
	X = int32(int64(f) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + Z
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(Y+aT))) = uint8(X)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa + Z
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(aa+aU))) = uint8(aV)
	ab = 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	ad = int32(uint32(s&65535) >> (uint(ab-ac) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(ad)
	af = ad
	u = ac + t - ab
	goto r
i:
	ah = v + 10602624
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + am
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(al+aW))) = uint8(y)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an + am
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(aq)
	z = aq
	c = ap + x - ao
	goto l
n:
	ar = int32(int64(z) | int64(A<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	a3 = int32(uint32(A&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(a3)
	e = aw + B - av
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aB+a7))) = uint8(aA)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = aF + C - aE
	m.StepsLeft = d
	return
}
func Fn6319(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, di, as, dj, K, L, dk, at, au, dl, dm, y, dn, do, s, av int32
	var dp, aw, f, ax, ay, az, z, aA, aB, aC, aD, aE, aF, aG, j, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var dq, aY, aZ, a0, a1, A, a2, a3, a4, a5, a6, a7, a8, k, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, B, bp int32
	var g, C, c, bq, dr, h, ds, dt, du, br, l, n, dv, N, O, bs int32
	var bt, bu, P, bv, bw, bx, by, bz, Q, e, dw, bA, dx, bB, dy, bC int32
	var dz, bD, dA, bE, dB, bF, dC, bG, dD, bH, dE, bI, dF, bJ, dG, bK int32
	var dH, bL, dI, bM, dJ, bN, dK, bO, dL, R, bP, bQ, bR, D, E, bS int32
	var S, o, bT, bU, bV, bW, d, bX, bY, bZ, dM, b0, dN, b1, dO, b2 int32
	var dP, b3, dQ, b4, dR, b5, dS, b6, dT, b7, dU, b8, dV, b9, dW, ca int32
	var dX, cb, dY, cc, dZ, cd, d0, ce, cf, d1, F, T, cg, ch, G, U int32
	var t, V, W, ci, cj, ck, X, cl, cm, cn, Y, co, cp, d2, Z, cq int32
	var cr, cs, ct, aa, ab, cu, p, cv, cw, d3, cx, d4, cy, d5, cz, d6 int32
	var ac, cA, cB, cC, u, ad, cD, d7, cE, cF, ae, cG, cH, cI, af, cJ int32
	var cK, d8, ag, cL, cM, cN, cO, ah, ai, cP, q, cQ, cR, d9, cS, ea int32
	var cT, eb, cU, ec, aj, cV, cW, cX, ak, al, cY, ed, ee, cZ, c0, c1 int32
	var am, ef, eg, eh, ei, ej, c2, v, an, c3, ek, c4, c5, c6, c7, el int32
	var c8, c9, da, w, ao, em, en, H, eo, ep, ap, db, eq, aq, er, es int32
	var ar, r, et, eu, x, dc, dd, I, ev, de, df, dg, J, ew, ex, dh int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	as = di
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	L = dj - (as + K)
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(i-262+dk) <= uint32(K) {
		goto k
	}
	B = L
	bp = K
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if C == 0 {
		goto b
	}
	if uint32(C) < uint32(B) {
		goto m
	}
	c = B
n:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if B != 0 {
		goto o
	}
	c2 = bq
p:
	v = c2 + c
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	if uint32(an+v) < 3 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c4 = ek - an
	c5 = c3 + c4
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c5+1))))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c9 = c7 & int32(int64(el)^int64(c6<<(uint(c8)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c9
	da = c9
	w = c4
	ao = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = 1
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(w+(c3+2)))))
	ap = int32(int64(ep)^int64(da<<(uint(c8)%32))) & c7
	db = eo + ap<<(uint(H)%32)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	*(*uint16)(unsafe.Add(a, uint32(em+en&w<<(uint(H)%32)))) = uint16(eq)
	aq = ao - H
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ap
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(w)
	if 2 < uint32(v+aq) {
		da = ap
		w = w + H
		ao = aq
		goto q
	}
c:
	if 261 < uint32(v) {
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es != 0 {
		as = v
		goto j
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	if uint32(ar) <= uint32(r) {
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = et + eu
	if uint32(r) < uint32(x) {
		goto r
	}
	de = x + 258
	if uint32(de) <= uint32(r) {
		goto d
	}
	df = de - r
	dg = ar - r
	if uint32(df) < uint32(dg) {
		goto s
	}
	J = dg
t:
	if J != 0 {
		goto u
	}
v:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	dh = ex + J
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = dh
d:
	m.StepsLeft = b
	return
k:
	at = i - L
	if at != 0 {
		goto x
	}
y:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = dl - i
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	y = dm - i
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dn - i
	do = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	if uint32(y) < uint32(do) {
		goto z
	}
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	av = 1
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aw = dp + s<<(uint(av)%32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = s & 3
	if ax != 0 {
		goto B
	}
	aE = s
	aF = aw
C:
	if 3 <= uint32(s-av) {
		goto D
	}
E:
	aX = 1
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aY = dq + f<<(uint(aX)%32)
	aZ = f & 3
	if aZ == 0 {
		goto F
	}
	a0 = aZ
	a1 = aY
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = a1 - 2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	a3 = a2 - f
	if uint32(a3) <= uint32(a2) {
		goto H
	}
	a4 = 0
I:
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a4)
	a5 = a0 - 1
	if a5 != 0 {
		a0 = a5
		a1 = A
		goto G
	}
	a6 = f & -4
	a7 = A
J:
	if 3 <= uint32(f-aX) {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = 1
	B = L + i
	bp = y
	goto l
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, au, au+i, at)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = y
	goto A
B:
	ay = ax
	az = aw
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = az - 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aB = aA - f
	if uint32(aB) <= uint32(aA) {
		goto N
	}
	aC = 0
O:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aC)
	aD = ay - 1
	if aD != 0 {
		ay = aD
		az = z
		goto M
	}
	aE = s & -4
	aF = z
	goto C
N:
	aC = aB
	goto O
D:
	aG = aE
	j = aF - 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aI = aH - f
	if uint32(aI) <= uint32(aH) {
		goto Q
	}
	aJ = 0
R:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aJ)
	aK = j + 6
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aM = aL - f
	if uint32(aM) <= uint32(aL) {
		goto S
	}
	aN = 0
T:
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aN)
	aO = j + 4
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	aQ = aP - f
	if uint32(aQ) <= uint32(aP) {
		goto U
	}
	aR = 0
V:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aR)
	aS = j + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	aU = aT - f
	if uint32(aU) <= uint32(aT) {
		goto W
	}
	aV = 0
X:
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(aV)
	aW = aG - 4
	if aW != 0 {
		aG = aW
		j = j - 8
		goto P
	}
	goto E
Q:
	aJ = aI
	goto R
S:
	aN = aM
	goto T
U:
	aR = aQ
	goto V
W:
	aV = aU
	goto X
F:
	a6 = f
	a7 = aY
	goto J
H:
	a4 = a3
	goto I
K:
	a8 = a6
	k = a7 - 8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ba = a9 - f
	if uint32(ba) <= uint32(a9) {
		goto Z
	}
	bb = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bb)
	bc = k + 6
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	be = bd - f
	if uint32(be) <= uint32(bd) {
		goto ab
	}
	bf = 0
ac:
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(bf)
	bg = k + 4
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	bi = bh - f
	if uint32(bi) <= uint32(bh) {
		goto ad
	}
	bj = 0
ae:
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(bj)
	bk = k + 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	bm = bl - f
	if uint32(bm) <= uint32(bl) {
		goto af
	}
	bn = 0
ag:
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(bn)
	bo = a8 - 4
	if bo != 0 {
		a8 = bo
		k = k - 8
		goto Y
	}
	goto L
Z:
	bb = ba
	goto aa
ab:
	bf = be
	goto ac
ad:
	bj = bi
	goto ae
af:
	bn = bm
	goto ag
m:
	c = C
	goto n
o:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = dr + bp + bq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C - c
	if c != 0 {
		goto ah
	}
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+24))
	switch du - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
e:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eh + c
	ei = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ei + c
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c2 = ej
	goto p
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, h, ds, c)
	goto ai
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	eg = Fn2087(m, ef, h, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eg
	goto e
aj:
	br = *(*int32)(unsafe.Add(a, uint32(g)+48))
	l = br & 65535
	n = int32(uint32(br) >> 16)
	if c == 1 {
		goto al
	}
	if h != 0 {
		goto am
	}
	c1 = 1
an:
	am = c1
f:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = am
	goto e
al:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	N = l + dv
	if 65520 < uint32(N) {
		goto ao
	}
	O = N
ap:
	bs = O + n
	bt = bs << 16
	if 65520 < uint32(bs) {
		goto aq
	}
	bu = bt
ar:
	am = bu | O
	goto f
ao:
	O = N - 65521
	goto ap
aq:
	bu = bt + 983040
	goto ar
am:
	if 16 <= uint32(c) {
		goto as
	}
	if c == 0 {
		u = l
		ad = n
		goto g
	}
	cj = c & 3
	if cj == 0 {
		goto at
	}
	ck = c
	X = h
	cl = l
	cm = n
	cn = cj
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	co = X + Y
	cp = ck - Y
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = cl + d2
	cq = Z + cm
	cr = cn - Y
	if cr != 0 {
		ck = cp
		X = co
		cl = Z
		cm = cq
		cn = cr
		goto au
	}
	cs = cp
	ct = co
	aa = Z
	ab = cq
av:
	if uint32(c) < 4 {
		u = aa
		ad = ab
		goto g
	}
	cu = cs
	p = ct
	cv = aa
	cw = ab
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cx = cv + d3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	cy = cx + d4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	cz = cy + d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	ac = cz + d6
	cA = ac + (cz + (cy + (cx + cw)))
	cB = 4
	cC = cu - cB
	if cC != 0 {
		cu = cC
		p = p + cB
		cv = ac
		cw = cA
		goto aw
	}
	u = ac
	ad = cA
g:
	cD = 65521
	d7 = base.I32_rem_u_s(ad, cD)
	if 65520 < uint32(u) {
		goto ax
	}
	cE = u
ay:
	am = d7<<16 | cE
	goto f
h:
	c1 = c0<<16 | cZ
	goto an
a:
	cY = 65521
	ed = base.I32_rem_u_s(al, cY)
	ee = base.I32_rem_u_s(ak, cY)
	cZ = ee
	c0 = ed
	goto h
i:
	if uint32(t) < 4 {
		ak = ah
		al = ai
		goto a
	}
	cP = cN
	q = cO
	cQ = ah
	cR = ai
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cS = cQ + d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	cT = cS + ea
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	cU = cT + eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	aj = cU + ec
	cV = aj + (cU + (cT + (cS + cR)))
	cW = 4
	cX = cP - cW
	if cX != 0 {
		cP = cX
		q = q + cW
		cQ = aj
		cR = cV
		goto az
	}
	ak = aj
	al = cV
	goto a
aA:
	cF = t
	ae = U
	cG = V
	cH = W
	cI = ci
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	cJ = ae + af
	cK = cF - af
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ag = cG + d8
	cL = ag + cH
	cM = cI - af
	if cM != 0 {
		cF = cK
		ae = cJ
		cG = ag
		cH = cL
		cI = cM
		goto aB
	}
	cN = cK
	cO = cJ
	ah = ag
	ai = cL
	goto i
as:
	if 5552 <= uint32(c) {
		goto aC
	}
	bT = h
	bU = c
	bV = l
	bW = n
aD:
	d = bT
	bX = bU
	bY = bV
	bZ = bW
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b0 = bY + dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	b1 = b0 + dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	b2 = b1 + dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	b3 = b2 + dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	b4 = b3 + dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	b5 = b4 + dR
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	b6 = b5 + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	b7 = b6 + dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	b8 = b7 + dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	b9 = b8 + dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	ca = b9 + dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cb = ca + dX
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	cc = cb + dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	cd = cc + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	ce = cd + d0
	cf = 15
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+cf))))
	F = ce + d1
	T = b0 + bZ + b1 + b2 + b3 + b4 + b5 + b6 + b7 + b8 + b9 + ca + cb + cc + cd + ce + F
	cg = 16
	ch = d + cg
	G = bX - cg
	if uint32(cf) < uint32(G) {
		d = ch
		bX = G
		bY = F
		bZ = T
		goto aE
	}
	if G == 0 {
		ak = F
		al = T
		goto a
	}
	U = ch
	t = G
	V = F
	W = T
aF:
	ci = t & 3
	if ci != 0 {
		goto aA
	}
	cN = t
	cO = U
	ah = V
	ai = W
	goto i
aC:
	P = h
	bv = c
	bw = l
	bx = n
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bw
	bz = bx
	Q = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = P + Q
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bA = by + dw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bB = bA + dx
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bC = bB + dy
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bD = bC + dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bE = bD + dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bF = bE + dB
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bG = bF + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bH = bG + dD
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bI = bH + dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bJ = bI + dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bK = bJ + dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	bL = bK + dH
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bM = bL + dI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bN = bM + dJ
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bO = bN + dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	R = bO + dL
	bP = bA + bz + bB + bC + bD + bE + bF + bG + bH + bI + bJ + bK + bL + bM + bN + bO + R
	bQ = Q + 16
	if bQ != 5552 {
		by = R
		bz = bP
		Q = bQ
		goto aH
	}
	bR = 65521
	D = base.I32_rem_u_s(bP, bR)
	E = base.I32_rem_u_s(R, bR)
	bS = 5552
	S = P + bS
	o = bv - bS
	if 5551 < uint32(o) {
		P = S
		bv = o
		bw = E
		bx = D
		goto aG
	}
	if o == 0 {
		cZ = E
		c0 = D
		goto h
	}
	if uint32(o) < 16 {
		U = S
		t = o
		V = E
		W = D
		goto aF
	}
	bT = S
	bU = o
	bV = E
	bW = D
	goto aD
at:
	cs = c
	ct = h
	aa = l
	ab = n
	goto av
ax:
	cE = u - cD
	goto ay
r:
	dc = 258
	dd = ar - x
	if uint32(dc) <= uint32(dd) {
		goto aI
	}
	I = dd
aJ:
	if I != 0 {
		goto aK
	}
aL:
	dh = x + I
	goto w
aI:
	I = dc
	goto aJ
aK:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, ev+x, int32(0), I)
	goto aL
s:
	J = df
	goto t
u:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, ew+r, int32(0), J)
	goto v
}
func Fn6484(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, av, c, L, aw, d, N, z, i, l, ax, O, P, A, B, Q int32
	var R, ay, az, S, n, T, o, U, aA, aB, V, aC, W, aD, aE, aF int32
	var aG, X, Y, aH, Z, C, aI, aJ, aK, aL, aa, p, aM, ab, aN, g int32
	var e, ac, D, j, q, aO, ad, ae, E, F, af, ag, aP, aQ, ah, r int32
	var ai, s, aj, aR, aS, ak, aT, al, aU, aV, aW, aX, am, an, aY, ao int32
	var G, aZ, a0, a1, a2, ap, t, a3, aq, a4, h, H, a5, a6, ar, as int32
	var a7, a8, u, v, w, x, a9, I, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, J, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, at, bz, bA, y, au, bB, bC, k, bD, bE, bF, bG, bH, K int32
	var bI, bJ, bK, bL int32
	_ = bz
	f = 0
	av = m.G0
	c = av - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L&-2 != 2 {
		goto q
	}
	d = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto r
	}
	V = N
s:
	switch V&255 - 4 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	W = 1
	m.StepsLeft = b - 1
	aD = Fn703(m, d, c+104, c+100, W)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto v
	}
w:
	g = 0
c:
	e = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 8 {
		goto x
	}
	ak = ac
y:
	switch ak&255 - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	al = 2
	m.StepsLeft = b - 1
	aU = Fn703(m, e, c+96, c+92, al)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto B
	}
C:
	h = 0
d:
	if L == 2 {
		goto e
	}
	H = l0 + 80
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a5 - 1 {
	case 0:
		ar = 0
		goto l
	default:
	case 3:
		goto D
	}
	as = 3
	m.StepsLeft = b - 1
	a7 = Fn696(m, H, c+88, as)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto e
	}
	u = H
	v = 1
	w = as
	x = 9
f:
	m.StepsLeft = b - 1
	Fn672(m, x, w, 0, v, u)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
g:
	m.G0 = c + 112
	m.StepsLeft = b
	return
e:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	ba = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = I
	m.StepsLeft = b - 1
	bc = Fn6474(m, c+84, c+108, g, ba, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == -1 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bf < 0 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	m.StepsLeft = b - 1
	bj = Fn6474(m, c+80, c+108, h, bh, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == -1 {
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bm < 0 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if J < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	br = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	bt = Fn6428(m, bq, br, bs, c+76, J)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	switch bt - 1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if au == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	k = au - 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k+(bB+bC)))))
	if bD|base.B2i32(k == -1) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	k = k - 1
	goto O
q:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		u = f
		v = f
		w = f
		x = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
t:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ab
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aN
	g = ab
	goto c
v:
	aF = *(*int32)(unsafe.Add(a, _consts[68]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 10 {
		goto P
	}
	Z = d
	C = X
Q:
	switch C {
	case 0:
		aa = 8510066
		goto n
	default:
	case 2:
		goto R
	case 3:
		goto S
	case 8:
		goto T
	}
	m.StepsLeft = b - 1
	aL = Fn667(m, C)
	a = m.M
	b = m.StepsLeft
	p = aL
h:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aG
	m.StepsLeft = b - 1
	Fn678(m, 1, 8499447, c - -64)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	u = d
	v = 0
	w = W
	x = 1
	goto f
u:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aC
	goto w
r:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, _consts[68]))
	if i == 0 {
		g = z
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if l == i {
		g = z
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ax&1 != 0 {
		goto U
	}
	S = l
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(n == i)
	if n == i {
		o = T
		goto i
	}
	if n != 0 {
		S = n
		goto V
	}
	o = T
i:
	U = o
W:
	if U != 0 {
		goto X
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	V = aB
	goto s
U:
	O = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if O == 0 {
		goto Y
	}
	P = O + 1
	A = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = P - 1
	Q = 0
	R = base.B2i32(B != Q)
	if B == Q {
		o = R
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+288))
	az = *(*int32)(unsafe.Add(a, uint32(ay+A)))
	if az != i {
		P = B
		A = A + 4
		goto Z
	}
	o = R
	goto i
Y:
	U = 0
	goto W
X:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	g = aA
	goto c
P:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	C = aH
	goto Q
n:
	p = aa
	goto h
S:
	aa = 8535465
	goto n
R:
	p = 8542427
	goto h
T:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	p = aK + 16
	goto h
z:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aq
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = a4
	h = aq
	goto d
B:
	aW = *(*int32)(unsafe.Add(a, _consts[68]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if am == 10 {
		goto aa
	}
	ao = e
	G = am
ab:
	switch G {
	case 0:
		ap = 8510066
		goto o
	default:
	case 2:
		goto ac
	case 3:
		goto ad
	case 8:
		goto ae
	}
	m.StepsLeft = b - 1
	a2 = Fn667(m, G)
	a = m.M
	b = m.StepsLeft
	t = a2
j:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	m.StepsLeft = b - 1
	Fn678(m, 2, 8499447, c+48)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = e
	v = 0
	w = al
	x = 1
	goto f
A:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aT
	goto C
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, _consts[68]))
	if j == 0 {
		h = D
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if q == j {
		h = D
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aO&1 != 0 {
		goto af
	}
	ah = q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(r == j)
	if r == j {
		s = ai
		goto k
	}
	if r != 0 {
		ah = r
		goto ag
	}
	s = ai
k:
	aj = s
ah:
	if aj != 0 {
		goto ai
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ak = aS
	goto y
af:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ad == 0 {
		goto aj
	}
	ae = ad + 1
	E = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = ae - 1
	af = 0
	ag = base.B2i32(F != af)
	if F == af {
		s = ag
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+E)))
	if aQ != j {
		ae = F
		E = E + 4
		goto ak
	}
	s = ag
	goto k
aj:
	aj = 0
	goto ah
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	h = aR
	goto d
aa:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	ao = an + 8
	G = aY
	goto ab
o:
	t = ap
	goto j
ad:
	ap = 8535465
	goto o
ac:
	t = 8542427
	goto j
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	t = a1 + 16
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ar
	goto e
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = a6
	goto l
b:
	if g == 0 {
		goto al
	}
p:
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+80)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto g
E:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 1, 8604362, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 2, 8604362, c+16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c+32)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
J:
	m.StepsLeft = b - 1
	Fn4474(m, 8409922, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
N:
	by = *(*int32)(unsafe.Add(a, _consts[69]))
	at = 0
	m.StepsLeft = b - 1
	bz = Fn527(m, by, at, 8481595, at)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8409934, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
L:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
K:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8409934, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
am:
	if g == 0 {
		goto an
	}
ao:
	if h == 0 {
		goto ap
	}
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bH = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	K = Fn6441(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K-12))) = J
	*(*int32)(unsafe.Add(a, uint32(K-8))) = bG
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto g
m:
	goto am
an:
	m.StepsLeft = b - 1
	Fn6401(m, c+84)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6401(m, c+80)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto aq
al:
	m.StepsLeft = b - 1
	Fn6401(m, c+84)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn6876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b5, d, e, b6, n, ay, az, b7, t, aA, aB, aC, u, aD, aE, aF int32
	var b8, o, v, b9, ca, aG, w, aH, aI, cb, aJ, aK, cc, f, x, y int32
	var cd, aL, z, ce, cf, aM, i, A, aN, cg, ch, ci, aO, cj, ck, aP int32
	var cl, cm, aQ, aR, cn, co, aS, B, cp, cq, cr, cs, ct, aT, aU, aV int32
	var C, D, E, aW, cu, cv, aX, F, aY, cw, cx, G, H, aZ, cy, a0 int32
	var cz, cA, cB, a1, a2, a3, I, J, K, a4, cC, cD, a5, L, a6, cE int32
	var cF, N, O, a7, cG, cH, p, a8, a9, P, Q, R, ba, cI, cJ, bb int32
	var S, bc, cK, cL, T, U, bd, cM, cN, be, bf, bg, V, W, X, bh int32
	var cO, cP, bi, Y, bj, cQ, cR, Z, aa, bk, cS, cT, q, bl, bm, ab int32
	var ac, ad, bn, cU, cV, bo, ae, bp, cW, cX, af, ag, bq, cY, cZ, br int32
	var c0, bs, bt, c1, ah, bu, bv, bw, ai, bx, by, bz, c2, r, aj, c3 int32
	var c4, bA, ak, bB, bC, c5, bD, bE, c6, g, al, am, c7, bF, an, c8 int32
	var c9, bG, j, ao, bH, da, db, dc, bI, dd, de, bJ, k, bK, df, dg int32
	var dh, bL, h, di, dj, dk, dl, dm, bM, dn, l, ap, do, dp, bN, aq int32
	var bO, bP, dq, dr, s, bQ, ds, ar, dt, bR, bS, du, as, at, au, dv int32
	var dw, bT, av, dx, aw, dy, dz, bU, ax, bV, bW, dA, dB, dC, bX, bY int32
	var bZ, b0, dD, dE, dF, dG, dH, dI, b1, b2, b3, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, b4, c int32
	_, _, _, _, _, _ = cx, cF, cL, cR, cX, dL
	b5 = m.G0
	d = b5 - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if b6&1 != 0 {
		goto E
	}
	switch e - 173 {
	case 0, 8:
		goto k
	case 1, 2, 3, 4, 9, 10, 14, 15:
		goto f
	case 5:
		goto F
	case 6, 11, 13:
		goto G
	case 7, 12, 16:
		goto H
	default:
	}
	switch e - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto f
	case 3:
		goto K
	case 4:
		goto L
	default:
	}
	switch e - 35 {
	case 0:
		goto M
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto N
	case 6:
		goto O
	default:
	}
	if e == 87 {
		goto P
	}
	if e == 106 {
		goto Q
	}
	if e == 161 {
		goto k
	}
f:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dK)
	m.StepsLeft = b - 1
	dL = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dN != 0 {
		goto R
	}
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dR)
	b4 = 1
S:
	c = b4
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
h:
	b3 = 1
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, b3)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	c = b3
	goto b
o:
	b1 = e - 31
	if int32(1)<<(uint(b1)%32)&1553 != 0 {
		goto T
	}
	b2 = 0
U:
	if b2 != 0 {
		goto h
	}
	if e != 101 {
		goto f
	}
	goto h
k:
	m.StepsLeft = b - 1
	dH = Fn6881(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = dH
	goto b
E:
	n = e - 178
	if 11 < uint32(n) {
		goto o
	}
	if int32(1)<<(uint(n)%32)&2502 != 0 {
		goto h
	}
	if n != 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = b7 + az<<2 - 4
	aA = az + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 0
	aC = aA - 1
	if aC == aB {
		o = aB
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.B2i32(178 == aE)&base.B2i32(aD == 2) != 0 {
		o = u
		goto p
	}
	aF = 0
	m.StepsLeft = b - 1
	b8 = Fn6886(m, aE, aD, 64)
	a = m.M
	b = m.StepsLeft
	if b8 == aF {
		t = t - 4
		aA = aC
		goto W
	}
	o = aF
p:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = v
	w = b9
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = w - 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+aI<<2)))
	if cb != o {
		aG = aH
		w = aI
		goto X
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	x = aK<<2 + cc - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto aa
	}
c:
	c = 1
	goto b
V:
	if n != 3 {
		goto o
	}
	goto k
q:
	f = f - 1
	x = x - 4
	goto Z
aa:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	cd = base.B2i32(f != 1)
	if cd == 0 {
		goto ab
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cf != 2 {
		goto q
	}
	aM = y
ac:
	i = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	switch i - 178 {
	case 0:
		goto ad
	case 1, 6, 8:
		goto ae
	case 2, 7:
		goto af
	case 3:
		goto ag
	case 4, 5, 9, 10:
		goto i
	case 11:
		goto ah
	default:
	}
	switch i - 31 {
	case 0:
		goto ai
	case 1, 2, 3:
		goto i
	case 4:
		goto aj
	default:
	}
	switch i - 97 {
	case 0:
		goto ak
	case 1, 2, 3:
		goto i
	case 4:
		goto al
	default:
	}
	if i == 41 {
		goto am
	}
	if i != 89 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3516
	goto c
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL != 0 {
		goto an
	}
	z = y
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ce == 2 {
		aM = z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto c
an:
	z = aL
	goto ao
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto c
i:
	if f != 1 {
		goto q
	}
	goto l
al:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	if ck == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3525
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto c
ak:
	if f == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3517
	goto c
ag:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aN != 0 {
		goto aq
	}
	aO = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aO
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3524
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3523
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3520
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	goto c
af:
	if f == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3521
	goto c
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(cg+ch*(aN-1))))
	aO = ci
	goto ar
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3536
	goto c
g:
	c = 1
	goto b
e:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dE == 0 {
		goto as
	}
at:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dG)+144)) = 3
	c = 1
	goto b
au:
	bX = s - 18
	if int32(1)<<(uint(bX)%32)&4210721 != 0 {
		goto av
	}
	bY = 0
aw:
	if bY != 0 {
		c = l
		goto b
	}
	bZ = s - 168
	if int32(1)<<(uint(bZ)%32)&272629761 != 0 {
		goto ax
	}
	b0 = 0
ay:
	if base.B2i32(s == 55)|b0 != 0 {
		c = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 11)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	c = l
	goto b
I:
	m.StepsLeft = b - 1
	dB = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	c = dB
	goto b
P:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ar = 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dt != 0 {
		c = ar
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bR)))
	as = 1 - bS
	at = du + bS<<2 - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 1 {
		goto aA
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if 181 == dv {
		goto aB
	}
aC:
	as = as + 1
	at = at - 4
	goto az
Q:
	bJ = l1 + 24
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if k == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bK == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(bK)+28))
	if df != 35 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if dg != 6 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bL = 6
	h = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != bL {
		goto aF
	}
aG:
	if uint32(bL) <= uint32(h) {
		goto aH
	}
m:
	bJ = k + 28
	goto aD
F:
	br = 0
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, br)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = c1 + bt<<2 - 4
	bu = bt + 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 0
	bw = bu - 1
	if bw == bv {
		r = bv
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if base.B2i32(178 == by)&base.B2i32(bx == 2) != 0 {
		r = ai
		goto r
	}
	bz = 0
	m.StepsLeft = b - 1
	c2 = Fn6886(m, by, bx, 64)
	a = m.M
	b = m.StepsLeft
	if c2 == bz {
		ah = ah - 4
		bu = bw
		goto aI
	}
	r = bz
r:
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bA = aj
	ak = c3
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ak - 1
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+bC<<2)))
	if c5 != r {
		bA = bB
		ak = bC
		goto aJ
	}
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	g = bE
	al = bE<<2 + c6 - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto aM
	}
d:
	c = br
	goto b
H:
	q = 0
	base.MemoryFill(m, d, q, int32(48))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ab = base.B2i32(bm == q)
	ac = bl
	ad = q
	bn = bm
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto aN
	}
	bo = ac
	ae = ad
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	switch bp - 178 {
	case 0, 3:
		goto aP
	case 1, 2:
		goto t
	default:
	}
	if bp != 101 {
		goto t
	}
aP:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cW == 2 {
		goto aQ
	}
t:
	m.StepsLeft = b - 1
	cX = Fn2339(m, bo)
	a = m.M
	b = m.StepsLeft
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bq == af {
		bo = ag
		ae = af
		goto aO
	}
	ab = 0
	ac = ag
	ad = af
	bn = bq
	goto s
G:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	V = base.B2i32(bg == be)
	W = bf
	X = be
	bh = bg
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto aR
	}
	bi = W
	Y = X
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	switch bj - 178 {
	case 0, 3:
		goto aT
	case 1, 2:
		goto v
	default:
	}
	if bj != 101 {
		goto v
	}
aT:
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cQ == 2 {
		goto aU
	}
v:
	m.StepsLeft = b - 1
	cR = Fn2339(m, bi)
	a = m.M
	b = m.StepsLeft
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bk == Z {
		bi = aa
		Y = Z
		goto aS
	}
	V = 0
	W = aa
	X = Z
	bh = bk
	goto u
N:
	p = 0
	base.MemoryFill(m, d, p, int32(48))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	P = base.B2i32(a9 == p)
	Q = a8
	R = p
	ba = a9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto aV
	}
	bb = Q
	S = R
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	switch bc - 178 {
	case 0, 3:
		goto aX
	case 1, 2:
		goto x
	default:
	}
	if bc != 101 {
		goto x
	}
aX:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cK == 2 {
		goto aY
	}
x:
	m.StepsLeft = b - 1
	cL = Fn2339(m, bb)
	a = m.M
	b = m.StepsLeft
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bd == T {
		bb = U
		S = T
		goto aW
	}
	P = 0
	Q = U
	R = T
	ba = bd
	goto w
O:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	I = base.B2i32(a3 == a1)
	J = a2
	K = a1
	a4 = a3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto aZ
	}
	a5 = J
	L = K
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	switch a6 - 178 {
	case 0, 3:
		goto a1
	case 1, 2:
		goto z
	default:
	}
	if a6 != 101 {
		goto z
	}
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cE == 2 {
		goto a2
	}
z:
	m.StepsLeft = b - 1
	cF = Fn2339(m, a5)
	a = m.M
	b = m.StepsLeft
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if a7 == N {
		a5 = O
		L = N
		goto a0
	}
	I = 0
	J = O
	K = N
	a4 = a7
	goto y
M:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	C = base.B2i32(aV == aT)
	D = aU
	E = aT
	aW = aV
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto a3
	}
	aX = D
	F = E
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	switch aY - 178 {
	case 0, 3:
		goto a5
	case 1, 2:
		goto B
	default:
	}
	if aY != 101 {
		goto B
	}
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cw == 2 {
		goto a6
	}
B:
	m.StepsLeft = b - 1
	cx = Fn2339(m, aX)
	a = m.M
	b = m.StepsLeft
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aZ == G {
		aX = H
		F = G
		goto a4
	}
	C = 0
	D = H
	E = G
	aW = aZ
	goto A
L:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 30)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto g
K:
	m.StepsLeft = b - 1
	cr = Fn6915(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = 2
	aR = *(*int32)(unsafe.Add(a, uint32(cl+cm<<(uint(aQ)%32)-4)))
	cn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if cn != aQ {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = co - 178
	if base.B2i32(11 < uint32(aS))|base.B2i32(int32(1)<<(uint(aS)%32)&2371 == 0) != 0 {
		goto f
	}
	B = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(B)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3522
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cq
	c = B
	goto b
a:
	m.StepsLeft = b
	return 0
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	a0 = Fn2338(m, cy, 12719044)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = a0
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cA = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3523
	goto g
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+aW<<2-4)))
	C = 1
	E = cv
	goto A
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
a2:
	m.StepsLeft = b - 1
	cG = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3524
	goto g
aZ:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+a4<<2-4)))
	I = 1
	K = cD
	goto y
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aY:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 41
	m.StepsLeft = b - 1
	cM = Fn6863(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3524
	c = p
	goto b
aV:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+ba<<2-4)))
	P = 1
	R = cJ
	goto w
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aU:
	m.StepsLeft = b - 1
	cS = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3520
	goto g
aR:
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+bh<<2-4)))
	V = 1
	X = cP
	goto u
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aQ:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 179
	m.StepsLeft = b - 1
	cY = Fn6863(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3520
	c = q
	goto b
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+bn<<2-4)))
	ab = 1
	ad = cV
	goto s
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
C:
	g = g - 1
	al = al - 4
	goto aL
aM:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	c7 = base.B2i32(g != 1)
	if c7 == 0 {
		goto bc
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if c9 != 2 {
		goto C
	}
	bG = am
bd:
	j = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	switch j - 178 {
	case 0:
		goto be
	case 1, 6, 8:
		goto bf
	case 2, 7:
		goto bg
	case 3:
		goto bh
	case 4, 5, 9, 10:
		goto j
	case 11:
		goto bi
	default:
	}
	switch j - 31 {
	case 0:
		goto bj
	case 1, 2, 3:
		goto j
	case 4:
		goto bk
	default:
	}
	switch j - 97 {
	case 0:
		goto bl
	case 1, 2, 3:
		goto j
	case 4:
		goto bm
	default:
	}
	if j == 41 {
		goto bn
	}
	if j != 89 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3516
	goto d
bc:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bF != 0 {
		goto bo
	}
	an = am
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if c8 == 2 {
		bG = an
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto d
bo:
	an = bF
	goto bp
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto d
j:
	if g != 1 {
		goto C
	}
	goto n
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if de == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3525
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto d
bl:
	if g == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3517
	goto d
bh:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bH != 0 {
		goto br
	}
	bI = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bI
	goto d
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3524
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3523
	goto d
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3520
	goto d
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	goto d
bg:
	if g == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3521
	goto d
br:
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	db = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(da+db*(bH-1))))
	bI = dc
	goto bs
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3536
	goto d
aH:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bM = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bM == 0 {
		goto bt
	}
	l = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	do = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	bN = ap
	aq = do
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = aq - 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+bP<<2)))
	if dq != bM {
		bN = bO
		aq = bP
		goto bu
	}
bv:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dr&2 == 0 {
		c = l
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bQ = s - 100
	if base.B2i32(24 < uint32(bQ))|base.B2i32(int32(1)<<(uint(bQ)%32)&16810081 == 0) != 0 {
		goto au
	}
	c = l
	goto b
aF:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+h))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[70]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[70]))))
	if dj == dl {
		h = h + 1
		goto aE
	}
	goto aG
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
bw:
	if bT != 0 {
		c = ar
		goto b
	}
	m.StepsLeft = b - 1
	av = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if av == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	bU = aw
	ax = dy
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = ax - 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bW<<2)))
	if dA != av {
		bU = bV
		ax = bW
		goto by
	}
bz:
	c = ar
	goto b
D:
	goto bw
bA:
	bT = au
	goto D
aA:
	bT = 0
	goto D
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if dw == 2 {
		goto bA
	}
	goto aC
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
av:
	bY = base.B2i32(uint32(bX) <= 22)
	goto aw
ax:
	b0 = base.B2i32(uint32(bZ) <= 28)
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto at
T:
	b2 = base.B2i32(uint32(b1) <= 10)
	goto U
R:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dO == 0 {
		goto bB
	}
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dQ)+144)) = 3
	b4 = 1
	goto S
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bC
}
func Fn7411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aE, e, aF, aG, aH, t, aI, I, u, aJ, aK, aL, aM, v, aN int32
	var aO, J, aP, K, aQ, aR, aS, aT, aU, g, aV, aW, w, aX, aY, aZ int32
	var a0, a1, a2, a3, L, N, p, a4, a5, O, a6, x, P, a7, f, c int32
	var a8, a9, Q, ba, R, S, bb, bc, d, y, T, U, V, W, z, bd int32
	var X, be, bf, l, bg, Y, bh, Z, i, aa, ab, bi, ac, A, bj, ad int32
	var q, B, bk, C, ae, af, ag, bl, ah, ai, j, aj, ak, bm, al, D int32
	var bn, am, r, bo, E, an, ao, bp, ap, F, bq, h, aq, br, bs, bt int32
	var bu, ar, as, bv, bw, bx, by, at, au, bz, av, bA, bB, aw, bC, ax int32
	var n, bD, ay, o, bE, az, G, aA, H, aB, aC, bF, bG, bH, aD int32
	var k int64
	_, _, _, _, _, _ = aV, aX, aZ, a1, a3, bv
	s = 0
	aE = m.G0
	e = aE - 4192
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = s
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 4184
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 4188
	m.StepsLeft = b - 1
	aG = Fn709(m, aF, 8461380, e+16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	if t == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = I - 16
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	if l2 == 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aT = Fn5684(m, v, t)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
r:
	aV = 12717888
	aW = *(*int32)(unsafe.Add(a, _consts[74]))
	w = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = w
	aX = 12717876
	aY = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = w
	aZ = 12717892
	a0 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = w
	a1 = 12717896
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	a3 = 12717884
	L = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	if g != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	p = Fn5686(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5685(m, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = aW
	*(*int32)(unsafe.Add(a, _consts[75])) = aY
	*(*int32)(unsafe.Add(a, _consts[76])) = a0
	*(*int32)(unsafe.Add(a, _consts[77])) = a2
	*(*int32)(unsafe.Add(a, _consts[78])) = L
	if L == 0 {
		goto u
	}
v:
	if p == 0 {
		goto w
	}
	x = 0
	if u == x {
		f = x
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		f = x
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	f = a7
j:
	m.StepsLeft = b - 1
	c = Fn5724(m, p)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	if c != 0 {
		goto y
	}
z:
	S = e + 32
	m.StepsLeft = b - 1
	Fn7405(m, S, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = m.G0
	d = bc + -64
	m.G0 = d
	y = 0
	if base.B2i32(c == y)|base.B2i32(f == y) == y {
		goto A
	}
	aC = -1
B:
	m.G0 = d - -64
	m.StepsLeft = b - 1
	Fn7406(m, S)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5668(m, p)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5725(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aC != 0 {
		goto C
	}
	aD = 3
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
b:
	m.G0 = e + 4192
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
p:
	aK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	aN = Fn10596(m, v)
	a = m.M
	b = m.StepsLeft
	if aN != t {
		goto E
	}
	m.StepsLeft = b - 1
	J = Fn7390(m, v, e+80)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if J == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aR = Fn5683(m, J)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = aR
	goto r
E:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8447528, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
F:
	K = 0
	m.StepsLeft = b - 1
	Fn10345(m, K, 2, 8565843, K)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = 3024
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[79])) = 1
	goto v
w:
	O = 0
	m.StepsLeft = b - 1
	Fn10345(m, O, 2, 8639108, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	m.StepsLeft = b - 1
	Fn5668(m, p)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn4470(m, Q, 8403765, Q)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
y:
	R = 3024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U == 0 {
		n = T
		goto c
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if W == V {
		goto G
	}
	m.StepsLeft = b - 1
	X = Fn5712(m, c, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	bf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	l = Fn5719(m, c, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if Y == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bh == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		goto H
	}
I:
	q = 0
g:
	if q == 0 {
		h = l
		goto d
	}
	if l != -1 {
		goto l
	}
	h = l
d:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aq != 0 {
		goto J
	}
K:
	if h != 0 {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bu != 1 {
		goto M
	}
N:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = k
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as == ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = by
	au = c
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	m.StepsLeft = b - 1
	av = Fn5376(m, d, f)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = base.B2i32(av != 1)
	if av != 1 {
		goto Q
	}
	aw = h
R:
	if h|bB != 0 {
		n = aw
		goto c
	}
M:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bC != 0 {
		goto S
	}
	ax = 0
T:
	n = ax
c:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch bD - 1 {
	case 0:
		goto U
	default:
	case 8, 12:
		goto m
	}
h:
	if n == -1 {
		goto V
	}
	aB = n
W:
	aC = aB
	goto B
G:
	z = 0
	m.StepsLeft = b - 1
	Fn5706(m, c, 34, z, z, z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = T
	goto c
l:
	F = 0
	m.StepsLeft = b - 1
	Fn5706(m, c, 35, F, F, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	h = -1
	goto d
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if B == 0 {
		h = l
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 < bk {
		goto X
	}
	ap = 1
Y:
	if base.B2i32(ap == 0)|base.B2i32(l == -1) != 0 {
		h = l
		goto d
	}
	goto l
H:
	i = Z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 20 < uint32(aa) {
		q = i
		goto g
	}
	ab = int32(1) << (uint(aa) % 32)
	if ab&1573248 != 0 {
		goto e
	}
	if ab&24 == 0 {
		q = i
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bi&4 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ac == 0 {
		goto e
	}
	A = ac
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch bj {
	case 0:
		goto e
	default:
		q = i
		goto g
	case 9, 10, 13, 32:
		goto ab
	}
ac:
	goto I
e:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ad != 0 {
		i = ad
		goto Z
	}
	goto ac
ab:
	A = A + 1
	goto aa
X:
	C = 0
	ae = B
	af = -1
	ag = s
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(bl+C)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai != 0 {
		goto ae
	}
af:
	r = 0
i:
	m.StepsLeft = b - 1
	Fn5715(m, c, ah)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if r != 0 {
		goto ag
	}
	E = 0
ah:
	an = ag + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if an < bp {
		C = C + 4
		ae = ao
		af = E
		ag = an
		goto ad
	}
	ap = base.B2i32(E == -1)
	goto Y
ae:
	j = ai
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 20 < uint32(aj) {
		r = j
		goto i
	}
	ak = int32(1) << (uint(aj) % 32)
	if ak&1573248 != 0 {
		goto f
	}
	if ak&24 == 0 {
		r = j
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bm&4 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if al == 0 {
		goto f
	}
	D = al
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch bn {
	case 0:
		goto f
	default:
		r = j
		goto i
	case 9, 10, 13, 32:
		goto ak
	}
al:
	goto af
f:
	am = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if am != 0 {
		j = am
		goto ai
	}
	goto al
ak:
	D = D + 1
	goto aj
ag:
	E = af
	goto ah
J:
	m.StepsLeft = b - 1
	Fn5715(m, c, aq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn5709(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bt == 1 {
		goto N
	}
	n = h
	goto c
O:
	bv = 12717912
	bw = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[80]))
	at = bx
	au = 12717916
	goto P
Q:
	aw = -1
	goto R
S:
	ax = -1
	goto T
m:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay == 0 {
		goto h
	}
	o = ay
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bE == 1 {
		goto am
	}
an:
	G = o
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aA != 0 {
		o = aA
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 0 {
		goto h
	}
	if H != f {
		G = H
		goto ao
	}
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az != 0 {
		o = az
		goto n
	}
	goto an
V:
	aB = 1
	goto W
C:
	aD = 2
	goto D
}
func Fn7470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, G, H, ag, I, ah, s, t, ai, aj, J, K, ak, L, N, O int32
	var P, al, am, f, h, i, d, l, an, ao, ap, g, u, Q, aq, ar int32
	var r, R, as, v, c, at, au, av, aw, ax, ay, az, aA, S, aB, T int32
	var w, aC, x, aD, aE, aF, y, aG, z, e, aH, aI, aJ, aK, aL, aM int32
	var U, aN, aO, aP, V, aQ, n, aR, W, aS, aT, aU, aV, o, aW, X int32
	var aX, aY, aZ, a0, a1, p, a2, Y, a3, a4, a5, a6, q, a7, Z, a8 int32
	var a9, ba, bb, bc, A, aa, bd, B, be, j, bf, bg, ab, C, bh, bi int32
	var bj, ac, bk, ad, D, bl, E, bm, bn, bo, bp, bq, br, bs, bt, F int32
	var bu int32
	var ae, af int64
	_, _, _ = aJ, bb, bn
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(G) {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 0
	if G == s {
		f = s
		h = k
		goto b
	}
	t = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ai - 1 {
	case 0:
		f = s
		h = k
		goto b
	default:
	case 5:
		goto m
	case 6:
		goto n
	}
	J = 1
	m.StepsLeft = b - 1
	K = Fn689(m, t, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K != 0 {
		f = K
		h = k
		goto b
	}
	L = 9
	N = t
	O = J
	P = 27
o:
	m.StepsLeft = b - 1
	Fn672(m, L, O, 0, P, N)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	i = m.G0
	d = i + -64
	m.G0 = d
	m.StepsLeft = b - 1
	l = Fn7447(m, ah-40, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
	if f != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 1
c:
	m.G0 = d - -64
	m.StepsLeft = b
	return
m:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	f = am
	h = k
	goto b
l:
	H = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		I = 0
		L = H
		N = I
		O = k
		P = I
		goto o
	}
a:
	m.StepsLeft = b
	return
n:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	f = s
	h = aj
	goto b
f:
	m.StepsLeft = b - 1
	Fn4930(m, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
p:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g = ap
	u = ao
	Q = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+44)) = 2
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq&4 != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = ar
	R = g + 24
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as == 0 {
		goto d
	}
	v = 0
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn769(m, g, v, v, v, c, i+-40)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 12716880 {
		goto v
	}
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto x
	}
y:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	if r == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	a0 = Fn7448(m, r, 0, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bb = Fn4537(m, l, r, i+-16)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	g = R
	u = u - 1
	Q = r
	goto r
s:
	r = Q
	R = g + 16
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	m.StepsLeft = b - 1
	Fn678(m, 1, 8460611, i+-48)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	F = az
	goto f
v:
	m.StepsLeft = b - 1
	S = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, S, T, int32(156))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto w
x:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aC + 1
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	goto A
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aE == 6 {
		goto D
	}
	m.StepsLeft = b - 1
	y = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	z = y
	e = y
E:
	m.StepsLeft = b - 1
	aH = Fn7448(m, z, 0, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto F
	}
	if e == 0 {
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&64 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aP - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	W = aR - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W == 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aT&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn708(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	X = aW - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X == 0 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aY&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	F = c
	goto f
D:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	z = aF
	e = 0
	goto E
F:
	m.StepsLeft = b - 1
	aJ = Fn4537(m, l, z, i+-16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aL&64 != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	U = aM - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
G:
	m.StepsLeft = b - 1
	Fn4369(m, n)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto g
H:
	m.StepsLeft = b - 1
	Fn4369(m, o)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
C:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y == 0 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a4&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4630(m, p)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn708(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z == 0 {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a9&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	F = c
	goto f
I:
	m.StepsLeft = b - 1
	Fn4369(m, p)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto i
J:
	m.StepsLeft = b - 1
	Fn4369(m, q)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto j
q:
	A = 0
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aa == A {
		B = A
		goto k
	}
	m.StepsLeft = b - 1
	bd = Fn10596(m, f+16)
	a = m.M
	b = m.StepsLeft
	if bd != aa {
		B = A
		goto k
	}
	B = 1
k:
	if B == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	j = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bg&64 != 0 {
		goto L
	}
	ab = 262
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ab
	C = 0
	m.StepsLeft = b - 1
	bh = Fn769(m, i+-40, C, C, C, j, i+-20)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	m.StepsLeft = b - 1
	Fn678(m, 1, 8460810, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	Fn4930(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
K:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8553570, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
L:
	ab = 6
	goto M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 12716880 {
		goto O
	}
P:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D != 0 {
		goto Q
	}
R:
	E = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if E != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j
	m.StepsLeft = b - 1
	bn = Fn4537(m, l, f, i+-16)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 2
	goto c
O:
	m.StepsLeft = b - 1
	ac = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, ac, ad, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	goto P
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bl + 1
	goto R
S:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bm + 1
	goto T
}
func Fn7676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, p, bn, bo, bp, bq, br, bs, bt, z, bu, bv, bw, q, bx, r int32
	var ay, az, by, aA, aB, bz, k, aC, aD, aE, bA, l, A, B, aF, bB int32
	var C, bC, aG, aH, aI, bD, D, aJ, bE, E, bF, bG, bH, F, aK, bI int32
	var d, bJ, bK, bL, bM, s, aL, aM, aN, G, H, I, J, bN, bO, aO int32
	var aP, K, aQ, bP, L, aR, aS, aT, N, O, P, Q, bQ, bR, aU, aV int32
	var R, f, bS, S, bT, bU, bV, aW, T, aX, U, V, W, t, aY, X int32
	var Y, bW, aZ, bX, bY, bZ, n, Z, a0, aa, ab, a1, a2, b0, a3, ac int32
	var a4, b1, g, ad, ae, h, af, a5, b2, b3, b4, b5, b6, a6, e, b7 int32
	var ag, b8, b9, ca, a7, o, cb, cc, ah, ai, a8, a9, ba, aj, bb, bc int32
	var cd, ce, cf, cg, ch, ak, ci, cj, ck, bd, al, be, am, an, ao, u int32
	var bf, ap, aq, ar, as, bg, i, at, cl, bh, v, bi, cm, cn, co, cp int32
	var au, av, w, bj, j, x, cq, bk, y, bl, cr, cs, ct, cu, aw, cv int32
	var ax, cw, cx, cy, cz, c int32
	_, _ = bp, cq
	bm = m.G0
	p = bm - 16
	m.G0 = p
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	m.StepsLeft = b - 1
	bp = Fn7665(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br == 6 {
		goto x
	}
y:
	z = 0
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	if bu != 0 {
		c = z
		goto a
	}
	if l1&268435456 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = z
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
B:
	q = 0
	if l2 == q {
		k = q
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	r = Fn4501(m, bx, 8436357, 16)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		k = q
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ay == 10 {
		goto C
	}
	aA = r
	aB = ay
D:
	if aB != 6 {
		k = q
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	k = bz
i:
	if k == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aD = Fn4503(m, 12710856, k)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto k
	}
	aE = aD
F:
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = bA
G:
	if l == 0 {
		goto H
	}
	F = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	m.StepsLeft = b - 1
	d = Fn2671(m, l, aK+16, bI)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if d == 0 {
		goto I
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aL == 4 {
		goto J
	}
	L = s
	aR = aL
K:
	if aR != 5 {
		o = L
		goto l
	}
	aS = L + 16
	aT = 8441208
	if aS == aT {
		goto L
	}
	N = aS
	O = aT
	P = 5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto N
	}
	Q = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[44]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[44]))))
	if aU == aV {
		N = N + Q
		O = O + Q
		P = P - Q
		goto M
	}
	R = aU - aV
m:
	if R != 0 {
		goto e
	}
O:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(T == 0)|base.B2i32(T != aX) != 0 {
		X = T
		Y = aX
		goto n
	}
	U = aW + 1
	V = 8508716
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if t == 0 {
		X = t
		Y = W
		goto n
	}
	aY = 1
	if t == W {
		U = U + aY
		V = V + aY
		goto Q
	}
	X = t
	Y = W
n:
	if X-Y != 0 {
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bW != 91 {
		n = f
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f+aZ+15))))
	if bX != 93 {
		n = f
		goto o
	}
	m.StepsLeft = b - 1
	bY = Fn7677(m, f+17, aZ-2, 0)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = bZ
o:
	Z = 0
	a0 = n + 16
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = a0 + aa
	if aa != 0 {
		goto R
	}
	ac = ab
S:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if a4 == 46 {
		e = Z
		goto c
	}
	m.StepsLeft = b - 1
	b1 = Fn10485(m, a4)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		e = Z
		goto c
	}
	g = n + 17
	ad = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = g - 1
	h = base.B2i32(uint32(ac) <= uint32(ae))
	if uint32(ac) <= uint32(ae) {
		e = h
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 46 {
		goto U
	}
	if 63 < uint32(ad&255) {
		e = h
		goto c
	}
	if af == 45 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	b6 = Fn10485(m, af)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		e = h
		goto c
	}
X:
	a6 = ad + 1
Y:
	g = g + 1
	ad = a6
	goto T
x:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if bo == bt {
		goto B
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = z
	goto a
C:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	aA = az + 8
	aB = by
	goto D
k:
	l = 0
	goto G
E:
	m.StepsLeft = b - 1
	aC = Fn4501(m, 12710856, 8508715, 9)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		aE = aC
		goto F
	}
	goto k
H:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B == A {
		D = A
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bB == 1 {
		aI = aF
		goto q
	}
	m.StepsLeft = b - 1
	C = Fn3189(m, B)
	a = m.M
	b = m.StepsLeft
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch bC - 1 {
	case 0:
		aI = C
		goto q
	case 1:
		goto Z
	default:
		D = A
	}
p:
	aJ = D
aa:
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	m.StepsLeft = b - 1
	Fn4474(m, 8537338, p)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	E = 0
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	if bF != 0 {
		c = E
		goto a
	}
	if l1&268435456 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = E
	goto a
q:
	bD = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	D = bD + 16
	goto p
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aG != 0 {
		goto ad
	}
	aH = 8496529
ae:
	aJ = aH
	goto aa
ad:
	aH = aG + 16
	goto ae
ab:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = E
	goto a
I:
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	if bK != 0 {
		c = F
		goto a
	}
	if l1&268435456 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = F
	goto a
af:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = F
	goto a
r:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(al == 0)|base.B2i32(al != be) != 0 {
		ap = al
		aq = be
		goto s
	}
	am = bd + 1
	an = 8508716
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if u == 0 {
		ap = u
		aq = ao
		goto s
	}
	bf = 1
	if u == ao {
		am = am + bf
		an = an + bf
		goto ah
	}
	ap = u
	aq = ao
s:
	if ap-aq != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar != 0 {
		goto ai
	}
aj:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bj = av + 16
	j = bj
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = j - bj
	cq = base.B2i32(uint32(w) <= uint32(x))
	if uint32(w) <= uint32(x) {
		goto f
	}
	bk = 1
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	bl = 255
	if base.B2i32(uint32((y-48)&bl) < 10)|base.B2i32(uint32((y|32-97)&bl) < 26) != 0 {
		aw = bk
		goto t
	}
	m.StepsLeft = b - 1
	cr = Fn10582(m, 8665112, y, 17)
	a = m.M
	b = m.StepsLeft
	if cr != 0 {
		aw = bk
		goto t
	}
	if base.B2i32(y != 37)|base.B2i32(uint32(w-3) < uint32(x)) != 0 {
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32((cs-48)&255) {
		goto f
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	m.StepsLeft = b - 1
	cu = Fn10496(m, ct)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto f
	}
	aw = 3
t:
	j = j + aw
	goto ak
d:
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	ak = 0
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	if ci != 0 {
		c = ak
		goto a
	}
	if l1&268435456 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = ak
	goto a
l:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cb != 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch cc - 4 {
	case 0:
		goto an
	default:
		goto d
	case 2:
		goto ao
	}
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 == 0 {
		goto d
	}
	o = a7
	goto l
J:
	aM = s + 16
	aN = 8478602
	if aM == aN {
		goto ap
	}
	G = aM
	H = aN
	I = 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto ar
	}
	J = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[44]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[44]))))
	if aO == aP {
		G = G + J
		H = H + J
		I = I - J
		goto aq
	}
	K = aO - aP
u:
	if K == 0 {
		goto O
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	L = aQ
	aR = bP
	goto K
ap:
	K = 0
	goto u
ar:
	K = 0
	goto u
L:
	R = 0
	goto m
N:
	R = 0
	goto m
P:
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	S = 0
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	if bT != 0 {
		c = S
		goto a
	}
	if l1&268435456 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = S
	goto a
as:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = S
	goto a
au:
	if e != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	ag = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b8 != 0 {
		c = ag
		goto a
	}
	if l1&268435456 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = ag
	goto a
c:
	goto au
R:
	a1 = ab - 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	b0 = base.B2i32(a2 == 46)
	if 253 < uint32(aa-b0) {
		e = Z
		goto c
	}
	if a2 == 46 {
		goto ax
	}
	a3 = ab
ay:
	ac = a3
	goto S
ax:
	a3 = a1
	goto ay
U:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a5 == 46 {
		e = h
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	m.StepsLeft = b - 1
	b3 = Fn10485(m, b2)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		e = h
		goto c
	}
	m.StepsLeft = b - 1
	b4 = Fn10485(m, a5)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		a6 = 1
		goto Y
	}
	e = h
	goto c
V:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b5 != 0 {
		goto X
	}
	goto W
av:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = ag
	goto a
g:
	if l1&262144 != 0 {
		goto az
	}
aA:
	if l1&524288 == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cg != 0 {
		goto r
	}
	goto d
an:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cd == 1937204590 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ce != 1701603686 {
		goto d
	}
	goto g
ao:
	ah = o + 16
	ai = 8481192
	a8 = 6
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a9 == ba {
		goto aC
	}
	bc = a9 - ba
aD:
	if bc == 0 {
		goto g
	}
	goto d
aC:
	aj = 1
	bb = a8 - aj
	if bb != 0 {
		ah = ah + aj
		ai = ai + aj
		a8 = bb
		goto aB
	}
	bc = 0
	goto aD
az:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cf == 0 {
		goto d
	}
	goto aA
al:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = ak
	goto a
j:
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	c = 0
	goto a
v:
	m.StepsLeft = b - 1
	Fn2672(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	ax = 0
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	if cw != 0 {
		c = ax
		goto a
	}
	if l1&268435456 != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = ax
	goto a
ai:
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bg = ar + 16
	i = bg
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = i - bg
	cl = base.B2i32(uint32(as) <= uint32(at))
	if uint32(as) <= uint32(at) {
		goto h
	}
	bh = 1
	v = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bi = 255
	if base.B2i32(uint32((v-48)&bi) < 10)|base.B2i32(uint32((v|32-97)&bi) < 26) != 0 {
		au = bh
		goto w
	}
	m.StepsLeft = b - 1
	cm = Fn10582(m, 8665112, v, 17)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		au = bh
		goto w
	}
	if base.B2i32(v != 37)|base.B2i32(uint32(as-3) < uint32(at)) != 0 {
		goto h
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 9 < uint32((cn-48)&255) {
		goto h
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	m.StepsLeft = b - 1
	cp = Fn10496(m, co)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto h
	}
	au = 3
w:
	i = i + au
	goto aG
aH:
	if cl == 0 {
		goto v
	}
	goto aj
h:
	goto aH
aI:
	if uint32(w) <= uint32(x) {
		goto j
	}
	goto v
f:
	goto aI
aE:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = ax
	goto a
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, ai, s, aj, ak, l, al, e, am, H, I, an, J, ao, ap, K int32
	var aq, ar, t, as, L, at, c, N, O, au, av, aw, ax, ay, az, P int32
	var Q, R, aA, aB, aC, aD, aE, aF, S, j, u, d, T, U, aG, aH int32
	var n, aI, g, aJ, V, v, w, o, aK, W, aL, aM, X, h, aN, aO int32
	var aP, x, Y, p, Z, k, aQ, f, aR, aa, aS, aT, y, ab, aU, z int32
	var A, aV, aW, aX, aY, B, C, aZ, a0, D, q, a1, a2, ac, ad, ae int32
	var r, E, a3, a4, F, G, a5, a6, a7, af, ag, a8, a9, ah, ba, bb int32
	var bc, bd int32
	_ = ba
	i = l2 + 1
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(ai) < uint32(i) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if s != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	l = Fn7782(m, l0, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = l
	e = l
l:
	m.StepsLeft = a - 1
	Fn7833(m, l0, e, l2)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	I = 768
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if an&32 != 0 {
		goto m
	}
	J = base.B2i32(H&2048 == 0)
n:
	if J == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	ap = Fn2088(m, ao, e, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = ap
d:
	K = 0
	m.StepsLeft = a - 1
	aq = Fn7840(m, l0, K, K)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	t = l2 + e
	as = 0
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(as)
	m.StepsLeft = a - 1
	L = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	if l2-L <= 12 {
		goto p
	}
	c = L + e
	N = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	O = N & 255
	if N < 0 {
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	P = ax | (ay<<16 | O<<24 | az<<8)
r:
	Q = int32(*(*int8)(unsafe.Add(b, uint32(c)+5)))
	R = Q & 255
	if Q < 0 {
		goto s
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	S = aD | (aE<<16 | R<<24 | aF<<8)
t:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	u = 0
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+10)))
	T = 3
	U = 1
	if base.B2i32(base.B2i32(j == u)&base.B2i32(d != 2)|base.B2i32(d != T)&base.B2i32(uint32((j-U)&255) <= uint32(U)) == u)&(base.B2i32(d == 4)|base.B2i32(j != T)) == u {
		goto u
	}
	if 4 <= uint32(j) {
		goto v
	}
w:
	n = c + 11
	m.StepsLeft = a - 1
	aI = Fn10596(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn7784(m, l0, d<<2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	if d != 0 {
		goto y
	}
z:
	h = 0
	if base.B2i32(g == h)&base.B2i32(d != h)|(base.B2i32(l0 == h)|base.B2i32(l1 == h)|(base.B2i32(e == h)|base.B2i32(n == h))) == h {
		goto A
	}
B:
	m.StepsLeft = a - 1
	Fn7779(m, l0, g)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ah = 3
C:
	m.StepsLeft = a
	return ah
x:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8393314)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	ba = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8393314)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(i) <= uint32(aj) {
		e = s
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn7779(m, l0, s)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return 0
j:
	base.MemoryFill(m, l, int32(0), i)
	goto k
m:
	J = base.B2i32(H&I != I)
	goto n
o:
	ah = 0
	goto C
p:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8575918)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
q:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	P = 0 - (au*2147418112-(av|(aw<<8|O<<24)))&2147483647
	goto r
s:
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	S = 0 - (aA*2147418112-(aB|(aC<<8|R<<24)))&2147483647
	goto t
u:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8411418)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
v:
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8546657)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto w
y:
	V = aI + c + 11
	v = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = V + 1
	*(*int32)(unsafe.Add(b, uint32(g+v<<2))) = w
	if uint32(w) <= uint32(t) {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn7779(m, l0, g)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8610086)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
G:
	X = v + 1
	if X != d {
		V = o
		v = X
		goto D
	}
	goto z
E:
	o = w
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aK == 0 {
		goto G
	}
	W = o + 1
	if uint32(W) <= uint32(t) {
		o = W
		goto H
	}
	goto F
A:
	m.StepsLeft = a - 1
	aN = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	if 4 <= uint32(j) {
		goto I
	}
	if uint32(d) <= 255 {
		goto J
	}
	m.StepsLeft = a - 1
	Fn7796(m, l0, 8411442)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	goto B
I:
	m.StepsLeft = a - 1
	Fn7796(m, l0, 8546684)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	z = aN + 1
	m.StepsLeft = a - 1
	A = Fn7784(m, l0, z)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+176)) = A
	if A == 0 {
		goto K
	}
	if z != 0 {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(b, uint32(l1)+197)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(l1)+196)) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(l1)+184)) = S
	*(*int32)(unsafe.Add(b, uint32(l1)+180)) = P
	aX = *(*int32)(unsafe.Add(b, uint32(l1)+200))
	*(*int32)(unsafe.Add(b, uint32(l1)+200)) = aX | 128
	m.StepsLeft = a - 1
	aY = Fn10596(m, n)
	b = m.M
	a = m.StepsLeft
	B = aY + 1
	m.StepsLeft = a - 1
	C = Fn7784(m, l0, B)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+188)) = C
	if C == 0 {
		goto N
	}
	if B != 0 {
		goto O
	}
P:
	D = d<<2 + 4
	m.StepsLeft = a - 1
	q = Fn7784(m, l0, D)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+192)) = q
	if q == 0 {
		goto Q
	}
	if D != 0 {
		goto R
	}
S:
	if d != 0 {
		goto T
	}
U:
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = a8 | 1024
	goto b
V:
	x = g
	Y = d
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(x)))
	if p == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Z = Fn10596(m, p)
	b = m.M
	a = m.StepsLeft
	k = 0
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = k
	m.StepsLeft = a - 1
	aR = Fn7898(m, p, Z, f+12, f+8)
	b = m.M
	a = m.StepsLeft
	if aR == k {
		y = k
		goto g
	}
	aa = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if Z != aa {
		goto X
	}
Y:
	aT = *(*int32)(unsafe.Add(b, uint32(f)+12))
	y = aT
g:
	m.G0 = f + 16
	if y == 0 {
		goto f
	}
	ab = Y - 1
	if ab != 0 {
		x = x + 4
		Y = ab
		goto W
	}
	goto e
J:
	if d == 0 {
		goto e
	}
	goto V
Z:
	m.StepsLeft = a - 1
	Fn7796(m, l0, 8470018)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
f:
	goto Z
X:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(p+aa))))
	if aS != 0 {
		y = k
		goto g
	}
	goto Y
K:
	m.StepsLeft = a - 1
	Fn7796(m, l0, 8541907)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
L:
	base.MemoryCopy(m, A, e, z)
	goto M
N:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8433877)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
O:
	base.MemoryCopy(m, C, n, B)
	goto P
Q:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8443642)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
R:
	base.MemoryFill(m, q, int32(0), D)
	goto S
T:
	ac = 1
	if d <= ac {
		goto aa
	}
	ad = d
ab:
	ae = ad
	r = g
	E = q
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	a4 = Fn10596(m, a3)
	b = m.M
	a = m.StepsLeft
	F = a4 + 1
	m.StepsLeft = a - 1
	G = Fn7784(m, l0, F)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(E))) = G
	if G == 0 {
		goto ad
	}
	if F != 0 {
		goto ae
	}
af:
	af = 4
	ag = ae - 1
	if ag != 0 {
		ae = ag
		r = r + af
		E = E + af
		goto ac
	}
	goto U
aa:
	ad = ac
	goto ab
ad:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8469979)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
ae:
	a7 = *(*int32)(unsafe.Add(b, uint32(r)))
	base.MemoryCopy(m, G, a7, F)
	goto af
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, am, f, F, an, ao, G, H, ap, aq, ar, k, as, s, at, au int32
	var o, av, j, aw, I, J, ax, K, ay, az, L, aA, aB, N, aC, O int32
	var P, Q, aD, t, u, p, n, aE, aF, v, aG, d, c, R, aH, aI int32
	var aJ, aK, S, i, aL, T, aM, U, aN, V, W, w, x, X, aO, Y int32
	var q, y, z, A, aP, aQ, aR, e, g, B, Z, aa, aS, aT, aU, aV int32
	var C, D, aW, aX, E, ab, ac, aY, aZ, a0, ad, a1, r, a2, a3, a4 int32
	var a5, ae, af, a6, ag, a7, ah, ai, aj, ak, al, a8, a9, ba, bb, bc int32
	var bd, be, h int32
	_, _, _ = an, aq, bb
	l = 0
	am = m.G0
	f = am - 16
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch F {
	case 0:
		goto c
	case 1:
		goto i
	default:
	}
	G = 1
	H = F - G
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = H
	if H != G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8618173)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn7840(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
c:
	k = l2 + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(as) < uint32(k) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if s != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	o = Fn7782(m, l0, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	if k != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = o
	j = o
n:
	m.StepsLeft = b - 1
	Fn7833(m, l0, j, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	J = 768
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ax&32 != 0 {
		goto o
	}
	K = base.B2i32(I&2048 == 0)
p:
	if K == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	az = Fn2088(m, ay, j, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = az
e:
	L = 0
	m.StepsLeft = b - 1
	aA = Fn7840(m, l0, L, L)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		h = l
		goto b
	}
	N = l2 + j
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aC)
	m.StepsLeft = b - 1
	O = Fn10596(m, j)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(l2) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8514224)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = l
	goto b
i:
	m.StepsLeft = b - 1
	an = Fn7840(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		h = l
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8393218)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = 0
	goto b
d:
	m.StepsLeft = b - 1
	bb = Fn7840(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8393314)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = l
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(k) <= uint32(at) {
		j = s
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	m.StepsLeft = b - 1
	Fn7779(m, l0, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto k
l:
	base.MemoryFill(m, o, int32(0), k)
	goto m
o:
	K = base.B2i32(I&J != J)
	goto p
t:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(t)
	u = l2 - O - 2
	if t == 8 {
		goto u
	}
	p = 10
v:
	n = base.I32_div_u_s(u, p)
	if u != n*p {
		goto w
	}
	if 429496730 <= uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	m.StepsLeft = b - 1
	v = Fn7784(m, l0, n*10)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	if v == 0 {
		goto s
	}
	if uint32(p) <= uint32(u) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	q = 0
	if base.B2i32(l1 == q)|(base.B2i32(f == q)|base.B2i32(l0 == q)) == q {
		goto A
	}
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn7779(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = 3
	goto b
q:
	P = O + j
	Q = P + 1
	if uint32(Q) <= uint32(N-2) {
		goto t
	}
	goto r
u:
	p = 6
	goto v
w:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8518716)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = 0
	goto b
x:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8523119)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = 0
	goto b
y:
	d = v
	c = P
	R = n
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(t != 8) == 0 {
		goto D
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	i = 8
	aL = S<<(uint(i)%32) | int32(uint32(S)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aL)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aM = T<<(uint(i)%32) | int32(uint32(T)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(aM)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aN = U<<(uint(i)%32) | int32(uint32(U)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(aN)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	W = V<<(uint(i)%32) | int32(uint32(V)>>(uint(i)%32))
	w = c + 10
E:
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(W)
	x = 8
	X = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aO = X<<(uint(x)%32) | int32(uint32(X)>>(uint(x)%32))
	*(*uint16)(unsafe.Add(a, uint32(d+x))) = uint16(aO)
	Y = R - 1
	if Y != 0 {
		d = d + 10
		c = w
		R = Y
		goto C
	}
	goto z
D:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	W = aK
	w = c + 6
	goto E
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	m.StepsLeft = b - 1
	A = Fn7783(m, l0, y, z, 1, 16)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if A == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+212)) = A
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = aR | 32
	e = f
	g = A + z<<4
	B = z
	Z = 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn7794(m, l0, 8618206)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ai = e
	aj = g
	ak = B
J:
	al = Z - 1
	if al != 0 {
		e = ai
		g = aj
		B = ak
		Z = al
		goto G
	}
	m.StepsLeft = b - 1
	Fn7779(m, l0, y)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	goto B
F:
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8444548)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(aU)
	m.StepsLeft = b - 1
	aV = Fn10596(m, aa)
	a = m.M
	b = m.StepsLeft
	C = aV + 1
	m.StepsLeft = b - 1
	D = Fn7782(m, l0, C)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn7779(m, l0, y)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7796(m, l0, 8393254)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
H:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS != 0 {
		goto K
	}
	goto I
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	af = ae * 10
	if af != 0 {
		goto O
	}
P:
	ag = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = ag
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7 | 8192
	ah = 16
	ai = e + ah
	aj = g + ah
	ak = ag
	goto J
L:
	if C != 0 {
		goto Q
	}
R:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < E {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8605239)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, D, aX, C)
	goto R
g:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	if r != 0 {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn7779(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto M
S:
	if int64(uint64(base.I64_extend_i32_u(E)*10)>>32) == 0 {
		goto T
	}
	ad = 0
U:
	r = ad
	goto g
T:
	ab = E * 10
	if l0 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ac == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aY = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	r = aY
	goto g
h:
	m.StepsLeft = b - 1
	a0 = Fn10607(m, ab)
	a = m.M
	b = m.StepsLeft
	ad = a0
	goto U
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, r, a6, af)
	goto P
}
func Fn7933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var ar, a5, c, as, at, A, au, d, av, k, B, aw, ax, e, l, ay int32
	var f, n, a6, az, C, aA, o, D, s, E, g, aB, aC, aD, F, p int32
	var aE, h, aF, aG, aH, q, G, aI, i, aJ, aK, aL, H, I, aM, aN int32
	var aO, aP, aQ, t, J, j, a7, aR, K, L, aS, aT, u, aU, aV, N int32
	var a8, aW, aX, a9, aY, aZ, ba, O, a0, P, a1, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, v, ah, r, ai int32
	var aj, ak, w, al, am, an, bb, a2, a3, x, ao, ap, aq, bc, y, z int32
	var bd, a4, be int32
	ar = 0
	a5 = m.G0
	c = a5 - 1408
	m.G0 = c
	as = 3
	at = l4 << (uint(as) % 32)
	A = -32
	au = 4
	d = at&A | au
	av = 28
	k = at | av
	B = 1
	aw = 2
	ax = l3 << (uint(aw) % 32)
	e = ax&A | aw
	l = ax | 30
	ay = l2 << (uint(as) % 32)
	f = ay&A | au
	n = ay | av
	a6 = *(*int32)(unsafe.Add(b, uint32(l1)))
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ar < az {
		C = az
	} else {
		C = ar
	}
	aA = l0 + 2064
	o = aA
	D = C
	s = 2147483647
	E = c + 384
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if D != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(o-2048)))
			if g < f {
				aB = (g - f) << 1
				F = n
				p = aB * aB
			} else {
				if n < g {
					aC = (g - n) << 1
					F = f
					p = aC * aC
				} else {
					if (f+n)>>(uint(B)%32) < g {
						aD = f
					} else {
						aD = n
					}
					F = aD
					p = 0
				}
			}
			aE = (g - F) << 1
			h = *(*int32)(unsafe.Add(b, uint32(o-1024)))
			if h < e {
				aF = (h - e) * 3
				q = p + aF*aF
				G = l
			} else {
				if l < h {
					aG = (h - l) * 3
					q = p + aG*aG
					G = e
				} else {
					if (e+l)>>(uint(B)%32) < h {
						aH = e
					} else {
						aH = l
					}
					q = p
					G = aH
				}
			}
			aI = (h - G) * 3
			i = *(*int32)(unsafe.Add(b, uint32(o)))
			if i < d {
				aJ = i - d
				H = q + aJ*aJ
				I = k
			} else {
				if k < i {
					aK = i - k
					H = q + aK*aK
					I = d
				} else {
					if (d+k)>>(uint(B)%32) < i {
						aL = d
					} else {
						aL = k
					}
					H = q
					I = aL
				}
			}
			*(*int32)(unsafe.Add(b, uint32(E))) = H
			aM = i - I
			aN = aI*aI + aE*aE + aM*aM
			if aN < s {
				aO = aN
			} else {
				aO = s
			}
			aP = 4
			o = o + aP
			D = D - 1
			s = aO
			E = E + aP
			continue
		}
		break
		break
	}
	aQ = 0
	t = aQ
	J = c + 384
	j = aQ
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if t == C {
			break
		}
		a7 = *(*int32)(unsafe.Add(b, uint32(J)))
		if a7 <= s {
			*(*uint8)(unsafe.Add(b, uint32(c+128+j))) = uint8(t)
			aR = j + 1
		} else {
			aR = j
		}
		t = t + 1
		J = J + 4
		j = aR
		continue
		break
	}
	K = 127
	L = c + 384
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if K < 0 {
			break
		}
		*(*int32)(unsafe.Add(b, uint32(L))) = 2147483647
		K = K - 1
		L = L + 4
		continue
		break
	}
	aS = 0
	if aS < j {
		aT = j
	} else {
		aT = aS
	}
	u = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if aT != u {
			aU = 3
			aV = int32(*(*uint8)(unsafe.Add(b, uint32(c+128+u))))
			N = aV << 2
			a8 = *(*int32)(unsafe.Add(b, uint32(l0+1040+N)))
			aW = e - a8
			aX = aW * aU
			a9 = *(*int32)(unsafe.Add(b, uint32(N+(l0+16))))
			aY = f - a9
			aZ = aY << 1
			ba = *(*int32)(unsafe.Add(b, uint32(N+aA)))
			O = d - ba
			P = c + 384
			Q = c
			S = aX*aX + aZ*aZ + O*O
			U = aU
			W = aY<<6 + 256
			a0 = P
			a1 = Q
			R = S
			T = U
			V = W
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if 0 <= T {
					Y = a0
					aa = 7
					ac = a1
					ae = R
					ag = aW*72 + 144
					X = Y
					Z = aa
					ab = ac
					ad = ae
					af = ag
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if 0 <= Z {
							ah = ad
							ai = X
							ak = O<<4 - -64
							al = ab
							an = 3
							v = ah
							r = ai
							aj = ak
							w = al
							am = an
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if 0 <= am {
									bb = *(*int32)(unsafe.Add(b, uint32(r)))
									if v < bb {
										*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(aV)
										*(*int32)(unsafe.Add(b, uint32(r))) = v
									} else {
									}
									a2 = 1
									ah = v + aj
									ai = r + 4
									ak = aj + 128
									al = w + a2
									an = am - a2
									v = ah
									r = ai
									aj = ak
									w = al
									am = an
									continue
								}
								break
								break
							}
							Y = r
							aa = Z - 1
							ac = w
							ae = ad + af
							ag = af + 288
							X = Y
							Z = aa
							ab = ac
							ad = ae
							af = ag
							continue
						}
						break
						break
					}
					P = X
					Q = ab
					S = R + V
					U = T - 1
					W = V + 512
					a0 = P
					a1 = Q
					R = S
					T = U
					V = W
					continue
				}
				break
				break
			}
			u = u + 1
			continue
		}
		break
		break
	}
	a3 = c
	x = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if x != 4 {
			ao = a3
			ap = 0
			aq = l3<<6&-512 + l4<<1&-8
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if ap != 8 {
					bc = *(*int32)(unsafe.Add(b, uint32(a6+l2&1073741820<<2+x<<2)))
					y = 0
					z = ao
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if y != 8 {
							bd = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
							a4 = 1
							be = bd + a4
							*(*uint16)(unsafe.Add(b, uint32(y+(bc+aq)))) = uint16(be)
							y = y + 2
							z = z + a4
							continue
						}
						break
						break
					}
					ao = z
					ap = ap + 1
					aq = aq - -64
					continue
				}
				break
				break
			}
			a3 = ao
			x = x + 1
			continue
		}
		break
		break
	}
	m.G0 = c + 1408
	m.StepsLeft = a
	return
}
func Fn7999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aK, c, aL, aM, aN, aO, aP, aQ, aR, d, aS, aT, aU, N, O int32
	var aV, aW, P, Q, R, S, x, y, n, T, U, z, aX, V, A, B int32
	var aY, W, X, aZ, a0, a1, Y, Z, g, j, o, aa, p, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, C, ao, ap, a2, a3, aq int32
	var k, ar, D, as, at, E, l, F, G, q, H, I, a4, au, a5, av int32
	var a6, a7, aw, a8, ax, a9, ba, bb, bc, bd, be, bf, ay, az, aA, h int32
	var J, aB, i, K, e, aC, bg, bh, bi, aD, bj, aE, aF, aG, bk, r int32
	var s, aH, bl, bm, aI, bn, bo, bp, bq, br, bs, bt, aJ, t, u, bu int32
	var bv, bw, bx, v, w, by, L int32
	f = 0
	aK = m.G0
	c = aK - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if base.B2i32(l3 <= f)|base.B2i32(l4 <= f) != 0 {
		L = f
		goto g
	}
	m.StepsLeft = a - 1
	aL = Fn7997(m, l0, c+44, c+40, c+28, c+20, c+16, c+36, c+32, c+12)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(aN-3) <= 1 {
		goto l
	}
	m.StepsLeft = a - 1
	aQ = Fn7711(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
m:
	if d == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	aT = Fn7990(m, l0, d, base.B2i32(aS == 2))
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	O = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aV = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch aV - 2 {
	case 0, 2:
		goto n
	default:
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Y = N
	Z = O
	g = f
	j = f
	o = aW
	aa = f
o:
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	ab = base.I32_div_s(l2, p)
	ac = 0
	if ac < ab {
		goto p
	}
	ad = ac
q:
	ae = l2 + l4
	af = base.I32_div_s(ae, p)
	ag = Y - 1
	if af < ag {
		goto r
	}
	ah = ag
s:
	ai = l1 + l3
	aj = base.I32_div_s(ai, p)
	ak = Z - 1
	if aj < ak {
		goto t
	}
	al = ak
u:
	am = base.I32_div_s(l1, p)
	an = 0
	if an < am {
		goto v
	}
	C = an
w:
	ao = 2
	ap = 0
	m.StepsLeft = a - 1
	a2 = Fn7777(m, l0)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aq = 0
	k = ad
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= ah {
		goto y
	}
	if g != 0 {
		goto z
	}
A:
	if j == 0 {
		v = d
		w = o
		goto h
	}
	m.StepsLeft = a - 1
	Fn4930(m, j)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	v = d
	w = o
h:
	if w == 0 {
		L = v
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, w)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	L = v
g:
	m.G0 = c + 48
	m.StepsLeft = a
	return L
b:
	bx = *(*int32)(unsafe.Add(b, uint32(c)+12))
	v = 0
	w = bx
	goto h
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	aO = Fn7712(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aO
	goto m
e:
	m.StepsLeft = a - 1
	Fn7713(m, d)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if t != 0 {
		goto B
	}
i:
	if u == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, u)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
j:
	t = aJ
	u = 0
	goto e
d:
	aJ = 0
	goto j
n:
	P = N * O
	Q = 0
	if Q < P {
		goto C
	}
	R = Q
D:
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = R
	y = S + 4
	n = f
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto F
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	if aX != 0 {
		goto G
	}
	V = z
H:
	A = V * z
	if A <= 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn4991(m, A, 1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	W = 1
	m.StepsLeft = a - 1
	X = Fn4991(m, n+W, W)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if X == 0 {
		aJ = B
		goto j
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	Y = a0
	Z = a1
	g = B
	j = X
	o = S
	aa = A
	goto o
C:
	R = P
	goto D
F:
	T = *(*int32)(unsafe.Add(b, uint32(y)))
	if n < T {
		goto I
	}
	U = n
J:
	x = x - 1
	y = y + 8
	n = U
	goto E
I:
	U = T
	goto J
G:
	V = z << 2
	goto H
p:
	ad = ab
	goto q
r:
	ah = af
	goto s
t:
	al = aj
	goto u
v:
	C = am
	goto w
y:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+28))
	D = ar * k
	as = D + ar
	at = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if as < at {
		goto K
	}
	E = at
L:
	l = C
	F = aq
	G = C << (uint(ao) % 32)
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l <= al {
		goto N
	}
	aq = F
	k = k + 1
	goto x
K:
	E = as
	goto L
k:
	az = q + H
	if az < I {
		goto O
	}
	aA = I
P:
	h = D
	J = ay
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < E {
		goto R
	}
	l = l + 1
	F = J
	G = G + 4
	goto M
S:
	be = *(*int32)(unsafe.Add(b, _consts[15]))
	*(*int32)(unsafe.Add(b, uint32(c))) = be
	m.StepsLeft = a - 1
	Fn7709(m, 2, 8604413, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = g
	u = j
	goto e
N:
	q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	H = q * l
	I = *(*int32)(unsafe.Add(b, uint32(c)+44))
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch a4 - 2 {
	case 0, 2:
		goto T
	default:
	}
	au = q*k*I + H*(E-D)
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	if a5 != 0 {
		goto U
	}
	av = au
V:
	m.StepsLeft = a - 1
	a6 = Fn7776(m, l0, av+a2)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto S
	}
	ay = F
	goto k
T:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aa
	aw = 3
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ax = o + l<<(uint(aw)%32) + a8*k<<(uint(aw)%32)
	a9 = *(*int32)(unsafe.Add(b, uint32(ax)))
	ba = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	m.StepsLeft = a - 1
	bb = Fn7998(m, a9, j, ba, g, c+8, l0)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		ay = 0
		goto k
	}
	m.StepsLeft = a - 1
	Fn7708(m, 8514144, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	t = g
	u = j
	goto e
U:
	av = au << 2
	goto V
O:
	aA = az
	goto P
W:
	h = h + 1
	J = e
	goto Q
R:
	aB = h - l2
	i = H
	K = ap - l1<<(uint(ao)%32) + q*G
	e = J
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aA <= i {
		goto W
	}
	aC = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	bg = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch bg - 2 {
	case 0, 2:
		goto Y
	default:
	}
	if aC != 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	aD = Fn7768(m, l0)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aD != -1 {
		goto aa
	}
	aE = 0
ab:
	r = aE
	s = e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = r
	aH = s
ac:
	if base.B2i32(i < l1)|base.B2i32(ai <= i)|(base.B2i32(i < 0)|base.B2i32(h < l2)) != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if base.B2i32(bl <= i)|base.B2i32(ae <= h)|base.B2i32(h < 0) != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if bm <= h {
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[82])))
	if bn != 0 {
		goto ad
	}
	bq = *(*int32)(unsafe.Add(b, uint32(d)))
	br = *(*int32)(unsafe.Add(b, uint32(bq+aB<<2)))
	*(*uint8)(unsafe.Add(b, uint32(br+(ap-l1)+i))) = uint8(aI)
c:
	i = i + 1
	K = K + 4
	e = aH
	goto X
Y:
	if aC != 0 {
		goto ae
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(e+g))))
	r = bk
	s = e + 1
	goto f
Z:
	m.StepsLeft = a - 1
	bh = Fn7772(m, c+24, l0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		aH = e
		goto ac
	}
	r = 0
	s = e
	goto f
aa:
	aE = aD
	goto ab
ae:
	aF = *(*int32)(unsafe.Add(b, uint32(e+g)))
	aG = 16711935
	r = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
	s = e + 4
	goto f
ad:
	bo = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[83])))
	bp = *(*int32)(unsafe.Add(b, uint32(bo+aB<<2)))
	*(*int32)(unsafe.Add(b, uint32(bp+K))) = aI
	goto c
z:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = a - 1
	Fn4930(m, t)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn8016(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, bF, c, bG, bH, aO, bI, bJ, bK, bL, aP, bM, bN, bO, bP, aQ int32
	var aR, y, z, ac, j, ad, k, s, A, d, aS, e, B, bQ, aT, C int32
	var ae, D, bR, aU, E, af, F, bS, ag, G, ah, H, bT, aV, aW, g int32
	var h, t, bU, I, ai, bV, aX, aY, aZ, a0, aj, a1, ak, l, n, J int32
	var a2, bW, a3, a4, K, al, o, bX, L, N, am, bY, bZ, a5, O, a6 int32
	var b0, a7, b1, a8, an, ao, ap, a9, u, ba, b2, aq, bb, ar, b3, P int32
	var b4, b5, bc, b6, bd, v, as, be, at, au, av, Q, bf, aw, ax, bg int32
	var ay, bh, az, aA, aB, R, bi, aC, aD, bj, S, bk, T, b7, b8, b9 int32
	var ca, bl, cb, cc, cd, ce, bm, p, aE, cf, bn, aF, aG, bo, aH, aI int32
	var aJ, U, bp, aK, aL, V, W, w, f, cg, aM, ch, X, ci, Y, bq int32
	var br, bs, Z, aN, q, bt, cj, bu, ck, bv, cl, bw, cm, bx, cn, co int32
	var cp, i, by, cq, cr, aa, ab, cs, bz, bA, ct, bB, cu, bC, bD, r int32
	var bE, cv int64
	_, _, _ = bJ, ch, ci
	x = 0
	bF = m.G0
	c = bF - 624
	m.G0 = c
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	bH = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if bG == bH {
		goto h
	}
	aO = 0
	bI = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aO, aO)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if bL != 0 {
		goto h
	}
i:
	bP = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bP & -33
	aQ = x
	aR = x
	y = x
	z = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(uint32(y+7)>>3) * z
	j = aQ
	ad = aR
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c + 368
	s = 254
	A = k
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == aS {
		a5 = s
		O = A
		goto k
	}
	e = aS - d
	B = 0
	if base.B2i32(d&3 == B)|base.B2i32(e == B) == B {
		goto t
	}
	g = d
	h = e
	t = base.B2i32(e != B)
e:
	if t == 0 {
		goto l
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(10 == bU)|base.B2i32(uint32(h) < 4) == 0 {
		goto u
	}
	a1 = g
	ak = h
v:
	if ak == 0 {
		goto l
	}
	l = a1
	n = ak
c:
	J = l
	a2 = n
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if 10 == bW {
		goto x
	}
	a3 = 1
	a4 = a2 - a3
	if a4 != 0 {
		J = J + a3
		a2 = a4
		goto w
	}
l:
	K = 0
y:
	if K != 0 {
		goto z
	}
	al = e
A:
	if uint32(al) < uint32(s) {
		goto B
	}
	o = s
C:
	if o != 0 {
		goto D
	}
E:
	bX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	L = bX + o
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = L
	N = A + o
	if K != 0 {
		u = N
		goto f
	}
	am = s - o
	if am == 0 {
		u = N
		goto f
	}
	bY = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if L == bY {
		a5 = am
		O = N
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = L + 1
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	a8 = am
	an = N
	ao = bZ
F:
	*(*uint8)(unsafe.Add(b, uint32(an))) = uint8(ao)
	ap = an + 1
	if ao&255 == 10 {
		u = ap
		goto f
	}
	a9 = a8 - 1
	if a9 != 0 {
		s = a9
		A = ap
		goto s
	}
	u = ap
f:
	ba = 0
	if k == ba {
		bb = ba
		goto G
	}
	b2 = 0
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(b2)
	aq = k
m:
	bb = aq
G:
	if bb == 0 {
		V = j
		W = ad
		goto H
	}
	ar = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+622)) = uint8(ar)
	m.StepsLeft = a - 1
	b3 = Fn10596(m, k)
	b = m.M
	a = m.StepsLeft
	if b3 == 254 {
		r = ar
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = c + 108
	P = c + 112
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = P
	m.StepsLeft = a - 1
	b4 = Fn10566(m, k, 8603523, c+80)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 2 {
		goto I
	}
	S = c + 112
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = S
	bk = 128
	T = c + 368
	m.StepsLeft = a - 1
	b7 = Fn10566(m, T, 8388993, c - -64)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 1 {
		p = bk
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = S
	m.StepsLeft = a - 1
	b9 = Fn10566(m, T, 8389021, c+48)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 1 {
		p = bk
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = S
	bl = 32768
	m.StepsLeft = a - 1
	cb = Fn10566(m, T, 8388944, c+32)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 1 {
		p = bl
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = S
	m.StepsLeft = a - 1
	cd = Fn10566(m, T, 8388973, c+16)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 1 {
		p = bl
		goto g
	}
	bm = 0
	if j == bm {
		j = bm
		goto j
	}
	p = j
g:
	if ac == 0 {
		r = ar
		goto d
	}
	aE = c + 112
	m.StepsLeft = a - 1
	cf = Fn10596(m, aE)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bn = Fn10584(m, aE, 95, cf+1)
	b = m.M
	a = m.StepsLeft
	if bn != 0 {
		goto J
	}
	aF = aE
K:
	aG = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if base.B2i32(aG == 0)|base.B2i32(aG != bo) != 0 {
		aK = aG
		aL = bo
		goto n
	}
	aH = 8614265
	aI = aF + 1
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if U == 0 {
		aK = U
		aL = aJ
		goto n
	}
	bp = 1
	if U == aJ {
		aH = aH + bp
		aI = aI + bp
		goto L
	}
	aK = U
	aL = aJ
n:
	if aK-aL != 0 {
		j = p
		ad = ac
		goto j
	}
	V = p
	W = ac
H:
	w = 0
	if base.B2i32(W == w)|base.B2i32(V == w) != 0 {
		r = w
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn7711(m, y, z)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if f == 0 {
		r = w
		goto d
	}
	aM = 255
	m.StepsLeft = a - 1
	ch = Fn7720(m, f, aM, aM, aM, 0)
	b = m.M
	a = m.StepsLeft
	X = 0
	m.StepsLeft = a - 1
	ci = Fn7720(m, f, X, X, X, X)
	b = m.M
	a = m.StepsLeft
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+104)) = uint8(Y)
	*(*uint8)(unsafe.Add(b, uint32(c)+102)) = uint8(Y)
	if Y < W {
		goto M
	}
	bq = Y
N:
	br = 0
	bs = br
	Z = w
	aN = br
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 8539671
	if bq == aN {
		i = q
		goto b
	}
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bt = Fn10547(m, l0)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if bt == -1 {
		i = q
		goto b
	}
	if bt != 120 {
		goto P
	}
	m.StepsLeft = a - 1
	bu = Fn10547(m, l0)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if bu == -1 {
		i = q
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+100)) = uint8(bu)
	m.StepsLeft = a - 1
	bv = Fn10547(m, l0)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if bv == -1 {
		i = q
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+101)) = uint8(bv)
	if base.B2i32(V != 32768) == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 96
	m.StepsLeft = a - 1
	co = Fn10566(m, c+100, 8399580, c)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 1 {
		goto S
	}
	i = 8634861
b:
	by = 0
	m.StepsLeft = a - 1
	Fn7708(m, i, by)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7713(m, f)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	r = by
d:
	m.G0 = c + 624
	m.StepsLeft = a
	return r
h:
	aP = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = aP
	bE = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = bE
	bM = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	cv = m.T0[bM].(func(*base.Module, int32, int64, int32) int64)(m, l0, bE, aP)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if cv < 0 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	bO = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bO & -17
	goto i
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	a6 = Fn10544(m, l0)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if 0 <= a6 {
		a8 = a5
		an = O
		ao = a6
		goto F
	}
	a7 = 0
	if k == O {
		aq = a7
		goto m
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b1&16 == 0 {
		aq = a7
		goto m
	}
	u = O
	goto f
t:
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bQ == 10 {
		goto T
	}
	aT = 1
	C = e - aT
	ae = 0
	D = d + aT
	if base.B2i32(D&3 == ae)|base.B2i32(C == ae) != 0 {
		g = D
		h = C
		t = base.B2i32(C != ae)
		goto e
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bR == 10 {
		l = D
		n = C
		goto c
	}
	aU = 2
	E = e - aU
	af = 0
	F = d + aU
	if base.B2i32(F&3 == af)|base.B2i32(E == af) != 0 {
		g = F
		h = E
		t = base.B2i32(E != af)
		goto e
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bS == 10 {
		l = F
		n = E
		goto c
	}
	ag = 3
	G = e - ag
	ah = 0
	H = d + ag
	if base.B2i32(H&ag == ah)|base.B2i32(G == ah) != 0 {
		g = H
		h = G
		t = base.B2i32(G != ah)
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bT == 10 {
		l = H
		n = G
		goto c
	}
	aV = 4
	aW = e - aV
	g = d + aV
	h = aW
	t = base.B2i32(aW != 0)
	goto e
T:
	l = d
	n = e
	goto c
u:
	I = g
	ai = h
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = *(*int32)(unsafe.Add(b, uint32(I)))
	aX = bV ^ 168430090
	aY = -2139062144
	if (16843008-aX|aX)&aY != aY {
		l = I
		n = ai
		goto c
	}
	aZ = 4
	a0 = I + aZ
	aj = ai - aZ
	if 3 < uint32(aj) {
		I = a0
		ai = aj
		goto U
	}
	a1 = a0
	ak = aj
	goto v
x:
	K = J
	goto y
z:
	al = K - d + 1
	goto A
B:
	o = al
	goto C
D:
	base.MemoryCopy(m, A, d, o)
	goto E
I:
	bc = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	b6 = Fn10596(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bd = Fn10584(m, P, 95, b6+1)
	b = m.M
	a = m.StepsLeft
	if bd != 0 {
		goto V
	}
	v = P
W:
	as = int32(*(*uint8)(unsafe.Add(b, _consts[85])))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if base.B2i32(as == 0)|base.B2i32(as != be) != 0 {
		aw = as
		ax = be
		goto o
	}
	at = 8518959
	au = v + 1
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if Q == 0 {
		aw = Q
		ax = av
		goto o
	}
	bf = 1
	if Q == av {
		at = at + bf
		au = au + bf
		goto X
	}
	aw = Q
	ax = av
o:
	if aw-ax != 0 {
		goto Y
	}
	bg = bc
Z:
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[86])))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if base.B2i32(ay == 0)|base.B2i32(ay != bh) != 0 {
		aC = ay
		aD = bh
		goto p
	}
	az = 8421416
	aA = v + 1
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if R == 0 {
		aC = R
		aD = aB
		goto p
	}
	bi = 1
	if R == aB {
		az = az + bi
		aA = aA + bi
		goto aa
	}
	aC = R
	aD = aB
p:
	if aC-aD != 0 {
		goto ab
	}
	bj = bc
ac:
	aQ = j
	aR = ad
	y = bg
	z = bj
	goto r
V:
	v = bd + 1
	goto W
Y:
	bg = y
	goto Z
ab:
	bj = z
	goto ac
J:
	aF = bn + 1
	goto K
M:
	bq = W
	goto N
S:
	aa = bs
	ab = 1
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V < ab {
		bC = aa
		bD = Z
		goto q
	}
	cs = *(*int32)(unsafe.Add(b, uint32(c)+96))
	m.StepsLeft = a - 1
	Fn7725(m, f, aa, Z, base.B2i32(cs&ab != 0))
	b = m.M
	a = m.StepsLeft
	bz = 1
	bA = aa + bz
	ct = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if bA != ct {
		aa = bA
		ab = ab << (uint(bz) % 32)
		goto ad
	}
	bB = Z + 1
	cu = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if bB != cu {
		bC = 0
		bD = bB
		goto q
	}
	r = f
	goto d
Q:
	m.StepsLeft = a - 1
	bw = Fn10547(m, l0)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if bw == -1 {
		i = q
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+102)) = uint8(bw)
	m.StepsLeft = a - 1
	bx = Fn10547(m, l0)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if bx == -1 {
		i = q
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+103)) = uint8(bx)
	goto R
q:
	bs = bC
	Z = bD
	aN = aN + 1
	goto O
}
func Fn8114(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ch, c, ci, aS, cj, D, s, ck, cl, E, cm, aT, aU, ao, ap int32
	var aV, aW, cn, co, aX, F, aY, G, aZ, cp, aq, a0, ar, cq, cr, a1 int32
	var cs, ct, cu, as, cv, cw, a2, cx, cy, at, a3, cz, cA, cB, cC, au int32
	var cD, cE, a4, cF, cG, av, cH, a5, a6, cI, cJ, n, o, p, q, r int32
	var cK, cL, t, cM, u, h, i, j, k, cN, d, a7, a8, H, a9, ba int32
	var x, I, bb, y, aw, bc, bd, J, z, K, cO, A, ax, cP, L, cQ int32
	var N, be, bf, v, bg, cR, O, cS, ay, cT, P, bh, bi, Q, bj, az int32
	var bk, bl, aA, bm, bn, aB, R, bo, bp, bq, aC, cU, br, bs, bt, bu int32
	var cV, S, cW, aD, cX, T, bv, bw, U, bx, by, aE, V, bz, bA, bB int32
	var aF, cY, bC, bD, bE, bF, cZ, W, c0, aG, c1, X, bG, bH, Y, bI int32
	var bJ, c2, Z, aa, bK, bL, w, bM, c3, ab, c4, aH, c5, ac, bN, bO int32
	var ad, bP, aI, bQ, bR, aJ, bS, bT, aK, ae, bU, aL, c6, bV, bW, bX int32
	var bY, bZ, b0, c7, af, c8, aM, c9, ag, b1, b2, ah, b3, b4, aN, ai int32
	var b5, aO, da, b6, b7, b8, b9, ca, cb, db, aj, dc, aP, dd, ak, cc int32
	var cd, al, ce, cf int32
	var l, B, de, df, dg, C, dh, aQ, e, di, am, an, dj, dk, dl, dm float64
	var f float64
	var cg, aR int64
	_, _, _, _, _, _, _, _ = cQ, cS, cW, c0, c2, c4, c8, dc
	g = 0
	ch = m.G0
	c = ch - 32
	m.G0 = c
	ci = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ci != 6 {
		goto t
	}
	D = l0 + 48
	s = *(*int32)(unsafe.Add(b, _consts[87]))
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ck == 8 {
		goto u
	}
	aq = s
v:
	a0 = 1
	if aq != 0 {
		goto w
	}
	n = 18
	o = a0
	p = D
	q = g
	r = 9
b:
	m.StepsLeft = a - 1
	Fn672(m, r, o, q, n, p)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto c
	}
x:
	m.G0 = c + 32
	m.StepsLeft = a
	return
h:
	cM = *(*int32)(unsafe.Add(b, uint32(D)))
	u = *(*int32)(unsafe.Add(b, uint32(cM-40)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	cN = m.G0
	d = cN - 16
	m.G0 = d
	a7 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a7
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
	a8 = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[88])))
	H = k - i
	a9 = 31
	ba = H >> (uint(a9) % 32)
	x = H ^ ba - ba
	l = base.F64_convert_i32_u(x)
	I = j - h
	bb = I >> (uint(a9) % 32)
	y = I ^ bb - bb
	B = base.F64_convert_i32_u(y)
	if base.F64_eq(B, B)&base.F64_eq(l, l) == a7 {
		goto y
	}
	cg = base.I64_reinterpret_f64(B)
	aw = base.I32_wrap_i64(int64(uint64(cg) >> 32))
	bc = base.I32_wrap_i64(cg)
	if aw-1072693248|bc == 0 {
		goto z
	}
	bd = int32(uint32(aw)>>30) & 2
	aR = base.I64_reinterpret_f64(l)
	J = bd | base.I32_wrap_i64(int64(uint64(aR)>>63))
	z = base.I32_wrap_i64(int64(uint64(aR)>>32)) & 2147483647
	if z|base.I32_wrap_i64(aR) == 0 {
		goto A
	}
	K = aw & 2147483647
	if K|bc == 0 {
		goto B
	}
	if K == 2146435072 {
		goto C
	}
	if base.B2i32(z != 2146435072)&base.B2i32(uint32(z) <= uint32(K+67108864)) == 0 {
		goto D
	}
	if bd != 0 {
		goto E
	}
F:
	m.StepsLeft = a - 1
	dg = Fn10506(m, base.F64_abs(base.F64_div(l, B)))
	b = m.M
	a = m.StepsLeft
	C = dg
G:
	switch J - 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		aQ = C
	}
i:
	e = aQ
a:
	cO = m.G0
	A = cO - 16
	m.G0 = A
	ax = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(ax) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(ax) {
		goto L
	}
	m.StepsLeft = a - 1
	cP = Fn10509(m, e, A)
	b = m.M
	a = m.StepsLeft
	am = *(*float64)(unsafe.Add(b, uint32(A)+8))
	an = *(*float64)(unsafe.Add(b, uint32(A)))
	switch cP&3 - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	m.StepsLeft = a - 1
	dj = Fn10510(m, an, am, 1)
	b = m.M
	a = m.StepsLeft
	f = dj
d:
	m.G0 = A + 16
	if uint32(x) <= uint32(y) {
		goto P
	}
	c2 = base.B2i32(k < i)
	if k < i {
		goto Q
	}
	Z = h
R:
	if i < k {
		goto S
	}
	aa = k
T:
	bK = d + 8
	bL = d + 12
	if base.F64_eq(f, float64(0)) != 0 {
		goto U
	}
	w = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a8), f))
V:
	bM = *(*int32)(unsafe.Add(b, uint32(bK)))
	c3 = *(*int32)(unsafe.Add(b, uint32(bL)))
	ab = c3 + 1
	c4 = base.B2i32(ab == 4)
	if ab == 4 {
		goto W
	}
	aH = bM
X:
	if aH == 0 {
		goto j
	}
	c5 = base.I32_div_s(w, int32(-2))
	ac = Z + c5
	bN = w + ac
	if ac < bN {
		goto Y
	}
	bO = ac
Z:
	ad = ac
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO == ad {
		goto j
	}
	m.StepsLeft = a - 1
	Fn7725(m, u, ad, aa, t)
	b = m.M
	a = m.StepsLeft
	ad = ad + 1
	goto aa
ab:
	cL = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = cL
	goto h
t:
	aS = 6
	m.StepsLeft = a - 1
	Fn671(m, aS, aS)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj == 0 {
		n = 0
		o = g
		p = g
		q = g
		r = 1
		goto b
	}
c:
	m.StepsLeft = a
	return
k:
	as = l0 + 80
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if cv == 4 {
		goto ac
	}
	a2 = 3
	m.StepsLeft = a - 1
	cx = Fn696(m, as, c+24, a2)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	if cx != 0 {
		goto l
	}
	n = 0
	o = a2
	p = as
	q = g
	r = 9
	goto b
w:
	cu = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	n = 0
	o = a0
	p = D
	q = cu + 16
	r = 3
	goto b
f:
	ar = l0 - -64
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if cq == 4 {
		goto ad
	}
	a1 = 2
	m.StepsLeft = a - 1
	cs = Fn696(m, ar, c+28, a1)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	if cs != 0 {
		goto k
	}
	n = 0
	o = a1
	p = ar
	q = g
	r = 9
	goto b
u:
	if s == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(b, uint32(D)))
	E = *(*int32)(unsafe.Add(b, uint32(cl)+16))
	if E == s {
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(s)+16)))
	if cm&1 != 0 {
		goto ae
	}
	aX = E
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	aY = base.B2i32(F == s)
	if F == s {
		G = aY
		goto g
	}
	if F != 0 {
		aX = F
		goto af
	}
	G = aY
g:
	aZ = G
ag:
	if aZ != 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(b, _consts[87]))
	aq = cp
	goto v
ae:
	aT = *(*int32)(unsafe.Add(b, uint32(E)+272))
	if aT == 0 {
		goto ah
	}
	aU = aT + 1
	ao = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = aU - 1
	aV = 0
	aW = base.B2i32(ap != aV)
	if ap == aV {
		G = aW
		goto g
	}
	cn = *(*int32)(unsafe.Add(b, uint32(E)+288))
	co = *(*int32)(unsafe.Add(b, uint32(cn+ao)))
	if co != s {
		aU = ap
		ao = ao + 4
		goto ai
	}
	G = aW
	goto g
ah:
	aZ = 0
	goto ag
ad:
	cr = *(*int32)(unsafe.Add(b, uint32(ar)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = cr
	goto k
l:
	at = l0 + 96
	a3 = 4
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if cz == a3 {
		goto aj
	}
	m.StepsLeft = a - 1
	cB = Fn696(m, at, c+20, 4)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	if cB != 0 {
		goto m
	}
	n = 0
	o = a3
	p = at
	q = g
	r = 9
	goto b
ac:
	cw = *(*int32)(unsafe.Add(b, uint32(as)))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cw
	goto l
m:
	au = l0 + 112
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if cD == 4 {
		goto ak
	}
	a4 = 5
	m.StepsLeft = a - 1
	cF = Fn696(m, au, c+16, a4)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	if cF != 0 {
		goto n
	}
	n = 0
	o = a4
	p = au
	q = g
	r = 9
	goto b
aj:
	cA = *(*int32)(unsafe.Add(b, uint32(at)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = cA
	goto m
n:
	av = l0 + 128
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if cH == 4 {
		goto al
	}
	a6 = 6
	m.StepsLeft = a - 1
	cI = Fn696(m, av, c+12, a6)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	if cI != 0 {
		goto ab
	}
	n = 0
	o = a6
	p = av
	q = g
	r = 9
	goto b
ak:
	cE = *(*int32)(unsafe.Add(b, uint32(au)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = cE
	goto n
al:
	a5 = *(*int32)(unsafe.Add(b, uint32(av)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a5
	t = a5
	goto h
y:
	e = base.F64_add(l, B)
	goto a
z:
	m.StepsLeft = a - 1
	de = Fn10506(m, l)
	b = m.M
	a = m.StepsLeft
	e = de
	goto a
A:
	switch J - 2 {
	case 0:
		goto am
	case 1:
	default:
		aQ = l
		goto i
	}
	e = float64(-3.141592653589793)
	goto a
am:
	e = float64(3.141592653589793)
	goto a
B:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto a
an:
	dh = *(*float64)(unsafe.Add(b, uint32(J<<3)+uint32(_consts[89])))
	aQ = dh
	goto i
C:
	if z != 2146435072 {
		goto an
	}
	df = *(*float64)(unsafe.Add(b, uint32(J<<3)+uint32(_consts[90])))
	e = df
	goto a
D:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto a
E:
	if uint32(z+67108864) < uint32(K) {
		C = float64(0)
		goto G
	}
	goto F
J:
	e = base.F64_add(base.F64_add(C, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
I:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(C, float64(-1.2246467991473532e-16)))
	goto a
H:
	e = base.F64_neg(C)
	goto a
K:
	if uint32(ax) < 1045430272 {
		f = e
		goto d
	}
	m.StepsLeft = a - 1
	di = Fn10510(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	f = di
	goto d
L:
	f = base.F64_sub(e, e)
	goto d
O:
	m.StepsLeft = a - 1
	dm = Fn10508(m, an, am)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(dm)
	goto d
N:
	m.StepsLeft = a - 1
	dl = Fn10510(m, an, am, 1)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(dl)
	goto d
M:
	m.StepsLeft = a - 1
	dk = Fn10508(m, an, am)
	b = m.M
	a = m.StepsLeft
	f = dk
	goto d
e:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto x
P:
	if h < j {
		goto ao
	}
	L = j
ap:
	cQ = base.B2i32(j < h)
	if j < h {
		goto aq
	}
	N = i
ar:
	be = d + 8
	bf = d + 12
	if base.F64_eq(f, float64(0)) != 0 {
		goto as
	}
	v = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a8), f))
at:
	bg = *(*int32)(unsafe.Add(b, uint32(be)))
	cR = *(*int32)(unsafe.Add(b, uint32(bf)))
	O = cR + 1
	cS = base.B2i32(O == 4)
	if O == 4 {
		goto au
	}
	ay = bg
av:
	if ay == 0 {
		goto o
	}
	cT = base.I32_div_s(v, int32(-2))
	P = N + cT
	bh = v + P
	if P < bh {
		goto aw
	}
	bi = P
ax:
	Q = P
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi == Q {
		goto o
	}
	m.StepsLeft = a - 1
	Fn7725(m, u, L, Q, t)
	b = m.M
	a = m.StepsLeft
	Q = Q + 1
	goto ay
ao:
	L = h
	goto ap
aq:
	N = k
	goto ar
as:
	v = 1
	goto at
az:
	if j < h {
		goto aA
	}
	az = j
aB:
	bk = 1
	bl = (x - y) << (uint(bk) % 32)
	aA = x << (uint(bk) % 32)
	bm = aA - y
	if j < h {
		goto aC
	}
	bn = H
aD:
	if bn <= 0 {
		goto aE
	}
	aE = L
	V = bm
	bz = N
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE == az {
		goto e
	}
	bA = 1
	bB = aE + bA
	aF = 0
	cY = base.B2i32(aF <= V)
	bC = bz + cY
	bD = d + 8
	bE = d + 12
	bF = *(*int32)(unsafe.Add(b, uint32(bD)))
	cZ = *(*int32)(unsafe.Add(b, uint32(bE)))
	W = cZ + bA
	c0 = base.B2i32(W == 4)
	if W == 4 {
		goto aG
	}
	aG = bF
aH:
	if aG == 0 {
		goto p
	}
	c1 = base.I32_div_s(v, int32(-2))
	X = bC + c1
	bG = v + X
	if X < bG {
		goto aI
	}
	bH = X
aJ:
	Y = X
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bH == Y {
		goto p
	}
	m.StepsLeft = a - 1
	Fn7725(m, u, bB, Y, t)
	b = m.M
	a = m.StepsLeft
	Y = Y + 1
	goto aK
o:
	if O == 4 {
		goto aL
	}
	bj = O
aM:
	*(*int32)(unsafe.Add(b, uint32(bf))) = bj
	*(*int32)(unsafe.Add(b, uint32(be))) = ay
	goto az
au:
	ay = base.B2i32(bg == 0)
	goto av
aw:
	bi = bh
	goto ax
aL:
	bj = 0
	goto aM
aA:
	az = h
	goto aB
aC:
	bn = 0 - H
	goto aD
aE:
	aB = L
	R = bm
	bo = N
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB == az {
		goto e
	}
	bp = 1
	bq = aB + bp
	aC = 0
	cU = base.B2i32(aC <= R)
	br = bo - cU
	bs = d + 8
	bt = d + 12
	bu = *(*int32)(unsafe.Add(b, uint32(bs)))
	cV = *(*int32)(unsafe.Add(b, uint32(bt)))
	S = cV + bp
	cW = base.B2i32(S == 4)
	if S == 4 {
		goto aO
	}
	aD = bu
aP:
	if aD == 0 {
		goto q
	}
	cX = base.I32_div_s(v, int32(-2))
	T = br + cX
	bv = v + T
	if T < bv {
		goto aQ
	}
	bw = T
aR:
	U = T
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bw == U {
		goto q
	}
	m.StepsLeft = a - 1
	Fn7725(m, u, bq, U, t)
	b = m.M
	a = m.StepsLeft
	U = U + 1
	goto aS
aT:
	if aC <= R {
		goto aU
	}
	by = aA
aV:
	aB = bq
	R = by + R
	bo = br
	goto aN
q:
	if S == 4 {
		goto aW
	}
	bx = S
aX:
	*(*int32)(unsafe.Add(b, uint32(bt))) = bx
	*(*int32)(unsafe.Add(b, uint32(bs))) = aD
	goto aT
aO:
	aD = base.B2i32(bu == aC)
	goto aP
aQ:
	bw = bv
	goto aR
aW:
	bx = 0
	goto aX
aU:
	by = bl
	goto aV
aY:
	if aF <= V {
		goto aZ
	}
	bJ = aA
a0:
	aE = bB
	V = bJ + V
	bz = bC
	goto aF
p:
	if W == 4 {
		goto a1
	}
	bI = W
a2:
	*(*int32)(unsafe.Add(b, uint32(bE))) = bI
	*(*int32)(unsafe.Add(b, uint32(bD))) = aG
	goto aY
aG:
	aG = base.B2i32(bF == aF)
	goto aH
aI:
	bH = bG
	goto aJ
a1:
	bI = 0
	goto a2
aZ:
	bJ = bl
	goto a0
Q:
	Z = j
	goto R
S:
	aa = i
	goto T
U:
	w = 1
	goto V
a3:
	if k < i {
		goto a4
	}
	aI = k
a5:
	bQ = 1
	bR = (y - x) << (uint(bQ) % 32)
	aJ = y << (uint(bQ) % 32)
	bS = aJ - x
	if k < i {
		goto a6
	}
	bT = I
a7:
	if bT <= 0 {
		goto a8
	}
	aN = aa
	ai = bS
	b5 = Z
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aN == aI {
		goto e
	}
	aO = 0
	da = base.B2i32(aO <= ai)
	b6 = b5 + da
	b7 = 1
	b8 = aN + b7
	b9 = d + 8
	ca = d + 12
	cb = *(*int32)(unsafe.Add(b, uint32(b9)))
	db = *(*int32)(unsafe.Add(b, uint32(ca)))
	aj = db + b7
	dc = base.B2i32(aj == 4)
	if aj == 4 {
		goto ba
	}
	aP = cb
bb:
	if aP == 0 {
		goto r
	}
	dd = base.I32_div_s(w, int32(-2))
	ak = b6 + dd
	cc = w + ak
	if ak < cc {
		goto bc
	}
	cd = ak
bd:
	al = ak
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cd == al {
		goto r
	}
	m.StepsLeft = a - 1
	Fn7725(m, u, al, b8, t)
	b = m.M
	a = m.StepsLeft
	al = al + 1
	goto be
j:
	if ab == 4 {
		goto bf
	}
	bP = ab
bg:
	*(*int32)(unsafe.Add(b, uint32(bL))) = bP
	*(*int32)(unsafe.Add(b, uint32(bK))) = aH
	goto a3
W:
	aH = base.B2i32(bM == 0)
	goto X
Y:
	bO = bN
	goto Z
bf:
	bP = 0
	goto bg
a4:
	aI = i
	goto a5
a6:
	bT = 0 - I
	goto a7
a8:
	aK = aa
	ae = bS
	bU = Z
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aK == aI {
		goto e
	}
	aL = 0
	c6 = base.B2i32(aL <= ae)
	bV = bU - c6
	bW = 1
	bX = aK + bW
	bY = d + 8
	bZ = d + 12
	b0 = *(*int32)(unsafe.Add(b, uint32(bY)))
	c7 = *(*int32)(unsafe.Add(b, uint32(bZ)))
	af = c7 + bW
	c8 = base.B2i32(af == 4)
	if af == 4 {
		goto bi
	}
	aM = b0
bj:
	if aM == 0 {
		goto s
	}
	c9 = base.I32_div_s(w, int32(-2))
	ag = bV + c9
	b1 = w + ag
	if ag < b1 {
		goto bk
	}
	b2 = ag
bl:
	ah = ag
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b2 == ah {
		goto s
	}
	m.StepsLeft = a - 1
	Fn7725(m, u, ah, bX, t)
	b = m.M
	a = m.StepsLeft
	ah = ah + 1
	goto bm
bn:
	if aL <= ae {
		goto bo
	}
	b4 = aJ
bp:
	aK = bX
	ae = b4 + ae
	bU = bV
	goto bh
s:
	if af == 4 {
		goto bq
	}
	b3 = af
br:
	*(*int32)(unsafe.Add(b, uint32(bZ))) = b3
	*(*int32)(unsafe.Add(b, uint32(bY))) = aM
	goto bn
bi:
	aM = base.B2i32(b0 == aL)
	goto bj
bk:
	b2 = b1
	goto bl
bq:
	b3 = 0
	goto br
bo:
	b4 = bR
	goto bp
bs:
	if aO <= ai {
		goto bt
	}
	cf = aJ
bu:
	aN = b8
	ai = cf + ai
	b5 = b6
	goto a9
r:
	if aj == 4 {
		goto bv
	}
	ce = aj
bw:
	*(*int32)(unsafe.Add(b, uint32(ca))) = ce
	*(*int32)(unsafe.Add(b, uint32(b9))) = aP
	goto bs
ba:
	aP = base.B2i32(cb == aO)
	goto bb
bc:
	cd = cc
	goto bd
bv:
	ce = 0
	goto bw
bt:
	cf = bR
	goto bu
}
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var n, w, I, o, e, a, g, f, r, p, J, x, K, L, c, h int32
	var y, N, O, i, s, P, z, A, B, t, q, u, v, Q, j, C int32
	var R, S, D, E, F, G, H, l, k int32
	n = l2 + l3<<2
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = w + I
	e = w
	a = l2
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(n) <= uint32(a))|base.B2i32(uint32(o) <= uint32(e)) != 0 {
		l = a
		k = e
		goto c
	}
	g = e + 1
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(129 <= uint32(f))&base.B2i32(f != 160) == 0 {
		goto n
	}
	if uint32((f+95)&255) <= 62 {
		goto o
	}
	if uint32(f) <= 237 {
		goto p
	}
	switch f - 253 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
e:
	e = g
	a = a + 4
	goto b
t:
	*(*int32)(unsafe.Add(b, uint32(l1))) = o - k
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = d
	return (l - l2) >> 2
c:
	goto t
n:
	r = a + 4
	if f != 128 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 92
	e = g
	a = r
	goto b
v:
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	e = g
	a = r
	goto b
u:
	if f != 92 {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 165
	e = g
	a = r
	goto b
a:
	e = p
	a = a + 4
	goto b
d:
	e = p
	a = a + 8
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 63614
	goto d
h:
	if base.B2i32(c == 7960)|base.B2i32(uint32(c-7897) < 2) != 0 {
		goto f
	}
	if uint32(c) < 8178 {
		e = p
		a = a + 4
		goto b
	}
	goto f
o:
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 65216
	goto e
w:
	if int32(1)<<(uint(E)%32)&1611655169 == 0 {
		goto h
	}
	goto f
p:
	if g == o {
		goto x
	}
	p = e + 2
	J = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	x = 1
	K = int32(*(*uint16)(unsafe.Add(b, uint32(J<<(uint(x)%32))+uint32(_consts[91]))))
	L = int32(*(*uint16)(unsafe.Add(b, uint32(f<<(uint(x)%32))+uint32(_consts[92]))))
	c = K + L
	if uint32(c) <= 137 {
		goto y
	}
	if 179 < uint32(c-752) {
		goto i
	}
	h = -42
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if h == 0 {
		goto i
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(h)+uint32(_consts[93]))))
	if uint32(y) <= uint32(c) {
		goto A
	}
B:
	h = h + 6
	goto z
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	l = a + 4
	k = o
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(a))) = H
	goto a
g:
	F = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[94]))))
	if F != 0 {
		goto C
	}
	G = -1
D:
	H = G
	goto j
y:
	switch c - 28 {
	case 0:
		goto E
	case 1, 2:
		goto g
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	default:
	}
	switch c - 80 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if c == 60 {
		goto K
	}
	if c != 137 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 172
	goto a
J:
	*(*int32)(unsafe.Add(b, uint32(a))) = 163
	goto a
I:
	*(*int32)(unsafe.Add(b, uint32(a))) = 162
	goto a
K:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8722
	goto a
H:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8214
	goto a
G:
	*(*int32)(unsafe.Add(b, uint32(a))) = 12316
	goto a
F:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65340
	goto a
E:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8212
	goto a
i:
	if 483 < uint32(c-832) {
		goto k
	}
	i = 0
	s = 11317682
L:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if i == 12 {
		goto k
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(i*12)+uint32(_consts[95]))))
	if P == c {
		goto M
	}
	i = i + 1
	s = s + 12
	goto L
N:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(h)+uint32(_consts[96]))))
	*(*int32)(unsafe.Add(b, uint32(a))) = O + (c - y)
	goto a
A:
	N = int32(*(*uint16)(unsafe.Add(b, uint32(h)+uint32(_consts[97]))))
	if uint32(c) <= uint32(N) {
		goto N
	}
	goto B
k:
	if 7417 < uint32(c-940) {
		goto l
	}
	j = -32
O:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if j == 0 {
		goto l
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(j)+uint32(_consts[98]))))
	if uint32(c) < uint32(C) {
		goto m
	}
	R = int32(*(*uint16)(unsafe.Add(b, uint32(j)+uint32(_consts[99]))))
	if uint32(R) < uint32(c) {
		goto m
	}
	S = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[100])))
	D = int32(*(*uint16)(unsafe.Add(b, uint32(S+(c-C)<<1))))
	if D == 0 {
		goto P
	}
	if n-a < 5 {
		l = a
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = D
	if uint32(c-1086) <= 3 {
		goto Q
	}
	if base.B2i32(c != 951)&base.B2i32(c != 945) == 0 {
		goto R
	}
	if base.B2i32(c != 1220)&base.B2i32(c&16382 != 1208) == 0 {
		goto S
	}
	E = c - 7912
	if uint32(E) <= 30 {
		goto w
	}
	goto h
M:
	z = 3
	A = 5
	if uint32(i-A) < uint32(z) {
		goto T
	}
	B = A
U:
	if uint32(i) < 5 {
		goto V
	}
	t = B
W:
	if (n-a)>>2 < t {
		l = a
		k = e
		goto c
	}
	q = a
	u = t
	v = s
X:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if u != 0 {
		goto Y
	}
	e = p
	a = q
	goto b
T:
	B = 4
	goto U
V:
	t = z
	goto W
Y:
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	*(*int32)(unsafe.Add(b, uint32(q))) = Q
	q = q + 4
	u = u - 1
	v = v + 2
	goto X
l:
	if 7807 < uint32(c) {
		H = -1
		goto j
	}
	goto g
m:
	j = j + 4
	goto O
P:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto a
Q:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 63610
	goto d
R:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 63615
	goto d
S:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8413
	goto d
C:
	G = F
	goto D
s:
	if n-a < 5 {
		l = a
		k = e
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a))) = 273224344543270
	e = g
	a = a + 8
	goto b
r:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8482
	goto e
q:
	*(*int32)(unsafe.Add(b, uint32(a))) = 169
	goto e
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var U, az, n, V, aA, r, W, aB, E, L, F, c, e, s, o, N int32
	var aC, X, Y, Z, aa, ab, aD, j, ac, aE, aF, b, w, aG, x, ad int32
	var ae, y, af, ag, ah, aH, ai, aI, z, aj, ak, al, q, aJ, am, aK int32
	var aL, aM, aN, k, l, an, O, P, f, g, G, H, h, p, Q, I int32
	var R, t, u, i, A, aO, B, ao, ap, C, aq, ar, as, aP, at, aQ int32
	var D, au, av, aw, v, ax, S, J, K, ay, T int32
	U = 0
	az = m.G0
	n = az - 16
	m.G0 = n
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = V + aA
	W = l2 + l3<<2 - 4
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = l2
	L = base.B2i32(base.B2i32(aB == U) == U)
	F = V
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if L == 0 {
		goto l
	}
	h = E
	p = F
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(r) <= uint32(p))|base.B2i32(uint32(W) <= uint32(h)) != 0 {
		J = h
		K = p
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 15 {
		goto n
	}
	I = (Q - 33) & 255
	R = base.B2i32(89 < uint32(I))
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R|base.B2i32(t != 71) == 0 {
		u = 10528
		goto c
	}
	if R|base.B2i32(t != 69) == 0 {
		u = 10152
		goto c
	}
	if R|base.B2i32(t != 70) == 0 {
		u = 10246
		goto c
	}
	if base.B2i32(t != 79)|base.B2i32(76 < uint32(I)) == 0 {
		u = 10622
		goto c
	}
	if base.B2i32(t != 80)|base.B2i32(75 < uint32(I)) == 0 {
		u = 10904
		goto c
	}
	if base.B2i32(t != 81)|base.B2i32(61 < uint32(I)) != 0 {
		goto o
	}
	u = 10998
c:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	i = u + Q - 33
	A = n + 12
	if uint32(i-10153) <= 184 {
		goto p
	}
	if uint32(i-10529) <= 171 {
		goto q
	}
	if uint32(i-10905) <= 156 {
		goto r
	}
	aw = 0
s:
	v = aw
e:
	if v == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ax != 0 {
		goto u
	}
	S = h
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	h = S + 4
	p = p + 1
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - T
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = n + 16
	m.StepsLeft = d
	return (ay - l2) >> 2
w:
	ay = c
	T = e
	goto j
l:
	c = E
	e = F
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(r) <= uint32(e))|base.B2i32(uint32(W) <= uint32(c)) != 0 {
		goto w
	}
	s = e + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 27 {
		goto y
	}
	ab = base.I32_extend8_s(o)
	if 0 <= ab {
		goto z
	}
	if uint32((ab+95)&255) <= 62 {
		goto A
	}
	if s == r {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	j = e + 2
	ac = 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(ac)%32))+uint32(_consts[91]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(o<<(uint(ac)%32))+uint32(_consts[101]))))
	b = aE + aF
	if uint32(b) <= 137 {
		goto C
	}
	if uint32(b-10153) <= 908 {
		goto D
	}
	if uint32(b-1128) <= 93 {
		goto E
	}
	if 7807 < uint32(b) {
		goto F
	}
G:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[94]))))
	k = c
	l = aL
b:
	if l != 0 {
		goto H
	}
	an = -1
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	G = k
	H = j
g:
	c = G + 4
	e = H
	goto x
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	G = c
	H = f
	goto g
h:
	f = s
	g = P
	goto a
y:
	N = -1
	if s == r {
		P = N
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	X = e + 2
	if base.B2i32(aC == 36)&base.B2i32(X != r) == 0 {
		goto J
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	Z = e + 3
	aa = Y - 69
	if base.B2i32(12 < uint32(aa))|base.B2i32(int32(1)<<(uint(aa)%32)&7175 == 0) != 0 {
		f = Z
		g = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y
	E = c
	L = 1
	F = Z
	goto i
J:
	f = X
	g = N
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	G = c
	H = s
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 65216
	G = c
	H = s
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ay = c + 4
	T = s
	goto j
K:
	O = -1
	if base.B2i32(o == 160)|base.B2i32(uint32(o-253) < 3) != 0 {
		P = O
		goto h
	}
	if o != 128 {
		f = j
		g = O
		goto a
	}
	P = O
	goto h
k:
	k = c
	l = b + 48508
	goto b
F:
	if uint32(b-8272) <= 375 {
		goto L
	}
	if uint32(b-10716) <= 387 {
		goto M
	}
	if 1879 < uint32(b-8836) {
		goto K
	}
	goto k
C:
	switch b - 31 {
	case 0:
		f = j
		g = 65340
		goto a
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	switch b - 80 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if b == 60 {
		goto R
	}
	if b != 137 {
		goto G
	}
	f = j
	g = 65506
	goto a
Q:
	f = j
	g = 65505
	goto a
P:
	f = j
	g = 65504
	goto a
R:
	f = j
	g = 65293
	goto a
O:
	f = j
	g = 8741
	goto a
N:
	f = j
	g = 65374
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	w = n + 8
	if uint32(b-10153) <= 184 {
		goto S
	}
	if uint32(b-10529) <= 171 {
		goto T
	}
	if uint32(b-10905) <= 156 {
		goto U
	}
	al = 0
V:
	q = al
f:
	if q == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if am == 0 {
		k = c
		l = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	k = c + 4
	l = q
	goto b
S:
	if base.B2i32(b != 10263)&base.B2i32(9 < uint32(b-10275)) == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[102]))))
	if 57344 < uint32(x) {
		goto Y
	}
	ad = x
Z:
	if 61440 < uint32(x) {
		goto aa
	}
	ae = ad
ab:
	q = ae
	goto f
X:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	q = 8419
	goto f
Y:
	ad = x | 983040
	goto Z
aa:
	ae = x | 65536
	goto ab
T:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[103]))))
	if 57344 < uint32(y) {
		goto ac
	}
	af = y
ad:
	if 61440 < uint32(y) {
		goto ae
	}
	ag = af
af:
	q = ag
	goto f
ac:
	af = y | 983040
	goto ad
ae:
	ag = y | 65536
	goto af
U:
	if uint32(b-11010) <= 9 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[104]))))
	if 57344 < uint32(z) {
		goto ah
	}
	aj = z
ai:
	if 61440 < uint32(z) {
		goto aj
	}
	ak = aj
ak:
	al = ak
	goto V
ag:
	ah = b << 1
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ah)+uint32(_consts[105]))))
	ai = 127397
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + ai
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ah)+uint32(_consts[106]))))
	q = aI + ai
	goto f
ah:
	aj = z | 983040
	goto ai
aj:
	ak = z | 65536
	goto ak
W:
	if 387 < uint32(b-10716) {
		goto k
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[107]))))
	k = c
	l = aJ
	goto b
E:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[108]))))
	k = c
	l = aK
	goto b
L:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[109]))))
	k = c
	l = aM
	goto b
M:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[107]))))
	k = c
	l = aN
	goto b
H:
	an = l
	goto I
d:
	E = J
	L = 0
	F = K
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	J = h + 4
	K = p + 1
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	J = h + 4
	K = p + 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	J = h
	K = p + 1
	goto d
p:
	if base.B2i32(i != 10263)&base.B2i32(9 < uint32(i-10275)) == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[102]))))
	if 57344 < uint32(B) {
		goto am
	}
	ao = B
an:
	if 61440 < uint32(B) {
		goto ao
	}
	ap = ao
ap:
	v = ap
	goto e
al:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	v = 8419
	goto e
am:
	ao = B | 983040
	goto an
ao:
	ap = B | 65536
	goto ap
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[103]))))
	if 57344 < uint32(C) {
		goto aq
	}
	aq = C
ar:
	if 61440 < uint32(C) {
		goto as
	}
	ar = aq
at:
	v = ar
	goto e
aq:
	aq = C | 983040
	goto ar
as:
	ar = C | 65536
	goto at
r:
	if uint32(i-11010) <= 9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[104]))))
	if 57344 < uint32(D) {
		goto av
	}
	au = D
aw:
	if 61440 < uint32(D) {
		goto ax
	}
	av = au
ay:
	aw = av
	goto s
au:
	as = i << 1
	aP = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[105]))))
	at = 127397
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + at
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[106]))))
	v = aQ + at
	goto e
av:
	au = D | 983040
	goto aw
ax:
	av = D | 65536
	goto ay
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	S = h + 4
	goto v
}
func Fn8562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, F, g, u, i, G, j, v, k, h, l, H, f, n, I int32
	var w, x, y, z, J, K, e, L, N, O, P, Q, R, S, T, U int32
	var d, V, A, W, X, Y, Z, o, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, B, am, an, ao, ap, aq, ar, as, at, au, av, C int32
	var aw, D, ax, ay, az, aA, p, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, q, aR, E, aS, aT, aU, aV, r, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, c int32
	if uint32(l0) <= 1119 {
		g = l0<<1 + 10919376
		goto f
	}
	if l0 == 8254 {
		goto o
	}
	s = l0 << 1
	if uint32(l0+-8192) <= 4351 {
		g = s + 10905232
		goto f
	}
	if uint32(l0-19968) <= 20991 {
		g = s + 10890384
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	if l0 < t {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[111]))
	if F <= l0 {
		goto h
	}
	g = (l0-t)<<1 + 10972304
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		j = u
		goto i
	}
p:
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 == 165 {
		goto t
	}
	if l0 == 65340 {
		goto u
	}
	if l0 != 65293 {
		goto v
	}
	d = 8541
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = V & 65280
	if A == 1280 {
		goto w
	}
	if A == 512 {
		goto x
	}
y:
	o = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, 27, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = o
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 36, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		c = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, 66, ai)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
x:
	B = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8), am)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		c = B
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d&255, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto e
	}
	c = B
b:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return -1
e:
	c = 0
	goto b
g:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	E = aR & 65280
	if E == 1280 {
		goto z
	}
	if E == 1024 {
		goto A
	}
B:
	r = -1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, 27, aW)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 0 {
		c = r
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, 40, a0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 < 0 {
		c = r
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, 74, a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		c = r
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, q&127, a8)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba < 0 {
		goto c
	}
	goto e
j:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	D = aw << 8
	if D != 0 {
		goto C
	}
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, C, aN)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < 0 {
		goto c
	}
	goto e
k:
	C = 0
	goto j
E:
	if 65535 < uint32(e) {
		q = e
		goto g
	}
	m.StepsLeft = b - 1
	au = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		goto c
	}
	goto e
l:
	if uint32(e-160) <= 63 {
		goto F
	}
	if 37502 < uint32(e) {
		goto E
	}
	d = e
	goto d
m:
	h = 11553
	l = 10972768
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 11647 {
		goto H
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if l0 == H {
		z = h
		goto n
	}
	h = h + 1
	l = l + 2
	goto G
i:
	v = 32896
	if j&v == v {
		goto m
	}
	k = j & 65535
	if 127 < uint32(k) {
		e = k
		goto l
	}
	C = k
	goto j
h:
	i = l0 - 57344
	if 1879 < uint32(i) {
		goto p
	}
	G = base.I32_div_u_s(i&65535, int32(94))
	j = G*162 + i + 32545
	goto i
o:
	q = 65662
	goto g
s:
	d = 8780
	goto d
r:
	d = 8562
	goto d
q:
	d = 8561
	goto d
t:
	q = 65628
	goto g
u:
	d = 8512
	goto d
v:
	if l0 != 8741 {
		goto m
	}
	d = 8514
	goto d
I:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto c
	}
	goto e
n:
	if l0 != 0 {
		e = z
		goto l
	}
	goto k
H:
	f = 0
	n = 10973296
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 376 {
		goto I
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if I == l0 {
		w = 65535
		x = 94
		y = base.I32_div_u_s(f&w, x)
		z = (f - y*x + y<<8 + 31009) & w
		goto n
	}
	f = f + 1
	n = n + 2
	goto J
a:
	m.StepsLeft = b
	return 0
F:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if L<<8 != 1280 {
		goto K
	}
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e-128, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		goto c
	}
	goto e
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 14, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1280
	goto L
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 15, W)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto y
C:
	if D == 1280 {
		goto M
	}
	p = -1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 27, aB)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		c = p
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, 40, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		c = p
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, 66, aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 0 {
		c = p
		goto b
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto D
M:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, 15, ax)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto N
	}
	goto c
z:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, 15, aS)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto B
}
func Fn8583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, i, aG, aH, aI, aJ, h, l, e, aK, ai, aj, c, f, d, g int32
	var aL, ak, aM, al, s, t, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var L, am, u, an, N, ao, O, aX, ap, P, aq, v, ar, Q, as, R int32
	var aY, at, S, au, w, av, T, aw, U, aZ, V, W, X, Y, ax, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, ay, n, x, y, p, z, az, a9 int32
	var ba, bb, aA, j, q, A, B, C, D, aB, E, Z, aa, F, ab, aC int32
	var bc, bd, G, aD, aE, be, bf, bg, bh, bi, ac, bj, bk, o, H, ad int32
	var bl, bm, r, ae, af, bn, bo, bp, bq, I, J, K, ag, ah, k int32
	aF = m.G0
	i = aF - 16
	m.G0 = i
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	m.StepsLeft = b - 1
	aI = Fn8421(m, l2, i+12, i+8, l1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		k = i
		goto b
	}
	h = l0
	l = l1
	e = l2
	aK = l3
	ai = l4
	aj = l5
	c = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a8
	k = c
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = ah
	l = ag
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ag = I
	ah = J
	goto f
g:
	m.StepsLeft = b - 1
	bl = Fn8421(m, e, c+12, c+8, H+4)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		k = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = 63
	af = 128
	bn = o&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(bn)
	bo = int32(uint32(o)>>6)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bo)
	bp = int32(uint32(o)>>12)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bp)
	bq = int32(uint32(o)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bq)
	I = H
	J = ad
	K = r + 4
	goto c
u:
	m.StepsLeft = b - 1
	bh = Fn8421(m, e, c+12, c+8, q+2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		k = c
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(bj)
	bk = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bk)
	I = q
	J = A
	K = ac + 2
	goto c
j:
	m.StepsLeft = b - 1
	bc = Fn8421(m, e, c+12, c+8, ab+3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		k = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = 63
	aE = 128
	be = F&aD | aE
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(be)
	bf = int32(uint32(F)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bf)
	bg = int32(uint32(F)>>6)&aD | aE
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(bg)
	I = ab
	J = aC
	K = G + 3
	goto c
k:
	if 65535 < uint32(E) {
		o = E
		H = Z
		ad = aa
		goto g
	}
	F = E
	ab = Z
	aC = aa
	goto j
v:
	if uint32(j) <= 2047 {
		goto u
	}
	E = j
	Z = q
	aa = A
	goto k
d:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(C)
	I = B
	J = D
	K = aB + 1
	goto c
l:
	if 127 < uint32(j) {
		goto v
	}
	B = q
	C = j
	D = A
	goto d
e:
	p = aK
	z = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == z {
		goto m
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if az <= n {
		goto x
	}
y:
	p = p + 6
	z = z + 1
	goto w
n:
	n = ay
	x = f
	y = g
	goto e
t:
	f = l - 1
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	g = h + 4
	if uint32(d) <= 1114111 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	m.StepsLeft = b - 1
	Fn8668(m, d, aj, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	m.StepsLeft = b - 1
	a5 = Fn8421(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		k = c
		goto b
	}
	ag = f
	ah = g
	goto f
z:
	if d != 35 {
		goto A
	}
	ak = 35
	if f == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aM != 8419 {
		B = f
		C = ak
		D = g
		goto d
	}
	n = 9660
	x = l - 2
	y = h + 8
	goto e
C:
	if d == 48 {
		goto D
	}
	ax = d + 10101
E:
	n = ax
	x = l - 2
	y = h + 8
	goto e
F:
	if uint32(d-127464) <= 18 {
		goto G
	}
	if d == 169 {
		goto H
	}
	if d == 174 {
		goto I
	}
	if uint32(d-8194) <= 4759 {
		goto J
	}
	if uint32(d-126980) <= 1724 {
		goto K
	}
	if 1565 < uint32(d-1042477) {
		goto L
	}
	at = d - 983040
	S = 14
	au = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = au
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S <= w {
		goto O
	}
	av = w + (S - 1)
	T = int32(uint32(av) >> 1)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av&-2)+uint32(_consts[112]))))
	if at < aw {
		goto P
	}
	if uint32(at) <= uint32(aw) {
		U = T
		goto o
	}
	w = T + 1
	goto N
A:
	if base.B2i32(f == 0)|base.B2i32(10 <= uint32(d-48)) != 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL == 8419 {
		goto C
	}
	B = f
	C = d
	D = g
	goto d
B:
	B = 0
	C = ak
	D = g
	goto d
p:
	if W != 0 {
		n = W
		x = X
		y = Y
		goto e
	}
	E = d
	Z = X
	aa = Y
	goto k
G:
	if f == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 19 < uint32(al-127463) {
		goto h
	}
	s = 11558384
	t = -40
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto h
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aN+127397 == d {
		goto R
	}
S:
	s = s + 2
	t = t + 4
	goto Q
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	m.StepsLeft = b - 1
	Fn8668(m, d, aj, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	m.StepsLeft = b - 1
	aV = Fn8421(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		ag = f
		ah = g
		goto f
	}
	k = c
	goto b
T:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	W = aP
	X = l - 2
	Y = h + 8
	goto p
R:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	if al == aO+127397 {
		goto T
	}
	goto S
H:
	ay = 10204
	goto n
I:
	ay = 10205
	goto n
i:
	W = V
	X = f
	Y = g
	goto p
J:
	L = 112
	am = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = am
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L <= u {
		goto W
	}
	an = u + (L - 1)
	N = int32(uint32(an) >> 1)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an&-2)+uint32(_consts[114]))))
	if d < ao {
		goto X
	}
	if uint32(d) <= uint32(ao) {
		O = N
		goto q
	}
	u = N + 1
	goto V
Y:
	if O < 0 {
		F = d
		ab = f
		aC = g
		goto j
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[115]))))
	V = aX
	goto i
q:
	goto Y
W:
	O = -1
	goto q
X:
	L = N
	am = u
	goto U
K:
	ap = d - 65536
	P = 508
	aq = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = aq
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P <= v {
		goto ab
	}
	ar = v + (P - 1)
	Q = int32(uint32(ar) >> 1)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar&-2)+uint32(_consts[116]))))
	if ap < as {
		goto ac
	}
	if uint32(ap) <= uint32(as) {
		R = Q
		goto r
	}
	v = Q + 1
	goto aa
ad:
	if R < 0 {
		o = d
		H = f
		ad = g
		goto g
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[117]))))
	V = aY
	goto i
r:
	goto ad
ab:
	R = -1
	goto r
ac:
	P = Q
	aq = v
	goto Z
L:
	j = d
	q = f
	A = g
	goto l
ae:
	if U < 0 {
		o = d
		H = f
		ad = g
		goto g
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[118]))))
	V = aZ
	goto i
o:
	goto ae
O:
	U = -1
	goto o
P:
	S = T
	au = w
	goto M
D:
	ax = 10288
	goto E
af:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(z) < uint32(ai) {
		goto ag
	}
	aA = d
ah:
	j = aA
	q = x
	A = y
	goto l
m:
	goto af
ai:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ba + (n - az)
	goto m
x:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if uint32(n) <= uint32(a9) {
		goto ai
	}
	goto y
ag:
	aA = bb
	goto ah
}
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, i, aF, aG, aH, aI, h, l, e, c, f, d, g, aJ, ai, aK int32
	var aj, s, t, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, L, ak, u int32
	var al, N, am, O, aV, an, P, ao, v, ap, Q, aq, R, aW, ar, S int32
	var as, w, at, T, au, U, aX, V, W, X, Y, av, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, aw, n, x, y, ax, p, z, ay, a7, a8, a9 int32
	var az, j, q, A, B, C, D, aA, E, Z, aa, aB, F, ab, ba, bb int32
	var G, aC, aD, bc, bd, be, bf, bg, ac, bh, bi, ad, o, H, bj, bk int32
	var r, ae, af, bl, bm, bn, bo, I, J, K, ag, ah, k int32
	aE = m.G0
	i = aE - 16
	m.G0 = i
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	m.StepsLeft = b - 1
	aH = Fn8421(m, l2, i+12, i+8, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		k = i
		goto b
	}
	h = l0
	l = l1
	e = l2
	c = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a6
	k = c
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = ag
	l = ah
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ag = I
	ah = J
	goto f
g:
	m.StepsLeft = b - 1
	bj = Fn8421(m, e, c+12, c+8, H+4)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		k = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = 63
	af = 128
	bl = o&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(bl)
	bm = int32(uint32(o)>>6)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bm)
	bn = int32(uint32(o)>>12)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bn)
	bo = int32(uint32(o)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bo)
	I = ad
	J = H
	K = r + 4
	goto c
u:
	m.StepsLeft = b - 1
	bf = Fn8421(m, e, c+12, c+8, q+2)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		k = c
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(bh)
	bi = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bi)
	I = A
	J = q
	K = ac + 2
	goto c
j:
	m.StepsLeft = b - 1
	ba = Fn8421(m, e, c+12, c+8, ab+3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		k = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = 63
	aD = 128
	bc = F&aC | aD
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(bc)
	bd = int32(uint32(F)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bd)
	be = int32(uint32(F)>>6)&aC | aD
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(be)
	I = aB
	J = ab
	K = G + 3
	goto c
k:
	if 65535 < uint32(E) {
		ad = aa
		o = E
		H = Z
		goto g
	}
	aB = aa
	F = E
	ab = Z
	goto j
v:
	if uint32(j) <= 2047 {
		goto u
	}
	E = j
	Z = q
	aa = A
	goto k
d:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(D)
	I = B
	J = C
	K = aA + 1
	goto c
l:
	if 127 < uint32(j) {
		goto v
	}
	B = A
	C = q
	D = j
	goto d
e:
	ax = 6
	p = 11561072
	z = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == z {
		goto m
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ay <= n {
		goto x
	}
y:
	p = p + 6
	z = z + 1
	goto w
n:
	n = aw
	x = f
	y = g
	goto e
t:
	f = l - 1
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	g = h + 4
	if uint32(d) <= 1114111 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ
	m.StepsLeft = b - 1
	Fn8668(m, d, 4630, e)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	m.StepsLeft = b - 1
	a3 = Fn8421(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		k = c
		goto b
	}
	ag = g
	ah = f
	goto f
z:
	if d != 35 {
		goto A
	}
	ai = 35
	if f == 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aK != 8419 {
		B = g
		C = f
		D = ai
		goto d
	}
	n = 10263
	x = l - 2
	y = h + 8
	goto e
C:
	if d == 48 {
		goto D
	}
	av = d + 10226
E:
	n = av
	x = l - 2
	y = h + 8
	goto e
F:
	if uint32(d-127464) <= 18 {
		goto G
	}
	if d == 169 {
		goto H
	}
	if d == 174 {
		goto I
	}
	if uint32(d-8482) <= 4471 {
		goto J
	}
	if uint32(d-126980) <= 1724 {
		goto K
	}
	if 2488 < uint32(d-1041605) {
		goto L
	}
	ar = d - 983040
	S = 15
	as = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = as
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S <= w {
		goto O
	}
	at = w + (S - 1)
	T = int32(uint32(at) >> 1)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at&-2)+uint32(_consts[119]))))
	if ar < au {
		goto P
	}
	if uint32(ar) <= uint32(au) {
		U = T
		goto o
	}
	w = T + 1
	goto N
A:
	if base.B2i32(f == 0)|base.B2i32(10 <= uint32(d-48)) != 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 8419 {
		goto C
	}
	B = g
	C = f
	D = d
	goto d
B:
	B = g
	C = 0
	D = ai
	goto d
p:
	if W != 0 {
		n = W
		x = X
		y = Y
		goto e
	}
	E = d
	Z = X
	aa = Y
	goto k
G:
	if f == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 19 < uint32(aj-127463) {
		goto h
	}
	s = 11558384
	t = -40
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto h
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aL+127397 == d {
		goto R
	}
S:
	s = s + 2
	t = t + 4
	goto Q
h:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aP
	m.StepsLeft = b - 1
	Fn8668(m, d, 4630, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	m.StepsLeft = b - 1
	aT = Fn8421(m, e, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		ag = g
		ah = f
		goto f
	}
	k = c
	goto b
T:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	W = aN
	X = l - 2
	Y = h + 8
	goto p
R:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	if aj == aM+127397 {
		goto T
	}
	goto S
H:
	aw = 10325
	goto n
I:
	aw = 10326
	goto n
i:
	W = V
	X = f
	Y = g
	goto p
J:
	L = 70
	ak = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = ak
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L <= u {
		goto W
	}
	al = u + (L - 1)
	N = int32(uint32(al) >> 1)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al&-2)+uint32(_consts[121]))))
	if d < am {
		goto X
	}
	if uint32(d) <= uint32(am) {
		O = N
		goto q
	}
	u = N + 1
	goto V
Y:
	if O < 0 {
		aB = g
		F = d
		ab = f
		goto j
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[122]))))
	V = aV
	goto i
q:
	goto Y
W:
	O = -1
	goto q
X:
	L = N
	ak = u
	goto U
K:
	an = d - 65536
	P = 387
	ao = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ao
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P <= v {
		goto ab
	}
	ap = v + (P - 1)
	Q = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[123]))))
	if an < aq {
		goto ac
	}
	if uint32(an) <= uint32(aq) {
		R = Q
		goto r
	}
	v = Q + 1
	goto aa
ad:
	if R < 0 {
		ad = g
		o = d
		H = f
		goto g
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[124]))))
	V = aW
	goto i
r:
	goto ad
ab:
	R = -1
	goto r
ac:
	P = Q
	ao = v
	goto Z
L:
	j = d
	q = f
	A = g
	goto l
ae:
	if U < 0 {
		ad = g
		o = d
		H = f
		goto g
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[125]))))
	V = aX
	goto i
o:
	goto ae
O:
	U = -1
	goto o
P:
	S = T
	as = w
	goto M
D:
	av = 10284
	goto E
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(z) < uint32(ax) {
		goto ag
	}
	az = d
ah:
	j = az
	q = x
	A = y
	goto l
m:
	goto af
ai:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = a8 + (n - ay)
	goto m
x:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if uint32(n) <= uint32(a7) {
		goto ai
	}
	goto y
ag:
	az = a9
	goto ah
}
func Fn8793(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aK, f, aL, T, w, aM, H, aN, aO, U, V, aP, g, I, aQ int32
	var aR, W, aS, aT, J, aU, aV, X, Y, aW, q, K, aX, aY, Z, aZ int32
	var a0, L, aa, ab, ac, a1, a2, c, r, s, a3, ad, a4, ae, af, a5 int32
	var a6, a7, a8, a9, ba, t, bb, bc, bd, x, y, be, ag, u, v, N int32
	var O, ah, P, d, bf, e, bg, j, ai, k, aj, ak, al, Q, R, l int32
	var bh, bi, bj, am, bk, bl, bm, an, bn, h, z, bo, ao, ap, n, aq int32
	var ar, A, S, as, bp, at, au, bq, i, B, br, av, aw, o, ax, ay int32
	var C, az, aA, bs, bt, bu, bv, aB, bw, bx, by, aC, bz, bA, bB, aD int32
	var bC, bD, bE, aE, bF, aF, bG, aG, aH, aI, aJ, D, E, F, G, bH int32
	p = 0
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, _consts[126]))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-6) <= 4294967291 {
		goto n
	}
	H = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 6 {
		goto o
	}
	U = 1
	m.StepsLeft = b - 1
	V = Fn689(m, H, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if V == 0 {
		aI = H
		aJ = U
		goto h
	}
	g = V
p:
	I = l0 - -64
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aQ == 4 {
		goto q
	}
	W = 2
	m.StepsLeft = b - 1
	aS = Fn696(m, I, f+12, W)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		aG = I
		aH = W
		goto i
	}
r:
	if w == 2 {
		c = aL
		r = p
		goto c
	}
	J = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 6 {
		goto s
	}
	X = 3
	m.StepsLeft = b - 1
	Y = Fn689(m, J, X)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if Y == 0 {
		aI = J
		aJ = X
		goto h
	}
	q = Y
t:
	if uint32(w) < 4 {
		c = q
		r = p
		goto c
	}
	K = l0 + 96
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aX == 4 {
		goto u
	}
	Z = 4
	m.StepsLeft = b - 1
	aZ = Fn696(m, K, f+8, Z)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aG = K
		aH = Z
		goto i
	}
v:
	if w != 5 {
		c = q
		r = p
		goto c
	}
	L = l0 + 112
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aa != 6 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	c = q
	r = a2
c:
	m.StepsLeft = b - 1
	s = Fn8721(m, r, 5)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn8724(m, g, s)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = 0
	if base.B2i32(af <= ae)&base.B2i32(uint32(ad) < uint32(ae)) == af {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 3 <= uint32(a9) {
		goto z
	}
	m.StepsLeft = b - 1
	t = Fn8724(m, c, s)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if t == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = bd - ad
	y = 0
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch be {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		u = y
		v = y
	}
g:
	N = base.I32_div_u_s(u, t)
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = base.I32_div_u_s(int32(-1), O)
	P = base.I32_div_u_s(v, t)
	if base.B2i32(uint32(ah) < uint32(N))|base.B2i32(uint32(ah) < uint32(P)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn8737(m, c, 0, u-t*N, s)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn8737(m, c, 0, v-t*P, s)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	j = O * N
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-ai) < uint32(j) {
		goto e
	}
	k = O * P
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(-25-aj) < uint32(k) {
		goto e
	}
	ak = ai + j
	al = k + aj
	if uint32(-25-al) < uint32(ak) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = ak + al
	if uint32(-25-R) < uint32(Q) {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn4992(m, 1, Q, R&-8+24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R + Q
	h = l + 16
	if j != 0 {
		goto F
	}
	ao = h
G:
	S = ao
H:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as != 0 {
		goto I
	}
J:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = S + bp
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if au != 0 {
		goto K
	}
L:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = at + bq
	if k != 0 {
		goto M
	}
	av = i
N:
	az = av
O:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA != 0 {
		goto P
	}
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bs))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bu&64 != 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
j:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bx&64 != 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = by - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, G, D)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn671(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		D = p
		E = p
		F = T
		G = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	D = aI
	E = aJ
	F = 9
	G = 4
	goto f
o:
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	g = aO
	goto p
i:
	D = aG
	E = aH
	F = 9
	G = 0
	goto f
q:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	goto r
s:
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	q = aV
	goto t
u:
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aY
	goto v
w:
	if aa == 1 {
		c = q
		r = p
		goto c
	}
	ab = 5
	m.StepsLeft = b - 1
	ac = Fn689(m, L, ab)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ac != 0 {
		c = q
		r = ac
		goto c
	}
	D = L
	E = ab
	F = 9
	G = 5
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 == 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
y:
	m.StepsLeft = b - 1
	Fn684(m, 3)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn679(m, 4, 8638115, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn684(m, 3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
D:
	ag = int32(uint32(x) >> 1)
	u = ag
	v = x - ag
	goto g
B:
	u = x
	v = y
	goto g
C:
	u = y
	v = x
	goto g
d:
	aF = 0
	m.StepsLeft = b - 1
	Fn4470(m, aF, 8400700, aF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
e:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bD&64 != 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = bE - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
E:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&64 != 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
m:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bl&64 != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	an = bm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
R:
	if z != 0 {
		goto S
	}
T:
	ap = h + j
	n = h + z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ap) <= uint32(n) {
		goto V
	}
	aq = n - h
	ar = ap - n
	if aq < ar {
		goto W
	}
	A = ar
X:
	if A != 0 {
		goto Y
	}
Z:
	n = n + A
	goto U
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 1 {
		goto R
	}
	if j != 0 {
		goto aa
	}
ab:
	ao = h + j
	goto G
aa:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	base.MemoryFill(m, h, bo, j)
	goto ab
S:
	base.MemoryCopy(m, h, c+16, z)
	goto T
V:
	S = n
	goto H
W:
	A = aq
	goto X
Y:
	base.MemoryCopy(m, n, h, A)
	goto Z
I:
	base.MemoryCopy(m, S, d+16, as)
	goto J
K:
	base.MemoryCopy(m, at, g+16, au)
	goto L
ac:
	if B != 0 {
		goto ad
	}
ae:
	aw = i + k
	o = i + B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aw) <= uint32(o) {
		goto ag
	}
	ax = o - i
	ay = aw - o
	if ax < ay {
		goto ah
	}
	C = ay
ai:
	if C != 0 {
		goto aj
	}
ak:
	o = o + C
	goto af
M:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 1 {
		goto ac
	}
	if k != 0 {
		goto al
	}
am:
	av = i + k
	goto N
al:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	base.MemoryFill(m, i, br, k)
	goto am
ad:
	base.MemoryCopy(m, i, c+16, B)
	goto ae
ag:
	az = o
	goto O
ah:
	C = ax
	goto ai
aj:
	base.MemoryCopy(m, o, i, C)
	goto ak
P:
	base.MemoryCopy(m, az, e+16, aA)
	goto Q
}
func Fn9493(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, c, u, y, ae, n, af, z, A, ag, B, o, C, ah, ai int32
	var e, p, aj, ak, D, E, al, am, h, i, an, F, G, H, ao, I int32
	var J, K, q, r, s, t, ap, L, N, k, f, j, O, aq, ar, g int32
	var P, as, Q, at, au, av, R, S, aw, ax, ay, az, aA, aB, aC, aD int32
	var T, aE, U, aF, aG, V, aH, aI, aJ, W, X, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, l, v, w, Y, aZ, x int32
	var Z, a0, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, ab, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, ac, bv, bw, bx, by, bz int32
	_, _, _, _, _, _, _, _, _, _, _, _ = at, aA, aC, aF, aI, aP, aT, a1, bb, bj, br, by
	d = 0
	ad = m.G0
	c = ad - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-4) <= 4294967292 {
		goto j
	}
	n = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af != 6 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		o = B
		goto f
	}
	e = 0
l:
	if u == 1 {
		L = d
		N = d
		goto g
	}
	p = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aj - 1 {
	case 0:
		h = d
		i = d
		goto c
	default:
	case 5:
		goto m
	case 6:
		goto n
	}
	D = 2
	m.StepsLeft = b - 1
	E = Fn689(m, p, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E != 0 {
		h = d
		i = E
		goto c
	}
	q = 9
	r = p
	s = 27
	t = D
e:
	m.StepsLeft = b - 1
	Fn672(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = O - ar
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 0
	m.StepsLeft = b - 1
	S = Fn3160(m, av+16, 8608286, 18, R, R)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aC = Fn3120(m, S, 3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T == 0 {
		goto q
	}
	if 4096 <= uint32(T) {
		goto r
	}
	W = e + 16
	X = 0
	m.StepsLeft = b - 1
	aK = Fn3157(m, W, X, c+128, X)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto s
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	if aR&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	aS = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	aT = Fn527(m, aS, 0, 8392593, c+112)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
g:
	k = 0
	f = L
	j = N
	goto d
t:
	k = base.B2i32(H != 0)
	f = h
	j = i
	goto d
j:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, 3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		q = y
		r = d
		s = d
		t = d
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	q = 9
	r = I
	s = J
	t = K
	goto e
f:
	C = 16
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	ai = Fn10596(m, o+C)
	a = m.M
	b = m.StepsLeft
	if ah == ai {
		e = o
		goto l
	}
	I = n
	J = C
	K = 1
	goto i
k:
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, n, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A != 0 {
		o = A
		goto f
	}
	q = 9
	r = n
	s = 16
	t = z
	goto e
c:
	if u != 3 {
		k = 0
		f = h
		j = i
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch an - 2 {
	case 0:
		L = h
		N = i
		goto g
	case 1:
		k = 1
		f = h
		j = i
		goto d
	default:
	}
	F = 3
	G = l0 + 80
	m.StepsLeft = b - 1
	H = Fn693(m, G, F)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if H != 2 {
		goto t
	}
	I = G
	J = 2
	K = F
	goto i
m:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	h = d
	i = am
	goto c
n:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	h = ak
	i = d
	goto c
o:
	as = *(*int32)(unsafe.Add(a, _consts[128]))
	Q = 0
	m.StepsLeft = b - 1
	at = Fn527(m, as, Q, 8424986, Q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
p:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	aA = Fn527(m, az, 0, 8572505, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
q:
	aE = *(*int32)(unsafe.Add(a, _consts[129]))
	U = 0
	m.StepsLeft = b - 1
	aF = Fn527(m, aE, U, 8518570, U)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
r:
	V = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + V
	aH = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	aI = Fn527(m, aH, 0, 8506340, c+V)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
h:
	if f != 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	ab = Fn9494(m, bl, j, e, k, c+124)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ab == -1 {
		goto v
	}
	ac = 0
	if ab|base.B2i32(j == ac) == ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
s:
	m.StepsLeft = b - 1
	aM = Fn3156(m, W, 511, 1, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	aO = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	aP = Fn527(m, aO, 0, 8489476, c+32)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
u:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aV == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = aX
	v = aY
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if w == 0 {
		goto A
	}
	if w == 10 {
		goto B
	}
	x = l
	Z = w
C:
	if Z&255 != 6 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	a5 = Fn9494(m, a3, a4, e, k, c+124)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	switch a5 + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
A:
	l = l + (aW<<1&8 ^ 24)
	v = v - 1
	goto y
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	x = Y + 8
	Z = aZ
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[129]))
	aa = 0
	m.StepsLeft = b - 1
	a1 = Fn527(m, a0, aa, 8536963, aa)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
F:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bg
	bi = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	bj = Fn527(m, bi, 0, 8715816, c+96)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	bb = Fn527(m, ba, 0, 8459445, c+80)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4930(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
v:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bp
	bq = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	br = Fn527(m, bq, 0, 8459445, c+48)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4930(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
w:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	by = Fn527(m, bx, 0, 8715816, c - -64)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9739(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, c, bg, bh, bi, O, f, ao, bj, bk, ap, bl, aq, k, ar, bm int32
	var bn, P, Q, bo, as, R, at, w, x, bp, au, bq, br, av, S, aw int32
	var T, U, V, bs, bt, bu, bv, bw, ax, bx, by, ay, bz, l, az, bA int32
	var bB, W, X, bC, aA, Y, aB, y, z, bD, aC, bE, bF, aD, Z, aE int32
	var aa, aF, bG, bH, ab, aG, A, aH, g, j, B, bI, aI, C, ac, D int32
	var bJ, aJ, E, ad, F, bK, ae, G, af, H, bL, aK, aL, n, o, v int32
	var bM, I, ag, bN, aM, aN, aO, aP, ah, aQ, ai, r, s, J, aR, bO int32
	var aS, aT, t, bP, u, e, bQ, aU, bR, bS, bT, h, bU, bV, bW, bX int32
	var bY, bZ, b0, aV, b1, b2, b3, aW, b4, aX, K, d, b5, aY, aZ, aj int32
	var ak, a0, a1, b6, b7, a2, L, a3, N, a4, a5, al, b8, b9, a6, p int32
	var a7, ca, cb, cc, cd, ce, cf, cg, a8, am, ch, ci, i, cj, a9, ck int32
	var cl, cm, cn, ba, co, bb, an, cp, cq, bc, q, bd, be, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz int32
	_, _, _, _, _, _ = bm, bA, bX, ce, ct, cy
	bf = m.G0
	c = bf - 80
	m.G0 = c
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 76
	m.StepsLeft = b - 1
	bh = Fn709(m, bg, 8627875, c - -64)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if f == 0 {
		goto s
	}
	aq = f + 88
	k = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ar == 0 {
		goto t
	}
	P = ar
u:
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(Q+(bo|P)<<2)))
	if as == -1 {
		goto g
	}
	R = as + Q
	at = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if at == k {
		T = R
		goto h
	}
	w = R
	x = at
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bp != P) != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if au != bq {
		goto i
	}
	m.StepsLeft = b - 1
	br = Fn10583(m, x+16, k+16, au)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		T = w
		goto h
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if av == -1 {
		goto g
	}
	S = av + Q
	aw = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aw != k {
		w = S
		x = aw
		goto v
	}
	T = S
h:
	U = T
w:
	if U == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if bs&4 != 0 {
		goto x
	}
y:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn9740(m, f, bu, V, l1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
s:
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if ao != 0 {
		goto z
	}
A:
	ap = 0
	m.StepsLeft = b - 1
	Fn4470(m, ap, 8425164, ap)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
z:
	bj = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bk = *(*int32)(unsafe.Add(a, _consts[131]))
	if bj == bk {
		goto b
	}
	goto A
j:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(O-24))))
	if bw == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O-32)))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	m.StepsLeft = b - 1
	ay = m.T0[by].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+76))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if az == 0 {
		goto B
	}
	W = az
C:
	X = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(X+(bC|W)<<2)))
	if aA == -1 {
		goto l
	}
	Y = aA + X
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aB == l {
		aa = Y
		goto m
	}
	y = Y
	z = aB
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if base.B2i32(z == 0)|base.B2i32(bD != W) != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aC != bE {
		goto n
	}
	m.StepsLeft = b - 1
	bF = Fn10583(m, z+16, l+16, aC)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		aa = y
		goto m
	}
n:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aD == -1 {
		goto l
	}
	Z = aD + X
	aE = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aE != l {
		y = Z
		z = aE
		goto D
	}
	aa = Z
m:
	aF = aa
E:
	if aF == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn9740(m, f, bG, 0, l1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	bm = Fn4485(m, k)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = bn
	goto u
g:
	U = 0
	goto w
x:
	bt = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if bt != f {
		goto j
	}
	goto y
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if uint32(aG) < 2 {
		goto e
	}
	A = ab + 16
	aH = A + aG
	g = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aH-2) < uint32(g) {
		goto e
	}
	j = aH - 1 - g
	B = 0
	if base.B2i32(g&3 == B)|base.B2i32(j == B) == B {
		goto G
	}
	n = g
	o = j
	v = base.B2i32(j != B)
d:
	if v == 0 {
		goto o
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(58 == bM)|base.B2i32(uint32(o) < 4) == 0 {
		goto H
	}
	aQ = n
	ai = o
I:
	if ai == 0 {
		goto o
	}
	r = aQ
	s = ai
c:
	J = r
	aR = s
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 58 == bO {
		goto K
	}
	aS = 1
	aT = aR - aS
	if aT != 0 {
		J = J + aS
		aR = aT
		goto J
	}
o:
	t = 0
L:
	if t == 0 {
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bP != 58 {
		g = t + 1
		goto F
	}
	u = t - A
	m.StepsLeft = b - 1
	e = Fn4978(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aU = e + 16
	if u != 0 {
		goto M
	}
N:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aU))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	m.StepsLeft = b - 1
	h = Fn3210(m, e)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if h == 0 {
		goto O
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b2&64 != 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
p:
	aX = 2
	K = t + aX
	d = bT - u - aX
	if f == h {
		goto q
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if b5&1 != 0 {
		goto P
	}
	a2 = f
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = base.B2i32(L == h)
	if L == h {
		N = a3
		goto f
	}
	if L != 0 {
		a2 = L
		goto Q
	}
	N = a3
f:
	a4 = N
R:
	if a4 != 0 {
		goto q
	}
	a5 = d & -8
	al = a5 + 24
	if 32769 <= uint32(al) {
		goto S
	}
	a6 = c - (a5+39)&-16
	m.G0 = a6
	p = a6
T:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	a7 = p + 16
	if d != 0 {
		goto U
	}
V:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(d+a7))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cb
	cd = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	ce = Fn527(m, cd, -1, 8623981, c+48)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if uint32(al) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	bA = Fn4485(m, l)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	W = bB
	goto C
l:
	aF = 0
	goto E
e:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	cx = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	cy = Fn527(m, cx, 0, 8405992, c)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
G:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bI == 58 {
		goto W
	}
	aI = 1
	C = j - aI
	ac = 0
	D = g + aI
	if base.B2i32(D&3 == ac)|base.B2i32(C == ac) != 0 {
		n = D
		o = C
		v = base.B2i32(C != ac)
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bJ == 58 {
		r = D
		s = C
		goto c
	}
	aJ = 2
	E = j - aJ
	ad = 0
	F = g + aJ
	if base.B2i32(F&3 == ad)|base.B2i32(E == ad) != 0 {
		n = F
		o = E
		v = base.B2i32(E != ad)
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bK == 58 {
		r = F
		s = E
		goto c
	}
	ae = 3
	G = j - ae
	af = 0
	H = g + ae
	if base.B2i32(H&ae == af)|base.B2i32(G == af) != 0 {
		n = H
		o = G
		v = base.B2i32(G != af)
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bL == 58 {
		r = H
		s = G
		goto c
	}
	aK = 4
	aL = j - aK
	n = g + aK
	o = aL
	v = base.B2i32(aL != 0)
	goto d
W:
	r = g
	s = j
	goto c
H:
	I = n
	ag = o
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	aM = bN ^ 976894522
	aN = -2139062144
	if (16843008-aM|aM)&aN != aN {
		r = I
		s = ag
		goto c
	}
	aO = 4
	aP = I + aO
	ah = ag - aO
	if 3 < uint32(ah) {
		I = aP
		ag = ah
		goto X
	}
	aQ = aP
	ai = ah
	goto I
K:
	t = J
	goto L
M:
	base.MemoryCopy(m, aU, A, u)
	goto N
O:
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	if bV == 0 {
		goto Y
	}
Z:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bZ&64 != 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bW = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	bX = Fn527(m, bW, -1, 8406213, c+16)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto Z
q:
	m.StepsLeft = b - 1
	a8 = Fn4501(m, h+88, K, d)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(a8)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if ch&4 != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	i = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	a9 = i + 16
	if d != 0 {
		goto ac
	}
ad:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(d+a9))) = uint8(ck)
	m.StepsLeft = b - 1
	Fn9740(m, h, i, am, l1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cm&64 != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = cn - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
P:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if aY == 0 {
		goto ae
	}
	aZ = aY + 1
	aj = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = aZ - 1
	a0 = 0
	a1 = base.B2i32(ak != a0)
	if ak == a0 {
		N = a1
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+288))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+aj)))
	if b7 != h {
		aZ = ak
		aj = aj + 4
		goto af
	}
	N = a1
	goto f
ae:
	a4 = 0
	goto R
S:
	m.StepsLeft = b - 1
	b8 = Fn4978(m, al)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	p = b8
	goto T
U:
	base.MemoryCopy(m, a7, K, d)
	goto V
r:
	bb = d & -8
	an = bb + 24
	if 32769 <= uint32(an) {
		goto ag
	}
	bc = c - (bb+39)&-16
	m.G0 = bc
	q = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	bd = q + 16
	if d != 0 {
		goto ai
	}
aj:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bd))) = uint8(be)
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	cs = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	ct = Fn527(m, cs, be, 8405992, c+32)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if uint32(an) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if ci != h {
		goto r
	}
	goto ab
ac:
	base.MemoryCopy(m, a9, K, d)
	goto ad
ag:
	m.StepsLeft = b - 1
	cp = Fn4978(m, an)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	q = cp
	goto ah
ai:
	base.MemoryCopy(m, bd, K, d)
	goto aj
}
func Fn10093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a3, e, ak, a4, al, a5, am, an, a6, o, ao, a7, a8, ap, y int32
	var a9, ba, aq, c, p, k, d, ar, as, J, bb, z, K, at, A, bc int32
	var B, bd, be, au, bf, av, bg, aw, bh, bi, ax, ay, L, az, aA, N int32
	var f, O, bj, aB, aC, P, i, Q, bk, R, S, T, aD, bl, aE, q int32
	var U, V, W, aF, bm, aG, r, X, bn, C, aH, bo, aI, bp, aJ, bq int32
	var D, aK, br, bs, bt, bu, bv, bw, bx, aL, by, bz, bA, s, aM, aN int32
	var aO, t, aP, Y, bB, h, g, Z, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var u, bK, E, aa, ab, F, bL, bM, bN, j, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, ac, G, aQ, aR, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var aS, aT, b6, b7, b8, b9, aU, aV, l, n, ca, ad, cb, ae, af, ag int32
	var aW, cc, aX, v, ah, cd, H, aY, ce, aZ, cf, a0, cg, I, ch, a1 int32
	var ci, cj, ck, ai, cl, cm, aj, cn, a2, co, w int32
	x = 0
	a3 = m.G0
	e = a3 - 32
	m.G0 = e
	if l1 == x {
		goto x
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am == 10 {
		goto y
	}
	o = l1
	ao = am
z:
	switch ao&255 - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	m.StepsLeft = b - 1
	y = Fn4668(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ba&64 != 0 {
		goto C
	}
	aq = 262
D:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aq
	c = e + 16
	p = l2
	k = y
h:
	d = l0 - 72
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar != 0 {
		goto E
	}
F:
	J = 0
	m.StepsLeft = b - 1
	Fn4470(m, J, 8576524, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	z = J
G:
	K = l0 - 56
	at = 1
	A = l0 - 44
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	switch bc - 2 {
	case 0:
		ax = p
		ay = x
		L = z
		az = at
		goto n
	case 1:
		goto H
	default:
	}
	m.StepsLeft = b - 1
	B = Fn10029(m, d, z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if B == 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if c != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if au == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bf != 9 {
		goto i
	}
	av = 0
	m.StepsLeft = b - 1
	Fn4470(m, av, 8538705, av)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
m:
	w = 12715888
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return w
x:
	ak = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if a4 != 3 {
		c = ak
		p = ak
		k = x
		goto h
	}
	al = 0
	m.StepsLeft = b - 1
	Fn4470(m, al, 8538705, al)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 == 0 {
		goto m
	}
b:
	m.StepsLeft = b
	return 0
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if a8 == 3 {
		goto J
	}
	ap = 0
K:
	c = o
	p = ap
	k = x
	goto h
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	c = o
	p = l2
	k = a7
	goto h
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	o = an + 8
	ao = a6
	goto z
J:
	ap = l2
	goto K
C:
	aq = 6
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		z = as
		goto G
	}
	goto F
a:
	if c != e+16 {
		w = l4
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if cm == 0 {
		w = l4
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2
	if a2 != 0 {
		w = l4
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, aj)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	w = l4
	goto c
o:
	if aA == 1 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv == 0 {
		goto M
	}
N:
	if c != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL == 2 {
		goto Q
	}
	s = f
	aM = aL
R:
	if aM == 0 {
		goto S
	}
	if c == 0 {
		goto T
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = e + 12
	Y = 0
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bB != 0 {
		goto U
	}
	if t != 0 {
		ab = Y
		goto p
	}
	E = s
	aa = Y
q:
	if aP == 0 {
		ab = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	ab = E
p:
	F = ab
r:
	if F != 0 {
		aS = F
		goto V
	}
	if 2 <= uint32(l3-1) {
		goto a
	}
	if c == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = bM
	G = bL
	aQ = 1
W:
	aR = 0
	if base.B2i32(aR <= G)&base.B2i32(G <= ac) == aR {
		goto X
	}
Y:
	if aQ == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 < 0 {
		goto a
	}
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	b4 = Fn5418(m, b1, b2, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	aS = b4
V:
	aT = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	m.StepsLeft = b - 1
	Fn10037(m, d, aS, l4, aT, aT, b6, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	if L == 0 {
		goto a
	}
	aA = ax
	N = ay
	f = L
	O = az
	goto o
H:
	m.StepsLeft = b - 1
	aw = Fn10029(m, d, z)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = 1
	ay = aw
	L = aw
	az = base.B2i32(bi == 0)
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	aA = p
	N = be
	f = B
	O = at
	goto o
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b9 != 3 {
		goto a
	}
	aU = l0 - 48
	aV = l0 - 52
	l = 0
	n = N
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca < l {
		goto a
	}
	if O == 0 {
		goto ab
	}
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(aV)))
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if ah == 0 {
		goto ad
	}
	if H == 0 {
		goto ae
	}
af:
	if cd != 0 {
		goto ag
	}
	aZ = 8
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(H+aZ)))
	if ah != 0 {
		goto ai
	}
	a0 = 0
aj:
	m.StepsLeft = b - 1
	cg = Fn5025(m, cf, a0)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		I = 1
		goto j
	}
ae:
	I = 0
j:
	if I == 0 {
		ai = l
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch == l {
		goto ak
	}
	ai = l + 1
t:
	cl = *(*int32)(unsafe.Add(a, uint32(n)+24))
	l = ai
	n = cl
	goto aa
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj == 4 {
		goto Z
	}
	aB = l0 - 48
	aC = l0 - 52
	P = k + 16
	i = N
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto a
	}
	if O == 0 {
		goto am
	}
an:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if U == P {
		goto ao
	}
	if U == 0 {
		goto ap
	}
	if P == 0 {
		goto aq
	}
	V = U
	W = P
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aF != bm {
		goto as
	}
	aG = 1
	if aF != 0 {
		V = V + aG
		W = W + aG
		goto ar
	}
	r = 1
d:
	if r == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(aC)))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if X == 0 {
		goto at
	}
	if C == 0 {
		goto au
	}
av:
	if bn != 0 {
		goto aw
	}
	aI = 8
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(C+aI)))
	if X != 0 {
		goto ay
	}
	aJ = 0
az:
	m.StepsLeft = b - 1
	bq = Fn5025(m, bp, aJ)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		D = 1
		goto l
	}
au:
	D = 0
l:
	if D == 0 {
		goto k
	}
	aK = 0
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn10037(m, d, i, l4, aK, aK, br, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto a
k:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	i = bu
	goto al
am:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	R = bk + 16
	if Q == R {
		goto aA
	}
	if Q == 0 {
		goto aB
	}
	if R == 0 {
		goto aC
	}
	S = Q
	T = R
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aD != bl {
		goto aE
	}
	aE = 1
	if aD != 0 {
		S = S + aE
		T = T + aE
		goto aD
	}
	q = 1
e:
	if q == 0 {
		goto k
	}
	goto an
aA:
	q = 1
	goto e
aB:
	q = 0
	goto e
aC:
	q = 0
	goto e
aE:
	q = 0
	goto e
ao:
	r = 1
	goto d
ap:
	r = 0
	goto d
aq:
	r = 0
	goto d
as:
	r = 0
	goto d
at:
	aH = 1
	if C == 0 {
		D = aH
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bo != 0 {
		goto av
	}
	D = aH
	goto l
aw:
	aI = 12
	goto ax
ay:
	aJ = X + 16
	goto az
M:
	m.StepsLeft = b - 1
	Fn6183(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto N
aF:
	if l3 == 3 {
		goto aG
	}
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	m.StepsLeft = b - 1
	Fn10037(m, d, f, l4, 1, k, bV, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto a
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bx != 4 {
		goto aF
	}
	goto P
T:
	if 2 <= uint32(l3-1) {
		goto a
	}
	goto s
Q:
	m.StepsLeft = b - 1
	by = Fn10029(m, d, f)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	s = by
	aM = bA
	goto R
S:
	if c == 0 {
		F = s
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN == 0 {
		F = s
		goto r
	}
	aO = 0
	if 2 <= uint32(l3-1) {
		goto a
	}
	ac = aO
	G = aN
	aQ = aO
	goto W
U:
	h = s
	g = Y
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	if base.B2i32(h == Z)|base.B2i32(base.B2i32(t < Z)|base.B2i32(g <= t) == Z) != 0 {
		E = h
		aa = g
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bC != 1 {
		u = g
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bF = Fn10030(m, h, bD, bE)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		u = g
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	switch bG - 1 {
	case 0:
		goto aJ
	case 1:
		goto u
	default:
		u = g
	}
f:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	h = bK
	g = u
	goto aI
u:
	if t == g {
		goto aK
	}
	u = g + 1
	goto f
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	bJ = Fn5025(m, bH, bI+16)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		u = g
		goto f
	}
	goto u
aK:
	E = h
	aa = t
	goto q
aG:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bN
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bO != 1 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bR = Fn10030(m, j, bP, bQ)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	bT = Fn5025(m, bS, k+16)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto v
	}
w:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bU
	goto aL
aM:
	if j == 0 {
		goto a
	}
	goto aH
v:
	goto aM
X:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8406307, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto Y
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	ae = cb + 16
	if ad == ae {
		goto aN
	}
	if ad == 0 {
		goto aO
	}
	if ae == 0 {
		goto aP
	}
	af = ad
	ag = ae
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aW != cc {
		goto aR
	}
	aX = 1
	if aW != 0 {
		af = af + aX
		ag = ag + aX
		goto aQ
	}
	v = 1
g:
	if v == 0 {
		ai = l
		goto t
	}
	goto ac
aN:
	v = 1
	goto g
aO:
	v = 0
	goto g
aP:
	v = 0
	goto g
aR:
	v = 0
	goto g
ad:
	aY = 1
	if H == 0 {
		I = aY
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ce != 0 {
		goto af
	}
	I = aY
	goto j
ag:
	aZ = 12
	goto ah
ai:
	a0 = ah + 16
	goto aj
ak:
	a1 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	Fn10037(m, d, n, l4, a1, a1, ci, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, aS, i, d, c5, j, k, aT, aU, aV, l, aW, aX, c6, c7, c8 int32
	var c9, aY, n, o, aZ, a0, a1, p, a2, a3, a4, q, r, a5, a6, a7 int32
	var s, a8, a9, t, u, ba, bb, bc, v, bd, be, bf, w, x, bg, bh int32
	var bi, y, bj, bk, bl, z, A, bm, bn, bo, B, bp, bq, C, D, br int32
	var bs, bt, E, bu, bv, F, G, bw, bx, by, H, bz, bA, bB, I, J int32
	var bC, bD, bE, K, bF, bG, L, N, e, f, h, O, da, P, db, bH int32
	var Q, R, S, bI, bJ, bK, T, bL, U, dc, V, W, bM, bN, bO, X int32
	var bP, bQ, Y, Z, bR, bS, bT, aa, bU, bV, ab, ac, bW, bX, bY, ad int32
	var bZ, b0, ae, af, b1, b2, b3, ag, b4, b5, ah, ai, b6, b7, b8, aj int32
	var b9, ca, ak, al, cb, cc, cd, am, ce, cf, an, ao, cg, ch, ci, ap int32
	var cj, ck, aq, ar, cl, cm, cn, as, co, cp, at, au, cq, cr, cs, av int32
	var ct, cu, aw, ax, cv, cw, cx, ay, cy, cz, az, aA, cA, cB, cC, aB int32
	var cD, cE, aC, aD, cF, cG, cH, aE, cI, cJ, aF, aG, cK, cL, cM, aH int32
	var cN, cO, aI, aJ, cP, cQ, cR, aK, cS, cT, aL, aM, cU, cV, cW, aN int32
	var cX, cY, cZ, aO, aP, c0, c1, c2, aQ, c3, c4, c, aR int32
	var dd, de, df, dg, dh, di, dj, dk, dl int64
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 8 {
		goto w
	}
	d = 0
	switch g - 3 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		e = d
		f = d
		h = d
	case 3:
		goto z
	case 4:
		goto A
	case 7:
		goto B
	case 9:
		goto C
	}
b:
	O = 8
	da = *(*int32)(unsafe.Add(b, _consts[132]))
	P = *(*int32)(unsafe.Add(b, uint32(da)+140))
	if l1 == P {
		c = O
		goto a
	}
	db = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if db == g {
		goto D
	}
E:
	if g == 8 {
		goto F
	}
G:
	if h != 0 {
		goto H
	}
I:
	if e != 0 {
		goto J
	}
K:
	if f != 0 {
		goto L
	}
M:
	if e != 0 {
		goto N
	}
O:
	if f != 0 {
		goto P
	}
Q:
	if e != 0 {
		goto R
	}
S:
	if f != 0 {
		goto T
	}
U:
	if e != 0 {
		goto V
	}
W:
	if f != 0 {
		goto X
	}
Y:
	if e != 0 {
		goto Z
	}
aa:
	if f != 0 {
		goto ab
	}
ac:
	if e != 0 {
		goto ad
	}
ae:
	if f != 0 {
		goto af
	}
ag:
	if e != 0 {
		goto ah
	}
ai:
	if f != 0 {
		goto aj
	}
ak:
	if e != 0 {
		goto al
	}
am:
	cZ = -1
	if f == 0 {
		aR = cZ
		goto d
	}
	aO = l1 + 16
	aP = 8666876
	c0 = 6
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if c1 == c2 {
		goto ao
	}
	c4 = c1 - c2
ap:
	if c4 != 0 {
		aR = cZ
		goto d
	}
aq:
	c = 184
a:
	*(*int32)(unsafe.Add(b, _consts[133])) = c
	aR = 0
d:
	m.StepsLeft = a
	return aR
e:
	c = 72
	goto a
f:
	c = 24
	goto a
g:
	c = 88
	goto a
h:
	c = 64
	goto a
i:
	c = 128
	goto a
j:
	c = 136
	goto a
k:
	c = 144
	goto a
l:
	c = 152
	goto a
m:
	c = 160
	goto a
n:
	c = 168
	goto a
o:
	c = 176
	goto a
p:
	c = 40
	goto a
c:
	e = N
	f = 0
	h = L
	goto b
ar:
	I = aY
	J = 8638971
	bC = 10
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bD == bE {
		goto at
	}
	bG = bD - bE
au:
	if bG == 0 {
		goto p
	}
	L = d
	N = 1
	goto c
q:
	c = 56
	goto a
av:
	dj = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dj == 6005344831030120268 {
		goto q
	}
	bB = 0
	L = bB
	N = bB
	goto c
r:
	c = 16
	goto a
aw:
	di = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if di != 5496996620749197132 {
		goto av
	}
	goto r
s:
	c = 48
	goto a
ax:
	F = bf
	G = 8628941
	bw = 7
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	by = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bx == by {
		goto az
	}
	bA = bx - by
aA:
	if bA != 0 {
		e = d
		f = d
		h = d
		goto b
	}
	goto s
t:
	c = 0
	goto a
aB:
	dh = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dh != 5643649473072025420 {
		goto aw
	}
	goto t
x:
	bl = l1 + 16
	z = bl
	A = 8478607
	bm = 3
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bn == bo {
		goto aD
	}
	bq = bn - bo
aE:
	if bq == 0 {
		goto g
	}
	C = bl
	D = 8462272
	br = 3
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bs == bt {
		goto aG
	}
	bv = bs - bt
aH:
	if bv == 0 {
		goto s
	}
	e = d
	f = d
	h = d
	goto b
A:
	bf = l1 + 16
	w = bf
	x = 8631511
	bg = 7
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bh == bi {
		goto aJ
	}
	bk = bh - bi
aK:
	if bk != 0 {
		goto ax
	}
	goto g
z:
	a4 = l1 + 16
	q = a4
	r = 8484737
	a5 = 6
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a6 == a7 {
		goto aM
	}
	a9 = a6 - a7
aN:
	if a9 == 0 {
		goto f
	}
	t = a4
	u = 8522339
	ba = 6
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bb == bc {
		goto aP
	}
	be = bb - bc
aQ:
	if be == 0 {
		goto p
	}
	e = d
	f = 1
	h = d
	goto b
B:
	aY = l1 + 16
	n = aY
	o = 8633357
	aZ = 10
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if a0 == a1 {
		goto aS
	}
	a3 = a0 - a1
aT:
	if a3 != 0 {
		goto ar
	}
	goto f
aU:
	c6 = *(*int32)(unsafe.Add(b, uint32(l1+16)))
	if c6 == 1852797539 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c7 == 1852990827 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c8 == 1818845549 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c9 == 1937204590 {
		goto q
	}
	L = 1
	N = 0
	goto c
u:
	c = 80
	goto a
w:
	aS = 32
	dd = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dd == 5211884408034250572 {
		c = aS
		goto a
	}
	i = l1 + 16
	de = *(*int64)(unsafe.Add(b, uint32(i)))
	if de == 8751735916204352883 {
		c = aS
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(i)))
	if df == 8532476796144481633 {
		goto u
	}
	dg = *(*int64)(unsafe.Add(b, uint32(i)))
	if dg != 5642819307433316172 {
		goto aB
	}
	goto e
C:
	j = l1 + 16
	k = 8616343
	aT = 12
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aU == aV {
		goto aW
	}
	aX = aU - aV
aX:
	if aX != 0 {
		e = d
		f = d
		h = d
		goto b
	}
	goto u
y:
	c5 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c5 != 1752462689 {
		goto aU
	}
	c = 32
	goto a
aW:
	l = 1
	aW = aT - l
	if aW != 0 {
		j = j + l
		k = k + l
		aT = aW
		goto aV
	}
	aX = 0
	goto aX
aS:
	p = 1
	a2 = aZ - p
	if a2 != 0 {
		n = n + p
		o = o + p
		aZ = a2
		goto aR
	}
	a3 = 0
	goto aT
aM:
	s = 1
	a8 = a5 - s
	if a8 != 0 {
		q = q + s
		r = r + s
		a5 = a8
		goto aL
	}
	a9 = 0
	goto aN
aP:
	v = 1
	bd = ba - v
	if bd != 0 {
		t = t + v
		u = u + v
		ba = bd
		goto aO
	}
	be = 0
	goto aQ
aJ:
	y = 1
	bj = bg - y
	if bj != 0 {
		w = w + y
		x = x + y
		bg = bj
		goto aI
	}
	bk = 0
	goto aK
aD:
	B = 1
	bp = bm - B
	if bp != 0 {
		z = z + B
		A = A + B
		bm = bp
		goto aC
	}
	bq = 0
	goto aE
aG:
	E = 1
	bu = br - E
	if bu != 0 {
		C = C + E
		D = D + E
		br = bu
		goto aF
	}
	bv = 0
	goto aH
az:
	H = 1
	bz = bw - H
	if bz != 0 {
		F = F + H
		G = G + H
		bw = bz
		goto ay
	}
	bA = 0
	goto aA
at:
	K = 1
	bF = bC - K
	if bF != 0 {
		I = I + K
		J = J + K
		bC = bF
		goto as
	}
	bG = 0
	goto au
D:
	bH = 16
	Q = 0
	if g == Q {
		U = Q
		goto v
	}
	R = l1 + bH
	S = P + bH
	bI = g
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bJ == bK {
		goto aZ
	}
	U = bJ - bK
v:
	if U == 0 {
		c = O
		goto a
	}
	goto E
aZ:
	T = 1
	bL = bI - T
	if bL != 0 {
		R = R + T
		S = S + T
		bI = bL
		goto aY
	}
	U = Q
	goto v
F:
	dk = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dk == 5928236110638960460 {
		c = O
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(l1+16)))
	if dl == 5783560171632938828 {
		goto h
	}
	goto G
H:
	dc = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if dc == 1885566325 {
		goto h
	}
	goto I
J:
	V = l1 + 16
	W = 8678299
	bM = 10
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bN == bO {
		goto a1
	}
	bQ = bN - bO
a2:
	if bQ == 0 {
		goto i
	}
	goto K
a1:
	X = 1
	bP = bM - X
	if bP != 0 {
		V = V + X
		W = W + X
		bM = bP
		goto a0
	}
	bQ = 0
	goto a2
L:
	Y = l1 + 16
	Z = 8678255
	bR = 6
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bS == bT {
		goto a4
	}
	bV = bS - bT
a5:
	if bV == 0 {
		goto i
	}
	goto M
a4:
	aa = 1
	bU = bR - aa
	if bU != 0 {
		Y = Y + aa
		Z = Z + aa
		bR = bU
		goto a3
	}
	bV = 0
	goto a5
N:
	ab = l1 + 16
	ac = 8677222
	bW = 10
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bX == bY {
		goto a7
	}
	b0 = bX - bY
a8:
	if b0 == 0 {
		goto j
	}
	goto O
a7:
	ad = 1
	bZ = bW - ad
	if bZ != 0 {
		ab = ab + ad
		ac = ac + ad
		bW = bZ
		goto a6
	}
	b0 = 0
	goto a8
P:
	ae = l1 + 16
	af = 8677128
	b1 = 6
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if b2 == b3 {
		goto ba
	}
	b5 = b2 - b3
bb:
	if b5 == 0 {
		goto j
	}
	goto Q
ba:
	ag = 1
	b4 = b1 - ag
	if b4 != 0 {
		ae = ae + ag
		af = af + ag
		b1 = b4
		goto a9
	}
	b5 = 0
	goto bb
R:
	ah = l1 + 16
	ai = 8673058
	b6 = 10
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if b7 == b8 {
		goto bd
	}
	ca = b7 - b8
be:
	if ca == 0 {
		goto k
	}
	goto S
bd:
	aj = 1
	b9 = b6 - aj
	if b9 != 0 {
		ah = ah + aj
		ai = ai + aj
		b6 = b9
		goto bc
	}
	ca = 0
	goto be
T:
	ak = l1 + 16
	al = 8672799
	cb = 6
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if cc == cd {
		goto bg
	}
	cf = cc - cd
bh:
	if cf == 0 {
		goto k
	}
	goto U
bg:
	am = 1
	ce = cb - am
	if ce != 0 {
		ak = ak + am
		al = al + am
		cb = ce
		goto bf
	}
	cf = 0
	goto bh
V:
	an = l1 + 16
	ao = 8671981
	cg = 10
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if ch == ci {
		goto bj
	}
	ck = ch - ci
bk:
	if ck == 0 {
		goto l
	}
	goto W
bj:
	ap = 1
	cj = cg - ap
	if cj != 0 {
		an = an + ap
		ao = ao + ap
		cg = cj
		goto bi
	}
	ck = 0
	goto bk
X:
	aq = l1 + 16
	ar = 8670437
	cl = 6
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if cm == cn {
		goto bm
	}
	cp = cm - cn
bn:
	if cp == 0 {
		goto l
	}
	goto Y
bm:
	as = 1
	co = cl - as
	if co != 0 {
		aq = aq + as
		ar = ar + as
		cl = co
		goto bl
	}
	cp = 0
	goto bn
Z:
	at = l1 + 16
	au = 8669545
	cq = 10
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cr == cs {
		goto bp
	}
	cu = cr - cs
bq:
	if cu == 0 {
		goto m
	}
	goto aa
bp:
	av = 1
	ct = cq - av
	if ct != 0 {
		at = at + av
		au = au + av
		cq = ct
		goto bo
	}
	cu = 0
	goto bq
ab:
	aw = l1 + 16
	ax = 8669468
	cv = 6
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if cw == cx {
		goto bs
	}
	cz = cw - cx
bt:
	if cz == 0 {
		goto m
	}
	goto ac
bs:
	ay = 1
	cy = cv - ay
	if cy != 0 {
		aw = aw + ay
		ax = ax + ay
		cv = cy
		goto br
	}
	cz = 0
	goto bt
ad:
	az = l1 + 16
	aA = 8668962
	cA = 10
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if cB == cC {
		goto bv
	}
	cE = cB - cC
bw:
	if cE == 0 {
		goto n
	}
	goto ae
bv:
	aB = 1
	cD = cA - aB
	if cD != 0 {
		az = az + aB
		aA = aA + aB
		cA = cD
		goto bu
	}
	cE = 0
	goto bw
af:
	aC = l1 + 16
	aD = 8668893
	cF = 6
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if cG == cH {
		goto by
	}
	cJ = cG - cH
bz:
	if cJ == 0 {
		goto n
	}
	goto ag
by:
	aE = 1
	cI = cF - aE
	if cI != 0 {
		aC = aC + aE
		aD = aD + aE
		cF = cI
		goto bx
	}
	cJ = 0
	goto bz
ah:
	aF = l1 + 16
	aG = 8667570
	cK = 10
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cL == cM {
		goto bB
	}
	cO = cL - cM
bC:
	if cO == 0 {
		goto o
	}
	goto ai
bB:
	aH = 1
	cN = cK - aH
	if cN != 0 {
		aF = aF + aH
		aG = aG + aH
		cK = cN
		goto bA
	}
	cO = 0
	goto bC
aj:
	aI = l1 + 16
	aJ = 8667506
	cP = 6
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if cQ == cR {
		goto bE
	}
	cT = cQ - cR
bF:
	if cT == 0 {
		goto o
	}
	goto ak
bE:
	aK = 1
	cS = cP - aK
	if cS != 0 {
		aI = aI + aK
		aJ = aJ + aK
		cP = cS
		goto bD
	}
	cT = 0
	goto bF
al:
	aL = l1 + 16
	aM = 8666904
	cU = 10
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cV == cW {
		goto bH
	}
	cY = cV - cW
bI:
	if cY == 0 {
		goto aq
	}
	goto am
bH:
	aN = 1
	cX = cU - aN
	if cX != 0 {
		aL = aL + aN
		aM = aM + aN
		cU = cX
		goto bG
	}
	cY = 0
	goto bI
ao:
	aQ = 1
	c3 = c0 - aQ
	if c3 != 0 {
		aO = aO + aQ
		aP = aP + aQ
		c0 = c3
		goto an
	}
	c4 = 0
	goto ap
}
func Fn10415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bk, c, L, e, bl, f, bm, g, o, d, q, r, Z, aa, ab int32
	var ac, s, ad, ae, af, t, N, u, ag, ah, ai, aj, j, v, ak, w int32
	var x, al, am, an, y, ao, ap, z, O, A, aq, ar, as, k, B, at int32
	var C, D, au, av, aw, E, ax, ay, F, P, G, az, aA, aB, l, Q int32
	var aC, aD, aE, bn, h, R, aF, bo, H, bp, aG, aH, aI, bq, aJ, aK int32
	var aL, I, br, S, T, aM, aN, aO, aP, n, U, aQ, bs, aR, bt, aS int32
	var bu, aT, bv, aU, bw, bx, V, aV int32
	var p, aW, J, aX, aY, W, aZ, a0, a1, K, a2, a3, a4, a5, a6, a7 int64
	var by, a8, a9, ba, bz, bA, X, bb, Y, bc, bd, be, bf, bg, bh, bi int64
	var bj int64
	i = 0
	bk = m.G0
	c = bk - 4128
	m.G0 = c
	if l0 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	L = c + 28
	if l3 != 0 {
		goto i
	}
	e = L
j:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto k
	}
	f = L
l:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 != 0 {
		goto m
	}
	g = L
n:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	d = c - ((bl+(bm+o))<<3+15)&-16
	m.G0 = d
	if o == 0 {
		j = i
		goto a
	}
	if o != 1 {
		goto o
	}
	u = i
	ag = i
p:
	ah = *(*int32)(unsafe.Add(a, uint32(g+4+ag<<2)))
	if l0 <= ah {
		j = u
		goto a
	}
	ai = d + u<<3
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	j = u + aj
a:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 0 {
		k = j
		goto b
	}
	ak = 0
	if v != 1 {
		goto q
	}
	A = j
	aq = ak
r:
	ar = *(*int32)(unsafe.Add(a, uint32(f+4+aq<<2)))
	if l0 <= ar {
		k = A
		goto b
	}
	as = d + A<<3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	k = A + 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
		l = k
		goto c
	}
	at = 0
	if B != 1 {
		goto s
	}
	G = k
	az = at
t:
	aA = *(*int32)(unsafe.Add(a, uint32(e+4+az<<2)))
	if l0 <= aA {
		l = G
		goto c
	}
	aB = d + G<<3
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	l = G + 1
c:
	Q = -1
	if l4 == 0 {
		I = Q
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 999999999 < uint32(aC) {
		goto u
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	if p < 0 {
		I = 0
		goto d
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aE = c + 24
	bn = m.G0
	h = bn - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	if p|int64(-9223372036854775807-1) == 0 {
		goto e
	}
	if uint64(p) < 2 {
		goto f
	}
	R = 16
	aF = h + R
	bo = m.G0
	H = bo - R
	m.G0 = H
	bp = m.G0
	aG = bp - R
	m.G0 = aG
	aW = 3087900671
	J = 3671234140
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(J) {
		goto w
	}
	W = J
x:
	aZ = -4 - W*-1266874889709551616
	a0 = 4000000000
	a1 = base.I64_div_u_s(aZ, a0)
	K = a1
	a2 = aZ - a1*a0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(K) {
		goto z
	}
	a5 = K
A:
	a6 = a5 + W<<32
	*(*int64)(unsafe.Add(a, uint32(H))) = a6
	a7 = 9223372036
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a7
	aH = 16
	m.G0 = aG + aH
	*(*int64)(unsafe.Add(a, uint32(aF))) = a6
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = a7
	m.G0 = H + aH
	by = *(*int64)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	a9 = 0
	if a8 == a9 {
		goto B
	}
	aI = base.B2i32(uint64(a8) < uint64(a9))
C:
	if aI != 0 {
		goto e
	}
f:
	ba = 0
	m.StepsLeft = b - 1
	Fn10625(m, h, 1000000000, ba, p, ba)
	a = m.M
	b = m.StepsLeft
	bz = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bA
	m.G0 = h + 48
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = 0
	bb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Y = X - bb&1
	if bq|base.B2i32(Y^bb != X)|base.B2i32(Y < X) != 0 {
		I = 2147483647
		goto d
	}
	aJ = 2147483647
	bc = 2147483647
	bd = *(*int64)(unsafe.Add(a, uint32(c)))
	be = bd + base.I64_extend_i32_u(aC)
	bf = base.I64_div_u_s(be, int64(1000000))
	if uint64(bc) <= uint64(bf) {
		goto D
	}
	bg = bf
E:
	bh = 0
	bi = base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(bd))) + Y
	bj = bh - bi&1
	if bj < bh {
		goto F
	}
	aK = base.I32_wrap_i64(bg)
G:
	if bi^bj != 0 {
		goto H
	}
	aL = aK
I:
	I = aL
d:
	m.StepsLeft = b - 1
	br = Fn10412(m, d, l, I)
	a = m.M
	b = m.StepsLeft
	if br < 0 {
		V = Q
		goto g
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if l != 0 {
		goto J
	}
	aU = 0
K:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	V = aU + (bw + bx)
g:
	aV = V
L:
	m.G0 = c + 4128
	m.StepsLeft = b
	return aV
h:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	aV = -1
	goto L
i:
	e = l3
	goto j
k:
	f = l2
	goto l
m:
	g = l1
	goto n
o:
	q = i
	r = g + 8
	Z = i
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if aa < l0 {
		goto N
	}
	s = q
O:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad < l0 {
		goto P
	}
	t = s
Q:
	N = Z + 2
	if o&-2 != N {
		q = t
		r = r + 8
		Z = N
		goto M
	}
	if o&1 == 0 {
		j = t
		goto a
	}
	u = t
	ag = N
	goto p
N:
	ab = d + q<<3
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	s = q + ac
	goto O
P:
	ae = d + s<<3
	af = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	t = s + af
	goto Q
q:
	w = j
	x = f + 8
	al = ak
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(x-4)))
	if am < l0 {
		goto S
	}
	y = w
T:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if ao < l0 {
		goto U
	}
	z = y
V:
	O = al + 2
	if v&-2 != O {
		w = z
		x = x + 8
		al = O
		goto R
	}
	if v&1 == 0 {
		k = z
		goto b
	}
	A = z
	aq = O
	goto r
S:
	an = d + w<<3
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	y = w + 1
	goto T
U:
	ap = d + y<<3
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	z = y + 1
	goto V
s:
	C = k
	D = e + 8
	au = at
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if av < l0 {
		goto X
	}
	E = C
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if ax < l0 {
		goto Z
	}
	F = E
aa:
	P = au + 2
	if B&-2 != P {
		C = F
		D = D + 8
		au = P
		goto W
	}
	if B&1 == 0 {
		l = F
		goto c
	}
	G = F
	az = P
	goto t
X:
	aw = d + C<<3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	E = C + 1
	goto Y
Z:
	ay = d + E<<3
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	F = E + 1
	goto aa
u:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	V = Q
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	goto f
w:
	aX = J - 1
	aY = aW + 4000000000
	if uint64(aY) < 4294967296 {
		aW = aY
		J = aX
		goto v
	}
	W = aX
	goto x
z:
	a3 = K - 1
	a4 = a2 + 4000000000
	if uint64(a4) < 4294967296 {
		K = a3
		a2 = a4
		goto y
	}
	a5 = a3
	goto A
B:
	aI = base.B2i32(uint64(by) < uint64(p))
	goto C
D:
	bg = bc
	goto E
F:
	aK = aJ
	goto G
H:
	aL = aJ
	goto I
J:
	T = c + 32
	if l3 != 0 {
		goto ab
	}
	aM = T
ac:
	if l2 != 0 {
		goto ad
	}
	aN = T
ae:
	if l1 != 0 {
		goto af
	}
	aO = T
ag:
	aP = l
	n = d
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(n+6))))
	if U&1 != 0 {
		goto ai
	}
aj:
	if U&2 != 0 {
		goto ak
	}
al:
	if U&512 != 0 {
		goto am
	}
an:
	aT = aP - 1
	if aT != 0 {
		aP = aT
		n = n + 8
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = bv
	goto K
ab:
	aM = l3 + 4
	goto ac
ad:
	aN = l2 + 4
	goto ae
af:
	aO = l1 + 4
	goto ag
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aO+aQ<<2))) = bs
	goto aj
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aN+aR<<2))) = bt
	goto al
am:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aM+aS<<2))) = bu
	goto an
}
