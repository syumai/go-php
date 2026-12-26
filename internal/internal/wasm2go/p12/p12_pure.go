package p12

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p6"
	"math"
	"unsafe"
)

func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ba, b, w, g, O, V, ak, bb, al, W, X, h, bc, am, an int32
	var ao, ap, aq, bd, Y, i, P, be, ar, bf, as, bg, bh, bi, x, bj int32
	var bk, at, bl, l, Z, o, au, av, bm, bn, aw, Q, R, ax, ay, p int32
	var aa, y, az, aA, bo, j, ab, aB, aC, q, z, bp, r, aD, bq, br int32
	var bs, bt, A, bu, bv, aE, bw, S, B, k, bx, by, bz, aF, aG, aH int32
	var aI, e, s, ac, n, T, bA, aJ, aK, bB, bC, t, aL, bD, bE, bF int32
	var bG, C, bH, bI, aM, bJ, aN, aO, bK, bL, ad, bM, bN, bO, ae, bP int32
	var bQ, bR, aP, bS, aQ, bT, af, bU, bV, bW, bX, D, bY, bZ, aR, b0 int32
	var E, b1, b2, aS, b3, aT, F, b4, b5, aU, b6, u, aV, U, G, v int32
	var aW, b7, b8, aX, b9, aY, ca, aZ, cb, cc, H, cd, ce, a0, cf, I int32
	var cg, ch, a1, ci, a2, J, cj, ck, a3, cl, cm, cn, ag, co, cp, cq int32
	var ah, cr, cs, ct, a4, cu, a5, cv, ai, cw, cx, cy, cz, K, cA, cB int32
	var a6, cC, L, cD, cE, a7, cF, a8, N, cG, cH, a9, cI, d int32
	var aj int64
	f = 0
	ba = m.G0
	b = ba - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	g = l0 + 16
	O = f
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = l0 + O
	ak = V + 16
	if uint32(w+g) <= uint32(ak) {
		goto k
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = bb - 9
	if base.B2i32(23 < uint32(al))|base.B2i32(int32(1)<<(uint(al)%32)&8388639 == 0) != 0 {
		goto k
	}
	O = O + 1
	goto D
E:
	W = V + 16
	X = w - O
	h = l0 + w + 15
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h+1) <= uint32(W) {
		goto l
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	am = bc - 9
	if base.B2i32(23 < uint32(am))|base.B2i32(int32(1)<<(uint(am)%32)&8388639 == 0) != 0 {
		goto l
	}
	an = 1
	X = X - an
	h = h - an
	goto F
k:
	goto E
G:
	if X == 0 {
		goto m
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch ao - 43 {
	case 0:
		ap = f
		goto n
	default:
		Y = ao
		i = W
		P = f
	case 2:
		goto H
	}
I:
	if 10 <= uint32(base.I32_extend8_s(Y)-48) {
		goto J
	}
	l = h + 1
	if Y&255 != 48 {
		goto o
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if uint32(Z-48) < 10 {
		goto o
	}
	if l == i+1 {
		goto m
	}
	o = Z & 255
	switch o - 71 {
	case 0, 4, 6:
		S = f
		B = i
		goto c
	case 1, 2, 3, 5, 7:
		goto p
	case 8:
		goto q
	default:
	}
	switch o - 103 {
	case 0, 4, 6:
		S = f
		B = i
		goto c
	case 1, 2, 3, 5, 7:
		goto p
	case 8:
		goto q
	default:
	}
	if o == 66 {
		goto r
	}
	au = 16
	if o == 88 {
		Q = au
		R = 0
		goto d
	}
	if o == 98 {
		goto r
	}
	if o == 120 {
		Q = au
		R = 0
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	av = 0
	m.StepsLeft = c - 1
	bm = Fn4528(m, av, 8390346, b - -64)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	d = av
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
l:
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = f
	goto b
n:
	aq = V + 17
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	Y = bd
	i = aq
	P = ap
	goto I
H:
	ap = 1
	goto n
J:
	m.StepsLeft = c - 1
	Fn4635(m, b+128, g, w)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+bf)+16)) = uint8(as)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg + 16
	m.StepsLeft = c - 1
	bh = Fn4528(m, as, 8390250, b+96)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bh
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		d = f
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if bj&64 != 0 {
		d = f
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	at = bk - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		d = f
		goto b
	}
	m.StepsLeft = c - 1
	Fn4610(m, x)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	m.StepsLeft = c - 1
	k = Fn6127(m, B, b+140, S)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	if by == 68 {
		goto s
	}
	if l1 != 0 {
		goto K
	}
	aH = 0
	if base.B2i32(k == -2147483648)&P != 0 {
		goto L
	}
	if k < 0 {
		goto s
	}
	if P != 0 {
		goto M
	}
	aI = k
N:
	e = aI
	s = aH
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B != ac {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn4635(m, b+128, g, bB)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	t = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*uint8)(unsafe.Add(a, uint32(aL+bD)+16)) = uint8(t)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b))) = bE + 16
	m.StepsLeft = c - 1
	bF = Fn4528(m, t, 8390250, b)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		d = t
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bH&64 != 0 {
		d = t
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	aM = bI - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		d = t
		goto b
	}
	m.StepsLeft = c - 1
	Fn4610(m, C)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d = t
	goto b
o:
	S = f
	B = i
	goto c
d:
	ax = 2
	ay = i + ax
	if l == ay {
		goto h
	}
	p = ax
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = p + i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(l) <= uint32(aa) {
		goto Q
	}
	az = y - 9
	if base.B2i32(23 < uint32(az))|base.B2i32(int32(1)<<(uint(az)%32)&8388639 == 0) != 0 {
		goto R
	}
	p = p + 1
	goto P
r:
	aw = 2
	Q = aw
	R = aw
	goto d
q:
	Q = 8
	R = 2
	goto d
h:
	m.StepsLeft = c - 1
	Fn4635(m, b+128, g, w)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	r = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+bq)+16)) = uint8(r)
	br = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 16
	m.StepsLeft = c - 1
	bs = Fn4528(m, r, 8390150, b+80)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		d = r
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bu&64 != 0 {
		d = r
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	aE = bv - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		d = r
		goto b
	}
	m.StepsLeft = c - 1
	Fn4610(m, A)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	d = r
	goto b
i:
	if ab != 48 {
		z = j
		goto f
	}
	aB = j + i
	if l == aB+1 {
		z = j
		goto f
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(aB)+1)))
	if uint32(aC-48) < 10 {
		z = j
		goto f
	}
	q = aC & 255
	if q != 66 {
		goto S
	}
T:
	z = j + R
f:
	if z == 2 {
		S = Q
		B = ay
		goto c
	}
	goto h
t:
	aA = 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aA))))
	j = p + aA
	ab = bo
	goto i
R:
	switch y - 43 {
	case 0, 2:
		goto t
	default:
		j = p
		ab = y
		goto i
	}
U:
	switch y - 43 {
	case 0, 2:
		goto t
	default:
		j = p
		ab = y
		goto i
	}
Q:
	goto U
S:
	if base.B2i32(q == 79)|base.B2i32(q == 88)|(base.B2i32(q == 120)|base.B2i32(q == 111)) != 0 {
		goto h
	}
	if q != 98 {
		z = j
		goto f
	}
	goto T
s:
	e = k
	s = 1
	goto e
K:
	if P == 0 {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aF = base.B2i32(k != 1) | base.B2i32(l != bz)
	if aF != 0 {
		goto W
	}
	aG = -1
X:
	e = aG
	s = aF
	goto e
V:
	e = k
	s = 0
	goto e
W:
	aG = k
	goto X
L:
	e = -2147483648
	s = aH
	goto e
M:
	aI = 0 - k
	goto N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != l {
		goto Y
	}
	v = e
	aW = s
Z:
	if aW == 0 {
		goto aa
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn4635(m, b+128, g, b7)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+b9)+16)) = uint8(aY)
	ca = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca + aZ
	m.StepsLeft = c - 1
	cb = Fn4528(m, aY, 8389883, b+aZ)
	a = m.M
	c = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cb
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I != 0 {
		goto ad
	}
ae:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == a2 {
		d = v
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if cj&64 != 0 {
		d = v
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	a3 = ck - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		d = v
		goto b
	}
	m.StepsLeft = c - 1
	Fn4610(m, J)
	a = m.M
	c = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = v
	goto b
O:
	n = ac
	T = ac - l0 - 16
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l) <= uint32(n) {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aJ = bA - 9
	if base.B2i32(23 < uint32(aJ))|base.B2i32(int32(1)<<(uint(aJ)%32)&8388639 == 0) != 0 {
		goto u
	}
	aK = 1
	n = n + aK
	T = T + aK
	goto af
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = v
	goto b
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn4635(m, b+128, g, cm)
	a = m.M
	c = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ag != 0 {
		goto ah
	}
ai:
	m.StepsLeft = c - 1
	Fn4635(m, b+120, g, T)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah != 0 {
		goto aj
	}
ak:
	m.StepsLeft = c - 1
	Fn4635(m, b+112, h, 1)
	a = m.M
	c = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+cu)+16)) = uint8(a5)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv + ai
	cw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw + ai
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx + ai
	m.StepsLeft = c - 1
	cy = Fn4528(m, a5, 8389979, b+48)
	a = m.M
	c = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cy
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L != 0 {
		goto an
	}
ao:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N == a8 {
		d = G
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if cG&64 != 0 {
		d = G
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	a9 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		d = G
		goto b
	}
	m.StepsLeft = c - 1
	Fn4610(m, N)
	a = m.M
	c = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	d = G
	goto b
Y:
	aN = 1073741824
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aO - 71 {
	case 0:
		u = aN
		goto g
	case 1, 2, 3, 5:
		goto ap
	case 4:
		goto v
	case 6:
		goto w
	default:
	}
	switch aO - 103 {
	case 0:
		u = aN
		goto g
	default:
	case 4:
		goto v
	case 6:
		goto w
	}
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn4635(m, b+128, g, bK)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad != 0 {
		goto aq
	}
ar:
	m.StepsLeft = c - 1
	Fn4635(m, b+120, g, T)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae != 0 {
		goto as
	}
at:
	m.StepsLeft = c - 1
	Fn4635(m, b+112, h, 1)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+bS)+16)) = uint8(aQ)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	af = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bT + af
	bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU + af
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV + af
	m.StepsLeft = c - 1
	bW = Fn4528(m, aQ, 8390053, b+32)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E != 0 {
		goto aw
	}
ax:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == aT {
		d = e
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if b4&64 != 0 {
		d = e
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		d = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn4610(m, F)
	a = m.M
	c = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d = e
	goto b
g:
	if s != 0 {
		U = 1
		goto j
	}
	if l1 == 0 {
		goto ay
	}
	U = base.B2i32(uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(u))%32))) < uint32(e))
j:
	G = u * e
	if n != h {
		goto ag
	}
	v = G
	aW = U
	goto Z
w:
	u = 1048576
	goto g
v:
	u = 1024
	goto g
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+bM)+16)) = uint8(bN)
	goto ar
as:
	bP = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+bP)+16)) = uint8(bQ)
	goto at
au:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if bY&64 != 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	aR = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn4610(m, D)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto av
aw:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if b1&64 != 0 {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	aS = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn4610(m, E)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ax
ay:
	aV = base.I32_ctz(u)
	if 0 < e {
		U = base.B2i32(uint32(int32(base.Ui32(int32(2147483647))>>(uint(aV)%32))) < uint32(e))
		goto j
	}
	U = base.B2i32(e < 0-int32(base.Ui32(int32(-2147483648))>>(uint(aV)%32)))
	goto j
ab:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if cd&64 != 0 {
		goto z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = ce - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn4610(m, H)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto ac
ad:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if cg&64 != 0 {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	a1 = ch - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn4610(m, I)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ae
ah:
	co = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+co)+16)) = uint8(cp)
	goto ai
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+cr)+16)) = uint8(cs)
	goto ak
al:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cA&64 != 0 {
		goto B
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = cB - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn4610(m, K)
	a = m.M
	c = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto am
an:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if cD&64 != 0 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4610(m, L)
	a = m.M
	c = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ao
}
func Fn284(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, P, c, l, v, w, n, Q, R, x, S, y, T, g, h, o int32
	var p, i, d, j, k, e, f, U, V, z, W, X, A, q, B, C int32
	var D, E, F, Y, r, Z, G, aa, H, ab, ac, ad, I, J, K, L int32
	var s, t, ae, N, O int32
	_ = ac
	u = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == u {
		goto d
	}
	E = v
e:
	F = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l1+l<<(uint(F)%32))))
	if Y != F {
		goto f
	}
	J = E
g:
	K = 4
	L = J
	s = l<<2 - K
	t = l1 + K
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	N = 4
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O != 0 {
		L = O
		s = s - N
		t = t + N
		goto h
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if n&1 != 0 {
		goto i
	}
	x = n
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == 1 {
		goto k
	}
	y = 11164416
l:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	g = 2
	h = x + T<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	o = h + l<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	p = 11164220
	i = o
	d = h
	j = u
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	if k == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != 0 {
		goto n
	}
	q = d
	B = j
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		p = k
		d = q
		j = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	p = k
	i = i + 4
	d = q
	j = 1
	goto c
i:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+n)))
	x = R
	goto j
k:
	y = 11164420
	goto l
p:
	if j == 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 3 {
		goto a
	}
	E = D
	goto e
m:
	e = o
	f = i - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(e) {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	z = 4
	e = e + z
	f = f - z
	goto s
b:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	q = d + 4
	B = 1
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	goto r
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z == 1 {
		goto t
	}
	G = r + 56
u:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 4
	ab = *(*int32)(unsafe.Add(a, uint32(r)+44))
	ac = 11252772
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0+aa<<(uint(H)%32)+ab<<(uint(H)%32)+32))) = ad
	*(*int32)(unsafe.Add(a, _consts[3])) = l0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 2 {
		goto a
	}
	J = I
	goto g
t:
	G = l0 + 28
	goto u
}
func Fn1021(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bp, c, at, bq, S, br, au, bs, bt, T, av, bu, bv, bw, z int32
	var bx, aw, by, bz, ax, ay, A, bA, bB, bC, az, U, w, bD, V, aA int32
	var aB, aC, bE, W, d, B, bF, e, bG, bH, f, bI, bJ, aD, aE, aF int32
	var aG, aH, bK, C, D, bL, aI, aJ, bM, aK, bN, X, Y, aL, aM, bO int32
	var aN, aO, bP, bQ, i, bR, aP, E, F, aQ, bS, bT, p, bU, bV, q int32
	var aR, bW, aS, bX, bY, j, bZ, aT, G, Z, aU, aa, b0, aV, aW, H int32
	var b1, b2, aX, b3, aY, b4, b5, k, b6, aZ, I, ab, a0, ac, b7, a1 int32
	var a2, J, b8, b9, a3, ca, cb, cc, cd, ad, ce, cf, a4, cg, a5, a6 int32
	var ch, ci, l, cj, a7, K, L, a8, ae, ck, cl, a9, cm, cn, co, r int32
	var s, ba, x, bb, cp, cq, n, cr, bc, bd, N, af, O, cs, ag, ct int32
	var cu, be, y, bf, cv, cw, o, cx, bg, bh, P, ah, Q, cy, ai, cz int32
	var cA, bi, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bj, bk, aj, ak int32
	var al, am, cL int32
	var t, g, bl, an, bm, ao, h, u, v, bn, ap, cM, cN, aq, cO, cP float64
	var bo, ar, cQ, cR, as, cS, cT, cU float64
	_, _, _ = cc, cn, cD
	R = 0
	bp = m.G0
	c = bp - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = R
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at&-2 != 2 {
		goto n
	}
	S = l0 + 48
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((br-4)&255) <= 2 {
		goto o
	}
	au = 1
	m.StepsLeft = b - 1
	bs = Fn2827(m, S, c+252, au)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		bj = S
		bk = au
		goto f
	}
p:
	T = l0 - -64
	av = 2
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32((bu-4)&255) <= uint32(av) {
		goto q
	}
	m.StepsLeft = b - 1
	bv = Fn2827(m, T, c+248, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		bj = T
		bk = av
		goto f
	}
r:
	if at == 2 {
		goto g
	}
	z = l0 + 80
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bx&254 == 4 {
		goto s
	}
	aw = 3
	m.StepsLeft = b - 1
	by = Fn2826(m, z, c+244, aw)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto g
	}
	aj = z
	ak = 22
	al = aw
	am = 9
h:
	m.StepsLeft = b - 1
	Fn2807(m, am, al, 0, ak, aj)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq == 0 {
		aj = R
		ak = 0
		al = R
		am = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	aj = bj
	ak = 24
	al = bk
	am = 9
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = S
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = T
	goto r
i:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	e = Fn1022(m, bF, 1, c+212, c+216)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	f = Fn1022(m, bH, 2, c+196, c+200)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	bJ = base.B2i32(uint32(e) <= 5)
	if bJ&base.B2i32(uint32(f) < 6) != 0 {
		X = e
		Y = f
		goto j
	}
	if base.B2i32(5 < uint32(f))&base.B2i32(6 <= uint32(e)) == 0 {
		goto t
	}
	if W == 0 {
		goto u
	}
	aI = 6
	if base.B2i32(e != aI)&base.B2i32(f != aI) == 0 {
		goto v
	}
w:
	aK = 4
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	if bN != 0 {
		goto b
	}
	X = aK
	Y = aK
j:
	aL = 5
	if W|(base.B2i32(Y == aL)|base.B2i32(X == aL)) != 1 {
		goto x
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+216))
	v = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_gt(u, v) == 0 {
		goto y
	}
	bn = base.F64_sub(u, v)
	if base.F64_lt(bn, h) != 0 {
		goto c
	}
	ap = base.F64_add(base.F64_div(bn, h), float64(1))
	if base.F64_ge(ap, float64(3.3554432e+07)) != 0 {
		goto z
	}
	aM = 0
	m.StepsLeft = b - 1
	cM = Fn850(m, ap, aM, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aN = base.I32_trunc_sat_f64_u(cM)
	m.StepsLeft = b - 1
	aO = Fn4431(m, aN)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	m.StepsLeft = b - 1
	Fn4434(m, aO)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cN = *(*float64)(unsafe.Add(a, uint32(c)+216))
	E = bR + aP<<4
	F = aM
	aq = cN
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aN) <= uint32(F) {
		goto k
	}
	cO = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_ge(aq, cO) == 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(E))) = aq
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 5
	cP = *(*float64)(unsafe.Add(a, uint32(c)+216))
	aQ = F + 1
	E = E + 16
	F = aQ
	aq = base.F64_sub(cP, base.F64_mul(h, base.F64_convert_i32_u(aQ)))
	goto A
l:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bA == 5 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(A)))
	if w < 0 {
		goto C
	}
	V = w
D:
	aA = V
	aB = int32(uint32(w) >> 31)
	ao = base.F64_convert_i32_u(V)
	aC = 0
E:
	if base.F64_ne(ao, float64(0)) != 0 {
		W = aC
		d = aA
		B = aB
		h = ao
		goto i
	}
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8555997, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
g:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if ax != 0 {
		A = ax
		goto l
	}
	ay = 0
	W = ay
	d = 1
	B = ay
	h = float64(1)
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = z
	A = z
	goto l
B:
	t = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto F
	}
	if base.F64_ne(t, t) != 0 {
		goto G
	}
	az = base.F64_lt(t, float64(0))
	if az != 0 {
		goto H
	}
	g = t
I:
	if base.F64_gt(g, float64(2.147483647e+09))|base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto J
	}
	U = base.I32_trunc_sat_f64_s(g)
K:
	aA = U
	aB = az
	ao = g
	aC = base.F64_ne(base.F64_convert_i32_s(U), g)
	goto E
F:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8508758, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8508720, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
H:
	g = base.F64_neg(t)
	goto I
J:
	bl = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bl)), g)
	if base.F64_lt(an, float64(0)) != 0 {
		goto L
	}
	bm = an
M:
	U = base.I32_trunc_sat_f64_u(bm)
	goto K
L:
	bm = base.F64_add(base.F64_ceil(an), bl)
	goto M
C:
	if w != -2147483648 {
		V = 0 - w
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = -2147483648
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8513341, c+192)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(c+176))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+168))) = base.I64_extend_i32_u(y)
	*(*int32)(unsafe.Add(a, uint32(c+160))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = base.I64_extend_i32_u(y - 33554431)
	m.StepsLeft = b - 1
	Fn4555(m, 8556397, c+144)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(c+128))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+120))) = base.I64_extend_i32_u(x)
	*(*int32)(unsafe.Add(a, uint32(c+112))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_u(x - 33554431)
	m.StepsLeft = b - 1
	Fn4555(m, 8556397, c+96)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(c+80))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+72))) = h
	*(*float64)(unsafe.Add(a, uint32(c - -64))) = v
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(ar, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4555(m, 8476246, c+48)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+24))) = h
	*(*float64)(unsafe.Add(a, uint32(c+16))) = u
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(ap, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4555(m, 8476246, c)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8561028, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8424817, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
x:
	r = *(*int32)(unsafe.Add(a, uint32(c)+212))
	s = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if s < r {
		goto Q
	}
	if r < s {
		goto R
	}
	m.StepsLeft = b - 1
	bi = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4
	cC = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cC
	m.StepsLeft = b - 1
	cD = Fn4466(m, bi, c+224)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
y:
	if base.F64_lt(u, v) != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	a9 = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 5
	cU = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(c)+224)) = cU
	m.StepsLeft = b - 1
	cn = Fn4466(m, a9, c+224)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	ad = F + aP
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ad
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	cf = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ad + (cf - ce)
	goto b
u:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+248))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	if uint32(q) < uint32(p) {
		goto T
	}
	if uint32(p) < uint32(q) {
		goto U
	}
	m.StepsLeft = b - 1
	a3 = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 6
	cb = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cb
	m.StepsLeft = b - 1
	cc = Fn4466(m, a3, c+224)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
t:
	if uint32(e) <= 5 {
		goto V
	}
	if 5 < uint32(f) {
		C = e
		D = f
		goto e
	}
	aE = 4
	if e == 7 {
		C = aE
		D = f
		goto e
	}
	aF = aE
	aG = f
	aH = 8555608
W:
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, aH, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	C = aF
	D = aG
e:
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	if bL == 0 {
		X = C
		Y = D
		goto j
	}
	goto b
V:
	aD = 4
	if f == 7 {
		C = e
		D = aD
		goto e
	}
	aF = e
	aG = aD
	aH = 8555741
	goto W
v:
	aJ = 0
	m.StepsLeft = b - 1
	Fn5906(m, aJ, 2, 8555506, aJ)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto w
T:
	aR = p - q
	if aR < d {
		goto c
	}
	bW = base.I32_div_s(aR, d)
	m.StepsLeft = b - 1
	aS = Fn4431(m, bW+1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	m.StepsLeft = b - 1
	Fn4434(m, aS)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	G = bZ + aT<<4
	Z = aT
	aU = p
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = aU & 255
	if uint32(q) <= uint32(aa) {
		goto Y
	}
	H = Z
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = b2 + (H - b1)
	goto b
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	aV = Z + 1
	aW = aa - d
	if 0 <= aW {
		G = G + 16
		Z = aV
		aU = aW
		goto X
	}
	H = aV
	goto Z
U:
	if B != 0 {
		goto d
	}
	aX = q - p
	if aX < d {
		goto c
	}
	b3 = base.I32_div_s(aX, d)
	m.StepsLeft = b - 1
	aY = Fn4431(m, b3+1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	m.StepsLeft = b - 1
	Fn4434(m, aY)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = b6 + aZ<<4
	ab = aZ
	a0 = p
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = a0 & 255
	if uint32(ac) <= uint32(q) {
		goto ab
	}
	J = ab
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = J
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = b9 + (J - b8)
	goto b
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	a1 = ab + 1
	a2 = d + ac
	if a2 < 256 {
		I = I + 16
		ab = a1
		a0 = a2
		goto aa
	}
	J = a1
	goto ac
S:
	if B != 0 {
		goto d
	}
	bo = base.F64_sub(v, u)
	if base.F64_lt(bo, h) != 0 {
		goto c
	}
	ar = base.F64_add(base.F64_div(bo, h), float64(1))
	if base.F64_ge(ar, float64(3.3554432e+07)) != 0 {
		goto P
	}
	a4 = 0
	m.StepsLeft = b - 1
	cQ = Fn850(m, ar, a4, 1)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a5 = base.I32_trunc_sat_f64_u(cQ)
	m.StepsLeft = b - 1
	a6 = Fn4431(m, a5)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	m.StepsLeft = b - 1
	Fn4434(m, a6)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cR = *(*float64)(unsafe.Add(a, uint32(c)+216))
	K = cj + a7<<4
	L = a4
	as = cR
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(L) {
		goto m
	}
	cS = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_le(as, cS) == 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(K))) = as
	*(*int32)(unsafe.Add(a, uint32(K+8))) = 5
	a8 = L + 1
	cT = *(*float64)(unsafe.Add(a, uint32(c)+216))
	K = K + 16
	L = a8
	as = base.F64_add(base.F64_mul(h, base.F64_convert_i32_u(a8)), cT)
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	ae = L + a7
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ae
	ck = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ae
	cl = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ae + (cl - ck)
	goto b
m:
	goto ae
Q:
	ba = r - s
	if uint32(ba) < uint32(d) {
		goto c
	}
	x = base.I32_div_u_s(ba, d)
	if 33554430 < uint32(x) {
		goto O
	}
	m.StepsLeft = b - 1
	bb = Fn4431(m, x+1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	m.StepsLeft = b - 1
	Fn4434(m, bb)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bd = 0
	N = cr + bc<<4
	af = bd
	O = bd
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(O) <= uint32(x)) {
		*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
		ag = O + bc
		*(*int32)(unsafe.Add(a, uint32(n)+36)) = ag
		ct = *(*int32)(unsafe.Add(a, uint32(n)+20))
		*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
		cu = *(*int32)(unsafe.Add(a, uint32(n)+24))
		*(*int32)(unsafe.Add(a, uint32(n)+24)) = ag + (cu - ct)
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = af + cs
	N = N + 16
	af = af - d
	O = O + 1
	goto af
R:
	if B != 0 {
		goto d
	}
	be = s - r
	if uint32(be) < uint32(d) {
		goto c
	}
	y = base.I32_div_u_s(be, d)
	if 33554430 < uint32(y) {
		goto N
	}
	m.StepsLeft = b - 1
	bf = Fn4431(m, y+1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bf
	m.StepsLeft = b - 1
	Fn4434(m, bf)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bh = 0
	P = cx + bg<<4
	ah = bh
	Q = bh
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(Q) <= uint32(y)) {
		*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
		ai = Q + bg
		*(*int32)(unsafe.Add(a, uint32(o)+36)) = ai
		cz = *(*int32)(unsafe.Add(a, uint32(o)+20))
		*(*int32)(unsafe.Add(a, uint32(o)+20)) = ai
		cA = *(*int32)(unsafe.Add(a, uint32(o)+24))
		*(*int32)(unsafe.Add(a, uint32(o)+24)) = ai + (cA - cz)
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + cy
	P = P + 16
	ah = d + ah
	Q = Q + 1
	goto ag
}
func Fn1106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, be, c, K, az, bf, aA, L, bg, N, bh, bi, O, aB, aC, bj int32
	var bk, bl, P, Q, R, S, T, bm, i, aD, j, bn, aE, aF, bo, aG int32
	var U, bp, bq, br, bs, aH, w, bt, g, bu, aI, bv, aJ, bw, bx, by int32
	var d, bz, bA, V, aK, aL, W, bB, bC, x, y, z, X, A, bD, bE int32
	var bF, bG, bH, aM, aN, bI, bJ, bK, aO, aP, aQ, Y, bL, bM, e, bN int32
	var bO, bP, bQ, n, Z, bR, f, bS, bT, bU, bV, aR, aS, bW, s, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, aT, b5, aU, b6, b7, b8, b9, ca, cb int32
	var cc, aV, aW, o, B, cd, k, C, p, ce, aX, aY, cf, aZ, aa, cg int32
	var ch, ci, cj, a0, D, ck, cl, a1, a2, cm, cn, co, ab, cp, cq, t int32
	var ac, q, E, a3, ad, cr, F, ae, cs, af, a4, ct, ag, cu, a5, cv int32
	var G, ah, cw, ai, a6, cx, aj, cy, a7, cz, cA, cB, cC, cD, cE, cF int32
	var h, cG, ak, u, al, r, v, H, a8, am, cH, I, an, cI, ao, a9 int32
	var cJ, ap, cK, aq, ba, cL, J, ar, cM, as, bb, cN, at, cO, au, bc int32
	var cP, cQ, cR, bd, cS, cT, cU, av, aw, cV, cW, ax, ay, cX, cY, cZ int32
	var c0, c1, c2 int32
	var c3, c4 int64
	_, _, _, _, _, _, _ = bE, bT, cb, cB, cE, cQ, cZ
	l = 0
	be = m.G0
	c = be - 128
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	az = 1
	if uint32(K) <= uint32(az) {
		goto n
	}
	L = l0 + 48
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bg == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	bh = Fn2832(m, L, c - -64, c+44, 0, c+112)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if O != 0 {
		goto p
	}
	aB = 13
q:
	if O != 0 {
		goto r
	}
	aC = 9
s:
	P = aB
	Q = 1
	R = O
	S = aC
	T = L
i:
	m.StepsLeft = b - 1
	Fn2807(m, S, Q, R, P, T)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
t:
	i = l0 - -64
	aD = 1
	j = K - aD
	if j == aD {
		goto u
	}
	aW = 0
	if aW < j {
		goto v
	}
	o = aW
w:
	m.StepsLeft = b - 1
	B = Fn4618(m, j, 4)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	k = i
	C = 0
	p = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != o {
		goto y
	}
	m.StepsLeft = b - 1
	cm = Fn4431(m, p)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cm
	co = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if co == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	h = Fn4613(m, j, 16, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ak = l
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak != p {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4610(m, B)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn2806(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		aA = 0
		P = aA
		Q = aA
		R = l
		S = az
		T = l
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2833(m, c+44)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	P = 0
	Q = K
	R = bl
	S = 11
	T = L
	goto i
o:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	goto h
p:
	aB = 0
	goto q
r:
	aC = 12
	goto s
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bn != 7 {
		goto C
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bu != 0 {
		goto D
	}
E:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if aJ&65280 == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
	goto b
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aE == 10 {
		goto F
	}
	aG = i
	U = aE
G:
	switch U {
	case 0:
		aH = 8464064
		goto k
	default:
	case 2:
		goto H
	case 3:
		goto I
	case 8:
		goto J
	}
	m.StepsLeft = b - 1
	bs = Fn2802(m, U)
	a = m.M
	b = m.StepsLeft
	w = bs
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn2809(m, 2, 8457245, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
F:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	aG = aF + 8
	U = bo
	goto G
k:
	w = aH
	goto d
I:
	aH = 8477836
	goto k
H:
	w = 8481809
	goto d
J:
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	w = br + 16
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 112
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bx&4 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	e = Fn4431(m, aI)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn4435(m, e)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = bQ
	Z = bP * 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if bR == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(n+20)))
	bS = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	m.StepsLeft = b - 1
	bT = Fn4109(m, c - -64, c+44)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bV != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4478(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
D:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aI != 0 {
		goto K
	}
	goto E
L:
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	d = Fn4431(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn4434(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aL = 4
	W = V + aK
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = bC
	y = bB + V<<(uint(aL)%32)
	z = 0 - V
	X = aK << (uint(aL) % 32)
	A = l
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = W
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
		bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
		bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = W + bM - (bL + A)
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if bD != 0 {
		goto P
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aO
	aP = A + 1
	aQ = aO
Q:
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(y))) = c3
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aQ
	Y = 16
	x = x + Y
	y = y + Y
	z = z - 1
	X = X - Y
	A = aP
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = x
	m.StepsLeft = b - 1
	bE = Fn4109(m, c - -64, c+44)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bG != 0 {
		goto R
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aM
	aN = aM - z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aN
	bI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bJ - bI - z
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
R:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aP = A
	aQ = bH
	goto Q
e:
	aV = 24
	n = n + aV
	Z = Z - aV
	goto M
S:
	m.StepsLeft = b - 1
	cb = Fn4464(m, e, bS, c+112)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto e
N:
	if f == 0 {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aR + 1
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	aS = aR * 24
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = aS + bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(s))) = c4
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bY&64 != 0 {
		goto T
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ & -17
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b0&64 == 0 {
		goto U
	}
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b2 == 0 {
		b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
		m.StepsLeft = b - 1
		b4 = Fn4510(m, f+16, b3)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = b4
	}
T:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = f
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aT
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = (aT | b5) << 2
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU+b6)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b8+aU))) = aS
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b9 + 1
	goto e
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
	goto V
v:
	o = j
	goto w
y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if ce != 7 {
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	if uint32(p) < uint32(a1) {
		goto X
	}
	a2 = p
Y:
	k = k + 16
	C = C + 1
	p = a2
	goto x
W:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aX == 10 {
		goto Z
	}
	aZ = k
	aa = aX
aa:
	switch aa {
	case 0:
		a0 = 8464064
		goto l
	default:
	case 2:
		goto ab
	case 3:
		goto ac
	case 8:
		goto ad
	}
	m.StepsLeft = b - 1
	cj = Fn2802(m, aa)
	a = m.M
	b = m.StepsLeft
	D = cj
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	m.StepsLeft = b - 1
	Fn2809(m, C+2, 8457245, c+16)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto j
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	aZ = aY + 8
	aa = cf
	goto aa
l:
	D = a0
	goto f
ac:
	a0 = 8477836
	goto l
ab:
	D = 8481809
	goto f
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	D = ci + 16
	goto f
X:
	a2 = a1
	goto Y
z:
	ab = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == p {
		goto j
	}
	m.StepsLeft = b - 1
	cp = Fn4431(m, j)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cp
	t = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != o {
		goto ag
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cB = Fn4466(m, cA, c+112)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ab = ab + 1
	goto ae
g:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	cE = Fn4466(m, cD, c+24)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	t = t + 1
	goto af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	goto g
ag:
	ac = B + t<<2
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = *(*int32)(unsafe.Add(a, uint32(i+t<<4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if uint32(a3) < uint32(q) {
		goto ah
	}
	ad = a3
ai:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cr&4 != 0 {
		goto aj
	}
	G = q
	ah = q * 24
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == ad {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ai = cw + ah
	a6 = ai + 8
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cx != 0 {
		goto al
	}
	G = G + 1
	ah = ah + 24
	goto ak
ah:
	ad = q
	goto ai
aj:
	F = q
	ae = q << 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ad {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)+16))
	af = cs + ae
	a4 = af + 8
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if ct == 0 {
		F = F + 1
		ae = ae + 16
		goto am
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	cu = *(*int32)(unsafe.Add(a, uint32(af+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	if a5&65280 != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(ac))) = F + 1
	goto g
an:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv + 1
	goto ao
al:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	cy = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	if a7&65280 != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(ac))) = G + 1
	goto g
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz + 1
	goto aq
B:
	u = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != o {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 112
	m.StepsLeft = b - 1
	cQ = Fn4109(m, c - -64, c+44)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bd == 0 {
		goto at
	}
	ax = o
	ay = h
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != 0 {
		goto av
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cZ = Fn4466(m, cY, c+112)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
aw:
	if bd != 0 {
		ak = ak + 1
		goto A
	}
	goto b
c:
	u = u + 1
	goto ar
as:
	al = B + u<<2
	r = *(*int32)(unsafe.Add(a, uint32(al)))
	v = u << 4
	H = *(*int32)(unsafe.Add(a, uint32(i+v)))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(a8) < uint32(r) {
		goto ax
	}
	am = a8
ay:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cH&4 != 0 {
		goto az
	}
	J = r
	ar = r * 24
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == am {
		goto aB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(H)+16))
	as = cM + ar
	bb = as + 8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cN != 0 {
		goto aC
	}
	J = J + 1
	ar = ar + 24
	goto aA
ax:
	am = r
	goto ay
az:
	I = r
	an = r << 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == am {
		goto aE
	}
	cI = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ao = cI + an
	a9 = ao + 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cJ != 0 {
		goto aF
	}
	I = I + 1
	an = an + 16
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(h+v)+8)) = 1
	goto c
aF:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	cK = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	aq = h + v
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if ba&65280 != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(al))) = I + 1
	goto c
aG:
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cL + 1
	goto aH
aB:
	*(*int32)(unsafe.Add(a, uint32(h+v)+8)) = 1
	goto c
aC:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	cO = *(*int32)(unsafe.Add(a, uint32(as+4)))
	au = h + v
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	if bc&65280 != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(al))) = J + 1
	goto c
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cP + 1
	goto aJ
at:
	m.StepsLeft = b - 1
	Fn4610(m, B)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4478(m, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	av = o
	aw = h
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto aw
aL:
	m.StepsLeft = b - 1
	Fn4337(m, aw)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	av = av - 1
	aw = aw + 16
	goto aK
av:
	m.StepsLeft = b - 1
	Fn4337(m, ay)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ax = ax - 1
	ay = ay + 16
	goto au
}
func Fn1210(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cD, c, a4, cE, J, cF, cG, a5, cH, cI, cJ, a6, a7, K, L int32
	var cK, cL, a8, cM, cN, cO, a9, ba, g, N, cP, cQ, bb, cR, cS, cT int32
	var o, O, cU, cV, bc, cW, cX, bd, ax, cY, D, be, cZ, c0, bf, bg int32
	var P, h, Q, bh, bi, bj, bk, j, bl, bm, bn, ay, az, R, c1, aA int32
	var c2, bo, S, aB, c3, bp, c4, bq, T, aC, c5, br, c6, bs, U, c7 int32
	var c8, bt, c9, da, db, dc, aD, aE, V, bu, bv, u, dd, bw, v, de int32
	var bx, W, by, bz, bA, aF, bB, bC, df, bD, dg, bE, dh, di, bF, dj int32
	var dk, dl, w, bG, dm, dn, do, dp, bH, k, l, n, p, bI, X, aG int32
	var dq, dr, ds, bJ, q, bK, bL, bM, bN, dt, du, x, i, aH, Y, dv int32
	var Z, aI, dw, bO, dx, aa, aJ, dy, bP, dz, ab, ac, dA, dB, dC, dD int32
	var E, aK, bQ, bR, bS, bT, bU, aL, ad, bV, bW, bX, bY, aM, aN, aO int32
	var d, aP, ae, dE, aQ, af, dF, bZ, dG, aR, ag, dH, b0, dI, ah, ai int32
	var dJ, dK, dL, dM, b1, dN, aS, dO, F, aT, aj, b2, b3, b4, aU, r int32
	var ak, aV, al, dP, aW, am, dQ, b5, dR, aX, an, dS, b6, dT, ao, ap int32
	var dU, dV, b7, dW, G, y, dX, b8, s, dY, b9, ca, cb, cc, cd, dZ int32
	var ce, d0, aq, d1, d2, cf, d3, d4, d5, cg, z, d6, ch, ci, cj, ck int32
	var aY, cl, d7, cm, d8, aZ, A, d9, cn, co, cp, ea, cq, f, t, eb int32
	var ec, cr, a0, a1, ed, ar, cs, H, ee, a2, a3, ct, cu, B, as, ef int32
	var eg, cv, C, eh, ei, ej, ek, el, em, I, en, cw, eo, ep, eq, er int32
	var es, cx, et, cy, cz, cA, cB, cC, at, au, av, aw, eu int32
	_, _, _ = ei, ek, ep
	e = 0
	cD = m.G0
	c = cD - 48
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(a4-5) <= 4294967293 {
		goto I
	}
	J = l0 + 48
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch cF - 6 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	a5 = 1
	m.StepsLeft = b - 1
	cH = Fn2829(m, J, c+40, a5)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		cB = a5
		cC = J
		goto m
	}
	K = e
L:
	L = l0 - -64
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cK - 6 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	a8 = 2
	m.StepsLeft = b - 1
	cM = Fn2829(m, L, c+36, a8)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		cB = a8
		cC = L
		goto m
	}
	g = e
O:
	N = l0 + 80
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch cP - 4 {
	case 0:
		goto P
	default:
	case 3:
		goto Q
	}
	bb = 3
	m.StepsLeft = b - 1
	cR = Fn2822(m, N, c+32, bb)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		goto n
	}
	at = bb
	au = N
	av = 8
	aw = 9
f:
	m.StepsLeft = b - 1
	Fn2807(m, aw, at, 0, av, au)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
I:
	m.StepsLeft = b - 1
	Fn2806(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE == 0 {
		at = e
		au = e
		av = e
		aw = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
m:
	at = cB
	au = cC
	av = 26
	aw = 9
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a7
	K = a6
	goto L
J:
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	a6 = e
	a7 = cJ
	goto o
K:
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	a6 = cG
	a7 = 0
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ba
	g = a9
	goto O
M:
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	a9 = e
	ba = cO
	goto p
N:
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	a9 = cL
	ba = 0
	goto p
q:
	if a4 == 3 {
		goto r
	}
	O = l0 + 96
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch cU - 1 {
	case 0:
		goto r
	default:
	case 3:
		goto R
	case 6:
		goto S
	}
	bc = 4
	m.StepsLeft = b - 1
	cW = Fn2822(m, O, c+28, bc)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		D = e
		goto g
	}
	bd = 9
	at = bc
	au = O
	av = bd
	aw = bd
	goto f
n:
	o = 0
	goto q
P:
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cT
	goto n
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	o = cQ
	goto q
s:
	m.StepsLeft = b - 1
	dm = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dm
	do = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bH = 0
	k = bH
	l = bH
	n = e
	p = dp
	bI = e
	X = e
	aG = do
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto d
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if dq&4 != 0 {
		goto U
	}
	dr = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bJ = ds
	q = dr
	bK = X
	bL = p + 24
V:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bM != 6 {
		goto W
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	x = 0
	i = du
X:
	if o != 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ad < 0 {
		goto Z
	}
	if ad < aL {
		goto aa
	}
	bY = aL
ab:
	aM = k
	aN = bY
t:
	aO = aM
	d = aN
u:
	if w != 0 {
		goto ac
	}
	if bG != 0 {
		aS = l
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = dN
	aT = l
v:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = aj + (F - d)
	b3 = 0
	if b3 < b2 {
		goto ad
	}
	b4 = b3
ae:
	if F < 0 {
		goto af
	}
	aU = F
ag:
	if uint32(aj) < uint32(aU+d) {
		goto ah
	}
	r = aU
ai:
	ak = aj - r
	if g != 0 {
		goto aj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	cg = d5 + ak
	m.StepsLeft = b - 1
	z = Fn4613(m, 1, cg, 24)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	ch = 16
	ci = i + ch
	cj = z + ch
	if d != 0 {
		goto ak
	}
al:
	ck = cj + d
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cl != 0 {
		goto am
	}
an:
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cm = d7 - (d + r)
	if cm == 0 {
		f = z
		t = n
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	base.MemoryCopy(m, ck+d8, ci+d+r, cm)
	f = z
	t = n
b:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(f+eb)+16)) = uint8(ec)
	if q != 0 {
		goto ao
	}
	em = m.G0
	I = em - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	en = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if en&64 != 0 {
		goto ap
	}
	cw = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cw
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ep = Fn4467(m, eo, bJ, I)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.G0 = I + 16
w:
	if x == 0 {
		goto i
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if er&64 != 0 {
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = es - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cx
	if cx != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
i:
	cy = aO
	cz = aT
	cA = t
ar:
	k = cy
	l = cz
	n = cA
	p = bL
	bI = q
	X = bK
	aG = aG - 1
	goto T
x:
	m.StepsLeft = b - 1
	Fn2809(m, 3, 8472244, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto d
as:
	m.StepsLeft = b - 1
	Fn2809(m, 4, 8472244, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto d
y:
	h = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q < 0 {
		goto at
	}
	if uint32(Q) < uint32(h) {
		goto au
	}
	bk = h
av:
	j = bk
aw:
	bl = P - j + h
	bm = 0
	if bm < bl {
		goto ax
	}
	bn = bm
ay:
	if P < 0 {
		goto az
	}
	ay = P
aA:
	if uint32(ay) < uint32(h) {
		goto aB
	}
	az = h
aC:
	if h < az+j {
		goto aD
	}
	R = az
aE:
	if g == 0 {
		goto aF
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c2&4 != 0 {
		goto aG
	}
	bq = 0
	T = bq
	aC = bq
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == aA {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = c5 + aC
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(br+8))))
	if c6 != 0 {
		bs = T
		U = br
		goto z
	}
	T = T + 1
	aC = aC + 24
	goto aH
aI:
	if D != 0 {
		goto as
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 0 {
		goto aJ
	}
	bf = c0
aK:
	bg = be
	P = bf
	goto y
aL:
	if o != 0 {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bg = ax
	P = cZ
	goto y
g:
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if be == 0 {
		w = D
		bG = e
		goto s
	}
	if o == 0 {
		goto aI
	}
	goto x
S:
	cY = *(*int32)(unsafe.Add(a, uint32(O)))
	D = cY
	goto g
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax != 0 {
		goto aL
	}
	w = e
	bG = 1
	goto s
R:
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV
	D = e
	goto g
aJ:
	bf = 0
	goto aK
at:
	bh = Q + h
	bi = 0
	if bi < bh {
		goto aM
	}
	bj = bi
aN:
	j = bj
	goto aw
aM:
	bj = bh
	goto aN
au:
	bk = Q
	goto av
ax:
	bn = bl
	goto ay
az:
	ay = bn
	goto aA
aB:
	az = ay
	goto aC
aD:
	R = h - j
	goto aE
A:
	dd = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = dd + (bv - R)
	m.StepsLeft = b - 1
	v = Fn4613(m, 1, bw, 24)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bx = 16
	W = v + bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = by + bx
	if j != 0 {
		goto aO
	}
aP:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = 0
	bC = base.B2i32(aF == bB)
	if bC|bC == bB {
		goto aQ
	}
aR:
	df = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bD = df - (j + R)
	if bD != 0 {
		goto aS
	}
aT:
	dg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(W+dg))) = uint8(bE)
	if u == bE {
		goto k
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dh&64 != 0 {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = di - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, u)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto d
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bu = c1
	bv = h
	u = e
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	bu = V
	bv = aD
	u = aE
	goto A
j:
	dc = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = h
	aE = 0
	V = dc
	goto l
z:
	if uint32(aA) <= uint32(bs) {
		goto j
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if c7 == 6 {
		goto aU
	}
	m.StepsLeft = b - 1
	bt = Fn4361(m, U)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+40))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	aD = db
	aE = bt
	V = bt
	goto l
aG:
	bo = 0
	S = bo
	aB = bo
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == aA {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bp = c3 + aB
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+8))))
	if c4 != 0 {
		bs = S
		U = bp
		goto z
	}
	S = S + 1
	aB = aB + 16
	goto aV
aU:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = h
	aE = 0
	V = c8
	goto l
aO:
	base.MemoryCopy(m, W, bz, j)
	goto aP
aQ:
	base.MemoryCopy(m, W+j, bA+16, aF)
	goto aR
aS:
	base.MemoryCopy(m, W+j+aF, bz+j+R, bD)
	goto aT
U:
	bJ = X
	q = bI
	bK = X + 1
	bL = p + 16
	goto V
W:
	if bM == 0 {
		cy = k
		cz = l
		cA = n
		goto ar
	}
	m.StepsLeft = b - 1
	bN = Fn4361(m, p)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	x = bN
	i = bN
	goto X
B:
	aO = Y
	d = 0
	goto u
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(aH) < uint32(k) {
		goto aW
	}
	Y = aH
aX:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if dv&4 != 0 {
		goto aY
	}
	aa = k
	aJ = k * 24
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == Y {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bP = dy + aJ
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bP+8))))
	if dz != 0 {
		ab = aa
		ac = bP
		goto C
	}
	aa = aa + 1
	aJ = aJ + 24
	goto aZ
aW:
	Y = k
	goto aX
C:
	if uint32(aH) <= uint32(ab) {
		aM = ab
		aN = 0
		goto t
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if dA == 4 {
		goto a0
	}
	m.StepsLeft = b - 1
	dC = Fn4350(m, ac, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	E = dC
a1:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E < 0 {
		goto a2
	}
	if E < aK {
		goto a3
	}
	bT = aK
a4:
	bU = bT
a5:
	aO = ab + 1
	d = bU
	goto u
aY:
	Z = k
	aI = k << 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == Y {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bO = dw + aI
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bO+8))))
	if dx != 0 {
		ab = Z
		ac = bO
		goto C
	}
	Z = Z + 1
	aI = aI + 16
	goto a6
a0:
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = dB
	goto a1
a2:
	bQ = aK + E
	bR = 0
	if bR < bQ {
		goto a7
	}
	bS = bR
a8:
	bU = bS
	goto a5
a7:
	bS = bQ
	goto a8
a3:
	bT = E
	goto a4
Z:
	bV = ad + aL
	bW = 0
	if bW < bV {
		goto a9
	}
	bX = bW
ba:
	aM = k
	aN = bX
	goto t
a9:
	bX = bV
	goto ba
aa:
	bY = ad
	goto ab
h:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = dO
	aT = aS
	goto v
D:
	aS = ae
	goto h
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(aP) < uint32(l) {
		goto bb
	}
	ae = aP
bc:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if dE&4 != 0 {
		goto bd
	}
	aR = l * 24
	ag = l
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == ag {
		goto D
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b0 = dH + aR
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b0+8))))
	if dI != 0 {
		ah = ag
		ai = b0
		goto E
	}
	aR = aR + 24
	ag = ag + 1
	goto be
bb:
	ae = l
	goto bc
E:
	if uint32(aP) <= uint32(ah) {
		aS = ah
		goto h
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if dJ == 4 {
		goto bf
	}
	m.StepsLeft = b - 1
	dL = Fn4350(m, ai, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b1 = dL
bg:
	F = b1
	aT = ah + 1
	goto v
bd:
	aQ = l << 4
	af = l
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == af {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bZ = dF + aQ
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+8))))
	if dG != 0 {
		ah = af
		ai = bZ
		goto E
	}
	aQ = aQ + 16
	af = af + 1
	goto bh
bf:
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	b1 = dK
	goto bg
ad:
	b4 = b2
	goto ae
af:
	aU = b4
	goto ag
ah:
	r = aj - d
	goto ai
F:
	m.StepsLeft = b - 1
	A = Fn4613(m, 1, ak, 24)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cn = 16
	co = A + cn
	cp = i + cn
	if d != 0 {
		goto bi
	}
bj:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cq = ea - (d + r)
	if cq == 0 {
		f = A
		t = aZ
		goto b
	}
	base.MemoryCopy(m, co+d, cp+d+r, cq)
	f = A
	t = aZ
	goto b
G:
	aZ = al
	goto F
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aV) < uint32(n) {
		goto bk
	}
	al = aV
bl:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dP&4 != 0 {
		goto bm
	}
	aX = n * 24
	an = n
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == an {
		goto G
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = dS + aX
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b6+8))))
	if dT != 0 {
		ao = b6
		ap = an
		goto H
	}
	aX = aX + 24
	an = an + 1
	goto bn
bk:
	al = n
	goto bl
H:
	if uint32(aV) <= uint32(ap) {
		aZ = ap
		goto F
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if dU == 6 {
		goto bo
	}
	m.StepsLeft = b - 1
	b7 = Fn4361(m, ao)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	G = b7
	y = b7
bp:
	dX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b8 = dX + ak
	m.StepsLeft = b - 1
	s = Fn4613(m, 1, b8, 24)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	b9 = 16
	ca = i + b9
	cb = s + b9
	if d != 0 {
		goto bq
	}
br:
	cc = d + cb
	cd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cd != 0 {
		goto bs
	}
bt:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = dZ - (d + r)
	if ce != 0 {
		goto bu
	}
bv:
	aq = ap + 1
	if y == 0 {
		f = s
		t = aq
		goto b
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if d1&64 != 0 {
		f = s
		t = aq
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	cf = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		f = s
		t = aq
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, y)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	f = s
	t = aq
	goto b
bm:
	aW = n << 4
	am = n
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == am {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b5 = dQ + aW
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b5+8))))
	if dR != 0 {
		ao = b5
		ap = am
		goto H
	}
	aW = aW + 16
	am = am + 1
	goto bw
bo:
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	G = dV
	y = 0
	goto bp
bq:
	base.MemoryCopy(m, cb, ca, d)
	goto br
bs:
	base.MemoryCopy(m, cc, G+16, cd)
	goto bt
bu:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	base.MemoryCopy(m, cc+d0, d+ca+r, ce)
	goto bv
ak:
	base.MemoryCopy(m, cj, ci, d)
	goto al
am:
	base.MemoryCopy(m, ck, aY+16, cl)
	goto an
bi:
	base.MemoryCopy(m, co, cp, d)
	goto bj
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < a0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a0 <= 47 {
		goto bx
	}
by:
	ar = q + 16
	cs = c + 44
	H = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	a2 = base.B2i32(ee == 45)
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(ar+a2))))
	if base.B2i32(a3 == 48)&base.B2i32(2 <= uint32(a1)) != 0 {
		C = H
		goto c
	}
	ct = a1 - a2
	cu = 10
	if base.B2i32(cu < ct)|base.B2i32(ct == cu)&base.B2i32(51 <= a3) != 0 {
		C = H
		goto c
	}
	B = a3 - 48
	as = a2 + 1
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = B
	if a1 == as {
		goto bA
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ar+as))))
	cv = (eg - 48) & 255
	if 9 < uint32(cv) {
		C = H
		goto c
	}
	B = B*10 + cv
	as = as + 1
	goto bz
e:
	m.StepsLeft = b - 1
	ek = Fn4453(m, cr, q, c+8)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto w
bx:
	if a0 != 45 {
		goto e
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if uint32((ed-58)&255) < 246 {
		goto e
	}
	goto by
bB:
	if C == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	ei = Fn4467(m, cr, eh, c+8)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto w
c:
	goto bB
bA:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ef == 45 {
		goto bC
	}
	if B < 0 {
		C = H
		goto c
	}
bD:
	C = 1
	goto c
bC:
	if B-1 < 0 {
		C = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0 - B
	goto bD
ap:
	cw = 6
	goto aq
}
func Fn1243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, cn, c, bg, bh, co, aF, cp, cq, bi, cr, cs, ar, ct, bj, bk int32
	var bl, cu, cv, aG, aH, aI, aJ, cw, aK, as, cx, cy, cz, aL, ad, bm int32
	var cA, cB, ae, cC, cD, A, aM, cE, aN, cF, aO, cG, cH, af, bn, cI int32
	var bo, aP, at, cJ, cK, bp, cL, bq, br, bs, bt, au, cM, cN, cO, bu int32
	var cP, cQ, bv, cR, bw, cS, aQ, cT, cU, bx, cV, cW, av, cX, aR, D int32
	var ag, by, ah, V, cY, W, aS, cZ, X, L, c0, bz, ai, aT, bA, c1 int32
	var aw, c2, aj, c3, c4, c5, ax, bB, x, c6, c7, c8, c9, da, aU, bC int32
	var bD, ay, aV, db, dc, bE, bF, dd, de, df, aW, aX, ak, aY, bG, bH int32
	var bI, bJ, bK, bL, az, Y, Z, N, bM, q, bN, aZ, bO, dg, a0, bP int32
	var dh, a1, bQ, di, dj, bR, bS, e, d, t, u, v, w, a2, al, aa int32
	var a3, bT, dk, bU, a4, bV, dl, O, a5, dm, bW, bX, aA, a6, dn, P int32
	var a7, a8, am, B, Q, C, aB, an, bY, R, do, ao, dp, bZ, b0, dq int32
	var dr, b1, ds, dt, du, a9, b2, b3, b4, dv, f, ba, h, S, y, E int32
	var dw, bb, b5, dx, dy, ap, bc, dz, b6, dA, dB, dC, dD, dE, dF, dG int32
	var dH, r, s, b7, b8, dI, g, j, k, i, T, U, F, dJ, dK, dL int32
	var dM, b9, ca, aC, cb, dN, dO, cc, cd, ce, bd, cf, l, n, o, p int32
	var cg, ch, ci, cj, z, be, ck, dP, cl, bf, G, H, I, J, K, ab int32
	var dQ, dR, dS, dT, aD, aE, aq, dU, dV, cm, dW int32
	ac = 0
	cn = m.G0
	c = cn - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bg-3) <= 4294967293 {
		goto E
	}
	aF = l0 + 48
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cp == 6 {
		goto F
	}
	bi = 1
	m.StepsLeft = b - 1
	cr = Fn2829(m, aF, c+12, bi)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto n
	}
	aG = 9
	aH = aF
	aI = bi
	aJ = 4
o:
	m.StepsLeft = b - 1
	Fn2807(m, aG, aI, 0, aJ, aH)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
G:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(by)+12))
	m.StepsLeft = b - 1
	V = Fn4609(m, ah&-8+24)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 94489280513
	W = V + 16
	if ah != 0 {
		goto H
	}
I:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+W))) = uint8(aS)
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	m.StepsLeft = b - 1
	L = Fn4620(m, W, X)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if D != 0 {
		goto J
	}
	aX = aS
	ak = ac
	aY = ac
K:
	bG = X - 1
	bH = aX
	bI = aX
	bJ = 0
	bK = W
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 0
	az = bH
	Y = bI
	Z = bJ
	N = bL
	bM = bL
	q = bK
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(Z) {
		ab = Y
		goto f
	}
	bN = Z + L
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	switch aZ - 60 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	if aZ == 0 {
		aD = N
		aE = q
		goto j
	}
N:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aZ)
P:
	aD = N
	aE = q + 1
j:
	Z = Z + 1
	N = aD
	q = aE
	goto p
k:
	D = 0
	ag = aR
	goto i
q:
	aR = 0
	goto k
r:
	if av == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = av + 16
	ag = cX
	goto i
s:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = cW
	goto r
Q:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == aK {
		aR = aK
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(as)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(as)+20))
	aL = cz
	ad = cy
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 0 {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+cT)+16)) = uint8(cU)
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	D = bx + 16
	ag = cV
	goto i
E:
	bh = 1
	m.StepsLeft = b - 1
	Fn2806(m, bh, 2)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co == 0 {
		aG = bh
		aH = ac
		aI = ac
		aJ = 0
		goto o
	}
a:
	m.StepsLeft = b
	return
n:
	if bg == 1 {
		goto s
	}
	ar = l0 - -64
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ct - 1 {
	case 0:
		goto T
	default:
	case 5:
		goto U
	case 6:
		goto Q
	}
	bl = 2
	m.StepsLeft = b - 1
	cu = Fn2829(m, ar, c+8, bl)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto s
	}
	aG = 9
	aH = ar
	aI = bl
	aJ = 27
	goto o
F:
	cq = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	goto n
T:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	aR = bk
	goto k
U:
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	av = bj
	goto r
S:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	if bm != 6 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if cC&64 != 0 {
		A = ae
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD + 1
	A = ae
t:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM == 0 {
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = cE + 1
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aN) < uint32(cF) {
		af = aN
		bn = aM
		goto X
	}
	aO = aN
Y:
	m.StepsLeft = b - 1
	Fn4634(m, c, aO)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aO
	bn = cH
X:
	cI = 60
	*(*uint8)(unsafe.Add(a, uint32(af+bn+15))) = uint8(cI)
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = af
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	at = aP + af
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cJ) <= uint32(at) {
		goto Z
	}
	bq = af
	br = bo
aa:
	if aP != 0 {
		goto ab
	}
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = at
	au = at + 1
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cM) <= uint32(au) {
		goto ad
	}
	bu = bt
ae:
	cP = 62
	*(*uint8)(unsafe.Add(a, uint32(bu+au+15))) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = au
	bv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bv&64 != 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = cR - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		goto g
	}
	if bv&128 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4610(m, A)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
g:
	aL = aL - 1
	ad = ad + (cx<<1&8 ^ 24)
	goto R
V:
	if bm == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cA = Fn4361(m, ad)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	A = cA
	goto t
W:
	aO = 1
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4634(m, c, at)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = cL
	br = bp
	goto aa
ab:
	bs = 16
	base.MemoryCopy(m, bq+br+bs, A+bs, aP)
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4634(m, c, au)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = cO
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6156(m, A)
	a = m.M
	b = m.StepsLeft
	goto g
H:
	base.MemoryCopy(m, W, by+16, ah)
	goto I
ag:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q - W
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		goto l
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if dU&64 != 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	cm = dV - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, aq)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto G
J:
	bz = D + ag
	ai = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = D + ai
	if uint32(bz) <= uint32(aT) {
		ax = aS
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[7]))))
	if bA != c1 {
		goto ai
	}
	ai = ai + 1
	goto ah
u:
	if ax != 0 {
		goto aj
	}
	bB = D
ak:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c6 != 0 {
		goto al
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aU = da + 1024
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aU
	bC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(aU) < uint32(bC) {
		goto am
	}
	bD = aU
an:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bD
	ay = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if ay != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	dd = Fn4574(m, x, 23)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aW = dd
v:
	aX = aW
	ak = bB
	aY = ax
	goto K
ap:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ag))) = uint8(c5)
	ax = aw
	goto u
ai:
	m.StepsLeft = b - 1
	aw = Fn4609(m, ag+1)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if ai != 0 {
		goto aq
	}
ar:
	aj = aT
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bz) <= uint32(aj) {
		goto ap
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(aj+(aw-D)))) = uint8(c4)
	aj = aj + 1
	goto as
aq:
	base.MemoryCopy(m, aw, D, ai)
	goto ar
aj:
	bB = ax
	goto ak
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+200))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, 1024)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aW = c8
	goto v
am:
	bD = bC
	goto an
at:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if aV != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(x)+112)) = aV
	aW = ay
	goto v
au:
	db = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+1020))
	bE = db ^ dc
	bF = 16711935
	if aV != base.I32_rotr(bE&bF, int32(8))|base.I32_rotr(bE, int32(24))&bF {
		goto at
	}
	goto av
f:
	if uint32(q) < uint32(W+X) {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn4610(m, L)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if ab != 0 {
		goto ay
	}
az:
	if aY != 0 {
		goto aA
	}
w:
	goto ag
x:
	e = 0
	d = bR
	t = bS
	u = N
	v = 60
	w = Z + 1
	a2 = bM
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(w) {
		ab = d
		goto f
	}
	al = w + L
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch aa - 33 {
	case 0:
		goto aB
	case 1, 6:
		goto aC
	case 2, 3, 4, 5:
		z = e
		goto d
	default:
	}
	switch aa - 60 {
	case 0:
		goto aD
	case 1:
		z = e
		goto d
	case 2:
		goto aE
	case 3:
		goto aF
	default:
	}
	if aa != 0 {
		z = e
		goto d
	}
	G = e
	H = d
	I = t
	J = u
	K = v
e:
	e = G
	d = H
	t = I
	u = J
	v = K
	w = w + 1
	goto m
O:
	if N != 0 {
		goto aG
	}
	dj = 62
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dj)
	aD = 0
	aE = q + 1
	goto j
M:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+1))))
	if base.B2i32(bO != 32)&base.B2i32(uint32(base.I32_extend8_s(bO)-14) < 4294967291) == 0 {
		goto aH
	}
	if ak == 0 {
		goto aI
	}
	a0 = az - Y
	if 1023 <= a0 {
		goto aJ
	}
	a1 = az
	bQ = Y
aK:
	di = 60
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(di)
	bR = bQ
	bS = a1 + 1
	goto x
aH:
	dg = 60
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dg)
	goto P
aI:
	bR = Y
	bS = az
	goto x
aJ:
	m.StepsLeft = b - 1
	bP = Fn4611(m, Y, a0+1024)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a1 = bP + a0
	bQ = bP
	goto aK
aG:
	aD = N - 1
	aE = q
	goto j
d:
	if ak == 0 {
		G = z
		H = d
		I = t
		J = u
		K = v
		goto e
	}
	be = t - d
	if 1023 <= be {
		goto aL
	}
	cl = d
	bf = t
aM:
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(aa)
	G = z
	H = cl
	I = bf + 1
	J = u
	K = v
	goto e
y:
	az = d
	Y = d
	Z = ci
	N = cj
	bM = a2
	goto p
z:
	ci = ch + 2
	cj = cg
	goto y
aF:
	if w <= 0 {
		z = e
		goto d
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(al-1))))
	if dI != 60 {
		z = e
		goto d
	}
	g = e
	j = u
	k = 0
	i = v
	T = w
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == bG {
		ab = d
		goto f
	}
	U = T + L
	F = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	switch F - 34 {
	case 0, 5:
		goto aO
	case 1, 2, 3, 4:
		l = g
		n = j
		o = k
		p = i
		goto b
	case 6:
		goto aP
	case 7:
		goto aQ
	default:
	}
	if F == 62 {
		goto aR
	}
	if base.B2i32(F != 76)&base.B2i32(F != 108)|base.B2i32(uint32(T) < 4) != 0 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dJ|32 != 109 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	if dK|32 != 120 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(U-2))))
	if dL != 63 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(U-3))))
	if dM != 60 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	e = g
	u = j
	v = i
	w = T + 2
	a2 = 1
	goto m
aS:
	if e != aa {
		goto aT
	}
	b8 = 0
aU:
	z = b8
	goto d
aB:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(al-1))))
	if dv != 60 {
		z = e
		goto d
	}
	f = e
	ba = w + 3
	h = u
	S = w
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == bG {
		ab = d
		goto f
	}
	y = S + (L - 5)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	if base.B2i32(E != 34)&base.B2i32(E != 39) == 0 {
		goto aW
	}
	if E == 45 {
		goto aX
	}
	if base.B2i32(E == 101)|base.B2i32(E == 69) != 0 {
		goto aY
	}
	if E != 62 {
		r = f
		s = h
		goto c
	}
	if h != 0 {
		goto aZ
	}
	bb = 0
	if f == bb {
		cg = bb
		ch = S
		goto z
	}
	r = f
	s = bb
c:
	b7 = 1
	f = r
	ba = ba + b7
	h = s
	S = S + b7
	goto aV
aC:
	if e != 0 {
		goto aS
	}
	z = aa
	goto d
aE:
	if u != 0 {
		goto a0
	}
	if e != 0 {
		goto a1
	}
	if a2 == 0 {
		goto A
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(al-1))))
	if dk != 45 {
		goto A
	}
	bU = 0
	G = bU
	H = d
	I = t
	J = bU
	K = 62
	goto e
aD:
	if e != 0 {
		G = e
		H = d
		I = t
		J = u
		K = v
		goto e
	}
	a3 = 0
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if base.B2i32(bT != 32)&base.B2i32(uint32(base.I32_extend8_s(bT)-14) < 4294967291) == a3 {
		z = a3
		goto d
	}
	G = a3
	H = d
	I = t
	J = u + 1
	K = v
	goto e
a0:
	G = e
	H = d
	I = t
	J = u - 1
	K = v
	goto e
a1:
	G = e
	H = d
	I = t
	J = 0
	K = v
	goto e
A:
	if ak == 0 {
		goto a2
	}
	a4 = t - d
	if a4 < 1023 {
		goto a3
	}
	m.StepsLeft = b - 1
	bV = Fn4611(m, d, a4+1024)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	O = bV
	a5 = a4 + bV
a4:
	dm = 62
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(dm)
	bW = a5 + 1
	if bW == O {
		a9 = q
		goto B
	}
	bX = 1
	aA = bW - O
	m.StepsLeft = b - 1
	a6 = Fn4609(m, aA+bX)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	P = a6
	a7 = O - bX
	a8 = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	C = a7
	an = a8
	am = B
	Q = C
	aB = an
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am&1 == 0 {
		goto a5
	}
	ds = 62
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(ds)
	m.StepsLeft = b - 1
	dt = Fn6152(m, ak, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4610(m, a6)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		a9 = q
		goto B
	}
	if aA != 0 {
		goto a6
	}
a7:
	a9 = aA + q
B:
	b2 = O
	b3 = O
	b4 = a9
a8:
	bH = b2
	bI = b3
	bJ = w + 1
	bK = b4
	goto L
a2:
	b2 = t
	b3 = d
	b4 = q
	goto a8
a3:
	O = d
	a5 = t
	goto a4
a5:
	bY = 1
	R = Q + bY
	do = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(do)+uint32(_consts[7]))))
	switch ao&255 - 60 {
	case 0:
		goto a9
	default:
	case 2:
		B = bY
		C = R
		am = B
		Q = C
		goto h
	}
	if base.B2i32(ao == 32)|base.B2i32(4294967290 < uint32(ao-14)) != 0 {
		goto ba
	}
	if ao == 47 {
		goto bb
	}
bc:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ao)
	b1 = 1
	P = P + b1
	a7 = R
	a8 = b1
	goto C
a9:
	dp = 60
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(dp)
	P = P + 1
	a7 = R
	a8 = aB
	goto C
ba:
	B = aB
	C = R
	am = B
	Q = C
	goto h
bb:
	bZ = 0
	b0 = 1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dq == 60 {
		B = bZ
		C = R
		an = b0
		am = B
		Q = C
		aB = an
		goto h
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if dr == 62 {
		B = bZ
		C = R
		an = b0
		am = B
		Q = C
		aB = an
		goto h
	}
	goto bc
a6:
	base.MemoryCopy(m, q, O, aA)
	goto a7
aY:
	if uint32(S) < 6 {
		r = f
		s = h
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if dC|32 != 112 {
		r = f
		s = h
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	if dD|32 != 121 {
		r = f
		s = h
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	if dE|32 != 116 {
		r = f
		s = h
		goto c
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	if dF|32 != 99 {
		r = f
		s = h
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if dG|32 != 111 {
		r = f
		s = h
		goto c
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dH|32 != 100 {
		r = f
		s = h
		goto c
	}
	e = f
	u = h
	v = 33
	w = S + 2
	goto m
aX:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if dx != 45 {
		r = f
		s = h
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	if dy != 33 {
		r = f
		s = h
		goto c
	}
	ap = ba
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = ap - 1
	if uint32(X) <= uint32(bc) {
		ab = d
		goto f
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bc+L))))
	if base.B2i32(dz != 62)|f|base.B2i32(uint32(bc) < 2) != 0 {
		goto D
	}
	b6 = ap + L
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b6-2))))
	if dA != 45 {
		goto D
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b6-3))))
	if dB == 45 {
		ci = ap
		cj = h
		goto y
	}
D:
	ap = ap + 1
	goto bd
be:
	if f != E {
		goto bf
	}
	b5 = 0
bg:
	r = b5
	s = h
	goto c
aW:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if dw == 92 {
		r = f
		s = h
		goto c
	}
	if f != 0 {
		goto be
	}
	r = E
	s = h
	goto c
aZ:
	r = f
	s = h - 1
	goto c
bf:
	b5 = f
	goto bg
aT:
	b8 = e
	goto aU
b:
	g = l
	j = n
	k = o
	i = p
	T = T + 1
	goto aN
aO:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dO == 92 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	cc = 92
	cd = i & 255
	if cd == cc {
		goto bh
	}
	ce = F
bi:
	if F != cd {
		goto bj
	}
	bd = 0
bk:
	if g == 0 {
		goto bl
	}
	if g != F {
		goto bm
	}
	cf = 0
bn:
	l = cf
	n = j
	o = k
	p = bd
	goto b
aR:
	if j != 0 {
		goto bo
	}
	aC = 0
	if g|k != 0 {
		l = g
		n = aC
		o = k
		p = i
		goto b
	}
	cb = 0
	if i&255 == 34 {
		goto bp
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dN != 63 {
		l = 0
		n = aC
		o = cb
		p = i
		goto b
	}
	cg = aC
	ch = T
	goto z
aQ:
	ca = i & 255
	if base.B2i32(ca == 34)|base.B2i32(ca == 39) != 0 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	l = g
	n = j
	o = k - 1
	p = 41
	goto b
aP:
	b9 = i & 255
	if base.B2i32(b9 == 34)|base.B2i32(b9 == 39) != 0 {
		l = g
		n = j
		o = k
		p = i
		goto b
	}
	l = g
	n = j
	o = k + 1
	p = 40
	goto b
bo:
	l = g
	n = j - 1
	o = k
	p = i
	goto b
bp:
	l = 0
	n = aC
	o = cb
	p = 34
	goto b
bh:
	ce = cc
	goto bi
bj:
	bd = ce
	goto bk
bl:
	l = F
	n = j
	o = k
	p = bd
	goto b
bm:
	cf = g
	goto bn
aL:
	m.StepsLeft = b - 1
	ck = Fn4611(m, d, be+1024)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cl = ck
	bf = ck + be
	goto aM
aw:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dQ)
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4610(m, ab)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4610(m, aY)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn1475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a9, c, d, ba, E, aa, bb, ab, bc, bd, ac, u, be, v, ad int32
	var ae, af, ag, bf, bg, ah, bh, bi, bj, w, bk, bl, ai, bm, bn, bo int32
	var aj, bp, bq, br, bs, j, F, ak, al, am, an, bt, bu, ao, bv, bw int32
	var bx, G, by, bz, ap, H, bA, bB, e, bC, bD, g, aq, bE, bF, f int32
	var ar, I, J, bG, as, bH, at, au, av, bI, aw, bJ, bK, x, bL, bM int32
	var ax, K, bN, bO, ay, L, bP, bQ, bR, o, az, aA, bS, bT, bU, bV int32
	var bW, aB, bX, bY, N, bZ, aC, aD, aE, aF, b0, b1, aG, b2, b3, b4 int32
	var y, b5, b6, b7, b8, b9, O, aH, ca, p, cb, cc, aI, aJ, P, Q int32
	var cd, aK, ce, cf, cg, ch, aL, ci, aM, cj, aN, z, q, aO, aP, aQ int32
	var aR, ck, cl, aS, cm, cn, co, R, cp, cq, r, aT, S, aU, T, aV int32
	var U, aW, aX, cr, h, s, cs, ct, i, V, aY, cu, aZ, cv, a0, W int32
	var a1, a2, cw, t, cx, a3, a4, cy, cz, A, cA, cB, X, cC, k, l int32
	var cD, cE, n, cF, cG, Y, cH, B, cI, cJ, a5, cK, cL, C int32
	var cM, cN, cO, cP, a6, cQ, cR, Z, a7, a8, cS, cT, cU, cV, cW, cX int64
	_, _, _ = by, bE, b6
	D = 0
	a9 = m.G0
	c = a9 - 288
	m.G0 = c
	if l1 != 7 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ba {
	case 0:
		goto r
	case 1, 4:
		goto s
	default:
	case 3:
		goto t
	}
q:
	m.StepsLeft = b - 1
	cK = Fn1474(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	C = cK
f:
	m.G0 = c + 288
	m.StepsLeft = b
	return C
t:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = q
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aO == q {
		r = q
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if aP == 0 {
		r = q
		goto g
	}
	aQ = 8407716
	aR = 8394296
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	m.StepsLeft = b - 1
	cl = Fn6144(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn4426(m, ck, aQ, cl)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	cn = Fn6144(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	co = Fn4426(m, cm, aR, cn)
	a = m.M
	b = m.StepsLeft
	R = co
v:
	if R == 0 {
		r = q
		goto g
	}
	m.StepsLeft = b - 1
	cp = Fn4375(m, R)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	r = cp
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aU = 31
	T = 0
	aV = T - S&1
	U = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aW = (l3 + 60) & (S << 29 >> (uint(aU) % 32))
	aX = l3 + 68
	cr = m.G0
	h = cr - 80
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = r
	s = -1
	cs = 12289
	ct = m.G0
	i = ct - 16
	m.G0 = i
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aT
	if U == T {
		V = s
		goto l
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(U)))
	if 2147482 < uint64(a7) {
		V = s
		goto l
	}
	a8 = 1000
	cS = *(*int64)(unsafe.Add(a, uint32(U)+8))
	cT = base.I64_div_s(cS, a8)
	V = base.I32_wrap_i64(a7*a8 + cT)
l:
	m.StepsLeft = b - 1
	aY = Fn5970(m, i+8, 1, V)
	a = m.M
	b = m.StepsLeft
	cu = int32(*(*int16)(unsafe.Add(a, uint32(i)+14)))
	m.G0 = i + 16
	if 0 < aY {
		goto w
	}
	aZ = aY
x:
	switch aZ + 1 {
	case 0:
		goto y
	case 1:
		k = 73
		l = s
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 48
	a0 = 16
	W = h + a0
	a1 = 12
	a2 = h + a1
	cw = m.G0
	t = cw - a0
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	m.StepsLeft = b - 1
	cx = m.Wasi_snapshot_preview1.Sock_accept(m, aT, int32(0), t+a1)
	a = m.M
	b = m.StepsLeft
	a3 = cx & 65535
	if a3 != 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a4 != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 16
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	A = cz
C:
	m.G0 = t + 16
	if A != -1 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	k = cC
	l = -1
c:
	if aX != 0 {
		goto E
	}
F:
	if aW != 0 {
		goto G
	}
H:
	m.G0 = h + 80
	if l == -1 {
		goto h
	}
	m.StepsLeft = b - 1
	n = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Y = Fn2377(m, cG, n, 0, 8558101)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = Y
	if Y == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(Y)+92)) = B
	if B == 0 {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cI + 1
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if cJ != 0 {
		goto I
	}
	a5 = -1
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = a5
	C = 0
	goto f
r:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(az != 9205760)&base.B2i32(az != 9205796) == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	N = Fn1477(m, l3, c+16)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if N == 0 {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aC == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if aD == 0 {
		goto d
	}
	aE = 8407716
	aF = 8391696
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	m.StepsLeft = b - 1
	b1 = Fn6144(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn4426(m, b0, aE, b1)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto M
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	b3 = Fn6144(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b4 = Fn4426(m, b2, aF, b3)
	a = m.M
	b = m.StepsLeft
	y = b4
N:
	if y == 0 {
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if b5 == 1 {
		goto d
	}
	m.StepsLeft = b - 1
	b6 = Fn4375(m, y)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	O = (l3 + 60) & (b9 << 29 >> 31)
	aH = c + 284
	ca = m.G0
	p = ca - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	m.StepsLeft = b - 1
	cb = Fn1481(m, N, p+12, O)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto O
	}
	aI = b8 & 65535
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	P = aJ
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		goto Q
	}
	if aH != 0 {
		goto R
	}
S:
	if O == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	cf = Fn1483(m, D)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
T:
	m.StepsLeft = b - 1
	Fn1480(m, aJ)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aL = -1
U:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	m.StepsLeft = b - 1
	Fn4610(m, N)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aM = -1
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if cj == aM {
		goto V
	}
	aN = 0
W:
	z = aN
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = z
	C = 0
	goto f
s:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(aa != 9205760)&base.B2i32(aa != 9205796) == E {
		goto X
	}
	ac = -1
	m.StepsLeft = b - 1
	u = Fn1477(m, l3, c+16)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if u == 0 {
		o = ac
		goto b
	}
	v = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ad == v {
		j = v
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if ae == 0 {
		j = v
		goto j
	}
	af = 8407716
	ag = 8448298
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	bg = Fn6144(m, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn4426(m, bf, af, bg)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto Y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	bi = Fn6144(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn4426(m, bh, ag, bi)
	a = m.M
	b = m.StepsLeft
	w = bj
Z:
	if w == 0 {
		j = v
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bk != 6 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	m.StepsLeft = b - 1
	br = Fn1478(m, aj+16, bp, c+284, int32(uint32(bq)>>2)&1, l3+60)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	j = br
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(F == 9205796)|base.B2i32(F == 9205724)|base.B2i32(F == 9205760) != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ak == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if al == 0 {
		goto e
	}
	am = 8407716
	an = 8394296
	bt = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	bu = Fn6144(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn4426(m, bt, am, bu)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto ab
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	bw = Fn6144(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bx = Fn4426(m, bv, an, bw)
	a = m.M
	b = m.StepsLeft
	G = bx
ac:
	if G == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	by = Fn4375(m, G)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
e:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	bB = m.G0
	e = bB - 128
	m.G0 = e
	m.StepsLeft = b - 1
	bC = Fn1481(m, u, e+124, (l3+60)&(bA<<29>>31))
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto ad
	}
	if H != 0 {
		goto ae
	}
af:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+124))
	f = j
	ar = D
	I = bF
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto m
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bG != 1 {
		goto ah
	}
	as = 8
	bH = (ap<<(uint(as)%32) | int32(uint32(ap)>>(uint(as)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(bH)
	at = 0
	if f == at {
		x = at
		goto k
	}
	au = 58
	m.StepsLeft = b - 1
	av = Fn6136(m, f, au)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bI == au {
		goto ai
	}
	aw = 0
aj:
	if aw == 0 {
		goto ak
	}
al:
	x = 0
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	ax = x
am:
	f = ax
	ar = 0
	I = I + 4
	goto ag
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = o
	C = 0
	goto f
n:
	if L < 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bQ != 4 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bR == 26 {
		o = 1
		goto b
	}
o:
	o = L
	goto b
X:
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bb&4 != 0 {
		goto an
	}
ao:
	o = -1
	goto b
an:
	ab = 0
	m.StepsLeft = b - 1
	bc = Fn4528(m, ab, 8407694, ab)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+60)) = bc
		goto ao
	}
a:
	m.StepsLeft = b
	return 0
Y:
	w = 0
	goto Z
aa:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bl&4 != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	Fn4610(m, u)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	o = ac
	goto b
ap:
	ai = 0
	m.StepsLeft = b - 1
	bm = Fn4528(m, ai, 8557294, ai)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = bm
	goto aq
ab:
	G = 0
	goto ac
p:
	m.G0 = e + 128
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+68)) = bN
	m.StepsLeft = b - 1
	Fn4610(m, u)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ay = -1
	if K == ay {
		goto ar
	}
	L = 0
as:
	if j == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto n
ad:
	K = -1
	goto p
ae:
	cM = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = cN
	g = e + 88
	aq = e + 104
	m.StepsLeft = b - 1
	bE = Fn5974(m, g)
	a = m.M
	b = m.StepsLeft
	cO = *(*int64)(unsafe.Add(a, uint32(g)))
	cP = *(*int64)(unsafe.Add(a, uint32(aq)))
	a6 = cO + cP
	*(*int64)(unsafe.Add(a, uint32(g))) = a6
	cQ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	Z = cQ + cR
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Z
	if 1000000 <= Z {
		goto at
	}
au:
	goto af
at:
	*(*int64)(unsafe.Add(a, uint32(g))) = a6 + 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Z - 1000000
	goto au
m:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+124))
	m.StepsLeft = b - 1
	Fn1480(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	K = -1
	goto p
ah:
	ax = f
	goto am
ai:
	aw = av
	goto aj
ak:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bJ != 48 {
		goto av
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bK != 0 {
		x = f
		goto k
	}
	goto al
av:
	x = f
	goto k
ar:
	L = ay
	goto as
K:
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	aA = -1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bS&4 == 0 {
		z = aA
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bV = Fn1487(m, bU, c+16, 256)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bV
	if bT == 9205760 {
		goto aw
	}
	aB = 8462045
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	m.StepsLeft = b - 1
	bX = Fn4528(m, 0, 8429217, c)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = bX
	z = aA
	goto i
aw:
	aB = 8581403
	goto ax
L:
	z = -1
	goto i
M:
	y = 0
	goto N
O:
	aL = -1
	goto U
Q:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if cd == 1 {
		aK = 8
		ce = (aI<<(uint(aK)%32) | int32(uint32(aI)>>(uint(aK)%32))) & 65535
		*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(ce)
		*(*int32)(unsafe.Add(a, _consts[0])) = 52
	}
	P = P + 4
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(aH))) = D
	goto S
V:
	aN = aM
	goto W
u:
	R = 0
	goto v
y:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	k = cv
	l = s
	goto c
w:
	aZ = cu
	goto x
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = a3
	A = s
	goto C
A:
	base.MemoryFill(m, W, int32(0), a4)
	goto B
D:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn1485(m, W, cA, (l3+56)&(S<<30>>(uint(aU)%32)), aV&(l3+48), aV&(l3+52))
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	X = 0
	if r == X {
		k = X
		l = A
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	k = X
	l = A
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(aX))) = k
	goto F
G:
	m.StepsLeft = b - 1
	cD = Fn1483(m, k)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cD
	goto H
I:
	a5 = 0
	goto J
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, e, c, bR, B, aB, bS, bT, aC, o, aD, p, aE, q, bU, bV int32
	var C, aF, D, f, r, bW, bX, bY, k, d, aG, aH, aI, aJ, bZ, s int32
	var aK, E, aL, b0, b1, b2, b3, b4, aM, aN, b5, b6, aO, aP, b7, g int32
	var aQ, b8, b9, ca, aR, aS, cb, cc, cd, ce, i, cf, cg, ch, ci, cj int32
	var ck, cl, aT, cm, h, cn, co, F, l, cp, G, H, aU, aV, cq, aW int32
	var cr, cs, ct, cu, cv, cw, cx, aX, cy, cz, cA, cB, t, cC, cD, I int32
	var aY, J, cE, cF, aZ, cG, cH, cI, cJ, cK, a0, K, L, a1, cL, a2 int32
	var cM, cN, a3, N, a4, O, P, cO, cP, a5, cQ, a6, a7, cR, u, Q int32
	var a8, R, cS, S, cT, a9, cU, ba, bb, bc, cV, cW, T, bd, U, cX int32
	var V, cY, be, cZ, bf, bg, bh, c0, bi, v, W, bj, bk, c1, X, c2 int32
	var c3, w, bl, Y, bm, bn, c4, Z, x, aa, bo, ab, c5, ac, c6, bp int32
	var c7, bq, br, bs, c8, ad, bt, ae, c9, af, da, bu, db, bv, bw, bx int32
	var by, dc, dd, de, ag, df, ah, dg, ai, dh, di, aj, bz, dj, dk, j int32
	var dl, ak, bA, al, y, bB, bC, dm, am, dn, do, bD, z, an, bE, bF int32
	var dp, ao, A, ap, bG, aq, dq, ar, dr, bH, ds, bI, bJ, bK, dt, n int32
	var du, dv, dw, bL, dx, as, dy, at, dz, au, dA, dB, bM, av, dC, dD int32
	var aw, dE, ax, dF, ay, dG, dH, bN, az, dI, dJ, bO, bP, dK, dL, dM int32
	var bQ, dN, dO int32
	var dP float64
	_ = b5
	aA = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bR&32 != 0 {
		goto d
	}
	B = 0
	if l6 == B {
		goto h
	}
	o = l6
i:
	aD = 16
	p = l4 + aD
	aE = e + -2
	q = e + -1
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = base.B2i32(l7 == 2)
	aF = aA
	D = bU
	f = bV
	r = aA
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bW&4 != 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = bY
	d = bX
	aG = r
	aH = f + 24
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aI != 12 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bZ == 0 {
		goto b
	}
	s = aJ
	aK = 0
n:
	if d != 0 {
		goto o
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aO == 10 {
		goto p
	}
	g = s
	aQ = aO
q:
	switch aQ&255 - 1 {
	case 0, 8:
		goto b
	default:
	case 6:
		goto f
	case 7:
		goto r
	}
s:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N != 0 {
		goto t
	}
u:
	if l4 != 0 {
		goto v
	}
w:
	if a3 != 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
z:
	if k < 0 {
		goto A
	}
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(c3)
	w = k
	bl = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = bl - 1
	bm = 10
	bn = base.I32_div_u_s(w, bm)
	c4 = w - bn*bm | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(c4)
	if 9 < uint32(w) {
		w = bn
		bl = Y
		goto B
	}
	Z = Y
C:
	x = q - Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != 0 {
		goto D
	}
	ac = x
E:
	m.StepsLeft = b - 1
	Fn4634(m, l1, ac)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = ac
	br = bp
	bs = c7
F:
	if x != 0 {
		goto G
	}
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = bq
I:
	if l4 != 0 {
		goto J
	}
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto L
	}
	df = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = df + 1
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ah) < uint32(dg) {
		aj = ah
		bz = ag
		goto M
	}
	ai = ah
N:
	m.StepsLeft = b - 1
	Fn4634(m, l1, ai)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = ai
	bz = di
M:
	dj = 61
	*(*uint8)(unsafe.Add(a, uint32(aj+bz+15))) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = aj
	j = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch dl - 3 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as == 0 {
		goto V
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = dy + 1
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(at) < uint32(dz) {
		bM = as
		av = at
		goto W
	}
	au = at
X:
	m.StepsLeft = b - 1
	Fn4634(m, l1, au)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = dB
	av = au
W:
	dC = 48
	*(*uint8)(unsafe.Add(a, uint32(bM+av+15))) = uint8(dC)
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = av
b:
	aF = d
	D = D - 1
	f = aH
	r = aG
	goto j
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
h:
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	bS = *(*int32)(unsafe.Add(a, _consts[10]))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bT != 0 {
		goto Y
	}
	aC = bS
Z:
	o = aC
	goto i
Y:
	aC = aB
	goto Z
k:
	k = r
	d = aF
	aG = r + 1
	aH = f + 16
	goto l
m:
	if aI == 0 {
		goto b
	}
	s = f
	aK = 1
	goto n
aa:
	m.StepsLeft = b - 1
	b5 = Fn4173(m, d, e+-32, e+-36, e+-40)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto e
o:
	E = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	if l5 != 0 {
		goto ab
	}
	aM = aL
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	goto e
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	b1 = Fn2544(m, b0, d, aK)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b3 == 0 {
		goto aa
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = b4
	goto ac
a:
	m.StepsLeft = b
	return
f:
	if d != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	h = Fn4526(m, e+-32, 8513758, e+-48)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if base.B2i32(l2 != B)&base.B2i32(l4 != B) != 0 {
		goto ae
	}
	if l4 != 0 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l2 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cA = Fn4520(m, aX, h, 8534063, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
c:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4610(m, cC)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	I = t
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY&64 == 0 {
		goto ai
	}
aj:
	J = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch cE - 7 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		K = J
		L = J
	}
g:
	a1 = 0
	m.StepsLeft = b - 1
	Fn2079(m, K, l1, a1, a1, I, L, o, l7)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a2&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4610(m, I)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+19)))
	if ca&16 != 0 {
		goto s
	}
	goto f
p:
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	g = aP + 8
	aQ = b7
	goto q
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l7 == 2 {
		goto ao
	}
	m.StepsLeft = b - 1
	cd = Fn192(m, aS, aR)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	i = cd
ap:
	if l4 != 0 {
		goto aq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	ck = Fn4520(m, i+16, cj, 8534063, 3)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aT = ck
ar:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	I = aT
	goto ah
ao:
	m.StepsLeft = b - 1
	cb = Fn199(m, aS, aR)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	i = cb
	goto ap
aq:
	cf = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	ch = Fn4521(m, p, cf, i+16, cg, 8534060, 6)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aT = ch
	goto ar
ae:
	co = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	F = co + (h + (l3 + 6))
	m.StepsLeft = b - 1
	l = Fn4609(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	G = l + 16
	H = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if H != 0 {
		goto as
	}
at:
	aU = G + H
	if l3 != 0 {
		goto au
	}
av:
	aV = l3 + aU
	if h != 0 {
		goto aw
	}
ax:
	aW = h + aV
	cr = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(aW)+4)) = uint16(cr)
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(G+F))) = uint8(ct)
	t = l
	goto c
as:
	base.MemoryCopy(m, G, p, H)
	goto at
au:
	base.MemoryCopy(m, aU, l2, l3)
	goto av
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, aV, cq, h)
	goto ax
af:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	cw = Fn4521(m, p, cu, cv, h, 8534060, 6)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	t = cw
	goto c
ag:
	m.StepsLeft = b - 1
	cy = Fn4521(m, l2, l3, aX, h, 8534063, 3)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	t = cy
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY | 32
	goto aj
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+56))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, aZ)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cK == 8 {
		goto ay
	}
	a0 = 0
az:
	K = cI
	L = a0
	goto g
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	K = cF
	L = J
	goto g
ay:
	a0 = g
	goto az
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2 & -97
	goto an
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = a4 + O
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cO) <= uint32(P) {
		goto aA
	}
	a6 = a4
	a7 = N
aB:
	if O != 0 {
		goto aC
	}
aD:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = P
	goto u
aA:
	m.StepsLeft = b - 1
	Fn4634(m, l1, P)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = cQ
	a7 = a5
	goto aB
aC:
	base.MemoryCopy(m, a6+a7+16, o+aD, O)
	goto aD
v:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q != 0 {
		goto aE
	}
	S = u
aF:
	m.StepsLeft = b - 1
	Fn4634(m, l1, S)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = cU
	bb = S
	bc = a9
aG:
	if u != 0 {
		goto aH
	}
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bb
	goto w
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = a8 + u
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(R) < uint32(cS) {
		ba = a8
		bb = R
		bc = Q
		goto aG
	}
	S = R
	goto aF
aH:
	base.MemoryCopy(m, ba+bc+16, p, u)
	goto aI
x:
	m.StepsLeft = b - 1
	Fn200(m, l1, a3, cN, C)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto I
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if T != 0 {
		goto aJ
	}
	V = l3
aK:
	m.StepsLeft = b - 1
	Fn4634(m, l1, V)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = V
	bg = be
	bh = cZ
aL:
	if l3 != 0 {
		goto aM
	}
aN:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = bf
	goto z
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bd + l3
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(U) < uint32(cX) {
		bf = U
		bg = T
		bh = bd
		goto aL
	}
	V = U
	goto aK
aM:
	base.MemoryCopy(m, bg+bh+16, l2, l3)
	goto aN
A:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bi)
	v = bi - k
	W = aE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 10
	bk = base.I32_div_u_s(v, bj)
	c1 = v - bk*bj | 48
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(c1)
	X = W - 1
	if 9 < uint32(v) {
		v = bk
		W = X
		goto aO
	}
	c2 = 45
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c2)
	Z = X
	goto C
D:
	bo = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bo + x
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < uint32(c5) {
		bq = ab
		br = aa
		bs = bo
		goto F
	}
	ac = ab
	goto E
G:
	base.MemoryCopy(m, br+bs+16, Z, x)
	goto H
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 0 {
		goto aP
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bt + 3
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ae) < uint32(c9) {
		bv = ad
		bw = ae
		bx = bt
		goto aQ
	}
	af = ae
aR:
	m.StepsLeft = b - 1
	Fn4634(m, l1, af)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = bu
	bw = af
	bx = db
aQ:
	by = bv + bx
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(by)+18)) = uint8(dc)
	dd = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(by)+16)) = uint16(dd)
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = bw
	goto K
aP:
	af = 3
	goto aR
L:
	ai = 1
	goto N
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	dN = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	m.StepsLeft = b - 1
	Fn200(m, l1, bQ+16, dN, C)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
T:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 16
	m.StepsLeft = b - 1
	Fn4555(m, 8472718, c)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
U:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+304))
	if dK != 0 {
		j = bO + 48
		goto O
	}
	goto aS
P:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto aT
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = dE + 1
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ax) < uint32(dF) {
		bN = aw
		az = ax
		goto aU
	}
	ay = ax
aV:
	m.StepsLeft = b - 1
	Fn4634(m, l1, ay)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = dH
	az = ay
aU:
	dI = 49
	*(*uint8)(unsafe.Add(a, uint32(bN+az+15))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = az
	goto b
R:
	dP = *(*float64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	n = Fn4356(m, dP)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn200(m, l1, n+16, dv, C)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bL&64 != 0 {
		goto b
	}
	if bL&128 != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak < 0 {
		goto aX
	}
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(do)
	bD = q
	z = ak
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bD - 1
	bE = 10
	bF = base.I32_div_u_s(z, bE)
	dp = z - bF*bE | 48
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dp)
	if 9 < uint32(z) {
		bD = an
		z = bF
		goto aY
	}
	ao = an
aZ:
	A = q - ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 0 {
		goto a0
	}
	ar = A
a1:
	m.StepsLeft = b - 1
	Fn4634(m, l1, ar)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = ar
	bJ = bH
	bK = ds
a2:
	if A != 0 {
		goto a3
	}
a4:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = bI
	goto b
aX:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bA)
	al = aE
	y = bA - ak
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 10
	bC = base.I32_div_u_s(y, bB)
	dm = y - bC*bB | 48
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(dm)
	am = al - 1
	if 9 < uint32(y) {
		al = am
		y = bC
		goto a5
	}
	dn = 45
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(dn)
	ao = am
	goto aZ
a0:
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = bG + A
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aq) < uint32(dq) {
		bI = aq
		bJ = ap
		bK = bG
		goto a2
	}
	ar = aq
	goto a1
a3:
	base.MemoryCopy(m, bJ+bK+16, ao, A)
	goto a4
aW:
	m.StepsLeft = b - 1
	Fn6156(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	au = 1
	goto X
aT:
	ay = 1
	goto aV
}
func Fn2165(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, fD, c, cs, bh, fE, bi, fF, ct, cu, fG, fH, cv, P, bj, bk int32
	var fI, Q, fJ, fK, fL, R, bl, bm, fM, fN, fO, fP, fQ, cw, fR, S int32
	var bn, cx, fS, cy, bo, cz, as, at, fT, cA, fU, fV, cB, bp, cC, bq int32
	var T, cD, cE, cF, fW, fX, U, br, cG, fY, cH, bs, cI, au, av, fZ int32
	var cJ, f0, f1, cK, bt, cL, bu, V, cM, cN, cO, W, aw, z, cP, f2 int32
	var A, h, f3, bv, f4, f5, f6, X, bw, ax, cQ, cR, f7, bx, f8, ay int32
	var f9, az, ga, aA, gb, by, B, cS, cT, cU, cV, bz, cW, cX, cY, bA int32
	var cZ, c0, gc, Y, c1, bB, bC, t, c2, c3, c4, aB, gd, bD, Z, u int32
	var bE, c5, c6, c7, c8, ge, bF, gf, c9, da, gg, db, dc, dd, bG, gh int32
	var gi, gj, g, bH, aa, de, df, gk, gl, C, dg, k, gm, gn, aC, gp int32
	var aD, gq, dh, aE, gr, bI, D, di, dj, dk, dl, bJ, dm, dn, do, bK int32
	var dp, dq, gs, ab, ac, dr, gt, gu, ds, gv, gw, dt, gx, gy, gz, du int32
	var aF, gA, gB, dv, gC, ad, gD, dw, gE, bL, i, gF, gG, gH, aG, dx int32
	var dy, ae, dz, e, aH, d, dA, gI, gJ, gK, bM, gL, gM, af, gN, aI int32
	var gO, aJ, gP, dB, aK, gQ, bN, E, dC, dD, dE, dF, bO, dG, dH, dI int32
	var bP, dJ, dK, gR, ag, bQ, dL, q, aL, gS, aM, bR, aN, gT, aO, bS int32
	var aP, gU, dM, aQ, bT, aR, gV, dN, v, w, ah, gW, aS, bU, gX, dO int32
	var dP, dQ, dR, bV, dS, bW, F, G, aT, dT, gY, dU, dV, aU, ai, dW int32
	var aV, aW, dX, gZ, g0, g1, dY, dZ, j, d0, d1, d2, d3, bX, aX, bY int32
	var bZ, d4, d5, b0, d6, d7, d8, d9, ea, eb, g2, ec, g3, aY, g4, aZ int32
	var g5, ed, a0, g6, b1, H, ee, ef, eg, eh, b2, ei, ej, ek, b3, el int32
	var em, g7, aj, en, a1, eo, ep, g8, a2, g9, ha, hb, eq, er, a3, es int32
	var b4, et, b5, eu, b6, b7, ev, ew, ex, hc, hd, he, ey, ez, hf, eA int32
	var x, eB, b8, hg, hh, hi, b9, eC, ca, hj, eD, hk, eE, eF, eG, hl int32
	var eH, hm, hn, ho, hp, cb, hq, hr, eI, hs, ht, hu, hv, a4, o, hw int32
	var hx, eJ, f, l, hy, a5, hz, a6, hA, eK, a7, hB, cc, I, eL, eM int32
	var eN, eO, cd, eP, eQ, eR, ce, eS, eT, hC, ak, J, al, hD, eU, hE int32
	var eV, hF, a8, hG, a9, hH, eW, ba, hI, cf, K, eX, eY, eZ, e0, cg int32
	var e1, e2, e3, ch, e4, e5, hJ, am, y, e6, bb, hK, hL, an, bc, hM int32
	var hN, hO, e7, hP, e8, hQ, e9, fa, bd, hR, hS, L, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, fb, fc, n, ci, ao, p, fd, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, r, fe, N, ia, ff, cj, ib, fg, ck, ic, fh, cl int32
	var id, fi, cm, ie, fj, cn, ig, fk, fl, ih, co, fm, ii, fn, fo, be int32
	var ij, cp, ik, il, ap, im, in, io, ip, iq, ir, is, aq, it, iu, iv int32
	var iw, ix, bf, iy, fp, iz, iA, fq, fr, cq, cr, fs, iB, iC, O, ft int32
	var iD, iE, bg, iF, iG, fu, iH, ar, fv, fw, fx, fy, fz, fA, fB, iI int32
	var fC int32
	_, _, _, _ = fW, hW, h0, ip
	s = 0
	fD = m.G0
	c = fD - 48
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cs
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bh-4) <= 4294967292 {
		goto ag
	}
	bi = l0 + 48
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fF == 6 {
		goto ah
	}
	ct = 1
	cu = c + 16
	m.StepsLeft = b - 1
	fG = Fn2829(m, bi, cu, ct)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG != 0 {
		cv = cu
		goto D
	}
	fv = 4
	fw = bi
	fx = ct
ai:
	fy = fv
	fz = 9
	fA = fw
	fB = fx
aj:
	m.StepsLeft = b - 1
	Fn2807(m, fz, fB, 0, fy, fA)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ag:
	m.StepsLeft = b - 1
	Fn2806(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE == 0 {
		fy = s
		fz = cs
		fA = s
		fB = s
		goto aj
	}
a:
	m.StepsLeft = b
	return
D:
	P = *(*int32)(unsafe.Add(a, uint32(cv)))
	bj = 1
	if bh == bj {
		goto ak
	}
	bk = l0 - -64
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if fI != 7 {
		goto al
	}
	if bh != 3 {
		R = bk
		bl = bj
		bm = s
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if fJ != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4338(m, Q+8)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 1
an:
	R = bk
	bl = 0
	bm = l0 + 80
E:
	fM = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if fM != 7 {
		goto ao
	}
ap:
	cw = *(*int32)(unsafe.Add(a, _consts[16]))
	fR = *(*int32)(unsafe.Add(a, _consts[17]))
	S = *(*int32)(unsafe.Add(a, uint32(fR)+196))
	bn = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bn+(cx|fS)<<2)))
	if cy == -1 {
		goto F
	}
	bo = cy + bn
	cz = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if cz == S {
		bq = bo
		goto G
	}
	as = bo
	at = cz
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if base.B2i32(at == 0)|base.B2i32(fT != cx) != 0 {
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cA != fU {
		goto H
	}
	m.StepsLeft = b - 1
	fV = Fn6131(m, at+16, S+16, cA)
	a = m.M
	b = m.StepsLeft
	if fV == 0 {
		bq = as
		goto G
	}
H:
	cB = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if cB == -1 {
		goto F
	}
	bp = cB + bn
	cC = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if cC != S {
		as = bp
		at = cC
		goto aq
	}
	bq = bp
G:
	T = bq
ar:
	if T != 0 {
		goto as
	}
at:
	fW = 11252608
	fX = *(*int32)(unsafe.Add(a, _consts[17]))
	U = *(*int32)(unsafe.Add(a, uint32(fX)+196))
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	cG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fY = *(*int32)(unsafe.Add(a, _consts[19]))
	cH = *(*int32)(unsafe.Add(a, uint32(br+(cG|fY)<<2)))
	if cH == -1 {
		goto I
	}
	bs = cH + br
	cI = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if cI == U {
		bu = bs
		goto J
	}
	au = bs
	av = cI
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if base.B2i32(av == 0)|base.B2i32(fZ != cG) != 0 {
		goto K
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(av)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if cJ != f0 {
		goto K
	}
	m.StepsLeft = b - 1
	f1 = Fn6131(m, av+16, U+16, cJ)
	a = m.M
	b = m.StepsLeft
	if f1 == 0 {
		bu = au
		goto J
	}
K:
	cK = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cK == -1 {
		goto I
	}
	bt = cK + br
	cL = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if cL != U {
		au = bt
		av = cL
		goto au
	}
	bu = bt
J:
	V = bu
av:
	if V == 0 {
		goto w
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if cM != 12 {
		W = V
		aw = cM
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+8)))
	if cO == 0 {
		goto w
	}
	W = cN
	aw = cO
x:
	if aw != 7 {
		goto aw
	}
	z = P + 16
	cP = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(W)))
	A = *(*int32)(unsafe.Add(a, uint32(f2)+24))
	m.StepsLeft = b - 1
	h = Fn4613(m, 4, A+1, cP)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	X = f5
	bw = f6
	ax = cP
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw != 0 {
		goto ay
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(h+A<<2))) = bx
	if z&3 == bx {
		B = z
		goto f
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if f8 == 0 {
		goto az
	}
	ay = P + 17
	if ay&3 == 0 {
		B = ay
		goto f
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if f9 == 0 {
		Y = ay
		goto g
	}
	az = P + 18
	if az&3 == 0 {
		B = az
		goto f
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if ga == 0 {
		Y = az
		goto g
	}
	aA = P + 19
	if aA&3 == 0 {
		B = aA
		goto f
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if gb == 0 {
		Y = aA
		goto g
	}
	by = P + 20
	if by&3 != 0 {
		Y = by
		goto g
	}
	B = by
f:
	cS = B - 5
	cT = B - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 4
	cV = cS + cU
	bz = cT + cU
	cW = *(*int32)(unsafe.Add(a, uint32(bz)))
	cX = -2139062144
	if (16843008-cW|cW)&cX == cX {
		cS = cV
		cT = bz
		goto aA
	}
	cY = cV
	bA = bz
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 1
	c0 = cY + cZ
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if gc != 0 {
		cY = c0
		bA = bA + cZ
		goto aB
	}
	Y = c0
g:
	c1 = Y - z
aC:
	bB = c1
	bC = z
	t = bx
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	aB = Fn4613(m, 12, t, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	bD = t * 12
	if bD != 0 {
		goto aF
	}
aG:
	Z = aB
	u = z
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	c5 = 255
	if base.B2i32(25 < uint32((bE&-33-65)&c5))&base.B2i32(10 <= uint32((bE-48)&c5)) == 0 {
		goto aI
	}
	if R == 0 {
		goto aJ
	}
	gf = *(*int32)(unsafe.Add(a, uint32(R)))
	c9 = *(*int32)(unsafe.Add(a, uint32(gf)+24))
	m.StepsLeft = b - 1
	da = Fn4615(m, aB, 12, t+c9+1, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	db = 12
	dc = da + t*db
	dd = c9 * db
	if dd != 0 {
		goto aK
	}
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	gh = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	g = dc
	bH = gj
	aa = gi
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == 0 {
		bL = g
		i = da
		goto L
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if de != 6 {
		goto aN
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aa)))
	C = 0
	dg = gl
aO:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	m.StepsLeft = b - 1
	k = Fn4619(m, dg+16)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	if k&3 == 0 {
		D = k
		goto h
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gn == 0 {
		goto aP
	}
	aC = k + 1
	if aC&3 == 0 {
		D = aC
		goto h
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if gp == 0 {
		ab = aC
		goto i
	}
	aD = k + 2
	if aD&3 == 0 {
		D = aD
		goto h
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gq == 0 {
		ab = aD
		goto i
	}
	dh = 3
	aE = k + dh
	if aE&dh == 0 {
		D = aE
		goto h
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if gr == 0 {
		ab = aE
		goto i
	}
	bI = k + 4
	if bI&3 != 0 {
		ab = bI
		goto i
	}
	D = bI
h:
	di = D - 5
	dj = D - 4
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = 4
	dl = di + dk
	bJ = dj + dk
	dm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dn = -2139062144
	if (16843008-dm|dm)&dn == dn {
		di = dl
		dj = bJ
		goto aQ
	}
	do = dl
	bK = bJ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = 1
	dq = do + dp
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gs != 0 {
		do = dq
		bK = bK + dp
		goto aR
	}
	ab = dq
i:
	ac = ab - k
aS:
	if ac == 0 {
		goto j
	}
	dr = ac + k - 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if gt != 58 {
		goto j
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gu + ds
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(gv)
	if ac == ds {
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dt = gw + ac - 2
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gx != 58 {
		goto j
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gy + 1
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(gz)
j:
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(du)
	aF = g + 12
	if C == du {
		ad = aF
		goto k
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if gA&64 != 0 {
		ad = aF
		goto k
	}
	gB = *(*int32)(unsafe.Add(a, uint32(C)))
	dv = gB - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dv
	if dv != 0 {
		ad = aF
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, C)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	ad = aF
k:
	g = ad
	bH = bH - 1
	aa = aa + (gh<<1&8 ^ 24)
	goto aM
ah:
	cv = bi
	goto D
ak:
	R = 0
	bl = bj
	bm = s
	goto E
al:
	fv = 6
	fw = bk
	fx = 2
	goto ai
am:
	m.StepsLeft = b - 1
	Fn2897(m, Q, 1)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto an
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
ao:
	fN = *(*int32)(unsafe.Add(a, _consts[17]))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+288))
	m.StepsLeft = b - 1
	fP = Fn4175(m, fO)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		goto w
	}
	goto ap
F:
	T = 0
	goto ar
as:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if cD != 12 {
		W = T
		aw = cD
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+8)))
	if cF != 0 {
		W = cE
		aw = cF
		goto x
	}
	goto at
I:
	V = 0
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
c:
	X = X + (f4<<1&8 ^ 24)
	bw = bw - 1
	ax = ar
	goto ax
M:
	m.StepsLeft = b - 1
	iD = Fn4619(m, ft+16)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+ax<<2))) = iD
	bg = ax + 1
	if O == 0 {
		ar = bg
		goto c
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if iF&64 != 0 {
		ar = bg
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(O)))
	fu = iG - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = fu
	if fu != 0 {
		ar = bg
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, O)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ar = bg
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(bL)+4)) = 0
	gF = 45
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(gF)
	m.StepsLeft = b - 1
	gG = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = gG
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = -1
	*(*int32)(unsafe.Add(a, _consts[20])) = aG
	dx = *(*int32)(unsafe.Add(a, _consts[21]))
	dy = 0
	ae = c + 40
	if base.B2i32(dx == dy)|base.B2i32(dx == ae) == dy {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, _consts[21])) = ae
	e = c + 36
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if A <= aH {
		a4 = aG
		goto y
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+aH<<2)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gI = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if gI == 0 {
		goto aV
	}
	if dA != 45 {
		goto O
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gL != 45 {
		goto O
	}
aW:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if gM == 0 {
		goto aX
	}
	af = d + 2
	if d&3 == 0 {
		E = d
		goto l
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gN == 0 {
		goto aY
	}
	aI = d + 1
	if aI&3 == 0 {
		E = aI
		goto l
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if gO == 0 {
		ag = aI
		goto m
	}
	aJ = d + 2
	if aJ&3 == 0 {
		E = aJ
		goto l
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gP == 0 {
		ag = aJ
		goto m
	}
	dB = 3
	aK = d + dB
	if aK&dB == 0 {
		E = aK
		goto l
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if gQ == 0 {
		ag = aK
		goto m
	}
	bN = d + 4
	if bN&3 != 0 {
		ag = bN
		goto m
	}
	E = bN
l:
	dC = E - 5
	dD = E - 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 4
	dF = dC + dE
	bO = dD + dE
	dG = *(*int32)(unsafe.Add(a, uint32(bO)))
	dH = -2139062144
	if (16843008-dG|dG)&dH == dH {
		dC = dF
		dD = bO
		goto aZ
	}
	dI = dF
	bP = bO
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = 1
	dK = dI + dJ
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if gR != 0 {
		dI = dK
		bP = bP + dJ
		goto a0
	}
	ag = dK
m:
	bQ = ag - d
a1:
	dL = 3
	q = bQ - dL
	aL = 0
	if base.B2i32(af&dL == aL)|base.B2i32(q == aL) == aL {
		goto a2
	}
	v = af
	w = q
	ah = base.B2i32(q != aL)
n:
	if ah == 0 {
		goto P
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(61 == gW)|base.B2i32(uint32(w) < 4) == 0 {
		goto a3
	}
	dS = v
	bW = w
a4:
	if bW == 0 {
		goto P
	}
	F = dS
	G = bW
d:
	aT = F
	dT = G
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if 61 == gY {
		goto a6
	}
	dU = 1
	dV = dT - dU
	if dV != 0 {
		aT = aT + dU
		dT = dV
		goto a5
	}
P:
	aU = 0
a7:
	if aU != 0 {
		goto a8
	}
	ai = bQ - 2
a9:
	if aU != 0 {
		goto ba
	}
	dW = 2
bb:
	aV = -1
	aW = i
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = aV + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = dX
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gZ == 45 {
		goto bd
	}
	j = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if j == 0 {
		goto z
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	d1 = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(h+d0<<(uint(d1)%32))))
	if ai == 0 {
		goto be
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+d1))))
	if d3 == 0 {
		goto bf
	}
	bX = d2 + 3
	aX = j
	bY = ai - 1
	bZ = d3
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 0
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if base.B2i32(bY == d4)|(base.B2i32(bZ != d5)|base.B2i32(d5 == d4)) != 0 {
		d8 = aX
		d9 = bZ
		goto bh
	}
	b0 = 1
	d6 = aX + b0
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if d7 != 0 {
		bX = bX + b0
		aX = d6
		bY = bY - b0
		bZ = d7
		goto bg
	}
	d8 = d6
	d9 = 0
bh:
	ea = d8
	eb = d9
bi:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	ec = eb - g2
bj:
	if ec != 0 {
		goto z
	}
	if j&3 == 0 {
		H = j
		goto o
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g3 == 0 {
		goto bk
	}
	aY = j + 1
	if aY&3 == 0 {
		H = aY
		goto o
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if g4 == 0 {
		aj = aY
		goto p
	}
	aZ = j + 2
	if aZ&3 == 0 {
		H = aZ
		goto o
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if g5 == 0 {
		aj = aZ
		goto p
	}
	ed = 3
	a0 = j + ed
	if a0&ed == 0 {
		H = a0
		goto o
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if g6 == 0 {
		aj = a0
		goto p
	}
	b1 = j + 4
	if b1&3 != 0 {
		aj = b1
		goto p
	}
	H = b1
o:
	ee = H - 5
	ef = H - 4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 4
	eh = ee + eg
	b2 = ef + eg
	ei = *(*int32)(unsafe.Add(a, uint32(b2)))
	ej = -2139062144
	if (16843008-ei|ei)&ej == ej {
		ee = eh
		ef = b2
		goto bl
	}
	ek = eh
	b3 = b2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 1
	em = ek + el
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if g7 != 0 {
		ek = em
		b3 = b3 + el
		goto bm
	}
	aj = em
p:
	en = aj - j
bn:
	if en != ai {
		goto z
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(a1)
	*(*int32)(unsafe.Add(a, _consts[23])) = a1
	eo = ai + dW
	ep = aV + 1
	if aV <= -2 {
		a3 = a1
		es = eo
		b4 = ep
		goto Q
	}
	eA = ep
	x = d0
	eB = a1
	b8 = eo
bo:
	hg = *(*int32)(unsafe.Add(a, uint32(i+eA*12)+4))
	if hg != 0 {
		goto bp
	}
	if b8 < 2 {
		goto R
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+x<<2)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if hq == 45 {
		goto bq
	}
br:
	eI = eB + 1
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(cb+eI))))
	if hs == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = eI
S:
	hu = *(*int32)(unsafe.Add(a, _consts[20]))
	hv = int32(*(*int8)(unsafe.Add(a, uint32(i+hu*12))))
	a4 = hv
y:
	o = a4
b:
	switch o + 2 {
	case 0:
		goto N
	case 1:
		goto bt
	case 2:
		goto bu
	default:
	}
	if o == 1 {
		goto bv
	}
	eJ = o
bw:
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(eJ)
	f = c + 46
bx:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l != 0 {
		goto by
	}
	eV = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eV
	if f&3 == 0 {
		K = f
		goto q
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hF == 0 {
		goto bA
	}
	a8 = f + 1
	if a8&3 == 0 {
		K = a8
		goto q
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if hG == 0 {
		am = a8
		goto r
	}
	a9 = f + 2
	if a9&3 == 0 {
		K = a9
		goto q
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hH == 0 {
		am = a9
		goto r
	}
	eW = 3
	ba = f + eW
	if ba&eW == 0 {
		K = ba
		goto q
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hI == 0 {
		am = ba
		goto r
	}
	cf = f + 4
	if cf&3 != 0 {
		am = cf
		goto r
	}
	K = cf
q:
	eX = K - 5
	eY = K - 4
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = 4
	e0 = eX + eZ
	cg = eY + eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	e2 = -2139062144
	if (16843008-e1|e1)&e2 == e2 {
		eX = e0
		eY = cg
		goto bB
	}
	e3 = e0
	ch = cg
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = 1
	e5 = e3 + e4
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if hJ != 0 {
		e3 = e5
		ch = ch + e4
		goto bC
	}
	am = e5
r:
	y = am - f
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(e6 == 48)&base.B2i32(1 < uint32(y))|base.B2i32(57 < base.I32_extend8_s(e6)) != 0 {
		goto T
	}
	bb = 0
	m.StepsLeft = b - 1
	hK = Fn4343(m, f, y, c+12, bb, bb, bb, bb)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if hK != 4 {
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if hM&4 != 0 {
		goto bE
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	e9 = e8 + (hQ|bc)<<2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if fa == -1 {
		goto A
	}
	bd = fa + e8
	hR = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if bc == hR {
		goto bG
	}
bH:
	e9 = bd + 12
	goto bF
aJ:
	m.StepsLeft = b - 1
	dw = Fn4611(m, aB, bD+12)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	bL = dw + t*12
	i = dw
	goto L
bI:
	gD = *(*int32)(unsafe.Add(a, uint32(X)))
	O = 0
	ft = gD
	goto M
ay:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(X+8))))
	if cQ == 6 {
		goto bI
	}
	if cQ == 0 {
		ar = ax
		goto c
	}
	m.StepsLeft = b - 1
	cR = Fn4361(m, X)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	O = cR
	ft = cR
	goto M
az:
	c1 = 0
	goto aC
aE:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	c3 = 255
	c4 = 1
	bB = bB - c4
	bC = bC + c4
	t = t + (base.B2i32(uint32((c2-48)&c3) < 10) | base.B2i32(uint32((c2&223-65)&c3) < 26))
	goto aD
aF:
	base.MemoryFill(m, aB, int32(0), bD)
	goto aG
aI:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bE)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = 0
	c7 = Z + 4
	c8 = 58
	*(*int32)(unsafe.Add(a, uint32(c7))) = base.B2i32(c6 == c8)
	if c6 != c8 {
		bF = u + 1
		goto U
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if ge != 58 {
		bF = u + 2
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = 2
	bF = u + 3
U:
	Z = Z + 12
	u = bF
	goto aH
aK:
	base.MemoryFill(m, dc, int32(0), dd)
	goto aL
aN:
	if de == 0 {
		ad = g
		goto k
	}
	m.StepsLeft = b - 1
	df = Fn4361(m, aa)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	C = df
	dg = df
	goto aO
aP:
	ac = 0
	goto aS
bt:
	if bl != 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bm)))
	it = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if it != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn4338(m, aq+8)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 4
	ix = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ix
V:
	if i == 0 {
		goto W
	}
	bf = i
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if iy == 45 {
		goto W
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	if fp != 0 {
		goto bL
	}
bM:
	bf = bf + 12
	goto bK
bu:
	hw = *(*int32)(unsafe.Add(a, _consts[20]))
	hx = *(*int32)(unsafe.Add(a, uint32(i+hw*12)+8))
	f = hx
	goto bx
aT:
	dz = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(dz)
	*(*int32)(unsafe.Add(a, _consts[23])) = dz
	goto aU
Q:
	et = 12
	b5 = b4*et + i + et
	eu = b4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = eu + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ev = *(*int32)(unsafe.Add(a, uint32(h+b7<<2)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if ew == 45 {
		goto bO
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(ev+a3))))
	if hf != ew {
		b5 = b5 + 12
		eu = b6
		goto bN
	}
	eA = b6
	x = b7
	eB = a3
	b8 = es
	goto bo
X:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+a2))))
	if g9 == 58 {
		goto bP
	}
	a3 = a2
	es = a2 + 1
	b4 = -1
	goto Q
O:
	g8 = *(*int32)(unsafe.Add(a, _consts[23]))
	a2 = g8
	goto X
aV:
	if dA != 45 {
		a4 = aG
		goto y
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gJ == 0 {
		a4 = aG
		goto y
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gK == 45 {
		goto aW
	}
	bM = 1
	*(*int32)(unsafe.Add(a, _consts[23])) = bM
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(bM)
	a2 = bM
	goto X
aX:
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
	o = -1
	goto b
aY:
	bQ = 0
	goto a1
a2:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if gS == 61 {
		goto bQ
	}
	aM = q - 1
	bR = 0
	fC = 3
	aN = d + fC
	if base.B2i32(aN&fC == bR)|base.B2i32(aM == bR) != 0 {
		v = aN
		w = aM
		ah = base.B2i32(aM != bR)
		goto n
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gT == 61 {
		F = aN
		G = aM
		goto d
	}
	aO = q - 2
	bS = 0
	aP = d + 4
	if base.B2i32(aP&3 == bS)|base.B2i32(aO == bS) != 0 {
		v = aP
		w = aO
		ah = base.B2i32(aO != bS)
		goto n
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if gU == 61 {
		F = aP
		G = aO
		goto d
	}
	dM = 3
	aQ = q - dM
	bT = 0
	aR = d + 5
	if base.B2i32(aR&dM == bT)|base.B2i32(aQ == bT) != 0 {
		v = aR
		w = aQ
		ah = base.B2i32(aQ != bT)
		goto n
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if gV == 61 {
		F = aR
		G = aQ
		goto d
	}
	dN = q - 4
	v = d + 6
	w = dN
	ah = base.B2i32(dN != 0)
	goto n
bQ:
	F = af
	G = q
	goto d
a3:
	aS = v
	bU = w
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aS)))
	dO = gX ^ 1027423549
	dP = -2139062144
	if (16843008-dO|dO)&dP != dP {
		F = aS
		G = bU
		goto d
	}
	dQ = 4
	dR = aS + dQ
	bV = bU - dQ
	if 3 < uint32(bV) {
		aS = dR
		bU = bV
		goto bR
	}
	dS = dR
	bW = bV
	goto a4
a6:
	aU = aT
	goto a7
a8:
	ai = aU - af
	goto a9
ba:
	dW = 3
	goto bb
bd:
	g0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g0 + 1
	g1 = m.G0
	dY = 48
	dZ = g1 - dY
	m.G0 = dZ
	m.G0 = dZ + dY
	o = -2
	goto b
z:
	aV = dX
	aW = aW + 12
	goto bc
be:
	ec = 0
	goto bj
bf:
	ea = j
	eb = 0
	goto bi
bk:
	en = 0
	goto bn
bP:
	ha = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(ha)
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
	hb = m.G0
	eq = 48
	er = hb - eq
	m.G0 = er
	m.G0 = er + eq
	o = -2
	goto b
bO:
	ex = a3 + 1
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ev+ex))))
	if hc == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = ex
bT:
	he = m.G0
	ey = 48
	ez = he - ey
	m.G0 = ez
	m.G0 = ez + ey
	o = -2
	goto b
bS:
	hd = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(e))) = b7 + 1
	goto bT
bp:
	hh = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(hh)
	hi = *(*int32)(unsafe.Add(a, uint32(h+x<<2)))
	b9 = hi + b8
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eC != 61 {
		goto bU
	}
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + eH
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hm + eH
s:
	ho = *(*int32)(unsafe.Add(a, _consts[20]))
	hp = int32(*(*int8)(unsafe.Add(a, uint32(i+ho*12))))
	o = hp
	goto b
bV:
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hn + 1
	goto s
bU:
	if eC != 0 {
		goto bV
	}
	ca = x + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	hj = *(*int32)(unsafe.Add(a, _consts[20]))
	eD = *(*int32)(unsafe.Add(a, uint32(i+hj*12)+4))
	if ca == A {
		goto bW
	}
	if eD != 1 {
		goto s
	}
	eG = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = x + eG
	hl = *(*int32)(unsafe.Add(a, uint32(h+ca<<(uint(eG)%32))))
	*(*int32)(unsafe.Add(a, uint32(ae))) = hl
	goto s
bW:
	if eD != 1 {
		goto s
	}
	hk = m.G0
	eE = 48
	eF = hk - eE
	m.G0 = eF
	m.G0 = eF + eE
	o = -2
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	goto S
bq:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+1)))
	if hr == 45 {
		goto R
	}
	goto br
bs:
	ht = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(ht)
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	goto S
bv:
	eJ = 45
	goto bw
by:
	if l&3 == 0 {
		I = l
		goto t
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if hy == 0 {
		goto bX
	}
	a5 = l + 1
	if a5&3 == 0 {
		I = a5
		goto t
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if hz == 0 {
		ak = a5
		goto u
	}
	a6 = l + 2
	if a6&3 == 0 {
		I = a6
		goto t
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if hA == 0 {
		ak = a6
		goto u
	}
	eK = 3
	a7 = l + eK
	if a7&eK == 0 {
		I = a7
		goto t
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if hB == 0 {
		ak = a7
		goto u
	}
	cc = l + 4
	if cc&3 != 0 {
		ak = cc
		goto u
	}
	I = cc
t:
	eL = I - 5
	eM = I - 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 4
	eO = eL + eN
	cd = eM + eN
	eP = *(*int32)(unsafe.Add(a, uint32(cd)))
	eQ = -2139062144
	if (16843008-eP|eP)&eQ == eQ {
		eL = eO
		eM = cd
		goto bY
	}
	eR = eO
	ce = cd
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 1
	eT = eR + eS
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if hC != 0 {
		eR = eT
		ce = ce + eS
		goto bZ
	}
	ak = eT
u:
	J = ak - l
b0:
	m.StepsLeft = b - 1
	al = Fn4609(m, J&-8+24)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 94489280513
	eU = al + 16
	if J != 0 {
		goto b1
	}
b2:
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(J+eU))) = uint8(hE)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	eV = 262
	goto bz
bX:
	J = 0
	goto b0
b1:
	base.MemoryCopy(m, eU, l, J)
	goto b2
bA:
	y = 0
	goto bD
v:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto N
T:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fc = 0
	n = 5381
	ci = fc
	ao = fc
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = f + ci
	fd = y + ao
	if 8 <= uint32(fd) {
		goto b4
	}
	N = f - ao
	switch fd - 1 {
	case 0:
		goto b5
	case 1:
		fj = n
		cn = N
		goto Y
	case 2:
		goto b6
	case 3:
		fh = n
		cl = N
		goto Z
	case 4:
		goto b7
	case 5:
		ff = n
		cj = N
		goto aa
	case 6:
		goto b8
	default:
		co = n
	}
b9:
	fm = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	fn = fm + (ii|co)<<2
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo == -1 {
		goto cb
	}
	be = fo + fm
	ij = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if ij != co|-2147483648 {
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if cp == 0 {
		goto B
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if ik != y {
		goto B
	}
	m.StepsLeft = b - 1
	il = Fn6131(m, cp+16, f, y)
	a = m.M
	b = m.StepsLeft
	if il == 0 {
		ap = be
		goto ab
	}
B:
	fn = be + 12
	goto ca
cc:
	if L != 0 {
		goto cd
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l1)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	h0 = Fn4467(m, hY, hZ, c+16)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto v
C:
	goto cc
A:
	L = 0
	goto C
bE:
	hN = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if uint32(hN) <= uint32(bc) {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(an)+16))
	e7 = hO + bc<<4
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+8)))
	if hP != 0 {
		L = e7
		goto C
	}
	goto A
bG:
	hS = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if hS == 0 {
		L = bd
		goto C
	}
	goto bH
cd:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if hT != 7 {
		goto ce
	}
cf:
	hV = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	hW = Fn4465(m, hV, c+16)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto v
ce:
	m.StepsLeft = b - 1
	Fn4359(m, L)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto cf
cg:
	if ap != 0 {
		goto ch
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4458(m, ir, f, y, c+16)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto v
b4:
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(p+7))))
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(p+6))))
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(p+5))))
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(p+4))))
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(p+3))))
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	r = 33
	fe = 8
	n = h2 + (h3+(h4+(h5+(h6+(h7+(h8+(h9+n*r)*r)*r)*r)*r)*r)*r)*r
	ci = ci + fe
	ao = ao - fe
	goto b3
ac:
	ih = int32(*(*int8)(unsafe.Add(a, uint32(fl))))
	co = ih + fk*33
	goto b9
Y:
	ig = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	fk = ig + fj*33
	fl = cn + 1
	goto ac
ad:
	ie = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	fj = ie + fi*33
	cn = cm + 1
	goto Y
Z:
	id = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	fi = id + fh*33
	cm = cl + 1
	goto ad
ae:
	ic = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	fh = ic + fg*33
	cl = ck + 1
	goto Z
aa:
	ib = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	fg = ib + ff*33
	ck = cj + 1
	goto ae
b8:
	ia = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	ff = ia + n*33
	cj = f - ao + 1
	goto aa
b5:
	fk = n
	fl = N
	goto ac
b6:
	fi = n
	cm = N
	goto ad
b7:
	fg = n
	ck = N
	goto ae
ab:
	goto cg
cb:
	ap = 0
	goto ab
ch:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if im != 7 {
		goto ci
	}
cj:
	io = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	ip = Fn4465(m, io, c+16)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto v
ci:
	m.StepsLeft = b - 1
	Fn4359(m, ap)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto cj
bJ:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn2897(m, aq, iu)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	fq = 0
	if fq < A {
		goto ck
	}
	fr = fq
cl:
	cq = fr
	cr = h
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto e
bL:
	m.StepsLeft = b - 1
	Fn4610(m, fp)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto bM
ck:
	fr = A
	goto cl
cn:
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if fs != 0 {
		goto co
	}
af:
	cq = cq - 1
	cr = cr + 4
	goto cm
co:
	m.StepsLeft = b - 1
	Fn4610(m, fs)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto af
	goto af
}
func Fn2446(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, X, Y, bk, Z, f, bl, aa, bm, bn, bo, bp, bq, ab, br, bs int32
	var ac, bt, bu, bv, bw, bx, ad, ae, by, bz, bA, af, ag, ah, bB, bC int32
	var bD, bE, bF, bG, ai, bH, bI, bJ, aj, c, d, ak, bK, bL, bM, bN int32
	var bO, al, bP, bQ, bR, bS, bT, am, bU, bV, bW, y, an, bX, ao, ap int32
	var z, bY, bZ, b0, b1, b2, b3, b4, r, b5, b6, l, b7, aq, A, b8 int32
	var j, ar, b9, ca, B, C, cb, as, D, at, s, t, cc, au, cd, ce int32
	var av, E, aw, F, G, H, cf, ax, cg, ay, ch, ci, cj, ck, az, I int32
	var J, aA, aB, aC, K, u, L, cl, N, aD, aE, aF, aG, cm, aH, aI int32
	var cn, co, e, O, aJ, aK, cp, aL, cq, cr, cs, ct, cu, cv, aM, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var aN, cN, aO, aP, cO, aQ, cP, cQ, cR, aR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, P, c2, c3, c4, p, Q, c5, c6, c7, c8, c9, aS int32
	var da, db, dc, dd, aT, de, df, dg, dh, di, dj, dk, aU, dl, aV, dm int32
	var dn, do, dp, dq, dr, aW, ds, dt, du, aX, R, dv, aY, dw, v, dx int32
	var dy, aZ, n, dz, a0, k, g, S, T, w, dA, dB, a1, a2, U, dC int32
	var dD, dE, a3, dF, q, a4, a5, a6, a7, h, i, dG, dH, dI, dJ, dK int32
	var dL, a8, dM, a9, ba, bb, V, o, dN, dO, bc, dP, dQ, bd, dR, dS int32
	var be, dT, bf, bg, x, bh, bi, dU, W int32
	var dV, dW int64
	_ = b9
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bj != 1 {
		goto z
	}
A:
	m.StepsLeft = b
	return
z:
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	if X&1 != 0 {
		goto B
	}
	ab = X
C:
	if ab&4 == 0 {
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if br&4 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn89(m, 11249468, 1434, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bt = *(*int32)(unsafe.Add(a, _consts[26]))
	if ac != bt {
		goto D
	}
E:
	ad = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ad != ae {
		goto F
	}
	ag = ad
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, _consts[28]))
	if ah != bB {
		goto H
	}
	ai = ag
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bH | 33554432
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bJ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bI + base.B2i32(bJ != -1)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = aj
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(aj+ai*28) {
		goto K
	}
	aX = m.G0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = dw << 2
	if 32769 <= uint32(v) {
		goto L
	}
	aZ = aX - (v+15)&-16
	m.G0 = aZ
	n = aZ
M:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a0 = dz << 2
	if a0 != 0 {
		goto N
	}
O:
	k = aY - 1
	g = aY*28 + dv - 24
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = k + 1
	if S != 0 {
		goto Q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a5 < 2 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a7 = 12
	h = a6 + a5*a7 - a7
	i = a6
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(h) {
		goto S
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a9 = 12
	ba = dM*a9 - a9
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	V = ba
	o = bb
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ba+bb) <= uint32(o) {
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if uint32(dO) < uint32(dN) {
		goto U
	}
	bd = 12
	V = V - bd
	o = o + bd
	goto T
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Z = Y + bk*28
	f = Y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(f) < uint32(Z)) {
		bq = *(*int32)(unsafe.Add(a, _consts[24]))
		ab = bq
		goto C
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if bl != 101 {
		goto j
	}
	aa = f + 28
	if uint32(aa) < uint32(Z) {
		goto V
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bp)
j:
	f = f + 28
	goto i
V:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if bm != 101 {
		bo = *(*int32)(unsafe.Add(a, uint32(f)+48))
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = bo
		goto j
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bn)
	f = aa
	goto i
b:
	m.StepsLeft = b
	return
D:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	bv = Fn4611(m, bu, ac<<2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bv
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[26])) = bx
	goto E
F:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	bz = Fn4611(m, by, ae*28)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bz
	af = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[27])) = af
	ag = af
	goto G
H:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	bD = Fn4611(m, bC, ah<<4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[28])) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bD
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ai = bG
	goto I
K:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch d - 253 {
	case 0:
		goto W
	case 1, 2:
		goto X
	default:
	}
	ak = 2
	if base.B2i32(uint32(d-43) < uint32(ak))|base.B2i32(uint32(d-46) < uint32(ak)) != 0 {
		goto c
	}
	switch d - 62 {
	case 0:
		goto k
	case 1:
		goto a
	case 2:
		goto Y
	default:
	}
	switch d - 77 {
	case 0:
		goto c
	case 1:
		goto l
	default:
	}
	switch d - 107 {
	case 0:
		goto Z
	case 1, 2, 3:
		goto a
	case 4:
		goto k
	default:
	}
	switch d - 125 {
	case 0:
		goto c
	case 1:
		goto l
	default:
	}
	switch d - 151 {
	case 0:
		goto aa
	case 1:
		goto c
	default:
	}
	if uint32(d-187) < 2 {
		goto m
	}
	switch d - 195 {
	case 0:
		goto m
	case 1, 2:
		goto a
	case 3:
		goto c
	default:
	}
	if d == 42 {
		goto g
	}
	if d == 162 {
		goto ab
	}
	if base.B2i32(d == 169)|base.B2i32(d == 203) != 0 {
		goto c
	}
	if d != 208 {
		goto a
	}
c:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK + bL*28
a:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aS == 1 {
		goto ac
	}
	if aS&6 == 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (dc+dd)<<4 + 48
n:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aT == 1 {
		goto ad
	}
	if aT&6 == 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = (dg+dh)<<4 + 48
o:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if di&6 != 0 {
		goto ae
	}
af:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[30]))))
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aV+aU<<2)+2)))
	if dm&128 == 0 {
		goto p
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if uint32(do) <= uint32(dn) {
		goto p
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(dp)
	dW = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(dW, int64(32))
p:
	dr = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = 2
	ds = *(*int32)(unsafe.Add(a, uint32(aV+dl<<(uint(aW)%32))))
	m.StepsLeft = b - 1
	dt = Fn4079(m, ds, c)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(dr+dt<<(uint(aW)%32))))
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	c = c + 28
	goto J
m:
	cZ = *(*int32)(unsafe.Add(a, _consts[33]))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+120))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c0+c1<<4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	p = c3
	Q = c4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto ah
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c8 + c9*28 - c
	goto a
k:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if cX&1 == 0 {
		goto a
	}
	cY = 161
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cY)
	goto a
Z:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cU&1 != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cV + cW*28
	goto a
l:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS + cT*28 - c
	goto a
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = cN * 28
	aP = aN + aO
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aP-4))))
	if cO == 103 {
		goto ai
	}
	aQ = -28
aj:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aQ)+27)))
	if cP != 0 {
		goto ak
	}
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = cR
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aR + aO
	goto a
g:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cL + cM*28
	goto a
W:
	b4 = m.G0
	r = b4 - 16
	m.G0 = r
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = b5 + b6<<4
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = base.I32_div_s(c-b7, int32(28))
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	if A == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ar == 0 {
		goto am
	}
	B = ar
an:
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	as = *(*int32)(unsafe.Add(a, uint32(C+(cb|B)<<2)))
	if as == -1 {
		goto r
	}
	D = as + C
	at = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if at == j {
		F = D
		goto s
	}
	s = D
	t = at
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(cc != B) != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if au != cd {
		goto t
	}
	m.StepsLeft = b - 1
	ce = Fn6131(m, t+16, j+16, au)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		F = s
		goto s
	}
t:
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if av == -1 {
		goto r
	}
	E = av + C
	aw = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if aw != j {
		s = E
		t = aw
		goto ao
	}
	F = E
s:
	G = F
ap:
	if G == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if cf == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cg - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4610(m, ch)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	cj = *(*int32)(unsafe.Add(a, _consts[35]))
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	az = c + 16
	I = b8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(az)))
	if ck == J {
		goto ar
	}
	if J == -1 {
		goto as
	}
	aI = cj + J*20
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	az = aI + 12
	I = I + (cn^-1)>>31
	goto aq
X:
	bV = *(*int32)(unsafe.Add(a, _consts[35]))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = bW
	an = c + 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bV + bX*20
	if 2 <= y {
		goto au
	}
	if d == 254 {
		goto av
	}
	ap = 4
aw:
	z = *(*int32)(unsafe.Add(a, uint32(ao+ap)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bY&128 != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	b2 = 42
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3 + z*28
	goto a
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bS+bT<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bU + am*28
	goto a
Y:
	bM = *(*int32)(unsafe.Add(a, _consts[33]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+120))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = bN + bO<<4
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if bP != 11 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = (bQ + 7) & -8
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bR + 16
	goto a
au:
	y = y - 1
	an = ao + 12
	goto at
av:
	ap = 8
	goto aw
ax:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b0 = base.I32_div_s(c-bZ, int32(28))
	m.StepsLeft = b - 1
	Fn2448(m, l0, b0, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto ay
az:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if cG&128 == 0 {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cI = base.I32_div_s(c-cH, int32(28))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn2448(m, l0, cI, cJ)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	goto g
as:
	*(*int32)(unsafe.Add(a, _consts[33])) = l0
	cD = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, _consts[37])) = cE
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8499928, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[33])) = l0
	cz = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, _consts[37])) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cB + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8564104, r)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	b9 = Fn4509(m, j)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B = ca
	goto an
r:
	G = 0
	goto ap
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	co = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = co
	e = c - 28
	O = u
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto aC
	}
	m.G0 = r + 16
	goto az
v:
	goto aA
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = 0
	if aB < aA {
		goto aD
	}
	aC = aB
aE:
	K = aC
	u = I
	L = 12
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	N = cl + L
	aD = *(*int32)(unsafe.Add(a, uint32(N-12)))
	if uint32(aq) < uint32(aD) {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N-4)))
	aF = 0
	if base.B2i32(aE == aF)|base.B2i32(uint32(aE-1) <= uint32(aq)) == aF {
		goto aG
	}
	aH = u
aH:
	K = K - 1
	u = aH
	L = L + 16
	goto aF
aD:
	aC = aA
	goto aE
aG:
	aG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = u - (base.B2i32(uint32(aG) < uint32(aD)) | base.B2i32(uint32(cm) < uint32(aG)))
	goto aH
aC:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = -1
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aJ
	*(*int64)(unsafe.Add(a, uint32(e+8))) = -1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[30]))))
	aL = *(*int32)(unsafe.Add(a, _consts[31]))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aK<<2)+2)))
	if cq&128 == aJ {
		goto w
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if uint32(cs) <= uint32(cr) {
		goto w
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(ct)
	dV = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = base.I64_rotl(dV, int64(32))
w:
	cv = *(*int32)(unsafe.Add(a, _consts[32]))
	aM = 2
	cw = *(*int32)(unsafe.Add(a, uint32(aL+cp<<(uint(aM)%32))))
	m.StepsLeft = b - 1
	cx = Fn4079(m, cw, e)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(cv+cx<<(uint(aM)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	e = e - 28
	O = O - 1
	goto aB
ai:
	aQ = -56
	goto aj
ak:
	aR = aN
	goto al
ah:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if c5 != 0 {
		goto aI
	}
aJ:
	p = p + (c2<<1&8 ^ 24)
	Q = Q - 1
	goto ag
aI:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c6 + c7*28 - c
	goto aJ
ac:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = da + db<<4
	goto n
ad:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de + df<<4
	goto o
ae:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = (dj+dk)<<4 + 48
	goto af
L:
	m.StepsLeft = b - 1
	dx = Fn4609(m, v)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	n = dx
	goto M
N:
	base.MemoryFill(m, n, int32(255), a0)
	goto O
e:
	k = k - 1
	g = g - 28
	goto P
d:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(g+22))))
	if dS&6 == 0 {
		goto e
	}
	be = 4
	dT = *(*int32)(unsafe.Add(a, uint32(g+be)))
	bf = int32(uint32(dT)>>(uint(be)%32)) - R - 3
	bg = n + bf<<2
	x = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(bh != 126)&base.B2i32(bh != 78) == 0 {
		goto aK
	}
	if x != -1 {
		goto e
	}
	W = k
x:
	*(*int32)(unsafe.Add(a, uint32(bg))) = W
	goto e
aL:
	switch q - 98 {
	case 0, 3:
		goto d
	case 1, 2:
		goto aM
	default:
	}
	if base.B2i32(q == 48)|base.B2i32(q == 155) != 0 {
		goto d
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(a3))) = k - base.B2i32(q == 137)
	goto d
Q:
	T = g + 20
	w = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if w == 156 {
		goto e
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g+23))))
	if base.B2i32(dA&6 == 0)|base.B2i32(w == 55)|(base.B2i32(w == 72)|base.B2i32(w == 147)) != 0 {
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a1 = int32(uint32(dB)>>4) - R - 3
	a2 = n + a1<<2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	if U == -1 {
		goto y
	}
	if U != S {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(a2))) = -1
y:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g+21))))
	if dD&6 == 0 {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = n + (int32(uint32(dE)>>4)-R)<<2 - 12
	dF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if dF != -1 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a4 = q - 167
	if base.B2i32(30 < uint32(a4))|base.B2i32(int32(1)<<(uint(a4)%32)&1882193921 == 0) != 0 {
		goto aL
	}
	goto d
aN:
	m.StepsLeft = b - 1
	Fn2443(m, l0, a1, k, U)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	goto aO
f:
	if 32769 <= uint32(v) {
		goto aP
	}
aQ:
	m.G0 = aX
	goto A
S:
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	dI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dI
	dK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dK
	a8 = 12
	h = h - a8
	i = i + a8
	goto R
U:
	bc = 12
	dP = base.I32_div_s(V, bc)
	m.StepsLeft = b - 1
	Fn83(m, o, dP+1, bc, 1432, 1433)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	goto f
aP:
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	goto aQ
aK:
	if x == -1 {
		goto e
	}
	bi = -1
	if x == S {
		W = bi
		goto x
	}
	m.StepsLeft = b - 1
	Fn2443(m, l0, bf, k, x)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	W = bi
	goto x
}
func Fn2549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bY, c, e, bZ, A, b0, b1, b2, b3, aO, aP, b4, b5, T, U, b6 int32
	var aQ, V, aR, B, C, b7, aS, b8, b9, aT, W, aU, X, Y, ca, cb int32
	var Z, cc, q, r, aV, aW, aa, ab, aX, cd, aY, g, ce, aZ, D, a0 int32
	var a1, ac, cf, cg, E, a2, a3, ch, ci, ad, a4, a5, F, a6, a7, G int32
	var a8, ae, a9, k, ba, cj, bb, ck, cl, cm, af, bc, i, l, bd, H int32
	var ag, be, cn, co, I, J, cp, cq, ah, cr, bf, ai, aj, ak, bg, bh int32
	var bi, al, bj, am, cs, f, ct, bk, cu, cv, cw, bl, cx, cy, cz, o int32
	var bm, cA, cB, bn, cC, an, cD, bo, cE, ao, cF, cG, cH, cI, ap, cJ int32
	var cK, cL, aq, bp, cM, cN, cO, cP, cQ, K, bq, br, bs, cR, cS, L int32
	var cT, cU, cV, cW, ar, cX, bt, cY, p, h, as, bu, bv, bw, cZ, at int32
	var c0, c1, c2, c3, c4, au, bx, av, c5, by, c6, aw, c7, c8, c9, bz int32
	var bA, s, N, ax, da, bB, db, ay, dc, v, dd, az, bC, O, aA, aB int32
	var bD, de, df, aC, aD, dg, bE, aE, bF, P, Q, dh, bG, di, dj, bH int32
	var aF, bI, aG, w, dk, dl, aH, t, aI, bJ, dm, bK, dn, bL, do, dp int32
	var bM, bN, n, dq, bO, dr, ds, bP, dt, du, dv, dw, dx, bQ, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, bR, dH, dI, dJ, dK, dL, bS, aJ, x int32
	var aK, dM, dN, y, dO, dP, dQ, bT, R, S, dR, bU, dS, dT, dU, dV int32
	var dW, aL, dX, dY, dZ, bV, d0, d1, d2, bW, d3, z, d4, d5, d6, aM int32
	var d7, d8, aN, d9, u, ea, eb, ec, ed, ee, ef, bX, eg, eh, ei, j int32
	var d int32
	_, _, _ = b4, de, ed
	bY = m.G0
	c = bY - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto Q
	}
	A = 0
R:
	if l3 == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e != b0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = b1
	l = b2
S:
	if 16 <= i {
		goto T
	}
	if i < 0 {
		goto U
	}
	if i == 0 {
		v = l
		goto f
	}
	f = l
u:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if bk == 0 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cF = Fn2550(m, f, l1, bk, l0, l4)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto W
	}
	if l3 == 0 {
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, _consts[38]))
	if cN != 1426 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ao)+236))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	if cP != 1475 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	if cQ != 0 {
		goto e
	}
	K = 0
	bq = *(*int32)(unsafe.Add(a, _consts[39]))
	if bq == K {
		L = K
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if br == 0 {
		L = K
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+48))
	if bs == 0 {
		L = K
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	L = base.B2i32(cR == cS)
l:
	if L != 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+5)))
	if cV&16 != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cW | 8
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if ar == 0 {
		goto d
	}
	if base.B2i32(ar == 10)|base.B2i32(5 < uint32(l2))|(base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(ar == 8)) != 0 {
		j = l4
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bt = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1 + bt
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cX + bt
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8500187, c - -64)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	j = l4
c:
	d = j
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return d
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	A = base.B2i32(bZ == 0)
	goto R
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d4 | 1
	m.StepsLeft = b - 1
	Fn2555(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d6 & -2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if aM == 0 {
		goto X
	}
	if base.B2i32(aM == 10)|base.B2i32(5 < uint32(l2))|(base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(aM == 8)) != 0 {
		u = l4
		goto w
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + aN
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8 + aN
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8409898, c+aN)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	u = l4
w:
	if t != 0 {
		goto Y
	}
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = ef - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	if bX == 0 {
		goto aa
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eh&-1008 != 0 {
		j = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	j = u
	goto c
x:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + 1
	z = bW
	goto v
d:
	d = 11252440
	goto b
ab:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2554(m, d1, l1)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto d
m:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dM) < 1073741824 {
		goto y
	}
	if x != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	y = Fn75(m, l0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	if aK != 0 {
		goto z
	}
	if l2 == 3 {
		goto ae
	}
	R = 1
af:
	m.StepsLeft = b - 1
	S = Fn2546(m, y, l1)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if bU&R != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = R | bU
	m.StepsLeft = b - 1
	dS = Fn2549(m, y, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = dU & (R ^ -1)
	d = dS
	goto b
A:
	aJ = bS
	x = t
	aK = 0
	goto m
ag:
	if aI == 0 {
		goto ab
	}
	bS = bK
	goto A
ah:
	m.StepsLeft = b - 1
	n = Fn2546(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if bO&8 == 0 {
		goto ai
	}
	if bO&1 != 0 {
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+196))
	if dL != 0 {
		bW = n
		goto x
	}
g:
	bS = 11252440
	goto A
B:
	aJ = bM
	x = bN
	aK = 1
	goto m
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 3 {
		goto aj
	}
ak:
	bK = 11252440
	dn = *(*int32)(unsafe.Add(a, uint32(bJ)+196))
	if dn == 0 {
		bM = bK
		bN = t
		goto B
	}
	m.StepsLeft = b - 1
	bL = Fn2546(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dp&1 != 0 {
		goto ag
	}
	bW = bL
	goto x
o:
	t = aH
	aI = 1
	goto n
p:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bD == 0 {
		goto al
	}
	aC = bD
am:
	aD = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aD+(dg|aC)<<2)))
	if bE == -1 {
		goto C
	}
	aE = bE + aD
	bF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bF == l1 {
		aG = aE
		goto D
	}
	P = aE
	Q = bF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if base.B2i32(Q == 0)|base.B2i32(dh != aC) != 0 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bG != di {
		goto E
	}
	m.StepsLeft = b - 1
	dj = Fn6131(m, Q+16, l1+16, bG)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		aG = P
		goto D
	}
E:
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bH == -1 {
		goto C
	}
	aF = bH + aD
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if bI != l1 {
		P = aF
		Q = bI
		goto an
	}
	aG = aF
D:
	w = aG
ao:
	if w == 0 {
		aH = aA
		goto o
	}
	if l3 == 0 {
		d = w
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dl - w - 2
	d = w
	goto b
h:
	az = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bC == az {
		aH = az
		goto o
	}
	O = bC
	aA = az
	aB = l0 + 24
	goto p
q:
	if l3 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto h
f:
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	if dd != 0 {
		goto d
	}
	t = v
	aI = 0
	goto n
F:
	ay = 0
	if A == ay {
		v = ay
		goto f
	}
	m.StepsLeft = b - 1
	Fn2543(m, q, e, l1)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	v = ay
	goto f
r:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if da != 0 {
		d = s
		goto b
	}
	bB = 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if db&bB != 0 {
		aJ = s
		x = N
		aK = bB
		goto m
	}
	t = N
	aI = ax
	goto n
G:
	s = bz
	N = 0
	ax = bA
	goto r
H:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(int32(1)<<(uint(l2)%32)&38 == bu)|(base.B2i32(bv&7296 == bu)|base.B2i32(5 < uint32(l2))) != 0 {
		s = p
		N = h
		ax = as
		goto r
	}
	if bv&128 == 0 {
		goto ap
	}
aq:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bx == 8 {
		goto ar
	}
	aw = 11252440
	if base.B2i32(bx == 0)&base.B2i32(l2 == 5) != 0 {
		d = aw
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if c7&128 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn2931(m, h, 8392362)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = aw
	goto b
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if b3 != 0 {
		goto at
	}
au:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ca != 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cb == 0 {
		goto q
	}
	Z = 0
	if A == Z {
		v = Z
		goto f
	}
	m.StepsLeft = b - 1
	Fn2540(m)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	v = Z
	goto f
av:
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r&14 == 0 {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, _consts[40]))
	if aV == 0 {
		goto aw
	}
	g = aV
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ce == g {
		goto s
	}
	if r&8 != 0 {
		goto ay
	}
az:
	if r&4 != 0 {
		goto aA
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if g == 0 {
		goto aB
	}
	a4 = 1
	if ad == g {
		ae = a4
		goto I
	}
	a5 = ad
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if g != F {
		goto aD
	}
	a6 = 0
aE:
	if a6 != 0 {
		a5 = F
		goto aC
	}
	if F != 0 {
		ae = a4
		goto I
	}
	a7 = g
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if G != 0 {
		goto aG
	}
	a8 = 0
aH:
	if a8 != 0 {
		a7 = G
		goto aF
	}
	ae = base.B2i32(G != 0)
I:
	a9 = ae
aI:
	if a9 == 0 {
		goto F
	}
s:
	k = q
	ba = r
aJ:
	if ba&16 != 0 {
		goto aK
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cl != 0 {
		goto aL
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if cm&33554431 != 0 {
		goto aM
	}
	af = 0
aN:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if l3 != 0 {
		goto aO
	}
aP:
	i = bc
	l = af
	goto S
at:
	aO = e + 84
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aP == 0 {
		goto aQ
	}
	T = aP
aR:
	U = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(U+(b6|T)<<2)))
	if aQ == -1 {
		goto J
	}
	V = aQ + U
	aR = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aR == l1 {
		X = V
		goto K
	}
	B = V
	C = aR
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if base.B2i32(C == 0)|base.B2i32(b7 != T) != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS != b8 {
		goto L
	}
	m.StepsLeft = b - 1
	b9 = Fn6131(m, C+16, l1+16, aS)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		X = B
		goto K
	}
L:
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aT == -1 {
		goto J
	}
	W = aT + U
	aU = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aU != l1 {
		B = W
		C = aU
		goto aS
	}
	X = W
K:
	Y = X
aT:
	if Y != 0 {
		goto av
	}
	goto au
aQ:
	m.StepsLeft = b - 1
	b4 = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = b5
	goto aR
J:
	Y = 0
	goto aT
a:
	m.StepsLeft = b
	return 0
aw:
	aW = 11252760
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aa == 0 {
		goto aV
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto aW
	}
aX:
	aW = aa + 32
	goto aU
aY:
	g = aY
	goto ax
M:
	goto aY
aV:
	aY = 0
	goto M
aW:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aX|base.B2i32(cd != 1) != 0 {
		aY = aX
		goto M
	}
	goto aX
ay:
	if base.B2i32(g == 0)|base.B2i32(g == e) != 0 {
		goto i
	}
	aZ = e
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if g != D {
		goto a0
	}
	a0 = 0
a1:
	if a0 != 0 {
		aZ = D
		goto aZ
	}
	if D == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	a1 = Fn4428(m, g+84, l1)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(a1)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if cf&4 == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if cg == g {
		E = ac
		goto a2
	}
i:
	E = 0
a2:
	if E != 0 {
		goto a3
	}
a4:
	if r&1 != 0 {
		goto s
	}
	goto az
a0:
	a0 = D
	goto a1
a3:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a3 = 16
	if base.B2i32(a2&a3 == 0)|r&a3 != 0 {
		k = E
		ba = a2
		goto aJ
	}
	goto a4
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ch != e {
		goto q
	}
	goto F
aB:
	a9 = 0
	goto aI
aD:
	a6 = F
	goto aE
aG:
	a8 = base.B2i32(ad != G)
	goto aH
aK:
	if A == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l1 + bb
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cj + bb
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8514452, c+80)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto h
aL:
	if l3 == 0 {
		f = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	f = k
	goto u
aM:
	af = k
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto aP
T:
	bd = l0 + i
	if l != 0 {
		p = bd
		h = l
		as = i
		goto H
	}
	bz = bd
	bA = i
	goto G
U:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		aH = l
		goto o
	}
	ag = l0 + 24
	if i == -1 {
		O = H
		aA = l
		aB = ag
		goto p
	}
	be = -2 - i
	cn = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(cn*24) <= uint32(be) {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(H)+16))
	I = co + be
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J == l1 {
		d = I
		goto b
	}
	if J == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cp != cq {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah != cr {
		goto j
	}
	bf = 16
	ai = 0
	if ah == ai {
		am = ai
		goto N
	}
	aj = J + bf
	ak = l1 + bf
	bg = ah
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bh == bi {
		goto a6
	}
	am = bh - bi
N:
	if am == 0 {
		d = I
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	O = cs
	aA = l
	aB = ag
	goto p
a6:
	al = 1
	bj = bg - al
	if bj != 0 {
		aj = aj + al
		ak = ak + al
		bg = bj
		goto a5
	}
	am = ai
	goto N
V:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if cu&2 != 0 {
		goto a7
	}
	if l3 != 0 {
		goto a8
	}
a9:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	o = l0 + cz
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bm == 0 {
		bM = o
		bN = f
		goto B
	}
	if base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(5 < uint32(l2)) != 0 {
		d = o
		goto b
	}
	if bm != 8 {
		goto ba
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	if bo&65280 == 0 {
		j = l4
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cE + 1
	j = l4
	goto c
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1 + bl
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cw + bl
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391708, c+48)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto d
a8:
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cy | 2
	goto a9
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	bn = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + bn
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB + bn
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8500187, c+32)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	d = o
	goto b
W:
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	if cH != 0 {
		goto d
	}
	if l3 == 0 {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, _consts[39]))
	ap = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ap == 0 {
		goto k
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+24)))
	if cJ != 82 {
		goto k
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+25)))
	if cK != 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cL | 2
k:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = l0 + aq
	cM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cM&33554431 == 0 {
		bz = bp
		bA = aq
		goto G
	}
	p = bp
	h = f
	as = aq
	goto H
ap:
	bw = *(*int32)(unsafe.Add(a, _consts[40]))
	if bw == 0 {
		goto bb
	}
	at = bw
bc:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if at == c0 {
		goto bd
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if c1&8 == 0 {
		goto be
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	m.StepsLeft = b - 1
	c4 = Fn2542(m, c3, at)
	a = m.M
	b = m.StepsLeft
	au = c4
O:
	if au != 0 {
		s = p
		N = h
		ax = as
		goto r
	}
	goto aq
bb:
	m.StepsLeft = b - 1
	cZ = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	at = cZ
	goto bc
bd:
	au = 1
	goto O
be:
	au = 0
	goto O
ar:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(l4))) = av
	if by&65280 == 0 {
		j = l4
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c6 + 1
	j = l4
	goto c
as:
	m.StepsLeft = b - 1
	Fn2929(m, h)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = aw
	goto b
al:
	m.StepsLeft = b - 1
	de = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = df
	goto am
C:
	w = 0
	goto ao
aj:
	dm = *(*int32)(unsafe.Add(a, uint32(bJ)+208))
	if dm != 0 {
		goto ah
	}
	goto ak
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dr + 1
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ds | 8
	bP = c + 96
	m.StepsLeft = b - 1
	Fn2552(m, l0, l1, bP)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = du & -9
	m.StepsLeft = b - 1
	dv = Fn4375(m, bP)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+96)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+196))
	if dE != 0 {
		goto bg
	}
bh:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = dG - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bR
	if bR == 0 {
		goto bi
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dI&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto g
bf:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = dx - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ
	if bQ == 0 {
		goto bj
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dz&-1008 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
P:
	m.StepsLeft = b - 1
	Fn4337(m, c+96)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto d
bj:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto P
bg:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dF&1 == 0 {
		z = n
		goto v
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto g
y:
	aL = 11252440
	if l2 == 3 {
		d = aL
		goto b
	}
	if x != 0 {
		goto bk
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	bV = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + bV
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ + bV
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8428791, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = aL
	goto b
ac:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+12)))
	if dN&4 == 0 {
		goto y
	}
	goto ad
z:
	m.StepsLeft = b - 1
	dV = Fn2549(m, y, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	d = dV
	goto b
ae:
	dP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+208))
	if dQ != 0 {
		goto bl
	}
	bT = 1
bm:
	R = bT
	goto af
bl:
	bT = 8
	goto bm
bk:
	m.StepsLeft = b - 1
	Fn2553(m, x, l1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	d = aL
	goto b
X:
	u = 11252440
	goto w
Y:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+196))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	m.StepsLeft = b - 1
	ed = Fn2968(m, t, u, int32(uint32(ec)>>31), 1)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	j = u
	goto c
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, ci, c, aj, ak, g, al, cj, ck, cl, cm, a0, a1, cn, co, am int32
	var an, cp, a2, ao, a3, J, K, cq, a4, cr, cs, a5, ap, a6, aq, ar int32
	var ct, cu, cv, r, s, a7, a8, as, at, a9, cw, ba, h, cx, bb, L int32
	var bc, bd, au, cy, cz, N, be, bf, cA, cB, av, bg, bh, O, bi, bj int32
	var P, bk, aw, bl, k, bm, bn, bo, cC, ax, cD, cE, cF, ay, bp, l int32
	var t, bq, e, cG, br, cH, cI, cJ, bs, cK, cL, bt, cM, cN, bu, cO int32
	var az, cP, cQ, Q, bv, cR, cS, cT, cU, aA, cV, cW, cX, bw, cY, aB int32
	var bx, cZ, aC, c0, c1, c2, c3, c4, aD, c5, c6, by, c7, bz, c8, c9 int32
	var bA, da, aE, i, R, n, S, T, db, dc, dd, de, aF, df, dg, bB int32
	var dh, B, C, di, dj, dk, aG, bC, dl, aH, dm, dn, do, dp, dq, aI int32
	var dr, bD, bE, bF, p, u, D, U, V, ds, dt, bG, du, bH, dv, bI int32
	var dw, E, aJ, dx, bJ, aK, v, w, aL, x, bK, dy, dz, bL, bM, dA int32
	var aM, bN, dB, dC, aN, aO, dD, bO, aP, bP, W, X, dE, bQ, dF, dG int32
	var bR, aQ, bS, aR, Y, dH, bT, dI, F, y, G, dJ, dK, dL, dM, z int32
	var dN, dO, dP, dQ, dR, bU, bV, dS, bW, dT, dU, dV, bX, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, Z, aa, d4, bY, d5, ab, d6, bZ, b0, d7, d8 int32
	var d9, ea, b1, eb, ec, ed, ee, ef, eg, eh, ei, ac, ad, ej, ek, aS int32
	var b2, b3, el, aT, b4, em, en, eo, b5, ep, o, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, b6, eA, H, j, ae, af, ag, b7, b8, eB, aU int32
	var eC, eD, aV, eE, eF, eG, b9, eH, aW, eI, A, eJ, eK, eL, f, aX int32
	var eM, ca, I, cb, eN, aY, eO, eP, cc, cd, ce, eQ, aZ, cf, eR, ah int32
	var eS, eT, cg, eU, q, eV, eW, ch, eX, eY, d int32
	var eZ, e0, e1, e2 int64
	_, _, _ = cn, dB, et
	ai = 0
	ci = m.G0
	c = ci - 80
	m.G0 = c
	aj = l2 + 4
	ak = l2 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if l3 == ai {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g != cj {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = ck
	t = cl
P:
	if 15 < l {
		goto Q
	}
	if l < 0 {
		v = t
		w = l
		goto d
	}
	if l == 0 {
		E = t
		goto e
	}
	e = t
s:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	br = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if br == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	cN = Fn2551(m, e)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		Q = 1
		goto l
	}
	bu = 0
	cO = *(*int32)(unsafe.Add(a, _consts[39]))
	az = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	if az == l0 {
		Q = bu
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if cP&-1073741824 == 1073741824 {
		goto S
	}
T:
	Q = 1
l:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 0 {
		goto U
	}
	if bv&512 != 0 {
		goto V
	}
	if l3 == 0 {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, _consts[39]))
	aA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if aA == 0 {
		goto f
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+24)))
	if cV != 24 {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+25)))
	if cW != 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cX | 4
f:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cY&33554431 != 0 {
		aE = bw
		goto t
	}
	aB = bw
W:
	bD = l0 + aB
	bE = aB
X:
	bF = 0
	p = bD
	u = bF
	D = bE
	U = bF
	V = 1
m:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ds != 0 {
		goto Y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bH&1 == 0 {
		F = u
		y = D
		G = U
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(bH&4 == 0)|base.B2i32(uint32(dv) < 1073741824) != 0 {
		Z = u
		aa = D
		goto n
	}
Z:
	m.StepsLeft = b - 1
	eh = Fn2559(m, l0, l1, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	d = eh
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
h:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	b7 = *(*int32)(unsafe.Add(a, _consts[39]))
	if b7 == ag {
		aU = ag
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if b8 == 0 {
		aU = ag
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aU = int32(uint32(eB) >> 31)
u:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if eC == 0 {
		A = j
		goto v
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if eD == 10 {
		goto aa
	}
	aW = j
ab:
	eI = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eI
	A = aW
v:
	eJ = *(*int32)(unsafe.Add(a, uint32(H)))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)))
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(A))) = eJ
	f = A
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aX == 0 {
		d = f
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	ca = eM - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ca
	if ca == 0 {
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if eX&-1008 != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, ch)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	d = f
	goto b
w:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ek + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ej
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e1
	aS = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[39]))
	if b2 == aS {
		aT = aS
		goto x
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if b3 == 0 {
		aT = aS
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aT = int32(uint32(el) >> 31)
x:
	b4 = c + 32
	m.StepsLeft = b - 1
	em = Fn2932(m, ad, b4, aT)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = eo - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	if b5 == 0 {
		goto ae
	}
	if em == 0 {
		goto af
	}
	b6 = c + 32
	eA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = eA & -4
	H = b6
	j = ac
	ae = b6 | 4
	af = c + 40
	goto h
i:
	d = l2
	goto b
y:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto i
n:
	if 16 <= aa {
		goto ag
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if b0&8192 != 0 {
		goto ah
	}
	if b0&32768 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	d8 = Fn2561(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		goto z
	}
	d = 11252456
	goto b
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(d3) {
		goto Z
	}
	Z = F
	aa = y
	goto n
aj:
	if y != 0 {
		goto ak
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2554(m, d1, l1)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d = 11252456
	goto b
A:
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto i
g:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+200))
	if dK == 0 {
		goto ai
	}
	if G == 0 {
		goto al
	}
	z = G
am:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dN&2 != 0 {
		goto aj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dO + 1
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dP | 2
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dQ
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dR&64 != 0 {
		goto an
	}
	bU = 262
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(bV)+200))
	bW = 0
	m.StepsLeft = b - 1
	Fn4111(m, dS, l0, bV, bW, 2, c+48, bW)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = dU & -3
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = dV - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	if bX == 0 {
		goto y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dW&-1008 != 0 {
		goto i
	}
	goto A
d:
	aL = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == aL {
		F = v
		y = w
		G = aL
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 2 <= uint32(bK) {
		goto ap
	}
	aM = x
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bN == 0 {
		goto ar
	}
	aN = bN
as:
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aO+(dD|aN)<<2)))
	if bO == -1 {
		goto B
	}
	aP = bO + aO
	bP = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if bP == l1 {
		aR = aP
		goto C
	}
	W = aP
	X = bP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(dE != aN) != 0 {
		goto D
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bQ != dF {
		goto D
	}
	m.StepsLeft = b - 1
	dG = Fn6131(m, X+16, l1+16, bQ)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		aR = W
		goto C
	}
D:
	bR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bR == -1 {
		goto B
	}
	aQ = bR + aO
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if bS != l1 {
		W = aQ
		X = bS
		goto at
	}
	aR = aQ
C:
	Y = aR
au:
	if Y == 0 {
		F = v
		y = w
		G = aL
		goto g
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dH == 0 {
		H = l2
		j = Y
		ae = aj
		af = ak
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	dI = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dI + 1
	H = l2
	j = Y
	ae = aj
	af = ak
	goto h
o:
	bJ = -1
	aK = 0
	if l3 == aK {
		v = aK
		w = bJ
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	v = aK
	w = bJ
	goto d
e:
	aJ = 0
	dx = *(*int32)(unsafe.Add(a, _consts[4]))
	if dx == aJ {
		F = E
		y = aJ
		G = aJ
		goto g
	}
	d = 11252456
	goto b
E:
	bI = 0
	if al != 0 {
		E = bI
		goto e
	}
	m.StepsLeft = b - 1
	Fn2543(m, r, g, l1)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	E = bI
	goto e
F:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T&7296 != 0 {
		goto av
	}
	bB = S
aw:
	p = n
	u = i
	D = R
	U = bB
	V = 0
	goto m
r:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if cm != 0 {
		goto ax
	}
ay:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ct != 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cu == 0 {
		goto o
	}
	if al != 0 {
		E = ai
		goto e
	}
	m.StepsLeft = b - 1
	Fn2540(m)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	E = ai
	goto e
az:
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s&14 == 0 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a7 == 0 {
		goto aA
	}
	h = a7
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cx == h {
		goto p
	}
	if s&8 != 0 {
		goto aC
	}
aD:
	if s&4 != 0 {
		goto aE
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)+32))
	av = *(*int32)(unsafe.Add(a, uint32(cB)+20))
	if h == 0 {
		goto aF
	}
	bg = 1
	if av == h {
		aw = bg
		goto G
	}
	bh = av
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if h != O {
		goto aH
	}
	bi = 0
aI:
	if bi != 0 {
		bh = O
		goto aG
	}
	if O != 0 {
		aw = bg
		goto G
	}
	bj = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if P != 0 {
		goto aK
	}
	bk = 0
aL:
	if bk != 0 {
		bj = P
		goto aJ
	}
	aw = base.B2i32(P != 0)
G:
	bl = aw
aM:
	if bl == 0 {
		goto E
	}
p:
	k = r
	bm = s
aN:
	if bm&16 != 0 {
		goto aO
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cE != 0 {
		goto aP
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if cF&33554431 != 0 {
		goto aQ
	}
	ay = 0
aR:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if l3 != 0 {
		goto aS
	}
aT:
	l = bp
	t = ay
	goto P
ax:
	a0 = g + 84
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 0 {
		goto aU
	}
	am = a1
aV:
	an = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(an+(cp|am)<<2)))
	if a2 == -1 {
		goto H
	}
	ao = a2 + an
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if a3 == l1 {
		aq = ao
		goto I
	}
	J = ao
	K = a3
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if base.B2i32(K == 0)|base.B2i32(cq != am) != 0 {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a4 != cr {
		goto J
	}
	m.StepsLeft = b - 1
	cs = Fn6131(m, K+16, l1+16, a4)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		aq = J
		goto I
	}
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if a5 == -1 {
		goto H
	}
	ap = a5 + an
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if a6 != l1 {
		J = ap
		K = a6
		goto aW
	}
	aq = ap
I:
	ar = aq
aX:
	if ar != 0 {
		goto az
	}
	goto ay
aU:
	m.StepsLeft = b - 1
	cn = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = co
	goto aV
H:
	ar = 0
	goto aX
a:
	m.StepsLeft = b
	return 0
aA:
	a8 = 11252760
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(a8)))
	if as == 0 {
		goto aZ
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if at != 0 {
		goto a0
	}
a1:
	a8 = as + 32
	goto aY
a2:
	h = ba
	goto aB
K:
	goto a2
aZ:
	ba = 0
	goto K
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if a9|base.B2i32(cw != 1) != 0 {
		ba = a9
		goto K
	}
	goto a1
aC:
	if base.B2i32(h == 0)|base.B2i32(h == g) != 0 {
		goto j
	}
	bb = g
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if h != L {
		goto a4
	}
	bc = 0
a5:
	if bc != 0 {
		bb = L
		goto a3
	}
	if L == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn4428(m, h+84, l1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(bd)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if cy&4 == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if cz == h {
		N = au
		goto a6
	}
j:
	N = 0
a6:
	if N != 0 {
		goto a7
	}
a8:
	if s&1 != 0 {
		goto p
	}
	goto aD
a4:
	bc = L
	goto a5
a7:
	be = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bf = 16
	if base.B2i32(be&bf == 0)|s&bf != 0 {
		k = N
		bm = be
		goto aN
	}
	goto a8
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cA != g {
		goto o
	}
	goto E
aF:
	bl = 0
	goto aM
aH:
	bi = O
	goto aI
aK:
	bk = base.B2i32(av != P)
	goto aL
aO:
	bn = -1
	bo = 0
	if al != 0 {
		v = bo
		w = bn
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cC + ax
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8514452, c+ax)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	v = bo
	w = bn
	goto d
aP:
	if l3 == 0 {
		e = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	e = k
	goto s
aQ:
	ay = k
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto aT
Q:
	bq = l0 + l
	if t != 0 {
		i = t
		R = l
		n = bq
		goto F
	}
	bD = bq
	bE = l
	goto X
t:
	i = e
	R = aE
	n = l0 + aE
	goto F
U:
	if bv&7168 == 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, _consts[40]))
	if bx == 0 {
		goto a9
	}
	aC = bx
ba:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aC == c0 {
		goto bb
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if c1&8 == 0 {
		goto bc
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	m.StepsLeft = b - 1
	c4 = Fn2542(m, c3, aC)
	a = m.M
	b = m.StepsLeft
	aD = c4
M:
	if aD != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392373)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	d = 11252456
	goto b
R:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cH&2 != 0 {
		goto bd
	}
	if l3 != 0 {
		goto be
	}
bf:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cM&33554431 == 0 {
		aB = bt
		goto W
	}
	aE = bt
	goto t
bd:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bs = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + bs
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + bs
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391750, c)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	d = 11252456
	goto b
be:
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cL | 4
	goto bf
S:
	m.StepsLeft = b - 1
	cQ = Fn70(m, az)
	a = m.M
	b = m.StepsLeft
	if cQ == l0 {
		Q = bu
		goto l
	}
	goto T
V:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	m.StepsLeft = b - 1
	Fn2557(m, cS, l1, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	d = 11252456
	goto b
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c6 + by
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = 0
	m.StepsLeft = b - 1
	Fn4111(m, br, l0, c7, bz, by, l2, bz)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA
	if bA == 0 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if da&-1008 == 0 {
		goto A
	}
	goto i
a9:
	m.StepsLeft = b - 1
	cZ = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	aC = cZ
	goto ba
bb:
	aD = 1
	goto M
bc:
	aD = 0
	goto M
k:
	if C&128 == 0 {
		goto q
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if di == 0 {
		goto q
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dj&2 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn2927(m, i)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	d = 11252456
	goto b
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = aF
	C = dh
	goto k
av:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if db != 0 {
		B = S
		C = T
		goto k
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dc&1 != 0 {
		B = S
		C = T
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+200))
	if de == 0 {
		B = S
		C = T
		goto k
	}
	m.StepsLeft = b - 1
	aF = Fn2546(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dg&2 != 0 {
		goto bg
	}
	bB = aF
	goto aw
q:
	aG = 0
	if C&7168 == aG {
		p = n
		u = i
		D = R
		U = B
		V = aG
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, _consts[40]))
	if bC == 0 {
		goto bh
	}
	aH = bC
bi:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aH == dm {
		goto bj
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if dn&8 == 0 {
		goto bk
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+20))
	m.StepsLeft = b - 1
	dq = Fn2542(m, dp, aH)
	a = m.M
	b = m.StepsLeft
	aI = dq
N:
	if aI != 0 {
		p = n
		u = i
		D = R
		U = B
		V = aG
		goto m
	}
	m.StepsLeft = b - 1
	Fn2931(m, i, 8392373)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	d = 11252456
	goto b
bh:
	m.StepsLeft = b - 1
	dl = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	aH = dl
	goto bi
bj:
	aI = 1
	goto N
bk:
	aI = 0
	goto N
Y:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dt != 0 {
		goto bl
	}
bm:
	if V != 0 {
		H = l2
		j = p
		ae = aj
		af = ak
		goto h
	}
	ac = p
	ad = u
	goto w
bl:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	du = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = du + 1
	goto bm
ap:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dy&64 != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bK - 1
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bL = dz
bo:
	m.StepsLeft = b - 1
	bM = Fn4449(m, bL)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bM
	aM = bM
	goto aq
bn:
	bL = x
	goto bo
ar:
	m.StepsLeft = b - 1
	dB = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = dC
	goto as
B:
	Y = 0
	goto au
al:
	m.StepsLeft = b - 1
	dL = Fn2546(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	z = dL
	goto am
an:
	bU = 6
	goto ao
ak:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dY) < 1073741824 {
		Z = F
		aa = y
		goto n
	}
	m.StepsLeft = b - 1
	dZ = Fn2559(m, l0, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = dZ
	goto b
ag:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if d4 != 0 {
		goto bp
	}
bq:
	ab = l0 + aa
	if Z != 0 {
		ac = ab
		ad = Z
		goto w
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(ab))) = e0
	d = ab
	goto b
bp:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = d5 + 1
	goto bq
ah:
	m.StepsLeft = b - 1
	Fn2560(m, bZ, l1)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d = 11252456
	goto b
z:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if ea != 0 {
		goto br
	}
bs:
	m.StepsLeft = b - 1
	ec = Fn2535(m, l0)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ee = Fn4455(m, ec, l1, l2)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	d = ee
	goto b
br:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	eb = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = eb + 1
	goto bs
ae:
	ep = m.G0
	o = ep - 16
	m.G0 = o
	eq = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	m.StepsLeft = b - 1
	et = Fn4173(m, es, o+12, o+8, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = er + 16
	ev = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ev
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8428043, o)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.G0 = o + 16
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, b4)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	d = 11252456
	goto b
af:
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	d = 11252456
	goto b
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	eE = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	if eE != 0 {
		goto bt
	}
	b9 = aV + 8
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+17)))
	if eH == 0 {
		A = b9
		goto v
	}
	aW = b9
	goto ab
bt:
	m.StepsLeft = b - 1
	eF = Fn2966(m, j, H, 2, aU, c+28)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	f = eF
	goto ac
ad:
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	if I == 0 {
		q = f
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cb == 0 {
		q = f
		goto c
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if eN == 1 {
		q = f
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if aY == 0 {
		q = f
		goto c
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+24)))
	if eO != 24 {
		q = f
		goto c
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+27)))
	if eP == 0 {
		q = f
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cc&65280 == 0 {
		ah = f
		goto O
	}
	if cc&255 == 10 {
		goto bu
	}
	aZ = f
bv:
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eR = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = eR + 1
	ah = aZ
O:
	e2 = *(*int64)(unsafe.Add(a, uint32(ah)))
	eS = *(*int32)(unsafe.Add(a, uint32(I)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cg = I + eT
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = eU
	*(*int64)(unsafe.Add(a, uint32(cg))) = e2
	q = 0
c:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4336(m, eV)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	d = q
	goto b
bu:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	ce = cd + 8
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+17)))
	if eQ == 0 {
		ah = ce
		goto O
	}
	aZ = ce
	goto bv
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, h, n, f, o, d, p, e, q, i, r, s, t, u, v int32
	var g, j, k, w int32
	l = m.G0
	c = l - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	d = Fn75(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	k = 11252456
f:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	if l4 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn2546(m, d, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i | 2
	m.StepsLeft = b - 1
	r = Fn2558(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t & -3
	g = r
g:
	if g == c {
		goto h
	}
	j = g
i:
	k = j
	goto f
b:
	m.StepsLeft = b - 1
	u = Fn2558(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto g
h:
	j = l2
	goto i
}
func Fn2646(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, p, F, h, q, G, c, d, H, I, J, r, s, K, L int32
	var N, i, t, O, P, Q, u, R, v, S, T, U, V, W, w, X int32
	var e, x, y, z, j, Y, Z, k, aa, A, ab, l, ac, ad, ae, n int32
	var B, af, C, ag, D, ah, ai, aj, o, E, ak int32
	_ = N
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = g
	p = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto g
	}
	c = f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn2647(m, d+128, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	if I != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if J&1 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if K != 166 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if L == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	if A&65280 != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	n = ad + ae
	B = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if B&65280 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
b:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D == C {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai&-1008 != 0 {
		o = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = c
c:
	m.StepsLeft = b
	return o
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)+136))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+48))
	f = E
	p = ak
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if F == 1 {
		goto m
	}
	h = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+128))
	G = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if G != 0 {
		h = q
		goto n
	}
	c = h
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	N = 11252760
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = r
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l0 == c {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
p:
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn2776(m, O, 8489657, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = i
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if Q&1 != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = u
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == u {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn2648(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if W == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if w == 0 {
		goto s
	}
	j = w
t:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if Y == 0 {
		goto e
	}
	o = j
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = i
	goto p
q:
	m.StepsLeft = b - 1
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b
	return l0
s:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	e = X
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if x != 0 {
		e = x
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if y != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
	j = e
	goto t
v:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = z
	goto w
j:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
}
func Fn2648(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, R, aQ, e, S, T, U, w, aR, aS, aT, n, aU, c, aV, V int32
	var aW, o, aX, aY, aZ, W, a0, a1, a2, a3, X, a4, a5, Y, a6, Z int32
	var a7, p, aa, ab, a8, a9, ac, ad, d, h, ae, x, ba, y, z, A int32
	var af, ag, bb, bc, B, C, ah, bd, ai, be, bf, aj, D, E, q, ak int32
	var al, bg, bh, k, F, bi, am, bj, G, bk, l, bl, bm, bn, r, s int32
	var an, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, t, by, bz, bA, H int32
	var bB, ao, bC, ap, bD, bE, aq, bF, bG, bH, bI, bJ, ar, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, I, bZ, b0, b1 int32
	var i, as, b2, b3, b4, at, b5, J, au, b6, K, av, b7, b8, b9, j int32
	var aw, L, ax, ay, az, N, aA, aB, aC, ca, cb, aD, O, cc, cd, ce int32
	var cf, cg, u, ch, aE, ci, aF, cj, ck, aG, cl, f, aH, aI, aJ, P int32
	var cm, cn, co, v, cp, cq, cr, cs, ct, aK, cu, cv, cw, aL, cx, g int32
	var aM, aN, aO, Q, cy, cz, cA, cB, cC int32
	_, _, _, _ = a5, a7, cb, cp
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aP == 0 {
		n = l0
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if R == 0 {
		goto m
	}
	w = R
n:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if aR != 0 {
		n = w
		goto g
	}
	m.StepsLeft = b - 1
	aS = Fn2646(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = aS
g:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if aU != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	e = aQ
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if S != 0 {
		e = S
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if T != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
	w = e
	goto n
r:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(T)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = U
	goto s
a:
	m.StepsLeft = b
	return
o:
	c = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if aV&1 != 0 {
		goto t
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if o&8 == 0 {
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aX == 0 {
		goto h
	}
	aY = o & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(aY)
	m.StepsLeft = b
	return
u:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	cC = cB & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(cC)
	goto p
t:
	V = 0
	m.StepsLeft = b - 1
	Fn4551(m, V, 8438404, V)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	aZ = *(*int32)(unsafe.Add(a, _consts[42]))
	if aZ != 0 {
		goto v
	}
	X = o
w:
	a4 = X & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(a4)
	a5 = 11252768
	Y = *(*int32)(unsafe.Add(a, _consts[43]))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = Z
	a7 = 11252760
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = a6
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ab = base.B2i32(l0 != c)
	if ab == Z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = p
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	a9 = a8 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(a9)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if ac != 0 {
		goto z
	}
A:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bI != 0 {
		goto B
	}
C:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bK + 28
	bL = *(*int32)(unsafe.Add(a, _consts[29]))
	if bL != -1 {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[bN].(func(*base.Module, int32))(m, bM)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i = b1
E:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	b3 = b2 & 238
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(b3)
	if i == as {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b4 == 0 {
		goto j
	}
	at = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = b5
	au = at
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	K = au + b6 + 3
	av = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if av != 0 {
		J = av
		au = K
		goto F
	}
	m.StepsLeft = b - 1
	b7 = Fn4609(m, K<<4)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = b9
	aw = at
	L = K
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ay = 4
	az = b7 + (L-ax)<<(uint(ay)%32)
	N = az - 48
	aA = ax + 3
	aB = aA << (uint(ay) % 32)
	if aB != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(az-16))) = aw
	aC = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	if ca&4 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = j
K:
	if aC != 0 {
		j = aC
		aw = N
		L = L - aA
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
j:
	*(*int32)(unsafe.Add(a, _consts[43])) = Y
	*(*int32)(unsafe.Add(a, _consts[39])) = p
	cf = *(*int32)(unsafe.Add(a, _consts[4]))
	if cf != 0 {
		goto L
	}
	if l0 == c {
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if ct != 0 {
		goto M
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aK == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aK)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+24)))
	if cv != 166 {
		goto k
	}
M:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if cw == 0 {
		c = l0
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aL == 0 {
		goto N
	}
	Q = aL
O:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	if cy != 0 {
		c = Q
		goto d
	}
	m.StepsLeft = b - 1
	cz = Fn2646(m, l0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	c = cz
	goto d
v:
	W = 16
	a0 = o | W
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	a2 = a1 | W
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	X = a3
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = p
	goto y
D:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn286(m, bU)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32))(m, bW)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		i = 0
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if I != bZ {
		goto i
	}
	m.StepsLeft = b - 1
	Fn288(m, I, c+56)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, _consts[43])) = Y
	*(*int32)(unsafe.Add(a, _consts[39])) = p
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	bR = bQ & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	bT = bS & 238
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(bT)
	m.StepsLeft = b
	return
P:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bP
	goto e
z:
	ad = c + 112
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ac == 7 {
		goto Q
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = an + 1
	if an != 0 {
		goto R
	}
S:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == -1 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	m.StepsLeft = b - 1
	t = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	if bz|base.B2i32(t == 0) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	if ao&65280 != 0 {
		goto T
	}
U:
	ap = c + 72
	m.StepsLeft = b - 1
	Fn4337(m, ap)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if aq == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, d, ap)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	if bG == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
c:
	m.StepsLeft = b - 1
	Fn4337(m, ad)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	goto A
Q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ae) < uint32(h) {
		goto V
	}
	x = ae
W:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba&4 != 0 {
		goto X
	}
	aj = 24
	D = h*aj - aj
	E = h
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == E {
		goto c
	}
	q = E + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = D + 24
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ak+D+32))))
	if bg == 0 {
		D = al
		E = q
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	k = al + ak
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(k+4)))
	am = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	if am&65280 != 0 {
		goto Z
	}
aa:
	G = c + 72
	m.StepsLeft = b - 1
	Fn4337(m, G)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if l != 0 {
		goto ab
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	r = 4
	s = q
f:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r
	goto e
V:
	x = h
	goto W
X:
	y = h<<4 - 16
	z = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == z {
		goto c
	}
	A = z + 1
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = y + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af+y+24))))
	if bb == 0 {
		y = ag
		z = A
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	B = ag + af
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = 4
	bd = *(*int32)(unsafe.Add(a, uint32(B+ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(B+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	if ai&65280 != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A - 1
	r = ah
	s = A
	goto f
ad:
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	goto ae
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bj + 1
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bl&64 != 0 {
		r = 6
		s = q
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bm + 1
	r = 262
	s = q
	goto f
R:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	if br != 0 {
		goto c
	}
	goto S
T:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	goto U
B:
	m.StepsLeft = b - 1
	Fn2638(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto C
H:
	base.MemoryCopy(m, N, j, aB)
	goto I
J:
	cb = 11252752
	aD = *(*int32)(unsafe.Add(a, _consts[45]))
	O = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, _consts[44])) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, _consts[46])) = cd
	*(*int32)(unsafe.Add(a, _consts[45])) = O
	m.StepsLeft = b - 1
	Fn4610(m, aD)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto K
k:
	goto u
L:
	if ab == 0 {
		goto af
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ck == 0 {
		v = l0
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aG == 0 {
		goto ag
	}
	P = aG
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if cm != 0 {
		v = P
		goto l
	}
	m.StepsLeft = b - 1
	cn = Fn2646(m, l0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	v = cn
l:
	m.StepsLeft = b - 1
	cp = Fn2649(m, v, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	cs = cr & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(cs)
	c = v
	goto d
af:
	m.StepsLeft = b - 1
	Fn2639(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[39]))
	if u == 0 {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aE == 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if ci == 1 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+24)))
	if cj == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = aF
	*(*int32)(unsafe.Add(a, uint32(u))) = 11253092
	goto b
ai:
	m.StepsLeft = b - 1
	Fn2770(m, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = cl
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if aH != 0 {
		f = aH
		goto aj
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if aI != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f
	P = f
	goto ah
ak:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+140)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = aJ
	goto al
N:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = cx
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if aM != 0 {
		g = aM
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if aN != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	Q = g
	goto O
an:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = aO
	goto ao
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, d8, c, d9, ea, eb, aF, ec, r, ed, A, e, s, l, ee, V int32
	var ef, W, eg, bB, X, eh, aG, t, bC, bD, bE, bF, aH, bG, bH, bI int32
	var aI, bJ, bK, ei, B, bL, ej, bM, n, ek, Y, el, Z, em, bN, aa int32
	var en, aJ, u, bO, bP, bQ, bR, aK, bS, bT, bU, aL, bV, bW, eo, C int32
	var bX, ep, eq, er, es, bY, bZ, et, eu, ev, aM, ew, ex, ey, aN, ab int32
	var D, b0, aO, b1, b2, aP, v, ez, b3, ac, aQ, E, eA, eB, eC, eD int32
	var b4, F, q, ad, b5, b6, b7, b8, aR, eE, b9, eF, ca, aS, cb, G int32
	var cc, aT, cd, aU, H, I, aV, eG, eH, ce, cf, cg, ae, af, eI, eJ int32
	var eK, ch, aW, ci, aX, J, K, aY, eL, eM, cj, ck, cl, ag, ah, eN int32
	var eO, eP, cm, eQ, cn, co, eR, eS, cp, eT, cq, cr, aZ, a0, a1, a2 int32
	var eU, eV, cs, ct, a3, eW, eX, eY, eZ, o, ai, a4, a5, cu, L, a6 int32
	var a7, e0, e1, cv, e2, cw, a8, a9, e3, cx, cy, cz, cA, e4, e5, e6 int32
	var e7, e8, e9, fa, cB, fb, fc, cC, cD, fd, fe, cE, ff, cF, cG, fg int32
	var fh, fi, fj, fk, fl, f, fm, cH, d, fn, fo, cI, fp, cJ, cK, aj int32
	var cL, ak, fq, ba, fr, fs, cM, cN, ft, fu, fv, fw, fx, fy, fz, cO int32
	var cP, fA, cQ, fB, fC, fD, fE, fF, fG, fH, cR, cS, fI, fJ, al, bb int32
	var fK, bc, bd, be, bf, am, fL, cT, cU, cV, cW, bg, bh, an, g, ao int32
	var k, ap, bi, cX, cY, cZ, fM, bj, c0, fN, aq, fO, ar, fP, c1, as int32
	var fQ, bk, w, c2, c3, c4, c5, bl, c6, c7, c8, bm, c9, da, fR, N int32
	var db, fS, dc, fT, fU, fV, dd, bn, i, at, fW, de, df, fX, O, fY int32
	var au, fZ, av, f0, dg, aw, f1, bo, x, dh, di, dj, dk, bp, dl, dm int32
	var dn, bq, do, dp, f2, P, dq, dr, ds, f3, f4, f5, Q, f6, f7, dt int32
	var du, dv, dw, dx, f8, dy, dz, y, dA, f9, ga, dB, gb, gc, dC, dD int32
	var gd, R, ge, gf, gg, dE, gh, gi, dF, dG, gj, gk, gl, h, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, ax, ay int32
	var dH, gD, dI, gE, gF, S, p, gG, az, gH, aA, gI, dJ, aB, gJ, br int32
	var z, dK, dL, dM, dN, bs, dO, dP, dQ, bt, dR, dS, gK, T, U, j int32
	var gL, dT, dU, dV, aC, dW, gM, gN, gO, dX, gP, gQ, bu, bv, gR, dY int32
	var bw, dZ, aD, aE, gS, d0, gT, gU, d1, bx, d2, by, d3, d4, gV, d5 int32
	var d6, gW, gX, gY, gZ, d7 int32
	var bz int64
	_, _, _, _, _ = fr, fu, fC, fG, gP
	bA = 0
	d8 = m.G0
	c = d8 - 288
	m.G0 = c
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = bz
	d9 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d9
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	eb = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ea & base.B2i32(eb != -1)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(aF)
	ec = base.B2i32(l3 == aF)
	if l3 == aF {
		goto L
	}
	r = 2
M:
	ed = *(*int32)(unsafe.Add(a, _consts[50]))
	if l2 != 0 {
		goto N
	}
	A = ed
O:
	e = l1
	s = bA
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		d7 = bA
		goto v
	}
	if l&3 == 0 {
		t = l
		goto f
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ee == 0 {
		goto P
	}
	V = l + 1
	if V&3 == 0 {
		t = V
		goto f
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ef == 0 {
		B = V
		goto g
	}
	W = l + 2
	if W&3 == 0 {
		t = W
		goto f
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eg == 0 {
		B = W
		goto g
	}
	bB = 3
	X = l + bB
	if X&bB == 0 {
		t = X
		goto f
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eh == 0 {
		B = X
		goto g
	}
	aG = l + 4
	if aG&3 != 0 {
		B = aG
		goto g
	}
	t = aG
f:
	bC = t - 5
	bD = t - 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 4
	bF = bC + bE
	aH = bD + bE
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	bH = -2139062144
	if (16843008-bG|bG)&bH == bH {
		bC = bF
		bD = aH
		goto Q
	}
	bI = bF
	aI = aH
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 1
	bK = bI + bJ
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if ei != 0 {
		bI = bK
		aI = aI + bJ
		goto R
	}
	B = bK
g:
	bL = B - l
S:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ej
	bM = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n != 0 {
		goto T
	}
	bY = l
	bZ = bM
U:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bZ
	et = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	eu = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, bY, bL, 1)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aM
	ew = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ew
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ex != 1 {
		aQ = bM
		goto w
	}
	ey = *(*int32)(unsafe.Add(a, _consts[52]))
	aN = ey << 2
	ab = (aN + 7) & -8
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ab) <= uint32(b0-aO) {
		goto V
	}
	b1 = ab + 16
	b2 = b0 - D
	if uint32(b2) < uint32(b1) {
		goto W
	}
	aP = b2
X:
	m.StepsLeft = b - 1
	v = Fn4609(m, aP)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = D
	*(*int32)(unsafe.Add(a, _consts[53])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + aP
	b3 = v + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = b3 + ab
	ac = b3
Y:
	if aN == 0 {
		aQ = ac
		goto w
	}
	base.MemoryFill(m, ac, int32(0), aN)
	aQ = ac
w:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aQ
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E == 0 {
		goto Z
	}
	if E&7 != 0 {
		F = E
		goto x
	}
	if base.B2i32(l0 == 0)|base.B2i32(E == 2048) != 0 {
		goto aa
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eA + 16
	m.StepsLeft = b - 1
	Fn4545(m, r, 8480650, c+112)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b4 = eD
ab:
	F = b4 | 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = F
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q != 0 {
		goto ac
	}
	if l0 == 0 {
		goto ad
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = eQ + 16
	co = 8550478
ae:
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cn
	m.StepsLeft = b - 1
	Fn4545(m, 32, 8562826, c+80)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
y:
	if l0 == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eT = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if eT != 10 {
		goto h
	}
	cq = cp + 16
	cr = 8471418
	if cq == cr {
		goto af
	}
	aZ = cq
	a0 = cr
	a1 = 10
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 0 {
		goto ah
	}
	a2 = 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[7]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[7]))))
	if cs == ct {
		aZ = aZ + a2
		a0 = a0 + a2
		a1 = a1 - a2
		goto ag
	}
	a3 = cs - ct
z:
	if a3 != 0 {
		goto h
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+125)))
	if eW&32 != 0 {
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eX + 16
	m.StepsLeft = b - 1
	Fn4545(m, 32, 8483663, c - -64)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 10154256
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eZ | 8192
h:
	o = c + 120
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(ai)
	*(*uint16)(unsafe.Add(a, uint32(o)+1)) = uint16(ai)
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if a4 == ai {
		goto i
	}
	a5 = 12
	cu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(a5) <= uint32(cu) {
		goto ai
	}
	L = cu
aj:
	a6 = a4 + 8
	a7 = ai
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 != L<<1 {
		goto al
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if e2&64 == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a4+L<<4)+8))
	if cw&100663296 == 0 {
		goto i
	}
	a8 = L<<1 + 2
	a9 = a5 - L
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 0 {
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(e3) | int64(int32(uint32(cw)>>19)&192<<(uint(a8)%32)))
	a8 = a8 + 2
	a9 = a9 - 1
	goto am
L:
	r = 32
	goto M
N:
	A = l2
	goto O
v:
	m.G0 = c + 288
	m.StepsLeft = b
	return d7
A:
	d7 = -1
	goto v
B:
	m.StepsLeft = b - 1
	Fn2874(m, l1, s, A)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto A
j:
	S = e
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	if p == 0 {
		goto B
	}
	if p&3 == 0 {
		z = p
		goto k
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if gG == 0 {
		goto ao
	}
	az = p + 1
	if az&3 == 0 {
		z = az
		goto k
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if gH == 0 {
		T = az
		goto l
	}
	aA = p + 2
	if aA&3 == 0 {
		z = aA
		goto k
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if gI == 0 {
		T = aA
		goto l
	}
	dJ = 3
	aB = p + dJ
	if aB&dJ == 0 {
		z = aB
		goto k
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if gJ == 0 {
		T = aB
		goto l
	}
	br = p + 4
	if br&3 != 0 {
		T = br
		goto l
	}
	z = br
k:
	dK = z - 5
	dL = z - 4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = 4
	dN = dK + dM
	bs = dL + dM
	dO = *(*int32)(unsafe.Add(a, uint32(bs)))
	dP = -2139062144
	if (16843008-dO|dO)&dP == dP {
		dK = dN
		dL = bs
		goto ap
	}
	dQ = dN
	bt = bs
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = 1
	dS = dQ + dR
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if gK != 0 {
		dQ = dS
		bt = bt + dR
		goto aq
	}
	T = dS
l:
	U = T - p
ar:
	m.StepsLeft = b - 1
	j = Fn4609(m, U&-8+24)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dT
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	dU = j + 16
	dV = *(*int32)(unsafe.Add(a, uint32(S)))
	aC = dT
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = dV + aC
	if uint32(dW) < uint32(dV+U) {
		goto at
	}
	gO = 0
	*(*uint8)(unsafe.Add(a, uint32(dU+U))) = uint8(gO)
	dX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dX == 0 {
		goto au
	}
	bu = dX
av:
	bv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bv+(gR|bu)<<2)))
	if dY == -1 {
		goto C
	}
	bw = dY + bv
	dZ = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if dZ == j {
		by = bw
		goto D
	}
	aD = bw
	aE = dZ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if base.B2i32(aE == 0)|base.B2i32(gS != bu) != 0 {
		goto E
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d0 != gT {
		goto E
	}
	m.StepsLeft = b - 1
	gU = Fn6131(m, aE+16, j+16, d0)
	a = m.M
	b = m.StepsLeft
	if gU == 0 {
		by = aD
		goto D
	}
E:
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if d1 == -1 {
		goto C
	}
	bx = d1 + bv
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if d2 != j {
		aD = bx
		aE = d2
		goto aw
	}
	by = bx
D:
	d3 = by
ax:
	if d3 != 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	S = S + 28
	goto an
aA:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto j
P:
	bL = 0
	goto S
T:
	if n&3 == 0 {
		u = n
		goto m
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ek == 0 {
		goto aB
	}
	Y = n + 1
	if Y&3 == 0 {
		u = Y
		goto m
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if el == 0 {
		C = Y
		goto n
	}
	Z = n + 2
	if Z&3 == 0 {
		u = Z
		goto m
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if em == 0 {
		C = Z
		goto n
	}
	bN = 3
	aa = n + bN
	if aa&bN == 0 {
		u = aa
		goto m
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if en == 0 {
		C = aa
		goto n
	}
	aJ = n + 4
	if aJ&3 != 0 {
		C = aJ
		goto n
	}
	u = aJ
m:
	bO = u - 5
	bP = u - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 4
	bR = bO + bQ
	aK = bP + bQ
	bS = *(*int32)(unsafe.Add(a, uint32(aK)))
	bT = -2139062144
	if (16843008-bS|bS)&bT == bT {
		bO = bR
		bP = aK
		goto aC
	}
	bU = bR
	aL = aK
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 1
	bW = bU + bV
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eo != 0 {
		bU = bW
		aL = aL + bV
		goto aD
	}
	C = bW
n:
	bX = C - n
aE:
	ep = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, n, bX, 1)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = es
	bZ = eq
	goto U
aB:
	bX = 0
	goto aE
a:
	m.StepsLeft = b
	return 0
V:
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + ab
	ac = aO
	goto Y
W:
	aP = b1
	goto X
Z:
	F = 1
	goto x
aa:
	b4 = E
	goto ab
c:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	fj = Fn4417(m, fi, ec)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	f = m.T0[fl].(func(*base.Module, int32) int32)(m, fj)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cH = 88
	m.StepsLeft = b - 1
	d = Fn6155(m, cH)
	a = m.M
	b = m.StepsLeft
	base.MemoryCopy(m, d, c+120, cH)
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	m.StepsLeft = b - 1
	fn = Fn4452(m, A, f, c+272)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn == 0 {
		goto aF
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cK != 0 {
		goto aG
	}
aH:
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bb = 0
	fK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = fK + int32(uint32(bc)>>14)&1
	if base.B2i32(al == bb)|base.B2i32(bd == bb) == bb {
		goto aI
	}
	if al == 0 {
		goto s
	}
	cV = bc
aJ:
	if cV&8448 == 0 {
		goto s
	}
	cW = bd + 1
	bg = cW << 4
	m.StepsLeft = b - 1
	bh = Fn6155(m, bg)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bh + 16
	an = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == cW {
		goto s
	}
	g = bh + an<<4
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao&8388608 == 0 {
		Q = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao & -8388609
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = 1
	bi = 12
	cX = k
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 124
	m.StepsLeft = b - 1
	cZ = Fn6136(m, cX, cY)
	a = m.M
	b = m.StepsLeft
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if fM == cY {
		goto aO
	}
	bj = 0
aP:
	if bj != 0 {
		goto aQ
	}
	if ap == 1 {
		goto aR
	}
	m.StepsLeft = b - 1
	bn = Fn6155(m, bi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bn))) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao&-29622273 | 4456448
	i = k
	at = bn + 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, _consts[51]))
	de = 124
	m.StepsLeft = b - 1
	df = Fn6136(m, i, de)
	a = m.M
	b = m.StepsLeft
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if fX == de {
		goto aT
	}
	O = 0
aU:
	if O != 0 {
		goto aV
	}
	if i&3 == 0 {
		x = i
		goto o
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fY == 0 {
		goto aW
	}
	au = i + 1
	if au&3 == 0 {
		x = au
		goto o
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if fZ == 0 {
		P = au
		goto p
	}
	av = i + 2
	if av&3 == 0 {
		x = av
		goto o
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if f0 == 0 {
		P = av
		goto p
	}
	dg = 3
	aw = i + dg
	if aw&dg == 0 {
		x = aw
		goto o
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if f1 == 0 {
		P = aw
		goto p
	}
	bo = i + 4
	if bo&3 != 0 {
		P = bo
		goto p
	}
	x = bo
o:
	dh = x - 5
	di = x - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = 4
	dk = dh + dj
	bp = di + dj
	dl = *(*int32)(unsafe.Add(a, uint32(bp)))
	dm = -2139062144
	if (16843008-dl|dl)&dm == dm {
		dh = dk
		di = bp
		goto aX
	}
	dn = dk
	bq = bp
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 1
	dp = dn + do
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if f2 != 0 {
		dn = dp
		bq = bq + do
		goto aY
	}
	P = dp
p:
	dq = P - i
aZ:
	dr = dq
a0:
	m.StepsLeft = b - 1
	ds = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, i, dr, 1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4558(m, ds)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at+4))) = 16777216
	*(*int32)(unsafe.Add(a, uint32(at))) = ds
	if O != 0 {
		i = O + 1
		at = at + 8
		goto aS
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = f5
F:
	if Q&2097152 != 0 {
		goto a1
	}
	du = Q
a2:
	dv = g + 4
	if du&4194304 != 0 {
		goto a3
	}
	dy = dv
	dz = g + 12
a4:
	y = dy
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dA&16777216 != 0 {
		goto a6
	}
	if dA&4194304 == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	dD = dC + 4
	gd = *(*int32)(unsafe.Add(a, uint32(dC)))
	R = dD
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(R+7))))
	if ge&1 != 0 {
		goto a8
	}
a9:
	dF = R + 8
	if uint32(dF) < uint32(dD+gd<<3) {
		R = dF
		goto a7
	}
G:
	dG = y + 8
	if uint32(dG) < uint32(dz) {
		y = dG
		goto a5
	}
	an = an + 1
	goto aM
H:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cF
	m.StepsLeft = b - 1
	Fn4545(m, r, 8410264, c+48)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = G
	m.StepsLeft = b - 1
	Fn4547(m, 16, 8484541, c+96)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = q + 16
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ad
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b5 == -1 {
		goto ba
	}
	b6 = b5
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b7&100663296 != 0 {
		goto bc
	}
	aR = F
bd:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(q+ad<<4)+11)))
	if eE&8 != 0 {
		goto be
	}
	ca = aR
	aS = b7
bf:
	if aS&33554431 == 0 {
		goto y
	}
	cb = 0
	if base.B2i32(aS&16777216 == cb)|l0 == cb {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ca | 8192
	goto y
ba:
	b6 = ad
	goto bb
bc:
	b8 = F | 4096
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b8
	aR = b8
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ad - 1
	b9 = aR | 16384
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = b9
	eF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ca = b9
	aS = eF
	goto bf
bg:
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cc = 8475868
	aT = 0
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cd == aT {
		ae = cc
		af = aT
		goto t
	}
	aU = G + 1
	H = cc
	I = cd
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aV == 0 {
		goto bj
	}
	if I == aV {
		goto J
	}
	m.StepsLeft = b - 1
	eG = Fn6049(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eH = Fn6049(m, aV)
	a = m.M
	b = m.StepsLeft
	if eG == eH {
		goto J
	}
	ae = H
	af = I
t:
	m.StepsLeft = b - 1
	eI = Fn6049(m, af)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	m.StepsLeft = b - 1
	eK = Fn6049(m, eJ)
	a = m.M
	b = m.StepsLeft
	if eI-eK == 0 {
		goto I
	}
	ch = 8403775
	aW = 0
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ci == aW {
		ag = ch
		ah = aW
		goto u
	}
	aX = G + 1
	J = ch
	K = ci
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aY == 0 {
		goto bl
	}
	if K == aY {
		goto K
	}
	m.StepsLeft = b - 1
	eL = Fn6049(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eM = Fn6049(m, aY)
	a = m.M
	b = m.StepsLeft
	if eL == eM {
		goto K
	}
	ag = J
	ah = K
u:
	m.StepsLeft = b - 1
	eN = Fn6049(m, ah)
	a = m.M
	b = m.StepsLeft
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	m.StepsLeft = b - 1
	eP = Fn6049(m, eO)
	a = m.M
	b = m.StepsLeft
	if eN-eP == 0 {
		goto I
	}
	goto bh
bm:
	ae = cf
	af = aT
	goto t
bj:
	ae = H
	af = I
	goto t
J:
	ce = 1
	cf = H + ce
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cg != 0 {
		aU = aU + ce
		H = cf
		I = cg
		goto bi
	}
	goto bm
bn:
	ag = ck
	ah = aW
	goto u
bl:
	ag = J
	ah = K
	goto u
K:
	cj = 1
	ck = J + cj
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cl != 0 {
		aX = aX + cj
		J = ck
		K = cl
		goto bk
	}
	goto bn
ad:
	cm = 8581403
	cn = cm
	co = cm
	goto ae
af:
	a3 = 0
	goto z
ah:
	a3 = 0
	goto z
bo:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cx&64 != 0 {
		goto bp
	}
	if l0 != 0 {
		goto bq
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if fa != 0 {
		goto c
	}
	cB = 8581403
	cC = cB
	cD = cB
br:
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	m.StepsLeft = b - 1
	Fn4545(m, r, 8452771, c)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto B
i:
	goto bo
ai:
	L = a5
	goto aj
al:
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	e1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	cv = a7 + 2
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(e0) | int64(int32(uint32(e1)>>19)&192<<(uint(cv)%32)))
	a6 = a6 + 16
	a7 = cv
	goto ak
bs:
	cE = 8581403
	if cx&16 != 0 {
		cF = cE
		cG = cE
		goto H
	}
	goto c
bp:
	if l0 == 0 {
		goto bs
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = cy & 1
	if cz != 0 {
		goto bt
	}
	cA = 80
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cy | cA
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if base.B2i32(e4&16 == 0)|cz != 0 {
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cF = e5 + 16
	cG = 8550478
	goto H
bt:
	cA = 16
	goto bu
bv:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if fb != 0 {
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cC = fc + 16
	cD = 8550478
	goto br
bq:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e6&1 == 0 {
		goto bv
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e7 + 16
	m.StepsLeft = b - 1
	Fn4545(m, r, 8563323, c+32)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto A
aF:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cI&64 != 0 {
		goto j
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = fp - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto j
	}
	if cI&128 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto j
aG:
	aj = cK
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cL == 0 {
		fF = *(*int32)(unsafe.Add(a, _consts[55]))
		fG = 11250064
		fH = *(*int32)(unsafe.Add(a, _consts[56]))
		cR = 2
		cS = 0
		*(*int32)(unsafe.Add(a, uint32(fF+fH<<(uint(cR)%32)))) = cS
		fI = *(*int32)(unsafe.Add(a, _consts[57]))
		fJ = *(*int32)(unsafe.Add(a, _consts[56]))
		*(*int32)(unsafe.Add(a, uint32(fI+fJ<<(uint(cR)%32)))) = cS
		goto aH
	}
	ak = *(*int32)(unsafe.Add(a, _consts[56]))
	fq = *(*int32)(unsafe.Add(a, _consts[58]))
	if ak == fq {
		goto bx
	}
	cO = ak
	cP = cL
by:
	fA = *(*int32)(unsafe.Add(a, _consts[55]))
	cQ = 2
	*(*int32)(unsafe.Add(a, uint32(fA+cO<<(uint(cQ)%32)))) = cP
	fB = *(*int32)(unsafe.Add(a, _consts[57]))
	fC = 11250064
	fD = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(fB+fD<<(uint(cQ)%32)))) = d
	fE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = fE + 1
	aj = aj + 8
	goto bw
bx:
	if ak != 0 {
		goto bz
	}
	ba = 8
bA:
	*(*int32)(unsafe.Add(a, _consts[58])) = ba
	fr = 11250072
	fs = *(*int32)(unsafe.Add(a, _consts[55]))
	cM = 2
	cN = 4
	m.StepsLeft = b - 1
	ft = Fn6158(m, fs, ba<<(uint(cM)%32)|cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[55])) = ft
	fu = 11250076
	fv = *(*int32)(unsafe.Add(a, _consts[57]))
	fw = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	fx = Fn6158(m, fv, fw<<(uint(cM)%32)+cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[57])) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aj)))
	fz = *(*int32)(unsafe.Add(a, _consts[56]))
	cO = fz
	cP = fy
	goto by
bz:
	ba = ak << 1
	goto bA
s:
	if l0 != 0 {
		goto bB
	}
bC:
	ax = s + 1
	ay = e + 28
	dH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dH&64 != 0 {
		e = ay
		s = ax
		goto e
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	dI = gD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	if dI != 0 {
		e = ay
		s = ax
		goto e
	}
	if dH&128 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	e = ay
	s = ax
	goto e
aI:
	be = bd
	bf = al + 8
	am = bc
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 0 {
		cV = am
		goto aJ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fL&33554431 != 0 {
		goto bF
	}
	cU = am
bG:
	be = be - 1
	bf = bf + 16
	am = cU
	goto bE
bF:
	cT = am | 256
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	cU = cT
	goto bG
aK:
	base.MemoryCopy(m, bh, al-16, bg)
	goto aL
aO:
	bj = cZ
	goto aP
aQ:
	c0 = 1
	ap = ap + c0
	bi = bi + 8
	cX = bj + c0
	goto aN
aR:
	if k&3 == 0 {
		w = k
		goto q
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fN == 0 {
		goto bH
	}
	aq = k + 1
	if aq&3 == 0 {
		w = aq
		goto q
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fO == 0 {
		N = aq
		goto r
	}
	ar = k + 2
	if ar&3 == 0 {
		w = ar
		goto q
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fP == 0 {
		N = ar
		goto r
	}
	c1 = 3
	as = k + c1
	if as&c1 == 0 {
		w = as
		goto q
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fQ == 0 {
		N = as
		goto r
	}
	bk = k + 4
	if bk&3 != 0 {
		N = bk
		goto r
	}
	w = bk
q:
	c2 = w - 5
	c3 = w - 4
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = 4
	c5 = c2 + c4
	bl = c3 + c4
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	c7 = -2139062144
	if (16843008-c6|c6)&c7 == c7 {
		c2 = c5
		c3 = bl
		goto bI
	}
	c8 = c5
	bm = bl
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = 1
	da = c8 + c9
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if fR != 0 {
		c8 = da
		bm = bm + c9
		goto bJ
	}
	N = da
r:
	db = N - k
bK:
	fS = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	dc = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, k, db, 1)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4558(m, dc)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dc
	fV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dd = fV | 16777216
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dd
	Q = dd
	goto F
bH:
	db = 0
	goto bK
aT:
	O = df
	goto aU
aV:
	dr = O - i
	goto a0
aW:
	dq = 0
	goto aZ
a1:
	f6 = *(*int32)(unsafe.Add(a, _consts[17]))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+252))
	dt = Q | 16777344
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f7
	du = dt
	goto a2
a3:
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = dw + 4
	f8 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = dx
	dz = dx + f8<<3
	goto a4
a6:
	f9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ga = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	dB = m.T0[ga].(func(*base.Module, int32) int32)(m, f9)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4558(m, dB)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dB
	goto G
a8:
	gf = *(*int32)(unsafe.Add(a, uint32(R)))
	gg = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	dE = m.T0[gg].(func(*base.Module, int32) int32)(m, gf)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4558(m, dE)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dE
	goto a9
bB:
	m.StepsLeft = b - 1
	Fn2872(m, l0, d, f, 16)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if gk != 95 {
		goto b
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if gl != 95 {
		goto b
	}
	h = f + 16
	gm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch gm - 5 {
	case 0:
		goto bL
	case 1:
		goto bM
	case 2:
		goto bN
	default:
	case 5:
		goto bO
	case 6:
		goto bP
	case 7:
		goto bQ
	case 8:
		goto bR
	}
b:
	goto bC
d:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gC | 1073741824
	goto b
bR:
	m.StepsLeft = b - 1
	gB = Fn6131(m, h, 8476573, 13)
	a = m.M
	b = m.StepsLeft
	if gB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d
	goto b
bS:
	m.StepsLeft = b - 1
	gz = Fn6131(m, h, 8449049, 11)
	a = m.M
	b = m.StepsLeft
	if gz == 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	gA = Fn6131(m, h, 8476601, 11)
	a = m.M
	b = m.StepsLeft
	if gA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = d
	goto b
bU:
	m.StepsLeft = b - 1
	gy = Fn6131(m, h, 8471418, 10)
	a = m.M
	b = m.StepsLeft
	if gy != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d
	goto b
bQ:
	m.StepsLeft = b - 1
	gx = Fn6131(m, h, 8514326, 12)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = d
	goto b
bV:
	m.StepsLeft = b - 1
	gv = Fn6131(m, h, 8407109, 7)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	gw = Fn6131(m, h, 8406988, 7)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = d
	goto d
bM:
	m.StepsLeft = b - 1
	gu = Fn6131(m, h, 8464400, 6)
	a = m.M
	b = m.StepsLeft
	if gu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = d
	goto b
bL:
	m.StepsLeft = b - 1
	gs = Fn6131(m, h, 8408094, 5)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	gt = Fn6131(m, h, 8407474, 5)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = d
	goto d
bO:
	m.StepsLeft = b - 1
	gr = Fn6131(m, h, 8408299, 10)
	a = m.M
	b = m.StepsLeft
	if gr != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = d
	goto b
bP:
	m.StepsLeft = b - 1
	gp = Fn6131(m, h, 8408287, 11)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = d
	gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gq | 2097152
	goto b
bN:
	m.StepsLeft = b - 1
	gn = Fn6131(m, h, 8485098, 7)
	a = m.M
	b = m.StepsLeft
	if gn != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = d
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d
	goto d
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = d
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = d
	goto d
bD:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	e = ay
	s = ax
	goto e
ao:
	U = 0
	goto ar
at:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(dU+aC))) = uint8(gN)
	aC = aC + 1
	goto as
au:
	m.StepsLeft = b - 1
	gP = Fn4509(m, j)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = gQ
	goto av
C:
	d3 = 0
	goto ax
ay:
	if l0 == 0 {
		goto bY
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = gV + 16
	d6 = 8550478
bZ:
	gW = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d5
	m.StepsLeft = b - 1
	Fn4545(m, r, 8426720, c+16)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto az
bY:
	d4 = 8581403
	d5 = d4
	d6 = d4
	goto bZ
}
func Fn3856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, cB, c, aT, K, ab, aU, aV, ac, g, e, aW, n, ad, cC, aX int32
	var cD, cE, cF, w, cG, cH, cI, x, ae, aY, af, cJ, cK, j, aZ, cL int32
	var cM, k, cN, L, a0, cO, a1, ag, y, ah, ai, cP, aj, ak, al, a2 int32
	var a3, a4, am, a5, an, ao, N, cQ, h, cR, O, cS, P, cT, a6, Q int32
	var cU, ap, r, a7, a8, a9, ba, aq, bb, bc, bd, ar, be, bf, cV, z int32
	var R, as, at, au, bg, bh, bi, av, bj, aw, cW, bk, bl, S, ax, ay int32
	var bm, cX, bn, cY, cZ, bo, bp, c0, c1, c2, c3, o, c4, c5, bq, d int32
	var br, az, aA, c6, c7, A, bs, c8, bt, c9, da, db, aB, dc, bu, dd int32
	var bv, de, df, dg, bw, dh, di, dj, aC, dk, bx, dl, by, dm, dn, aD int32
	var do, bz, i, B, bA, dp, aE, bB, dq, bC, dr, ds, dt, bD, du, dv int32
	var dw, s, dx, dy, bE, dz, dA, bF, dB, C, dC, dD, bG, bH, bI, dE int32
	var aF, bJ, dF, T, dG, U, bK, dH, V, bL, bM, bN, dI, bO, aG, dJ int32
	var dK, dL, dM, bP, W, dN, l, dO, dP, dQ, aH, dR, bQ, dS, bR, dT int32
	var dU, dV, dW, bS, dX, dY, D, bT, dZ, bU, E, d0, d1, d2, d3, d4 int32
	var t, d5, d6, bV, d7, d8, d9, f, aI, aJ, ea, X, bW, F, eb, aK int32
	var aL, bX, bY, u, Y, ec, ed, bZ, v, Z, ee, b0, ef, b1, eg, eh int32
	var p, ei, b2, ej, aM, b3, ek, G, b4, el, b5, em, en, eo, b6, b7 int32
	var ep, b8, b9, eq, H, er, es, et, ca, cb, eu, cc, ev, ew, cd, ex int32
	var aN, ey, ce, ez, eA, cf, eB, aO, aP, eC, eD, q, eE, cg, eF, eG int32
	var ch, I, ci, eH, cj, eI, eJ, eK, ck, cl, eL, cm, cn, eM, J, eN int32
	var eO, eP, co, cp, eQ, cq, cr, eR, eS, cs, eT, eU, ct, cu, eV, cv int32
	var aQ, eW, eX, eY, eZ, cw, aa, e0, cx, e1, e2, e3, e4, e5, aR, e6 int32
	var cy, e7, cz, e8, e9, fa, fb, cA int32
	var fc, fd, fe, ff, fg, fh, fi int64
	_ = dX
	aS = 0
	cB = m.G0
	c = cB - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K&6|base.B2i32(K == 8) == aS {
		goto D
	}
	ab = l0 + aT
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	ac = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac
	g = l0 + 4
	e = ab
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aW - 7 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	case 3:
		goto H
	}
	if base.B2i32(K != 8)|aW == 0 {
		goto I
	}
J:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ct == 10 {
		goto K
	}
	cv = e
	aQ = ct
L:
	switch aQ {
	case 0:
		cw = 8464064
		goto s
	default:
	case 2:
		goto M
	case 3:
		goto N
	case 8:
		goto O
	}
	m.StepsLeft = b - 1
	eZ = Fn2802(m, aQ)
	a = m.M
	b = m.StepsLeft
	aa = eZ
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	m.StepsLeft = b - 1
	Fn4553(m, 8458858, c)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
k:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e4&6 == 0 {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = l0 + e5
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+9)))
	if e6 == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aR)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	if cz != 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	Fn4336(m, e8)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
l:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = fa + 28
P:
	m.G0 = c + 112
	m.StepsLeft = b
	return cA
D:
	if K != 1 {
		ab = 0
		goto r
	}
	ab = aT
	goto r
b:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = fb
	goto P
c:
	m.StepsLeft = b - 1
	Fn241(m, l)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto k
Q:
	cx = 0
	m.StepsLeft = b - 1
	Fn4551(m, cx, 8473677, cx)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+88)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto c
H:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	e = eT + 8
	goto E
G:
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	if V != 0 {
		goto R
	}
S:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bM == 10 {
		goto T
	}
	bO = e
	aG = bM
U:
	switch aG {
	case 0:
		bP = 8464064
		goto t
	default:
	case 2:
		goto V
	case 3:
		goto W
	case 8:
		goto X
	}
	m.StepsLeft = b - 1
	dM = Fn2802(m, aG)
	a = m.M
	b = m.StepsLeft
	W = dM
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn4553(m, 8458858, c+16)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto k
F:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cC = *(*int32)(unsafe.Add(a, _consts[46]))
	aX = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(ad) < uint32((cC-aX)>>4) {
		goto Y
	}
	m.StepsLeft = b - 1
	cD = Fn2977(m, aU, aV, ad)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
Z:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cF&12 == 0 {
		o = n
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(cG) < 2 {
		o = n
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = cI
	ae = ac
	aY = aS
	af = cH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		o = n
		goto e
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if cJ&4 != 0 {
		goto ab
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+20))
	j = cK
	aZ = x + 24
ac:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if cL != 0 {
		goto ad
	}
	bo = ae
ae:
	x = aZ
	ae = bo
	aY = j
	af = af - 1
	goto aa
Y:
	*(*int32)(unsafe.Add(a, _consts[44])) = aX + ad<<4
	goto Z
a:
	m.StepsLeft = b
	return 0
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bq = 0
	d = c5
	br = bq
	az = bq
	aA = c4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto k
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if c6&4 != 0 {
		goto ag
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = c7
	bs = d + 24
ah:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if c8 != 0 {
		goto ai
	}
	bK = az
aj:
	d = bs
	br = A
	az = bK
	aA = aA - 1
	goto af
ak:
	m.StepsLeft = b - 1
	bp = Fn4449(m, w)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if c1&64 != 0 {
		o = bp
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c2 - 1
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	o = c3
	goto e
ab:
	j = aY
	aZ = x + 16
	goto ac
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if j == 0 {
		goto al
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cO != 2 {
		goto am
	}
an:
	ag = a0
	y = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == y {
		goto ap
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if j == ah {
		S = y
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai == cP {
		goto aq
	}
ar:
	ag = ag + 16
	y = y + 1
	goto ao
u:
	bm = ay - 1
	if uint32(ax) <= uint32(bm) {
		goto as
	}
	bn = bm
at:
	cY = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+bn<<4)+11)))
	if cZ&6 != 0 {
		goto ak
	}
au:
	bo = ay + 1
	goto ae
al:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ax = cN
	ay = ae
	goto u
f:
	ax = L
	ay = S + 1
	goto u
v:
	if bk&16384 != 0 {
		goto av
	}
	bl = -1
aw:
	S = bl
	goto f
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = cW
	goto v
ax:
	ao = a0
	N = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == N {
		bk = a1
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	if h&3 == 0 {
		r = h
		goto g
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cR == 0 {
		goto az
	}
	O = h + 1
	if O&3 == 0 {
		r = O
		goto g
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cS == 0 {
		z = O
		goto h
	}
	P = h + 2
	if P&3 == 0 {
		r = P
		goto g
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cT == 0 {
		z = P
		goto h
	}
	a6 = 3
	Q = h + a6
	if Q&a6 == 0 {
		r = Q
		goto g
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cU == 0 {
		z = Q
		goto h
	}
	ap = h + 4
	if ap&3 != 0 {
		z = ap
		goto h
	}
	r = ap
g:
	a7 = r - 5
	a8 = r - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 4
	ba = a7 + a9
	aq = a8 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	bc = -2139062144
	if (16843008-bb|bb)&bc == bc {
		a7 = ba
		a8 = aq
		goto aA
	}
	bd = ba
	ar = aq
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	bf = bd + be
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cV != 0 {
		bd = bf
		ar = ar + be
		goto aB
	}
	z = bf
h:
	R = z - h
aC:
	if cQ == R {
		goto aD
	}
aE:
	ao = ao + 16
	N = N + 1
	goto ay
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a1&67108864 == 0 {
		goto ax
	}
	goto an
aq:
	aj = 0
	if ai == aj {
		an = aj
		goto w
	}
	ak = j + 16
	al = ah + 16
	a2 = ai
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a3 == a4 {
		goto aG
	}
	an = a3 - a4
w:
	if an == 0 {
		S = y
		goto f
	}
	goto ar
aG:
	am = 1
	a5 = a2 - am
	if a5 != 0 {
		ak = ak + am
		al = al + am
		a2 = a5
		goto aF
	}
	an = aj
	goto w
az:
	R = 0
	goto aC
aD:
	as = 0
	if R == as {
		aw = as
		goto x
	}
	at = j + 16
	au = h
	bg = R
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bh == bi {
		goto aI
	}
	aw = bh - bi
x:
	if aw == 0 {
		S = N
		goto f
	}
	goto aE
aI:
	av = 1
	bj = bg - av
	if bj != 0 {
		at = at + av
		au = au + av
		bg = bj
		goto aH
	}
	aw = as
	goto x
av:
	bl = L
	goto aw
as:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if cX&64 == 0 {
		goto au
	}
	bn = ax
	goto at
ag:
	A = br
	bs = d + 16
	goto ah
ai:
	if A != 0 {
		goto aJ
	}
	if az&1 != 0 {
		goto aK
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	do = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = do + 1
	bz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	i = aD + bz<<4 + 32
	B = bz
aL:
	bA = B - 1
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if uint32(bB) <= uint32(bA) {
		goto aM
	}
	bC = bA
aN:
	dr = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+bC<<4)+11)))
	if ds&6 == 0 {
		goto y
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dt == 10 {
		goto aO
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dw&12 != 0 {
		goto aP
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dA != 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	C = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 111669149697
	fd = *(*int64)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dD
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	U = B
n:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = U + 1
	bK = base.B2i32(A != 0)
	goto aj
aJ:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	bt = Fn2982(m, g, A, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bt != 0 {
		dg = *(*int32)(unsafe.Add(a, uint32(c)+108))
		i = bt
		B = dg
		goto aL
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if da&6 == 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = l0 + db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+9)))
	if dc == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	dd = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dd - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn4336(m, de)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
aK:
	bw = 0
	m.StepsLeft = b - 1
	Fn4551(m, bw, 8473735, bw)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if di&6 == 0 {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = l0 + dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+9)))
	if dk == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aC)))
	dl = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dl - 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	Fn4336(m, dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
y:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bG&65280 == 0 {
		T = d
		goto z
	}
	if bG&255 == 10 {
		goto aS
	}
	aF = d
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	dF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dF + 1
	T = aF
z:
	fe = *(*int64)(unsafe.Add(a, uint32(T)))
	dG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(i))) = fe
	U = B
	goto n
aM:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+5)))
	if dq&64 == 0 {
		goto y
	}
	bC = bB
	goto aN
aO:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	du = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = du + 1
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	U = B
	goto n
aP:
	m.StepsLeft = b - 1
	s = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 111669149698
	fc = *(*int64)(unsafe.Add(a, uint32(d)))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dy
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fc
	bE = 778
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	dz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	U = dz
	goto n
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dB + 1
	goto aR
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = bH + 8
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+17)))
	if dE == 0 {
		T = bI
		goto z
	}
	aF = bI
	goto aT
aU:
	m.StepsLeft = b - 1
	l = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, V, e, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if l == 0 {
		goto aV
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bT != 0 {
		goto aW
	}
aX:
	bU = 0
	E = ac
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if d3 != 0 {
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	t = m.T0[d4].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if d6 != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bV == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32, int32))(m, l, c+88)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if d8 != 0 {
		goto c
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch d9 - 4 {
	case 0:
		goto o
	default:
		goto Q
	case 2:
		goto aZ
	}
R:
	bL = *(*int32)(unsafe.Add(a, uint32(V)+252))
	if bL != 0 {
		goto aU
	}
	goto S
T:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	bO = bN + 8
	aG = dI
	goto U
t:
	W = bP
	goto m
W:
	bP = 8477836
	goto t
V:
	W = 8481809
	goto m
X:
	dJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	W = dL + 16
	goto m
aV:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dP&6 == 0 {
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = l0 + dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+9)))
	if dR == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = dS - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = b - 1
	Fn4336(m, dT)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
p:
	dV = *(*int32)(unsafe.Add(a, _consts[4]))
	if dV != 0 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dW + 16
	bS = 0
	m.StepsLeft = b - 1
	dX = Fn2795(m, bS, bS, 8438233, c+32)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
aW:
	m.StepsLeft = b - 1
	m.T0[bT].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aX
A:
	eR = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	m.T0[eR].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cs = cq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cs
	bU = cr
	E = cs
	goto aY
o:
	if bU&1 != 0 {
		goto a0
	}
	aN = E - 1
	ey = *(*int32)(unsafe.Add(a, _consts[46]))
	ce = *(*int32)(unsafe.Add(a, _consts[44]))
	if 17 <= uint32(ey-ce) {
		goto a1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	cf = Fn2977(m, eA, aN, 1)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	aO = cf
a2:
	aP = aO + E<<4
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if eC == 10 {
		goto a3
	}
	q = t
a4:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if eE != 0 {
		goto a5
	}
	ch = aO
a6:
	I = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(ci) <= uint32(aN) {
		goto a7
	}
	cj = aN
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(I)+28))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI+cj<<4)+11)))
	if eJ&2 == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ck == 0 {
		goto a9
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cm = eL + 16
	cn = 8550478
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eK + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8510108, c+48)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 111669149697
	fh = *(*int64)(unsafe.Add(a, uint32(q)))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = eO
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(aP+32))) = J
	co = 778
bb:
	*(*int32)(unsafe.Add(a, uint32(aP+40))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	*(*int32)(unsafe.Add(a, uint32(cp)+28)) = eQ + 1
	cq = E
	cr = 0
	goto A
aZ:
	f = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < aI {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aI <= 47 {
		goto bc
	}
bd:
	X = f + 16
	bW = c + 84
	F = 0
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aK = base.B2i32(eb == 45)
	aL = int32(*(*int8)(unsafe.Add(a, uint32(X+aK))))
	if base.B2i32(aL == 48)&base.B2i32(2 <= uint32(aJ)) != 0 {
		v = F
		goto d
	}
	bX = aJ - aK
	bY = 10
	if base.B2i32(bY < bX)|base.B2i32(bX == bY)&base.B2i32(51 <= aL) != 0 {
		v = F
		goto d
	}
	u = aL - 48
	Y = aK + 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = u
	if aJ == Y {
		goto bf
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(X+Y))))
	bZ = (ed - 48) & 255
	if 9 < uint32(bZ) {
		v = F
		goto d
	}
	u = u*10 + bZ
	Y = Y + 1
	goto be
i:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	Z = Fn2982(m, g, f, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if Z == 0 {
		goto bg
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if eg == 10 {
		goto bh
	}
	p = t
bi:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ei != 0 {
		goto bj
	}
bk:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b3 = aM - 1
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if uint32(b4) <= uint32(b3) {
		goto bl
	}
	b5 = b3
bm:
	em = *(*int32)(unsafe.Add(a, uint32(G)+28))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+b5<<4)+11)))
	if en&2 == 0 {
		goto C
	}
	eo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if b6 == 0 {
		goto bn
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b8 = ep + 16
	b9 = 8550478
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eo + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8510108, c - -64)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = 111669149697
	ff = *(*int64)(unsafe.Add(a, uint32(p)))
	es = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = es
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(Z))) = H
	ca = 778
bp:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cb&64 != 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = eu - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto q
	}
	if cb&128 == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
q:
	cq = aM
	cr = 1
	goto A
bc:
	if aI != 45 {
		goto i
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ea-58)&255) < 246 {
		goto i
	}
	goto bd
br:
	if v != 0 {
		goto o
	}
	goto i
d:
	goto br
bf:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ec == 45 {
		goto bs
	}
	if u < 0 {
		v = F
		goto d
	}
bt:
	v = 1
	goto d
bs:
	if u-1 < 0 {
		v = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0 - u
	goto bt
bq:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto q
bu:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto c
bg:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b0&64 != 0 {
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = ef - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto c
	}
	if b0&128 == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
bh:
	eh = *(*int32)(unsafe.Add(a, uint32(t)))
	p = eh + 8
	goto bi
bj:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	ej = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ej + 1
	goto bk
C:
	et = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = fg
	ca = et
	goto bp
bl:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if el&64 == 0 {
		goto C
	}
	b5 = b4
	goto bm
bn:
	b7 = 8581403
	b8 = b7
	b9 = b7
	goto bo
a0:
	cd = 0
	m.StepsLeft = b - 1
	Fn4551(m, cd, 8473735, cd)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto c
a1:
	*(*int32)(unsafe.Add(a, _consts[44])) = ce + 16
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = ez
	goto a2
a3:
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	q = eD + 8
	goto a4
B:
	eP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fi = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(aP+32))) = fi
	co = eP
	goto bb
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	eF = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = eF + 1
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = eG
	goto a6
a7:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if eH&64 == 0 {
		goto B
	}
	cj = ci
	goto a8
a9:
	cl = 8581403
	cm = cl
	cn = cl
	goto ba
I:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto J
K:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	cv = cu + 8
	aQ = eV
	goto L
s:
	aa = cw
	goto j
N:
	cw = 8477836
	goto s
M:
	aa = 8481809
	goto j
O:
	eW = *(*int32)(unsafe.Add(a, uint32(cv)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	aa = eY + 16
	goto j
}
func Fn4191(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bn, d, c, h, bo, bp, ag, bq, ah, br, ai, bs, bt, aj, bu int32
	var bv, bw, ak, bx, al, by, am, bz, an, ao, ap, aq, bA, bB, bC, bD int32
	var bE, bF, ar, bG, as, bH, I, bI, at, bJ, au, av, bK, aw, bL, bM int32
	var ax, ay, bN, az, bO, bP, bQ, bR, bS, aA, bT, bU, bV, bW, J, bX int32
	var bY, bZ, aB, b0, K, b1, b2, b3, b4, b5, b6, b7, aC, b8, aD, b9 int32
	var ca, cb, cc, aE, cd, ce, aF, aG, cf, aH, aI, cg, ch, ci, cj, aJ int32
	var L, ck, N, cl, cm, cn, co, cp, o, cq, i, cr, cs, ct, p, x int32
	var cu, cv, cw, aK, cx, aL, cy, aM, aN, y, cz, cA, k, O, cB, aO int32
	var cC, j, f, P, Q, cD, aP, z, aQ, q, cE, R, S, aR, aS, l int32
	var A, cF, cG, aT, n, B, cH, cI, cJ, aU, cK, aV, cL, aW, aX, C int32
	var cM, cN, T, aY, cO, cP, U, V, cQ, aZ, W, a0, D, E, cR, a1 int32
	var cS, cT, a2, X, a3, Y, a4, r, Z, cU, a5, cV, cW, a6, aa, cX int32
	var cY, ab, cZ, c0, c1, F, a7, c2, c3, c4, c5, c6, c7, c8, a8, c9 int32
	var da, s, db, dc, dd, de, df, dg, a9, dh, ba, di, dj, ac, dk, dl int32
	var bb, dm, t, dn, do, dp, dq, dr, ds, bc, dt, du, dv, dw, ad, ae int32
	var dx, dy, dz, dA, dB, dC, dD, dE, bd, dF, g, be, e, u, dG, dH int32
	var bf, dI, dJ, v, dK, dL, dM, dN, G, dO, bg, af, dP, bh, dQ, dR int32
	var dS, dT, bi, H, bj, dU, dV, dW, dX int32
	var bk, bl, dY, dZ, bm float64
	_, _, _ = bB, bD, cO
	w = 0
	bn = m.G0
	d = bn - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == w {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch h - 512 {
	case 0:
		goto x
	case 1, 2:
		goto y
	case 3, 4, 6, 7, 8, 14, 16, 17:
		goto b
	case 5:
		goto z
	case 9:
		goto A
	case 10, 11:
		goto B
	case 12, 13:
		goto C
	case 15:
		goto D
	case 18:
		goto E
	default:
	}
	switch h - 257 {
	case 0:
		goto F
	case 1:
		goto b
	case 2, 3:
		goto G
	case 4:
		goto H
	default:
	}
	switch h - 128 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if h == 0 {
		goto K
	}
	if h == 269 {
		goto L
	}
	if h == 275 {
		goto M
	}
	if h == 549 {
		goto N
	}
	if h == 771 {
		goto O
	}
	if h != 777 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4191(m, c+16)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
P:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn325(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dV = Fn305(m, d+16)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dV
	goto b
H:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if dF != 64 {
		goto b
	}
	g = d + 16
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = bd + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u != 5 {
		goto l
	}
	bk = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(bk, bk) != 0 {
		goto l
	}
	bj = 0
Q:
	if bj == 0 {
		goto b
	}
	goto c
y:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4191(m, c+12)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
N:
	m.StepsLeft = b - 1
	Fn4191(m, c+12)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4191(m, c+12)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto b
I:
	ad = 0
	ae = c + 12
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dx) <= uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4191(m, ae)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ad = ad + 1
	ae = ae + 4
	goto R
M:
	du = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	dv = Fn4202(m, d+16, du)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto c
	}
	goto b
z:
	ba = c + 8
	m.StepsLeft = b - 1
	Fn4191(m, ba)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4191(m, c+12)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if dk != 64 {
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if dl != 6 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if dm != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4200(m, bb)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	dp = Fn4201(m, d+16, t, do)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dr&64 != 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = ds - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, t)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
m:
	if dp != 0 {
		goto c
	}
	goto b
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+2)))
	m.StepsLeft = b - 1
	s = Fn4198(m, c9, da, d+12)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	dd = Fn4199(m, d+16, s, dc)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if df&64 != 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = dg - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, s)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
n:
	if dd != 0 {
		goto c
	}
	goto b
K:
	m.StepsLeft = b - 1
	c7 = Fn4197(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto c
	}
	goto b
J:
	m.StepsLeft = b - 1
	c5 = Fn4196(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto c
	}
	goto b
x:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cj == 0 {
		goto P
	}
	aJ = c + 12
	L = c + 8
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ck&1 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if cl != 512 {
		goto o
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	cn = cm | 1
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(cn)
o:
	m.StepsLeft = b - 1
	Fn4191(m, L)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4191(m, aJ)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if cq != 64 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cr != 64 {
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	switch cs - 6 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		goto b
	}
O:
	aC = c + 8
	m.StepsLeft = b - 1
	Fn4191(m, aC)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if b9 != 64 {
		goto U
	}
	aE = 8
	m.StepsLeft = b - 1
	cd = Fn4375(m, aD+aE)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto V
	}
	aF = aE
W:
	aG = aC + aF
	cf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cf != 0 {
		goto X
	}
	aH = -4
Y:
	aI = aG + aH
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	m.StepsLeft = b - 1
	Fn325(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg
	m.StepsLeft = b - 1
	Fn4191(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
E:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bX == 512 {
		goto Z
	}
aa:
	aB = c + 8
	m.StepsLeft = b - 1
	Fn4191(m, aB)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(aB)))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if b1 != 64 {
		goto ab
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if b3 == 1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn325(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bT != 64 {
		goto b
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	bV = Fn4195(m, d+16, bU, aA+8)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto c
	}
	goto b
L:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if bO != 64 {
		goto b
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	bQ = Fn4194(m, d+16, bP, az+8)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto c
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ar = c + 12
	m.StepsLeft = b - 1
	Fn4191(m, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if bH != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4375(m, as+8)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bJ = base.B2i32(at == 525)
	if I^bJ == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(ar)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if bK != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn4375(m, av+8)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bM == 525 {
		goto ae
	}
	if I&aw != 0 {
		goto af
	}
	ay = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	goto c
B:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ak = c + 12
	m.StepsLeft = b - 1
	Fn4191(m, ak)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if by != 64 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(ak)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bz != 64 {
		goto b
	}
	an = d + 16
	ao = 8
	ap = am + ao
	aq = al + ao
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bA == 522 {
		goto ah
	}
	m.StepsLeft = b - 1
	bD = Fn4405(m, an, ap, aq)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
ai:
	goto c
A:
	m.StepsLeft = b - 1
	Fn4191(m, c+8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ag = c + 12
	m.StepsLeft = b - 1
	Fn4191(m, ag)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if br != 64 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bs != 64 {
		goto b
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	aj = 8
	m.StepsLeft = b - 1
	bu = Fn4193(m, d+16, bt, ah+aj, ai+aj)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
ah:
	m.StepsLeft = b - 1
	bB = Fn4404(m, an, ap, aq)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto ai
ad:
	if at == 525 {
		goto aj
	}
	au = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	goto c
aj:
	au = 3
	goto ak
ae:
	if (I|aw)&1 != 0 {
		goto al
	}
	ax = 2
am:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	goto c
al:
	ax = 3
	goto am
af:
	ay = 3
	goto ag
Z:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	bZ = bY | 1
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(bZ)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4191(m, c+12)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
ac:
	m.StepsLeft = b - 1
	Fn4191(m, c+12)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn325(m, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
U:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca != 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	Fn4191(m, c+16)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
an:
	m.StepsLeft = b - 1
	Fn4191(m, c+12)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ao
V:
	aF = 4
	goto W
X:
	aH = 0
	goto Y
S:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch cW - 4 {
	case 0:
		goto ap
	default:
		goto b
	case 2:
		goto aq
	}
T:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch ct - 4 {
	case 0:
		goto ar
	default:
		goto b
	case 2:
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < P {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P <= 47 {
		goto as
	}
at:
	aP = 16
	z = f + aP
	aQ = d + aP
	q = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = base.B2i32(cE == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(z+R))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(Q)) != 0 {
		n = q
		goto d
	}
	aR = Q - R
	aS = 10
	if base.B2i32(aS < aR)|base.B2i32(aR == aS)&base.B2i32(51 <= S) != 0 {
		n = q
		goto d
	}
	l = S - 48
	A = R + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l
	if Q == A {
		goto av
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	aT = (cG - 48) & 255
	if 9 < uint32(aT) {
		n = q
		goto d
	}
	l = l*10 + aT
	A = A + 1
	goto au
ar:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cu&4 != 0 {
		goto aw
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = aL + (cy|x)<<2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == -1 {
		goto g
	}
	y = aN + aL
	cz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if x == cz {
		goto ay
	}
az:
	aM = y + 12
	goto ax
aA:
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	if aO&65280 == 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cC + 1
	goto c
h:
	goto aA
g:
	k = 0
	goto h
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(cv) <= uint32(x) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aK = cw + x<<4
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if cx != 0 {
		k = aK
		goto h
	}
	goto g
ay:
	cA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cA == 0 {
		k = y
		goto h
	}
	goto az
p:
	if r == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	if a5&65280 == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cV + 1
	goto c
e:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aY == 0 {
		goto aB
	}
	U = aY
aC:
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(V+(cQ|U)<<2)))
	if aZ == -1 {
		goto q
	}
	W = aZ + V
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if a0 == f {
		Y = W
		goto r
	}
	D = W
	E = a0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(cR != U) != 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a1 != cS {
		goto s
	}
	m.StepsLeft = b - 1
	cT = Fn6131(m, E+16, f+16, a1)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		Y = D
		goto r
	}
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a2 == -1 {
		goto q
	}
	X = a2 + V
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a3 != f {
		D = X
		E = a3
		goto aD
	}
	Y = X
r:
	a4 = Y
aE:
	r = a4
	goto p
as:
	if P != 45 {
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((cD-58)&255) < 246 {
		goto e
	}
	goto at
aF:
	if n == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cH&4 != 0 {
		goto aG
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = aV + (cL|B)<<2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == -1 {
		goto i
	}
	C = aX + aV
	cM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == cM {
		goto aI
	}
aJ:
	aW = C + 12
	goto aH
d:
	goto aF
av:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cF == 45 {
		goto aK
	}
	if l < 0 {
		n = q
		goto d
	}
aL:
	n = 1
	goto d
aK:
	if l-1 < 0 {
		n = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0 - l
	goto aL
aM:
	r = T
	goto p
j:
	goto aM
i:
	T = 0
	goto j
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(cI) <= uint32(B) {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = cJ + B<<4
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if cK != 0 {
		T = aU
		goto j
	}
	goto i
aI:
	cN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cN == 0 {
		T = C
		goto j
	}
	goto aJ
aB:
	m.StepsLeft = b - 1
	cO = Fn4509(m, f)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = cP
	goto aC
q:
	a4 = 0
	goto aE
t:
	if F < 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if uint32(c2) <= uint32(F) {
		goto b
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(F+a7)+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 6
	c4 = *(*int32)(unsafe.Add(a, uint32(c3<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c4
	goto c
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aa)+16)))
	if 57 < cX {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = 0
	m.StepsLeft = b - 1
	cZ = Fn4343(m, aa+16, cY, d+12, ab, 1, ab, ab)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 4 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = c1
	goto t
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	F = a6
	goto t
l:
	switch be - 4 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	default:
	}
	if be != 18 {
		H = w
		goto k
	}
	m.StepsLeft = b - 1
	dG = Fn4375(m, e)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto aR
	}
	bf = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bf
f:
	H = 1
k:
	bj = H
	goto Q
u:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	goto f
v:
	m.StepsLeft = b - 1
	dS = Fn4350(m, e, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bi = dS
	goto u
aQ:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if bh&65280 != 0 {
		goto aT
	}
aU:
	m.StepsLeft = b - 1
	Fn4359(m, g)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
aP:
	switch u - 5 {
	case 0, 2:
		H = w
		goto k
	case 1:
		goto aV
	default:
	}
	m.StepsLeft = b - 1
	dM = Fn4361(m, e)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	G = dM
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	dO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dO&64 != 0 {
		goto aW
	}
	bg = 262
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bg
	goto f
aO:
	if u == 5 {
		goto aY
	}
	m.StepsLeft = b - 1
	dZ = Fn4360(m, e)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bm = dZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(g))) = bm
	goto f
aN:
	if u == 5 {
		goto a0
	}
	if u != 4 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = dI
	goto u
aR:
	bf = 3
	goto aS
a0:
	bl = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_gt(bl, float64(2.147483647e+09))|base.F64_lt(bl, float64(-2.147483648e+09)) != 0 {
		H = w
		goto k
	}
	goto v
aY:
	dY = *(*float64)(unsafe.Add(a, uint32(e)))
	bm = dY
	goto aZ
aV:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dK&64 != 0 {
		G = v
		goto w
	}
	dL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dL + 1
	G = v
	goto w
aW:
	bg = 6
	goto aX
aT:
	dQ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = dQ + 1
	goto aU
}
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bk, d, ac, bl, t, p, q, ad, D, ae, af, E, i, bm, c int32
	var ag, u, F, ah, G, bn, bo, bp, bq, H, br, v, bs, ai, I, bt int32
	var j, bu, aj, ak, al, J, K, L, N, bv, bw, am, an, O, bx, ao int32
	var k, l, by, bz, ap, bA, bB, bC, aq, bD, bE, bF, bG, ar, bH, bI int32
	var as, bJ, bK, bL, bM, bN, h, bO, at, au, av, bP, bQ, aw, bR, ax int32
	var bS, bT, P, bU, g, bV, ay, az, bW, bX, Q, R, bY, aA, S, aB int32
	var w, x, bZ, aC, b0, b1, aD, T, aE, U, aF, aG, V, b2, f, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, y, ch, ci int32
	var cj, ck, r, cl, cm, cn, co, cp, cq, aH, aI, cr, aJ, cs, aK, ct int32
	var z, W, X, aL, cu, aM, cv, cw, cx, cy, cz, aN, aO, aP, cA, Y int32
	var Z, cB, aQ, aR, cC, aS, cD, cE, A, cF, cG, cH, aT, aU, s, cI int32
	var cJ, cK, cL, cM, B, cN, cO, aV, cP, n, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, C, c5, c6, aW, c7, c8, aX int32
	var aY, c9, da, aZ, db, a0, dc, dd, de, df, a1, dg, a2, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, e, dq, a3, a4, dr, ds, dt, a5, du, dv int32
	var dw, dx, dy, dz, dA, a6, a7, a8, dB, dC, dD, dE, dF, dG, o, dH int32
	var dI, a9, dJ, dK, dL, dM, dN, ba, bb, bc, dO, dP, dQ, aa, dR, dS int32
	var bd, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, be, d3, bf, d4, d5 int32
	var d6, bg, d7, d8, bh, bi, d9, ea, eb, ec, ed, ee int32
	var ef, eg, bj int64
	_, _, _, _, _ = bO, bW, dN, dV, d6
	ab = 0
	bk = m.G0
	d = bk - 144
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, _consts[53]))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 328 <= uint32(ad-D) {
		goto r
	}
	ae = 344
	af = ad - q
	if uint32(af) <= uint32(ae) {
		goto s
	}
	E = af
t:
	m.StepsLeft = b - 1
	i = Fn4609(m, E)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[53])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + E
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 344
	c = i + 16
u:
	ag = *(*int32)(unsafe.Add(a, _consts[59]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&4 == 0 {
		goto v
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = ao
	k = ao
	l = ab
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if by&64 != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = bz - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	if k == 0 {
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bB&64 != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = bC - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
e:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, _consts[33]))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ar != 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if as == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	bM = Fn4212(m, bL, 8487518)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	h = bM
i:
	bO = 11252408
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = at
	*(*int32)(unsafe.Add(a, _consts[60])) = at + 1
	au = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bE
	av = 16
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = h + av
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bG + av
	m.StepsLeft = b - 1
	bP = Fn4528(m, au, 8395127, d+96)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aw&64 != 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = bR - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto f
	}
	if aw&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
f:
	bT = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	P = m.T0[bT].(func(*base.Module, int32) int32)(m, bP)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4417(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[61]))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az == 0 {
		goto A
	}
	Q = az
B:
	R = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(R+(bY|Q)<<2)))
	if aA == -1 {
		goto j
	}
	S = aA + R
	aB = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aB == g {
		U = S
		goto k
	}
	w = S
	x = aB
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bZ != Q) != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aC != b0 {
		goto l
	}
	m.StepsLeft = b - 1
	b1 = Fn6131(m, x+16, g+16, aC)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		U = w
		goto k
	}
l:
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aD == -1 {
		goto j
	}
	T = aD + R
	aE = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aE != g {
		w = T
		x = aE
		goto C
	}
	U = T
k:
	aF = U
D:
	if aF != 0 {
		k = g
		l = P
		goto w
	}
	aG = g
	V = P
E:
	b2 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	f = m.T0[b2].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	b4 = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = f
	m.StepsLeft = b - 1
	Fn4177(m, c, 1)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if b6&4 == 0 {
		goto F
	}
G:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if b9&128 != 0 {
		goto H
	}
I:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cf | cg
	y = *(*int32)(unsafe.Add(a, _consts[63]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ch&64 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = y
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = ck
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != 0 {
		goto L
	}
M:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cn&4 != 0 {
		goto N
	}
O:
	if p != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[59])) = c
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aH != 0 {
		goto R
	}
S:
	if t != 0 {
		goto T
	}
U:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if cy&16 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn4208(m, bl)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[37])) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cX&83 == 16 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[59])) = ag
	if l2 != 0 {
		goto Z
	}
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if c0 != 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if c1 != 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if c2 != 0 {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if c3&64 != 0 {
		goto c
	}
	if l2 != 0 {
		goto ab
	}
	if p != 0 {
		goto c
	}
ac:
	m.StepsLeft = b - 1
	Fn2488(m, c)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2509(m, c)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dp | 8
c:
	m.StepsLeft = b - 1
	e = Fn4183(m)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 0 {
		goto ad
	}
ae:
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(dw)
	m.StepsLeft = b - 1
	dx = Fn4216(m, d+116)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dx
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dz&4 != 0 {
		goto af
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+116))
	o = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto g
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dH&64 != 0 {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = dI - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
g:
	dK = *(*int32)(unsafe.Add(a, _consts[33]))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+100))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dN = 11252408
	ba = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ba + 1
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(d+bb))) = ba
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dG + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dL + bb
	m.StepsLeft = b - 1
	dO = Fn4528(m, bc, 8395114, d)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aa = m.T0[dQ].(func(*base.Module, int32) int32)(m, dO)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	bd = d + 120
	m.StepsLeft = b - 1
	dT = Fn4452(m, dS, aa, bd)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		o = aa
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = aa
	m.StepsLeft = b - 1
	dV = Fn4216(m, d+136)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = 144
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dX)
	if l2 == 0 {
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dY&32 == 0 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if dZ != 0 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if d0 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if d1 != 0 {
		goto b
	}
	if p == 0 {
		goto ah
	}
ai:
	d6 = 11252088
	bg = *(*int32)(unsafe.Add(a, _consts[33]))
	d7 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = d7 | 65536
	d8 = 145
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(d8)
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+52))
	*(*int32)(unsafe.Add(a, uint32(bh)+52)) = bi + 4
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
b:
	m.G0 = d + 144
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 328
	c = D
	goto u
s:
	E = ae
	goto t
a:
	m.StepsLeft = b
	return
m:
	bj = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = bj
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bj
	m.StepsLeft = b - 1
	ec = Fn4167(m, d - -64, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ec + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8458706, d+48)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = H + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8558874, d+80)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8501119, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if ag != 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u&268435456 != 0 {
		G = 8487398
		goto o
	}
	if u&1 != 0 {
		G = 8487515
		goto o
	}
	if u&2 != 0 {
		goto ak
	}
	ah = 8487262
al:
	G = ah
o:
	m.StepsLeft = b - 1
	Fn4144(m, F, G)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bo = Fn4210(m, F)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	H = m.T0[bq].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4417(m, H, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	if ai == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	I = Fn4427(m, ai, F)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if I == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if j != bu {
		goto n
	}
	aj = 16
	ak = v + aj
	al = I + aj
	if ak == al {
		goto am
	}
	J = ak
	K = al
	L = j
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto ao
	}
	N = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[7]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[7]))))
	if am == an {
		J = J + N
		K = K + N
		L = L - N
		goto an
	}
	O = am - an
q:
	if O != 0 {
		goto n
	}
p:
	m.StepsLeft = b - 1
	Fn4211(m, v, 1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aG = v
	V = H
	goto E
ak:
	ah = 8487070
	goto al
am:
	O = 0
	goto q
ao:
	O = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto q
x:
	m.StepsLeft = b - 1
	bH = Fn4212(m, ar, 8487264)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = bH
	goto i
y:
	bJ = *(*int32)(unsafe.Add(a, _consts[17]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	h = bK
	goto i
z:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto f
A:
	m.StepsLeft = b - 1
	bW = Fn4509(m, g)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = bX
	goto B
j:
	aF = 0
	goto D
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4558(m, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto G
H:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ca | 1024
	m.StepsLeft = b - 1
	cb = Fn4557(m)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cb
	m.StepsLeft = b - 1
	cd = Fn4557(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cd
	goto I
J:
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ci + 1
	goto K
L:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cl&64 == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = r
	goto M
ap:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cm + 1
	goto aq
N:
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = co | 536870912
	goto O
P:
	m.StepsLeft = b - 1
	cp = Fn4212(m, p, 8487264)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	goto Q
R:
	aI = 0
	m.StepsLeft = b - 1
	Fn4213(m, c+300, aH, aI, 1, aI)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto S
T:
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	aK = Fn4609(m, cs<<3)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	z = aK
	W = t + 12
	X = ab
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if !(uint32(X) < uint32(aL)) {
		*(*int32)(unsafe.Add(a, uint32(aJ)+284)) = aK
		*(*int32)(unsafe.Add(a, uint32(aJ)+268)) = aL
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	aM = Fn4212(m, cu, 8487518)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	m.StepsLeft = b - 1
	cw = Fn4417(m, aM, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = cw
	z = z + 8
	W = W + 4
	X = X + 1
	goto ar
V:
	if ac != 0 {
		goto as
	}
at:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+268))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = Z
	cB = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if cB != 0 {
		goto au
	}
	aR = Z
av:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	aS = Fn4611(m, cC, aR<<3)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aS
	cE = *(*int32)(unsafe.Add(a, _consts[65]))
	A = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cF&64 != 0 {
		goto aw
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cG + 1
	cH = *(*int32)(unsafe.Add(a, uint32(c)+284))
	aT = cH
ax:
	aU = Y << 3
	*(*int32)(unsafe.Add(a, uint32(aT+aU))) = A
	m.StepsLeft = b - 1
	s = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(cJ)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 7887331704433110645
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	cK = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(cK+aU)+4)) = s
	cL = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if cL != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 11164436
	m.StepsLeft = b - 1
	Fn300(m, c)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto W
as:
	m.StepsLeft = b - 1
	Fn4214(m, d+136, ac)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if aN&29360128 != 0 {
		goto m
	}
	aO = aN & 262143
	if aO != 16 {
		goto aA
	}
	aP = 4
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = aP
	ef = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ef
	m.StepsLeft = b - 1
	Fn2439(m, d+72, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto at
aA:
	if aO != 64 {
		goto m
	}
	aP = 6
	goto aB
au:
	aQ = Y + 2
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aQ
	aR = aQ
	goto av
aw:
	aT = aS
	goto ax
ay:
	cM = *(*int32)(unsafe.Add(a, _consts[66]))
	B = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cN&64 == 0 {
		goto aC
	}
aD:
	aV = Z << 3
	cP = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(aV+cP))) = B
	m.StepsLeft = b - 1
	n = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+26)) = uint8(cR)
	eg = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = eg
	cS = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(cT+aV)+4)) = n
	goto az
aC:
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cO + 1
	goto aD
X:
	m.StepsLeft = b - 1
	Fn2510(m, c)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto Y
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cZ | 512
	goto aa
ab:
	if p != 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	m.StepsLeft = b - 1
	de = Fn4452(m, dd, f, d+120)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		goto ac
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a1&64 != 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = dg - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto h
	}
	if a1&128 != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn2488(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2509(m, c)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dk | 8
	dl = *(*int32)(unsafe.Add(a, uint32(d)+116))
	m.StepsLeft = b - 1
	Fn2527(m, c, dl)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	C = Fn4115(m, c4, 0, 128)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if c7 == 1 {
		goto aG
	}
	if aW&8192 != 0 {
		goto aH
	}
	aX = 0
aI:
	aY = aX
aJ:
	if aY != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c9 = Fn2526(m, c, C, f)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aZ&64 != 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = db - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto b
	}
	if aZ&128 != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
aG:
	aY = int32(uint32(aW&16) >> 4)
	goto aJ
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+316))
	aX = base.B2i32(c8 != c6)
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
aF:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto h
ad:
	m.StepsLeft = b - 1
	a4 = Fn4417(m, a3, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = a4
	dt = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if dt&64 != 0 {
		goto aL
	}
	a5 = 262
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = a5
	m.StepsLeft = b - 1
	du = Fn4184(m, d+120)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = du
	goto ae
aL:
	a5 = 6
	goto aM
af:
	dA = 146
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dA)
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(a6)+52)) = a7 + a8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7
	m.StepsLeft = b - 1
	Fn6223(m, l0, e, a8)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, _consts[61]))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	m.StepsLeft = b - 1
	dD = Fn4452(m, dB, dC, d+120)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V + 16
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8470432, d+32)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(d2)
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = be
	d3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if d3&64 != 0 {
		goto aN
	}
	bf = 262
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bf
	m.StepsLeft = b - 1
	d4 = Fn4184(m, bd)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d4
	goto ai
aN:
	bf = 6
	goto aO
}
func Fn4270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, bY, c, T, r, bZ, b0, b1, U, aG, b2, b3, aH, d, aI, V int32
	var e, C, D, E, b4, aJ, F, s, aK, W, X, b5, aL, aM, b6, aN int32
	var aO, aP, t, aQ, aR, G, Y, Z, u, k, l, b7, H, aS, aT, I int32
	var aU, J, K, b8, L, aV, n, aW, b9, aX, aY, aZ, aa, ab, ac, ad int32
	var ca, cb, a0, a1, ae, a2, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var af, ag, cm, cn, a3, co, cp, ah, cq, a4, a5, ai, o, cr, a6, aj int32
	var cs, a7, a8, v, ct, a9, ba, cu, cv, cw, cx, N, w, bb, bc, bd int32
	var x, be, ak, bf, bg, bh, bi, bj, al, cy, O, P, Q, cz, bk, cA int32
	var cB, cC, cD, cE, cF, R, y, bl, am, bm, bn, an, p, cG, bo, f int32
	var bp, cH, bq, ao, ap, cI, br, cJ, cK, bs, q, bt, g, bu, bv, cL int32
	var bw, bx, by, aq, ar, as, at, cM, cN, bz, bA, au, cO, cP, h, bB int32
	var bC, cQ, bD, bE, bF, av, aw, ax, ay, cR, cS, bG, bH, az, bI, cT int32
	var cU, z, bJ, aA, bK, bL, aB, i, cV, A, cW, bM, j, bN, bO, bP int32
	var bQ, bR, cX, aC, B, aD, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8 int32
	var bS, S, c9, da, db, dc, dd, de, bT, aE, bU, df, dg, dh, bV, di int64
	var dj, bW, bX int64
	_ = b7
	aF = 0
	bY = m.G0
	c = bY - 176
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	r = T & 256
	if r != 0 {
		goto l
	}
m:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch b0 - 144 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	m.StepsLeft = b - 1
	Fn4273(m, c+168, l1)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	j = base.I32_wrap_i64(int64(uint64(bV) >> 32))
c:
	bN = j & 262143
	if bN == 1022 {
		goto p
	}
	bO = 0
q:
	if bO != 0 {
		goto r
	}
	bP = j & 2
	if bP != 0 {
		goto s
	}
	bQ = 0
t:
	if bQ != 0 {
		goto u
	}
	bR = 0
	if bP|(r|base.B2i32(l2 == bR)) == bR {
		goto v
	}
w:
	if l2|r != 0 {
		goto x
	}
	B = bN
	aD = j
y:
	if B&16384 != 0 {
		goto z
	}
	if uint32(B) < 131072 {
		goto d
	}
	if aD&29360128|base.B2i32(B != 131072) != 0 {
		goto A
	}
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(T)
	m.G0 = c + 176
	m.StepsLeft = b
	return
l:
	bZ = T & 65279
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bZ)
	goto m
A:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483911, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8489363, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8463906, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = q + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483764, c+128)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bX = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bX
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bX
	m.StepsLeft = b - 1
	c2 = Fn4167(m, c+120, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c2 + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483764, c+112)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bW = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = bW
	m.StepsLeft = b - 1
	cZ = Fn4167(m, c+152, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cZ + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483764, c+144)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = (cF<<3 + 11) & -8
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(R) <= uint32(bl-am) {
		goto D
	}
	bm = R + 16
	bn = bl - y
	if uint32(bn) < uint32(bm) {
		goto E
	}
	an = bn
F:
	m.StepsLeft = b - 1
	p = Fn4609(m, an)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[53])) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + an
	bo = p + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + R
	f = bo
G:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = cH
	ao = bp
	ap = l1 + 12
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bq) <= uint32(ao) {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn4273(m, c+160, cJ)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if bs&2097152 != 0 {
		goto C
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if q != 0 {
		goto J
	}
	bt = bs & 31457279
K:
	if bt != 0 {
		goto B
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, _consts[17]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+256))
	cL = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if g == cL {
		goto L
	}
	h = g
	bB = bu
M:
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+260))
	cQ = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if cQ == h {
		goto N
	}
O:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bI + 1
	di = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(f+4+bI<<3))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = dj
	m.StepsLeft = b - 1
	Fn4274(m, f, c+136)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = cU
	ao = ao + 1
	ap = ap + 4
	goto H
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = b1 << 3
	aG = U | 4
	if 32768 <= uint32(U) {
		goto P
	}
	aH = c - (aG+15)&-16
	m.G0 = aH
	d = aH
Q:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	V = d + 4
	e = aI
	C = aF
	D = 1
	E = aF
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b4) <= uint32(E) {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+12+E<<2)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if b5 != 145 {
		goto T
	}
	aL = 0
	if base.B2i32(e&29360128 == aL)|e&4194304 == aL {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aM = e&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	m.StepsLeft = b - 1
	Fn4214(m, c+168, X)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = S
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	*(*int64)(unsafe.Add(a, uint32(V+aN<<3))) = S
	aP = base.I32_wrap_i64(int64(uint64(S) >> 32))
	t = base.I32_wrap_i64(S)
	aQ = 0
	aR = aO
	G = aQ
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aR-1) <= uint32(G) {
		goto X
	}
	Y = V + G<<3
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z&524288 != 0 {
		goto Y
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = da
	m.StepsLeft = b - 1
	Fn4272(m, c+8, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cp
	G = G + 1
	goto W
P:
	m.StepsLeft = b - 1
	b2 = Fn4609(m, aG)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 == 0 {
		d = b2
		goto Q
	}
a:
	m.StepsLeft = b
	return
aa:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8510425, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bb
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bk
	dh = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dh
	m.StepsLeft = b - 1
	cA = Fn4167(m, c+88, bk)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cA + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8405357, c+80)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483998, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	goto ac
b:
	e = O
	C = P
	D = Q
	E = E + 1
	goto R
T:
	m.StepsLeft = b - 1
	Fn4273(m, c+168, X)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aE
	N = base.I32_wrap_i64(int64(uint64(aE) >> 32))
	w = N & 262143
	if w == 1022 {
		goto ad
	}
	bb = w & e
	if bb != 0 {
		goto ab
	}
	if w == 4 {
		goto ae
	}
	bc = 0
af:
	if w == 8 {
		goto ag
	}
	bd = 0
ah:
	if bc|bd != 0 {
		goto aa
	}
	x = w | e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = N & -262144
	be = N & 29360128
	if be == 0 {
		goto ai
	}
	ak = 0
	bf = (base.B2i32(be == ak) | int32(uint32(N&2097152)>>21)) & D
	if (base.B2i32(e&29360128 != ak)|C)&1 == ak {
		goto aj
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != 0 {
		goto ak
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	bi = x&-29360129 | 4194304
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(int64(uint64(bU)>>32)) & -262144
	bj = bi
	al = 1
al:
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	df = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(V+al<<3))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dg
	m.StepsLeft = b - 1
	Fn4274(m, d, c+72)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	O = bj
	P = C
	Q = bf
	goto b
f:
	if 32768 <= uint32(U) {
		goto am
	}
an:
	a9 = 0
	if base.B2i32(v&29360128 == a9)|D != 0 {
		goto ao
	}
	ba = 1
ap:
	if base.B2i32(v&256 == a9)|base.B2i32(ba == 0) != 0 {
		j = v
		goto c
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = bT
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = bT
	m.StepsLeft = b - 1
	cu = Fn4167(m, c+104, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cu + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8405388, c+96)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = cs<<3 | 4
	if a7 != 0 {
		goto aq
	}
ar:
	a8 = e&-30670849 | 5505024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	v = a8
	goto f
as:
	a4 = F + 16
	a5 = aK - s
	if uint32(a5) < uint32(a4) {
		goto at
	}
	ai = a5
au:
	m.StepsLeft = b - 1
	o = Fn4609(m, ai)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, _consts[53])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + ai
	a6 = o + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + F
	aj = a6
	goto g
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		v = e
		goto f
	}
	F = (aJ<<3 + 11) & -8
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aK-W) < uint32(F) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + F
	aj = W
	goto g
U:
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(int64(uint64(bS)>>32)) & -262144
	goto V
av:
	ah = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag + ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + ah
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8432123, c+ah)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	O = aM
	P = 1
	Q = aQ
	goto b
aw:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	if K != cd {
		goto Z
	}
	if uint32(k) < uint32(l) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = t
	dd = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dd
	m.StepsLeft = b - 1
	ci = Fn4167(m, c - -64, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = u
	de = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = de
	m.StepsLeft = b - 1
	ck = Fn4167(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	af = ci
	ag = ck
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if cm == cn {
		goto av
	}
	a3 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af + a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag + a3
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8432063, c+32)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	b7 = base.B2i32(uint32(k) < uint32(l))
	if uint32(k) < uint32(l) {
		goto az
	}
	H = t
aA:
	aS = H + 4
	if uint32(k) < uint32(l) {
		goto aB
	}
	aT = l
aC:
	if uint32(k) < uint32(l) {
		goto aD
	}
	I = u
aE:
	aU = I + 4
	J = aS
	K = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS+aT<<3) <= uint32(J) {
		goto aw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	L = aU
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < uint32(aU+b8<<3) {
		goto aH
	}
	a2 = K
aI:
	J = J + 8
	K = a2
	goto aF
az:
	H = u
	goto aA
aB:
	aT = k
	goto aC
aD:
	I = t
	goto aE
h:
	L = L + 8
	goto aG
aH:
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	n = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if n != b9 {
		goto h
	}
	aX = 16
	aY = aV + aX
	aZ = aW + aX
	if aY == aZ {
		goto aJ
	}
	aa = aY
	ab = aZ
	ac = n
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto aL
	}
	ad = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[7]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[7]))))
	if a0 == a1 {
		aa = aa + ad
		ab = ab + ad
		ac = ac - ad
		goto aK
	}
	ae = a0 - a1
i:
	if ae != 0 {
		goto h
	}
	a2 = K + 1
	goto aI
aJ:
	ae = 0
	goto i
aL:
	ae = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = u
	db = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = db
	m.StepsLeft = b - 1
	ce = Fn4167(m, c+48, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = t
	dc = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dc
	m.StepsLeft = b - 1
	cg = Fn4167(m, c+40, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	af = ce
	ag = cg
	goto ay
at:
	ai = a4
	goto au
aq:
	base.MemoryCopy(m, aj, d, a7)
	goto ar
am:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto an
ao:
	ba = v & 32768
	goto ap
ae:
	bc = e & 8
	goto af
ag:
	bd = e & 4
	goto ah
ai:
	O = x
	P = C
	Q = D
	goto b
aj:
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aE)
	bg = x | 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg
	O = bg
	P = 0
	Q = bf
	goto b
ak:
	bj = x
	al = bh
	goto al
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = R + am
	f = am
	goto G
E:
	an = bm
	goto F
aM:
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 16 <= uint32(bJ-aA) {
		goto aN
	}
	bK = 32
	bL = bJ - z
	if uint32(bL) <= uint32(bK) {
		goto aO
	}
	aB = bL
aP:
	m.StepsLeft = b - 1
	i = Fn4609(m, aB)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[53])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aB + i
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 32
	A = i + 16
aQ:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 5767168
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = cW&-30670849 | 5505024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	j = bM
	goto c
I:
	if l2 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = cI&-30932993 | 5767168
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	j = br
	goto c
J:
	bt = 0
	goto K
L:
	bw = 16
	bx = q + bw
	by = bv + bw
	if bx == by {
		goto aR
	}
	aq = bx
	ar = by
	as = g
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		goto aT
	}
	at = 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[7]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[7]))))
	if bz == bA {
		aq = aq + at
		ar = ar + at
		as = as - at
		goto aS
	}
	au = bz - bA
j:
	if au == 0 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, _consts[17]))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = cP
	bB = cO
	goto M
aR:
	au = 0
	goto j
aT:
	au = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto j
N:
	bD = 16
	bE = q + bD
	bF = bC + bD
	if bE == bF {
		goto aU
	}
	av = bE
	aw = bF
	ax = h
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto aW
	}
	ay = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[7]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[7]))))
	if bG == bH {
		av = av + ay
		aw = aw + ay
		ax = ax - ay
		goto aV
	}
	az = bG - bH
k:
	if az == 0 {
		goto e
	}
	goto O
aU:
	az = 0
	goto k
aW:
	az = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto k
aN:
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 16
	A = aA
	goto aQ
aO:
	aB = bK
	goto aP
p:
	bO = r
	goto q
s:
	bQ = r
	goto t
v:
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cX)
	goto w
x:
	aC = j | 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	B = aC & 262143
	aD = aC
	goto y
z:
	if base.B2i32(aD&29360128 == 0)&base.B2i32(B == 16384) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8483955, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4327(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, G, d, e, cA, f, s, cB, bO, cC, cD, cE, bP, bQ, cF int32
	var H, g, h, cG, j, af, cH, cI, cJ, ag, aQ, k, l, aR, aS, bR int32
	var bS, cK, I, cL, bT, cM, cN, aT, aU, t, u, J, K, cO, bU, bV int32
	var cP, cQ, cR, L, aV, cS, cT, bW, cU, cV, cW, aW, cX, aX, cY, cZ int32
	var c0, bX, c1, c2, bY, bZ, c3, c4, c5, ah, aY, n, o, aZ, a0, b0 int32
	var b1, c6, N, c7, b2, c8, c9, a1, a2, v, w, x, da, a3, a4, db int32
	var b3, ai, a5, y, z, dc, O, dd, b4, de, df, a6, a7, a8, a9, aj int32
	var ak, al, b5, b6, dg, A, am, dh, di, ba, dj, P, dk, b7, Q, an int32
	var ao, ap, R, aq, dl, dm, bb, dn, S, do, b8, dp, dq, bc, bd, dr int32
	var T, ds, b9, ca, be, bf, ar, as, U, at, dt, V, du, cb, W, au int32
	var av, aw, ax, ay, dv, X, dw, cc, dx, dy, bg, bh, r, p, bi, cd int32
	var ce, cf, cg, ch, dz, dA, dB, dC, B, bj, bk, C, ci, dD, bl, cj int32
	var dE, dF, bm, bn, bo, bp, Y, Z, dG, dH, aa, dI, bq, br, ck, dJ int32
	var dK, bs, bt, D, az, bu, E, dL, bv, cl, dM, dN, bw, bx, by, bz int32
	var aA, aB, aC, cm, cn, dO, F, aD, dP, dQ, bA, dR, bB, co, aE, ab int32
	var aF, aG, ac, aH, dS, dT, bC, dU, bD, cp, dV, dW, bE, bF, dX, bG int32
	var cq, cr, aI, bH, bI, aJ, ad, aK, dY, bJ, cs, aL, ae, aM, aN, aO int32
	var aP, dZ, bK, ct, d0, d1, bL, bM, i, q, bN, cu, cv, cw, cx, cy int32
	_ = cC
	cz = m.G0
	c = cz - 16
	m.G0 = c
	G = l0
	d = l1
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = G
	s = cA
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&-1073741824 != 1073741824 {
		i = d
		q = e
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != 0 {
		goto x
	}
	switch s&15 - 7 {
	case 0:
		aA = f
		aB = d
		aC = e
		goto n
	case 1:
		goto y
	default:
		i = d
		q = e
	case 3:
		goto z
	}
b:
	if q == 0 {
		goto A
	}
	cu = q - 1
	cv = i
	cw = cu
	cx = i + cu<<2 + 8
B:
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy != 0 {
		G = cy
		d = cv
		e = cw
		goto f
	}
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return
D:
	ad = bH
	aK = bI
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		i = aI
		q = aJ
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+9))))
	if dY&2 != 0 {
		goto F
	}
G:
	ad = ad + 16
	aK = aK - 1
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s & 1073741823
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO == 0 {
		goto H
	}
	bP = bO
I:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = f
	g = bQ
	h = cF
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = H
	af = cG
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch af&15 - 7 {
	case 0:
		aj = j
		ak = g
		al = h
		goto o
	case 1:
		goto K
	default:
		r = g
		p = h
	case 3:
		goto L
	}
c:
	if r == 0 {
		goto M
	}
	cd = r - 1
	ce = cd
	cf = p
	cg = p + cd<<2 + 8
N:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch != 0 {
		H = ch
		g = ce
		h = cf
		goto g
	}
O:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dz))) = d
	i = d
	q = e
	goto b
H:
	m.StepsLeft = b - 1
	cC = Fn4326(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD == 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
		bP = cE
		goto I
	}
a:
	m.StepsLeft = b
	return
P:
	U = be
	at = bf
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		r = ar
		p = as
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(U+9))))
	if dt&2 != 0 {
		goto R
	}
S:
	U = U + 16
	at = at - 1
	goto Q
h:
	goto P
L:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if dr&2 == 0 {
		r = g
		p = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ds + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(b9) < 1073741824 {
		r = g
		p = h
		goto c
	}
	ca = b9 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ca
	j = T
	af = ca
	goto J
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dg&4 != 0 {
		be = b5
		bf = b6
		ar = ak
		as = al
		goto h
	}
	A = b5
	am = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		r = ak
		p = al
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if dh == 12 {
		goto U
	}
	ba = A
V:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+9)))
	if dj&2 == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dk + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(b7) < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b7 & 1073741823
	Q = A
	an = am
	ao = ak
	ap = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + 24
	aq = an - 1
	if aq == 0 {
		H = P
		g = ao
		h = ap
		goto g
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Q+32))))
	if dl == 12 {
		goto W
	}
	bb = R
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+9)))
	if dn&2 == 0 {
		Q = R
		an = aq
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(bb)))
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = do + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(b8) <= 1073741823 {
		Q = R
		an = aq
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b8 & 1073741823
	if ao == 1022 {
		goto Y
	}
	bc = ao
	bd = ap
Z:
	*(*int32)(unsafe.Add(a, uint32(bd+bc<<2)+8)) = S
	Q = R
	an = aq
	ao = bc + 1
	ap = bd
	goto i
K:
	if af&512 != 0 {
		r = g
		p = h
		goto c
	}
	if af&128 == 0 {
		J = g
		K = h
		goto q
	}
	m.StepsLeft = b - 1
	Fn2598(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = cI
	aQ = cJ
	k = g
	l = h
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		J = k
		K = l
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS&512 == 0 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aS & -65537
	bR = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS <= -1073741825 {
		goto ab
	}
	if aS&131072 != 0 {
		t = k
		u = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cL + 1
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(bT) < 1073741824 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bT & 1073741823
	if k == 1022 {
		goto ac
	}
	aT = k
	aU = l
ad:
	*(*int32)(unsafe.Add(a, uint32(aU+aT<<2)+8)) = I
	t = aT + 1
	u = aU
d:
	ag = ag + 32
	aQ = aQ - 2
	k = t
	l = u
	goto aa
q:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(cO)+88))
	if bU == 1508 {
		goto ae
	}
	m.StepsLeft = b - 1
	x = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = db + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(b3) < 1073741824 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b3 & 1073741823
	ai = a3
	a5 = a4
	y = J
	z = K
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		aj = x
		ak = y
		al = z
		goto o
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ai+9))))
	if dc&2 == 0 {
		a8 = y
		a9 = z
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(ai)))
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dd + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(b4) < 1073741824 {
		a8 = y
		a9 = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b4 & 1073741823
	if y == 1022 {
		goto ag
	}
	a6 = y
	a7 = z
ah:
	*(*int32)(unsafe.Add(a, uint32(a7+a6<<2)+8)) = O
	a8 = a6 + 1
	a9 = a7
r:
	ai = ai + 16
	a5 = a5 - 1
	y = a8
	z = a9
	goto af
ab:
	if bS&1073740800 != 0 {
		t = k
		u = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn4334(m, bR)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	t = k
	u = l
	goto d
ac:
	m.StepsLeft = b - 1
	cM = Fn4326(m, l)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = 0
	aU = cM
	goto ad
ae:
	bV = 11253624
	cP = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j-28)))
	cR = *(*int32)(unsafe.Add(a, uint32(j-32)))
	L = cR
	aV = cQ * 24
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bZ
	c3 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = (c3 - bZ) >> 4
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = c4
	aY = c5
	n = J
	o = K
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		r = n
		p = o
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0&512 == 0 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = a0 & -131073
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 <= -1073741825 {
		goto al
	}
	if a0&65536 != 0 {
		v = n
		w = o
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c7 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(b2) < 1073741824 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b2 & 1073741823
	if n == 1022 {
		goto am
	}
	a1 = n
	a2 = o
an:
	*(*int32)(unsafe.Add(a, uint32(a2+a1<<2)+8)) = N
	v = a1 + 1
	w = a2
e:
	ah = ah + 32
	aY = aY - 2
	n = v
	o = w
	goto ak
aj:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if cS != 0 {
		goto ao
	}
ap:
	bY = 24
	L = L + bY
	aV = aV - bY
	goto ai
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(L+16)))
	bW = *(*int32)(unsafe.Add(a, _consts[70]))
	cU = *(*int32)(unsafe.Add(a, _consts[71]))
	if bW == cU {
		goto aq
	}
	aW = bW
ar:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(aW))) = cT << 3
	cX = *(*int32)(unsafe.Add(a, _consts[70]))
	aX = cX + 16
	*(*int32)(unsafe.Add(a, _consts[70])) = aX
	cY = *(*int32)(unsafe.Add(a, _consts[71]))
	if cY == aX {
		goto as
	}
	bX = aX
at:
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	c1 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = 13
	c2 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = c2 + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4333(m, bV)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[70]))
	aW = cW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4333(m, bV)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[70]))
	bX = c0
	goto at
al:
	if b1&1073740800 != 0 {
		v = n
		w = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn4334(m, b0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	v = n
	w = o
	goto e
am:
	m.StepsLeft = b - 1
	c8 = Fn4326(m, o)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a1 = 0
	a2 = c8
	goto an
ag:
	m.StepsLeft = b - 1
	de = Fn4326(m, z)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a6 = 0
	a7 = de
	goto ah
U:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = di
	goto V
p:
	A = A + 24
	am = am - 1
	goto T
W:
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	bb = dm
	goto X
Y:
	m.StepsLeft = b - 1
	dp = Fn4326(m, ap)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bc = 0
	bd = dp
	goto Z
au:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cb & 1073741823
	W = U
	au = at
	av = ar
	aw = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = W + 16
	ay = au - 1
	if ay == 0 {
		H = V
		g = av
		h = aw
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(W+25))))
	if dv&2 == 0 {
		W = ax
		au = ay
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(cc) <= 1073741823 {
		W = ax
		au = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cc & 1073741823
	if av == 1022 {
		goto av
	}
	bg = av
	bh = aw
aw:
	*(*int32)(unsafe.Add(a, uint32(bh+bg<<2)+8)) = X
	W = ax
	au = ay
	av = bg + 1
	aw = bh
	goto j
R:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = du + 1
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 1073741824 <= uint32(cb) {
		goto au
	}
	goto S
av:
	m.StepsLeft = b - 1
	dx = Fn4326(m, aw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bg = 0
	bh = dx
	goto aw
M:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if bi == 0 {
		goto O
	}
	ce = 1021
	cf = bi
	cg = bi + 4092
	goto N
k:
	goto D
z:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if dX&2 == 0 {
		i = d
		q = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if -1073741825 < cq {
		i = d
		q = e
		goto b
	}
	cr = cq&1073741823 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cr
	f = bG
	s = cr
	goto w
n:
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if dO&4 != 0 {
		aI = aB
		bH = cm
		bI = cn
		aJ = aC
		goto k
	}
	F = cm
	aD = cn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		i = aB
		q = aC
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if dP == 12 {
		goto ay
	}
	bA = F
az:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+9)))
	if dR&2 == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	co = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if -1073741825 < co {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = co&1073741823 | 1073741824
	aE = aB
	ab = F
	aF = aD
	aG = aC
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 24
	aH = aF - 1
	if aH == 0 {
		G = bB
		d = aE
		e = aG
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+32))))
	if dS == 12 {
		goto aA
	}
	bC = ac
aB:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+9)))
	if dU&2 == 0 {
		ab = ac
		aF = aH
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if -1073741824 <= cp {
		ab = ac
		aF = aH
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = cp&1073741823 | 1073741824
	if aG == 1022 {
		goto aC
	}
	bE = aE
	bF = aG
aD:
	*(*int32)(unsafe.Add(a, uint32(bE+bF<<2)+8)) = bD
	aE = bE
	ab = ac
	aF = aH
	aG = bF + 1
	goto l
y:
	if s&512 != 0 {
		i = d
		q = e
		goto b
	}
	if s&128 == 0 {
		Y = d
		Z = e
		goto t
	}
	m.StepsLeft = b - 1
	Fn2599(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	B = d
	bj = dC
	bk = dB
	C = e
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		Y = B
		Z = C
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if dD&2 == 0 {
		bo = B
		bp = C
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if -1073741825 < cj {
		bo = B
		bp = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cj&1073741823 | 1073741824
	if C == 1022 {
		goto aF
	}
	bm = B
	bn = C
aG:
	*(*int32)(unsafe.Add(a, uint32(bm+bn<<2)+8)) = bl
	bo = bm
	bp = bn + 1
u:
	B = bo
	bj = bj - 1
	bk = bk + 16
	C = bp
	goto aE
t:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+88))
	m.StepsLeft = b - 1
	aa = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 0 {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if -1073741825 < ck {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ck&1073741823 | 1073741824
	if Z == 1022 {
		goto aH
	}
	bs = Y
	bt = Z
aI:
	*(*int32)(unsafe.Add(a, uint32(bs+bt<<2)+8)) = aa
	D = bs
	az = bq
	bu = br
	E = bt + 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 0 {
		aA = aa
		aB = D
		aC = E
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(az+9))))
	if dL&2 == 0 {
		by = D
		bz = E
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if -1073741825 < cl {
		by = D
		bz = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cl&1073741823 | 1073741824
	if E == 1022 {
		goto aK
	}
	bw = D
	bx = E
aL:
	*(*int32)(unsafe.Add(a, uint32(bw+bx<<2)+8)) = bv
	by = bw
	bz = bx + 1
v:
	D = by
	az = az + 16
	bu = bu - 1
	E = bz
	goto aJ
aF:
	m.StepsLeft = b - 1
	dE = Fn4326(m, B)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bm = dE
	bn = 0
	goto aG
aH:
	m.StepsLeft = b - 1
	dJ = Fn4326(m, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bs = dJ
	bt = 0
	goto aI
aK:
	m.StepsLeft = b - 1
	dM = Fn4326(m, D)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bw = dM
	bx = 0
	goto aL
ay:
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bA = dQ
	goto az
s:
	F = F + 24
	aD = aD - 1
	goto ax
aA:
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	bC = dT
	goto aB
aC:
	m.StepsLeft = b - 1
	dV = Fn4326(m, aE)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bE = dV
	bF = 0
	goto aD
aM:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cs&1073741823 | 1073741824
	aL = aI
	ae = ad
	aM = aK
	aN = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = ae + 16
	aP = aM - 1
	if aP == 0 {
		G = bJ
		d = aL
		e = aN
		goto f
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+25))))
	if dZ&2 == 0 {
		ae = aO
		aM = aP
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	ct = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if -1073741824 <= ct {
		ae = aO
		aM = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ct&1073741823 | 1073741824
	if aN == 1022 {
		goto aN
	}
	bL = aL
	bM = aN
aO:
	*(*int32)(unsafe.Add(a, uint32(bL+bM<<2)+8)) = bK
	aL = bL
	ae = aO
	aM = aP
	aN = bM + 1
	goto m
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	cs = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if cs <= -1073741825 {
		goto aM
	}
	goto G
aN:
	m.StepsLeft = b - 1
	d0 = Fn4326(m, aL)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bL = d0
	bM = 0
	goto aO
A:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN == 0 {
		goto C
	}
	cv = bN
	cw = 1021
	cx = bN + 4092
	goto B
}
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Y, b7, i, aT, aU, A, aV, I, Z, n, c, aa, aW, b8, b9, ca int32
	var K, cb, cc, ab, aX, p, x, aY, aZ, cd, a0, L, ce, cf, ac, cg int32
	var ch, ci, cj, ck, cl, B, ad, ae, af, cm, cn, co, cp, cq, cr, cs int32
	var ct, a1, cu, cv, cw, cx, cy, cz, y, h, j, a2, a3, cA, cB, a4 int32
	var ag, ah, ai, aj, cC, a5, ak, cD, a6, cE, a7, cF, a8, cG, al, N int32
	var am, O, cH, cI, a9, cJ, an, ao, P, cK, cL, ba, bb, bc, ap, bd int32
	var cM, cN, J, cO, cP, cQ, cR, cS, cT, cU, cV, aq, ar, cW, cX, cY int32
	var as, at, au, cZ, c0, c1, av, be, aw, ax, c2, c3, bf, c4, c5, c6 int32
	var ay, bg, az, aA, c7, c8, bh, c9, da, db, aB, bi, dc, aC, z, aD int32
	var bj, aE, bk, dd, b, aF, r, de, bl, aG, bm, df, bn, aH, bo, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bp, aI, ds, dt, v int32
	var w, C, du, bq, dv, dw, dx, dy, dz, dA, dB, dC, dD, br, dE, dF int32
	var dG, aJ, bs, dH, dI, dJ, Q, R, S, bt, dK, dL, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, f, bD, bE, s, dM, dN, T, dO, dP, bF, dQ int32
	var dR, aK, bG, dS, bH, dT, bI, bJ, dU, D, E, bK, t, dV, dW, U int32
	var dX, dY, bL, dZ, d0, aL, bM, d1, bN, d2, bO, bP, d3, F, g, bQ int32
	var u, d4, d5, V, d6, d7, bR, d8, d9, aM, bS, ea, bT, eb, bU, k int32
	var ec, ed, o, aN, ee, bV, ef, eg, eh, ei, ej, ek, el, aO, em, en int32
	var eo, ep, bW, aP, bX, eq, er, es, bY, et, bZ, b0, W, aQ, eu, aR int32
	var ev, b1, ew, b2, G, H, b3, ex, ey, X, aS, b4, b5, ez, eA, l int32
	var b6, q, eB, d int32
	Y = 0
	b7 = m.G0
	i = b7 - 32
	m.G0 = i
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aT - 1
	if aT < 2 {
		d = Y
		goto a
	}
	aU = 12
	A = l4 + aU
	aV = 8
	I = l4 + aV
	Z = i | aV
	n = l0
	c = Y
	aa = Y
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aW - 118 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		p = n
		x = aW
	}
M:
	aY = x - 133
	if 19 < uint32(aY) {
		goto r
	}
	aZ = int32(1) << (uint(aY) % 32)
	if aZ&21 == 0 {
		goto N
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	ad = ck + (p + cl<<8)
	af = p + cj
	B = ad
	ae = af
O:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm != 120 {
		goto P
	}
	m.StepsLeft = e - 1
	cn = Fn4661(m, ae, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if cn == 0 {
		d = c
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ad = co + (B + cp<<8)
	af = B + 3
	B = ad
	ae = af
	goto O
a:
	m.G0 = i + 32
	m.StepsLeft = e
	return d
Q:
	d = 1
	goto a
L:
	K = n
R:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ab = cb + (K + cc<<8)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aX == 120 {
		K = ab
		goto R
	}
	p = ab
	x = aX
	goto M
K:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	n = b9 + (n + ca<<8)
	goto h
J:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	n = n + b8
	goto h
r:
	switch x - 121 {
	case 0, 3:
		goto S
	case 1, 2:
		goto s
	default:
	}
	if x != 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = base.B2i32(cq != 0)
	goto a
N:
	if aZ&786432 == 0 {
		goto r
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a0 = cd - 133
	if base.B2i32(4 < uint32(a0))|base.B2i32(int32(1)<<(uint(a0)%32)&21 == 0) != 0 {
		d = c
		goto a
	}
	L = p + 1
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	ac = ce + (L + cf<<8)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cg == 120 {
		L = ac
		goto T
	}
	m.StepsLeft = e - 1
	ch = Fn4661(m, ac+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if ch == 0 {
		d = c
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))))
	n = p + ci
	goto h
P:
	n = ae
	aa = 1
	goto h
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = e - 1
	y = Fn4660(m, p, l1, l2, cz, i)
	a = m.M
	e = m.StepsLeft
	if y == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h == 29 {
		aC = I
		z = Z
		aD = i
		bj = i | aU
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 29 {
		aC = Z
		z = I
		aD = l4
		bj = A
		goto t
	}
	a2 = 110
	a3 = base.B2i32(h == a2)
	if a3|base.B2i32(j == a2) != 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
	if h == 111 {
		goto u
	}
	if j != 111 {
		goto v
	}
u:
	if a3|base.B2i32(l1 == 0)&base.B2i32(h == 111) != 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l4 == i {
		goto V
	}
	a4 = l5
W:
	ag = I
	ah = h
	ai = y - cB
	aj = a4
X:
	switch ah - 6 {
	case 0:
		goto Y
	case 1:
		a6 = c
		goto w
	case 2:
		goto Z
	case 3:
		a7 = c
		goto x
	case 4:
		goto aa
	case 5:
		a8 = c
		goto y
	default:
	}
	switch ah - 110 {
	case 0, 1:
		goto ab
	case 2:
		goto ac
	default:
		d = c
		goto a
	}
S:
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cr == 0 {
		d = c
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a1 = p - (cs | ct<<8)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	switch cu - 127 {
	case 0, 1, 6:
		goto ad
	case 2, 3:
		goto ae
	case 4, 5:
		d = c
		goto a
	case 7:
		goto af
	default:
	case 10, 11, 15, 16:
		goto ag
	}
z:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))))
	n = p + cy
	goto h
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	if cx != 0 {
		d = c
		goto a
	}
	goto z
ae:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+3)))
	d = base.B2i32(aa == 0) & base.B2i32(cw != 126)
	goto a
ad:
	d = base.B2i32(aa == 0)
	goto a
af:
	cv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(cv-29) < 2 {
		goto z
	}
	d = c
	goto a
f:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eB != 0 {
		n = y
		c = q
		goto h
	}
	goto Q
t:
	if i == aD {
		goto ah
	}
	aE = l5
ai:
	bk = z + 4
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = dd
	aF = aC
aj:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch r - 6 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 16, 20, 21, 22, 24:
		d = c
		goto a
	case 9, 10:
		goto aq
	case 11, 15:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 17, 19:
		goto av
	case 18:
		goto b
	case 23:
		goto aw
	case 25:
		goto ax
	default:
	}
	switch r - 110 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
		d = c
		goto a
	}
v:
	if uint32(h-15) <= 1 {
		goto aB
	}
	bi = 6
	if base.B2i32(16 < uint32(h-bi))|base.B2i32(20 < uint32(j-bi)) != 0 {
		d = c
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h*21+j)+uint32(_consts[74]))))
	if dc == 0 {
		d = c
		goto a
	}
	q = c
	goto f
U:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = Z
	ah = j
	ai = l5 - cA
	aj = y
	goto X
V:
	a4 = y
	goto W
A:
	q = bb
	goto f
m:
	ao = 0
	P = ao
aC:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(P+an))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(P+ai))))
	if cK&cL != 0 {
		d = ao
		goto a
	}
	ba = P + 1
	if ba != 32 {
		P = ba
		goto aC
	}
	bb = ao
	goto A
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	an = aj - cJ
	goto m
n:
	if al == 0 {
		an = N
		goto m
	}
	am = 0
	O = am
aD:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(O+ai))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	if cH&(cI^-1) != 0 {
		d = am
		goto a
	}
	a9 = O + 1
	if a9 != 32 {
		O = a9
		goto aD
	}
	bb = am
	goto A
y:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a8
	N = cG + 160
	goto n
aa:
	a8 = 1
	goto y
x:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a7
	N = cF
	goto n
Z:
	a7 = 1
	goto x
w:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a6
	N = cE - -64
	goto n
Y:
	a6 = 1
	goto w
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = aj - cC
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	if ak&4 != 0 {
		d = c
		goto a
	}
	if ak&2 != 0 {
		an = a5 + 3
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cD != 0 {
		n = y
		goto h
	}
	d = (ak ^ -1) & 1
	goto a
aB:
	if j == 24 {
		q = c
		goto f
	}
	if 1 < uint32(j-15) {
		d = c
		goto a
	}
	bc = 16
	ap = base.B2i32(j == bc)
	bd = base.B2i32(h == bc)
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN*14)+uint32(_consts[75]))))
	switch J - 1 {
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
	case 5, 6, 7:
		goto aJ
	case 8, 9, 10:
		goto aK
	case 11, 12, 13:
		goto aL
	case 14, 15, 16:
	default:
		d = c
		goto a
	}
	if h != 16 {
		d = c
		goto a
	}
	bg = 0
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = J<<2 + 10304418
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-60))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(az+c7*30)+uint32(_consts[76]))))
	if c8 == bg {
		aB = bg
		goto B
	}
	bh = 0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-59))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9*30+az)+uint32(_consts[76]))))
	if da == bh {
		aB = bh
		goto B
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aA-57))))
	aB = base.B2i32(az != db) | base.B2i32(j != 16)
B:
	if aB != ap {
		d = c
		goto a
	}
	q = c
	goto f
aL:
	if j != 16 {
		d = c
		goto a
	}
	be = 0
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = J<<2 + 10304418
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-48))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+c2*30)+uint32(_consts[76]))))
	if c3 == be {
		ay = be
		goto C
	}
	bf = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-47))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4*30+aw)+uint32(_consts[76]))))
	if c5 == bf {
		ay = bf
		goto C
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-45))))
	ay = base.B2i32(aw != c6) | base.B2i32(h != 16)
C:
	if ay != bd {
		d = c
		goto a
	}
	q = c
	goto f
aK:
	if h != 16 {
		d = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = J<<2 + 10304418
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(au-36))))
	if at == cZ {
		av = 0
		goto D
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(au-35))))
	if at == c0 {
		av = 0
		goto D
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(au-34))))
	av = base.B2i32(at != c1) | base.B2i32(j != 16)
D:
	if av != ap {
		d = c
		goto a
	}
	q = c
	goto f
aJ:
	if j != 16 {
		d = c
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = J<<2 + 10304418
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ar-24))))
	if aq == cW {
		as = 0
		goto E
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar-23))))
	if aq == cX {
		as = 0
		goto E
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ar-22))))
	as = base.B2i32(aq != cY) | base.B2i32(h != 16)
E:
	if as != bd {
		d = c
		goto a
	}
	q = c
	goto f
aI:
	if h != 16 {
		d = c
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU*30)+uint32(_consts[76]))))
	if cV != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aH:
	if j != 16 {
		d = c
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+cR*30)+uint32(_consts[76]))))
	if cS != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aG:
	if h == j {
		d = c
		goto a
	}
	q = c
	goto f
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.B2i32(h == j)^base.B2i32(cO == cP) == 0 {
		d = c
		goto a
	}
	q = c
	goto f
aE:
	if base.B2i32(ap == 0)|base.B2i32(h != 16) != 0 {
		d = c
		goto a
	}
	q = c
	goto f
ah:
	aE = y
	goto ai
aM:
	q = c
	goto f
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if b6 != -1 {
		b = b6
		aF = aF + 4
		goto aj
	}
	goto aM
e:
	if l == 0 {
		d = c
		goto a
	}
	goto b
aN:
	b4 = b - 8232
	if int32(1)<<(uint(b4)%32)&131 != 0 {
		goto aO
	}
	b5 = 0
aP:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b5|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8287)|base.B2i32(b == 12288))) != 0 {
		l = w
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[78])))
	l = base.B2i32(r == 15) ^ base.B2i32(eA != 6)
	goto e
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = aE - dJ + 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = R & 1
	if 255 < uint32(b) {
		goto o
	}
	bt = R & 2
	if R&4 == 0 {
		goto aQ
	}
	if bt == 0 {
		goto o
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	if int32(uint32(dL)>>(uint(b&7)%32))&1 == 0 {
		goto o
	}
	aS = base.B2i32(S == 0)
F:
	if aS != 0 {
		d = c
		goto a
	}
	goto b
G:
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aE-dH+int32(uint32(b)>>3)))))
	if int32(uint32(dI)>>(uint(b&7)%32))&1 == 0 {
		goto b
	}
	d = c
	goto a
ay:
	if 255 < uint32(b) {
		goto b
	}
	goto G
az:
	if uint32(b) <= 255 {
		goto G
	}
	d = c
	goto a
aq:
	bp = base.I32_div_s(b, int32(128))
	aI = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(aI)%32))+uint32(_consts[79]))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<8+10226128+(b-bp<<7)<<(uint(aI)%32)))))
	v = dt * 12
	w = base.B2i32(r == 15)
	C = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	switch du - aI {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6, 7:
		goto aX
	case 8:
		goto aY
	case 9:
		goto aZ
	default:
		d = c
		goto a
	}
av:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
au:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2)|base.B2i32(b == 133) != 0 {
		goto b
	}
	d = c
	goto a
ar:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
as:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287)))|base.B2i32(b == 12288) != 0 {
		goto b
	}
	d = c
	goto a
at:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287))) != 0 {
		d = c
		goto a
	}
	if b != 12288 {
		goto b
	}
	d = c
	goto a
ao:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+b))))
	if dr&16 != 0 {
		goto b
	}
	d = c
	goto a
ap:
	if 254 < uint32(b) {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+b))))
	if dp&16 == 0 {
		goto b
	}
	d = c
	goto a
am:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+b))))
	if dn&1 != 0 {
		goto b
	}
	d = c
	goto a
an:
	if 255 < uint32(b) {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+b))))
	if dl&1 == 0 {
		goto b
	}
	d = c
	goto a
ak:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+b))))
	if dj&8 != 0 {
		goto b
	}
	d = c
	goto a
al:
	if 255 < uint32(b) {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+b))))
	if dh&8 == 0 {
		goto b
	}
	d = c
	goto a
ax:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = df
	aH = bk
a0:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b != bn {
		goto a1
	}
	if b != -1 {
		goto b
	}
	d = c
	goto a
aw:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = de
	aG = bk
a2:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b == bl {
		d = c
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bm != -1 {
		bl = bm
		aG = aG + 4
		goto a2
	}
	goto b
a1:
	bo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bo != -1 {
		bn = bo
		aH = aH + 4
		goto a0
	}
	d = c
	goto a
aZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))))
	aJ = dG<<2 + 10188704
a3:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(b) < uint32(bs) {
		goto a4
	}
	if b != bs {
		aJ = aJ + 4
		goto a3
	}
	l = w
	goto e
aY:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[78])))
	switch dF - 1 {
	case 0, 2:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(b != 95)
	goto e
aX:
	if uint32(b+-8192) < 11 {
		l = w
		goto e
	}
	br = b - 9
	if base.B2i32(23 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&8388639 == 0) != 0 {
		goto aN
	}
	l = w
	goto e
aW:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[78])))
	l = base.B2i32(r == 15) ^ base.B2i32(dD&-3 != 1)
	goto e
aV:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[81]))))
	if C == dz {
		l = w
		goto e
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[82]))))
	dB = *(*int32)(unsafe.Add(a, uint32(dA&1023<<2+10189440+int32(uint32(C)>>3)&536870908)))
	l = (int32(uint32(dB)>>(uint(C)%32)) ^ base.B2i32(r == 15) ^ -1) & 1
	goto e
aU:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[81]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dy)
	goto e
aT:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dx)
	goto e
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[78])))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dw)
	goto e
aR:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))))
	switch bq - 5 {
	case 0, 4:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(bq != 8)
	goto e
a4:
	l = w ^ 1
	goto e
l:
	aS = X
	goto F
o:
	bu = base.B2i32(uint32(b-8298) < 4294967292)
	bv = 10
	bw = 6
	bx = base.I32_div_s(b, int32(128))
	by = 1
	if R&2 != 0 {
		goto a5
	}
	bz = by
a6:
	bA = b - 9
	bB = b - 8232
	bC = base.B2i32(b == 6158)
	f = Q + bz
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bD {
	case 0:
		X = S
		goto l
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	k = base.B2i32(bD == 3)
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(by)%32))+uint32(_consts[79]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((b-bx<<7)<<1+10226128+ec<<8))))
	o = ed * 12
	aN = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ee {
	case 0:
		goto g
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	case 7, 8:
		goto bf
	case 9:
		goto bg
	default:
		X = aN
		goto l
	case 11:
		goto bh
	case 12:
		goto bi
	case 13:
		goto bj
	case 14:
		goto bk
	case 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	}
aQ:
	if bt == 0 {
		X = S
		goto l
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	aS = int32(uint32(dK)>>(uint(b&7)%32)) & 1
	goto F
a5:
	bz = 33
	goto a6
d:
	f = f + 3
	goto p
c:
	X = base.B2i32(S == 0)
	goto l
g:
	if k == 0 {
		goto d
	}
	goto c
H:
	if int32(1)<<(uint(bB)%32)&131 != 0 {
		goto bo
	}
	b3 = 0
bp:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b3|(bC|base.B2i32(b == 5760)|(base.B2i32(b == 12288)|base.B2i32(base.B2i32(b != 8287) == 0))) != 0 {
		goto g
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[78])))
	if k^base.B2i32(ey != 6) == 0 {
		goto d
	}
	goto c
bq:
	if int32(1)<<(uint(bA)%32)&8388639 != 0 {
		goto g
	}
	goto H
i:
	if base.B2i32(uint32(b) < uint32(F))|base.B2i32(uint32(H) < uint32(b)) != 0 {
		f = G
		goto p
	}
	goto c
br:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	b2 = 6
	G = g + b2
	H = ew&63 | (u<<30&1073741824 | V<<24 | bU<<18 | bT<<12 | bS<<(uint(b2)%32))
	goto i
a8:
	bK = f + 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(t) < 192 {
		F = t
		g = bK
		goto j
	}
	if t&32 == 0 {
		goto bs
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	U = dW & 63
	if t&16 == 0 {
		goto bt
	}
	if t&8 == 0 {
		goto bu
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aL = 63
	bM = d0 & aL
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bN = d1 & aL
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bO = d2 & aL
	if t&4 == 0 {
		goto bv
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	F = d3&63 | (t<<30&1073741824 | U<<24 | bO<<18 | bN<<12 | bM<<6)
	g = f + 7
j:
	bQ = g + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(u) < 192 {
		G = bQ
		H = u
		goto i
	}
	if u&32 == 0 {
		goto bw
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	V = d5 & 63
	if u&16 == 0 {
		goto bx
	}
	if u&8 == 0 {
		goto by
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aM = 63
	bS = d9 & aM
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bT = ea & aM
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bU = eb & aM
	if u&4 != 0 {
		goto br
	}
	G = g + 5
	H = u<<24&50331648 | V<<18 | bU<<12 | bT<<6 | bS
	goto i
a7:
	bE = f + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(s) < 192 {
		D = s
		E = bE
		goto k
	}
	if s&32 == 0 {
		goto bz
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	T = dN & 63
	if s&16 == 0 {
		goto bA
	}
	if s&8 == 0 {
		goto bB
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aK = 63
	bG = dR & aK
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bH = dS & aK
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bI = dT & aK
	if s&4 == 0 {
		goto bC
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	D = dU&63 | (s<<30&1073741824 | T<<24 | bI<<18 | bH<<12 | bG<<6)
	E = f + 7
k:
	if b != D {
		f = E
		goto p
	}
	goto c
bz:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	D = s<<6&1984 | dM&63
	E = f + 3
	goto k
bA:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dO&63 | (s<<12&61440 | T<<6)
	E = f + 4
	goto k
bB:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bF = 63
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dP&bF | (s<<18&1835008 | T<<12 | dQ&bF<<6)
	E = f + 5
	goto k
bC:
	bJ = 6
	D = s<<24&50331648 | T<<18 | bI<<12 | bH<<(uint(bJ)%32) | bG
	E = f + bJ
	goto k
bs:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	F = t<<6&1984 | dV&63
	g = f + 3
	goto j
bt:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dX&63 | (t<<12&61440 | U<<6)
	g = f + 4
	goto j
bu:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bL = 63
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dY&bL | (t<<18&1835008 | U<<12 | dZ&bL<<6)
	g = f + 5
	goto j
bv:
	bP = 6
	F = t<<24&50331648 | U<<18 | bO<<12 | bN<<(uint(bP)%32) | bM
	g = f + bP
	goto j
bw:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	G = g + 2
	H = u<<6&1984 | d4&63
	goto i
bx:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 3
	H = d6&63 | (u<<12&61440 | V<<6)
	goto i
by:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bR = 63
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 4
	H = d7&bR | (u<<18&1835008 | V<<12 | d8&bR<<6)
	goto i
bD:
	if k^base.B2i32(bV != 8) != 0 {
		goto c
	}
	goto d
bn:
	if base.B2i32(uint32(b-48) < uint32(bv))|base.B2i32(uint32(b&-33-65) < uint32(bw))|base.B2i32(uint32(b-65296) < uint32(bv))|base.B2i32(uint32(b-65313) < uint32(bw)) != 0 {
		goto g
	}
	if k^base.B2i32(uint32(b-65351) < 4294967290) == 0 {
		goto d
	}
	goto c
bm:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[78])))
	if base.B2i32(b1 != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(b1 != 5))^k == 0 {
		goto d
	}
	goto c
bl:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	if 253 < uint32((aQ-29)&255) {
		aR = 0
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[78])))
	if eu != 0 {
		aR = 1
		goto I
	}
	aR = base.B2i32(aQ == 1) & (bu & base.B2i32(b != 1564))
I:
	if aR != k {
		goto d
	}
	goto c
bk:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[78])))
	if b0 == 6 {
		W = aN
		goto q
	}
	if b0 == 0 {
		goto bE
	}
	W = 1
q:
	if W != k {
		goto d
	}
	goto c
bj:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[83]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	et = *(*int32)(unsafe.Add(a, uint32(es&4095<<2+10190208+int32(uint32(bY)>>3)&28)))
	if (k^int32(uint32(et)>>(uint(bY)%32)))&1 != 0 {
		goto d
	}
	goto c
bi:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))))
	if k^base.B2i32(eq != int32(uint32(er)>>11)) == 0 {
		goto d
	}
	goto c
bh:
	if base.B2i32(159 < uint32(b)) == 0 {
		goto bF
	}
	if k^base.B2i32(b&-2048 == 55296) == 0 {
		goto d
	}
	goto c
bg:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	bX = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[78])))
	if base.B2i32(bX == 1)|base.B2i32(aP == 12)|base.B2i32(bX == 3) != 0 {
		goto g
	}
	if k^base.B2i32(aP != 16) == 0 {
		goto d
	}
	goto c
bf:
	if uint32(b+-8192) < 11 {
		goto g
	}
	if base.B2i32(23 < uint32(bA)) == 0 {
		goto bq
	}
	goto H
be:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	bW = *(*int32)(unsafe.Add(a, uint32(ep<<2)+uint32(_consts[78])))
	if bW == 1 {
		goto g
	}
	if k^base.B2i32(bW != 3) == 0 {
		goto d
	}
	goto c
bd:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	if aO == em {
		goto g
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))))
	eo = *(*int32)(unsafe.Add(a, uint32(en&1023<<2+10189440+int32(uint32(aO)>>3)&28)))
	if (k^int32(uint32(eo)>>(uint(aO)%32)))&1 != 0 {
		goto d
	}
	goto c
bc:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	if k^base.B2i32(ek != el) == 0 {
		goto d
	}
	goto c
bb:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	if k^base.B2i32(ei != ej) == 0 {
		goto d
	}
	goto c
ba:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[78])))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if k^base.B2i32(eg != eh) == 0 {
		goto d
	}
	goto c
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	switch bV - 5 {
	case 0, 4:
		goto g
	default:
		goto bD
	}
bF:
	if base.B2i32(b == 36)|base.B2i32(b == 64) != 0 {
		goto g
	}
	if k^base.B2i32(b != 96) == 0 {
		goto d
	}
	goto c
bE:
	if bC|(base.B2i32(b == 1564)|base.B2i32(bZ != 1)) != 0 {
		W = aN
		goto q
	}
	W = bu
	goto q
bo:
	b3 = base.B2i32(uint32(bB) <= 7)
	goto bp
aO:
	b5 = base.B2i32(uint32(b4) <= 7)
	goto aP
}
func Fn4663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b3, N, aL, d, s, aM, b4, k, aN, aO, aP, aQ, c, am, e, an int32
	var aR, b5, b6, b7, O, aS, t, aT, ao, aU, ap, P, aq, b8, ar, Q int32
	var R, b9, ca, cb, cc, cd, ce, as, aV, cf, cg, aW, ch, ci, aX, cj int32
	var u, aY, aZ, ck, cl, v, cm, a0, a1, a2, at, cn, a3, co, cp, a4 int32
	var cq, a5, au, a6, a7, av, cr, w, a8, a9, cs, ba, ct, bb, bc, cu int32
	var cv, cw, bd, cx, cy, aw, ax, ay, S, x, be, cz, cA, cB, y, j int32
	var cC, cD, cE, bf, bg, cF, cG, cH, i, bh, cI, bi, bj, cJ, cK, bk int32
	var bl, bm, az, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, bn, cZ, c0, c1, c2, c3, c4, z, bo, c5, c6, c7, T, c8, c9 int32
	var U, bp, da, A, bq, db, dc, dd, l, de, df, dg, br, bs, dh, di int32
	var dj, B, bt, dk, dl, dm, V, dn, do, W, bu, dp, C, bv, dq, dr int32
	var ds, n, dt, du, dv, bw, bx, dw, dx, dy, D, by, dz, dA, dB, X int32
	var dC, dD, Y, bz, dE, E, bA, dF, dG, dH, o, dI, dJ, dK, bB, bC int32
	var dL, dM, dN, Z, bD, dO, F, bE, dP, dQ, dR, p, dS, dT, dU, bF int32
	var bG, dV, dW, dX, G, bH, dY, dZ, d0, aa, d1, d2, ab, bI, d3, H int32
	var bJ, d4, d5, d6, q, d7, d8, d9, bK, bL, ea, eb, ec, I, bM, ed int32
	var ee, ef, ac, eg, eh, ad, bN, ei, J, bO, ej, ek, el, r, em, en int32
	var eo, bP, bQ, ep, eq, er, K, bR, es, et, eu, ae, ev, ew, ex, ey int32
	var bS, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var aA, bT, eO, aB, eP, af, eQ, bU, eR, bV, eS, bW, eT, ag, eU, eV int32
	var aC, eW, aD, bX, bY, ah, eX, eY, aE, eZ, ai, e0, e1, aF, e2, e3 int32
	var e4, e5, aj, e6, e7, aG, e8, f, L, aH, aI, bZ, b0, ak, e9, fa int32
	var aJ, fb, fc, fd, fe, ff, b1, b2, al, fg, fh, aK, fi, g, h int32
	_, _, _, _, _, _, _, _ = dg, dv, dK, dU, d9, eo, eO, eP
	b3 = m.G0
	N = b3 - 16
	m.G0 = N
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aL + 1
	if 999 < aL {
		goto H
	}
	if l2 != 0 {
		goto I
	}
	d = 32
J:
	s = l0 + 20
	aM = l0 + 45
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = l1
	aN = b4
	aO = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aN&255 - 137
	if base.B2i32(6 < uint32(aP))|base.B2i32(int32(1)<<(uint(aP)%32)&99 == 0) != 0 {
		goto L
	}
	aQ = k + 5
M:
	c = aQ
	am = aO
	e = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto N
	}
	aW = 120
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aX = ch + (k + ci<<8)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cj == aW {
		k = aX
		aN = aW
		aO = am
		goto K
	}
	h = am
d:
	m.G0 = N + 16
	m.StepsLeft = b
	return h
H:
	h = 4
	goto d
I:
	d = 16
	goto J
L:
	aQ = k + 3
	goto M
e:
	e = an
	goto a
b:
	c = g
	e = 0
	goto a
O:
	g = c + 1
	goto b
f:
	b1 = 1
	m.StepsLeft = b - 1
	b2 = Fn4663(m, l0, c, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	switch b2 - b1 {
	case 0:
		e = b1
		goto a
	case 1:
		goto P
	default:
		h = b2
		goto d
	}
Q:
	aj = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	aG = e6 + (aj + e7<<8)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e8 == 120 {
		aj = aG
		goto R
	}
	f = aG + 3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aH = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH&1 == 0 {
		goto S
	}
	bZ = 0
	switch L - 118 {
	case 0:
		goto T
	case 1:
		goto U
	case 2, 3, 4, 5, 6, 7, 8:
		aH = bZ
		goto j
	case 9, 10, 11, 12, 13, 14:
		goto V
	default:
	}
	b0 = 2
	if base.B2i32(uint32(b0) <= uint32(L-4))&base.B2i32(uint32(b0) <= uint32(L-169)) != 0 {
		aH = bZ
		goto j
	}
	f = f + 1
	goto g
W:
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	g = c + e5
	goto b
X:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	g = e3 + (c + e4<<8)
	goto b
Y:
	ai = c
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	aF = e0 + (ai + e1<<8)
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e2 == 120 {
		ai = aF
		goto Z
	}
	g = aF + 3
	goto b
aa:
	aD = 1
	bX = c + aD
	m.StepsLeft = b - 1
	bY = Fn4663(m, l0, bX, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if uint32(aD) < uint32(bY-aD) {
		h = bY
		goto d
	}
	ah = bX
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	aE = eX + (ah + eY<<8)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eZ == 120 {
		ah = aE
		goto ab
	}
	g = aE + 3
	goto b
ac:
	ag = c + 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	aC = eU + (ag + eV<<8)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eW == 120 {
		ag = aC
		goto ad
	}
	g = aC + 3
	goto b
ae:
	bW = 0
	m.StepsLeft = b - 1
	eT = Fn4667(m, l0, c+1, bW, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eT
	e = bW
	goto a
af:
	bV = 1
	m.StepsLeft = b - 1
	eS = Fn4667(m, l0, c+bV, bV, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eS
	e = 0
	goto a
ag:
	bU = 0
	m.StepsLeft = b - 1
	eR = Fn4667(m, l0, c+3, bU, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eR
	e = bU
	goto a
ah:
	m.StepsLeft = b - 1
	eQ = Fn4667(m, l0, c+3, 1, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = eQ
	e = 0
	goto a
h:
	c = af
	e = an
	goto a
k:
	m.StepsLeft = b - 1
	eP = Fn4667(m, l0, aB+1, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = aB
	goto h
ai:
	aB = c + 2
	goto k
l:
	bT = 1
	m.StepsLeft = b - 1
	eO = Fn4667(m, l0, aA+bT, bT, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = aA
	goto h
aj:
	aA = c + 2
	goto l
ak:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	eF = eE | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	eH = eG | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(eH)
	if l2 != 0 {
		goto al
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eN = eM | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(eN)
	af = c
	goto h
am:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	ex = ew | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ex)
	if l2 != 0 {
		goto an
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	eD = eC | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(eD)
	goto e
ao:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != d {
		goto aq
	}
	if d == 32 {
		goto m
	}
	ae = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 8 {
		goto m
	}
	ev = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+ae))) = uint8(ev)
	ae = ae + 1
	goto ar
as:
	eh = m.G0
	ad = eh - 16
	m.G0 = ad
	bN = l0 + 20
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != d {
		goto au
	}
	if d == 32 {
		goto n
	}
	r = 128
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 256 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(r)>>3))+512)))
	if int32(uint32(en)>>(uint(r&7)%32))&1 != 0 {
		goto aw
	}
ax:
	r = r + 1
	goto av
ay:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != d {
		goto aA
	}
	if d == 32 {
		goto o
	}
	ac = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 8 {
		goto o
	}
	eg = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+ac))) = uint8(eg)
	ac = ac + 1
	goto aB
aC:
	d2 = m.G0
	ab = d2 - 16
	m.G0 = ab
	bI = l0 + 20
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != d {
		goto aE
	}
	if d == 32 {
		goto p
	}
	q = 128
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 256 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(q)>>3))+512)))
	if int32(uint32(d8)>>(uint(q&7)%32))&1 != 0 {
		goto aG
	}
aH:
	q = q + 1
	goto aF
aI:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != d {
		goto aK
	}
	if d == 32 {
		goto q
	}
	aa = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 8 {
		goto q
	}
	d1 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+aa))) = uint8(d1)
	aa = aa + 1
	goto aL
aM:
	dN = m.G0
	Z = dN - 16
	m.G0 = Z
	bD = l0 + 20
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != d {
		goto aO
	}
	if d == 32 {
		goto r
	}
	p = 128
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 256 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(p)>>3))+512)))
	if int32(uint32(dT)>>(uint(p&7)%32))&1 != 0 {
		goto aQ
	}
aR:
	p = p + 1
	goto aP
aS:
	g = c + 1
	goto b
aT:
	g = c + 3
	goto b
s:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	switch cL - 6 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	case 5:
		goto aZ
	default:
		h = 0
		goto d
	case 11, 15:
		goto a0
	case 13:
		goto a1
	}
a2:
	az = c + 2
	goto s
i:
	bh = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bi = cI - 98
	if 11 < uint32(bi) {
		c = i
		e = bh
		goto a
	}
	bj = int32(1) << (uint(bi) % 32)
	if bj&1331 == 0 {
		goto a3
	}
	g = i + 1
	goto b
a4:
	h = 3
	goto d
t:
	if l2 == 0 {
		goto a5
	}
	y = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 16 {
		goto a7
	}
	bg = y + s
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(y+S))))
	cH = cF | cG
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(cH)
	y = y + 1
	goto a6
u:
	ay = c + 33
	S = c + 1
	goto t
v:
	if ax != 0 {
		ay = aw
		S = ax
		goto t
	}
	i = aw
	goto i
w:
	if l2 != 0 {
		goto a8
	}
	bd = aR
a9:
	if bd != 112 {
		goto u
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = cx + (c + cy<<8)
	ax = bb
	goto v
ba:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if u&4|base.B2i32(u&3 == 1) != 0 {
		h = 0
		goto d
	}
	aY = c + 4
	aZ = aY & (u << 30 >> 31)
	if base.B2i32(l2 == 0)|u&1 != 0 {
		bb = aZ
		goto w
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	v = aY + u&2<<4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch cm {
	case 0:
		aw = ck + (c + cl<<8)
		ax = aZ
		goto v
	case 1:
		goto bb
	case 2:
		goto bc
	default:
		goto a4
	}
N:
	an = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aR {
	case 0, 1, 2, 3, 12, 13, 14, 15, 18, 20, 22, 23, 24, 25, 26, 28, 31, 32, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 113, 114, 115, 116, 117, 125, 126, 139, 144, 145, 146, 147, 148, 149, 150, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166:
		goto y
	case 4, 5, 169, 170:
		goto O
	case 6:
		goto ao
	case 7:
		goto as
	case 8:
		goto ay
	case 9:
		goto aC
	case 10:
		goto aI
	case 11:
		goto aM
	case 16:
		goto bd
	case 17, 21:
		goto am
	case 19:
		goto ak
	case 27:
		goto be
	case 29, 35, 36, 43:
		aB = c
		goto k
	case 30, 48, 49, 56:
		aA = c
		goto l
	case 33, 34, 37, 38, 42, 44:
		goto ae
	case 39, 40, 45:
		goto ag
	case 41:
		goto ai
	case 46, 47, 50, 51, 55, 57:
		goto af
	case 52, 53, 58:
		goto ah
	case 54:
		goto aj
	case 85, 86, 89, 90, 94, 96:
		az = c
		goto s
	case 87, 88, 95:
		goto aS
	case 91, 92, 97:
		goto a2
	case 93:
		goto aT
	default:
		h = 3
		goto d
	case 110:
		goto u
	case 111:
		bb = 0
		goto w
	case 112:
		goto ba
	case 118:
		goto W
	case 119:
		goto X
	case 120:
		am = 2
		e = an
		goto a
	case 121, 122, 123, 124:
	case 127, 131:
		goto Q
	case 128, 129, 130, 132:
		goto Y
	case 133, 134, 135, 136, 137, 138, 140, 141, 142, 143:
		goto f
	case 151, 152, 153:
		goto aa
	case 167:
		goto ac
	}
	h = 2
	goto d
bf:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = b7<<2 + 10188704
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = O + 4
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	if t == -1 {
		goto e
	}
	if l2 != 0 {
		goto bg
	}
	if uint32(t) < 256 {
		as = t
		goto A
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	ce = cd | 128
	*(*uint8)(unsafe.Add(a, uint32(l0)+51)) = uint8(ce)
	O = aS
	goto z
y:
	h = 0
	goto d
bd:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6 == 10 {
		goto bf
	}
	goto y
be:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	g = c + b5
	goto b
A:
	aV = s + int32(uint32(as)>>3)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cg = int32(int64(cf) | int64(int32(1)<<(uint(as&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cg)
	O = aS
	goto z
bg:
	aT = N + 10
	ao = 0
	aU = *(*int32)(unsafe.Add(a, _consts[85]))
	if ao < aU {
		goto bh
	}
	ap = ao
bi:
	P = ao
	aq = 10181840
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != ap {
		goto bk
	}
	ar = ap
bl:
	Q = t
	R = ar
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < R {
		goto bn
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[86])))
	cb = ca | Q
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(N)+10)))
	as = cc
	goto A
bh:
	ap = aU
	goto bi
bo:
	P = P + 1
	aq = aq + 4
	goto bj
bk:
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if b8 < t {
		goto bo
	}
	ar = P
	goto bl
bn:
	b9 = Q&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aT+R))) = uint8(b9)
	Q = int32(uint32(Q) >> 6)
	R = R - 1
	goto bm
bc:
	a4 = v + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = a4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = a5 + 1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if a6 < -64 {
		a5 = au
		goto bp
	}
	a7 = au
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = a7 + 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if cr < -64 {
		a7 = av
		goto bq
	}
	w = cq
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 255
	if uint32(a6&a8) < uint32(w&a8) {
		v = av
		goto x
	}
	a9 = s + int32(uint32(w&248)>>3)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = 1
	ct = int32(int64(cs) | int64(ba<<(uint(w&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ct)
	w = w + ba
	goto br
bb:
	a0 = v + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a2 = a0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = a2 + 1
	cn = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if cn < -64 {
		a2 = at
		goto bs
	}
	a3 = s + int32(uint32(a1&248)>>3)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cp = int32(int64(co) | int64(int32(1)<<(uint(a1&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cp)
	v = at
	goto x
a8:
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc
	*(*int32)(unsafe.Add(a, uint32(aM)+3)) = bc
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cv = cu | 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bd = cw
	goto a9
a5:
	x = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 32 {
		i = ay
		goto i
	}
	be = x + s
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(x+S))))
	cB = cz | cA
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cB)
	x = x + 1
	goto bt
a7:
	j = 128
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 255 < uint32(j) {
		i = ay
		goto i
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(j)>>3)))))
	if int32(uint32(cC)>>(uint(j&7)%32))&1 != 0 {
		goto bv
	}
	bf = j
bw:
	j = bf + 1
	goto bu
bv:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cE = int32(int64(cD) | int64(int32(1)<<(uint(int32(uint32(j)>>6))%32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cE)
	bf = j | 63
	goto bw
a3:
	if bj&2240 == 0 {
		c = i
		e = bh
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bk = cJ | cK
	bl = 0
	if bk != 0 {
		goto bx
	}
	bm = 5
by:
	c = i + bm
	e = base.B2i32(bk != bl)
	goto a
bx:
	bm = bl
	goto by
c:
	g = az + 2
	goto b
aZ:
	dD = m.G0
	Y = dD - 16
	m.G0 = Y
	bz = l0 + 20
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != d {
		goto bA
	}
	if d == 32 {
		goto B
	}
	o = 128
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 256 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(o)>>3))+512)))
	if int32(uint32(dJ)>>(uint(o&7)%32))&1 != 0 {
		goto bC
	}
bD:
	o = o + 1
	goto bB
aY:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != d {
		goto bF
	}
	if d == 32 {
		goto C
	}
	X = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 8 {
		goto C
	}
	dC = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+X))) = uint8(dC)
	X = X + 1
	goto bG
aX:
	do = m.G0
	W = do - 16
	m.G0 = W
	bu = l0 + 20
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != d {
		goto bI
	}
	if d == 32 {
		goto D
	}
	n = 128
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 256 {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(n)>>3))+512)))
	if int32(uint32(du)>>(uint(n&7)%32))&1 != 0 {
		goto bK
	}
bL:
	n = n + 1
	goto bJ
aW:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != d {
		goto bN
	}
	if d == 32 {
		goto E
	}
	V = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 8 {
		goto E
	}
	dn = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+V))) = uint8(dn)
	V = V + 1
	goto bO
aV:
	c9 = m.G0
	U = c9 - 16
	m.G0 = U
	bp = l0 + 20
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != d {
		goto bQ
	}
	if d == 32 {
		goto F
	}
	l = 128
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 256 {
		goto F
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(l)>>3))+512)))
	if int32(uint32(df)>>(uint(l&7)%32))&1 != 0 {
		goto bS
	}
bT:
	l = l + 1
	goto bR
aU:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != d {
		goto bV
	}
	if d == 32 {
		goto G
	}
	T = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 8 {
		goto G
	}
	c8 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0+44+T))) = uint8(c8)
	T = T + 1
	goto bW
a0:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cX = cW | 60
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(cX)
	if l2 != 0 {
		goto bX
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	c3 = c2 | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c3)
	goto c
a1:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	cN = cM | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	cP = cO | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cP)
	if l2 == 0 {
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
		cV = cU | 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cV)
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	cR = cQ | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	cT = cS | 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(cT)
	goto c
bX:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	bn = 4
	cZ = cY | bn
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	c1 = c0 | bn
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c1)
	goto c
bV:
	bo = z + (l0 + 20)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(z+(c4+576)))))
	c7 = c5 | (c6 ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(c7)
	z = z + 1
	goto bU
G:
	goto c
bQ:
	bq = A + bp
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(A+(da+576)))))
	dd = db | dc
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dd)
	A = A + 1
	goto bP
F:
	m.G0 = U + 16
	goto c
bS:
	m.StepsLeft = b - 1
	dg = Fn4662(m, l, U+10)
	a = m.M
	b = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(U)+10)))
	bs = bp + int32(uint32(br)>>3)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	di = int32(int64(dh) | int64(int32(1)<<(uint(br&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(di)
	goto bT
bN:
	bt = B + (l0 + 20)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(B+(dj+512)))))
	dm = dk | (dl ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(dm)
	B = B + 1
	goto bM
E:
	goto c
bI:
	bv = C + bu
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(C+(dp+512)))))
	ds = dq | dr
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ds)
	C = C + 1
	goto bH
D:
	m.G0 = W + 16
	goto c
bK:
	m.StepsLeft = b - 1
	dv = Fn4662(m, n, W+10)
	a = m.M
	b = m.StepsLeft
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+10)))
	bx = bu + int32(uint32(bw)>>3)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dx = int32(int64(dw) | int64(int32(1)<<(uint(bw&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dx)
	goto bL
bF:
	by = D + (l0 + 20)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(D+(dy+672)))))
	dB = dz | (dA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(dB)
	D = D + 1
	goto bE
C:
	goto c
bA:
	bA = E + bz
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(E+(dE+672)))))
	dH = dF | dG
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dH)
	E = E + 1
	goto bz
B:
	m.G0 = Y + 16
	goto c
bC:
	m.StepsLeft = b - 1
	dK = Fn4662(m, o, Y+10)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+10)))
	bC = bz + int32(uint32(bB)>>3)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dM = int32(int64(dL) | int64(int32(1)<<(uint(bB&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(dM)
	goto bD
aO:
	bE = F + bD
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(F+(dO+672)))))
	dR = dP | dQ
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(dR)
	F = F + 1
	goto aN
r:
	m.G0 = Z + 16
	goto e
aQ:
	m.StepsLeft = b - 1
	dU = Fn4662(m, p, Z+10)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+10)))
	bG = bD + int32(uint32(bF)>>3)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	dW = int32(int64(dV) | int64(int32(1)<<(uint(bF&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dW)
	goto aR
aK:
	bH = G + (l0 + 20)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+(dX+672)))))
	d0 = dY | (dZ ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(d0)
	G = G + 1
	goto aJ
q:
	goto e
aE:
	bJ = H + bI
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(d3+512)))))
	d6 = d4 | d5
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(d6)
	H = H + 1
	goto aD
p:
	m.G0 = ab + 16
	goto e
aG:
	m.StepsLeft = b - 1
	d9 = Fn4662(m, q, ab+10)
	a = m.M
	b = m.StepsLeft
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+10)))
	bL = bI + int32(uint32(bK)>>3)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	eb = int32(int64(ea) | int64(int32(1)<<(uint(bK&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(eb)
	goto aH
aA:
	bM = I + (l0 + 20)
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(I+(ec+512)))))
	ef = ed | (ee ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(ef)
	I = I + 1
	goto az
o:
	goto e
au:
	bO = J + bN
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(J+(ei+576)))))
	el = ej | ek
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(el)
	J = J + 1
	goto at
n:
	m.G0 = ad + 16
	goto e
aw:
	m.StepsLeft = b - 1
	eo = Fn4662(m, r, ad+10)
	a = m.M
	b = m.StepsLeft
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+10)))
	bQ = bN + int32(uint32(bP)>>3)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	eq = int32(int64(ep) | int64(int32(1)<<(uint(bP&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(eq)
	goto ax
aq:
	bR = K + (l0 + 20)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(K+(er+576)))))
	eu = es | (et ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(eu)
	K = K + 1
	goto ap
m:
	goto e
an:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	bS = 4
	ez = ey | bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eB = eA | bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(eB)
	goto e
al:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	eJ = eI | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eL = eK | 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(eL)
	af = c
	goto h
bY:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ff == 10 {
		c = f
		e = aI
		goto a
	}
	goto f
U:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	f = fd + (f + fe<<8)
	goto g
T:
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	f = f + fc
	goto g
V:
	ak = f
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	aJ = e9 + (ak + fa<<8)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fb == 120 {
		ak = aJ
		goto bZ
	}
	f = aJ + 3
	goto g
S:
	aI = 0
	switch L - 6 {
	case 0, 1, 2, 3, 4, 5, 11, 13, 15, 23, 24, 29, 30, 35, 37, 42, 43:
		c = f
		e = aI
		goto a
	case 6, 7, 8, 9, 12, 14, 16, 17, 18, 19, 20, 21, 22, 25, 26, 27, 28, 31, 32, 33, 34, 36, 38, 39, 40, 41:
		goto f
	case 10:
		goto bY
	default:
	}
	switch L - 54 {
	case 0, 2:
		c = f
		e = aI
		goto a
	default:
		goto f
	}
P:
	al = c
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	aK = fg + (al + fh<<8)
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fi == 120 {
		al = aK
		goto b0
	}
	g = aK + 3
	goto b
}
func Fn4664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ch, n, a0, ci, cj, ck, a1, an, a2, a3, ao, a4, f, d, j int32
	var e, ap, E, O, aq, l, t, P, ar, a5, as, at, au, Q, av, a6 int32
	var aw, cl, k, c, o, cm, cn, a7, co, cp, a8, cq, ax, R, cr, cs int32
	var ay, ct, cu, cv, a9, az, aA, ba, S, cw, cx, aB, cy, T, cz, cA int32
	var bb, U, cB, cC, aC, bc, bd, be, cD, cE, cF, cG, V, cH, cI, aD int32
	var cJ, aE, aF, bf, cK, bg, cL, bh, aG, cM, cN, aH, bi, cO, cP, cQ int32
	var cR, bj, bk, bl, bm, bn, cS, bo, cT, bp, cU, bq, cV, br, cW, cX int32
	var cY, w, cZ, bs, bt, bu, c0, c1, bv, aI, c2, c3, c4, bw, c5, c6 int32
	var c7, W, X, Y, aJ, c8, c9, x, da, bx, by, g, p, db, dc, dd int32
	var de, df, bz, bA, bB, dg, dh, y, di, bC, dj, bD, dk, bE, dl, bF int32
	var F, dm, Z, bG, dn, aa, do, dp, aK, dq, ab, dr, ds, aL, aM, bH int32
	var bI, bJ, aN, aO, ac, aP, aQ, dt, du, dv, dw, dx, ad, bK, dy, dz int32
	var dA, bL, z, dB, dC, bM, ae, dD, dE, aR, dF, af, dG, dH, ag, aS int32
	var aT, aU, aV, dI, dJ, u, dK, bN, aW, dL, bO, h, q, dM, dN, dO int32
	var dP, dQ, bP, bQ, bR, dR, dS, A, dT, bS, dU, bT, dV, bU, dW, bV int32
	var G, dX, ah, bW, dY, ai, dZ, d0, aj, d1, bX, i, r, d2, d3, d4 int32
	var d5, d6, bY, bZ, b0, d7, d8, b1, d9, b2, ea, b3, eb, b4, ec, b5 int32
	var H, ed, ak, b6, ee, al, ef, eg, aX, I, am, b7, b8, aY, aZ, b9 int32
	var ca, B, D, J, C, eh, cb, cc, cd, ei, ej, K, L, ek, ce, cf int32
	var cg, v, s int32
	_ = cl
	N = 0
	ch = m.G0
	n = ch - 16
	m.G0 = n
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((a0+116)&255) < 5 {
		s = N
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a1 + 1
	if 1000 < a1 {
		goto m
	}
	an = ci & 2097152
	a2 = l6 + 4
	if uint32((a0+119)&255) < 2 {
		goto D
	}
	a3 = 3
E:
	ao = -1
	a4 = 0
	d = a4
	e = l1 + a3
	E = a4
	aq = ao
	t = N
	ar = N
	as = l1 + ck<<8 + cj
	au = ao
	av = ao
	aw = N
	f = d
	j = e
	ap = E
	O = aq
	l = t
	P = ar
	a5 = as
	at = au
	Q = av
	a6 = aw
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = base.B2i32(65534 < f)
	if 65534 < f {
		goto F
	}
	k = f
G:
	if 65534 < f {
		goto H
	}
	c = j
I:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch o {
	case 0, 120, 121, 122, 123, 124:
		goto J
	case 1, 2, 4, 5, 23, 24, 25, 26, 27, 28, 118, 125, 126, 145, 146, 147, 148, 149, 150, 169, 170:
		bd = c
		be = o
		goto o
	case 3, 155, 157, 159, 161, 163, 166:
		goto K
	case 6, 7, 8, 9, 10, 11, 12, 13, 18, 19, 20, 21, 22:
		bk = c
		goto p
	case 14:
		goto L
	case 15, 16:
		goto M
	case 17:
		goto N
	case 29, 30, 31, 32, 35, 36, 43, 48, 49, 56, 61, 62, 69, 74, 75, 82:
		goto O
	case 33, 34, 37, 38, 39, 40, 42, 44, 45, 46, 47, 50, 51, 52, 53, 55, 57, 58, 59, 60, 63, 64, 65, 66, 68, 70, 71, 72, 73, 76, 77, 78, 79, 81, 83, 84:
		goto P
	case 41, 54, 67, 80:
		goto Q
	case 85, 86, 89, 90, 94, 96:
		goto R
	case 87, 88, 95:
		goto S
	case 91, 92, 97:
		goto T
	case 93:
		goto U
	default:
		s = -3
	case 110, 111, 112:
		goto V
	case 113, 114:
		goto W
	case 115, 116:
		goto X
	case 117:
		goto Y
	case 119:
		goto Z
	case 127, 128, 129, 130, 131, 132:
		goto aa
	case 133, 134, 136, 140, 141:
		goto k
	case 135:
		goto ab
	case 137, 138, 142, 143:
		goto ac
	case 139, 144:
		goto ad
	case 151, 152, 153, 167:
		goto ae
	case 154, 156, 158, 160, 162:
		goto af
	case 164, 165:
		goto m
	}
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return s
m:
	s = -1
	goto b
D:
	a3 = 5
	goto E
F:
	k = 65535
	goto G
c:
	d = k
	e = v
	f = d
	j = e
	goto a
ag:
	s = T
	goto b
g:
	C = c + J
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cb = eh - 98
	if 11 < uint32(cb) {
		goto ah
	}
	cc = int32(1) << (uint(cb) % 32)
	if cc&1331 == 0 {
		goto ai
	}
	K = 0
	L = C + 1
n:
	if 0 < B {
		goto aj
	}
ak:
	ce = 65535
	cf = B * K
	if ce-k < cf {
		goto al
	}
	cg = cf + k
am:
	d = cg
	e = L
	t = D
	f = d
	j = e
	l = t
	goto a
q:
	B = b9
	D = ca
	J = aI
	goto g
r:
	s = -2
	goto b
W:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = dI | dJ<<8
	dK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if u <= dK {
		goto an
	}
ao:
	aW = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if dL&2 != 0 {
		I = aW
		am = l
		goto l
	}
	bO = 0
	h = l2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q != 112 {
		goto ap
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	h = dN + (h + dO<<8)
	goto d
Y:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bL = 8
	z = dz + (l2 + dA<<(uint(bL)%32))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	bM = dB | dC<<(uint(bL)%32)
	if Q == bM {
		aS = l
		aT = P
		aU = Q
		aV = k + P
		goto s
	}
	ae = z
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	aR = dD + (ae + dE<<8)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dF == 120 {
		ae = aR
		goto aq
	}
	if base.B2i32(uint32(c) < uint32(aR))&base.B2i32(uint32(z) < uint32(c)) != 0 {
		goto t
	}
	af = l4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	ag = Fn4664(m, l0, z, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if ag < 0 {
		goto at
	}
	aS = l
	aT = ag
	aU = bM
	aV = k + ag
s:
	d = aV
	e = c + ap + 3
	E = 0
	t = aS
	ar = aT
	av = aU
	f = d
	j = e
	ap = E
	l = t
	P = ar
	Q = av
	goto a
P:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	ad = c + dx
	if l3 == 0 {
		d = k
		e = ad
		f = d
		j = e
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ad-1))))
	if uint32(bK) < 192 {
		d = k
		e = ad
		f = d
		j = e
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bK&63)+uint32(_consts[87]))))
	v = ad + dy
	goto c
af:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	v = dv + (c + dw)
	goto c
K:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	v = c + du
	goto c
X:
	bv = 0
	aI = 5
	if an != 0 {
		B = bv
		D = l
		J = aI
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if c2&2 != 0 {
		B = bv
		D = l
		J = aI
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bw = 8
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	W = 2147483647
	X = l0 + 112 + c5*(c6|c7<<(uint(bw)%32))
	Y = l
	aJ = c3 | c4<<(uint(bw)%32)
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ <= 0 {
		b9 = W
		ca = Y
		goto q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	x = c8 | c9<<8
	da = *(*int32)(unsafe.Add(a, uint32(l6)))
	if x <= da {
		goto av
	}
aw:
	by = 0
	g = l2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 112 {
		goto ax
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	g = dc + (g + dd<<8)
	goto e
V:
	if o == 112 {
		goto ay
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	w = c + cY
az:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bs = cZ - 98
	if uint32(bs) <= 11 {
		goto aA
	}
	d = k + 1
	e = w
	f = d
	j = e
	goto a
T:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	bq = 2
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((cV-15)&255) < uint32(bq) {
		goto aB
	}
	br = 0
aC:
	v = cU + (c + br)
	goto c
R:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	bo = 2
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((cT-15)&255) < uint32(bo) {
		goto aD
	}
	bp = 0
aE:
	v = cS + (c + bp)
	goto c
L:
	if l3 != 0 {
		goto m
	}
	bn = 1
	d = k + bn
	e = c + bn
	f = d
	j = e
	goto a
N:
	bm = 1
	d = k + bm
	e = c + bm
	f = d
	j = e
	goto a
p:
	bl = 1
	d = k + bl
	e = bk + bl
	f = d
	j = e
	goto a
M:
	bk = c + 2
	goto p
U:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((cR-15)&255) < 2 {
		goto aF
	}
	bj = 4
aG:
	d = cP | cQ<<8 + k
	e = c + bj
	f = d
	j = e
	goto a
Q:
	aG = c + 4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aH = cM | cN<<8 + k
	if l3 == 0 {
		d = aH
		e = aG
		f = d
		j = e
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(bi) < 192 {
		d = aH
		e = aG
		f = d
		j = e
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bi&63)+uint32(_consts[87]))))
	d = aH
	e = aG + cO
	f = d
	j = e
	goto a
S:
	bg = 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((cL-15)&255) < uint32(bg) {
		goto aH
	}
	bh = bg
aI:
	d = k + 1
	e = c + bh
	f = d
	j = e
	goto a
O:
	aE = c + 2
	aF = k + 1
	if l3 == 0 {
		d = aF
		e = aE
		f = d
		j = e
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(bf) < 192 {
		d = aF
		e = aE
		f = d
		j = e
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bf&63)+uint32(_consts[87]))))
	d = aF
	e = aE + cK
	f = d
	j = e
	goto a
ae:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))))
	V = c + cG
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	aD = cH + (V + cI<<8)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cJ == 120 {
		V = aD
		goto aJ
	}
	v = aD + 3
	goto c
Z:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	v = cE + (c + cF<<8)
	goto c
o:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[72]))))
	v = bd + cD
	goto c
aa:
	U = c
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	aC = cB + (U + cC<<8)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bc == 120 {
		U = aC
		goto aK
	}
	bd = aC
	be = bc
	goto o
J:
	if (l|base.B2i32(O <= k))&base.B2i32(0 <= O) != 0 {
		goto aL
	}
	T = k
aM:
	if base.B2i32(T == 0)|base.B2i32(o != 120) != 0 {
		goto ag
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bb = 0
	d = bb
	e = c + 3
	aq = T
	t = bb
	as = cz + (c + cA<<8)
	f = d
	j = e
	O = aq
	l = t
	a5 = as
	goto a
ac:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a9 = cu | cv<<8
	if an == 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	az = Fn4664(m, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	if az < 0 {
		s = az
		goto b
	}
	aA = az
	ba = a9
aP:
	S = c
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	aB = cw + (S + cx<<8)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cy == 120 {
		S = aB
		goto aQ
	}
	d = aA + k
	e = aB + 3
	au = ba
	aw = aA
	f = d
	j = e
	at = au
	a6 = aw
	goto a
k:
	m.StepsLeft = b - 1
	ax = Fn4664(m, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	if ax < 0 {
		s = ax
		goto b
	}
	R = c
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	ay = cr + (R + cs<<8)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if ct == 120 {
		R = ay
		goto aR
	}
	d = ax + k
	e = ay + 3
	f = d
	j = e
	goto a
ab:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if cp != 117 {
		goto k
	}
	a8 = 3
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if cq == 121 {
		d = k
		e = c + a8
		E = a8
		f = d
		j = e
		ap = E
		goto a
	}
	goto k
ad:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a7 = cm + (c + cn<<8)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if co == 120 {
		goto k
	}
	v = a7 + 3
	goto c
H:
	c = a5
	goto I
aN:
	if a9 == at {
		aA = a6
		ba = at
		goto aP
	}
	goto aO
aL:
	T = O
	goto aM
aH:
	bh = 4
	goto aI
aF:
	bj = 6
	goto aG
aD:
	bp = bo
	goto aE
aB:
	br = bq
	goto aC
ay:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	w = cW + (c + cX<<8)
	goto az
aA:
	bt = int32(1) << (uint(bs) % 32)
	if bt&1331 != 0 {
		goto aS
	}
	if bt&524 == 0 {
		goto aT
	}
	bu = k + 1
aU:
	d = bu
	e = w + 1
	f = d
	j = e
	goto a
aT:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	d = c0 | c1<<8 + k
	e = w + 5
	f = d
	j = e
	goto a
aS:
	bu = k
	goto aU
u:
	if ac < W {
		goto aV
	}
	aQ = W
aW:
	if ac <= 0 {
		b9 = aQ
		ca = aP
		goto q
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	W = aQ
	X = X + dt
	Y = aP
	aJ = aJ - 1
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(l6+x<<2)))
	if 0 <= bx {
		ac = bx
		aP = Y
		goto u
	}
	goto aw
aX:
	if y == 0 {
		goto r
	}
	aa = y
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	aK = do + (aa + dp<<8)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dq == 120 {
		aa = aK
		goto aY
	}
	if base.B2i32(uint32(c) < uint32(aK))&base.B2i32(uint32(y) < uint32(c)) != 0 {
		goto v
	}
	ab = l4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	aL = Fn4664(m, l0, y, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if aL < 0 {
		s = aL
		goto b
	}
	aM = aL
	bH = Y
a1:
	bI = 2
	*(*int32)(unsafe.Add(a, uint32(l6+x<<(uint(bI)%32)))) = aM
	bJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	aN = bJ + 1
	aO = a2 + bJ<<(uint(bI)%32)
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN < x {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = x
	ac = aM
	aP = bH
	goto u
h:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	Z = F + dm
	if base.B2i32(l3 == 0)|base.B2i32(55 < uint32((p-29)&255)) != 0 {
		g = Z
		goto e
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Z-1))))
	if uint32(bG) < 192 {
		g = Z
		goto e
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bG&63)+uint32(_consts[87]))))
	g = Z + dn
	goto e
a4:
	bE = 2
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((dl-15)&255) < uint32(bE) {
		goto a5
	}
	bF = 0
a6:
	F = g + bF
	goto h
a7:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	F = g + dk
	goto h
a8:
	if int32(1)<<(uint(bz)%32)&3647 != 0 {
		goto a4
	}
	bC = 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((dj-15)&255) < uint32(bC) {
		goto a9
	}
	bD = 0
ba:
	F = g + bD
	goto h
bb:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	g = g + di
	goto e
w:
	goto aX
x:
	y = g
	goto w
bc:
	bz = p - 85
	if uint32(bz) <= 12 {
		goto a8
	}
	bA = p - 137
	if 25 < uint32(bA) {
		F = g
		goto h
	}
	bB = int32(1) << (uint(bA) % 32)
	if bB&44695552 != 0 {
		goto a7
	}
	if bB&99 == 0 {
		F = g
		goto h
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if dg|dh<<8 != x {
		goto bb
	}
	goto x
bd:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	g = de + (g + df<<8)
	goto e
ax:
	if p == 119 {
		goto bd
	}
	if p == 0 {
		y = by
		goto w
	}
	if 1 < uint32((p-125)&255) {
		goto bc
	}
	if x < by {
		goto x
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))))
	g = g + db
	goto e
a9:
	bD = bC
	goto ba
a5:
	bF = bE
	goto a6
v:
	aM = 0
	bH = 1
	goto a1
a0:
	dr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if dr == y {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	ab = ds
	goto aZ
a3:
	*(*int32)(unsafe.Add(a, uint32(aO))) = -1
	aN = aN + 1
	aO = aO + 4
	goto a2
aV:
	aQ = ac
	goto aW
t:
	aS = 1
	aT = P
	aU = Q
	aV = k
	goto s
as:
	dG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if dG == z {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(af)))
	af = dH
	goto ar
at:
	s = ag
	goto b
an:
	bN = *(*int32)(unsafe.Add(a, uint32(l6+u<<2)))
	if 0 <= bN {
		B = bN
		D = l
		J = 3
		goto g
	}
	goto ao
l:
	b7 = 2
	*(*int32)(unsafe.Add(a, uint32(l6+u<<(uint(b7)%32)))) = I
	b8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aY = b8 + 1
	aZ = a2 + b8<<(uint(b7)%32)
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY < u {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	B = I
	D = am
	J = 3
	goto g
bg:
	if A == 0 {
		goto r
	}
	ai = A
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	aj = dZ + (ai + d0<<8)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if d1 == 120 {
		ai = aj
		goto bh
	}
	if an != 0 {
		goto bi
	}
bj:
	if base.B2i32(uint32(c) < uint32(aj))&base.B2i32(uint32(A) < uint32(c)) != 0 {
		goto y
	}
	al = l4
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l4
	m.StepsLeft = b - 1
	aX = Fn4664(m, l0, A, l2, l3, n+8, l5, l6)
	a = m.M
	b = m.StepsLeft
	if aX < 0 {
		s = aX
		goto b
	}
	I = aX
	am = l
	goto l
i:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	ah = G + dX
	if base.B2i32(l3 == 0)|base.B2i32(55 < uint32((q-29)&255)) != 0 {
		h = ah
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ah-1))))
	if uint32(bW) < 192 {
		h = ah
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bW&63)+uint32(_consts[87]))))
	h = ah + dY
	goto d
bm:
	bU = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((dW-15)&255) < uint32(bU) {
		goto bn
	}
	bV = 0
bo:
	G = h + bV
	goto i
bp:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	G = h + dV
	goto i
bq:
	if int32(1)<<(uint(bP)%32)&3647 != 0 {
		goto bm
	}
	bS = 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if uint32((dU-15)&255) < uint32(bS) {
		goto br
	}
	bT = 0
bs:
	G = h + bT
	goto i
bt:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	h = h + dT
	goto d
z:
	goto bg
A:
	A = h
	goto z
bu:
	bP = q - 85
	if uint32(bP) <= 12 {
		goto bq
	}
	bQ = q - 137
	if 25 < uint32(bQ) {
		G = h
		goto i
	}
	bR = int32(1) << (uint(bQ) % 32)
	if bR&44695552 != 0 {
		goto bp
	}
	if bR&99 == 0 {
		G = h
		goto i
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if dR|dS<<8 != u {
		goto bt
	}
	goto A
bv:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	h = dP + (h + dQ<<8)
	goto d
ap:
	if q == 119 {
		goto bv
	}
	if q == 0 {
		A = bO
		goto z
	}
	if 1 < uint32((q-125)&255) {
		goto bu
	}
	if u < bO {
		goto A
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))))
	h = h + dM
	goto d
br:
	bT = bS
	goto bs
bn:
	bV = bU
	goto bo
bi:
	bX = 0
	i = aj
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 112 {
		goto bw
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	i = d3 + (i + d4<<8)
	goto f
bx:
	if b1 != 0 {
		I = aW
		am = l
		goto l
	}
	goto bj
j:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))))
	ak = H + ed
	if base.B2i32(l3 == 0)|base.B2i32(55 < uint32((r-29)&255)) != 0 {
		i = ak
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	if uint32(b6) < 192 {
		i = ak
		goto f
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b6&63)+uint32(_consts[87]))))
	i = ak + ee
	goto f
by:
	b4 = 2
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((ec-15)&255) < uint32(b4) {
		goto bz
	}
	b5 = 0
bA:
	H = i + b5
	goto j
bB:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	H = i + eb
	goto j
bC:
	if int32(1)<<(uint(bY)%32)&3647 != 0 {
		goto by
	}
	b2 = 2
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if uint32((ea-15)&255) < uint32(b2) {
		goto bD
	}
	b3 = 0
bE:
	H = i + b3
	goto j
bF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))))
	i = i + d9
	goto f
B:
	goto bx
C:
	b1 = i
	goto B
bG:
	bY = r - 85
	if uint32(bY) <= 12 {
		goto bC
	}
	bZ = r - 137
	if 25 < uint32(bZ) {
		H = i
		goto j
	}
	b0 = int32(1) << (uint(bZ) % 32)
	if b0&44695552 != 0 {
		goto bB
	}
	if b0&99 == 0 {
		H = i
		goto j
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if d7|d8<<8 != u {
		goto bF
	}
	goto C
bH:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	i = d5 + (i + d6<<8)
	goto f
bw:
	if r == 119 {
		goto bH
	}
	if r == 0 {
		b1 = bX
		goto B
	}
	if 1 < uint32((r-125)&255) {
		goto bG
	}
	if u < bX {
		goto C
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))))
	i = i + d2
	goto f
bD:
	b3 = b2
	goto bE
bz:
	b5 = b4
	goto bA
y:
	I = aW
	am = 1
	goto l
bl:
	ef = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ef == A {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	al = eg
	goto bk
bf:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = -1
	aY = aY + 1
	aZ = aZ + 4
	goto be
ah:
	K = 1
	L = C
	goto n
ai:
	if cc&524 == 0 {
		ei = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
		ej = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
		K = ei | ej<<8
		L = C + 5
		goto n
	}
	cd = 1
	K = cd
	L = C + cd
	goto n
aj:
	ek = base.I32_div_u_s(int32(2147483647), B)
	if uint32(ek) < uint32(K) {
		d = 65535
		e = L
		t = D
		f = d
		j = e
		l = t
		goto a
	}
	goto ak
al:
	cg = ce
	goto am
}
func Fn4678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, K, g, d, b, i, z, A, B, C, L, j, k, D, N, l int32
	var o, O, p, E, q, r, s, F, h, P, Q, t, R, u, n, v int32
	var S, w, T, U, G, H, V, I, e, f, J, W, x int32
	y = 0
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	d = l0
	b = y
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == -2147483648 {
		goto b
	}
	if 0 <= i {
		e = d
		f = b
		goto a
	}
	switch int32(uint32(i+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		e = d
		f = b
		goto a
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto i
	case 3, 26, 32, 60, 61, 62:
		A = b
		goto c
	case 4, 27, 28, 31:
		z = b
		goto d
	case 5:
		B = b
		goto e
	case 6:
		goto j
	case 15:
		goto k
	case 16, 17, 18, 19:
		goto l
	case 20:
		goto m
	case 23:
		goto n
	case 24:
		goto o
	case 36, 37, 39:
		goto p
	case 40, 44, 46, 48, 50:
		goto q
	default:
		x = 170
	}
f:
	m.G0 = g + 16
	m.StepsLeft = c
	return x
b:
	x = 0
	goto f
r:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = W
	goto f
a:
	J = e + 4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	d = J
	b = f
	goto h
n:
	if uint32(i+2145910769) < 2 {
		goto s
	}
	I = 0
t:
	e = d + I
	f = b
	goto a
p:
	j = g + 12
	k = g + 8
	D = 0
	N = m.G0
	l = N - 16
	m.G0 = l
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = o + 4
	E = p
	q = 2147483647
	r = o
	s = D
	F = D
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 4
	m.StepsLeft = c - 1
	h = Fn4689(m, j, l+12, k, l4, l2, l3)
	a = m.M
	c = m.StepsLeft
	if h < 0 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if R < h {
		goto w
	}
x:
	if s < h {
		goto y
	}
	u = s
z:
	if t < q {
		goto A
	}
	n = q
B:
	if h != t {
		goto C
	}
	v = F
D:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S | h
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if T<<16 == -2147418112 {
		E = w
		q = n
		r = w
		s = u
		F = v
		goto u
	}
	if v == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	U = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	if uint32(u) <= uint32(U) {
		G = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 200
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = O
G:
	H = 0
H:
	m.G0 = l + 16
	if H == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = V
	f = b
	goto a
q:
	C = d + 4
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	e = C + L<<2
	f = b
	goto a
e:
	e = d + 12
	f = B
	goto a
m:
	B = b + 1
	goto e
j:
	e = d + 16
	f = b
	goto a
c:
	e = d + 8
	f = A
	goto a
l:
	A = b + 1
	goto c
d:
	e = d + 4
	f = z
	goto a
k:
	z = b + 1
	goto d
i:
	e = d
	f = b + 1
	goto a
o:
	if 0 < b {
		goto I
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
I:
	e = d
	f = b - 1
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P == 0 {
		goto J
	}
K:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if Q != -1 {
		goto G
	}
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(k))) = 125
	goto K
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = h
	goto x
y:
	u = h
	goto z
A:
	n = t
	goto B
C:
	v = 1
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	H = 1
	goto H
E:
	G = 65535
	goto g
s:
	I = 4
	goto t
}
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, u, d, f, v, g, q, h, i, j, r, c, w, x, k, y int32
	var l, e, n, z, o, A, B, s, t int32
	p = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f + 4
	q = g
	h = 2147483647
	i = f
	j = p
	r = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 4
	m.StepsLeft = b - 1
	c = Fn4689(m, l0, d+12, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+168))
	if y < c {
		goto d
	}
e:
	if j < c {
		goto f
	}
	l = j
g:
	if k < h {
		goto h
	}
	e = h
i:
	if c != k {
		goto j
	}
	n = r
k:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z | c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if A<<16 == -2147418112 {
		q = o
		h = e
		i = o
		j = l
		r = n
		goto b
	}
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	B = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	if uint32(l) <= uint32(B) {
		s = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 200
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = v
n:
	t = 0
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if x != -1 {
		goto n
	}
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 125
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+168)) = c
	goto e
f:
	l = c
	goto g
h:
	e = k
	goto i
j:
	n = 1
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 1
	goto o
l:
	s = 65535
	goto a
}
func Fn4689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ce, c, a4, a5, d, az, W, t, n, H, u, o, cf, e, p int32
	var ab, a6, a7, a8, cg, aA, C, D, a9, ch, ba, bb, ac, X, ci, bc int32
	var bd, be, cj, E, q, f, ad, bf, bg, bh, bi, ck, cl, cm, bj, r int32
	var s, bk, cn, ae, aB, co, af, bl, cp, ag, aC, cq, aD, bm, aE, aF int32
	var aG, bn, I, cr, cs, aH, ct, aI, ah, aJ, cu, aK, cv, cw, bo, bp int32
	var cx, ai, cy, bq, cz, aL, R, cA, cB, cC, aM, aN, aO, br, bs, bt int32
	var aP, bu, aQ, cD, cE, cF, cG, aj, cH, bv, cI, v, ak, cJ, cK, F int32
	var aR, bw, bx, g, j, al, by, bz, bA, cL, bB, w, x, bC, cM, bD int32
	var bE, am, bF, an, cN, cO, aS, bG, bH, cP, ao, cQ, J, cR, aT, cS int32
	var aU, aV, aW, bI, ap, aq, bJ, cT, cU, bK, cV, S, cW, h, k, ar int32
	var bL, bM, bN, cX, bO, y, z, bP, cY, bQ, bR, aX, bS, K, as, Y int32
	var bT, cZ, at, c0, L, c1, aY, c2, c3, c4, aZ, a0, a1, bU, au, av int32
	var bV, c5, c6, bW, c7, T, bX, c8, bY, c9, aw, Z, bZ, da, b0, b1 int32
	var a2, b2, i, l, ax, b3, b4, b5, db, b6, A, B, b7, dc, b8, b9 int32
	var ay, ca, a3, N, G, O, P, Q, U, V, cb, dd, cc, cd int32
	aa = 0
	ce = m.G0
	c = ce - 32
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5 + 1
	if a5 <= 2000 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 135
a:
	cd = -1
T:
	m.G0 = c + 32
	m.StepsLeft = b
	return cd
S:
	d = a4
	az = aa
	W = aa
	t = aa
	n = aa
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= H {
		goto V
	}
	u = 1
	o = 0
	switch int32(uint32(H+2147418112) >> 16) {
	case 0, 24:
		ca = d
		goto y
	case 1, 25, 33:
		bS = o
		goto z
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8, 21, 43, 45, 47, 49:
		P = o
		Q = o
		U = t
		V = n
		goto j
	case 9, 13:
		goto ac
	default:
	case 11, 22:
		N = u
		G = u
		O = n
		goto i
	case 14:
		goto ad
	case 15:
		goto ae
	case 16, 17, 18, 19:
		K = o
		as = 12
		goto k
	case 20:
		goto af
	case 23:
		goto ag
	case 26:
		goto ah
	case 31:
		goto ai
	case 32:
		goto A
	case 34, 35, 38:
		goto aj
	case 36, 37, 39:
		goto ak
	case 40, 44, 46, 48, 50:
		goto al
	case 41, 42:
		goto am
	case 57, 58, 59:
		aw = o
		Z = u
		goto B
	case 60, 61, 62:
		goto an
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto a
ao:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = dd + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cc
	d = cc
	az = Q
	W = P
	t = cb
	n = Q + V
	goto U
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto a
j:
	cb = P + U
	if cb < 65536 {
		goto ao
	}
	goto C
h:
	P = 0
	Q = o
	U = t
	V = n
	goto j
i:
	if t^2147483647 < G {
		goto C
	}
	P = G
	Q = N
	U = t
	V = O
	goto j
o:
	N = 1
	G = a3
	O = n
	goto i
V:
	a3 = 1
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	cd = t
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 190
	goto a
am:
	b2 = 0
	i = d
	l = b2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = int32(uint32(ax) >> 16)
	switch b3 - 32768 {
	case 0:
		b6 = 0
		goto D
	case 1:
		goto aq
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto ar
	case 3:
		goto as
	default:
	case 13:
		goto at
	case 24:
		goto au
	case 25:
		goto av
	case 41, 45, 47, 49, 51:
		goto aw
	}
	if ax < 0 {
		A = i
		B = l
		goto d
	}
	b8 = i
	b9 = l
ax:
	i = b8 + 4
	l = b9
	goto ap
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	N = u
	G = u
	O = n
	goto i
B:
	bZ = 0
	if base.B2i32(W == bZ)|base.B2i32(Z == bZ) != 0 {
		goto E
	}
	da = base.I32_div_u_s(t^2147483647, W)
	if uint32(Z-1) <= uint32(da) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 65536 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = c9
	Z = bY
	goto B
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = c8
	G = bX
	O = n
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + as
	Y = c + 24
	bT = c + 28
	cZ = m.G0
	at = cZ - 16
	m.G0 = at
	c0 = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	L = c0 + K<<3
	if K <= 0 {
		goto q
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if c1&32 != 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if aY&1073741824 != 0 {
		T = -1
		goto l
	}
	if 0 <= aY {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	c3 = Fn4690(m, c2, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(bT))) = c4
	T = aY & 65535
l:
	m.G0 = at + 16
	if T < 0 {
		goto a
	}
	bX = T
	goto F
z:
	K = bS
	as = 4
	goto k
ab:
	bS = H & 65535
	goto z
af:
	K = o
	as = 16
	goto k
ad:
	K = o
	as = 4
	goto k
ae:
	h = d + 4
	k = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = int32(uint32(ar) >> 16)
	switch bL - 32768 {
	case 0:
		bO = 0
		goto G
	case 1:
		goto az
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto aA
	case 3:
		goto aB
	default:
	case 13:
		goto aC
	case 24:
		goto aD
	case 25:
		goto aE
	case 41, 45, 47, 49, 51:
		goto aF
	}
	if ar < 0 {
		y = h
		z = k
		goto e
	}
	bQ = h
	bR = k
aG:
	h = bQ + 4
	k = bR
	goto ay
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	if uint32(cJ) < uint32(v) {
		goto aH
	}
	if v == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l5)+120))
	F = cK
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == -2147483648 {
		goto H
	}
	if aR&-65536 == -2147155968 {
		goto aJ
	}
	if v|-2146959360 == aR {
		goto H
	}
	bw = F
aK:
	F = bw + 4
	goto aI
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = bv
	ak = cI
	goto m
ai:
	bv = H & 65535
	goto I
W:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cF&2 != 0 {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cG&32 != 0 {
		goto c
	}
	aj = H & 65535
	if 9 < uint32(aj) {
		bv = aj
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l5+44+aj<<2)))
	v = aj
	ak = cH
	goto m
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l5)+96))
	aL = o
	R = cz
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(cA) <= uint32(aL) {
		goto J
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(R+8))))
	if cB == bq {
		goto aM
	}
aN:
	aL = aL + 1
	R = R + 12
	goto aL
X:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cx&2 != 0 {
		goto c
	}
	goto A
ak:
	af = c + 24
	bl = 0
	cp = m.G0
	ag = cp - 16
	m.G0 = ag
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	cq = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = aC + 4
	bm = aD
	aE = 2147483647
	aF = aC
	aG = bl
	bn = bl
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 4
	m.StepsLeft = b - 1
	I = Fn4689(m, af, ag+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if I < 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l5)+168))
	if ct < I {
		goto aQ
	}
aR:
	if aG < I {
		goto aS
	}
	aI = aG
aT:
	if aH < aE {
		goto aU
	}
	ah = aE
aV:
	if I != aH {
		goto aW
	}
	aJ = bn
aX:
	cu = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cu | I
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	if cv<<16 == -2147418112 {
		bm = aK
		aE = ah
		aF = aK
		aG = aI
		bn = aJ
		goto aO
	}
	if aJ == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ah
	cw = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	if uint32(aI) <= uint32(cw) {
		bo = ah
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 200
aZ:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = cq
a0:
	bp = 0
a1:
	m.G0 = ag + 16
	if bp != 0 {
		P = o
		Q = o
		U = t
		V = n
		goto j
	}
	goto a
aj:
	bc = d + 4
	bd = c + 24
	be = 0
	cj = m.G0
	E = cj - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = be
	q = bc
	f = be
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad == -2147483648 {
		goto r
	}
	if 0 <= ad {
		r = q
		s = f
		goto b
	}
	switch int32(uint32(ad+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		r = q
		s = f
		goto b
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto a3
	case 3, 26, 32, 60, 61, 62:
		bg = f
		goto L
	case 4, 27, 28, 31:
		bf = f
		goto M
	case 5:
		bh = f
		goto N
	case 6:
		goto a4
	case 15:
		goto a5
	case 16, 17, 18, 19:
		goto a6
	case 20:
		goto a7
	case 23:
		goto a8
	case 24:
		goto a9
	case 36, 37, 39:
		goto ba
	case 40, 44, 46, 48, 50:
		goto bb
	default:
		ae = 170
	}
O:
	m.G0 = E + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	co = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	switch base.I32_rotl(co+2144075776, int32(16)) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8:
		goto bc
	case 9, 10, 11:
		goto bd
	default:
		P = 0
		Q = o
		U = t
		V = n
		goto j
	}
ag:
	X = H & 65535
	if X == 17 {
		goto be
	}
	if X == 22 {
		goto a
	}
	if 16 < uint32(X-6) {
		goto h
	}
	if X != 14 {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l5)+104))
	if ci&524288 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 136
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 16
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 12
	goto h
ac:
	e = d
	p = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(uint32(ab) >> 16)
	switch a6 - 32768 {
	case 0:
		aA = 0
		goto s
	case 1:
		goto bg
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bh
	case 3:
		goto bi
	default:
	case 13:
		goto bj
	case 24:
		goto bk
	case 25:
		goto bl
	case 41, 45, 47, 49, 51:
		goto bm
	}
	if ab < 0 {
		C = e
		D = p
		goto g
	}
	ba = e
	bb = p
bn:
	e = ba + 4
	p = bb
	goto bf
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	goto h
al:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + cf<<2 + 4
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	if ac != 0 {
		N = u
		G = u
		O = n
		goto i
	}
	goto p
g:
	a9 = a6 & 32767
	if 63 < uint32(a9) {
		goto bo
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[89]))))
	ba = C + ch<<2
	bb = D
	goto bn
s:
	ac = aA
	goto t
bj:
	aA = e
	goto s
bl:
	if p == 0 {
		goto bp
	}
	C = e
	D = p - 1
	goto g
bg:
	if 1|p != 0 {
		C = e
		D = p
		goto g
	}
	aA = e
	goto s
bh:
	C = e
	D = p + 1
	goto g
bm:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = e + cg<<2
	D = p
	goto g
bk:
	a8 = ab & 65535
	if 2 <= uint32(a8-27) {
		goto bq
	}
	C = e + 8
	D = p
	goto g
bi:
	if 9 < uint32(ab&65534) {
		goto br
	}
	a7 = 0
bs:
	C = e + a7
	D = p
	goto g
br:
	a7 = 4
	goto bs
bq:
	if 1 < uint32(a8-15) {
		C = e
		D = p
		goto g
	}
	C = e + 4
	D = p
	goto g
bp:
	ac = e
	goto t
bo:
	ac = 0
	goto t
be:
	N = u
	G = 2
	O = n
	goto i
P:
	if 1 < uint32(X-15) {
		a3 = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	a3 = u
	goto o
r:
	ae = 0
	goto O
bt:
	cn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ae = cn
	goto O
b:
	bk = r + 4
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bk
	q = bk
	f = s
	goto a2
a8:
	if uint32(ad+2145910769) < 2 {
		goto bu
	}
	bj = 0
bv:
	r = q + bj
	s = f
	goto b
ba:
	m.StepsLeft = b - 1
	cl = Fn4683(m, E+12, E+8, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto bt
	}
	cm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = cm
	s = f
	goto b
bb:
	bi = q + 4
	ck = *(*int32)(unsafe.Add(a, uint32(bi)))
	r = bi + ck<<2
	s = f
	goto b
N:
	r = q + 12
	s = bh
	goto b
a7:
	bh = f + 1
	goto N
a4:
	r = q + 16
	s = f
	goto b
L:
	r = q + 8
	s = bg
	goto b
a6:
	bg = f + 1
	goto L
M:
	r = q + 4
	s = bf
	goto b
a5:
	bf = f + 1
	goto M
a3:
	r = q
	s = f + 1
	goto b
a9:
	if 0 < f {
		goto bw
	}
	if bd == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = q
	goto r
bw:
	r = q
	s = f - 1
	goto b
bu:
	bj = 4
	goto bv
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 12
	goto h
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 4
	goto h
aP:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cr == 0 {
		goto bx
	}
by:
	cs = *(*int32)(unsafe.Add(a, uint32(l5)+84))
	if cs != -1 {
		goto a0
	}
	goto aZ
bx:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto by
aQ:
	*(*int32)(unsafe.Add(a, uint32(l5)+168)) = I
	goto aR
aS:
	aI = I
	goto aT
aU:
	ah = aH
	goto aV
aW:
	aJ = 1
	goto aX
K:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo
	bp = 1
	goto a1
aY:
	bo = 65535
	goto K
bz:
	if H&-65536 == -2145320960 {
		v = aQ
		ak = ai
		goto m
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(R+10))))
	if cD != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cE&32 == 0 {
		v = aQ
		ak = ai
		goto m
	}
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ai
	goto a
bA:
	aQ = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aQ != 0 {
		goto bz
	}
	goto J
aM:
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = ai + cy
	aN = cC
	aO = bq
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto bC
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if br != bs {
		goto bD
	}
	aP = 1
	aM = aM + aP
	aN = aN + aP
	aO = aO - aP
	goto bB
Q:
	if bu == 0 {
		goto bA
	}
	goto aN
bE:
	bu = bt
	goto Q
bC:
	bu = 0
	goto Q
bD:
	if uint32(bs) < uint32(br) {
		goto bF
	}
	bt = -1
bG:
	goto bE
bF:
	bt = 1
	goto bG
aH:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	bx = F + 4
	g = bx
	j = 0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	by = int32(uint32(al) >> 16)
	switch by - 32768 {
	case 0:
		bB = 0
		goto R
	case 1:
		goto bJ
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bK
	case 3:
		goto bL
	default:
	case 13:
		goto bM
	case 24:
		goto bN
	case 25:
		goto bO
	case 41, 45, 47, 49, 51:
		goto bP
	}
	if al < 0 {
		w = g
		x = j
		goto f
	}
	bD = g
	bE = j
bQ:
	g = bD + 4
	j = bE
	goto bI
H:
	goto bH
aJ:
	bw = F + 4
	goto aK
u:
	if am == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(uint32(F) < uint32(bF))&base.B2i32(uint32(bF) < uint32(am)) != 0 {
		goto c
	}
	an = l4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	aS = c + 12
	bG = c + 28
	bH = 16
	cP = m.G0
	ao = cP - bH
	m.G0 = ao
	cQ = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	J = cQ + v<<3
	if v <= 0 {
		goto v
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cR&32 != 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if aT&1073741824 != 0 {
		S = -1
		goto n
	}
	if 0 <= aT {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cS
	S = aT & 65535
n:
	m.G0 = ao + 16
	if 0 <= S {
		bX = S
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cW == 0 {
		goto c
	}
	goto a
f:
	bC = by & 32767
	if 63 < uint32(bC) {
		goto bT
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[89]))))
	bD = w + cM<<2
	bE = x
	goto bQ
R:
	am = bB
	goto u
bM:
	w = g
	x = j
	goto f
bO:
	if j == 0 {
		goto bU
	}
	w = g
	x = j - 1
	goto f
bJ:
	if 2|j != 0 {
		w = g
		x = j
		goto f
	}
	bB = g
	goto R
bK:
	w = g
	x = j + 1
	goto f
bP:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = g + cL<<2
	x = j
	goto f
bN:
	bA = al & 65535
	if 2 <= uint32(bA-27) {
		goto bV
	}
	w = g + 8
	x = j
	goto f
bL:
	if 9 < uint32(al&65534) {
		goto bW
	}
	bz = 0
bX:
	w = g + bz
	x = j
	goto f
bW:
	bz = 4
	goto bX
bV:
	if 1 < uint32(bA-15) {
		w = g
		x = j
		goto f
	}
	w = g + 4
	x = j
	goto f
bU:
	am = g
	goto u
bT:
	am = 0
	goto u
bS:
	cN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if cN == F {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	an = cO
	goto bR
v:
	aU = 2147483647
	aV = -1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aW = Fn4689(m, aS, ao+12, l2, l3, c+bH, l5)
	a = m.M
	b = m.StepsLeft
	if aW < 0 {
		goto bZ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bI < aU {
		goto b0
	}
	ap = aU
b1:
	if aV < aW {
		goto b2
	}
	aq = aV
b3:
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	cT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cT != -2145845248 {
		goto b4
	}
	if 0 < v {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap
	S = aq
	goto n
bZ:
	bK = -1
	if v <= 0 {
		S = bK
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cV | 1073741824
	S = bK
	goto n
b0:
	ap = bI
	goto b1
b2:
	aq = aW
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 4
	aU = ap
	aV = aq
	goto bY
b5:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aq | cU | -2147483648
	goto b6
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	goto h
e:
	bP = bL & 32767
	if 63 < uint32(bP) {
		goto b7
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[89]))))
	bQ = y + cY<<2
	bR = z
	goto aG
G:
	aX = bO
	goto w
aC:
	y = h
	z = k
	goto e
aE:
	if k == 0 {
		goto b8
	}
	y = h
	z = k - 1
	goto e
az:
	if 2|k != 0 {
		y = h
		z = k
		goto e
	}
	bO = h
	goto G
aA:
	y = h
	z = k + 1
	goto e
aF:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = h + cX<<2
	z = k
	goto e
aD:
	bN = ar & 65535
	if 2 <= uint32(bN-27) {
		goto b9
	}
	y = h + 8
	z = k
	goto e
aB:
	if 9 < uint32(ar&65534) {
		goto ca
	}
	bM = 0
cb:
	y = h + bM
	z = k
	goto e
ca:
	bM = 4
	goto cb
b9:
	if 1 < uint32(bN-15) {
		y = h
		z = k
		goto e
	}
	y = h + 4
	z = k
	goto e
b8:
	aX = h
	goto w
b7:
	aX = 0
	goto w
q:
	aZ = 2147483647
	a0 = -1
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a1 = Fn4689(m, Y, at+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if a1 < 0 {
		goto cd
	}
	bU = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bU < aZ {
		goto ce
	}
	au = aZ
cf:
	if a0 < a1 {
		goto cg
	}
	av = a0
ch:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if c5 != -2145845248 {
		goto ci
	}
	if 0 < K {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(bT))) = au
	T = av
	goto l
cd:
	bW = -1
	if K <= 0 {
		T = bW
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 | 1073741824
	T = bW
	goto l
ce:
	au = bU
	goto cf
cg:
	av = a1
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV + 4
	aZ = au
	a0 = av
	goto cc
cj:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av | c6 | -2147483648
	goto ck
E:
	if aw != 0 {
		goto cl
	}
	b0 = az
cm:
	b1 = n - b0
	if aw != 0 {
		goto cn
	}
	a2 = 0
co:
	if Z == 0 {
		goto cp
	}
	N = a2
	G = (Z - 1) * W
	O = b1
	goto i
cl:
	b0 = 0
	goto cm
cn:
	a2 = (aw - 1) * az
	goto co
cp:
	P = o
	Q = a2
	U = t - W
	V = b1
	goto j
x:
	if ay != 0 {
		ca = ay
		goto y
	}
	goto p
d:
	b7 = b3 & 32767
	if 63 < uint32(b7) {
		goto cq
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[89]))))
	b8 = A + dc<<2
	b9 = B
	goto ax
D:
	ay = b6
	goto x
at:
	A = i
	B = l
	goto d
av:
	if l == 0 {
		goto cr
	}
	A = i
	B = l - 1
	goto d
aq:
	if b2|l != 0 {
		A = i
		B = l
		goto d
	}
	b6 = i
	goto D
ar:
	A = i
	B = l + 1
	goto d
aw:
	db = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = i + db<<2
	B = l
	goto d
au:
	b5 = ax & 65535
	if 2 <= uint32(b5-27) {
		goto cs
	}
	A = i + 8
	B = l
	goto d
as:
	if 9 < uint32(ax&65534) {
		goto ct
	}
	b4 = 0
cu:
	A = i + b4
	B = l
	goto d
ct:
	b4 = 4
	goto cu
cs:
	if 1 < uint32(b5-15) {
		A = i
		B = l
		goto d
	}
	A = i + 4
	B = l
	goto d
cr:
	ay = i
	goto x
cq:
	ay = 0
	goto x
}
func Fn4691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, i, D, g, E, n, F, b, c, j, s, t, u, G, v, e int32
	var f, w, H, x, y, o, I, p, q, r, z, k, l, A, J, K int32
	var B, L, h int32
	C = m.G0
	i = C - 16
	m.G0 = i
	D = *(*int32)(unsafe.Add(a, uint32(l7)+128))
	g = D + l5<<3
	if l5 <= 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+110)))
	if E&32 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n&1073741824 != 0 {
		h = -1
		goto b
	}
	if 0 <= n {
		goto c
	}
	if l2 != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	h = n & 65535
b:
	m.G0 = i + 16
	m.StepsLeft = d
	return h
c:
	p = 2147483647
	q = -1
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	r = Fn4689(m, l0, i+12, l3, l4, l6, l7)
	a = m.M
	d = m.StepsLeft
	if r < 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z < p {
		goto j
	}
	k = p
k:
	if q < r {
		goto l
	}
	l = q
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if J != -2145845248 {
		goto n
	}
	if 0 < l5 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	h = l
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = F
	c = 0
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(uint32(j) >> 16)
	switch s - 32768 {
	case 0:
		v = 0
		goto e
	case 1:
		goto r
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto s
	case 3:
		goto t
	default:
	case 13:
		goto u
	case 24:
		goto v
	case 25:
		goto w
	case 41, 45, 47, 49, 51:
		goto x
	}
	if j < 0 {
		e = b
		f = c
		goto a
	}
	x = b
	y = c
y:
	b = x + 4
	c = y
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto g
a:
	w = s & 32767
	if 63 < uint32(w) {
		goto z
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[89]))))
	x = e + H<<2
	y = f
	goto y
e:
	o = v
	goto d
u:
	e = b
	f = c
	goto a
w:
	if c == 0 {
		goto A
	}
	e = b
	f = c - 1
	goto a
r:
	if 2|c != 0 {
		e = b
		f = c
		goto a
	}
	v = b
	goto e
s:
	e = b
	f = c + 1
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = b + G<<2
	f = c
	goto a
v:
	u = j & 65535
	if 2 <= uint32(u-27) {
		goto B
	}
	e = b + 8
	f = c
	goto a
t:
	if 9 < uint32(j&65534) {
		goto C
	}
	t = 0
D:
	e = b + t
	f = c
	goto a
C:
	t = 4
	goto D
B:
	if 1 < uint32(u-15) {
		e = b
		f = c
		goto a
	}
	e = b + 4
	f = c
	goto a
A:
	o = b
	goto d
z:
	o = 0
	goto d
i:
	B = -1
	if l5 <= 0 {
		h = B
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L | 1073741824
	h = B
	goto b
j:
	k = z
	goto k
l:
	l = r
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 4
	p = k
	q = l
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l | K | -2147483648
	goto p
}
func Fn4826(m *base.Module, l0 int32) {
	n := m.StepsLeft
	a := m.M
	var aw, e, F, o, G, H, I, J, K, L, N, O, P, Q, c, b int32
	var R, f, d, S, g, T, h, U, V, W, X int32
	var ax, ay, az, aA, aB, aC, aD, aE, Y, af, Z, ag, aa, ah, ab, ai int64
	var ac, aj, ad, ak, ae, al, am, aF, an, p, q, r, s, t, u, v int64
	var w, x, y, z, A, B, C, D, E, i, j, k, aG, aH, aI, aJ int64
	var aK, aL, aM, l, aN, ao, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, ap, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, aq, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, ar, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, at, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, au, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, av, cD, cE int64
	var cF, cG, cH, cI, cJ, cK int64
	aw = m.G0
	e = aw - 128
	m.G0 = e
	F = 0
	for {
		n--
		if n < 0 {
			n = base.StepsOut(m, n)
		}
		if F != 64 {
			o = l0 + F
			ax = int64(*(*uint8)(unsafe.Add(a, uint32(o+105))))
			ay = int64(*(*uint8)(unsafe.Add(a, uint32(o+104))))
			az = int64(*(*uint8)(unsafe.Add(a, uint32(o+106))))
			aA = int64(*(*uint8)(unsafe.Add(a, uint32(o+107))))
			aB = int64(*(*uint8)(unsafe.Add(a, uint32(o+108))))
			aC = int64(*(*uint8)(unsafe.Add(a, uint32(o+109))))
			aD = int64(*(*uint8)(unsafe.Add(a, uint32(o+110))))
			aE = int64(*(*uint8)(unsafe.Add(a, uint32(o+111))))
			*(*int64)(unsafe.Add(a, uint32(e - -64 + F))) = ax<<48 | ay<<56 | az<<40 | aA<<32 | aB<<24 | aC<<16 | aD<<8 ^ aE
			F = F + 8
			continue
		}
		break
		break
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int64)(unsafe.Add(a, uint32(e)+120))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ag = *(*int64)(unsafe.Add(a, uint32(e)+112))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int64)(unsafe.Add(a, uint32(e)+104))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int64)(unsafe.Add(a, uint32(e)+96))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int64)(unsafe.Add(a, uint32(e)+88))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(e)+80))
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	al = *(*int64)(unsafe.Add(a, uint32(e)+64))
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(e)+72))
	an = am ^ aF
	G = 8
	p = Y ^ af
	q = Z ^ ag
	r = aa ^ ah
	s = ab ^ ai
	t = ac ^ aj
	u = ad ^ ak
	v = ae ^ al
	w = an
	x = am
	y = ae
	z = ad
	A = ac
	B = ab
	C = aa
	D = Z
	E = Y
	for {
		n--
		if n < 0 {
			n = base.StepsOut(m, n)
		}
		if G != 88 {
			H = base.I32_wrap_i64(A)
			I = base.I32_wrap_i64(z)
			J = base.I32_wrap_i64(x)
			K = base.I32_wrap_i64(y)
			i = 48
			j = 40
			k = 32
			L = base.I32_wrap_i64(t)
			N = base.I32_wrap_i64(u)
			O = base.I32_wrap_i64(w)
			P = base.I32_wrap_i64(v)
			Q = base.I32_wrap_i64(B)
			c = 255
			b = 3
			aG = *(*int64)(unsafe.Add(a, uint32(Q&c<<(uint(b)%32))+uint32(_consts[90])))
			R = base.I32_wrap_i64(C)
			f = 5
			d = 2040
			aH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[91])))
			S = base.I32_wrap_i64(D)
			g = 13
			aI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[92])))
			T = base.I32_wrap_i64(E)
			h = 21
			aJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[93])))
			aK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			aL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			aM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			l = 56
			aN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			ao = aG ^ (aH ^ (aI ^ (aJ ^ (aK ^ (aL ^ (aM ^ aN))))))
			U = base.I32_wrap_i64(s)
			aO = *(*int64)(unsafe.Add(a, uint32(U&c<<(uint(b)%32))+uint32(_consts[90])))
			V = base.I32_wrap_i64(r)
			aP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[91])))
			W = base.I32_wrap_i64(q)
			aQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&d)+uint32(_consts[92])))
			X = base.I32_wrap_i64(p)
			aR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&d)+uint32(_consts[93])))
			aS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			aT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			aU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			aV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			aW = *(*int64)(unsafe.Add(a, uint32(H&c<<(uint(b)%32))+uint32(_consts[90])))
			aX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[91])))
			aY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[92])))
			aZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[93])))
			a0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			a1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			a2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			a3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			ap = aW ^ (aX ^ (aY ^ (aZ ^ (a0 ^ (a1 ^ (a2 ^ a3))))))
			a4 = *(*int64)(unsafe.Add(a, uint32(L&c<<(uint(b)%32))+uint32(_consts[90])))
			a5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[91])))
			a6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[92])))
			a7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&d)+uint32(_consts[93])))
			a8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			a9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			ba = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			bb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bc = *(*int64)(unsafe.Add(a, uint32(I&c<<(uint(b)%32))+uint32(_consts[90])))
			bd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[91])))
			be = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[92])))
			bf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[93])))
			bg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			bh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			bi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			aq = bc ^ (bd ^ (be ^ (bf ^ (bg ^ (bh ^ (bi ^ bj))))))
			bk = *(*int64)(unsafe.Add(a, uint32(N&c<<(uint(b)%32))+uint32(_consts[90])))
			bl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[91])))
			bm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[92])))
			bn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[93])))
			bo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			bp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			bq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			br = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bs = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
			bt = *(*int64)(unsafe.Add(a, uint32(J&c<<(uint(b)%32))+uint32(_consts[90])))
			bu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[91])))
			bv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[92])))
			bw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[93])))
			bx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			by = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			bz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			ar = bs ^ (bt ^ (bu ^ (bv ^ (bw ^ (bx ^ (by ^ (bz ^ bA)))))))
			bB = *(*int64)(unsafe.Add(a, uint32(O&c<<(uint(b)%32))+uint32(_consts[90])))
			bC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[91])))
			bD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[92])))
			bE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[93])))
			bF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			bG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			bH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			bI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bJ = *(*int64)(unsafe.Add(a, uint32(R&c<<(uint(b)%32))+uint32(_consts[90])))
			bK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[91])))
			bL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[92])))
			bM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[93])))
			bN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			bO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			bP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			as = bJ ^ (bK ^ (bL ^ (bM ^ (bN ^ (bO ^ (bP ^ bQ))))))
			bR = *(*int64)(unsafe.Add(a, uint32(V&c<<(uint(b)%32))+uint32(_consts[90])))
			bS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&d)+uint32(_consts[91])))
			bT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&d)+uint32(_consts[92])))
			bU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[93])))
			bV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			bW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			bX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			bY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			bZ = *(*int64)(unsafe.Add(a, uint32(S&c<<(uint(b)%32))+uint32(_consts[90])))
			b0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[91])))
			b1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[92])))
			b2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[93])))
			b3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			b4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			b5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			b6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			at = bZ ^ (b0 ^ (b1 ^ (b2 ^ (b3 ^ (b4 ^ (b5 ^ b6))))))
			b7 = *(*int64)(unsafe.Add(a, uint32(W&c<<(uint(b)%32))+uint32(_consts[90])))
			b8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&d)+uint32(_consts[91])))
			b9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[92])))
			ca = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[93])))
			cb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cf = *(*int64)(unsafe.Add(a, uint32(T&c<<(uint(b)%32))+uint32(_consts[90])))
			cg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[91])))
			ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[92])))
			ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[93])))
			cj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			ck = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			cl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			au = cf ^ (cg ^ (ch ^ (ci ^ (cj ^ (ck ^ (cl ^ cm))))))
			cn = *(*int64)(unsafe.Add(a, uint32(X&c<<(uint(b)%32))+uint32(_consts[90])))
			co = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[91])))
			cp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[92])))
			cq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[93])))
			cr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			cs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			ct = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cv = *(*int64)(unsafe.Add(a, uint32(K&c<<(uint(b)%32))+uint32(_consts[90])))
			cw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[91])))
			cx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[92])))
			cy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[93])))
			cz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			av = cv ^ (cw ^ (cx ^ (cy ^ (cz ^ (cA ^ (cB ^ cC))))))
			cD = *(*int64)(unsafe.Add(a, uint32(P&c<<(uint(b)%32))+uint32(_consts[90])))
			cE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[91])))
			cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[92])))
			cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[93])))
			cH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[94])))
			cI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[95])))
			cJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[97])))
			cK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[96])))
			G = G + 8
			p = av ^ (cD ^ (cE ^ (cF ^ (cG ^ (cH ^ (cI ^ (cJ ^ cK)))))))
			q = au ^ (cn ^ (co ^ (cp ^ (cq ^ (cr ^ (cs ^ (ct ^ cu)))))))
			r = at ^ (b7 ^ (b8 ^ (b9 ^ (ca ^ (cb ^ (cc ^ (cd ^ ce)))))))
			s = as ^ (bR ^ (bS ^ (bT ^ (bU ^ (bV ^ (bW ^ (bX ^ bY)))))))
			t = ao ^ (aO ^ (aP ^ (aQ ^ (aR ^ (aS ^ (aT ^ (aU ^ aV)))))))
			u = ap ^ (a4 ^ (a5 ^ (a6 ^ (a7 ^ (a8 ^ (a9 ^ (ba ^ bb)))))))
			v = ar ^ (bB ^ (bC ^ (bD ^ (bE ^ (bF ^ (bG ^ (bH ^ bI)))))))
			w = aq ^ (bk ^ (bl ^ (bm ^ (bn ^ (bo ^ (bp ^ (bq ^ br)))))))
			x = aq
			y = ar
			z = ap
			A = ao
			B = as
			C = at
			D = au
			E = av
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w ^ an
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = p ^ af ^ Y
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q ^ ag ^ Z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = r ^ ah ^ aa
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s ^ ai ^ ab
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t ^ aj ^ ac
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u ^ ak ^ ad
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v ^ al ^ ae
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e + 128
	m.StepsLeft = n
	return
}
func Fn5161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, au, cA, cB, av, i, aw, j, cC, k, cD, ax, cE, ay, az int32
	var aA, aB, cF, cG, cH, l, n, aC, o, cI, p, cJ, aD, cK, aE, aF int32
	var aG, aH, cL, cM, cN, cO, aI, aJ, q, aK, r, cP, s, cQ, aL, cR int32
	var aM, aN, aO, aP, cS, cT, t, aQ, u, cU, v, cV, aR, cW, aS, aT int32
	var aU, w, aV, x, cX, y, cY, aW, cZ, aX, aY, aZ, a0, c0, z, c1 int32
	var c2, a1, A, a2, B, c3, C, c4, a3, c5, a4, a5, a6, a7, D, a8 int32
	var E, c6, F, c7, a9, c8, ba, bb, bc, bd, be, c9, bf, G, bg, H int32
	var da, I, db, bh, dc, bi, bj, bk, bl, dd, de, df, dg, J, K, bm int32
	var L, dh, N, di, bn, dj, bo, bp, bq, br, dk, dl, dm, bs, O, bt int32
	var P, dn, Q, do, bu, dp, bv, bw, bx, dq, dr, d, ds, g, R, by int32
	var S, dt, T, du, bz, dv, bA, bB, bC, bD, dw, U, dx, V, dy, W int32
	var dz, dA, X, bE, dB, dC, bF, dD, bG, dE, bH, dF, dG, dH, dI, bI int32
	var dJ, bJ, bK, dK, dL, Y, dM, dN, dO, dP, Z, h, dQ, aa, bL, ab int32
	var dR, ac, dS, bM, dT, bN, bO, bP, bQ, dU, dV, dW, dX, dY, ad, bR int32
	var ae, dZ, af, d0, bS, d1, bT, bU, bV, d2, d3, d4, bW, e, d5, bX int32
	var ag, d6, ah, d7, bY, d8, bZ, b0, b1, b2, d9, b3, ai, ea, aj, eb int32
	var b4, ec, b5, b6, b7, b8, ed, ee, b9, ef, eg, ca, f, eh, cb, ak int32
	var ei, al, ej, cc, ek, cd, ce, cf, cg, el, ch, am, em, an, en, ci int32
	var eo, cj, ck, cl, cm, ep, eq, cn, er, ao, co, ap, es, aq, et, cp int32
	var eu, cq, cr, cs, ev, ew, ex, ey, ar, ct, as, ez, at, eA, cu, eB int32
	var cv, cw, cx, cy, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	_ = dG
	cz = m.G0
	c = cz - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8569800, c+16)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8428907, c)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = ct + 3
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(as) < uint32(ez) {
		cv = ar
		cw = ct
		cx = as
		goto i
	}
	at = as
j:
	m.StepsLeft = b - 1
	Fn4634(m, l0, at)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = cu
	cw = eB
	cx = at
i:
	cy = cv + cw
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(cy)+18)) = uint8(eC)
	eD = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(cy)+16)) = uint16(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = cx
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if au != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8569800, c+48)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if av&64 != 0 {
		goto m
	}
	l = av
n:
	if l&32 != 0 {
		goto o
	}
	aI = l
p:
	aJ = 7
	switch aI&aJ - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 3:
		goto s
	}
t:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = c2 & 7168
	if a1 != 2048 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		goto v
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = a8 + 15
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(c6) {
		ba = D
		bb = E
		bc = a8
		goto w
	}
	F = E
x:
	m.StepsLeft = b - 1
	Fn4634(m, l0, F)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = a9
	bb = F
	bc = c8
w:
	bd = ba + bc
	eJ = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(bd)+23)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = eK
	be = bb
y:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = be
z:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bf&16 != 0 {
		goto A
	}
	J = bf
B:
	if J&128 != 0 {
		goto C
	}
	bs = J
D:
	if bs&512 != 0 {
		goto E
	}
F:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dr&33554431 == 0 {
		goto b
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eM
	m.StepsLeft = b - 1
	d = Fn4171(m, c+40)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		goto G
	}
	T = g
H:
	m.StepsLeft = b - 1
	Fn4634(m, l0, T)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = T
	bB = bz
	bC = dv
I:
	if g != 0 {
		goto J
	}
K:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = bA
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dx + 1
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(dy) {
		X = V
		bE = U
		goto M
	}
	W = V
N:
	m.StepsLeft = b - 1
	Fn4634(m, l0, W)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W
	bE = dA
M:
	dB = 32
	*(*uint8)(unsafe.Add(a, uint32(X+bE+15))) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = X
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bF&64 != 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = dD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto b
	}
	if bF&128 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
b:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bH != 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	dG = Fn4173(m, dF, c+72, c+76, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = dI
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bI
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8428924, c+32)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bK&16 != 0 {
		goto R
	}
	if bK&512 != 0 {
		Z = 0
		goto e
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = dO + (dP-32)&-16
e:
	h = Z
S:
	if h == 0 {
		goto f
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dQ == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa == 0 {
		goto T
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bL + 3
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(dR) {
		bN = aa
		bO = ab
		bP = bL
		goto U
	}
	ac = ab
V:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ac)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = bM
	bO = ac
	bP = dT
U:
	bQ = bN + bP
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+18)) = uint8(dU)
	dV = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	*(*uint16)(unsafe.Add(a, uint32(bQ)+16)) = uint16(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = bO
	m.StepsLeft = b - 1
	Fn5071(m, l0, h)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
f:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if dY == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto W
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bR + 2
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(dZ) {
		bT = ae
		bU = ad
		bV = bR
		goto X
	}
	af = ae
Y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, af)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = af
	bU = bS
	bV = d1
X:
	d2 = 31520
	*(*uint16)(unsafe.Add(a, uint32(bU+bV)+16)) = uint16(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = bT
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(d4)))
	if bW != 0 {
		goto Z
	}
aa:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if ca != 0 {
		goto ab
	}
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == 0 {
		goto ad
	}
	co = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = co + 2
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(es) {
		cq = ao
		cr = co
		cs = ap
		goto ae
	}
	aq = ap
af:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	eu = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = cp
	cr = eu
	cs = aq
ae:
	ev = 32032
	*(*uint16)(unsafe.Add(a, uint32(cq+cr)+16)) = uint16(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = cs
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = au + 16
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572788, c - -64)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto ag
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aw + 9
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(cC) {
		ay = j
		az = i
		aA = aw
		goto ah
	}
	k = j
ai:
	m.StepsLeft = b - 1
	Fn4634(m, l0, k)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = k
	az = ax
	aA = cE
ah:
	aB = az + aA
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	*(*uint8)(unsafe.Add(a, uint32(aB)+24)) = uint8(cF)
	eF = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = eF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = ay
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = cH
	goto n
ag:
	k = 9
	goto ai
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto aj
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aC + 6
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(cI) {
		aE = o
		aF = n
		aG = aC
		goto ak
	}
	p = o
al:
	m.StepsLeft = b - 1
	Fn4634(m, l0, p)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = p
	aF = aD
	aG = cK
ak:
	aH = aF + aG
	cL = int32(*(*uint16)(unsafe.Add(a, _consts[107])))
	*(*uint16)(unsafe.Add(a, uint32(aH)+20)) = uint16(cL)
	cM = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = aE
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = cO
	goto p
aj:
	p = 6
	goto al
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = z
	goto t
r:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aV + 10
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(cX) {
		aX = x
		aY = w
		aZ = aV
		goto an
	}
	y = x
ao:
	m.StepsLeft = b - 1
	Fn4634(m, l0, y)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = y
	aY = aW
	aZ = cZ
an:
	a0 = aY + aZ
	c0 = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(a0)+24)) = uint16(c0)
	eG = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = eG
	z = aX
	goto c
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto ap
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = aQ + 8
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(cU) {
		aS = u
		aT = t
		aU = aQ
		goto aq
	}
	v = u
ar:
	m.StepsLeft = b - 1
	Fn4634(m, l0, v)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = v
	aT = aR
	aU = cW
aq:
	*(*int64)(unsafe.Add(a, uint32(aT+aU)+16)) = 2334399943808742000
	z = aS
	goto c
q:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto as
	}
	s = aJ
at:
	m.StepsLeft = b - 1
	Fn4634(m, l0, s)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = s
	aN = aL
	aO = cR
au:
	aP = aN + aO
	cS = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(aP)+19)) = cS
	cT = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cT
	z = aM
	goto c
as:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aK + 7
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(cP) {
		aM = r
		aN = q
		aO = aK
		goto au
	}
	s = r
	goto at
ap:
	v = 8
	goto ar
am:
	y = 10
	goto ao
u:
	if a1 != 4096 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = a2 + 13
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(c3) {
		a4 = A
		a5 = B
		a6 = a2
		goto aw
	}
	C = B
ax:
	m.StepsLeft = b - 1
	Fn4634(m, l0, C)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = a3
	a5 = C
	a6 = c5
aw:
	a7 = a4 + a6
	eH = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(a7)+21)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = eI
	be = a5
	goto y
av:
	C = 13
	goto ax
v:
	F = 15
	goto x
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto ay
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bg + 7
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(da) {
		bi = H
		bj = G
		bk = bg
		goto az
	}
	I = H
aA:
	m.StepsLeft = b - 1
	Fn4634(m, l0, I)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = I
	bj = bh
	bk = dc
az:
	bl = bj + bk
	dd = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(bl)+19)) = dd
	de = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = bi
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = dg
	goto B
ay:
	I = 7
	goto aA
C:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bm + 9
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(dh) {
		bo = L
		bp = K
		bq = bm
		goto aC
	}
	N = L
aD:
	m.StepsLeft = b - 1
	Fn4634(m, l0, N)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = N
	bp = bn
	bq = dj
aC:
	br = bp + bq
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(br)+24)) = uint8(dk)
	eL = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = eL
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bo
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = dm
	goto D
aB:
	N = 9
	goto aD
E:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto aE
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = bt + 8
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(dn) {
		bv = P
		bw = O
		bx = bt
		goto aF
	}
	Q = P
aG:
	m.StepsLeft = b - 1
	Fn4634(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = Q
	bw = bu
	bx = dp
aF:
	*(*int64)(unsafe.Add(a, uint32(bw+bx)+16)) = 2336349463791167862
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = bv
	goto F
aE:
	Q = 8
	goto aG
G:
	by = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = by + g
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(dt) {
		bA = S
		bB = R
		bC = by
		goto I
	}
	T = S
	goto H
J:
	bD = 16
	base.MemoryCopy(m, bB+bC+bD, d+bD, g)
	goto K
L:
	W = 1
	goto N
O:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
P:
	bI = bH
	goto Q
R:
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = dK + dL<<4
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if dM != 12 {
		Z = Y
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = dN
	goto S
T:
	ac = 3
	goto V
W:
	af = 2
	goto Y
Z:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	if d5&32 != 0 {
		goto aH
	}
	if e == 0 {
		goto aI
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = b3 + 5
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(ea) {
		b5 = ai
		b6 = e
		b7 = b3
		goto aJ
	}
	aj = ai
aK:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ec = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = aj
	b6 = b4
	b7 = ec
aJ:
	b8 = b6 + b7
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(b8)+20)) = uint8(ed)
	ee = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = ee
	b9 = b5
aL:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = b9
	goto aa
aH:
	if e == 0 {
		goto aM
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = bX + 11
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(d6) {
		bZ = ag
		b0 = e
		b1 = bX
		goto aN
	}
	ah = ag
aO:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = ah
	b0 = bY
	b1 = d8
aN:
	b2 = b0 + b1
	d9 = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b2)+23)) = d9
	eN = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = eN
	b9 = bZ
	goto aL
aM:
	ah = 11
	goto aO
aI:
	aj = 5
	goto aK
ab:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+4)))
	if eh&32 != 0 {
		goto aP
	}
	if f == 0 {
		goto aQ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = ch + 5
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(em) {
		cj = f
		ck = ch
		cl = am
		goto aR
	}
	an = am
aS:
	m.StepsLeft = b - 1
	Fn4634(m, l0, an)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	eo = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = ci
	ck = eo
	cl = an
aR:
	cm = cj + ck
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	*(*uint8)(unsafe.Add(a, uint32(cm)+20)) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = eq
	cn = cl
aT:
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = cn
	goto ac
aP:
	if f == 0 {
		goto aU
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = cb + 11
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(ei) {
		cd = f
		ce = cb
		cf = ak
		goto aV
	}
	al = ak
aW:
	m.StepsLeft = b - 1
	Fn4634(m, l0, al)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	ek = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = cc
	ce = ek
	cf = al
aV:
	cg = cd + ce
	el = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(cg)+23)) = el
	eO = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = eO
	cn = cf
	goto aT
aU:
	al = 11
	goto aW
aQ:
	an = 5
	goto aS
ad:
	aq = 2
	goto af
h:
	at = 3
	goto j
}
func Fn5879(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, ax, ay, az, aA, aB, c, k, aC, aD, l, aE, aF, n, aG int32
	var aH, o, aI, aJ, p, aK, aL, q, aM, aN, r, aO, aP, s, aQ, aR int32
	var t, aS, aT, u, aU, aV, v, aW, aX, w, aY, aZ, x, a0, a1, y int32
	var a2, a3, z, a4, a5, A, a6, a7, B, a8, a9, C, ba, bb, D, bc int32
	var bd, E, be, bf, F, bg, bh, G, bi, bj, H, bk, bl, I, bm, bn int32
	var J, bo, bp, K, bq, br, L, bs, bt, N, bu, bv, O, bw, bx, P int32
	var by, bz, Q, bA, bB, R, bC, bD, S, bE, bF, T, bG, bH, U, bI int32
	var bJ, V, bK, bL, W, bM, bN, X, bO, bP, Y, bQ, bR, Z, bS, bT int32
	var aa, bU, bV, ab, bW, bX, ac, bY, bZ, ad, b0, b1, ae, b2, b3, af int32
	var b4, b5, ag, b6, b7, ah, b8, b9, ai, ca, cb, aj, cc, cd, ak, ce int32
	var cf, al, cg, ch, am, ci, cj, an, ck, cl, ao, cm, cn, co, ap, cp int32
	var cq, g, i, cr, cs, aq, ct, cu, ar, as, cv, cw, cx, cy, cz, d int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, at int32
	var en, eo, h, j, ep, eq, au, er, es, av, aw, et, eu, ev int32
	f = m.G0
	e = f + -64
	m.G0 = e
	m.StepsLeft = a - 1
	Fn566(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+36)) = 8507718
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = 8401114
	m.StepsLeft = a - 1
	Fn569(m, 2, f+-32)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = 775
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = az
	aB = *(*int32)(unsafe.Add(b, _consts[127]))
	c = f + -16
	k = 1
	m.StepsLeft = a - 1
	Fn5330(m, aB, c, 0, k, k)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[128]))
	l = 1
	m.StepsLeft = a - 1
	Fn5330(m, aD, c, 0, l, l)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, _consts[129]))
	n = 1
	m.StepsLeft = a - 1
	Fn5330(m, aF, c, 0, n, n)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, _consts[130]))
	o = 1
	m.StepsLeft = a - 1
	Fn5330(m, aH, c, 0, o, o)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[131]))
	p = 1
	m.StepsLeft = a - 1
	Fn5330(m, aJ, c, 0, p, p)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, _consts[132]))
	q = 1
	m.StepsLeft = a - 1
	Fn5330(m, aL, c, 0, q, q)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, _consts[133]))
	r = 1
	m.StepsLeft = a - 1
	Fn5330(m, aN, c, 0, r, r)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, _consts[134]))
	s = 1
	m.StepsLeft = a - 1
	Fn5330(m, aP, c, 0, s, s)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, _consts[135]))
	t = 1
	m.StepsLeft = a - 1
	Fn5330(m, aR, c, 0, t, t)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, _consts[136]))
	u = 1
	m.StepsLeft = a - 1
	Fn5330(m, aT, c, 0, u, u)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, _consts[137]))
	v = 1
	m.StepsLeft = a - 1
	Fn5330(m, aV, c, 0, v, v)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, _consts[138]))
	w = 1
	m.StepsLeft = a - 1
	Fn5330(m, aX, c, 0, w, w)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[139]))
	x = 1
	m.StepsLeft = a - 1
	Fn5330(m, aZ, c, 0, x, x)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[140]))
	y = 1
	m.StepsLeft = a - 1
	Fn5330(m, a1, c, 0, y, y)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[141]))
	z = 1
	m.StepsLeft = a - 1
	Fn5330(m, a3, c, 0, z, z)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[142]))
	A = 1
	m.StepsLeft = a - 1
	Fn5330(m, a5, c, 0, A, A)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[143]))
	B = 1
	m.StepsLeft = a - 1
	Fn5330(m, a7, c, 0, B, B)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[144]))
	C = 1
	m.StepsLeft = a - 1
	Fn5330(m, a9, c, 0, C, C)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(b, _consts[145]))
	D = 1
	m.StepsLeft = a - 1
	Fn5330(m, bb, c, 0, D, D)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[146]))
	E = 1
	m.StepsLeft = a - 1
	Fn5330(m, bd, c, 0, E, E)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[147]))
	F = 1
	m.StepsLeft = a - 1
	Fn5330(m, bf, c, 0, F, F)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(b, _consts[148]))
	G = 1
	m.StepsLeft = a - 1
	Fn5330(m, bh, c, 0, G, G)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, _consts[149]))
	H = 1
	m.StepsLeft = a - 1
	Fn5330(m, bj, c, 0, H, H)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(b, _consts[150]))
	I = 1
	m.StepsLeft = a - 1
	Fn5330(m, bl, c, 0, I, I)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, _consts[151]))
	J = 1
	m.StepsLeft = a - 1
	Fn5330(m, bn, c, 0, J, J)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, _consts[152]))
	K = 1
	m.StepsLeft = a - 1
	Fn5330(m, bp, c, 0, K, K)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(b, _consts[153]))
	L = 1
	m.StepsLeft = a - 1
	Fn5330(m, br, c, 0, L, L)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(b, _consts[154]))
	N = 1
	m.StepsLeft = a - 1
	Fn5330(m, bt, c, 0, N, N)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, _consts[155]))
	O = 1
	m.StepsLeft = a - 1
	Fn5330(m, bv, c, 0, O, O)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, _consts[156]))
	P = 1
	m.StepsLeft = a - 1
	Fn5330(m, bx, c, 0, P, P)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(b, _consts[157]))
	Q = 1
	m.StepsLeft = a - 1
	Fn5330(m, bz, c, 0, Q, Q)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(b, _consts[158]))
	R = 1
	m.StepsLeft = a - 1
	Fn5330(m, bB, c, 0, R, R)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(b, _consts[159]))
	S = 1
	m.StepsLeft = a - 1
	Fn5330(m, bD, c, 0, S, S)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(b, _consts[160]))
	T = 1
	m.StepsLeft = a - 1
	Fn5330(m, bF, c, 0, T, T)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, _consts[161]))
	U = 1
	m.StepsLeft = a - 1
	Fn5330(m, bH, c, 0, U, U)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(b, _consts[162]))
	V = 1
	m.StepsLeft = a - 1
	Fn5330(m, bJ, c, 0, V, V)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, _consts[163]))
	W = 1
	m.StepsLeft = a - 1
	Fn5330(m, bL, c, 0, W, W)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(b, _consts[164]))
	X = 1
	m.StepsLeft = a - 1
	Fn5330(m, bN, c, 0, X, X)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, _consts[165]))
	Y = 1
	m.StepsLeft = a - 1
	Fn5330(m, bP, c, 0, Y, Y)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(b, _consts[166]))
	Z = 1
	m.StepsLeft = a - 1
	Fn5330(m, bR, c, 0, Z, Z)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(b, _consts[167]))
	aa = 1
	m.StepsLeft = a - 1
	Fn5330(m, bT, c, 0, aa, aa)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(b, _consts[168]))
	ab = 1
	m.StepsLeft = a - 1
	Fn5330(m, bV, c, 0, ab, ab)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, _consts[169]))
	ac = 1
	m.StepsLeft = a - 1
	Fn5330(m, bX, c, 0, ac, ac)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[170]))
	ad = 1
	m.StepsLeft = a - 1
	Fn5330(m, bZ, c, 0, ad, ad)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, _consts[171]))
	ae = 1
	m.StepsLeft = a - 1
	Fn5330(m, b1, c, 0, ae, ae)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[172]))
	af = 1
	m.StepsLeft = a - 1
	Fn5330(m, b3, c, 0, af, af)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[173]))
	ag = 1
	m.StepsLeft = a - 1
	Fn5330(m, b5, c, 0, ag, ag)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(b, _consts[174]))
	ah = 1
	m.StepsLeft = a - 1
	Fn5330(m, b7, c, 0, ah, ah)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(b, _consts[175]))
	ai = 1
	m.StepsLeft = a - 1
	Fn5330(m, b9, c, 0, ai, ai)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(b, _consts[176]))
	aj = 1
	m.StepsLeft = a - 1
	Fn5330(m, cb, c, 0, aj, aj)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(b, _consts[177]))
	ak = 1
	m.StepsLeft = a - 1
	Fn5330(m, cd, c, 0, ak, ak)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(b, _consts[178]))
	al = 1
	m.StepsLeft = a - 1
	Fn5330(m, cf, c, 0, al, al)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(b, _consts[179]))
	am = 1
	m.StepsLeft = a - 1
	Fn5330(m, ch, c, 0, am, am)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(b, _consts[180]))
	an = 1
	m.StepsLeft = a - 1
	Fn5330(m, cj, c, 0, an, an)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(b, _consts[181]))
	ao = 1
	m.StepsLeft = a - 1
	Fn5330(m, cl, c, 0, ao, ao)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cn = Fn4619(m, 8581403)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+44)) = cn
	ap = *(*int32)(unsafe.Add(b, uint32(e)+48))
	cp = *(*int32)(unsafe.Add(b, uint32(ap)+20))
	cq = *(*int32)(unsafe.Add(b, uint32(ap)+16))
	g = cq
	i = cp * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(b, uint32(e)+48))
	m.StepsLeft = a - 1
	Fn4478(m, ct)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 8425188
	ar = *(*int32)(unsafe.Add(b, uint32(e)+44))
	as = 2
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = ar + as
	m.StepsLeft = a - 1
	Fn569(m, as, f+-48)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, ar)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cx = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = 775
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = cx
	cz = *(*int32)(unsafe.Add(b, _consts[127]))
	d = f + -16
	m.StepsLeft = a - 1
	Fn5330(m, cz, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	Fn5330(m, cB, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(b, _consts[129]))
	m.StepsLeft = a - 1
	Fn5330(m, cD, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	Fn5330(m, cF, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a - 1
	Fn5330(m, cH, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(b, _consts[132]))
	m.StepsLeft = a - 1
	Fn5330(m, cJ, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	Fn5330(m, cL, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a - 1
	Fn5330(m, cN, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(b, _consts[135]))
	m.StepsLeft = a - 1
	Fn5330(m, cP, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	Fn5330(m, cR, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	Fn5330(m, cT, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(b, _consts[138]))
	m.StepsLeft = a - 1
	Fn5330(m, cV, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(b, _consts[139]))
	m.StepsLeft = a - 1
	Fn5330(m, cX, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, _consts[140]))
	m.StepsLeft = a - 1
	Fn5330(m, cZ, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	Fn5330(m, c1, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(b, _consts[142]))
	m.StepsLeft = a - 1
	Fn5330(m, c3, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	Fn5330(m, c5, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(b, _consts[144]))
	m.StepsLeft = a - 1
	Fn5330(m, c7, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(b, _consts[145]))
	m.StepsLeft = a - 1
	Fn5330(m, c9, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	Fn5330(m, db, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(b, _consts[147]))
	m.StepsLeft = a - 1
	Fn5330(m, dd, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a - 1
	Fn5330(m, df, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	Fn5330(m, dh, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(b, _consts[150]))
	m.StepsLeft = a - 1
	Fn5330(m, dj, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a - 1
	Fn5330(m, dl, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(b, _consts[152]))
	m.StepsLeft = a - 1
	Fn5330(m, dn, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(b, _consts[153]))
	m.StepsLeft = a - 1
	Fn5330(m, dp, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = a - 1
	Fn5330(m, dr, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	Fn5330(m, dt, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	Fn5330(m, dv, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	Fn5330(m, dx, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a - 1
	Fn5330(m, dz, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(b, _consts[159]))
	m.StepsLeft = a - 1
	Fn5330(m, dB, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	Fn5330(m, dD, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	Fn5330(m, dF, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn5330(m, dH, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	Fn5330(m, dJ, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	Fn5330(m, dL, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	Fn5330(m, dN, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	Fn5330(m, dP, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(b, _consts[167]))
	m.StepsLeft = a - 1
	Fn5330(m, dR, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(b, _consts[168]))
	m.StepsLeft = a - 1
	Fn5330(m, dT, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(b, _consts[169]))
	m.StepsLeft = a - 1
	Fn5330(m, dV, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	Fn5330(m, dX, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(b, _consts[171]))
	m.StepsLeft = a - 1
	Fn5330(m, dZ, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(b, _consts[172]))
	m.StepsLeft = a - 1
	Fn5330(m, d1, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(b, _consts[173]))
	m.StepsLeft = a - 1
	Fn5330(m, d3, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(b, _consts[174]))
	m.StepsLeft = a - 1
	Fn5330(m, d5, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(b, _consts[175]))
	m.StepsLeft = a - 1
	Fn5330(m, d7, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(b, _consts[176]))
	m.StepsLeft = a - 1
	Fn5330(m, d9, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(b, _consts[177]))
	m.StepsLeft = a - 1
	Fn5330(m, eb, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(b, _consts[178]))
	m.StepsLeft = a - 1
	Fn5330(m, ed, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(b, _consts[179]))
	m.StepsLeft = a - 1
	Fn5330(m, ef, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(b, _consts[180]))
	m.StepsLeft = a - 1
	Fn5330(m, eh, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(b, _consts[181]))
	m.StepsLeft = a - 1
	Fn5330(m, ej, d, 0, -1, 1)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	el = Fn4619(m, 8581403)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+44)) = el
	at = *(*int32)(unsafe.Add(b, uint32(e)+48))
	en = *(*int32)(unsafe.Add(b, uint32(at)+20))
	eo = *(*int32)(unsafe.Add(b, uint32(at)+16))
	h = eo
	j = en * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto f
	}
	er = *(*int32)(unsafe.Add(b, uint32(e)+48))
	m.StepsLeft = a - 1
	Fn4478(m, er)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 8422979
	av = *(*int32)(unsafe.Add(b, uint32(e)+44))
	aw = 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = av + aw
	m.StepsLeft = a - 1
	Fn569(m, aw, e)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, av)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn568(m)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev == 0 {
		m.G0 = e - -64
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(g+8))))
	if cr != 0 {
		goto g
	}
h:
	aq = 24
	g = g + aq
	i = i - aq
	goto c
g:
	m.StepsLeft = a - 1
	Fn5880(m, g, f+-20)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto h
f:
	ep = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if ep != 0 {
		goto i
	}
b:
	au = 24
	h = h + au
	j = j - au
	goto e
i:
	m.StepsLeft = a - 1
	Fn5880(m, h, f+-20)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto b
	goto b
}
