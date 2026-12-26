package p14

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p8"
	"unsafe"
)

func Fn75(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, ba, c, F, bb, ac, bc, ad, G, ae, bd, l, be, af, bf int32
	var d, ag, ah, bg, r, bh, bi, H, bj, bk, I, n, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, s, ai, aj, bu, ak, J, bv, bw, bx, by, al int32
	var t, bz, bA, K, o, u, bB, am, an, L, N, ao, ap, bC, bD, aq int32
	var v, ar, w, as, O, bE, P, bF, bG, bH, bI, bJ, bK, Q, bL, bM int32
	var at, bN, bO, i, bP, au, bQ, bR, bS, bT, j, bU, av, bV, bW, bX int32
	var aw, bY, bZ, b0, b1, b2, b3, ax, R, S, ay, az, b4, b5, aA, b6 int32
	var aB, b7, b8, x, aC, aD, b9, aE, T, ca, cb, cc, cd, aF, y, ce int32
	var cf, cg, ch, p, ci, aG, aH, cj, aI, ck, aJ, aK, cl, f, cm, cn int32
	var aL, co, aM, cp, cq, aN, cr, aO, cs, q, U, ct, z, aP, V, aQ int32
	var cu, A, aR, aS, cv, aT, aU, B, aV, W, cw, cx, cy, k, aW, cz int32
	var C, cA, cB, X, cC, cD, Y, Z, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, D, aa, cN, cO, cP, cQ, h, cR, aX, cS, aY, cT, aZ, cU, a0 int32
	var a1, cV, cW, cX, a2, cY, cZ, ab, c0, a3, a4, c1, a5, c2, a6, a7 int32
	var c3, a8, c4, c5, E int32
	var a9 int64
	g = m.G0
	e = g + -64
	m.G0 = e
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l0
	F = ba
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= F {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	af = Fn4488(m, 11253036, be)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	d = bf
A:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F&1073741824 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag & 2147483647
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == 0 {
		goto m
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cm&64 != 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cn + 1
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aL == 0 {
		goto C
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	if co&2 == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if aM == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aM)))
	aN = cq
D:
	cr = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.StepsLeft = b - 1
	aO = Fn4609(m, aL<<4)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	q = 0
	U = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ct <= U {
		k = aO
		goto o
	}
	z = c + q
	aP = z + 32
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = z + 36
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	A = q + aO
	aR = z + 40
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(A+4))) = cu
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	if aS&65280 != 0 {
		goto F
	}
G:
	aT = z + 44
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = aU
	if aU&4 != 0 {
		goto H
	}
I:
	q = q + 16
	U = U + 1
	goto E
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return E
y:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ac = Fn4488(m, 11253036, bb)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bc
K:
	G = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if 1073741823 < uint32(ae) {
		c = G
		F = ae
		goto x
	}
	E = G
	goto b
J:
	ad = 0
	goto K
z:
	d = 0
	goto A
p:
	a8 = 0
	m.StepsLeft = b - 1
	Fn4551(m, a8, 8453239, a8)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	E = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag & 1073741823
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+6)))
	if bg&4 == 0 {
		I = ah
		goto q
	}
	m.StepsLeft = b - 1
	r = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, r, bi, int32(152))
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if bj&64 != 0 {
		I = r
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bk + 1
	I = r
q:
	n = 0
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn4111(m, I, bl, bm, g+-16, 1, g+-32, n)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	if bo != 0 {
		goto L
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if bq != 8 {
		goto M
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+48))
	o = *(*int32)(unsafe.Add(a, uint32(K)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != u {
		goto N
	}
	Q = K
O:
	if c != Q {
		goto P
	}
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM | -1073741824
	at = 0
	m.StepsLeft = b - 1
	Fn4551(m, at, 8408563, at)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, g+-16)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	p = n
c:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = ci - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH == 26 {
		goto R
	}
	aJ = c
	aK = aH
S:
	if aK&-1008 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4321(m, aJ)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
r:
	E = p
	goto b
a:
	m.StepsLeft = b
	return 0
L:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bp | -1073741824
	p = n
	goto c
M:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br | -1073741824
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	s = g + -16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ai == 10 {
		goto T
	}
	ak = s
	J = ai
U:
	switch J {
	case 0:
		al = 8464064
		goto s
	default:
	case 2:
		goto V
	case 3:
		goto W
	case 8:
		goto X
	}
	m.StepsLeft = b - 1
	by = Fn2802(m, J)
	a = m.M
	b = m.StepsLeft
	t = by
f:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bt + 16
	m.StepsLeft = b - 1
	Fn4553(m, 8506288, g+-48)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, s)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	p = n
	goto c
T:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	ak = aj + 8
	J = bu
	goto U
s:
	t = al
	goto f
W:
	al = 8477836
	goto s
V:
	t = 8481809
	goto f
X:
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	t = bx + 16
	goto f
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8 | -1073741824
	x = g + -16
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aC == 10 {
		goto Y
	}
	aE = x
	T = aC
Z:
	switch T {
	case 0:
		aF = 8464064
		goto t
	default:
	case 2:
		goto aa
	case 3:
		goto ab
	case 8:
		goto ac
	}
	m.StepsLeft = b - 1
	cd = Fn2802(m, T)
	a = m.M
	b = m.StepsLeft
	y = cd
g:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cf + 16
	m.StepsLeft = b - 1
	Fn4553(m, 8556535, e)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, x)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	p = n
	goto c
N:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bB&1 != 0 {
		goto ad
	}
	aq = u
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(v == o)
	if v == o {
		w = ar
		goto h
	}
	if v != 0 {
		aq = v
		goto ae
	}
	w = ar
h:
	as = w
af:
	if as == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+108))
	P = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if bE != bF {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)+188))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+188))
	if bG != bH {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)+192))
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+192))
	if bI != bJ {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Q = bK
	goto O
ad:
	am = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if am == 0 {
		goto ag
	}
	an = am + 1
	L = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = an - 1
	ao = 0
	ap = base.B2i32(N != ao)
	if N == ao {
		w = ap
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)+284))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+L)))
	if bD != o {
		an = N
		L = L + 4
		goto ah
	}
	w = ap
	goto h
ag:
	as = 0
	goto af
ai:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	au = bP - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au == 0 {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bR&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4321(m, i)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn2833(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	av = bU - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av == 0 {
		goto ak
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bW&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4321(m, j)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
j:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(d))) = a9
	m.StepsLeft = b - 1
	Fn4337(m, d+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	b1 = b0 | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2 | 1073741824
	m.StepsLeft = b - 1
	Fn2625(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	R = ax
	S = aw
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+48))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if b4 <= R {
		p = ay
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(az)+180))
	aA = *(*int32)(unsafe.Add(a, uint32(b5+S)))
	if aA != 0 {
		goto am
	}
an:
	R = R + 1
	S = S + 4
	goto al
P:
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(bL) < 1073741824 {
		goto ai
	}
	goto Q
aj:
	m.StepsLeft = b - 1
	Fn2636(m, i)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto i
ak:
	m.StepsLeft = b - 1
	Fn2636(m, j)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto j
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = c + 32 + (b6-32)&-16
	m.StepsLeft = b - 1
	Fn2626(m, c, aB)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 21474836480
	goto an
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	aE = aD + 8
	T = b9
	goto Z
t:
	y = aF
	goto g
ab:
	aF = 8477836
	goto t
aa:
	y = 8481809
	goto g
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(aE)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	y = cc + 16
	goto g
R:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if cj&2 == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = aI
	aK = ck
	goto S
o:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+6)))
	if cz&4 == 0 {
		Y = aW
		goto u
	}
	m.StepsLeft = b - 1
	C = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, C, cB, int32(152))
	X = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if cC&64 != 0 {
		Y = C
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cD + 1
	Y = C
u:
	Z = 0
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn4111(m, Y, cE, cF, g+-16, 1, g+-32, Z)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	if cH != 0 {
		goto ao
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if cJ != 1 {
		goto ap
	}
	if k == 0 {
		goto v
	}
	D = k
	aa = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if cO <= aa {
		goto ar
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	if cQ == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = cR - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX == 0 {
		goto as
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aY == 26 {
		goto at
	}
	a0 = h
	a1 = aY
au:
	if a1&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, a0)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
e:
	D = D + 16
	aa = aa + 1
	goto aq
C:
	k = 0
	goto o
n:
	aN = l + 28
	goto D
F:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cv + 1
	goto G
H:
	B = q + cr
	aV = *(*int32)(unsafe.Add(a, uint32(B+8)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	cw = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cw
	*(*int32)(unsafe.Add(a, uint32(aP))) = W
	*(*int32)(unsafe.Add(a, uint32(aR))) = aV
	if aV&65280 != 0 {
		goto av
	}
aw:
	cy = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cy
	goto I
av:
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cx + 1
	goto aw
k:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a4 == 26 {
		goto ax
	}
	a6 = c
	a7 = a4
ay:
	if a7&-1008 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4321(m, a6)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
w:
	E = ab
	goto b
ao:
	m.StepsLeft = b - 1
	Fn76(m, c, k, f)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ab = Z
	goto k
ap:
	m.StepsLeft = b - 1
	Fn76(m, c, k, f)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, g+-16)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4553(m, 8478529, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ab = Z
	goto k
v:
	if f == 0 {
		goto l
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cW&64 != 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = cX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn71(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ab = c
	goto k
ar:
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto v
as:
	m.StepsLeft = b - 1
	Fn4336(m, h)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto e
at:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if cT&2 == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = aZ
	a1 = cU
	goto au
ax:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if c1&2 == 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = a5
	a7 = c2
	goto ay
}
func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aY, i, c, o, p, aZ, e, Z, a0, aa, a1, a2, ab, ac, ad int32
	var q, a3, v, E, a4, F, l, G, a5, a6, a7, a8, a9, w, ba, bb int32
	var bc, bd, ae, be, bf, bg, H, bh, bi, r, bj, x, y, bk, I, f int32
	var bl, bm, af, bn, bo, bp, bq, br, ag, bs, bt, bu, J, K, L, ah int32
	var ai, aj, N, ak, O, bv, bw, bx, al, by, bz, am, bA, s, h, bB int32
	var bC, an, j, ao, ap, bD, P, aq, t, ar, bE, bF, as, at, au, bG int32
	var av, aw, ax, Q, bH, ay, bI, az, R, bJ, aA, aB, aC, aD, u, bK int32
	var bL, S, z, aE, aF, aG, k, aH, aI, bM, T, U, V, aJ, aK, aL int32
	var W, aM, X, aN, Y, bN, aO, g, A, B, bO, C, aP, aQ, bP, bQ int32
	var aR, aS, bR, aT, bS, bT, n, bU, d int32
	var aU, aV, bV, aW, aX, bW, bX, bY int64
	_ = bj
	D = 0
	aY = m.G0
	i = aY - 160
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = D
	base.MemoryFill(m, i+8, D, int32(144))
	c = l2
	o = l6
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(l1) {
		goto x
	}
	p = c
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(l1) {
		goto z
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p-1))))
	if aZ == 47 {
		e = p
		goto h
	}
	p = p - 1
	goto y
a:
	m.G0 = i + 160
	m.StepsLeft = b
	return d
i:
	d = l1
	goto a
e:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(H)
	if base.B2i32(l1 == H)|base.B2i32(l5 == H) != 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	if bh == 0 {
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	if aU == 0 {
		goto A
	}
	aX = aU
B:
	x = l0
	y = -2128831035
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(l0+c) {
		goto D
	}
	I = y&1023<<2 + 11159660
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if f == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	if bl == 0 {
		goto m
	}
	bW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if aX <= bW {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	af = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bn == bo {
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, _consts[4]))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	ag = bq - (af + br) - 34
F:
	*(*int32)(unsafe.Add(a, _consts[4])) = ag
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	ad = 1
	m.StepsLeft = b - 1
	q = Fn184(m, l0, l1, e-ad, l3, l4, l5, ad, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if base.B2i32(uint32(q) <= uint32(l1))|base.B2i32(q == -1) == 0 {
		goto H
	}
	if l1|q != 0 {
		d = q
		goto a
	}
	bf = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bf)
	bg = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bg)
	d = 2
	goto a
x:
	if l7 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto i
I:
	if c == e {
		goto n
	}
	Z = e + 1
	if c == Z {
		goto J
	}
	aa = Z
K:
	if e+2 != c {
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if a1 != 46 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aa))))
	if a2 != 46 {
		goto e
	}
	if l7 != 0 {
		goto L
	}
M:
	ab = l1 + 1
	if uint32(ab) < uint32(e) {
		goto G
	}
	if l1 != 0 {
		goto N
	}
	ac = c
O:
	d = ac
	goto a
h:
	goto I
z:
	e = l1
	goto h
n:
	c = e - base.B2i32(e != 0)
	o = 1
	goto w
J:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if a0 == 46 {
		goto n
	}
	aa = c
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto M
N:
	ac = l1
	goto O
b:
	m.StepsLeft = b
	return 0
H:
	v = q - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(l1) {
		F = ab
		l = l1
		goto Q
	}
	E = v - 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v))))
	if a4 != 47 {
		v = E
		goto P
	}
	F = E + 2
	l = E + 1
Q:
	if l1 != 0 {
		d = l
		goto a
	}
	if l == 0 {
		goto R
	}
	w = l0 + F
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba != 46 {
		d = l
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if bb != 46 {
		d = l
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if bc != 47 {
		d = l
		goto a
	}
	bd = 11822
	*(*uint16)(unsafe.Add(a, uint32(w+3))) = uint16(bd)
	ae = F + 5
	be = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+ae))) = uint8(be)
	d = ae
	goto a
R:
	G = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a5 != 46 {
		d = G
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a6 != 46 {
		d = G
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if a7 != 47 {
		d = G
		goto a
	}
	a8 = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(a8)
	a9 = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(a9)
	d = 5
	goto a
f:
	h = c + 1
	if 32769 <= uint32(h) {
		goto S
	}
	an = i - (c+16)&-16
	m.G0 = an
	j = an
T:
	ao = 0
	ap = base.B2i32(h == ao)
	if ap == ao {
		goto U
	}
V:
	if s == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+32))
	P = bD & 61440
	if P == 40960 {
		goto W
	}
	aA = base.B2i32(P == 16384)
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = aA
	if l7 != 0 {
		goto X
	}
Y:
	if o&base.B2i32(P != 16384) == 0 {
		goto o
	}
	aB = -1
	if 32769 <= uint32(h) {
		n = aB
		goto c
	}
	d = aB
	goto a
p:
	am = 1
	m.StepsLeft = b - 1
	bA = Fn6251(m, l0, i+8, am)
	a = m.M
	b = m.StepsLeft
	if 0 <= bA {
		s = am
		goto f
	}
	if l5 == 2 {
		d = -1
		goto a
	}
	s = 0
	goto f
j:
	if l5 == 0 {
		s = D
		goto f
	}
	goto p
A:
	bi = m.G0
	r = bi - 16
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	aV = 1000000000
	m.StepsLeft = b - 1
	bj = Fn5983(m, 0, aV, r+8)
	a = m.M
	b = m.StepsLeft
	bV = *(*int64)(unsafe.Add(a, uint32(r)+8))
	aW = base.I64_div_u_s(bV, aV)
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint32(l4))) = aW
	aX = aW
	goto B
D:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	x = x + 1
	y = bk ^ y*16777619
	goto C
Z:
	if f == 0 {
		goto p
	}
	if o&1 != 0 {
		goto aa
	}
ab:
	if l7 != 0 {
		goto ac
	}
ad:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	al = bx + 1
	if al != 0 {
		goto ae
	}
af:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	d = bz
	goto a
l:
	goto Z
m:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if y != bs {
		goto q
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if c != bt {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = 0
	if c == J {
		O = J
		goto r
	}
	K = l0
	L = bu
	ah = c
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ai == aj {
		goto ah
	}
	O = ai - aj
r:
	if O == 0 {
		goto l
	}
q:
	I = f + 12
	goto k
E:
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = bp - af - 33
	goto F
ah:
	N = 1
	ak = ah - N
	if ak != 0 {
		K = K + N
		L = L + N
		ah = ak
		goto ag
	}
	O = J
	goto r
aa:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bv&1 == 0 {
		d = -1
		goto a
	}
	goto ab
ac:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bw & 1
	goto ad
ae:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	base.MemoryCopy(m, l0, by, al)
	goto af
S:
	m.StepsLeft = b - 1
	bB = Fn4609(m, h)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	j = bB
	goto T
U:
	base.MemoryCopy(m, j, l0, h)
	goto V
c:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	d = n
	goto a
g:
	aH = 0
	if base.B2i32(l1 == aH)|base.B2i32(s == aH) != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if aI == 0 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if c != k {
		goto s
	}
	T = 0
	if c == T {
		X = T
		goto t
	}
	U = j
	V = l0
	aJ = c
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aK == aL {
		goto aj
	}
	X = aK - aL
t:
	if X != 0 {
		goto s
	}
	aN = 0
	Y = c + 33
ak:
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = Y + bN
	if aI < aO {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn6155(m, Y)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	A = j
	B = -2128831035
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) < uint32(j+c) {
		goto am
	}
	C = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if ap == 0 {
		goto an
	}
ao:
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(c)
	if aN == 0 {
		goto ap
	}
	aP = C + h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aP
	aQ = k + 1
	if aQ != 0 {
		goto aq
	}
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	aR = bP
	aS = bQ & -2
as:
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(k)
	*(*int32)(unsafe.Add(a, _consts[4])) = aO
	bR = aS | base.B2i32(0 < bM)
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(bR)
	bY = int64(*(*int32)(unsafe.Add(a, _consts[3])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bX + bY
	aT = aR & 1023 << 2
	bS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bS
d:
	if 32769 <= uint32(h) {
		goto at
	}
u:
	d = k
	goto a
o:
	if uint32(l1+1) < uint32(e) {
		goto au
	}
	z = l1
av:
	if uint32(c+z) < uint32(e+4095) {
		goto aw
	}
ax:
	aE = -1
	if 32769 <= uint32(h) {
		n = aE
		goto c
	}
	d = aE
	goto a
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq + 1
	if aq <= 31 {
		goto ay
	}
az:
	ar = -1
	if uint32(h) < 32769 {
		d = ar
		goto a
	}
	n = ar
	goto c
aA:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+t))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF == 47 {
		goto aB
	}
	av = e + t
	if 4095 <= uint32(av) {
		goto aC
	}
	ax = t + 1
	if ax != 0 {
		goto aD
	}
aE:
	Q = e - 1
	if Q != 0 {
		goto aF
	}
aG:
	bH = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+Q))) = uint8(bH)
	m.StepsLeft = b - 1
	ay = Fn184(m, l0, l1, av, l3, l4, l5, o&1, i+156)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if ay != -1 {
		R = ay
		goto v
	}
	az = -1
	if 32769 <= uint32(h) {
		n = az
		goto c
	}
	d = az
	goto a
ay:
	m.StepsLeft = b - 1
	t = Fn6002(m, j, l0, 4096)
	a = m.M
	b = m.StepsLeft
	if t != -1 {
		goto aA
	}
	goto az
v:
	if l7 == 0 {
		k = R
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bJ
	k = R
	goto g
aB:
	as = -1
	at = 1
	m.StepsLeft = b - 1
	au = Fn184(m, l0, at, t, l3, l4, l5, o&at, i+156)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if au != -1 {
		R = au
		goto v
	}
	if 32769 <= uint32(h) {
		n = as
		goto c
	}
	d = as
	goto a
aC:
	aw = -1
	if 32769 <= uint32(h) {
		n = aw
		goto c
	}
	d = aw
	goto a
aD:
	base.MemoryCopy(m, l0+e, l0, ax)
	goto aE
aF:
	base.MemoryCopy(m, l0, j, Q)
	goto aG
X:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aA
	goto Y
aw:
	aF = c - e
	aG = aF + 1
	if aG != 0 {
		goto aH
	}
aI:
	k = aF + z
	goto g
au:
	aC = 1
	if s != 0 {
		goto aJ
	}
	aD = l5
aK:
	m.StepsLeft = b - 1
	u = Fn184(m, l0, l1, e-aC, l3, l4, aD, 1, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if base.B2i32(uint32(u) <= uint32(l1))|base.B2i32(u == -1) == 0 {
		goto aL
	}
	S = u
aM:
	if S == -1 {
		goto ax
	}
	z = S
	goto av
aJ:
	aD = aC
	goto aK
aL:
	bL = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+u))) = uint8(bL)
	S = u + 1
	goto aM
aH:
	base.MemoryCopy(m, l0+z, e+j, aG)
	goto aI
s:
	aN = 1
	Y = c + k + 34
	goto ak
aj:
	W = 1
	aM = aJ - W
	if aM != 0 {
		U = U + W
		V = V + W
		aJ = aM
		goto ai
	}
	X = T
	goto t
am:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	A = A + 1
	B = bO ^ B*16777619
	goto al
an:
	base.MemoryCopy(m, C, j, h)
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	aR = B
	aS = 0
	goto as
aq:
	base.MemoryCopy(m, aP, l0, aQ)
	goto ar
at:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto u
	goto u
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bC, c, au, av, bD, e, aw, p, ax, q, bE, r, bF, ay, bG, az int32
	var aA, aB, bH, s, aC, t, bI, u, bJ, aD, bK, aE, aF, aG, aH, bL int32
	var bM, bN, v, aI, w, bO, x, bP, aJ, bQ, aK, aL, aM, bR, aN, y int32
	var aO, f, z, aP, aQ, bS, A, bT, bU, g, aR, B, aS, aT, bV, C int32
	var h, D, aU, E, bW, F, bX, aV, bY, aW, aX, aY, bZ, G, b0, H int32
	var b1, I, b2, b3, aZ, J, b4, b5, b6, b7, K, b8, L, b9, N, ca int32
	var cb, O, a0, cc, cd, P, ce, Q, cf, R, cg, ch, a1, S, ci, cj int32
	var a2, T, ck, cl, i, U, d, V, a3, cm, cn, co, j, a4, k, a5 int32
	var cp, W, a6, X, cq, Y, cr, a7, cs, a8, a9, ba, ct, cu, Z, cv int32
	var aa, cw, ab, cx, cy, ac, bb, cz, cA, cB, ad, bc, ae, cC, af, cD int32
	var bd, cE, be, bf, bg, bh, cF, cG, bi, l, ag, bj, bk, cH, ah, cI int32
	var cJ, n, bl, ai, bm, bn, cK, aj, o, ak, bo, al, cL, am, cM, bp int32
	var cN, bq, br, bs, cO, an, bt, ao, cP, ap, cQ, bu, cR, bv, bw, bx int32
	var by, cS, bz, cT, bA, aq, cU, ar, cV, as, cW, cX, at, bB, cY, cZ int32
	var c0, c1, c2, c3 int32
	var c4 float64
	bC = m.G0
	c = bC - 32
	m.G0 = c
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if au == 10 {
		goto c
	}
	e = l1
	aw = au
d:
	switch aw&255 - 2 {
	case 0:
		goto e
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
	case 6, 7, 8:
		goto k
	case 9:
		goto l
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ax + 4
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(bE) {
		az = p
		aA = ax
		aB = q
		goto n
	}
	r = q
o:
	m.StepsLeft = b - 1
	Fn4634(m, l0, r)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = ay
	aA = bG
	aB = r
n:
	*(*int32)(unsafe.Add(a, uint32(az+aA)+16)) = 1819047278
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aB
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	c4 = *(*float64)(unsafe.Add(a, uint32(e)))
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn4636(m, l0, c4, c2)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn329(m, l0, c0+8, l2, l3)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(cf) {
		a1 = P
		S = Q
		goto q
	}
	R = Q
r:
	m.StepsLeft = b - 1
	Fn4634(m, l0, R)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = ch
	S = R
q:
	ci = 91
	*(*uint8)(unsafe.Add(a, uint32(a1+S+15))) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = S
	a2 = c + 31
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = *(*int32)(unsafe.Add(a, uint32(T)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(T)+16))
	i = 0
	U = 1
	d = cl
	V = ck
	a3 = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = cU + 1
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(cV) {
		at = ar
		bB = aq
		goto v
	}
	as = ar
w:
	m.StepsLeft = b - 1
	Fn4634(m, l0, as)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = as
	bB = cX
v:
	cY = 93
	*(*uint8)(unsafe.Add(a, uint32(at+bB+15))) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = at
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b0 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(b1) {
		aZ = G
		J = H
		goto y
	}
	I = H
z:
	m.StepsLeft = b - 1
	Fn4634(m, l0, I)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = b3
	J = I
y:
	b4 = 39
	*(*uint8)(unsafe.Add(a, uint32(aZ+J+15))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = J
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn347(m, l0, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(b9) {
		O = L
		a0 = K
		goto B
	}
	N = L
C:
	m.StepsLeft = b - 1
	Fn4634(m, l0, N)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = N
	a0 = cb
B:
	cc = 39
	*(*uint8)(unsafe.Add(a, uint32(O+a0+15))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = O
	goto b
g:
	aN = c + 31
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y < 0 {
		goto D
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bU)
	g = y
	aR = aN
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aR - 1
	aS = 10
	aT = base.I32_div_u_s(g, aS)
	bV = g - aT*aS | 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bV)
	if 9 < uint32(g) {
		g = aT
		aR = B
		goto E
	}
	C = B
F:
	h = aN - C
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto G
	}
	F = h
H:
	m.StepsLeft = b - 1
	Fn4634(m, l0, F)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = F
	aX = aV
	aY = bY
I:
	if h != 0 {
		goto J
	}
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aW
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto L
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = aI + 4
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(bO) {
		aK = v
		aL = aI
		aM = w
		goto M
	}
	x = w
N:
	m.StepsLeft = b - 1
	Fn4634(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = bQ
	aM = x
M:
	*(*int32)(unsafe.Add(a, uint32(aK+aL)+16)) = 1702195828
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = aM
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto O
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = aC + 5
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(bI) {
		aE = s
		aF = aC
		aG = t
		goto P
	}
	u = t
Q:
	m.StepsLeft = b - 1
	Fn4634(m, l0, u)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = aD
	aF = bK
	aG = u
P:
	aH = aE + aF
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(aH)+20)) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = aG
	goto b
c:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	e = av + 8
	aw = bD
	goto d
m:
	r = 4
	goto o
a:
	m.StepsLeft = b
	return
O:
	u = 5
	goto Q
L:
	x = 4
	goto N
D:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aO)
	f = aO - y
	z = c + 30
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 10
	aQ = base.I32_div_u_s(f, aP)
	bS = f - aQ*aP | 48
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bS)
	A = z - 1
	if 9 < uint32(f) {
		f = aQ
		z = A
		goto R
	}
	bT = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bT)
	C = A
	goto F
G:
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = aU + h
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(bW) {
		aW = E
		aX = D
		aY = aU
		goto I
	}
	F = E
	goto H
J:
	base.MemoryCopy(m, aX+aY+16, C, h)
	goto K
x:
	I = 1
	goto z
A:
	N = 1
	goto C
p:
	R = 1
	goto r
t:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if cm&4 != 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = co
	a4 = i
	k = cn
	a5 = d + 24
T:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cp != 0 {
		goto U
	}
	bA = U
V:
	i = a4
	U = bA
	d = a5
	V = V - 1
	a3 = k
	goto s
S:
	j = i
	a4 = i + 1
	k = a3
	a5 = d + 16
	goto T
U:
	if U&1 == 0 {
		goto W
	}
X:
	if k != 0 {
		goto Y
	}
	if j < 0 {
		goto Z
	}
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(cJ)
	n = j
	bl = a2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = bl - 1
	bm = 10
	bn = base.I32_div_u_s(n, bm)
	cK = n - bn*bm | 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cK)
	if 9 < uint32(n) {
		n = bn
		bl = ai
		goto aa
	}
	aj = ai
ab:
	o = a2 - aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 0 {
		goto ac
	}
	am = o
ad:
	m.StepsLeft = b - 1
	Fn4634(m, l0, am)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = cN
	br = am
	bs = bp
ae:
	if o != 0 {
		goto af
	}
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = br
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an == 0 {
		goto ah
	}
	bt = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = bt + 4
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ao) < uint32(cP) {
		bv = ao
		bw = bt
		bx = an
		goto ai
	}
	ap = ao
aj:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = ap
	bw = cR
	bx = bu
ai:
	*(*int32)(unsafe.Add(a, uint32(bw+bx)+16)) = 540949792
	by = bv
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = by
	bz = 0
	m.StepsLeft = b - 1
	Fn345(m, l0, d, bz, l3)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bA = bz
	goto V
W:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = a6 + 2
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(cq) {
		a8 = X
		a9 = W
		ba = a6
		goto am
	}
	Y = X
an:
	m.StepsLeft = b - 1
	Fn4634(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = Y
	a9 = a7
	ba = cs
am:
	ct = 8236
	*(*uint16)(unsafe.Add(a, uint32(a9+ba)+16)) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = a8
	goto X
al:
	Y = 2
	goto an
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto ao
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = cv + 1
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(cw) {
		ac = aa
		bb = Z
		goto ap
	}
	ab = aa
aq:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = ab
	bb = cy
ap:
	cz = 39
	*(*uint8)(unsafe.Add(a, uint32(ac+bb+15))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = ac
	m.StepsLeft = b - 1
	Fn347(m, l0, k)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto ar
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bc + 5
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(cC) {
		be = ae
		bf = bc
		bg = ad
		goto as
	}
	af = ae
at:
	m.StepsLeft = b - 1
	Fn4634(m, l0, af)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = af
	bf = cE
	bg = bd
as:
	bh = bf + bg
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(bh)+20)) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = cG
	by = be
	goto ak
ao:
	ab = 1
	goto aq
ar:
	af = 5
	goto at
Z:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bi)
	l = bi - j
	ag = c + 30
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 10
	bk = base.I32_div_u_s(l, bj)
	cH = l - bk*bj | 48
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cH)
	ah = ag - 1
	if 9 < uint32(l) {
		l = bk
		ag = ah
		goto au
	}
	cI = 45
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cI)
	aj = ah
	goto ab
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bo + o
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(cL) {
		bq = bo
		br = al
		bs = ak
		goto ae
	}
	am = al
	goto ad
af:
	base.MemoryCopy(m, bq+bs+16, aj, o)
	goto ag
ah:
	ap = 4
	goto aj
u:
	as = 1
	goto w
}
func Fn376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, d, af, E, ag, ah, ai, l, aj, w, x, ak, al, F, k, n int32
	var G, f, b, H, h, am, y, an, I, j, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, s, o, p, J, K, L, ay, az, aA, N, i, aB int32
	var aC, aD, aE, aF, aG, aH, O, P, aI, aJ, aK, z, A, aL, aM, aN int32
	var aO, Q, R, S, T, B, C, aP, aQ, aR, aS, aT, aU, D, U, V int32
	var aV, t, W, aW, aX, aY, aZ, e, g, a0, a1, a2, a3, a4, X, u int32
	var Y, Z, aa, ab, ac, a5, a6, a7, a8, a9, q, r, ba, ad, bb, bc int32
	var bd, v int32
	_, _, _ = ag, a2, a6
	ae = m.G0
	d = ae - 16
	m.G0 = d
	if uint32(l2) <= 1 {
		goto o
	}
	m.StepsLeft = c - 1
	l = Fn4609(m, l2&-8+24)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	w = l + 16
	if l2 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	x = l2 + w
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	F = l2
	k = w
	n = al
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G - 10 {
	case 0:
		goto h
	case 1, 2:
		u = n
		goto c
	case 3:
		goto s
	default:
	}
	if G != 92 {
		u = n
		goto c
	}
	f = k
	b = k
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) < uint32(x) {
		goto u
	}
	y = b
v:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(an)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = y - I - 16
d:
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	if aa == 0 {
		goto w
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m.StepsLeft = c - 1
	a6 = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+8, d+12, ac+16, a5)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4337(m, l0)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	r = Fn4609(m, q&-8+24)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	ad = r + 16
	if q != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ad))) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	Fn4610(m, bc)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	v = ab
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return v
o:
	if l2 == 0 {
		goto z
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E - 10 {
	case 0, 3:
		goto A
	default:
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	goto d
A:
	ag = 11252084
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = ah + 1
	goto B
b:
	m.StepsLeft = c
	return 0
p:
	base.MemoryCopy(m, w, l1, l2)
	goto q
c:
	Y = 1
	Z = F - Y
	if Z != 0 {
		F = Z
		k = k + Y
		n = u
		goto r
	}
	goto d
h:
	X = n + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = X
	u = X
	goto c
s:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if a4 == 10 {
		u = n
		goto c
	}
	goto h
a:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch a0 - 10 {
	case 0:
		goto i
	default:
	case 3:
		goto C
	}
j:
	f = e + 1
	b = g
	goto t
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	U = 0
	if base.B2i32(base.B2i32(uint32((D-48)&255) < 10)|base.B2i32(uint32(D-97) < 6) == U)&base.B2i32(5 < uint32(D-65)) == U {
		goto D
	}
	aY = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aZ)
	e = h
	g = b + 2
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	e = f
	g = b + 1
	goto a
F:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch j - 101 {
	case 0:
		goto G
	case 1:
		goto H
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 14, 18:
		goto f
	case 9:
		goto I
	case 13:
		goto J
	case 15:
		goto K
	case 16:
		goto L
	case 17:
		goto M
	case 19:
		goto k
	default:
	}
	switch j - 34 {
	case 0:
		goto l
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	switch j - 92 {
	case 0:
		goto g
	case 1, 2, 3:
		goto f
	case 4:
		goto l
	default:
	}
	if j == 88 {
		goto k
	}
f:
	if j&248 == 48 {
		goto N
	}
	aT = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aU)
	e = h
	g = b + 2
	goto a
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H != 92 {
		goto E
	}
	h = f + 1
	if uint32(h) < uint32(x) {
		goto F
	}
	am = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	y = b + 1
	goto v
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aw != 123 {
		goto O
	}
	s = 3
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = s + f
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = base.B2i32(p == 125)
	K = 0
	if J|base.B2i32(base.B2i32(uint32((p-48)&255) < 10)|base.B2i32(uint32(p-97) < 6) == K)&base.B2i32(5 < uint32(p-65)) == K {
		goto Q
	}
	L = 2
	if base.B2i32(p == 125)&base.B2i32(uint32(L) < uint32(s+J-L)) == 0 {
		goto R
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = N
	m.StepsLeft = c - 1
	i = Fn6127(m, f+3, N, 16)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if uint32(i) <= 1114111 {
		goto S
	}
T:
	aD = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = c - 1
	Fn2776(m, aD, 8490689, 0)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4337(m, l0)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = -1
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	e = h
	g = b + 1
	goto a
l:
	if j == l3&255 {
		goto g
	}
	au = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(av)
	e = h
	g = b + 2
	goto a
G:
	at = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	e = h
	g = b + 1
	goto a
M:
	as = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	e = h
	g = b + 1
	goto a
H:
	ar = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
	e = h
	g = b + 1
	goto a
K:
	aq = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	e = h
	g = b + 1
	goto a
J:
	ap = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
	e = h
	g = b + 1
	goto a
I:
	ao = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	e = h
	g = b + 1
	goto a
O:
	ax = 30044
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ax)
	e = h
	g = b + 2
	goto a
Q:
	s = s + 1
	goto P
R:
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = c - 1
	Fn2776(m, ay, 8493580, 0)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4337(m, l0)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = -1
	goto e
U:
	if uint32(i) <= 127 {
		goto V
	}
	if uint32(i) <= 2047 {
		goto W
	}
	if uint32(i) <= 65535 {
		goto X
	}
	z = 63
	A = 128
	aL = i&z | A
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aL)
	aM = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aM)
	aN = int32(uint32(i)>>6)&z | A
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aN)
	aO = int32(uint32(i)>>12)&z | A
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aO)
	e = o
	g = b + 4
	goto a
S:
	aC = *(*int32)(unsafe.Add(a, _consts[15]))
	if aC == 0 {
		goto U
	}
	goto T
V:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	e = o
	g = b + 1
	goto a
W:
	aG = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aG)
	aH = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aH)
	e = o
	g = b + 2
	goto a
X:
	O = 63
	P = 128
	aI = i&O | P
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aI)
	aJ = int32(uint32(i)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aJ)
	aK = int32(uint32(i)>>6)&O | P
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aK)
	e = o
	g = b + 3
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Q)
	R = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if S&248 != 48 {
		B = R
		C = h
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if T&248 != 48 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(T)
	B = 0
	C = f + 3
m:
	if B|base.B2i32(Q < 52) != 0 {
		goto n
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aP&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	Fn4545(m, 128, 8551555, d)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
n:
	m.StepsLeft = c - 1
	aR = Fn6128(m, d+12, 0, 8)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aR)
	e = C
	g = b + 1
	goto a
Y:
	B = R
	C = f + 2
	goto m
D:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(V)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aV)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if base.B2i32(uint32((t-48)&255) < 10)|(base.B2i32(uint32(t-97) < 6)|base.B2i32(uint32(t-65) <= 5)) != 0 {
		goto Z
	}
	W = f + 2
aa:
	m.StepsLeft = c - 1
	aW = Fn6128(m, d+12, 0, 16)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	e = W
	g = b + 1
	goto a
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(t)
	W = f + 3
	goto aa
i:
	a2 = 11252084
	a3 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = a3 + 1
	goto j
C:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a1 == 10 {
		goto j
	}
	goto i
w:
	v = 0
	goto e
x:
	base.MemoryCopy(m, ad, a9, q)
	goto y
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, f, i, r, k, L, x, N, s, O, P, y, as, t, Q int32
	var R, l, S, T, U, at, n, V, W, X, z, Y, A, B, Z, C int32
	var aa, D, o, ab, p, ac, E, u, ad, ae, F, af, q, ag, ah, G int32
	var v, ai, aj, h, j, H, I, ak, w, al, au, J, am, an, ao, av int32
	var d, e, g, K, ap, aq, ar int32
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	if l2 == b {
		goto n
	}
	c = l2 - b
	switch l0 {
	case 0:
		goto o
	default:
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	d = b + 1
	e = av
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2 + 1
	goto d
h:
	ap = 2
	if K != 255 {
		goto u
	}
	aq = ap
v:
	if K == 160 {
		goto w
	}
	ar = aq
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar + b
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
y:
	if u == 255 {
		goto j
	}
	g = E
	goto b
z:
	if p != 255 {
		d = F
		e = p
		goto a
	}
	g = F
	goto b
t:
	h = l1 + b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((j+95)&255) <= 93 {
		goto A
	}
	switch j - 142 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if base.B2i32(j == 160)|base.B2i32(j == 255) != 0 {
		goto c
	}
	d = b + 1
	e = j
	goto a
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	ag = 255
	if base.B2i32(31 <= uint32((q+127)&ag))&base.B2i32(28 < uint32((q+32)&ag)) == 0 {
		goto D
	}
	ai = b + 1
	aj = base.I32_extend8_s(q)
	if base.B2i32(0 <= aj)|base.B2i32(uint32((aj+95)&255) < 63) != 0 {
		d = ai
		e = q
		goto a
	}
	g = ai
	goto b
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((p+95)&255) <= 93 {
		goto E
	}
	ae = 1
	F = b + ae
	af = p - 142
	if base.B2i32(18 < uint32(af))|base.B2i32(ae<<(uint(af)%32)&262147 == 0) != 0 {
		goto z
	}
	g = F
	goto b
r:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((C+127)&255) <= 125 {
		goto F
	}
	d = b + 1
	e = C
	goto a
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((z+127)&255) <= 125 {
		goto G
	}
	d = b + 1
	e = z
	goto a
o:
	f = l1 + b
	i = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	r = i & 255
	if 0 <= i {
		goto H
	}
	if uint32(i) <= 4294967233 {
		goto c
	}
	if uint32(i) <= 4294967263 {
		goto I
	}
	if uint32(i) <= 4294967279 {
		goto J
	}
	if uint32(i) <= 4294967284 {
		goto K
	}
	goto c
H:
	d = b + 1
	e = r
	goto a
I:
	if uint32(c) <= 1 {
		goto c
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -64 <= k {
		goto L
	}
	N = r << 6 & 1984
	if uint32(N) <= 127 {
		goto e
	}
	d = b + 2
	e = N | k&63
	goto a
L:
	if 0 <= k {
		x = 1
		goto k
	}
	if uint32(k) < 4294967234 {
		x = 2
		goto k
	}
	if uint32(k) < 4294967285 {
		goto M
	}
	L = 2
N:
	x = L
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + b
	goto d
M:
	L = 1
	goto N
J:
	if 3 <= uint32(c) {
		goto O
	}
	if c != 2 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	t = as
l:
	if base.B2i32(uint32((t+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(t)) != 0 {
		goto c
	}
	if uint32(c) < 3 {
		goto e
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= Q)|base.B2i32(uint32((Q+62)&255) <= 50) != 0 {
		goto e
	}
	goto f
P:
	R = b + 3
	if base.B2i32(uint32(y) < 55296)|base.B2i32(57343 < uint32(P)) != 0 {
		d = R
		e = y | O&63
		goto a
	}
	g = R
	goto b
O:
	s = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < s {
		t = s
		goto l
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -64 <= O {
		t = s
		goto l
	}
	P = r << 12 & 61440
	y = P | s&63<<6
	if 2047 < uint32(y) {
		goto P
	}
	goto f
K:
	if 4 <= uint32(c) {
		goto Q
	}
	if uint32(c) < 2 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	n = at
g:
	if base.B2i32(uint32((n+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(n)) != 0 {
		goto c
	}
	if c == 2 {
		goto e
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= V)|base.B2i32(uint32((V+62)&255) <= 50) != 0 {
		goto e
	}
	if uint32(c) < 4 {
		goto f
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if base.B2i32(0 <= W)|base.B2i32(uint32((W+62)&255) <= 50) != 0 {
		goto f
	}
	goto i
R:
	X = 63
	d = b + 4
	e = T&X | S&X<<6 | U
	goto a
Q:
	l = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < l {
		n = l
		goto g
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < S {
		n = l
		goto g
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if -64 <= T {
		n = l
		goto g
	}
	U = r<<18&1835008 | l&63<<12
	if 4293918719 < uint32(U-1114112) {
		goto R
	}
	goto i
G:
	Y = 1
	A = b + Y
	if uint32(c) <= uint32(Y) {
		g = A
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+l1))))
	Z = 255
	if base.B2i32(63 <= uint32((B+-64)&Z))&base.B2i32(93 < uint32((B+95)&Z)) != 0 {
		g = A
		goto b
	}
	d = b + 2
	e = z<<8 | B
	goto a
F:
	aa = 1
	D = b + aa
	if uint32(c) <= uint32(aa) {
		g = D
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+l1))))
	ab = 255
	if base.B2i32(63 <= uint32((o+-64)&ab))&base.B2i32(93 < uint32((o+95)&ab)) == 0 {
		goto S
	}
	if base.B2i32(o == 128)|base.B2i32(o == 255) == 0 {
		g = D
		goto b
	}
	goto e
S:
	d = b + 2
	e = C<<8 | o
	goto a
E:
	ac = 1
	E = b + ac
	if uint32(c) <= uint32(ac) {
		g = E
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1))))
	if uint32((u+95)&255) <= 93 {
		goto T
	}
	ad = u - 142
	if base.B2i32(18 < uint32(ad))|base.B2i32(int32(1)<<(uint(ad)%32)&262147 == 0) != 0 {
		goto y
	}
	goto j
T:
	d = b + 2
	e = p<<8 | u
	goto a
D:
	ah = 1
	G = b + ah
	if uint32(c) <= uint32(ah) {
		g = G
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G+l1))))
	if base.B2i32(v == 127)|base.B2i32(188 < uint32((v+-64)&255)) == 0 {
		goto U
	}
	if uint32(v) <= 252 {
		g = G
		goto b
	}
	goto e
U:
	d = b + 2
	e = q<<8 | v
	goto a
A:
	if uint32(c) <= 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 94 <= uint32((H+95)&255) {
		K = H
		goto h
	}
	d = b + 2
	e = j<<8 | H
	goto a
C:
	if 3 <= uint32(c) {
		goto V
	}
	if c != 2 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	J = au
m:
	am = 255
	an = J & am
	if base.B2i32(an == 160)|base.B2i32(an == am) == 0 {
		goto c
	}
	if 3 <= uint32(c) {
		goto W
	}
X:
	goto e
B:
	if uint32(c) <= 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 63 <= uint32((I+95)&255) {
		K = I
		goto h
	}
	d = b + 2
	e = I | 36352
	goto a
V:
	ak = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+ak))))
	if uint32((w+ak)&255) < 162 {
		J = w
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if uint32((al+1)&255) < 162 {
		J = w
		goto m
	}
	d = b + 3
	e = w<<8 | al | 9371648
	goto a
W:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if base.B2i32(ao == 160)|base.B2i32(ao == 255) != 0 {
		goto f
	}
	goto X
u:
	aq = 1
	goto v
w:
	ar = ap
	goto x
}
func Fn777(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ew, iV, c, bJ, bK, w, d, aE, ex, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, Q, ey, ai, i4, ez, bL, i5, eA, bM, i6, eB, bN, i7, eC, bO int32
	var i8, eD, bP, i9, eE, eF, ja, bQ, eG, jb, eH, eI, bd, jc, bR, jd int32
	var je, aj, jf, eJ, jg, eK, eL, eM, jh, eN, ji, bS, eO, jj, jk, jl int32
	var eP, jm, jn, eQ, jo, jp, jq, jr, js, bT, jt, ju, be, jv, jw, jx int32
	var jy, jz, jA, jB, eR, jC, jD, jE, jF, bU, bV, eS, x, e, aF, eT int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, R, eU, ak, jO, eV, bW, jP, eW int32
	var bX, jQ, eX, bY, jR, eY, bZ, jS, eZ, b0, jT, e0, e1, jU, b1, e2 int32
	var jV, e3, e4, bf, jW, b2, jX, jY, aG, e5, jZ, j0, j1, e6, j2, j3 int32
	var b3, b4, e7, y, f, aH, e8, j4, j5, j6, j7, j8, j9, ka, kb, S int32
	var e9, al, kc, fa, b5, kd, fb, b6, ke, fc, b7, kf, fd, b8, kg, fe int32
	var b9, kh, ff, fg, ki, ca, fh, kj, fi, fj, bg, kk, cb, kl, km, aI int32
	var fk, kn, ko, kp, fl, kq, kr, cc, cd, fm, z, g, aJ, fn, ks, kt int32
	var ku, kv, kw, kx, ky, kz, T, fo, am, kA, fp, ce, kB, fq, cf, kC int32
	var fr, cg, kD, fs, ch, kE, ft, ci, kF, fu, fv, kG, cj, fw, kH, fx int32
	var fy, bh, kI, ck, kJ, kK, aK, fz, kL, kM, kN, fA, kO, kP, cl, cm int32
	var fB, A, h, aL, fC, kQ, kR, kS, kT, kU, kV, kW, kX, U, fD, an int32
	var kY, fE, cn, kZ, fF, co, k0, fG, cp, k1, fH, cq, k2, fI, cr, k3 int32
	var fJ, fK, k4, cs, fL, k5, fM, fN, bi, k6, ct, k7, k8, aM, fO, k9 int32
	var la, lb, fP, lc, ld, cu, cv, fQ, B, i, aN, fR, le, lf, lg, lh int32
	var li, lj, lk, ll, V, fS, ao, lm, fT, cw, ln, fU, cx, lo, fV, cy int32
	var lp, fW, cz, lq, fX, cA, lr, fY, fZ, ls, cB, f0, lt, f1, f2, bj int32
	var lu, cC, lv, lw, aO, f3, lx, ly, lz, f4, lA, lB, cD, cE, f5, C int32
	var j, aP, f6, lC, lD, lE, lF, lG, lH, lI, lJ, W, f7, ap, lK, f8 int32
	var cF, lL, f9, cG, lM, ga, cH, lN, gb, cI, lO, gc, cJ, lP, gd, ge int32
	var lQ, cK, gf, lR, gg, gh, bk, lS, cL, lT, lU, aQ, gi, lV, lW, lX int32
	var gj, lY, lZ, cM, cN, gk, D, k, aR, gl, l2, l3, l4, l5, l6, l7 int32
	var l8, l9, X, gm, aq, ma, gn, cO, mb, gp, cP, mc, gq, cQ, md, gr int32
	var cR, me, gs, cS, mf, gt, gu, mg, cT, gv, mh, gw, gx, bl, mi, cU int32
	var mj, mk, aS, ml, mm, mn, mo, cV, mp, mq, bm, cW, cX, gy, E, l int32
	var aT, gz, mr, ms, mt, mu, mv, mw, mx, my, Y, gA, ar, mz, gB, cY int32
	var mA, gC, cZ, mB, gD, c0, mC, gE, c1, mD, gF, c2, mE, gG, gH, mF int32
	var c3, gI, mG, gJ, gK, bn, mH, c4, mI, mJ, aU, gL, mK, mL, mM, bo int32
	var mN, mO, c5, c6, gM, F, n, aV, gN, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, Z, gO, as, mX, gP, c7, mY, gQ, c8, mZ, gR, c9, m0, gS, da int32
	var m1, gT, db, m2, gU, gV, m3, dc, gW, m4, gX, gY, bp, m5, dd, m6 int32
	var m7, aW, gZ, m8, m9, na, bq, nb, nc, g0, de, df, g1, G, o, aX int32
	var g2, nd, ne, nf, ng, nh, ni, nj, nk, aa, g3, at, nl, g4, dg, nm int32
	var g5, dh, nn, g6, di, no, g7, dj, np, g8, dk, nq, g9, ha, nr, dl int32
	var hb, ns, hc, hd, br, nt, dm, nu, nv, aY, he, nw, nx, ny, bs, nz int32
	var nA, bt, dn, do, H, p, aZ, hf, nB, nC, nD, nE, nF, nG, nH, nI int32
	var ab, hg, au, nJ, hh, dp, nK, hi, dq, nL, hj, dr, nM, hk, ds, nN int32
	var hl, dt, nO, hm, hn, nP, du, ho, nQ, hp, hq, bu, nR, dv, nS, nT int32
	var a0, hr, nU, nV, nW, bv, nX, nY, dw, dx, hs, I, q, a1, ht, nZ int32
	var n0, n1, n2, n3, n4, n5, n6, ac, hu, av, n7, hv, dy, n8, hw, dz int32
	var n9, hx, dA, oa, hy, dB, ob, hz, dC, oc, hA, hB, od, dD, hC, oe int32
	var hD, hE, bw, of, dE, og, oh, a2, dF, oi, oj, ok, hF, ol, aw, hG int32
	var om, on, oo, op, oq, hH, or, os, ot, bx, dG, dH, J, r, a3, hI int32
	var ou, ov, ow, ox, oy, oz, oA, oB, ad, hJ, ax, oC, hK, dI, oD, hL int32
	var dJ, oE, hM, dK, oF, hN, dL, oG, hO, dM, oH, hP, hQ, oI, dN, hR int32
	var oJ, hS, hT, by, oK, dO, oL, oM, a4, hU, oN, oO, oP, bz, oQ, oR int32
	var dP, dQ, hV, K, s, a5, hW, oS, oT, oU, oV, oW, oX, oY, oZ, ae int32
	var hX, ay, o0, hY, dR, o1, hZ, dS, o2, h0, dT, o3, h1, dU, o4, h2 int32
	var dV, o5, h3, h4, o6, dW, h5, o7, h6, h7, bA, o8, dX, o9, pa, a6 int32
	var h8, pb, h9, pc, az, ia, pd, pe, pf, pg, ph, ib, pi, pj, pk, aA int32
	var dY, dZ, L, t, a7, ic, pl, pm, pn, po, pp, pq, pr, ps, af, id int32
	var aB, pt, ie, d0, pu, ig, d1, pv, ih, d2, pw, ii, d3, px, ij, d4 int32
	var py, ik, il, pz, d5, im, pA, in, io, bB, pB, d6, pC, pD, a8, ip int32
	var pE, pF, pG, bC, pH, pI, d7, d8, iq, N, u, a9, ir, pJ, pK, pL int32
	var pM, pN, pO, pP, pQ, ag, is, aC, pR, it, d9, pS, iu, ea, pT, iv int32
	var eb, pU, iw, ec, pV, ix, ed, pW, iy, iz, pX, ee, iA, pY, iB, iC int32
	var bD, pZ, ef, p0, p1, ba, iD, p2, p3, p4, bE, p5, p6, eg, eh, iE int32
	var O, v, bb, iF, p7, p8, p9, qa, qb, qc, qd, qe, ah, iG, aD, qf int32
	var iH, ei, qg, iI, ej, qh, iJ, ek, qi, iK, el, qj, iL, em, qk, iM int32
	var iN, ql, en, iO, qm, iP, iQ, bF, qn, eo, qo, qp, bc, qq, qr, qs int32
	var qt, qu, iR, qv, qw, qx int32
	var bG, ep, eq, bH, er, es, bI, et, eu, qy, qz int64
	var qA, qB, iS, P, iT, ev, iU float64
	ew = 0
	iV = m.G0
	c = iV - 32
	m.G0 = c
	bJ = 8471665
	bK = 11
	w = 5381
	d = ew
	aE = ew
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = bK + aE
	if 8 <= uint32(ex) {
		goto b0
	}
	ai = bJ - aE
	switch ex - 1 {
	case 0:
		goto b1
	case 1:
		eD = w
		bP = ai
		goto I
	case 2:
		goto b2
	case 3:
		eB = w
		bN = ai
		goto J
	case 4:
		goto b3
	case 5:
		ez = w
		bL = ai
		goto K
	case 6:
		goto b4
	default:
		bQ = w
	}
b5:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eH = eG + (jb|bQ)<<2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if eI == -1 {
		goto b7
	}
	bd = eI + eG
	jc = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if jc != bQ|-2147483648 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if bR == 0 {
		goto k
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if jd != bK {
		goto k
	}
	m.StepsLeft = b - 1
	je = Fn6131(m, bR+16, bJ, bK)
	a = m.M
	b = m.StepsLeft
	if je == 0 {
		aj = bd
		goto L
	}
k:
	eH = bd + 12
	goto b6
M:
	m.G0 = c + 32
	m.StepsLeft = b
	return
N:
	jB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(jB)))
	if eR != 0 {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	jD = Fn491(m)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jD
	bG = -1
	bU = 8394563
	bV = 1
	eS = 0
	x = 5381
	e = eS
	aF = eS
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = bV + aF
	if 8 <= uint32(eT) {
		goto cb
	}
	ak = bU - aF
	switch eT - 1 {
	case 0:
		goto cc
	case 1:
		eZ = x
		b0 = ak
		goto O
	case 2:
		goto cd
	case 3:
		eX = x
		bY = ak
		goto P
	case 4:
		goto ce
	case 5:
		eV = x
		bW = ak
		goto Q
	case 6:
		goto cf
	default:
		b1 = x
	}
cg:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e3 = e2 + (jV|b1)<<2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4 == -1 {
		goto ci
	}
	bf = e4 + e2
	jW = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if jW != b1|-2147483648 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if b2 == 0 {
		goto l
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if jX != bV {
		goto l
	}
	m.StepsLeft = b - 1
	jY = Fn6131(m, b2+16, bU, bV)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		aG = bf
		goto R
	}
l:
	e3 = bf + 12
	goto ch
cj:
	if aj == 0 {
		goto N
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if jf != 6 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	jg = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = *(*int32)(unsafe.Add(a, _consts[18]))
	if eK != 0 {
		goto ck
	}
	eL = 9004296
cl:
	m.StepsLeft = b - 1
	eM = Fn596(m, eJ+16, jg, c+28, eL)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ji = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	if 0 < ji {
		goto cm
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if eQ != 0 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	jp = Fn493(m, eM+72)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jp
	js = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(js)+8)) = uint8(bT)
	jt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jt)+4)) = bT
	ju = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(ju)+9)) = uint8(bT)
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if jv&64 == 0 {
		goto cp
	}
cq:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jx)+12)) = be
cr:
	m.StepsLeft = b - 1
	Fn488(m, eM)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn497(m, jz)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto M
b0:
	iW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	iX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	iY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
	i0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	Q = 33
	ey = 8
	w = iW + (iX+(iY+(iZ+(i0+(i1+(i2+(i3+w*Q)*Q)*Q)*Q)*Q)*Q)*Q)*Q
	d = d + ey
	aE = aE - ey
	goto bZ
S:
	ja = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	bQ = ja + eE*33
	goto b5
I:
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	eE = i9 + eD*33
	eF = bP + 1
	goto S
T:
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	eD = i8 + eC*33
	bP = bO + 1
	goto I
J:
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	eC = i7 + eB*33
	bO = bN + 1
	goto T
U:
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	eB = i6 + eA*33
	bN = bM + 1
	goto J
K:
	i5 = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	eA = i5 + ez*33
	bM = bL + 1
	goto U
b4:
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	ez = i4 + w*33
	bL = bJ - aE + 1
	goto K
b1:
	eE = w
	eF = ai
	goto S
b2:
	eC = w
	bO = ai
	goto T
b3:
	eA = w
	bM = ai
	goto U
L:
	goto cj
b7:
	aj = 0
	goto L
ck:
	eL = eK
	goto cl
a:
	m.StepsLeft = b
	return
cm:
	bS = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = int32(*(*int8)(unsafe.Add(a, uint32(bS)+8)))
	jj = *(*int32)(unsafe.Add(a, uint32(aj)))
	jk = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jl
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jk
	*(*int32)(unsafe.Add(a, uint32(c))) = jj + 16
	if eO != 0 {
		goto cs
	}
	eP = 32
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(eP)
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8434218, c)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto cr
cs:
	eP = eO
	goto ct
cn:
	m.StepsLeft = b - 1
	Fn492(m, eQ)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto co
cp:
	jw = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = jw + 1
	goto cq
b8:
	m.StepsLeft = b - 1
	Fn492(m, eR)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	goto b9
m:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int64)(unsafe.Add(a, uint32(j3))) = ep
	b3 = 8462866
	b4 = 1
	e7 = 0
	y = 5381
	f = e7
	aH = e7
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = b4 + aH
	if 8 <= uint32(e8) {
		goto cv
	}
	al = b3 - aH
	switch e8 - 1 {
	case 0:
		goto cw
	case 1:
		fe = y
		b9 = al
		goto V
	case 2:
		goto cx
	case 3:
		fc = y
		b7 = al
		goto W
	case 4:
		goto cy
	case 5:
		fa = y
		b5 = al
		goto X
	case 6:
		goto cz
	default:
		ca = y
	}
cA:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fi = fh + (kj|ca)<<2
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if fj == -1 {
		goto cC
	}
	bg = fj + fh
	kk = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if kk != ca|-2147483648 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if cb == 0 {
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if kl != b4 {
		goto n
	}
	m.StepsLeft = b - 1
	km = Fn6131(m, cb+16, b3, b4)
	a = m.M
	b = m.StepsLeft
	if km == 0 {
		aI = bg
		goto Y
	}
n:
	fi = bg + 12
	goto cB
cD:
	if aG == 0 {
		ep = bG
		goto m
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if 6 < uint32(e5) {
		ep = bG
		goto m
	}
	if e5 == 4 {
		goto cE
	}
	m.StepsLeft = b - 1
	j0 = Fn4350(m, aG, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	e6 = j0
cF:
	ep = base.I64_extend_i32_s(e6)
	goto m
cb:
	jG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	jH = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
	jI = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	jJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	jK = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	jL = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	jM = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	jN = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	R = 33
	eU = 8
	x = jG + (jH+(jI+(jJ+(jK+(jL+(jM+(jN+x*R)*R)*R)*R)*R)*R)*R)*R
	e = e + eU
	aF = aF - eU
	goto ca
Z:
	jU = int32(*(*int8)(unsafe.Add(a, uint32(e1))))
	b1 = jU + e0*33
	goto cg
O:
	jT = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	e0 = jT + eZ*33
	e1 = b0 + 1
	goto Z
aa:
	jS = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	eZ = jS + eY*33
	b0 = bZ + 1
	goto O
P:
	jR = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	eY = jR + eX*33
	bZ = bY + 1
	goto aa
ab:
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eX = jQ + eW*33
	bY = bX + 1
	goto P
Q:
	jP = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	eW = jP + eV*33
	bX = bW + 1
	goto ab
cf:
	jO = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	eV = jO + x*33
	bW = bU - aF + 1
	goto Q
cc:
	e0 = x
	e1 = ak
	goto Z
cd:
	eY = x
	bZ = ak
	goto aa
ce:
	eW = x
	bX = ak
	goto ab
R:
	goto cD
ci:
	aG = 0
	goto R
cE:
	jZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	e6 = jZ
	goto cF
o:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int64)(unsafe.Add(a, uint32(kr)+8)) = eq
	bH = -1
	cc = 8513759
	cd = 1
	fm = 0
	z = 5381
	g = fm
	aJ = fm
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = cd + aJ
	if 8 <= uint32(fn) {
		goto cH
	}
	am = cc - aJ
	switch fn - 1 {
	case 0:
		goto cI
	case 1:
		ft = z
		ci = am
		goto ac
	case 2:
		goto cJ
	case 3:
		fr = z
		cg = am
		goto ad
	case 4:
		goto cK
	case 5:
		fp = z
		ce = am
		goto ae
	case 6:
		goto cL
	default:
		cj = z
	}
cM:
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fx = fw + (kH|cj)<<2
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if fy == -1 {
		goto cO
	}
	bh = fy + fw
	kI = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if kI != cj|-2147483648 {
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if ck == 0 {
		goto p
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if kJ != cd {
		goto p
	}
	m.StepsLeft = b - 1
	kK = Fn6131(m, ck+16, cc, cd)
	a = m.M
	b = m.StepsLeft
	if kK == 0 {
		aK = bh
		goto af
	}
p:
	fx = bh + 12
	goto cN
cP:
	if aI == 0 {
		eq = bG
		goto o
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if 6 < uint32(fk) {
		eq = bG
		goto o
	}
	if fk == 4 {
		goto cQ
	}
	m.StepsLeft = b - 1
	ko = Fn4350(m, aI, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	fl = ko
cR:
	eq = base.I64_extend_i32_s(fl)
	goto o
cv:
	j4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))))
	j8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	j9 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	ka = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	kb = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	S = 33
	e9 = 8
	y = j4 + (j5+(j6+(j7+(j8+(j9+(ka+(kb+y*S)*S)*S)*S)*S)*S)*S)*S
	f = f + e9
	aH = aH - e9
	goto cu
ag:
	ki = int32(*(*int8)(unsafe.Add(a, uint32(fg))))
	ca = ki + ff*33
	goto cA
V:
	kh = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	ff = kh + fe*33
	fg = b9 + 1
	goto ag
ah:
	kg = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	fe = kg + fd*33
	b9 = b8 + 1
	goto V
W:
	kf = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	fd = kf + fc*33
	b8 = b7 + 1
	goto ah
ai:
	ke = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	fc = ke + fb*33
	b7 = b6 + 1
	goto W
X:
	kd = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	fb = kd + fa*33
	b6 = b5 + 1
	goto ai
cz:
	kc = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	fa = kc + y*33
	b5 = b3 - aH + 1
	goto X
cw:
	ff = y
	fg = al
	goto ag
cx:
	fd = y
	b8 = al
	goto ah
cy:
	fb = y
	b6 = al
	goto ai
Y:
	goto cP
cC:
	aI = 0
	goto Y
cQ:
	kn = *(*int32)(unsafe.Add(a, uint32(aI)))
	fl = kn
	goto cR
q:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int64)(unsafe.Add(a, uint32(kP)+16)) = er
	cl = 8470412
	cm = 1
	fB = 0
	A = 5381
	h = fB
	aL = fB
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = cm + aL
	if 8 <= uint32(fC) {
		goto cT
	}
	an = cl - aL
	switch fC - 1 {
	case 0:
		goto cU
	case 1:
		fI = A
		cr = an
		goto aj
	case 2:
		goto cV
	case 3:
		fG = A
		cp = an
		goto ak
	case 4:
		goto cW
	case 5:
		fE = A
		cn = an
		goto al
	case 6:
		goto cX
	default:
		cs = A
	}
cY:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fM = fL + (k5|cs)<<2
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fN == -1 {
		goto c0
	}
	bi = fN + fL
	k6 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if k6 != cs|-2147483648 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if ct == 0 {
		goto r
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if k7 != cm {
		goto r
	}
	m.StepsLeft = b - 1
	k8 = Fn6131(m, ct+16, cl, cm)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		aM = bi
		goto am
	}
r:
	fM = bi + 12
	goto cZ
c1:
	if aK == 0 {
		er = bH
		goto q
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if 6 < uint32(fz) {
		er = bH
		goto q
	}
	if fz == 4 {
		goto c2
	}
	m.StepsLeft = b - 1
	kM = Fn4350(m, aK, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	fA = kM
c3:
	er = base.I64_extend_i32_s(fA)
	goto q
cH:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))))
	kt = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[44]))))
	ku = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	kv = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	kw = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	kx = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	ky = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))))
	kz = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
	T = 33
	fo = 8
	z = ks + (kt+(ku+(kv+(kw+(kx+(ky+(kz+z*T)*T)*T)*T)*T)*T)*T)*T
	g = g + fo
	aJ = aJ - fo
	goto cG
an:
	kG = int32(*(*int8)(unsafe.Add(a, uint32(fv))))
	cj = kG + fu*33
	goto cM
ac:
	kF = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	fu = kF + ft*33
	fv = ci + 1
	goto an
ao:
	kE = int32(*(*int8)(unsafe.Add(a, uint32(ch))))
	ft = kE + fs*33
	ci = ch + 1
	goto ac
ad:
	kD = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	fs = kD + fr*33
	ch = cg + 1
	goto ao
ap:
	kC = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	fr = kC + fq*33
	cg = cf + 1
	goto ad
ae:
	kB = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	fq = kB + fp*33
	cf = ce + 1
	goto ap
cL:
	kA = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
	fp = kA + z*33
	ce = cc - aJ + 1
	goto ae
cI:
	fu = z
	fv = am
	goto an
cJ:
	fs = z
	ch = am
	goto ao
cK:
	fq = z
	cf = am
	goto ap
af:
	goto c1
cO:
	aK = 0
	goto af
c2:
	kL = *(*int32)(unsafe.Add(a, uint32(aK)))
	fA = kL
	goto c3
s:
	lc = *(*int32)(unsafe.Add(a, uint32(l0)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int64)(unsafe.Add(a, uint32(ld)+24)) = es
	bI = -1
	cu = 8468903
	cv = 1
	fQ = 0
	B = 5381
	i = fQ
	aN = fQ
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = cv + aN
	if 8 <= uint32(fR) {
		goto c5
	}
	ao = cu - aN
	switch fR - 1 {
	case 0:
		goto c6
	case 1:
		fX = B
		cA = ao
		goto aq
	case 2:
		goto c7
	case 3:
		fV = B
		cy = ao
		goto ar
	case 4:
		goto c8
	case 5:
		fT = B
		cw = ao
		goto as
	case 6:
		goto c9
	default:
		cB = B
	}
da:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f1 = f0 + (lt|cB)<<2
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 == -1 {
		goto dc
	}
	bj = f2 + f0
	lu = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if lu != cB|-2147483648 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if cC == 0 {
		goto t
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if lv != cv {
		goto t
	}
	m.StepsLeft = b - 1
	lw = Fn6131(m, cC+16, cu, cv)
	a = m.M
	b = m.StepsLeft
	if lw == 0 {
		aO = bj
		goto at
	}
t:
	f1 = bj + 12
	goto db
dd:
	if aM == 0 {
		es = bH
		goto s
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if 6 < uint32(fO) {
		es = bH
		goto s
	}
	if fO == 4 {
		goto de
	}
	m.StepsLeft = b - 1
	la = Fn4350(m, aM, 0)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	fP = la
df:
	es = base.I64_extend_i32_s(fP)
	goto s
cT:
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
	kR = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))))
	kS = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))))
	kT = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))))
	kU = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))))
	kV = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))))
	kW = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))))
	kX = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	U = 33
	fD = 8
	A = kQ + (kR+(kS+(kT+(kU+(kV+(kW+(kX+A*U)*U)*U)*U)*U)*U)*U)*U
	h = h + fD
	aL = aL - fD
	goto cS
au:
	k4 = int32(*(*int8)(unsafe.Add(a, uint32(fK))))
	cs = k4 + fJ*33
	goto cY
aj:
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	fJ = k3 + fI*33
	fK = cr + 1
	goto au
av:
	k2 = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	fI = k2 + fH*33
	cr = cq + 1
	goto aj
ak:
	k1 = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	fH = k1 + fG*33
	cq = cp + 1
	goto av
aw:
	k0 = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	fG = k0 + fF*33
	cp = co + 1
	goto ak
al:
	kZ = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	fF = kZ + fE*33
	co = cn + 1
	goto aw
cX:
	kY = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	fE = kY + A*33
	cn = cl - aL + 1
	goto al
cU:
	fJ = A
	fK = an
	goto au
cV:
	fH = A
	cq = an
	goto av
cW:
	fF = A
	co = an
	goto aw
am:
	goto dd
c0:
	aM = 0
	goto am
de:
	k9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	fP = k9
	goto df
u:
	lA = *(*int32)(unsafe.Add(a, uint32(l0)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int64)(unsafe.Add(a, uint32(lB)+32)) = et
	cD = 8435482
	cE = 1
	f5 = 0
	C = 5381
	j = f5
	aP = f5
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = cE + aP
	if 8 <= uint32(f6) {
		goto dh
	}
	ap = cD - aP
	switch f6 - 1 {
	case 0:
		goto di
	case 1:
		gc = C
		cJ = ap
		goto ax
	case 2:
		goto dj
	case 3:
		ga = C
		cH = ap
		goto ay
	case 4:
		goto dk
	case 5:
		f8 = C
		cF = ap
		goto az
	case 6:
		goto dl
	default:
		cK = C
	}
dm:
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gg = gf + (lR|cK)<<2
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if gh == -1 {
		goto do
	}
	bk = gh + gf
	lS = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if lS != cK|-2147483648 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if cL == 0 {
		goto v
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if lT != cE {
		goto v
	}
	m.StepsLeft = b - 1
	lU = Fn6131(m, cL+16, cD, cE)
	a = m.M
	b = m.StepsLeft
	if lU == 0 {
		aQ = bk
		goto aA
	}
v:
	gg = bk + 12
	goto dn
dp:
	if aO == 0 {
		et = bI
		goto u
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if 6 < uint32(f3) {
		et = bI
		goto u
	}
	if f3 == 4 {
		goto dq
	}
	m.StepsLeft = b - 1
	ly = Fn4350(m, aO, 0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	f4 = ly
dr:
	et = base.I64_extend_i32_s(f4)
	goto u
c5:
	le = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[59]))))
	lf = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))))
	lg = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[61]))))
	lh = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))))
	li = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))))
	lj = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))))
	lk = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))))
	ll = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))))
	V = 33
	fS = 8
	B = le + (lf+(lg+(lh+(li+(lj+(lk+(ll+B*V)*V)*V)*V)*V)*V)*V)*V
	i = i + fS
	aN = aN - fS
	goto c4
aB:
	ls = int32(*(*int8)(unsafe.Add(a, uint32(fZ))))
	cB = ls + fY*33
	goto da
aq:
	lr = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	fY = lr + fX*33
	fZ = cA + 1
	goto aB
aC:
	lq = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fX = lq + fW*33
	cA = cz + 1
	goto aq
ar:
	lp = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	fW = lp + fV*33
	cz = cy + 1
	goto aC
aD:
	lo = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	fV = lo + fU*33
	cy = cx + 1
	goto ar
as:
	ln = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	fU = ln + fT*33
	cx = cw + 1
	goto aD
c9:
	lm = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))))
	fT = lm + B*33
	cw = cu - aN + 1
	goto as
c6:
	fY = B
	fZ = ao
	goto aB
c7:
	fW = B
	cz = ao
	goto aC
c8:
	fU = B
	cx = ao
	goto aD
at:
	goto dp
dc:
	aO = 0
	goto at
dq:
	lx = *(*int32)(unsafe.Add(a, uint32(aO)))
	f4 = lx
	goto dr
w:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int64)(unsafe.Add(a, uint32(lZ)+40)) = eu
	cM = 8476363
	cN = 1
	gk = 0
	D = 5381
	k = gk
	aR = gk
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = cN + aR
	if 8 <= uint32(gl) {
		goto dt
	}
	aq = cM - aR
	switch gl - 1 {
	case 0:
		goto du
	case 1:
		gs = D
		cS = aq
		goto aE
	case 2:
		goto dv
	case 3:
		gq = D
		cQ = aq
		goto aF
	case 4:
		goto dw
	case 5:
		gn = D
		cO = aq
		goto aG
	case 6:
		goto dx
	default:
		cT = D
	}
dy:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gw = gv + (mh|cT)<<2
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	if gx == -1 {
		goto dA
	}
	bl = gx + gv
	mi = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if mi != cT|-2147483648 {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if cU == 0 {
		goto x
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if mj != cN {
		goto x
	}
	m.StepsLeft = b - 1
	mk = Fn6131(m, cU+16, cM, cN)
	a = m.M
	b = m.StepsLeft
	if mk == 0 {
		aS = bl
		goto aH
	}
x:
	gw = bl + 12
	goto dz
dB:
	if aQ == 0 {
		eu = bI
		goto w
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if 6 < uint32(gi) {
		eu = bI
		goto w
	}
	if gi == 4 {
		goto dC
	}
	m.StepsLeft = b - 1
	lW = Fn4350(m, aQ, 0)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	gj = lW
dD:
	eu = base.I64_extend_i32_s(gj)
	goto w
dh:
	lC = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[67]))))
	lD = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[68]))))
	lE = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))))
	lF = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	lG = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))))
	lH = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))))
	lI = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))))
	lJ = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	W = 33
	f7 = 8
	C = lC + (lD+(lE+(lF+(lG+(lH+(lI+(lJ+C*W)*W)*W)*W)*W)*W)*W)*W
	j = j + f7
	aP = aP - f7
	goto dg
aI:
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(ge))))
	cK = lQ + gd*33
	goto dm
ax:
	lP = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	gd = lP + gc*33
	ge = cJ + 1
	goto aI
aJ:
	lO = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	gc = lO + gb*33
	cJ = cI + 1
	goto ax
ay:
	lN = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	gb = lN + ga*33
	cI = cH + 1
	goto aJ
aK:
	lM = int32(*(*int8)(unsafe.Add(a, uint32(cG))))
	ga = lM + f9*33
	cH = cG + 1
	goto ay
az:
	lL = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	f9 = lL + f8*33
	cG = cF + 1
	goto aK
dl:
	lK = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	f8 = lK + C*33
	cF = cD - aP + 1
	goto az
di:
	gd = C
	ge = ap
	goto aI
dj:
	gb = C
	cI = ap
	goto aJ
dk:
	f9 = C
	cG = ap
	goto aK
aA:
	goto dB
do:
	aQ = 0
	goto aA
dC:
	lV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gj = lV
	goto dD
dE:
	if aS != 0 {
		goto dF
	}
dG:
	bm = -1
	cW = 8394432
	cX = 7
	gy = 0
	E = 5381
	l = gy
	aT = gy
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = cX + aT
	if 8 <= uint32(gz) {
		goto dI
	}
	ar = cW - aT
	switch gz - 1 {
	case 0:
		goto dJ
	case 1:
		gF = E
		c2 = ar
		goto aL
	case 2:
		goto dK
	case 3:
		gD = E
		c0 = ar
		goto aM
	case 4:
		goto dL
	case 5:
		gB = E
		cY = ar
		goto aN
	case 6:
		goto dM
	default:
		c3 = E
	}
dN:
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gJ = gI + (mG|c3)<<2
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if gK == -1 {
		goto dP
	}
	bn = gK + gI
	mH = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if mH != c3|-2147483648 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if c4 == 0 {
		goto y
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if mI != cX {
		goto y
	}
	m.StepsLeft = b - 1
	mJ = Fn6131(m, c4+16, cW, cX)
	a = m.M
	b = m.StepsLeft
	if mJ == 0 {
		aU = bn
		goto aO
	}
y:
	gJ = bn + 12
	goto dO
dt:
	l2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))))
	l3 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[76]))))
	l4 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))))
	l5 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	l6 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))))
	l7 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))))
	l8 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))))
	l9 = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))))
	X = 33
	gm = 8
	D = l2 + (l3+(l4+(l5+(l6+(l7+(l8+(l9+D*X)*X)*X)*X)*X)*X)*X)*X
	k = k + gm
	aR = aR - gm
	goto ds
aP:
	mg = int32(*(*int8)(unsafe.Add(a, uint32(gu))))
	cT = mg + gt*33
	goto dy
aE:
	mf = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	gt = mf + gs*33
	gu = cS + 1
	goto aP
aQ:
	me = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	gs = me + gr*33
	cS = cR + 1
	goto aE
aF:
	md = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	gr = md + gq*33
	cR = cQ + 1
	goto aQ
aR:
	mc = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	gq = mc + gp*33
	cQ = cP + 1
	goto aF
aG:
	mb = int32(*(*int8)(unsafe.Add(a, uint32(cO))))
	gp = mb + gn*33
	cP = cO + 1
	goto aR
dx:
	ma = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))))
	gn = ma + D*33
	cO = cM - aR + 1
	goto aG
du:
	gt = D
	gu = aq
	goto aP
dv:
	gr = D
	cR = aq
	goto aQ
dw:
	gp = D
	cP = aq
	goto aR
aH:
	goto dE
dA:
	aS = 0
	goto aH
dF:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if ml == 5 {
		goto dQ
	}
	m.StepsLeft = b - 1
	qB = Fn4360(m, aS)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	iS = qB
dR:
	P = base.F64_mul(iS, float64(1e+06))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(P)&9223372036854775807) {
		goto dS
	}
	if base.F64_lt(P, float64(-2.147483648e+09))|base.F64_gt(P, float64(2.147483647e+09)) != 0 {
		goto dT
	}
	cV = base.I32_trunc_sat_f64_s(P)
aS:
	mp = *(*int32)(unsafe.Add(a, uint32(l0)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int64)(unsafe.Add(a, uint32(mq)+48)) = base.I64_extend_i32_s(cV)
	goto dG
dQ:
	qA = *(*float64)(unsafe.Add(a, uint32(aS)))
	iS = qA
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn4345(m, P)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	cV = 0
	goto aS
dT:
	m.StepsLeft = b - 1
	Fn4345(m, P)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	iT = float64(4.294967296e+09)
	ev = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), iT)), P)
	if base.F64_lt(ev, float64(0)) != 0 {
		goto dU
	}
	iU = ev
dV:
	cV = base.I32_trunc_sat_f64_u(iU)
	goto aS
dU:
	iU = base.F64_add(base.F64_ceil(ev), iT)
	goto dV
d:
	mN = *(*int32)(unsafe.Add(a, uint32(l0)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO)+56)) = bo
	c5 = 8439742
	c6 = 16
	gM = 0
	F = 5381
	n = gM
	aV = gM
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = c6 + aV
	if 8 <= uint32(gN) {
		goto dX
	}
	as = c5 - aV
	switch gN - 1 {
	case 0:
		goto dY
	case 1:
		gT = F
		db = as
		goto aT
	case 2:
		goto dZ
	case 3:
		gR = F
		c9 = as
		goto aU
	case 4:
		goto d0
	case 5:
		gP = F
		c7 = as
		goto aV
	case 6:
		goto d1
	default:
		dc = F
	}
d2:
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gX = gW + (m4|dc)<<2
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if gY == -1 {
		goto d4
	}
	bp = gY + gW
	m5 = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if m5 != dc|-2147483648 {
		goto z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if dd == 0 {
		goto z
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	if m6 != c6 {
		goto z
	}
	m.StepsLeft = b - 1
	m7 = Fn6131(m, dd+16, c5, c6)
	a = m.M
	b = m.StepsLeft
	if m7 == 0 {
		aW = bp
		goto aW
	}
z:
	gX = bp + 12
	goto d3
d5:
	if aU == 0 {
		bo = bm
		goto d
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if 6 < uint32(gL) {
		bo = bm
		goto d
	}
	if gL == 4 {
		goto d6
	}
	m.StepsLeft = b - 1
	mL = Fn4350(m, aU, 0)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	bo = mL
	goto d
dI:
	mr = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[83]))))
	ms = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[84]))))
	mt = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[85]))))
	mu = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))))
	mv = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))))
	mw = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[88]))))
	mx = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))))
	my = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))))
	Y = 33
	gA = 8
	E = mr + (ms+(mt+(mu+(mv+(mw+(mx+(my+E*Y)*Y)*Y)*Y)*Y)*Y)*Y)*Y
	l = l + gA
	aT = aT - gA
	goto dH
aX:
	mF = int32(*(*int8)(unsafe.Add(a, uint32(gH))))
	c3 = mF + gG*33
	goto dN
aL:
	mE = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	gG = mE + gF*33
	gH = c2 + 1
	goto aX
aY:
	mD = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	gF = mD + gE*33
	c2 = c1 + 1
	goto aL
aM:
	mC = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	gE = mC + gD*33
	c1 = c0 + 1
	goto aY
aZ:
	mB = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	gD = mB + gC*33
	c0 = cZ + 1
	goto aM
aN:
	mA = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	gC = mA + gB*33
	cZ = cY + 1
	goto aZ
dM:
	mz = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))))
	gB = mz + E*33
	cY = cW - aT + 1
	goto aN
dJ:
	gG = E
	gH = ar
	goto aX
dK:
	gE = E
	c1 = ar
	goto aY
dL:
	gC = E
	cZ = ar
	goto aZ
aO:
	goto d5
dP:
	aU = 0
	goto aO
d6:
	mK = *(*int32)(unsafe.Add(a, uint32(aU)))
	bo = mK
	goto d
e:
	nb = *(*int32)(unsafe.Add(a, uint32(l0)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc)+60)) = bq
	g0 = -1
	de = 8475156
	df = 17
	g1 = 0
	G = 5381
	o = g1
	aX = g1
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = df + aX
	if 8 <= uint32(g2) {
		goto d8
	}
	at = de - aX
	switch g2 - 1 {
	case 0:
		goto d9
	case 1:
		g8 = G
		dk = at
		goto a0
	case 2:
		goto ea
	case 3:
		g6 = G
		di = at
		goto a1
	case 4:
		goto eb
	case 5:
		g4 = G
		dg = at
		goto a2
	case 6:
		goto ec
	default:
		dl = G
	}
ed:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ns = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hc = hb + (ns|dl)<<2
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hd == -1 {
		goto ef
	}
	br = hd + hb
	nt = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if nt != dl|-2147483648 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if dm == 0 {
		goto A
	}
	nu = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	if nu != df {
		goto A
	}
	m.StepsLeft = b - 1
	nv = Fn6131(m, dm+16, de, df)
	a = m.M
	b = m.StepsLeft
	if nv == 0 {
		aY = br
		goto a3
	}
A:
	hc = br + 12
	goto ee
eg:
	if aW == 0 {
		bq = bm
		goto e
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	if 6 < uint32(gZ) {
		bq = bm
		goto e
	}
	if gZ == 4 {
		goto eh
	}
	m.StepsLeft = b - 1
	m9 = Fn4350(m, aW, 0)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	bq = m9
	goto e
dX:
	mP = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[91]))))
	mQ = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[92]))))
	mR = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))))
	mS = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[94]))))
	mT = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[95]))))
	mU = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))))
	mV = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[97]))))
	mW = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))))
	Z = 33
	gO = 8
	F = mP + (mQ+(mR+(mS+(mT+(mU+(mV+(mW+F*Z)*Z)*Z)*Z)*Z)*Z)*Z)*Z
	n = n + gO
	aV = aV - gO
	goto dW
a4:
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(gV))))
	dc = m3 + gU*33
	goto d2
aT:
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(db))))
	gU = m2 + gT*33
	gV = db + 1
	goto a4
a5:
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	gT = m1 + gS*33
	db = da + 1
	goto aT
aU:
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	gS = m0 + gR*33
	da = c9 + 1
	goto a5
a6:
	mZ = int32(*(*int8)(unsafe.Add(a, uint32(c8))))
	gR = mZ + gQ*33
	c9 = c8 + 1
	goto aU
aV:
	mY = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	gQ = mY + gP*33
	c8 = c7 + 1
	goto a6
d1:
	mX = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))))
	gP = mX + F*33
	c7 = c5 - aV + 1
	goto aV
dY:
	gU = F
	gV = as
	goto a4
dZ:
	gS = F
	da = as
	goto a5
d0:
	gQ = F
	c8 = as
	goto a6
aW:
	goto eg
d4:
	aW = 0
	goto aW
eh:
	m8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	bq = m8
	goto e
f:
	nz = *(*int32)(unsafe.Add(a, uint32(l0)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA)+64)) = bs
	bt = 0
	dn = 8401557
	do = 6
	H = 5381
	p = bt
	aZ = bt
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = do + aZ
	if 8 <= uint32(hf) {
		goto ej
	}
	au = dn - aZ
	switch hf - 1 {
	case 0:
		goto ek
	case 1:
		hl = H
		dt = au
		goto a7
	case 2:
		goto el
	case 3:
		hj = H
		dr = au
		goto a8
	case 4:
		goto em
	case 5:
		hh = H
		dp = au
		goto a9
	case 6:
		goto en
	default:
		du = H
	}
eo:
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hp = ho + (nQ|du)<<2
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if hq == -1 {
		goto eq
	}
	bu = hq + ho
	nR = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if nR != du|-2147483648 {
		goto B
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if dv == 0 {
		goto B
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if nS != do {
		goto B
	}
	m.StepsLeft = b - 1
	nT = Fn6131(m, dv+16, dn, do)
	a = m.M
	b = m.StepsLeft
	if nT == 0 {
		a0 = bu
		goto ba
	}
B:
	hp = bu + 12
	goto ep
er:
	if aY == 0 {
		bs = g0
		goto f
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if 6 < uint32(he) {
		bs = g0
		goto f
	}
	if he == 4 {
		goto es
	}
	m.StepsLeft = b - 1
	nx = Fn4350(m, aY, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	bs = nx
	goto f
d8:
	nd = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[99]))))
	ne = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[100]))))
	nf = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[101]))))
	ng = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[102]))))
	nh = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[103]))))
	ni = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[104]))))
	nj = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[105]))))
	nk = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[106]))))
	aa = 33
	g3 = 8
	G = nd + (ne+(nf+(ng+(nh+(ni+(nj+(nk+G*aa)*aa)*aa)*aa)*aa)*aa)*aa)*aa
	o = o + g3
	aX = aX - g3
	goto d7
bb:
	nr = int32(*(*int8)(unsafe.Add(a, uint32(ha))))
	dl = nr + g9*33
	goto ed
a0:
	nq = int32(*(*int8)(unsafe.Add(a, uint32(dk))))
	g9 = nq + g8*33
	ha = dk + 1
	goto bb
bc:
	np = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	g8 = np + g7*33
	dk = dj + 1
	goto a0
a1:
	no = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	g7 = no + g6*33
	dj = di + 1
	goto bc
bd:
	nn = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	g6 = nn + g5*33
	di = dh + 1
	goto a1
a2:
	nm = int32(*(*int8)(unsafe.Add(a, uint32(dg))))
	g5 = nm + g4*33
	dh = dg + 1
	goto bd
ec:
	nl = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[106]))))
	g4 = nl + G*33
	dg = de - aX + 1
	goto a2
d9:
	g9 = G
	ha = at
	goto bb
ea:
	g7 = G
	dj = at
	goto bc
eb:
	g5 = G
	dh = at
	goto bd
a3:
	goto er
ef:
	aY = 0
	goto a3
es:
	nw = *(*int32)(unsafe.Add(a, uint32(aY)))
	bs = nw
	goto f
g:
	nX = *(*int32)(unsafe.Add(a, uint32(l0)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY)+68)) = bv
	dw = 8411500
	dx = 4
	hs = 0
	I = 5381
	q = hs
	a1 = hs
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = dx + a1
	if 8 <= uint32(ht) {
		goto eu
	}
	av = dw - a1
	switch ht - 1 {
	case 0:
		goto ev
	case 1:
		hz = I
		dC = av
		goto be
	case 2:
		goto ew
	case 3:
		hx = I
		dA = av
		goto bf
	case 4:
		goto ex
	case 5:
		hv = I
		dy = av
		goto bg
	case 6:
		goto ey
	default:
		dD = I
	}
ez:
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	oe = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hD = hC + (oe|dD)<<2
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	if hE == -1 {
		goto eB
	}
	bw = hE + hC
	of = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if of != dD|-2147483648 {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if dE == 0 {
		goto C
	}
	og = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	if og != dx {
		goto C
	}
	m.StepsLeft = b - 1
	oh = Fn6131(m, dE+16, dw, dx)
	a = m.M
	b = m.StepsLeft
	if oh == 0 {
		a2 = bw
		goto bh
	}
C:
	hD = bw + 12
	goto eA
eC:
	if a0 == 0 {
		bv = bt
		goto g
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if 6 < uint32(hr) {
		bv = bt
		goto g
	}
	if hr == 4 {
		goto eD
	}
	m.StepsLeft = b - 1
	nV = Fn4350(m, a0, 0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	bv = nV
	goto g
ej:
	nB = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[107]))))
	nC = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[108]))))
	nD = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[109]))))
	nE = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))))
	nF = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[111]))))
	nG = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[112]))))
	nH = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[113]))))
	nI = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[114]))))
	ab = 33
	hg = 8
	H = nB + (nC+(nD+(nE+(nF+(nG+(nH+(nI+H*ab)*ab)*ab)*ab)*ab)*ab)*ab)*ab
	p = p + hg
	aZ = aZ - hg
	goto ei
bi:
	nP = int32(*(*int8)(unsafe.Add(a, uint32(hn))))
	du = nP + hm*33
	goto eo
a7:
	nO = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	hm = nO + hl*33
	hn = dt + 1
	goto bi
bj:
	nN = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	hl = nN + hk*33
	dt = ds + 1
	goto a7
a8:
	nM = int32(*(*int8)(unsafe.Add(a, uint32(dr))))
	hk = nM + hj*33
	ds = dr + 1
	goto bj
bk:
	nL = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	hj = nL + hi*33
	dr = dq + 1
	goto a8
a9:
	nK = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	hi = nK + hh*33
	dq = dp + 1
	goto bk
en:
	nJ = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[114]))))
	hh = nJ + H*33
	dp = dn - aZ + 1
	goto a9
ek:
	hm = H
	hn = au
	goto bi
el:
	hk = H
	ds = au
	goto bj
em:
	hi = H
	dq = au
	goto bk
ba:
	goto eC
eq:
	a0 = 0
	goto ba
eD:
	nU = *(*int32)(unsafe.Add(a, uint32(a0)))
	bv = nU
	goto g
b:
	bx = 0
	dG = 8483145
	dH = 12
	J = 5381
	r = bx
	a3 = bx
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = dH + a3
	if 8 <= uint32(hI) {
		goto eF
	}
	ax = dG - a3
	switch hI - 1 {
	case 0:
		goto eG
	case 1:
		hO = J
		dM = ax
		goto bl
	case 2:
		goto eH
	case 3:
		hM = J
		dK = ax
		goto bm
	case 4:
		goto eI
	case 5:
		hK = J
		dI = ax
		goto bn
	case 6:
		goto eJ
	default:
		dN = J
	}
eK:
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hS = hR + (oJ|dN)<<2
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if hT == -1 {
		goto eM
	}
	by = hT + hR
	oK = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if oK != dN|-2147483648 {
		goto D
	}
	dO = *(*int32)(unsafe.Add(a, uint32(by)+20))
	if dO == 0 {
		goto D
	}
	oL = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if oL != dH {
		goto D
	}
	m.StepsLeft = b - 1
	oM = Fn6131(m, dO+16, dG, dH)
	a = m.M
	b = m.StepsLeft
	if oM == 0 {
		a4 = by
		goto bo
	}
D:
	hS = by + 12
	goto eL
bp:
	os = *(*int32)(unsafe.Add(a, uint32(l0)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int64)(unsafe.Add(a, uint32(ot)+72)) = -1
	goto b
eN:
	if a2 == 0 {
		goto bp
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if dF == 2 {
		goto eO
	}
	if 6 < uint32(dF) {
		goto bp
	}
	if dF == 6 {
		goto eP
	}
	m.StepsLeft = b - 1
	hF = Fn4361(m, a2)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	aw = hF
	hG = hF
eQ:
	m.StepsLeft = b - 1
	qy = Fn6126(m, hG+16)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(l0)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int64)(unsafe.Add(a, uint32(oo)+72)) = qy
	if aw == 0 {
		goto b
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if op&64 != 0 {
		goto b
	}
	oq = *(*int32)(unsafe.Add(a, uint32(aw)))
	hH = oq - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hH
	if hH != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, aw)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto b
eu:
	nZ = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[115]))))
	n0 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))))
	n1 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[117]))))
	n2 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))))
	n3 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[119]))))
	n4 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[120]))))
	n5 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[121]))))
	n6 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))))
	ac = 33
	hu = 8
	I = nZ + (n0+(n1+(n2+(n3+(n4+(n5+(n6+I*ac)*ac)*ac)*ac)*ac)*ac)*ac)*ac
	q = q + hu
	a1 = a1 - hu
	goto et
bq:
	od = int32(*(*int8)(unsafe.Add(a, uint32(hB))))
	dD = od + hA*33
	goto ez
be:
	oc = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	hA = oc + hz*33
	hB = dC + 1
	goto bq
br:
	ob = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	hz = ob + hy*33
	dC = dB + 1
	goto be
bf:
	oa = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	hy = oa + hx*33
	dB = dA + 1
	goto br
bs:
	n9 = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	hx = n9 + hw*33
	dA = dz + 1
	goto bf
bg:
	n8 = int32(*(*int8)(unsafe.Add(a, uint32(dy))))
	hw = n8 + hv*33
	dz = dy + 1
	goto bs
ey:
	n7 = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))))
	hv = n7 + I*33
	dy = dw - a1 + 1
	goto bg
ev:
	hA = I
	hB = av
	goto bq
ew:
	hy = I
	dB = av
	goto br
ex:
	hw = I
	dz = av
	goto bs
bh:
	goto eN
eB:
	a2 = 0
	goto bh
eO:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int64)(unsafe.Add(a, uint32(oj)+72)) = -9999999
	goto b
eP:
	ok = *(*int32)(unsafe.Add(a, uint32(a2)))
	aw = 0
	hG = ok
	goto eQ
h:
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR)+80)) = bz
	dP = 8402690
	dQ = 14
	hV = 0
	K = 5381
	s = hV
	a5 = hV
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = dQ + a5
	if 8 <= uint32(hW) {
		goto eS
	}
	ay = dP - a5
	switch hW - 1 {
	case 0:
		goto eT
	case 1:
		h2 = K
		dV = ay
		goto bt
	case 2:
		goto eU
	case 3:
		h0 = K
		dT = ay
		goto bu
	case 4:
		goto eV
	case 5:
		hY = K
		dR = ay
		goto bv
	case 6:
		goto eW
	default:
		dW = K
	}
eX:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h6 = h5 + (o7|dW)<<2
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if h7 == -1 {
		goto eZ
	}
	bA = h7 + h5
	o8 = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if o8 != dW|-2147483648 {
		goto E
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if dX == 0 {
		goto E
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	if o9 != dQ {
		goto E
	}
	m.StepsLeft = b - 1
	pa = Fn6131(m, dX+16, dP, dQ)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		a6 = bA
		goto bw
	}
E:
	h6 = bA + 12
	goto eY
e0:
	if a4 == 0 {
		bz = bx
		goto h
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if 6 < uint32(hU) {
		bz = bx
		goto h
	}
	if hU == 4 {
		goto e1
	}
	m.StepsLeft = b - 1
	oO = Fn4350(m, a4, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	bz = oO
	goto h
eF:
	ou = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[123]))))
	ov = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[124]))))
	ow = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[125]))))
	ox = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[126]))))
	oy = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[127]))))
	oz = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[128]))))
	oA = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[129]))))
	oB = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[130]))))
	ad = 33
	hJ = 8
	J = ou + (ov+(ow+(ox+(oy+(oz+(oA+(oB+J*ad)*ad)*ad)*ad)*ad)*ad)*ad)*ad
	r = r + hJ
	a3 = a3 - hJ
	goto eE
bx:
	oI = int32(*(*int8)(unsafe.Add(a, uint32(hQ))))
	dN = oI + hP*33
	goto eK
bl:
	oH = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	hP = oH + hO*33
	hQ = dM + 1
	goto bx
by:
	oG = int32(*(*int8)(unsafe.Add(a, uint32(dL))))
	hO = oG + hN*33
	dM = dL + 1
	goto bl
bm:
	oF = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	hN = oF + hM*33
	dL = dK + 1
	goto by
bz:
	oE = int32(*(*int8)(unsafe.Add(a, uint32(dJ))))
	hM = oE + hL*33
	dK = dJ + 1
	goto bm
bn:
	oD = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	hL = oD + hK*33
	dJ = dI + 1
	goto bz
eJ:
	oC = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[130]))))
	hK = oC + J*33
	dI = dG - a3 + 1
	goto bn
eG:
	hP = J
	hQ = ax
	goto bx
eH:
	hN = J
	dL = ax
	goto by
eI:
	hL = J
	dJ = ax
	goto bz
bo:
	goto e0
eM:
	a4 = 0
	goto bo
e1:
	oN = *(*int32)(unsafe.Add(a, uint32(a4)))
	bz = oN
	goto h
c:
	aA = 0
	dY = 8477484
	dZ = 21
	L = 5381
	t = aA
	a7 = aA
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = dZ + a7
	if 8 <= uint32(ic) {
		goto e3
	}
	aB = dY - a7
	switch ic - 1 {
	case 0:
		goto e4
	case 1:
		ij = L
		d4 = aB
		goto bA
	case 2:
		goto e5
	case 3:
		ih = L
		d2 = aB
		goto bB
	case 4:
		goto e6
	case 5:
		ie = L
		d0 = aB
		goto bC
	case 6:
		goto e7
	default:
		d5 = L
	}
e8:
	im = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	in = im + (pA|d5)<<2
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	if io == -1 {
		goto fa
	}
	bB = io + im
	pB = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if pB != d5|-2147483648 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if d6 == 0 {
		goto F
	}
	pC = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	if pC != dZ {
		goto F
	}
	m.StepsLeft = b - 1
	pD = Fn6131(m, d6+16, dY, dZ)
	a = m.M
	b = m.StepsLeft
	if pD == 0 {
		a8 = bB
		goto bD
	}
F:
	in = bB + 12
	goto e9
bE:
	pj = *(*int32)(unsafe.Add(a, uint32(l0)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int64)(unsafe.Add(a, uint32(pk)+88)) = -1
	goto c
fb:
	if a6 == 0 {
		goto bE
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if 6 < uint32(h8) {
		goto bE
	}
	if h8 == 6 {
		goto fc
	}
	m.StepsLeft = b - 1
	h9 = Fn4361(m, a6)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	az = h9
	ia = h9
fd:
	m.StepsLeft = b - 1
	qz = Fn6126(m, ia+16)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l0)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int64)(unsafe.Add(a, uint32(pf)+88)) = qz
	if az == 0 {
		goto c
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if pg&64 != 0 {
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(az)))
	ib = ph - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = ib
	if ib != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, az)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	goto c
eS:
	oS = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[131]))))
	oT = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[132]))))
	oU = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[133]))))
	oV = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[134]))))
	oW = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[135]))))
	oX = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[136]))))
	oY = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[137]))))
	oZ = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[138]))))
	ae = 33
	hX = 8
	K = oS + (oT+(oU+(oV+(oW+(oX+(oY+(oZ+K*ae)*ae)*ae)*ae)*ae)*ae)*ae)*ae
	s = s + hX
	a5 = a5 - hX
	goto eR
bF:
	o6 = int32(*(*int8)(unsafe.Add(a, uint32(h4))))
	dW = o6 + h3*33
	goto eX
bt:
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	h3 = o5 + h2*33
	h4 = dV + 1
	goto bF
bG:
	o4 = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	h2 = o4 + h1*33
	dV = dU + 1
	goto bt
bu:
	o3 = int32(*(*int8)(unsafe.Add(a, uint32(dT))))
	h1 = o3 + h0*33
	dU = dT + 1
	goto bG
bH:
	o2 = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	h0 = o2 + hZ*33
	dT = dS + 1
	goto bu
bv:
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(dR))))
	hZ = o1 + hY*33
	dS = dR + 1
	goto bH
eW:
	o0 = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[138]))))
	hY = o0 + K*33
	dR = dP - a5 + 1
	goto bv
eT:
	h3 = K
	h4 = ay
	goto bF
eU:
	h1 = K
	dU = ay
	goto bG
eV:
	hZ = K
	dS = ay
	goto bH
bw:
	goto fb
eZ:
	a6 = 0
	goto bw
fc:
	pb = *(*int32)(unsafe.Add(a, uint32(a6)))
	az = 0
	ia = pb
	goto fd
i:
	pH = *(*int32)(unsafe.Add(a, uint32(l0)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI)+96)) = bC
	d7 = 8477506
	d8 = 21
	iq = 0
	N = 5381
	u = iq
	a9 = iq
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = d8 + a9
	if 8 <= uint32(ir) {
		goto ff
	}
	aC = d7 - a9
	switch ir - 1 {
	case 0:
		goto fg
	case 1:
		ix = N
		ed = aC
		goto bI
	case 2:
		goto fh
	case 3:
		iv = N
		eb = aC
		goto bJ
	case 4:
		goto fi
	case 5:
		it = N
		d9 = aC
		goto bK
	case 6:
		goto fj
	default:
		ee = N
	}
fk:
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	pY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iB = iA + (pY|ee)<<2
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	if iC == -1 {
		goto fm
	}
	bD = iC + iA
	pZ = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if pZ != ee|-2147483648 {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if ef == 0 {
		goto G
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if p0 != d8 {
		goto G
	}
	m.StepsLeft = b - 1
	p1 = Fn6131(m, ef+16, d7, d8)
	a = m.M
	b = m.StepsLeft
	if p1 == 0 {
		ba = bD
		goto bL
	}
G:
	iB = bD + 12
	goto fl
fn:
	if a8 == 0 {
		bC = aA
		goto i
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if 6 < uint32(ip) {
		bC = aA
		goto i
	}
	if ip == 4 {
		goto fo
	}
	m.StepsLeft = b - 1
	pF = Fn4350(m, a8, 0)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	bC = pF
	goto i
e3:
	pl = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[139]))))
	pm = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[140]))))
	pn = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[141]))))
	po = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[142]))))
	pp = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[143]))))
	pq = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[144]))))
	pr = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[145]))))
	ps = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[146]))))
	af = 33
	id = 8
	L = pl + (pm+(pn+(po+(pp+(pq+(pr+(ps+L*af)*af)*af)*af)*af)*af)*af)*af
	t = t + id
	a7 = a7 - id
	goto e2
bM:
	pz = int32(*(*int8)(unsafe.Add(a, uint32(il))))
	d5 = pz + ik*33
	goto e8
bA:
	py = int32(*(*int8)(unsafe.Add(a, uint32(d4))))
	ik = py + ij*33
	il = d4 + 1
	goto bM
bN:
	px = int32(*(*int8)(unsafe.Add(a, uint32(d3))))
	ij = px + ii*33
	d4 = d3 + 1
	goto bA
bB:
	pw = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	ii = pw + ih*33
	d3 = d2 + 1
	goto bN
bO:
	pv = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	ih = pv + ig*33
	d2 = d1 + 1
	goto bB
bC:
	pu = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	ig = pu + ie*33
	d1 = d0 + 1
	goto bO
e7:
	pt = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[146]))))
	ie = pt + L*33
	d0 = dY - a7 + 1
	goto bC
e4:
	ik = L
	il = aB
	goto bM
e5:
	ii = L
	d3 = aB
	goto bN
e6:
	ig = L
	d1 = aB
	goto bO
bD:
	goto fn
fa:
	a8 = 0
	goto bD
fo:
	pE = *(*int32)(unsafe.Add(a, uint32(a8)))
	bC = pE
	goto i
j:
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p6)+100)) = bE
	eg = 8464206
	eh = 13
	iE = 0
	O = 5381
	v = iE
	bb = iE
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = eh + bb
	if 8 <= uint32(iF) {
		goto fq
	}
	aD = eg - bb
	switch iF - 1 {
	case 0:
		goto fr
	case 1:
		iL = O
		em = aD
		goto bP
	case 2:
		goto fs
	case 3:
		iJ = O
		ek = aD
		goto bQ
	case 4:
		goto ft
	case 5:
		iH = O
		ei = aD
		goto bR
	case 6:
		goto fu
	default:
		en = O
	}
fv:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	qm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iP = iO + (qm|en)<<2
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	if iQ == -1 {
		goto fx
	}
	bF = iQ + iO
	qn = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if qn != en|-2147483648 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if eo == 0 {
		goto H
	}
	qo = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if qo != eh {
		goto H
	}
	m.StepsLeft = b - 1
	qp = Fn6131(m, eo+16, eg, eh)
	a = m.M
	b = m.StepsLeft
	if qp == 0 {
		bc = bF
		goto bS
	}
H:
	iP = bF + 12
	goto fw
fy:
	if ba == 0 {
		bE = aA
		goto j
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	if 6 < uint32(iD) {
		bE = aA
		goto j
	}
	if iD == 4 {
		goto fz
	}
	m.StepsLeft = b - 1
	p3 = Fn4350(m, ba, 0)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	bE = p3
	goto j
ff:
	pJ = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[147]))))
	pK = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[148]))))
	pL = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[149]))))
	pM = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[150]))))
	pN = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[151]))))
	pO = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[152]))))
	pP = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[153]))))
	pQ = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[154]))))
	ag = 33
	is = 8
	N = pJ + (pK+(pL+(pM+(pN+(pO+(pP+(pQ+N*ag)*ag)*ag)*ag)*ag)*ag)*ag)*ag
	u = u + is
	a9 = a9 - is
	goto fe
bT:
	pX = int32(*(*int8)(unsafe.Add(a, uint32(iz))))
	ee = pX + iy*33
	goto fk
bI:
	pW = int32(*(*int8)(unsafe.Add(a, uint32(ed))))
	iy = pW + ix*33
	iz = ed + 1
	goto bT
bU:
	pV = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	ix = pV + iw*33
	ed = ec + 1
	goto bI
bJ:
	pU = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	iw = pU + iv*33
	ec = eb + 1
	goto bU
bV:
	pT = int32(*(*int8)(unsafe.Add(a, uint32(ea))))
	iv = pT + iu*33
	eb = ea + 1
	goto bJ
bK:
	pS = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	iu = pS + it*33
	ea = d9 + 1
	goto bV
fj:
	pR = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[154]))))
	it = pR + N*33
	d9 = d7 - a9 + 1
	goto bK
fg:
	iy = N
	iz = aC
	goto bT
fh:
	iw = N
	ec = aC
	goto bU
fi:
	iu = N
	ea = aC
	goto bV
bL:
	goto fy
fm:
	ba = 0
	goto bL
fz:
	p2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bE = p2
	goto j
fA:
	qq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qq)+4)) = 1
	if bc != 0 {
		goto fB
	}
fC:
	qw = *(*int32)(unsafe.Add(a, uint32(l0)))
	qx = 1
	*(*uint8)(unsafe.Add(a, uint32(qw)+8)) = uint8(qx)
	goto M
fq:
	p7 = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[155]))))
	p8 = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[156]))))
	p9 = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[157]))))
	qa = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[158]))))
	qb = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[159]))))
	qc = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[160]))))
	qd = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[161]))))
	qe = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[162]))))
	ah = 33
	iG = 8
	O = p7 + (p8+(p9+(qa+(qb+(qc+(qd+(qe+O*ah)*ah)*ah)*ah)*ah)*ah)*ah)*ah
	v = v + iG
	bb = bb - iG
	goto fp
bW:
	ql = int32(*(*int8)(unsafe.Add(a, uint32(iN))))
	en = ql + iM*33
	goto fv
bP:
	qk = int32(*(*int8)(unsafe.Add(a, uint32(em))))
	iM = qk + iL*33
	iN = em + 1
	goto bW
bX:
	qj = int32(*(*int8)(unsafe.Add(a, uint32(el))))
	iL = qj + iK*33
	em = el + 1
	goto bP
bQ:
	qi = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	iK = qi + iJ*33
	el = ek + 1
	goto bX
bY:
	qh = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	iJ = qh + iI*33
	ek = ej + 1
	goto bQ
bR:
	qg = int32(*(*int8)(unsafe.Add(a, uint32(ei))))
	iI = qg + iH*33
	ej = ei + 1
	goto bY
fu:
	qf = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[162]))))
	iH = qf + O*33
	ei = eg - bb + 1
	goto bR
fr:
	iM = O
	iN = aD
	goto bW
fs:
	iK = O
	el = aD
	goto bX
ft:
	iI = O
	ej = aD
	goto bY
bS:
	goto fA
fx:
	bc = 0
	goto bS
fB:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if qr == 4 {
		goto fD
	}
	m.StepsLeft = b - 1
	qt = Fn4350(m, bc, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	iR = qt
fE:
	qv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qv)+4)) = iR
	goto fC
fD:
	qs = *(*int32)(unsafe.Add(a, uint32(bc)))
	iR = qs
	goto fE
}
func Fn1034(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aI, A, v, aJ, H, aK, I, j, B, C, aL, V, W, aM, X int32
	var J, aN, aO, aP, aQ, Y, D, aR, aS, aT, e, Z, aU, aV, f, w int32
	var aW, aX, aY, aZ, aa, a0, a1, a2, E, K, a3, a4, a5, ab, a6, a7 int32
	var a8, a9, ba, bb, ac, bc, g, bd, be, bf, ad, bg, ae, bh, L, o int32
	var x, p, af, ag, bi, q, N, bj, bk, bl, ah, ai, aj, ak, d, bm int32
	var bn, bo, bp, O, k, al, am, bq, l, h, br, an, bs, ao, ap, bt int32
	var y, bu, bv, bw, bx, by, bz, bA, bB, aq, bC, ar, bD, bE, bF, bG int32
	var bH, bI, as, at, bJ, bK, c, P, Q, R, n, au, bL, bM, bN, bO int32
	var bP, bQ, av, bR, aw, bS, r, z, S, s, ax, ay, bT, t, T, bU int32
	var bV, bW, az, aA, aB, aC, bX, bY, i, U, aD, bZ, b0, F, aE, aF int32
	var aG, b1, u, b2, aH, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd int64
	_, _, _ = bH, b4, b6
	G = 0
	aI = m.G0
	A = aI - 16
	m.G0 = A
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aJ&8 != 0 {
		goto p
	}
	if v != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
b:
	m.G0 = A + 16
	m.StepsLeft = b
	return
p:
	H = 0
	m.StepsLeft = b - 1
	Fn2807(m, 11, v, H, H, H)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
q:
	I = l0 + 48
	j = I
	B = G
	C = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != v {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	if v != 2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aU == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if aV != 0 {
		goto c
	}
	f = e
	w = I
u:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aW&4 != 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	E = a1 + 20
	K = a2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if ab&65280 == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a6 + 1
	goto b
s:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if aL == 7 {
		aS = *(*int32)(unsafe.Add(a, uint32(j)))
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+24))
		j = j + 16
		B = aT + B
		C = C + 1
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if V == 10 {
		goto y
	}
	X = j
	J = V
z:
	switch J {
	case 0:
		Y = 8464064
		goto h
	default:
	case 2:
		goto A
	case 3:
		goto B
	case 8:
		goto C
	}
	m.StepsLeft = b - 1
	aQ = Fn2802(m, J)
	a = m.M
	b = m.StepsLeft
	D = aQ
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	m.StepsLeft = b - 1
	Fn2809(m, C+1, 8457245, A)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	X = W + 8
	J = aM
	goto z
h:
	D = Y
	goto d
B:
	Y = 8477836
	goto h
A:
	D = 8481809
	goto d
C:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	D = aP + 16
	goto d
c:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7&4 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	d = Fn4431(m, B)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn4435(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = bo * 24
	k = bp
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto F
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if al == 0 {
		goto i
	}
	if al != 10 {
		l = k
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	if bq != 1 {
		l = k
		goto j
	}
	l = am + 8
j:
	h = *(*int32)(unsafe.Add(a, uint32(k+20)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if br != 0 {
		goto G
	}
H:
	if h != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bH = Fn4466(m, d, l)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
i:
	as = 24
	O = O - as
	k = k + as
	goto E
t:
	f = Z
	w = l0 - -64
	goto u
v:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aX != aY {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if aa&65280 == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
	goto b
x:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E-12))))
	if a3 != 0 {
		goto J
	}
K:
	E = E + 24
	K = K - 1
	goto w
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a4 == 0 {
		goto c
	}
	goto K
e:
	Q = v - 1
	R = l0 - -64
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto M
	}
	if P == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = o
	at = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = at
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	bK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bK + (o - bJ)
	c = g
	P = at
	goto e
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a8 != a9 {
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if ba == 0 {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bb&192 != 0 {
		goto f
	}
	ac = 1
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc == ac {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		c = e
		P = ac
		goto e
	}
f:
	m.StepsLeft = b - 1
	g = Fn4431(m, B)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b - 1
	Fn4434(m, g)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = 4
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = bf << (uint(ad) % 32)
	o = ae
	x = bg + ae<<(uint(ad)%32)
	p = bh
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto N
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if af != 10 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bi != 1 {
		q = p
		goto k
	}
	q = ag + 8
k:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bj != 0 {
		goto Q
	}
	ah = N
R:
	cb = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	ai = o + 1
	aj = x + 16
S:
	ak = 16
	L = L - ak
	o = ai
	x = aj
	p = p + ak
	goto O
P:
	if af != 0 {
		q = p
		goto k
	}
	ai = o
	aj = x
	goto S
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bk + 1
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = bl
	goto R
F:
	c = d
	P = G
	goto e
G:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + 1
	goto H
I:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao + 1
	cc = *(*int64)(unsafe.Add(a, uint32(l)))
	ap = ao * 24
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = ap + bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(y))) = cc
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bv&64 != 0 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw & -17
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bx&64 == 0 {
		goto U
	}
V:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bz == 0 {
		bA = *(*int32)(unsafe.Add(a, uint32(h)+12))
		m.StepsLeft = b - 1
		bB = Fn4510(m, h+16, bA)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = bB
	}
T:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = h
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aq
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = (aq | bC) << 2
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(ar+bD)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bF+ar))) = ap
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bG + 1
	goto i
U:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
	goto V
M:
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	au = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bL&4 == au {
		goto l
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bM&4 == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn4441(m, c, bN+bO, 1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	av = 4
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	r = bS
	z = bR + aw<<(uint(av)%32)
	S = bQ << (uint(av) % 32)
	s = aw
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto X
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if ax != 0 {
		goto Y
	}
	aA = z
	aB = s
Z:
	aC = 16
	r = r + aC
	z = aA
	S = S - aC
	s = aB
	goto W
m:
	Q = Q - 1
	R = R + 16
	goto L
X:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b9 + (s - b8)
	goto m
l:
	bX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i = bY
	U = bX
	aD = au
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto m
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bZ&4 != 0 {
		goto ab
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = b0
	aE = i + 24
ac:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aF != 10 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b1 != 1 {
		u = i
		goto n
	}
	u = aG + 8
n:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if b2 != 0 {
		goto ae
	}
af:
	if F != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	b6 = Fn4466(m, c, u)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
g:
	i = aE
	U = U - 1
	aD = F
	goto aa
Y:
	if ax != 10 {
		t = r
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bT != 1 {
		t = r
		goto o
	}
	t = ay + 8
o:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if bU != 0 {
		goto ah
	}
	az = T
ai:
	cd = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	aA = z + 16
	aB = s + 1
	goto Z
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bV + 1
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	az = bW
	goto ai
ab:
	F = aD
	aE = i + 16
	goto ac
ad:
	if aF != 0 {
		u = i
		goto n
	}
	goto g
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3 + 1
	goto af
ag:
	m.StepsLeft = b - 1
	b4 = Fn4453(m, c, F, u)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1084(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bv, c, h, as, bw, bx, at, N, by, e, bz, au, av, bA, aw int32
	var O, bB, bC, bD, bE, ax, v, bF, i, bG, P, Q, ay, w, bH, az int32
	var aA, bI, aB, R, bJ, bK, bL, bM, aC, x, bN, bO, bP, bQ, p, S int32
	var T, U, aD, y, bR, aE, aF, bS, aG, V, bT, bU, bV, bW, aH, z int32
	var bX, aI, bY, aJ, bZ, l, A, W, q, r, b0, aK, aL, b1, aM, X int32
	var b2, b3, b4, b5, aN, B, b6, Y, b7, b8, b9, s, Z, aO, aP, aQ int32
	var ca, cb, d, C, aa, cc, ab, ac, ad, aR, aS, aT, ae, aU, af, cd int32
	var ce, aV, cf, cg, ch, aW, ci, cj, ck, aX, cl, ag, cm, aY, cn, aZ int32
	var j, D, E, co, a0, a1, cp, a2, ah, cq, cr, cs, ct, a3, F, cu int32
	var cv, cw, cx, a4, cy, a5, cz, G, ai, cA, cB, cC, t, aj, a6, a7 int32
	var cD, cE, n, a8, cF, cG, cH, cI, a9, cJ, cK, cL, cM, cN, ak, cO int32
	var cP, ba, H, f, al, bb, bc, cQ, cR, cS, bd, I, be, bf, bg, bh int32
	var cT, cU, cV, o, g, bi, cW, cX, am, an, cY, bj, ao, bk, J, K int32
	var cZ, bl, c0, c1, bm, ap, bn, aq, bo, bp, c2, c3, c4, c5, k, c6 int32
	var c7, u, bq, ar, c8, br, c9, bs, bt, da, db, bu, dc int32
	_, _ = cF, cW
	L = 0
	bv = m.G0
	c = bv - 144
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == L {
		goto B
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bx&8 == 0 {
		goto C
	}
	at = 11
D:
	N = 0
	m.StepsLeft = b - 1
	Fn2807(m, at, h, N, N, N)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
C:
	e = l0 + 48
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz != 7 {
		goto E
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	switch bG {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	j = l0 - -64
	D = L
	E = 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != h {
		goto I
	}
	if D == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	a5 = 0
	m.StepsLeft = b - 1
	Fn4429(m, c+100, D, a5, a5)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	G = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != h {
		goto L
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+24))
	m.StepsLeft = b - 1
	cM = Fn4431(m, cL)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cM
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	cO = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	ba = 0
	H = ba
	f = cP
	al = cO
	bb = ba
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = c + 100
	if al != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn4476(m, c+100)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
B:
	as = 1
	m.StepsLeft = b - 1
	Fn2806(m, as, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw == 0 {
		at = as
		goto D
	}
a:
	m.StepsLeft = b
	return
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au == 10 {
		goto O
	}
	aw = e
	O = au
P:
	switch O {
	case 0:
		ax = 8464064
		goto m
	default:
	case 2:
		goto Q
	case 3:
		goto R
	case 8:
		goto S
	}
	m.StepsLeft = b - 1
	bE = Fn2802(m, O)
	a = m.M
	b = m.StepsLeft
	v = bE
g:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8457245, c - -64)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
O:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	aw = av + 8
	O = bA
	goto P
m:
	v = ax
	goto g
R:
	ax = 8477836
	goto m
Q:
	v = 8481809
	goto g
S:
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	v = bD + 16
	goto g
G:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	p = bP
	S = bQ
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto U
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if aI == 6 {
		goto V
	}
	if aI != 0 {
		goto W
	}
	p = p + (bO<<1&8 ^ 24)
	S = S - 1
	goto T
F:
	P = 1
	Q = e
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == h {
		goto Y
	}
	ay = P + 1
	w = Q + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Q+24))))
	if bH == 7 {
		P = ay
		Q = w
		goto X
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if az == 10 {
		goto Z
	}
	aB = w
	R = az
aa:
	switch R {
	case 0:
		aC = 8464064
		goto n
	default:
	case 2:
		goto ab
	case 3:
		goto ac
	case 8:
		goto ad
	}
	m.StepsLeft = b - 1
	bM = Fn2802(m, R)
	a = m.M
	b = m.StepsLeft
	x = bM
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	m.StepsLeft = b - 1
	Fn2809(m, ay, 8457245, c+16)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	aB = aA + 8
	R = bI
	goto aa
n:
	x = aC
	goto h
ac:
	aC = 8477836
	goto n
ab:
	x = 8481809
	goto h
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	x = bL + 16
	goto h
o:
	W = 0
	q = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != h {
		goto af
	}
	if l == 0 {
		goto i
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cj&64 != 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = ck - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
i:
	if W != 0 {
		goto ag
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	if aY&65280 == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cn + 1
	goto b
W:
	m.StepsLeft = b - 1
	aJ = Fn4361(m, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	l = aJ
	A = aJ
	goto o
V:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	l = L
	A = bY
	goto o
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
U:
	T = 1
	U = e
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == h {
		goto ah
	}
	aD = T + 1
	y = U + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(U+24))))
	if bR == 7 {
		T = aD
		U = y
		goto ai
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aE == 10 {
		goto aj
	}
	aG = y
	V = aE
ak:
	switch V {
	case 0:
		aH = 8464064
		goto p
	default:
	case 2:
		goto al
	case 3:
		goto am
	case 8:
		goto an
	}
	m.StepsLeft = b - 1
	bW = Fn2802(m, V)
	a = m.M
	b = m.StepsLeft
	z = bW
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	m.StepsLeft = b - 1
	Fn2809(m, aD, 8457245, c+32)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	aG = aF + 8
	V = bS
	goto ak
p:
	z = aH
	goto j
am:
	aH = 8477836
	goto p
al:
	z = 8481809
	goto j
an:
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	z = bV + 16
	goto j
q:
	W = aZ
	q = q + 1
	goto ae
c:
	aZ = 1
	goto q
af:
	r = e + q<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b0 != 7 {
		goto ao
	}
	if W != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	s = b8
	Z = b9
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if Z == aO {
		aZ = aO
		goto q
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aP != 6 {
		goto aq
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	d = 0
	C = cb
ar:
	if A != C {
		goto as
	}
at:
	if d == 0 {
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cd&64 != 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = ce - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
ao:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aK == 10 {
		goto au
	}
	aM = r
	X = aK
av:
	switch X {
	case 0:
		aN = 8464064
		goto r
	default:
	case 2:
		goto aw
	case 3:
		goto ax
	case 8:
		goto ay
	}
	m.StepsLeft = b - 1
	b5 = Fn2802(m, X)
	a = m.M
	b = m.StepsLeft
	B = b5
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	m.StepsLeft = b - 1
	Fn2809(m, q+1, 8457245, c+48)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
au:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	aM = aL + 8
	X = b1
	goto av
r:
	B = aN
	goto k
ax:
	aN = 8477836
	goto r
aw:
	B = 8481809
	goto k
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	B = b4 + 16
	goto k
d:
	s = s + (b7<<1&8 ^ 24)
	Z = Z - 1
	goto ap
s:
	if d == 0 {
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cg&64 != 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = ch - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto d
aq:
	if aP == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn4361(m, s)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = aQ
	C = aQ
	goto ar
as:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aa != cc {
		goto s
	}
	ab = 0
	if aa == ab {
		af = ab
		goto t
	}
	ac = A + 16
	ad = C + 16
	aR = aa
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aS == aT {
		goto aA
	}
	af = aS - aT
t:
	if af != 0 {
		goto s
	}
	goto at
aA:
	ae = 1
	aU = aR - ae
	if aU != 0 {
		ac = ac + ae
		ad = ad + ae
		aR = aU
		goto az
	}
	af = ab
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
I:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if co == 7 {
		cv = *(*int32)(unsafe.Add(a, uint32(j)))
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+24))
		j = j + 16
		D = cw + D
		E = E + 1
		goto H
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a0 == 10 {
		goto aB
	}
	a2 = j
	ah = a0
aC:
	switch ah {
	case 0:
		a3 = 8464064
		goto u
	default:
	case 2:
		goto aD
	case 3:
		goto aE
	case 8:
		goto aF
	}
	m.StepsLeft = b - 1
	ct = Fn2802(m, ah)
	a = m.M
	b = m.StepsLeft
	F = ct
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn2809(m, E+1, 8457245, c)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	ah = cp
	goto aC
u:
	F = a3
	goto l
aE:
	a3 = 8477836
	goto u
aD:
	F = 8481809
	goto l
aF:
	cq = *(*int32)(unsafe.Add(a, uint32(a2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	F = cs + 16
	goto l
J:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if a4&65280 == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cy + 1
	goto b
L:
	ai = *(*int32)(unsafe.Add(a, uint32(e+G<<4)))
	cA = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	t = cB
	aj = cC
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != 0 {
		goto aH
	}
	G = G + 1
	goto K
e:
	t = t + (cA<<1&8 ^ 24)
	aj = aj - 1
	goto aG
v:
	m.StepsLeft = b - 1
	cF = Fn4452(m, c+100, a8, c+80)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cH&64 != 0 {
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = cI - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto e
aI:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	n = 0
	a8 = cE
	goto v
aH:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if a6 == 6 {
		goto aI
	}
	if a6 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn4361(m, t)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	n = a7
	a8 = a7
	goto v
f:
	H = bd
	f = bf
	al = al - 1
	bb = I
	goto M
w:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bi == 0 {
		goto aJ
	}
	am = bi
aK:
	an = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(an+(cY|am)<<2)))
	if bj == -1 {
		goto x
	}
	ao = bj + an
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bk == g {
		aq = ao
		goto y
	}
	J = ao
	K = bk
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if base.B2i32(K == 0)|base.B2i32(cZ != am) != 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bl != c0 {
		goto z
	}
	m.StepsLeft = b - 1
	c1 = Fn6131(m, K+16, g+16, bl)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		aq = J
		goto y
	}
z:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bm == -1 {
		goto x
	}
	ap = bm + an
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bn != g {
		J = ap
		K = bn
		goto aL
	}
	aq = ap
y:
	bo = aq
aM:
	if bo == 0 {
		goto aN
	}
aO:
	if o == 0 {
		goto f
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if da&64 != 0 {
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	bu = db - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto f
aP:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	g = cV
	goto w
N:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if cQ&4 != 0 {
		goto aQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = H
	I = cR
	be = cS
	bf = f + 24
aR:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bg == 6 {
		goto aP
	}
	if bg == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn4361(m, f)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	o = bh
	g = bh
	goto w
aQ:
	bd = H + 1
	I = bb
	be = H
	bf = f + 16
	goto aR
aJ:
	m.StepsLeft = b - 1
	cW = Fn4509(m, g)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = cX
	goto aK
x:
	bo = 0
	goto aM
aN:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	c4 = Fn4464(m, bp, be, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	k = c4
aT:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if c6 == 0 {
		goto A
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(c7 != 10)|base.B2i32(bq != 1) == 0 {
		goto aU
	}
	bs = bq
	bt = u
aV:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
A:
	goto aO
aS:
	m.StepsLeft = b - 1
	c2 = Fn4455(m, bp, I, f)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	k = c2
	goto aT
aU:
	ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if br&65280 == 0 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = c9
	bt = ar
	goto aV
}
func Fn1168(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, by, d, I, ar, bz, N, bA, bB, as, bC, bD, O, at, P, bE int32
	var bF, au, bG, bH, Q, bI, av, aw, bJ, bK, ax, ay, R, S, bL, az int32
	var aA, aB, bM, bN, c, j, aC, i, bO, bP, T, aD, aE, bQ, aF, q int32
	var bR, U, V, aG, bS, aH, k, v, r, aI, W, aJ, aK, w, x, bT int32
	var X, J, bU, aL, bV, bW, aM, K, bX, aN, aO, aP, aQ, aR, aS, e int32
	var f, s, Y, h, g, Z, aa, ab, ac, bY, bZ, y, b0, b1, z, b2 int32
	var b3, A, b4, b5, aT, aU, b6, b7, aV, aW, aX, b8, b9, t, aY, o int32
	var aZ, a0, B, ad, a1, ca, ae, a2, a3, af, L, ag, ah, a4, a5, ai int32
	var a6, a7, a8, a9, ba, bb, cb, bc, aj, l, ak, bd, be, bf, cc, cd int32
	var bg, bh, bi, al, bj, bk, bl, am, bm, p, bn, ce, cf, cg, C, ch int32
	var ci, u, cj, bo, ck, cl, an, bp, bq, br, D, E, F, G, H, bs int32
	var bt, ao, ap, aq, bu, bv, bw, bx, cm int32
	n = 0
	by = m.G0
	d = by - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 75
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(n)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(I-5) <= 4294967291 {
		goto p
	}
	N = l0 + 48
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bA == 6 {
		goto q
	}
	as = 1
	m.StepsLeft = b - 1
	bC = Fn2829(m, N, d+8, as)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		bs = N
		bt = as
		goto g
	}
r:
	O = 1
	at = 8581385
	if I == O {
		c = O
		j = at
		goto b
	}
	P = l0 - -64
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bE == 4 {
		goto s
	}
	au = 2
	m.StepsLeft = b - 1
	bG = Fn2822(m, P, d+4, au)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto h
	}
	ao = P
	ap = au
	aq = 0
i:
	bu = 9
	bv = ao
	bw = aq
	bx = ap
t:
	m.StepsLeft = b - 1
	Fn2807(m, bu, bx, 0, bw, bv)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
p:
	ar = 1
	m.StepsLeft = b - 1
	Fn2806(m, ar, 4)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz == 0 {
		bu = ar
		bv = n
		bw = n
		bx = n
		goto t
	}
a:
	m.StepsLeft = b
	return
g:
	ao = bs
	ap = bt
	aq = 4
	goto i
q:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
	goto r
b:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if i == 0 {
		goto u
	}
	if c == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aE = 0
	if T|base.B2i32(aD&1 == aE) == aE {
		goto w
	}
	aF = 1
	if aD&aF|base.B2i32(c != aF) == 0 {
		goto x
	}
	if 0 < T {
		goto y
	}
	aM = c + 1
	m.StepsLeft = b - 1
	K = Fn4613(m, i, aM, 24)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aN = i * aM
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	aO = K
	aP = aN
	aQ = i
z:
	aR = 1
	aS = 0
	e = aS
	f = aO
	s = aS
	Y = aQ
	h = n
	g = n
	Z = aP + aR
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if e < ab {
		goto B
	}
	if e != g {
		goto C
	}
	p = h
D:
	bn = f + 16
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+p))) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cf&64 != 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if cg != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn4611(m, f, p&-8+24)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ci & -513
	an = C
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto c
h:
	if uint32(I) < 3 {
		c = O
		j = at
		goto b
	}
	Q = l0 + 80
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bI == 6 {
		goto E
	}
	av = 3
	aw = d + 12
	m.StepsLeft = b - 1
	bJ = Fn2829(m, Q, aw, av)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		bs = Q
		bt = av
		goto g
	}
	ax = aw
F:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	R = ay + 16
	S = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if I != 4 {
		c = S
		j = R
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch bL - 2 {
	case 0:
		goto G
	case 1:
		az = 1
		goto l
	default:
	}
	aA = 4
	aB = l0 + 96
	m.StepsLeft = b - 1
	bM = Fn2819(m, aB, d+3, aA)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		c = S
		j = R
		goto b
	}
	ao = aB
	ap = aA
	aq = 2
	goto i
s:
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bF
	goto h
E:
	ax = Q
	goto F
l:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(az)
	c = S
	j = R
	goto b
G:
	az = 0
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bO = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO
	goto c
v:
	m.StepsLeft = b - 1
	Fn2813(m, 3)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto c
w:
	m.StepsLeft = b - 1
	Fn2810(m, 4, 8555350, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
x:
	m.StepsLeft = b - 1
	q = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	U = q + 16
	if i != 0 {
		goto H
	}
I:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(i+U))) = uint8(V)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = V
	v = V
	r = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < bS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto c
H:
	base.MemoryCopy(m, U, aC+16, i)
	goto I
K:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k+(aG+16)))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aI == W {
		goto L
	}
	aK = k - v
	if aI == 32 {
		goto M
	}
	if base.B2i32(v == r)|base.B2i32(aK < aH) != 0 {
		w = v
		x = r
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(r+U))) = uint8(W)
	w = r + 1
	x = r
e:
	k = k + 1
	v = w
	r = x
	goto J
L:
	aJ = k + 1
	w = aJ
	x = aJ
	goto e
M:
	if aK < aH {
		w = v
		x = k
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(k+q+16))) = uint8(W)
	w = k + 1
	x = k
	goto e
y:
	bT = base.I32_div_u_s(i, T)
	X = bT + 1
	m.StepsLeft = b - 1
	J = Fn4613(m, X, c, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	aL = c * X
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i + aL
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aO = J
	aP = bW + aL
	aQ = X
	goto z
d:
	e = D + 1
	f = t
	s = E
	Y = F
	h = G
	g = H
	Z = a0
	goto A
m:
	D = e
	E = e
	F = bp
	G = bq
	H = br
	goto d
B:
	if Y == 0 {
		goto N
	}
	t = f
	aY = aa
	o = Y
	aZ = ab
	a0 = Z
O:
	B = aY + 16
	ad = B + e
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a1 != ca {
		goto f
	}
	ae = e + c
	if uint32(aZ) <= uint32(ae) {
		goto f
	}
	if c == 0 {
		goto P
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a2 == 0 {
		goto Q
	}
	a3 = 1
	af = ad + a3
	L = j
	ag = c - a3
	ah = a2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(ag == a4)|(base.B2i32(ah != a5)|base.B2i32(a5 == a4)) != 0 {
		a8 = L
		a9 = ah
		goto S
	}
	ai = 1
	a6 = L + ai
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 != 0 {
		af = af + ai
		L = a6
		ag = ag - ai
		ah = a7
		goto R
	}
	a8 = a6
	a9 = 0
S:
	ba = a8
	bb = a9
T:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bc = bb - cb
U:
	if bc != 0 {
		goto f
	}
	aj = e - g + c
	if aj != 0 {
		goto V
	}
W:
	D = e + (c - aR)
	E = ae
	F = o - 1
	G = aj + h
	H = ae
	goto d
N:
	ac = 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = base.I32_div_u_s(ab-e+ac, bY)
	y = Z + (bZ+ac)*c + ac
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b0&64 != 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1 != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	z = Fn4611(m, f, y&-8+24)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b3 & -513
	aV = z
X:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = base.I32_div_u_s(aX-e, b8)
	t = aV
	aY = aW
	o = b9 + 1
	aZ = aX
	a0 = y
	goto O
n:
	m.StepsLeft = b - 1
	A = Fn4609(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = b5 + 1
	if aT != 0 {
		goto Y
	}
Z:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b6&64 == 0 {
		goto aa
	}
ab:
	aV = A
	goto X
Y:
	aU = 16
	base.MemoryCopy(m, A+aU, f+aU, aT)
	goto Z
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b7 - 1
	goto ab
f:
	l = e - g
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 == 32 {
		goto ac
	}
	cc = base.B2i32(l < ak)
	if l < ak {
		goto o
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if base.B2i32(cd&1 == 0)|base.B2i32(g < s) != 0 {
		goto o
	}
	bg = t + 16
	if l != 0 {
		goto ad
	}
ae:
	bh = l + h
	if c != 0 {
		goto af
	}
ag:
	D = e
	E = e
	F = o - 1
	G = bh + c
	H = e
	goto d
P:
	bc = 0
	goto U
Q:
	ba = j
	bb = 0
	goto T
V:
	base.MemoryCopy(m, t+h+16, g+B, aj)
	goto W
ac:
	if l < ak {
		bp = o
		bq = h
		br = g
		goto m
	}
	bd = t + 16
	if l != 0 {
		goto ah
	}
ai:
	be = l + h
	if c != 0 {
		goto aj
	}
ak:
	bf = 1
	bp = o - bf
	bq = be + c
	br = e + bf
	goto m
ah:
	base.MemoryCopy(m, bd+h, g+B, l)
	goto ai
aj:
	base.MemoryCopy(m, bd+be, j, c)
	goto ak
o:
	if cc|base.B2i32(s <= g) != 0 {
		D = e
		E = s
		F = o
		G = h
		H = g
		goto d
	}
	bi = t + 16
	al = s - g
	if al != 0 {
		goto al
	}
am:
	bj = h + al
	if c != 0 {
		goto an
	}
ao:
	bk = 1
	bl = s + bk
	D = e
	E = bl
	F = o - bk
	G = c + bj
	H = bl
	goto d
ad:
	base.MemoryCopy(m, bg+h, g+B, l)
	goto ae
af:
	base.MemoryCopy(m, bg+bh, j, c)
	goto ag
al:
	base.MemoryCopy(m, bi+h, g+B, al)
	goto am
an:
	base.MemoryCopy(m, bi+bj, j, c)
	goto ao
C:
	am = e - g
	if am != 0 {
		goto ap
	}
aq:
	p = am + h
	goto D
ap:
	bm = 16
	base.MemoryCopy(m, f+h+bm, aa+g+bm, am)
	goto aq
j:
	m.StepsLeft = b - 1
	u = Fn4609(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	bo = p + 1
	if bo != 0 {
		goto ar
	}
as:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ck&64 != 0 {
		an = u
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cl - 1
	an = u
	goto k
ar:
	base.MemoryCopy(m, u+16, bn, bo)
	goto as
}
func Fn1205(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, W, d, l, z, X, n, Y, Z, A, aa, ab, B, C, o, ac int32
	var ad, D, ae, af, p, ag, E, F, ah, ai, G, H, aj, c, i, f int32
	var ak, I, J, q, r, s, t, al, K, e, j, am, L, u, N, v int32
	var an, O, w, P, g, ao, Q, R, k, h, S, x, T, U, ap, aq int32
	var V int32
	y = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 76
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto g
	}
	n = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto h
	}
	A = 1
	m.StepsLeft = b - 1
	aa = Fn2829(m, n, d+8, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		I = n
		J = A
		goto d
	}
i:
	B = 8581307
	C = 2
	if l == 1 {
		c = C
		i = B
		goto b
	}
	o = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 4 {
		goto j
	}
	D = 2
	m.StepsLeft = b - 1
	ae = Fn2822(m, o, d+4, D)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto e
	}
	q = 9
	r = o
	s = D
	t = 0
f:
	m.StepsLeft = b - 1
	Fn2807(m, q, s, 0, t, r)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if uint32(e) < uint32(f) {
		goto l
	}
	O = base.I32_div_u_s(e, f)
	w = O * f
	P = O + base.B2i32(e != w)
	m.StepsLeft = b - 1
	g = Fn4613(m, P, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P*c + e
	Q = 16
	R = K + Q
	k = R
	h = g + Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(R+e-f+1) {
		goto n
	}
	if e != w {
		goto o
	}
	U = h
p:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq&64 != 0 {
		goto q
	}
	V = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto c
g:
	z = 1
	m.StepsLeft = b - 1
	Fn2806(m, z, 3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		q = z
		r = y
		s = y
		t = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	q = 9
	r = I
	s = J
	t = 4
	goto f
h:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	goto i
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < f {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
e:
	if l != 3 {
		c = C
		i = B
		goto b
	}
	p = l0 + 80
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ag == 6 {
		goto s
	}
	E = 3
	F = d + 12
	m.StepsLeft = b - 1
	ah = Fn2829(m, p, F, E)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		I = p
		J = E
		goto d
	}
	G = F
t:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c = aj
	i = H + 16
	goto b
j:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	goto e
s:
	G = p
	goto t
l:
	m.StepsLeft = b - 1
	j = Fn4613(m, e, 1, c&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = e + c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	u = j + 16
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if v != 0 {
		goto u
	}
v:
	if c != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(u+L))) = uint8(an)
	goto c
u:
	base.MemoryCopy(m, u, N+16, v)
	goto v
w:
	base.MemoryCopy(m, u+v, i, c)
	goto x
n:
	if f != 0 {
		goto y
	}
z:
	S = h + f
	if c != 0 {
		goto A
	}
B:
	k = k + f
	h = S + c
	goto m
y:
	base.MemoryCopy(m, h, k, f)
	goto z
A:
	base.MemoryCopy(m, S, i, c)
	goto B
o:
	x = e - w
	if x != 0 {
		goto C
	}
D:
	T = x + h
	if c != 0 {
		goto E
	}
F:
	U = T + c
	goto p
C:
	base.MemoryCopy(m, h, k, x)
	goto D
E:
	base.MemoryCopy(m, T, i, c)
	goto F
q:
	V = 6
	goto r
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var b9, ey, d, ca, cb, au, p, av, q, aw, cc, ez, eA, ax, cd, ce int32
	var cf, ay, az, eB, eC, eD, cg, c, ch, ci, aA, r, aB, s, aC, cj int32
	var eE, eF, aD, ck, cl, cm, aE, aF, eG, eH, eI, cn, co, aG, t, aH int32
	var u, aI, cp, eJ, eK, aJ, cq, cr, cs, aK, aL, eL, eM, eN, ct, cu int32
	var eO, eP, cv, eQ, eR, cw, eS, eT, cx, aM, cy, aN, v, w, aO, eU int32
	var eV, cz, cA, cB, W, X, eW, eX, eY, eZ, e0, cC, e1, e2, cD, aP int32
	var cE, aQ, x, y, aR, e3, e4, cF, cG, cH, Y, Z, e5, e6, e7, cI int32
	var e8, e9, cJ, aS, cK, aT, z, A, aU, fa, fb, cL, cM, cN, aa, ab int32
	var fc, fd, fe, ff, aV, fg, aW, fh, aX, cO, fi, fj, fk, cP, fl, fm int32
	var fn, cQ, aY, cR, aZ, B, C, a0, fo, fp, cS, cT, cU, ac, ad, fq int32
	var fr, fs, ft, a1, fu, cV, cW, a2, cX, a3, a4, a5, ae, cY, a6, a7 int32
	var fv, fw, fx, cZ, a8, c0, a9, D, E, ba, fy, fz, c1, c2, c3, af int32
	var ag, fA, fB, fC, c4, bb, c5, bc, bd, be, ah, c6, bf, bg, fD, c7 int32
	var fE, c8, bh, c9, bi, F, G, bj, fF, fG, da, db, dc, ai, aj, fH int32
	var fI, fJ, dd, bk, de, bl, bm, bn, ak, df, bo, bp, fK, dg, fL, dh int32
	var di, bq, H, br, I, bs, dj, fM, fN, bt, dk, dl, dm, bu, bv, fO int32
	var fP, fQ, dn, bw, do, bx, by, bz, al, dp, bA, bB, dq, fR, fS, dr int32
	var fT, ds, bC, fU, dt, fV, fW, du, fX, bD, dv, dw, dx, dy, fY, fZ int32
	var f0, f1, dz, dA, bE, J, bF, K, bG, dB, f2, f3, bH, dC, dD, dE int32
	var bI, bJ, f4, f5, f6, dF, dG, f7, dH, dI, dJ, f8, dK, bK, dL, dM int32
	var f9, dN, dO, dP, ga, dQ, dR, dS, gb, dT, bL, L, gc, am, gd, an int32
	var ge, ao, gf, bM, h, dU, dV, dW, dX, bN, dY, dZ, d0, bO, d1, d2 int32
	var gg, N, d3, O, gh, bP, bQ, gi, gj, i, gk, gl, gm, d4, d5, d6 int32
	var ap, d7, bR, gn, P, gp, d8, gq, bS, gr, gs, aq, f, d9, ea, bT int32
	var Q, bU, R, bV, eb, gt, gu, bW, ec, ed, ee, bX, bY, gv, gw, gx int32
	var gy, ef, eg, bZ, S, b0, T, b1, eh, gz, gA, b2, ei, ej, ek, b3 int32
	var b4, gB, gC, gD, gE, gF, el, ar, b5, gG, U, gH, em, gI, b6, gJ int32
	var gK, as, gL, gM, gN, gO, b7, gP, j, k, en, gQ, gR, g, gS, gT int32
	var l, gU, gV, gW, V, gX, eo, ep, eq, n, gY, o, gZ, g0, g1, g2 int32
	var at, g3, er, es, et, eu, g4, g5, g6, g7, ev, ew, ex, g8, g9, e int32
	var b8, ha int64
	_, _, _, _, _, _ = fi, fD, fK, gN, g3, g9
	b9 = 0
	ey = m.G0
	d = ey - 176
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+172)) = b9
	ca = 8556289
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if cb != 0 {
		goto Q
	}
	cf = ca
R:
	ay = cf
	az = 0
q:
	m.StepsLeft = a - 1
	eB = Fn6049(m, az)
	b = m.M
	a = m.StepsLeft
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	m.StepsLeft = a - 1
	eD = Fn6049(m, eC)
	b = m.M
	a = m.StepsLeft
	if eB-eD != 0 {
		goto S
	}
	cg = 6
T:
	c = l1 + cg
	ch = 8447208
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ci != 0 {
		goto U
	}
	cm = ch
V:
	aE = cm
	aF = 0
r:
	m.StepsLeft = a - 1
	eG = Fn6049(m, aF)
	b = m.M
	a = m.StepsLeft
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	m.StepsLeft = a - 1
	eI = Fn6049(m, eH)
	b = m.M
	a = m.StepsLeft
	if eG-eI == 0 {
		goto W
	}
	cx = 8391027
	aM = 0
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cy == aM {
		W = cx
		X = aM
		goto g
	}
	aN = c + 1
	v = cx
	w = cy
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aO == 0 {
		goto Y
	}
	if w == aO {
		goto s
	}
	m.StepsLeft = a - 1
	eU = Fn6049(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eV = Fn6049(m, aO)
	b = m.M
	a = m.StepsLeft
	if eU == eV {
		goto s
	}
	W = v
	X = w
g:
	m.StepsLeft = a - 1
	eW = Fn6049(m, X)
	b = m.M
	a = m.StepsLeft
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	m.StepsLeft = a - 1
	eY = Fn6049(m, eX)
	b = m.M
	a = m.StepsLeft
	if eW-eY == 0 {
		goto Z
	}
	cD = 8398301
	aP = 0
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cE == aP {
		Y = cD
		Z = aP
		goto h
	}
	aQ = c + 1
	x = cD
	y = cE
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aR == 0 {
		goto ab
	}
	if y == aR {
		goto t
	}
	m.StepsLeft = a - 1
	e3 = Fn6049(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e4 = Fn6049(m, aR)
	b = m.M
	a = m.StepsLeft
	if e3 == e4 {
		goto t
	}
	Y = x
	Z = y
h:
	m.StepsLeft = a - 1
	e5 = Fn6049(m, Z)
	b = m.M
	a = m.StepsLeft
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	e7 = Fn6049(m, e6)
	b = m.M
	a = m.StepsLeft
	if e5-e7 == 0 {
		goto ac
	}
	cJ = 8398343
	aS = 0
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cK == aS {
		aa = cJ
		ab = aS
		goto i
	}
	aT = c + 1
	z = cJ
	A = cK
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aU == 0 {
		goto ae
	}
	if A == aU {
		goto u
	}
	m.StepsLeft = a - 1
	fa = Fn6049(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fb = Fn6049(m, aU)
	b = m.M
	a = m.StepsLeft
	if fa == fb {
		goto u
	}
	aa = z
	ab = A
i:
	m.StepsLeft = a - 1
	fc = Fn6049(m, ab)
	b = m.M
	a = m.StepsLeft
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	m.StepsLeft = a - 1
	fe = Fn6049(m, fd)
	b = m.M
	a = m.StepsLeft
	if fc-fe == 0 {
		goto af
	}
	cQ = 8456430
	aY = 0
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cR == aY {
		ac = cQ
		ad = aY
		goto j
	}
	aZ = c + 1
	B = cQ
	C = cR
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if a0 == 0 {
		goto ah
	}
	if C == a0 {
		goto v
	}
	m.StepsLeft = a - 1
	fo = Fn6049(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fp = Fn6049(m, a0)
	b = m.M
	a = m.StepsLeft
	if fo == fp {
		goto v
	}
	ac = B
	ad = C
j:
	m.StepsLeft = a - 1
	fq = Fn6049(m, ad)
	b = m.M
	a = m.StepsLeft
	fr = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	m.StepsLeft = a - 1
	fs = Fn6049(m, fr)
	b = m.M
	a = m.StepsLeft
	if fq-fs == 0 {
		goto ai
	}
	cZ = 8398429
	a8 = 0
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if c0 == a8 {
		af = cZ
		ag = a8
		goto k
	}
	a9 = c + 1
	D = cZ
	E = c0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ba == 0 {
		goto ak
	}
	if E == ba {
		goto w
	}
	m.StepsLeft = a - 1
	fy = Fn6049(m, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fz = Fn6049(m, ba)
	b = m.M
	a = m.StepsLeft
	if fy == fz {
		goto w
	}
	af = D
	ag = E
k:
	m.StepsLeft = a - 1
	fA = Fn6049(m, ag)
	b = m.M
	a = m.StepsLeft
	fB = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	m.StepsLeft = a - 1
	fC = Fn6049(m, fB)
	b = m.M
	a = m.StepsLeft
	if fA-fC == 0 {
		goto al
	}
	c8 = 8435700
	bh = 0
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if c9 == bh {
		ai = c8
		aj = bh
		goto l
	}
	bi = c + 1
	F = c8
	G = c9
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bj == 0 {
		goto an
	}
	if G == bj {
		goto x
	}
	m.StepsLeft = a - 1
	fF = Fn6049(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fG = Fn6049(m, bj)
	b = m.M
	a = m.StepsLeft
	if fF == fG {
		goto x
	}
	ai = F
	aj = G
l:
	m.StepsLeft = a - 1
	fH = Fn6049(m, aj)
	b = m.M
	a = m.StepsLeft
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	m.StepsLeft = a - 1
	fJ = Fn6049(m, fI)
	b = m.M
	a = m.StepsLeft
	if fH-fJ == 0 {
		goto ao
	}
	dh = 8556057
	di = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if di != 0 {
		goto ap
	}
	dm = dh
aq:
	bu = dm
	bv = 0
y:
	m.StepsLeft = a - 1
	fO = Fn6049(m, bv)
	b = m.M
	a = m.StepsLeft
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	m.StepsLeft = a - 1
	fQ = Fn6049(m, fP)
	b = m.M
	a = m.StepsLeft
	if fO-fQ == 0 {
		goto ar
	}
	dz = 8556033
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dA != 0 {
		goto as
	}
	dE = dz
at:
	bI = dE
	bJ = 0
z:
	m.StepsLeft = a - 1
	f4 = Fn6049(m, bJ)
	b = m.M
	a = m.StepsLeft
	f5 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	m.StepsLeft = a - 1
	f6 = Fn6049(m, f5)
	b = m.M
	a = m.StepsLeft
	if f4-f6 == 0 {
		goto au
	}
	b7 = 0
	m.StepsLeft = a - 1
	Fn5906(m, b7, 2, 8508118, b7)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	e = b7
b:
	m.G0 = d + 176
	m.StepsLeft = a
	return e
Q:
	au = l1 + 1
	p = ca
	av = 5
	q = cb
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	cc = 0
	if base.B2i32(aw == cc)|base.B2i32(av == cc) != 0 {
		ay = p
		az = q
		goto q
	}
	if q != aw {
		goto aw
	}
ax:
	ax = 1
	cd = p + ax
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if ce != 0 {
		au = au + ax
		p = cd
		av = av - ax
		q = ce
		goto av
	}
	cf = cd
	goto R
aw:
	m.StepsLeft = a - 1
	ez = Fn6049(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eA = Fn6049(m, aw)
	b = m.M
	a = m.StepsLeft
	if ez != eA {
		ay = p
		az = q
		goto q
	}
	goto ax
S:
	cg = b9
	goto T
U:
	aA = c + 1
	r = ch
	aB = 3
	s = ci
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	cj = 0
	if base.B2i32(aC == cj)|base.B2i32(aB == cj) != 0 {
		aE = r
		aF = s
		goto r
	}
	if s != aC {
		goto az
	}
aA:
	aD = 1
	ck = r + aD
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if cl != 0 {
		aA = aA + aD
		r = ck
		aB = aB - aD
		s = cl
		goto ay
	}
	cm = ck
	goto V
az:
	m.StepsLeft = a - 1
	eE = Fn6049(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eF = Fn6049(m, aC)
	b = m.M
	a = m.StepsLeft
	if eE != eF {
		aE = r
		aF = s
		goto r
	}
	goto aA
W:
	cn = 8550231
	co = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if co != 0 {
		goto aB
	}
	cs = cn
aC:
	aK = cs
	aL = 0
A:
	m.StepsLeft = a - 1
	eL = Fn6049(m, aL)
	b = m.M
	a = m.StepsLeft
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	m.StepsLeft = a - 1
	eN = Fn6049(m, eM)
	b = m.M
	a = m.StepsLeft
	if eL-eN != 0 {
		cv = 2097152
		goto B
	}
	ct = 0
	m.StepsLeft = a - 1
	cu = Fn6128(m, c+15, ct, 10)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if 0 <= cu {
		cv = cu
		goto B
	}
	m.StepsLeft = a - 1
	Fn2810(m, 2, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	e = ct
	goto b
B:
	m.StepsLeft = a - 1
	eQ = Fn6135(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if eQ != 0 {
		goto aD
	}
	m.StepsLeft = a - 1
	eR = Fn6149(m, l2, 8558098)
	b = m.M
	a = m.StepsLeft
	cw = base.B2i32(eR == 0)
aE:
	m.StepsLeft = a - 1
	eS = Fn448(m, cw, cv)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	e = eS
	goto b
aB:
	aG = c + 5
	t = cn
	aH = 10
	u = co
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	cp = 0
	if base.B2i32(aI == cp)|base.B2i32(aH == cp) != 0 {
		aK = t
		aL = u
		goto A
	}
	if u != aI {
		goto aG
	}
aH:
	aJ = 1
	cq = t + aJ
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cr != 0 {
		aG = aG + aJ
		t = cq
		aH = aH - aJ
		u = cr
		goto aF
	}
	cs = cq
	goto aC
aG:
	m.StepsLeft = a - 1
	eJ = Fn6049(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eK = Fn6049(m, aI)
	b = m.M
	a = m.StepsLeft
	if eJ != eK {
		aK = t
		aL = u
		goto A
	}
	goto aH
a:
	m.StepsLeft = a
	return 0
aD:
	cw = 4
	goto aE
aI:
	W = cA
	X = aM
	goto g
Y:
	W = v
	X = w
	goto g
s:
	cz = 1
	cA = v + cz
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if cB != 0 {
		aN = aN + cz
		v = cA
		w = cB
		goto X
	}
	goto aI
Z:
	m.StepsLeft = a - 1
	eZ = Fn6135(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if eZ != 0 {
		goto aJ
	}
	m.StepsLeft = a - 1
	e0 = Fn6149(m, l2, 8558098)
	b = m.M
	a = m.StepsLeft
	cC = base.B2i32(e0 == 0)
aK:
	m.StepsLeft = a - 1
	e1 = Fn438(m, cC)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e = e1
	goto b
aJ:
	cC = 4
	goto aK
aL:
	Y = cG
	Z = aP
	goto h
ab:
	Y = x
	Z = y
	goto h
t:
	cF = 1
	cG = x + cF
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if cH != 0 {
		aQ = aQ + cF
		x = cG
		y = cH
		goto aa
	}
	goto aL
ac:
	cI = 0
	m.StepsLeft = a - 1
	e8 = Fn2377(m, 9205900, cI, cI, 8515546)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	e = e8
	goto b
c:
	e = 0
	goto b
aM:
	aa = cM
	ab = aS
	goto i
ae:
	aa = z
	ab = A
	goto i
u:
	cL = 1
	cM = z + cL
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if cN != 0 {
		aT = aT + cL
		z = cM
		A = cN
		goto ad
	}
	goto aM
af:
	if l3&128 == 0 {
		goto C
	}
	ff = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if ff&1 != 0 {
		goto C
	}
	if l3&8 == 0 {
		goto c
	}
	aV = 0
	m.StepsLeft = a - 1
	Fn5906(m, aV, 2, 8453862, aV)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	e = aV
	goto b
C:
	m.StepsLeft = a - 1
	aW = Fn4618(m, 1, 8)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, _consts[164]))
	*(*int32)(unsafe.Add(b, uint32(aW))) = aX
	if aX != 0 {
		goto aN
	}
	fk = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	cP = Fn447(m, 0, 16384, fk)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[164])) = cP
	*(*int32)(unsafe.Add(b, uint32(aW))) = cP
aO:
	m.StepsLeft = a - 1
	fm = Fn2377(m, 9205936, aW, 0, 8515694)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	e = fm
	goto b
aN:
	cO = 0
	m.StepsLeft = a - 1
	fi = Fn2397(m, aX, cO, cO)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto aO
m:
	en = d + 24
	base.MemoryFill(m, en, int32(0), int32(144))
	m.StepsLeft = a - 1
	gQ = Fn5973(m, j, en)
	b = m.M
	a = m.StepsLeft
	if gQ != 0 {
		goto n
	}
	gR = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if gR&61440 != 49152 {
		goto n
	}
	m.StepsLeft = a - 1
	g = Fn4588(m)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	b8 = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = b8
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = b8
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = b8
	gT = 1
	*(*uint8)(unsafe.Add(b, uint32(g)+4)) = uint8(gT)
	ha = int64(*(*int32)(unsafe.Add(b, _consts[166])))
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = ha
	*(*int32)(unsafe.Add(b, uint32(g))) = j
	m.StepsLeft = a - 1
	l = Fn2377(m, 9205652, g, 0, 8558101)
	b = m.M
	a = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if l == 0 {
		goto aP
	}
	gW = *(*int32)(unsafe.Add(b, uint32(l)+76))
	*(*int32)(unsafe.Add(b, uint32(l)+76)) = gW | 16
aQ:
	if l == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 9205688
	e = l
	goto b
d:
	*(*int32)(unsafe.Add(b, _consts[15])) = 52
	e = 0
	goto b
aR:
	ac = cT
	ad = aY
	goto j
ah:
	ac = B
	ad = C
	goto j
v:
	cS = 1
	cT = B + cS
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if cU != 0 {
		aZ = aZ + cS
		B = cT
		C = cU
		goto ag
	}
	goto aR
ai:
	if l3&128 == 0 {
		goto D
	}
	ft = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if ft&1 != 0 {
		goto D
	}
	if l3&8 == 0 {
		goto c
	}
	a1 = 0
	m.StepsLeft = a - 1
	Fn5906(m, a1, 2, 8453862, a1)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	e = a1
	goto b
D:
	cV = 0
	cW = *(*int32)(unsafe.Add(b, _consts[167]))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	cX = int32(*(*uint8)(unsafe.Add(b, _consts[168])))
	if base.B2i32(a2 == cV)|base.B2i32(a2 != cX) != 0 {
		a6 = a2
		a7 = cX
		goto E
	}
	a3 = cW + 1
	a4 = 8468219
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if ae == 0 {
		a6 = ae
		a7 = a5
		goto E
	}
	cY = 1
	if ae == a5 {
		a3 = a3 + cY
		a4 = a4 + cY
		goto aS
	}
	a6 = ae
	a7 = a5
E:
	if a6-a7 != 0 {
		goto d
	}
	fv = int32(*(*uint8)(unsafe.Add(b, _consts[169])))
	if fv != 0 {
		goto d
	}
	fw = 1
	*(*uint8)(unsafe.Add(b, _consts[169])) = uint8(fw)
	fx = *(*int32)(unsafe.Add(b, _consts[170]))
	j = cV
	k = fx
	goto m
aT:
	af = c2
	ag = a8
	goto k
ak:
	af = D
	ag = E
	goto k
w:
	c1 = 1
	c2 = D + c1
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(a9))))
	if c3 != 0 {
		a9 = a9 + c1
		D = c2
		E = c3
		goto aj
	}
	goto aT
al:
	c4 = *(*int32)(unsafe.Add(b, _consts[167]))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	c5 = int32(*(*uint8)(unsafe.Add(b, _consts[168])))
	if base.B2i32(bb == 0)|base.B2i32(bb != c5) != 0 {
		bf = bb
		bg = c5
		goto F
	}
	bc = c4 + 1
	bd = 8468219
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if ah == 0 {
		bf = ah
		bg = be
		goto F
	}
	c6 = 1
	if ah == be {
		bc = bc + c6
		bd = bd + c6
		goto aU
	}
	bf = ah
	bg = be
F:
	if bf-bg != 0 {
		goto d
	}
	fD = 11246948
	c7 = *(*int32)(unsafe.Add(b, _consts[171]))
	*(*int32)(unsafe.Add(b, _consts[171])) = c7 + 1
	if c7 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[171])) = 1
	fE = *(*int32)(unsafe.Add(b, _consts[172]))
	j = 1
	k = fE
	goto m
aV:
	ai = db
	aj = bh
	goto l
an:
	ai = F
	aj = G
	goto l
x:
	da = 1
	db = F + da
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if dc != 0 {
		bi = bi + da
		F = db
		G = dc
		goto am
	}
	goto aV
ao:
	dd = *(*int32)(unsafe.Add(b, _consts[167]))
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(dd))))
	de = int32(*(*uint8)(unsafe.Add(b, _consts[168])))
	if base.B2i32(bk == 0)|base.B2i32(bk != de) != 0 {
		bo = bk
		bp = de
		goto G
	}
	bl = dd + 1
	bm = 8468219
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	if ak == 0 {
		bo = ak
		bp = bn
		goto G
	}
	df = 1
	if ak == bn {
		bl = bl + df
		bm = bm + df
		goto aW
	}
	bo = ak
	bp = bn
G:
	if bo-bp != 0 {
		goto d
	}
	fK = 11246952
	dg = *(*int32)(unsafe.Add(b, _consts[173]))
	*(*int32)(unsafe.Add(b, _consts[173])) = dg + 1
	if dg != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[173])) = 1
	fL = *(*int32)(unsafe.Add(b, _consts[174]))
	j = 2
	k = fL
	goto m
ap:
	bq = c + 1
	H = dh
	br = 2
	I = di
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	dj = 0
	if base.B2i32(bs == dj)|base.B2i32(br == dj) != 0 {
		bu = H
		bv = I
		goto y
	}
	if I != bs {
		goto aY
	}
aZ:
	bt = 1
	dk = H + bt
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if dl != 0 {
		bq = bq + bt
		H = dk
		br = br - bt
		I = dl
		goto aX
	}
	dm = dk
	goto aq
aY:
	m.StepsLeft = a - 1
	fM = Fn6049(m, I)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fN = Fn6049(m, bs)
	b = m.M
	a = m.StepsLeft
	if fM != fN {
		bu = H
		bv = I
		goto y
	}
	goto aZ
ar:
	dn = *(*int32)(unsafe.Add(b, _consts[167]))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(dn))))
	do = int32(*(*uint8)(unsafe.Add(b, _consts[168])))
	if base.B2i32(bw == 0)|base.B2i32(bw != do) != 0 {
		bA = bw
		bB = do
		goto H
	}
	bx = dn + 1
	by = 8468219
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if al == 0 {
		bA = al
		bB = bz
		goto H
	}
	dp = 1
	if al == bz {
		bx = bx + dp
		by = by + dp
		goto a0
	}
	bA = al
	bB = bz
H:
	if bA-bB != 0 {
		goto a1
	}
	if l3&128 == 0 {
		goto I
	}
	fS = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if fS&1 != 0 {
		goto I
	}
	if l3&8 == 0 {
		goto c
	}
	dr = 0
	m.StepsLeft = a - 1
	Fn5906(m, dr, 2, 8453862, dr)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto c
a1:
	if l3&8 == 0 {
		goto c
	}
	dq = 0
	m.StepsLeft = a - 1
	Fn5906(m, dq, 2, 8526230, dq)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto c
I:
	ds = c + 3
	m.StepsLeft = a - 1
	bC = Fn6128(m, ds, d+24, 10)
	b = m.M
	a = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if ds != dt {
		goto a2
	}
a3:
	m.StepsLeft = a - 1
	Fn2375(m, l0, l3, 8535153, 0)
	b = m.M
	a = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto c
a4:
	du = 0
	if base.B2i32(bC < 3)&base.B2i32(du <= bC) == du {
		goto a5
	}
	*(*int32)(unsafe.Add(b, _consts[15])) = 52
	bD = *(*int32)(unsafe.Add(b, _consts[15]))
	dv = *(*int32)(unsafe.Add(b, _consts[175]))
	if dv == 0 {
		goto a6
	}
	dx = dv
a7:
	if uint32(bD) <= 76 {
		goto a8
	}
	dy = 0
a9:
	fY = int32(*(*uint16)(unsafe.Add(b, uint32(dy<<1)+uint32(_consts[176]))))
	fZ = *(*int32)(unsafe.Add(b, uint32(dx)+20))
	m.StepsLeft = a - 1
	f0 = Fn6051(m, fY+10414028, fZ)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bD
	*(*int32)(unsafe.Add(b, uint32(d))) = bC
	m.StepsLeft = a - 1
	Fn2375(m, l0, l3, 8434602, d)
	b = m.M
	a = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto c
a2:
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	if fV == 0 {
		goto a4
	}
	goto a3
a5:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 3
	m.StepsLeft = a - 1
	Fn2375(m, l0, l3, 8513365, d+16)
	b = m.M
	a = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto c
a6:
	dw = 28034768
	*(*int32)(unsafe.Add(b, _consts[175])) = dw
	dx = dw
	goto a7
a8:
	dy = bD
	goto a9
as:
	bE = c + 1
	J = dz
	bF = 6
	K = dA
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	dB = 0
	if base.B2i32(bG == dB)|base.B2i32(bF == dB) != 0 {
		bI = J
		bJ = K
		goto z
	}
	if K != bG {
		goto bb
	}
bc:
	bH = 1
	dC = J + bH
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if dD != 0 {
		bE = bE + bH
		J = dC
		bF = bF - bH
		K = dD
		goto ba
	}
	dE = dC
	goto at
bb:
	m.StepsLeft = a - 1
	f2 = Fn6049(m, K)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f3 = Fn6049(m, bG)
	b = m.M
	a = m.StepsLeft
	if f2 != f3 {
		bI = J
		bJ = K
		goto z
	}
	goto bc
au:
	dF = 114
	m.StepsLeft = a - 1
	dG = Fn6136(m, l2, dF)
	b = m.M
	a = m.StepsLeft
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(dG))))
	if f7 == dF {
		goto bd
	}
	dH = 0
be:
	if dH != 0 {
		goto J
	}
	dI = 43
	m.StepsLeft = a - 1
	dJ = Fn6136(m, l2, dI)
	b = m.M
	a = m.StepsLeft
	f8 = int32(*(*uint8)(unsafe.Add(b, uint32(dJ))))
	if f8 == dI {
		goto bf
	}
	dK = 0
bg:
	if dK != 0 {
		goto J
	}
	bK = 0
bh:
	dL = 119
	m.StepsLeft = a - 1
	dM = Fn6136(m, l2, dL)
	b = m.M
	a = m.StepsLeft
	f9 = int32(*(*uint8)(unsafe.Add(b, uint32(dM))))
	if f9 == dL {
		goto bi
	}
	dN = 0
bj:
	if dN != 0 {
		goto K
	}
	dO = 43
	m.StepsLeft = a - 1
	dP = Fn6136(m, l2, dO)
	b = m.M
	a = m.StepsLeft
	ga = int32(*(*uint8)(unsafe.Add(b, uint32(dP))))
	if ga == dO {
		goto bk
	}
	dQ = 0
bl:
	if dQ != 0 {
		goto K
	}
	dR = 97
	m.StepsLeft = a - 1
	dS = Fn6136(m, l2, dR)
	b = m.M
	a = m.StepsLeft
	gb = int32(*(*uint8)(unsafe.Add(b, uint32(dS))))
	if gb == dR {
		goto bm
	}
	dT = 0
bn:
	if dT == 0 {
		bL = bK
		goto bo
	}
K:
	bL = bK | 2
bo:
	L = c + 6
	if L&3 == 0 {
		h = L
		goto e
	}
	gc = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if gc == 0 {
		goto bp
	}
	am = c + 7
	if am&3 == 0 {
		h = am
		goto e
	}
	gd = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if gd == 0 {
		N = am
		goto f
	}
	an = c + 8
	if an&3 == 0 {
		h = an
		goto e
	}
	ge = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if ge == 0 {
		N = an
		goto f
	}
	ao = c + 9
	if ao&3 == 0 {
		h = ao
		goto e
	}
	gf = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if gf == 0 {
		N = ao
		goto f
	}
	bM = c + 10
	if bM&3 != 0 {
		N = bM
		goto f
	}
	h = bM
e:
	dU = h - 5
	dV = h - 4
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dW = 4
	dX = dU + dW
	bN = dV + dW
	dY = *(*int32)(unsafe.Add(b, uint32(bN)))
	dZ = -2139062144
	if (16843008-dY|dY)&dZ == dZ {
		dU = dX
		dV = bN
		goto bq
	}
	d0 = dX
	bO = bN
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d1 = 1
	d2 = d0 + d1
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(bO))))
	if gg != 0 {
		d0 = d2
		bO = bO + d1
		goto br
	}
	N = d2
f:
	d3 = N - L
bs:
	m.StepsLeft = a - 1
	O = Fn4620(m, L, d3)
	b = m.M
	a = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bP = Fn6152(m, O, 8550085)
	b = m.M
	a = m.StepsLeft
	if bP == 0 {
		goto bt
	}
	m.StepsLeft = a - 1
	i = Fn2415(m, bP+10, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if i == 0 {
		goto bu
	}
	gm = 0
	*(*uint8)(unsafe.Add(b, uint32(bP))) = uint8(gm)
	d4 = 1
	d5 = O + d4
	d6 = 8556314
	ap = d + 172
	if d5 != 0 {
		bR = d5
		goto L
	}
	d7 = *(*int32)(unsafe.Add(b, uint32(ap)))
	if d7 != 0 {
		bR = d7
		goto L
	}
	aq = 0
o:
	f = aq
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto bw
	}
	m.StepsLeft = a - 1
	Fn4610(m, O)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(b, _consts[1]))
	if gM == 0 {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	gN = Fn2379(m, i, 3)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto c
J:
	bK = 1
	goto bh
bd:
	dH = dG
	goto be
bf:
	dK = dJ
	goto bg
bi:
	dN = dM
	goto bj
bk:
	dQ = dP
	goto bl
bm:
	dT = dS
	goto bn
bp:
	d3 = 0
	goto bs
bt:
	bQ = 0
	m.StepsLeft = a - 1
	Fn4551(m, bQ, 8508092, bQ)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, O)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	e = bQ
	goto b
bu:
	m.StepsLeft = a - 1
	Fn4610(m, O)
	b = m.M
	a = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto c
L:
	m.StepsLeft = a - 1
	gn = Fn6151(m, bR, d6)
	b = m.M
	a = m.StepsLeft
	P = gn + bR
	gp = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if gp == 0 {
		goto bx
	}
	m.StepsLeft = a - 1
	gq = Fn6139(m, P, d6)
	b = m.M
	a = m.StepsLeft
	bS = gq + P
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	if gr != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(b, uint32(ap))) = 0
	aq = P
	goto o
bx:
	d8 = 0
	*(*int32)(unsafe.Add(b, uint32(ap))) = d8
	aq = d8
	goto o
by:
	gs = 0
	*(*uint8)(unsafe.Add(b, uint32(bS))) = uint8(gs)
	*(*int32)(unsafe.Add(b, uint32(ap))) = bS + 1
	aq = P
	goto o
bw:
	d9 = 8550096
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ea != 0 {
		goto bz
	}
	ee = d9
bA:
	bX = ee
	bY = 0
M:
	m.StepsLeft = a - 1
	gv = Fn6049(m, bY)
	b = m.M
	a = m.StepsLeft
	gw = int32(*(*uint8)(unsafe.Add(b, uint32(bX))))
	m.StepsLeft = a - 1
	gx = Fn6049(m, gw)
	b = m.M
	a = m.StepsLeft
	if gv-gx == 0 {
		goto bB
	}
	ef = 8550055
	eg = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eg != 0 {
		goto bC
	}
	ek = ef
bD:
	b3 = ek
	b4 = 0
N:
	m.StepsLeft = a - 1
	gB = Fn6049(m, b4)
	b = m.M
	a = m.StepsLeft
	gC = int32(*(*uint8)(unsafe.Add(b, uint32(b3))))
	m.StepsLeft = a - 1
	gD = Fn6049(m, gC)
	b = m.M
	a = m.StepsLeft
	if gB-gD == 0 {
		goto bE
	}
	m.StepsLeft = a - 1
	Fn1489(m, i, f, bL&d4, bL&2)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
O:
	el = 8556314
	ar = d + 172
	b5 = *(*int32)(unsafe.Add(b, uint32(ar)))
	if b5 != 0 {
		goto bF
	}
	as = 0
p:
	f = as
	goto bv
bz:
	bT = f + 1
	Q = d9
	bU = 4
	R = ea
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	eb = 0
	if base.B2i32(bV == eb)|base.B2i32(bU == eb) != 0 {
		bX = Q
		bY = R
		goto M
	}
	if R != bV {
		goto bH
	}
bI:
	bW = 1
	ec = Q + bW
	ed = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	if ed != 0 {
		bT = bT + bW
		Q = ec
		bU = bU - bW
		R = ed
		goto bG
	}
	ee = ec
	goto bA
bH:
	m.StepsLeft = a - 1
	gt = Fn6049(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gu = Fn6049(m, bV)
	b = m.M
	a = m.StepsLeft
	if gt != gu {
		bX = Q
		bY = R
		goto M
	}
	goto bI
bB:
	m.StepsLeft = a - 1
	Fn1489(m, i, f+5, 1, 0)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto O
bC:
	bZ = f + 1
	S = ef
	b0 = 5
	T = eg
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	eh = 0
	if base.B2i32(b1 == eh)|base.B2i32(b0 == eh) != 0 {
		b3 = S
		b4 = T
		goto N
	}
	if T != b1 {
		goto bK
	}
bL:
	b2 = 1
	ei = S + b2
	ej = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if ej != 0 {
		bZ = bZ + b2
		S = ei
		b0 = b0 - b2
		T = ej
		goto bJ
	}
	ek = ei
	goto bD
bK:
	m.StepsLeft = a - 1
	gz = Fn6049(m, T)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	gA = Fn6049(m, b1)
	b = m.M
	a = m.StepsLeft
	if gz != gA {
		b3 = S
		b4 = T
		goto N
	}
	goto bL
bE:
	m.StepsLeft = a - 1
	Fn1489(m, i, f+6, 0, 1)
	b = m.M
	a = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto O
bF:
	m.StepsLeft = a - 1
	gG = Fn6151(m, b5, el)
	b = m.M
	a = m.StepsLeft
	U = gG + b5
	gH = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if gH == 0 {
		goto bM
	}
	m.StepsLeft = a - 1
	gI = Fn6139(m, U, el)
	b = m.M
	a = m.StepsLeft
	b6 = gI + U
	gJ = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	if gJ != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(b, uint32(ar))) = 0
	as = U
	goto p
bM:
	em = 0
	*(*int32)(unsafe.Add(b, uint32(ar))) = em
	as = em
	goto p
bN:
	gK = 0
	*(*uint8)(unsafe.Add(b, uint32(b6))) = uint8(gK)
	*(*int32)(unsafe.Add(b, uint32(ar))) = b6 + 1
	as = U
	goto p
n:
	if k != 0 {
		goto bO
	}
	ew = 0
	m.StepsLeft = a - 1
	ex = Fn2299(m, j, l2, ew, ew)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if ex != 0 {
		e = ex
		goto b
	}
	m.StepsLeft = a - 1
	g9 = Fn5982(m, j)
	b = m.M
	a = m.StepsLeft
	goto c
aP:
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto aQ
bO:
	m.StepsLeft = a - 1
	V = Fn4597(m)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	eo = 0
	base.MemoryFill(m, V+16, eo, int32(160))
	*(*int32)(unsafe.Add(b, uint32(V))) = k
	*(*int64)(unsafe.Add(b, uint32(V)+8)) = 34359738400
	ep = *(*int32)(unsafe.Add(b, uint32(k)+56))
	if ep < eo {
		goto bP
	}
	eq = ep
bQ:
	*(*int32)(unsafe.Add(b, uint32(V)+4)) = eq
	m.StepsLeft = a - 1
	n = Fn2377(m, 11157628, V, 0, l2)
	b = m.M
	a = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if n != 0 {
		goto bR
	}
bS:
	e = n
	goto b
bP:
	*(*int32)(unsafe.Add(b, _consts[15])) = 8
	eq = -1
	goto bQ
bR:
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	gZ = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if gZ < 0 {
		goto P
	}
	m.StepsLeft = a - 1
	g0 = Fn2301(m, o, 0)
	b = m.M
	a = m.StepsLeft
	if g0 != 0 {
		goto P
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(o)+8))
	g2 = *(*int32)(unsafe.Add(b, uint32(o)+56))
	at = g2 & 61440
	g3 = base.B2i32(at == 4096)
	if at == 4096 {
		goto bT
	}
	er = 0
bU:
	es = 0
	if at != 8192 {
		goto bV
	}
	et = es
bW:
	if at == 4096 {
		goto bX
	}
	eu = et
bY:
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = g1&-35 | er | eu
P:
	g4 = int32(*(*uint8)(unsafe.Add(b, uint32(o)+8)))
	if g4&32 == 0 {
		goto bZ
	}
	m.StepsLeft = a - 1
	g6 = Fn6108(m, k)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	ev = g6
b0:
	*(*int32)(unsafe.Add(b, uint32(n)+96)) = ev
	goto bS
bT:
	er = 2
	goto bU
bV:
	et = 32
	goto bW
bX:
	eu = es
	goto bY
bZ:
	g5 = *(*int32)(unsafe.Add(b, uint32(n)+76))
	*(*int32)(unsafe.Add(b, uint32(n)+76)) = g5 | 1
	ev = -1
	goto b0
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, i, E, aR, F, G, aS, H, I, J, aT, aU, aV, p, K, k int32
	var q, L, N, u, aW, v, O, P, Q, aX, aY, aZ, R, S, a0, a1 int32
	var T, U, V, W, X, Y, Z, aa, r, w, l, x, ab, b, d, g int32
	var e, j, f, a2, ac, ad, ae, a3, a4, a5, af, ag, ah, ai, y, aj int32
	var ak, al, a6, a7, a8, am, z, an, ao, ap, a9, ba, bb, aq, ar, as int32
	var A, at, au, av, bc, bd, be, aw, B, ax, ay, az, bf, bg, bh, aA int32
	var aB, aC, aD, bi, bj, bk, h, s, aE, aF, aG, aH, aI, aJ, bl, bm int32
	var bn, bo, aK, aL, aM, C, bp, aN, aO, aP, n, o, D, aQ, bq int32
	t = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	E = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aR == E {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto p
	}
	R = t
	S = t
q:
	W = i
	X = R
	Y = p
	Z = S
	aa = 0
r:
	r = W
	w = aa
	l = X
	x = Y
	ab = Z
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == 0 {
		goto s
	}
	h = r
	s = x
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(h) {
		goto u
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -64 <= aF {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aK = aF&63 | bo<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	aL = 1
	aM = h + aL
	C = s - aL
	if C != 0 {
		h = aM
		s = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bp+l<<2))) = aK
	aN = aM
	aO = C
w:
	r = aN
	w = 0
	x = aO
	goto h
e:
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bq)
	m.StepsLeft = c
	return 15
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	goto e
a:
	m.StepsLeft = c
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	m.StepsLeft = c
	return 15
g:
	m.StepsLeft = c
	return D
n:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == F {
		D = E
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aS) < uint32(H+I) {
		goto e
	}
	J = H << 2
	if J != 0 {
		goto x
	}
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU + aV
	goto o
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aT+I<<2, G, J)
	goto y
j:
	W = U
	X = k
	Y = V
	Z = q
	aa = 1
	goto r
z:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u&63 | a1<<6
	T = 1
	U = i + T
	V = p - T
	goto j
p:
	if uint32(l2) <= uint32(i) {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(k) {
		D = 15
		goto g
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if N == L {
		U = i
		V = p
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(N) <= uint32(u) {
		goto B
	}
C:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == v {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(q) < uint32(P+k) {
		aQ = i
		goto i
	}
	Q = P << 2
	if Q != 0 {
		goto D
	}
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY + aZ
	R = k
	S = q
	goto q
A:
	K = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	m.StepsLeft = c
	return K
B:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(u) <= uint32(aW) {
		goto z
	}
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aX+k<<2, O, Q)
	goto E
c:
	r = o
	w = 1
	l = d
	x = n
	ab = g
	goto h
k:
	n = aP
	o = b + 1
	goto c
s:
	b = r
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(b) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		D = 0
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(d) {
		goto f
	}
	e = b + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = j & 255
	if 0 <= j {
		goto F
	}
	if uint32(j) <= 4294967263 {
		goto G
	}
	if uint32(j) <= 4294967279 {
		goto H
	}
	if uint32(j) <= 4294967284 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(aC+d) {
		goto f
	}
	aD = aC << 2
	if aD != 0 {
		goto J
	}
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj + bk
	b = e
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+d<<2))) = f
	b = e
	goto b
G:
	if !(uint32(j) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 31
		af = 1
		n = af
		o = b + af
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ad+d) {
		goto f
	}
	ae = ad << 2
	if ae != 0 {
		goto L
	}
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4 + a5
	b = e
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a3+d<<2, ac, ae)
	goto M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 15
	if l2 == e {
		goto N
	}
	if f != 237 {
		goto O
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -96 <= am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am&31 | 832
	n = 1
	o = b + 2
	goto c
N:
	if f == 224 {
		goto Q
	}
	if f != 237 {
		goto R
	}
	ag = 159
	ah = 128
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ah)
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934606
	m.StepsLeft = c
	return 14
Q:
	ag = 191
	ah = 160
	goto S
O:
	if f != 224 {
		goto T
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((ai - -64)&255) <= 223 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai & 63
	n = 1
	o = b + 2
	goto c
T:
	aP = 2
	goto k
U:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == y {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ak+d) {
		goto d
	}
	al = ak << 2
	if al != 0 {
		goto V
	}
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	b = e
	goto b
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+d<<2, aj, al)
	goto W
P:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == z {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ao+d) {
		goto d
	}
	ap = ao << 2
	if ap != 0 {
		goto X
	}
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + bb
	b = e
	goto b
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a9+d<<2, an, ap)
	goto Y
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 7
	if l2 == e {
		goto Z
	}
	switch f - 240 {
	case 0:
		goto aa
	default:
		aP = 3
		goto k
	case 4:
		goto ab
	}
Z:
	switch f - 240 {
	case 0:
		aq = 191
		ar = 144
		goto l
	default:
	case 4:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 12884901902
	m.StepsLeft = c
	return 14
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ar)
	goto ad
ac:
	aq = 143
	ar = 128
	goto l
m:
	aA = 2
	n = aA
	o = b + aA
	goto c
ab:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -112 <= aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw&15 | 256
	goto m
aa:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(uint32((as - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as & 63
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == A {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(au+d) {
		goto d
	}
	av = au << 2
	if av != 0 {
		goto af
	}
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	b = e
	goto b
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bc+d<<2, at, av)
	goto ag
ae:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == B {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ay+d) {
		goto d
	}
	az = ay << 2
	if az != 0 {
		goto ah
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + bh
	b = e
	goto b
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bf+d<<2, ax, az)
	goto ai
J:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bi+d<<2, aB, aD)
	goto K
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aE = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	m.StepsLeft = c
	return aE
v:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == aG {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ab) < uint32(aI+l) {
		aQ = h
		goto i
	}
	aJ = aI << 2
	if aJ != 0 {
		goto aj
	}
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bm + bn
	aN = h
	aO = s
	goto w
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bl+l<<2, aH, aJ)
	goto ak
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, af, a5, ag, ah, a6, ai, aj, a7, ak, a8, a9, ba, O, bb, P int32
	var bc, t, n, u, Q, bd, be, bf, bg, bh, bi, R, bj, al, bk, bl int32
	var bm, am, v, w, x, y, z, A, p, e, b, h, B, S, H, T int32
	var o, C, f, D, I, U, V, J, W, an, bn, ao, ap, bo, X, bp int32
	var bq, br, aq, bs, ar, as, at, bt, au, bu, av, aw, bv, ax, bw, bx int32
	var by, ay, q, Y, g, az, Z, aA, bz, bA, aB, bB, aC, aD, bC, aE int32
	var bD, aF, aG, bE, aH, bF, bG, bH, aI, bI, bJ, bK, aJ, bL, bM, bN int32
	var bO, aK, aL, bP, aM, aN, aO, aP, bQ, bR, bS, aQ, bT, bU, bV, aa int32
	var ab, bW, bX, aR, bY, ac, j, aS, E, r, F, bZ, i, K, L, b0 int32
	var aT, aU, aV, N, aW, ad, ae, b1, G, aX, b2, aY, aZ, a0, b3, b4 int32
	var b5, a1, b6, k, l, a2, s, a3, a4 int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	af = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a5 == af {
		goto n
	}
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if O != 0 {
		goto p
	}
	v = c
	w = c
	x = c
	y = c
	z = c
	A = 1
e:
	e = A
	h = v
	S = w
	T = O
	C = x
	D = y
	U = z
	p = e
	b = h
	B = S
	H = T
	o = C
	f = D
	I = U
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	switch p {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 245 < uint32((bO-58)&255) {
		goto u
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		s = aK
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bP) < uint32(aM+aN) {
		goto v
	}
	aP = aM << 2
	if aP != 0 {
		goto w
	}
x:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = bR + bS
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ + 1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bT+aQ<<2))) = B & 255
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bU == bV {
		goto y
	}
	aa = b
	ab = o
h:
	e = 2
	h = aa
	C = ab
	p = e
	b = h
	o = C
	goto d
i:
	a4 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a4
	m.StepsLeft = d
	return a4
a:
	m.StepsLeft = d
	return 15
g:
	m.StepsLeft = d
	return 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(H)
	goto i
c:
	m.StepsLeft = d
	return s
n:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == ag {
		s = af
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a6) < uint32(ai+aj) {
		goto z
	}
	ak = ai << 2
	if ak != 0 {
		goto A
	}
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9 + ba
	goto o
z:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a7)
	goto a
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a8+aj<<2, ah, ak)
	goto B
C:
	v = u
	w = n
	x = be
	y = c
	z = c
	A = 4
	goto e
D:
	v = u
	w = n
	x = c
	y = c
	z = bl
	A = 3
	goto e
k:
	v = am
	w = n
	x = c
	y = c
	z = c
	A = 2
	goto e
p:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bb) {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bc) <= uint32(P) {
		s = 15
		goto c
	}
	t = l0 + 40
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if u != 0 {
		goto E
	}
	if n != 0 {
		goto F
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(al)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bk == al {
		goto G
	}
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bm)
	am = O
	goto k
E:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(Q)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(Q)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bd == Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bf+P<<2))) = n
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg == bh {
		goto I
	}
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bi)
	am = u
	goto k
H:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto C
I:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	m.StepsLeft = d
	return 15
F:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(R)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(R)
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = n
	w = n
	x = c
	y = bj
	z = c
	A = R
	goto e
G:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto D
J:
	e = 0
	h = g
	D = q
	p = e
	b = h
	f = D
	goto d
K:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(W)
	a3 = b
	goto j
L:
	a2 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a2
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	s = a2
	goto c
b:
	e = 1
	h = k
	D = l
	p = e
	b = h
	f = D
	goto d
u:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + aR
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ac = 255
	j = bY + (H&ac*12600 + B&ac*1260 + b&ac*10) - 1687218
	aS = 0
	if base.B2i32(uint32(j-39419) < 149581)|base.B2i32(1237575 < uint32(j)) != 0 {
		G = 2097151
		goto l
	}
	if j == 7457 {
		G = 59335
		goto l
	}
	E = 207
	r = aS
	F = aS
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(E) <= uint32(F) {
		goto M
	}
	i = int32(uint32(E-F)>>1) + F
	K = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[177])))
	if uint32(K) < uint32(j) {
		goto N
	}
	if uint32(j) < uint32(K) {
		goto O
	}
	aT = i
	aU = K
P:
	ad = aU
	ae = aT
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[178])))
	G = b1 + j - ad
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	if G == 2097151 {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b6+a1<<2))) = G
	k = b
	l = f
	goto b
y:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(B)
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bW)
	bX = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bX)
	goto a
R:
	if l2 == J {
		goto K
	}
	e = 4
	h = W
	S = b
	C = J
	p = e
	b = h
	B = S
	o = C
	goto d
S:
	aJ = ao << 2
	if aJ != 0 {
		goto T
	}
U:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bM + bN
	aa = b
	ab = J
	goto h
t:
	q = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	g = base.I32_extend8_s(Y)
	if uint32((Y-58)&255) <= 245 {
		goto V
	}
	if l2 != q {
		goto J
	}
	a3 = g
	goto j
s:
	if 0 <= base.I32_extend8_s(b) {
		goto W
	}
	ar = 255
	as = b & ar
	if as != ar {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bu) < uint32(av+aw) {
		goto Y
	}
	ax = av << 2
	if ax != 0 {
		goto Z
	}
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bx + by
	k = b
	l = f
	goto b
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(X) {
		goto ab
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bq) <= uint32(bp) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aa = br
	ab = o
	goto h
q:
	V = 1
	J = f + V
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 129 < uint32((W+V)&255) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		s = V
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ao+ap) <= uint32(bn) {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	bo = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bo)
	goto a
ab:
	m.StepsLeft = d
	return 0
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bs+aq<<2))) = b & 255
	k = b
	l = f
	goto b
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay == l2 {
		goto L
	}
	e = 3
	T = b
	U = ay
	p = e
	H = T
	I = U
	goto d
X:
	if as != 128 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + 1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bt+at<<2))) = 8364
	k = b
	l = f
	goto b
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bv - 1
	goto a
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bw+aw<<2, au, ax)
	goto aa
V:
	if base.B2i32(62 < uint32((g+-64)&255))&base.B2i32(-1 <= g) == 0 {
		goto ad
	}
	if 0 <= g {
		goto ae
	}
af:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bD) < uint32(aF+aG) {
		goto ag
	}
	aH = aF << 2
	if aH != 0 {
		goto ah
	}
ai:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG + bH
	k = g
	l = q
	goto b
aj:
	aI = aC << 2
	if aI != 0 {
		goto ak
	}
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ + bK
	k = g
	l = q
	goto b
ad:
	if uint32(g) < 127 {
		goto am
	}
	az = -260
an:
	Z = *(*int32)(unsafe.Add(a, uint32(H&255*760+az+Y<<2)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	if Z != 2097151 {
		goto ao
	}
	if 0 <= g {
		goto ap
	}
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aC+aD) <= uint32(bB) {
		goto aj
	}
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bC)
	goto a
am:
	az = -256
	goto an
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA + 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bz+aA<<2))) = Z
	k = g
	l = q
	goto b
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA - 1
	goto aq
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto af
ag:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bE)
	goto a
ah:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bF+aG<<2, aE, aH)
	goto ai
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bI+aD<<2, aB, aI)
	goto al
T:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bL+ap<<2, an, aJ)
	goto U
v:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(B)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aO)
	goto a
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bQ+aN<<2, aL, aP)
	goto x
O:
	aV = 0
	N = i - 1
	if N == aV {
		E = aV
		r = i
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N<<3)+uint32(_consts[177])))
	if uint32(j) < uint32(aW) {
		E = N
		r = i
		goto f
	}
	ad = aW
	ae = N
	goto m
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(r<<3)+uint32(_consts[177])))
	aT = r
	aU = bZ
	goto P
N:
	L = i + 1
	if uint32(E) <= uint32(L) {
		r = i
		F = L
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[177])))
	if uint32(b0) <= uint32(j) {
		r = i
		F = L
		goto f
	}
	ad = K
	ae = i
	goto m
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aX == 0 {
		s = aR
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b2) < uint32(aY+aZ) {
		goto a
	}
	a0 = aY << 2
	if a0 != 0 {
		goto ar
	}
as:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b4 + b5
	k = b
	l = f
	goto b
ar:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b3+aZ<<2, aX, a0)
	goto as
}
func Fn2031(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cJ, d, cK, a2, cL, y, cM, cN, a3, cO, cP, a4, a5, a6, a7 int32
	var cQ, t, cR, z, a8, cS, a9, cT, c, A, o, ba, bb, cU, bc, bd int32
	var be, B, C, D, E, cV, cW, bf, bg, F, cX, bh, cY, e, G, H int32
	var bi, cZ, bj, bk, bl, I, J, K, L, c0, c1, bm, bn, N, c2, bo int32
	var c3, f, O, P, bp, c4, bq, br, bs, Q, R, S, T, c5, c6, bt int32
	var bu, U, c7, bv, c8, g, V, W, bw, c9, bx, by, bz, X, Y, Z int32
	var aa, da, db, bA, bB, ab, dc, bC, dd, h, ac, ad, bD, de, bE, bF int32
	var bG, ae, af, ag, ah, df, dg, bH, bI, ai, dh, bJ, di, i, aj, ak int32
	var bK, dj, bL, bM, bN, al, am, an, ao, dk, dl, bO, bP, ap, dm, bQ int32
	var dn, j, aq, ar, bR, do, bS, bT, bU, as, at, au, av, dp, dq, bV int32
	var bW, aw, dr, bX, ds, k, ax, ay, bY, dt, bZ, b0, b1, az, aA, aB int32
	var aC, du, dv, b2, b3, aD, dw, b4, dx, l, aE, aF, b5, dy, b6, b7 int32
	var b8, aG, aH, aI, aJ, dz, dA, b9, ca, aK, dB, cb, dC, p, cc, cd int32
	var ce, dD, cf, cg, ch, aL, aM, aN, aO, dE, dF, ci, cj, aP, dG, dH int32
	var dI, ck, dJ, cl, r, dK, cm, dL, cn, co, cp, aQ, aR, aS, aT, dM int32
	var dN, cq, cr, aU, dO, dP, dQ, dR, dS, dT, u, dU, dV, q, dW, dX int32
	var dY, dZ, d0, d1, d2, aV, d3, cs, d4, d5, v, ct, d6, d7, aW, aX int32
	var d8, cu, d9, ea, eb, ec, cv, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var n, em, en, eo, ep, cw, eq, cx, er, es, cy, cz, s, et, eu, aY int32
	var ev, ew, cA, ex, ey, ez, eA, cB, cC, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, cD, cE, w, cF, eL, eM, aZ, a0, eN, cG, eO, cH, eP int32
	var eQ, eR int32
	var eS, eT, eU int64
	var cI, a1 float64
	_, _ = ej, eQ
	x = 0
	cJ = m.G0
	d = cJ - 32
	m.G0 = d
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cK != 2 {
		goto D
	}
	y = l0 - -64
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cM == 6 {
		goto E
	}
	a3 = 2
	m.StepsLeft = b - 1
	cO = Fn2829(m, y, d+28, a3)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto h
	}
	a4 = y
	a5 = 4
	a6 = a3
	a7 = 9
F:
	m.StepsLeft = b - 1
	Fn2807(m, a7, a6, 0, a5, a4)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if cR == 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a8
	cS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	a9 = d + 8
	if a8&65280 == 0 {
		c = a9
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cT + 1
	c = a9
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ba = *(*int32)(unsafe.Add(a, _consts[180]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+172))
	cU = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if o == cU {
		goto H
	}
	e = o
	G = ba
	H = A
I:
	bi = *(*int32)(unsafe.Add(a, uint32(G)+212))
	cZ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if cZ == e {
		goto J
	}
	f = e
	O = G
	P = H
K:
	bp = *(*int32)(unsafe.Add(a, uint32(O)+216))
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if c4 == f {
		goto L
	}
	g = f
	V = O
	W = P
M:
	bw = *(*int32)(unsafe.Add(a, uint32(V)+176))
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if c9 == g {
		goto N
	}
	h = g
	ac = V
	ad = W
O:
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+116))
	de = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if de == h {
		goto P
	}
	i = h
	aj = ac
	ak = ad
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+180))
	dj = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if dj == i {
		goto R
	}
	j = i
	aq = aj
	ar = ak
S:
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	do = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if do == j {
		goto T
	}
	k = j
	ax = aq
	ay = ar
U:
	bY = *(*int32)(unsafe.Add(a, uint32(ax)+208))
	dt = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if dt == k {
		goto V
	}
	l = k
	aE = ax
	aF = ay
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)+168))
	dy = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if dy == l {
		goto X
	}
	p = l
	cc = aE
	cd = aF
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+244))
	dD = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if p != dD {
		goto j
	}
	cf = 16
	cg = cd + cf
	ch = ce + cf
	if cg == ch {
		goto Z
	}
	aL = cg
	aM = ch
	aN = p
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 0 {
		goto ab
	}
	aO = 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[181]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[181]))))
	if ci == cj {
		aL = aL + aO
		aM = aM + aO
		aN = aN - aO
		goto aa
	}
	aP = ci - cj
k:
	if aP != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4352(m, c)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
c:
	cH = d + 8
	if c == cH {
		goto ac
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
D:
	a2 = 2
	m.StepsLeft = b - 1
	Fn2806(m, a2, a2)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL == 0 {
		a4 = x
		a5 = x
		a6 = x
		a7 = 1
		goto F
	}
a:
	m.StepsLeft = b
	return
E:
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cN
	goto h
G:
	c = t + 8
	goto i
m:
	el = m.G0
	n = el - 32
	m.G0 = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch em - 2 {
	case 0, 1:
		goto b
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
b:
	m.G0 = n + 32
	goto c
ak:
	dT = m.G0
	u = dT - 16
	m.G0 = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch dU - 1 {
	case 0:
		goto al
	default:
	case 4:
		goto am
	case 6:
		goto an
	case 7:
		goto g
	case 9:
		goto ao
	}
n:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eb
	eT = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u))) = eT
	m.StepsLeft = b - 1
	Fn2848(m, c)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	m.StepsLeft = b - 1
	ef = m.T0[ee].(func(*base.Module, int32) int32)(m, cv)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, _consts[180]))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	m.StepsLeft = b - 1
	ej = Fn4455(m, ef, ei, u)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
g:
	m.G0 = u + 16
	goto c
ap:
	m.StepsLeft = b - 1
	Fn4359(m, c)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn4351(m, c)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn4349(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto c
H:
	bc = 16
	bd = A + bc
	be = bb + bc
	if bd == be {
		goto aq
	}
	B = bd
	C = be
	D = o
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto as
	}
	E = 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[181]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[181]))))
	if bf == bg {
		B = B + E
		C = C + E
		D = D - E
		goto ar
	}
	F = bf - bg
q:
	if F == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, _consts[180]))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	e = cY
	G = cX
	H = bh
	goto I
aq:
	F = 0
	goto q
as:
	F = base.B2i32(uint32(o) < uint32(o)) - base.B2i32(uint32(o) < uint32(o))
	goto q
J:
	bj = 16
	bk = H + bj
	bl = bi + bj
	if bk == bl {
		goto at
	}
	I = bk
	J = bl
	K = e
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto av
	}
	L = 1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[181]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[181]))))
	if bm == bn {
		I = I + L
		J = J + L
		K = K - L
		goto au
	}
	N = bm - bn
r:
	if N == 0 {
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[180]))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	f = c3
	O = c2
	P = bo
	goto K
at:
	N = 0
	goto r
av:
	N = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto r
L:
	bq = 16
	br = P + bq
	bs = bp + bq
	if br == bs {
		goto aw
	}
	Q = br
	R = bs
	S = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto ay
	}
	T = 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[181]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[181]))))
	if bt == bu {
		Q = Q + T
		R = R + T
		S = S - T
		goto ax
	}
	U = bt - bu
s:
	if U == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[180]))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	g = c8
	V = c7
	W = bv
	goto M
aw:
	U = 0
	goto s
ay:
	U = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto s
N:
	bx = 16
	by = W + bx
	bz = bw + bx
	if by == bz {
		goto az
	}
	X = by
	Y = bz
	Z = g
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto aB
	}
	aa = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[181]))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[181]))))
	if bA == bB {
		X = X + aa
		Y = Y + aa
		Z = Z - aa
		goto aA
	}
	ab = bA - bB
t:
	if ab == 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, _consts[180]))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	h = dd
	ac = dc
	ad = bC
	goto O
az:
	ab = 0
	goto t
aB:
	ab = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto t
j:
	ck = d + 8
	if ck == c {
		goto aC
	}
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	dK = *(*int32)(unsafe.Add(a, _consts[180]))
	cm = *(*int32)(unsafe.Add(a, uint32(dK)+184))
	dL = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if r != dL {
		goto u
	}
	cn = 16
	co = cl + cn
	cp = cm + cn
	if co == cp {
		goto aE
	}
	aQ = co
	aR = cp
	aS = r
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == 0 {
		goto aG
	}
	aT = 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[181]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[181]))))
	if cq == cr {
		aQ = aQ + aT
		aR = aR + aT
		aS = aS - aT
		goto aF
	}
	aU = cq - cr
v:
	if aU != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4555(m, 8484047, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto d
aH:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dH == 6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4354(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto c
P:
	bE = 16
	bF = ad + bE
	bG = bD + bE
	if bF == bG {
		goto aI
	}
	ae = bF
	af = bG
	ag = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto aK
	}
	ah = 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[181]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[181]))))
	if bH == bI {
		ae = ae + ah
		af = af + ah
		ag = ag - ah
		goto aJ
	}
	ai = bH - bI
w:
	if ai == 0 {
		goto aH
	}
	dh = *(*int32)(unsafe.Add(a, _consts[180]))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	di = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	i = di
	aj = dh
	ak = bJ
	goto Q
aI:
	ai = 0
	goto w
aK:
	ai = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto w
R:
	bL = 16
	bM = ak + bL
	bN = bK + bL
	if bM == bN {
		goto aL
	}
	al = bM
	am = bN
	an = i
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto aN
	}
	ao = 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[181]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[181]))))
	if bO == bP {
		al = al + ao
		am = am + ao
		an = an - ao
		goto aM
	}
	ap = bO - bP
x:
	if ap == 0 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, _consts[180]))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	j = dn
	aq = dm
	ar = bQ
	goto S
aL:
	ap = 0
	goto x
aN:
	ap = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto x
T:
	bS = 16
	bT = ar + bS
	bU = bR + bS
	if bT == bU {
		goto aO
	}
	as = bT
	at = bU
	au = j
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto aQ
	}
	av = 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[181]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[181]))))
	if bV == bW {
		as = as + av
		at = at + av
		au = au - av
		goto aP
	}
	aw = bV - bW
y:
	if aw == 0 {
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, _consts[180]))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	k = ds
	ax = dr
	ay = bX
	goto U
aO:
	aw = 0
	goto y
aQ:
	aw = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto y
V:
	bZ = 16
	b0 = ay + bZ
	b1 = bY + bZ
	if b0 == b1 {
		goto aR
	}
	az = b0
	aA = b1
	aB = k
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 0 {
		goto aT
	}
	aC = 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[181]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[181]))))
	if b2 == b3 {
		az = az + aC
		aA = aA + aC
		aB = aB - aC
		goto aS
	}
	aD = b2 - b3
z:
	if aD == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, _consts[180]))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	l = dx
	aE = dw
	aF = b4
	goto W
aR:
	aD = 0
	goto z
aT:
	aD = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto z
X:
	b6 = 16
	b7 = aF + b6
	b8 = b5 + b6
	if b7 == b8 {
		goto aU
	}
	aG = b7
	aH = b8
	aI = l
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		goto aW
	}
	aJ = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+uint32(_consts[181]))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[181]))))
	if b9 == ca {
		aG = aG + aJ
		aH = aH + aJ
		aI = aI - aJ
		goto aV
	}
	aK = b9 - ca
A:
	if aK == 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, _consts[180]))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	p = dC
	cc = dB
	cd = cb
	goto Y
aU:
	aK = 0
	goto A
aW:
	aK = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto A
Z:
	aP = 0
	goto k
ab:
	aP = base.B2i32(uint32(p) < uint32(p)) - base.B2i32(uint32(p) < uint32(p))
	goto k
aC:
	m.StepsLeft = b - 1
	Fn4337(m, ck)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto aD
u:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8484109, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto d
aE:
	aU = 0
	goto v
aG:
	aU = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto v
am:
	cI = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(cI, cI) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4353(m, 8)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto n
ao:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if ct == 1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ct - 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if cu&65280 == 0 {
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = d9 + 1
	goto f
al:
	m.StepsLeft = b - 1
	Fn2848(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto g
an:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	q = Fn4507(m, dV)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dX&64 != 0 {
		goto aY
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d0 != q {
		goto aZ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d2 - 1
	aV = q
B:
	d3 = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	cs = Fn2630(m, d3)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	goto g
aY:
	m.StepsLeft = b - 1
	dY = Fn4449(m, q)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aV = dY
	goto B
aZ:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aV = q
	goto B
aX:
	eS = *(*int64)(unsafe.Add(a, uint32(v)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(c))) = eS
	m.StepsLeft = b - 1
	Fn4605(m, v)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto f
aj:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if cF == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cF - 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if cG&65280 == 0 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = eO + 1
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	eB = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, cC, n+16, 18)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == -1 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if cD&-2 != 2 {
		goto a3
	}
	cE = cD
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cE
	goto b
ag:
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+24))
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez != 0 {
		goto a5
	}
	cB = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB
	goto b
af:
	cz = 2
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	switch et {
	case 0:
		aY = cz
		goto C
	case 1:
		goto a7
	default:
	}
a8:
	aY = 3
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ev&64 != 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	cA = ew - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, s)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b
ae:
	a1 = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(a1, a1) != 0 {
		goto a9
	}
ba:
	if base.F64_ne(a1, float64(0)) != 0 {
		goto bb
	}
	cy = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cy
	goto b
ad:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if eq != 0 {
		goto bd
	}
	cx = 2
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cx
	goto b
ai:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+8))
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto bf
	}
	cw = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw
	goto b
bf:
	cw = 3
	goto bg
bd:
	cx = 3
	goto be
a9:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto ba
bb:
	cy = 3
	goto bc
a7:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if eu == 48 {
		aY = cz
		goto C
	}
	goto a8
a5:
	cB = 3
	goto a6
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eI = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(n))) = eH + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430646, n)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto a2
a3:
	cE = 3
	goto a4
a0:
	eU = *(*int64)(unsafe.Add(a, uint32(w)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eL
	*(*int64)(unsafe.Add(a, uint32(c))) = eU
	m.StepsLeft = b - 1
	Fn4605(m, w)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto e
ac:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	eQ = Fn2896(m, eP, cH)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2326(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, dd, d, bo, bp, de, aO, df, bq, dg, dh, di, o, dj, aj, dk int32
	var ak, dl, al, dm, am, dn, aP, v, br, bs, bt, bu, aQ, bv, bw, bx int32
	var aR, by, bz, do, I, bA, bB, dp, bC, aS, bD, dq, dr, aT, aU, aV int32
	var aW, ds, dt, bE, bF, du, dv, dw, J, K, bG, p, c, s, f, q int32
	var i, l, j, aX, dx, t, e, dy, bH, bI, bJ, dz, dA, dB, dC, bK int32
	var dD, bL, dE, dF, dG, bM, dH, dI, h, bN, dJ, dK, dL, dM, u, dN int32
	var bO, bP, an, aY, dO, dP, bQ, dQ, dR, bR, bS, dS, dT, dU, dV, k int32
	var dW, dX, dY, dZ, d0, d1, d2, bT, bU, bV, d3, ao, aZ, d4, bW, bX int32
	var bY, bZ, a0, b0, a1, L, N, ap, b1, d5, b2, b3, b4, b5, b6, w int32
	var d6, b7, d7, d8, b8, g, b9, ca, cb, a2, cc, a3, O, P, a4, d9 int32
	var ea, cd, ce, cf, aq, ar, eb, ec, ed, cg, ch, a5, ci, a6, Q, R int32
	var a7, ee, ef, cj, ck, cl, as, at, eg, eh, ei, cm, ej, S, au, cn int32
	var a8, T, U, a9, ek, el, co, cp, cq, av, aw, em, en, eo, cr, ba int32
	var cs, bb, V, W, bc, ep, eq, ct, cu, cv, ax, ay, er, es, et, cw int32
	var cx, az, eu, aA, ev, aB, ew, cy, aC, ex, bd, x, cz, cA, cB, cC int32
	var be, cD, cE, cF, bf, cG, cH, ey, X, cI, Y, ez, eA, eB, aD, eC int32
	var aE, eD, cJ, aF, eE, bg, y, cK, cL, cM, cN, bh, cO, cP, cQ, bi int32
	var cR, cS, eF, Z, cT, cU, eG, eH, eI, r, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, cV, eR, aa, cW, bj, cX, cY, cZ, eS, aG, bk, eT, c0, c1 int32
	var c2, c3, bl, c4, bm, c5, c6, aH, c7, eU, c8, c9, da, eV, db, eW int32
	var eX, eY, eZ, e0, aI, aJ, aK, aL, aM, aN, ab, ac, ad, ae, af, ag int32
	var ah, ai, z, A, B, C, D, E, F, G, H, dc, e1 int32
	var bn int64
	_ = eM
	n = 0
	dd = m.G0
	d = dd - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(b, uint32(d)+43)) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = n
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = bn
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = bn
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = bn
	bo = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(bo-3) <= 4294967293 {
		goto I
	}
	aO = l0 + 48
	df = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if df == 6 {
		goto J
	}
	m.StepsLeft = a - 1
	dg = Fn2829(m, aO, d+44, 1)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto K
	}
	di = *(*int32)(unsafe.Add(b, uint32(d)+44))
	o = di
L:
	if o == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(b, uint32(o)+12))
	aj = o + 16
	if aj&3 == 0 {
		v = aj
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if dk == 0 {
		goto M
	}
	ak = o + 17
	if ak&3 == 0 {
		v = ak
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if dl == 0 {
		I = ak
		goto e
	}
	al = o + 18
	if al&3 == 0 {
		v = al
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if dm == 0 {
		I = al
		goto e
	}
	am = o + 19
	if am&3 == 0 {
		v = am
		goto d
	}
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if dn == 0 {
		I = am
		goto e
	}
	aP = o + 20
	if aP&3 != 0 {
		I = aP
		goto e
	}
	v = aP
d:
	br = v - 5
	bs = v - 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = 4
	bu = br + bt
	aQ = bs + bt
	bv = *(*int32)(unsafe.Add(b, uint32(aQ)))
	bw = -2139062144
	if (16843008-bv|bv)&bw == bw {
		br = bu
		bs = aQ
		goto N
	}
	bx = bu
	aR = aQ
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = 1
	bz = bx + by
	do = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if do != 0 {
		bx = bz
		aR = aR + by
		goto O
	}
	I = bz
e:
	bA = I - aj
P:
	if dj == bA {
		goto s
	}
K:
	aT = 1
	aU = aO
	aV = 16
	aW = 9
t:
	m.StepsLeft = a - 1
	Fn2807(m, aW, aT, 0, aV, aU)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
u:
	m.G0 = d + 48
	m.StepsLeft = a
	return
m:
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(d)+43)))
	bE = 0
	m.StepsLeft = a - 1
	bF = Fn2415(m, o+16, 8515694, dt|8, bE, bE)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bF
	if bF == 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	dv = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = dv
	J = 0
	K = J
	bG = J
	p = J
	c = J
	s = J
	f = n
	q = n
	i = n
	l = n
	j = n
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bG != 0 {
		goto v
	}
	aX = 0
	dx = m.G0
	t = dx - 8208
	m.G0 = t
	base.MemoryFill(m, t, aX, int32(8193))
	e = d + 8
	dy = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bH = base.B2i32(dy == aX)
	bI = aX
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bH&1 != 0 {
		goto T
	}
	bL = bI
U:
	dE = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	dF = Fn2387(m, dE)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 0 {
		goto V
	}
	bM = 1
	dH = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if dH != 0 {
		goto W
	}
	h = bL
X:
	if base.B2i32(h == 13)|base.B2i32(uint32(h-9) < 2) != 0 {
		bH = bM
		bI = h
		goto S
	}
	switch h - 60 {
	case 0:
		g = bM
		goto b
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	switch h - 32 {
	case 0:
		goto aa
	case 1:
		goto w
	case 2:
		goto ab
	default:
	}
	if h == 47 {
		goto ac
	}
	if h != 39 {
		goto w
	}
ab:
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 0
	bN = h
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	dK = Fn2387(m, dJ)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 0 {
		an = bN
		goto x
	}
	dM = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	u = Fn2391(m, dM)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if u == 0 {
		goto y
	}
	if base.B2i32(u == h)|base.B2i32(u&-3 == 60) != 0 {
		an = u
		goto x
	}
	bO = *(*int32)(unsafe.Add(b, uint32(e)+20))
	*(*uint8)(unsafe.Add(b, uint32(t+bO))) = uint8(u)
	bP = bO + 1
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = bP
	if bP != 8192 {
		bN = u
		goto ad
	}
	an = u
x:
	if an&-3 != 60 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 1
y:
	aY = 7
	dO = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if dO == 0 {
		g = aY
		goto b
	}
	dP = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	bQ = Fn4609(m, dP+1)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = bQ
	dR = *(*int32)(unsafe.Add(b, uint32(e)+20))
	bR = dR + 1
	if bR == 0 {
		g = aY
		goto b
	}
	base.MemoryCopy(m, bQ, t, bR)
	g = aY
b:
	m.G0 = t + 8208
	if g != 6 {
		goto ae
	}
	if K == 1 {
		goto af
	}
	cg = 0
	if base.B2i32(l == cg)|base.B2i32(K != 3) == cg {
		goto ag
	}
	cm = 0
	if base.B2i32(p == cm)|base.B2i32(K != 4) == cm {
		goto z
	}
	ej = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if ej == 0 {
		ab = p
		ac = c
		ad = s
		ae = f
		af = q
		ag = i
		ah = l
		ai = j
		goto f
	}
	S = 0
	au = *(*int32)(unsafe.Add(b, uint32(d)+24))
	cn = int32(*(*uint8)(unsafe.Add(b, _consts[184])))
	if cn == S {
		av = au
		aw = S
		goto n
	}
	a8 = 8487577
	T = au
	U = cn
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if a9 == 0 {
		goto ai
	}
	if U == a9 {
		goto A
	}
	m.StepsLeft = a - 1
	ek = Fn6049(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	el = Fn6049(m, a9)
	b = m.M
	a = m.StepsLeft
	if ek == el {
		goto A
	}
	av = T
	aw = U
n:
	m.StepsLeft = a - 1
	em = Fn6049(m, aw)
	b = m.M
	a = m.StepsLeft
	en = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	m.StepsLeft = a - 1
	eo = Fn6049(m, en)
	b = m.M
	a = m.StepsLeft
	if em-eo == 0 {
		goto aj
	}
	ba = 0
	cs = int32(*(*uint8)(unsafe.Add(b, _consts[185])))
	if cs == ba {
		ax = au
		ay = ba
		goto o
	}
	bb = 8403302
	V = au
	W = cs
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bc == 0 {
		goto al
	}
	if W == bc {
		goto B
	}
	m.StepsLeft = a - 1
	ep = Fn6049(m, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eq = Fn6049(m, bc)
	b = m.M
	a = m.StepsLeft
	if ep == eq {
		goto B
	}
	ax = V
	ay = W
o:
	m.StepsLeft = a - 1
	er = Fn6049(m, ay)
	b = m.M
	a = m.StepsLeft
	es = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	m.StepsLeft = a - 1
	et = Fn6049(m, es)
	b = m.M
	a = m.StepsLeft
	if er-et != 0 {
		z = S
		A = p
		B = c
		C = s
		D = f
		E = q
		F = i
		G = l
		H = j
		goto c
	}
	cw = 1
	ab = cw
	ac = c
	ad = 0
	ae = f
	af = cw
	ag = i
	ah = l
	ai = j
f:
	z = 0
	A = ab
	B = ac
	C = ad
	D = ae
	E = af
	F = ag
	G = ah
	H = ai
c:
	dc = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if dc != 0 {
		goto am
	}
C:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = 0
	K = g
	bG = z
	p = A
	c = B
	s = C
	f = D
	q = E
	i = F
	l = G
	j = H
	goto R
I:
	bp = 1
	m.StepsLeft = a - 1
	Fn2806(m, bp, 2)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de == 0 {
		aT = n
		aU = n
		aV = n
		aW = bp
		goto t
	}
a:
	m.StepsLeft = a
	return
s:
	bB = 1
	if bo == bB {
		goto m
	}
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch dp - 2 {
	case 0:
		goto an
	case 1:
		bC = bB
		goto D
	default:
	}
	aS = 2
	bD = l0 - -64
	m.StepsLeft = a - 1
	dq = Fn2819(m, bD, d+43, aS)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto m
	}
	aT = aS
	aU = bD
	aV = aS
	aW = 9
	goto t
J:
	bq = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(d)+44)) = bq
	o = bq
	goto L
M:
	bA = 0
	goto P
D:
	*(*uint8)(unsafe.Add(b, uint32(d)+43)) = uint8(bC)
	goto m
an:
	bC = 0
	goto D
Q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto u
E:
	ab = cW
	ac = cV
	ad = 1
	ae = f
	af = q
	ag = i
	ah = l
	ai = 1
	goto f
g:
	ab = 0
	ac = c
	ad = aI
	ae = aJ
	af = aK
	ag = aL
	ah = aM
	ai = aN
	goto f
z:
	if s != 0 {
		goto ao
	}
	db = 0
	if q != 0 {
		goto ap
	}
	aI = db
	aJ = f
	aK = 0
	aL = i
	aM = l
	aN = j
	goto g
v:
	if f != 0 {
		goto aq
	}
ar:
	if c != 0 {
		goto as
	}
at:
	eL = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	eM = Fn2379(m, eL, 3)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto u
T:
	bJ = 0
	dz = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	dA = Fn2387(m, dz)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		g = bJ
		goto b
	}
	dC = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	bK = Fn2391(m, dC)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bK == 0 {
		g = bJ
		goto b
	}
	bL = bK
	goto U
V:
	g = 0
	goto b
W:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
	dI = *(*int32)(unsafe.Add(b, uint32(e)+8))
	h = dI
	goto X
aa:
	g = 5
	goto b
ac:
	g = 3
	goto b
Y:
	g = 4
	goto b
Z:
	g = 2
	goto b
w:
	if base.B2i32(uint32(h-48) < 10)|base.B2i32(uint32(h|32-97) < 26) == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 1
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(h)
	bS = h
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dS = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	dT = Fn2387(m, dS)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		w = bS
		goto p
	}
	dV = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	k = Fn2391(m, dV)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if k == 0 {
		goto aw
	}
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 26) == 0 {
		goto ax
	}
ay:
	b5 = *(*int32)(unsafe.Add(b, uint32(e)+20))
	*(*uint8)(unsafe.Add(b, uint32(t+b5))) = uint8(k)
	b6 = b5 + 1
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = b6
	if b6 != 8192 {
		bS = k
		goto av
	}
	w = k
p:
	if base.B2i32(w == 45)|base.B2i32(4294967269 < uint32(w|32-123)) == 0 {
		goto az
	}
aA:
	d6 = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	b7 = Fn4609(m, d6+1)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = b7
	d8 = *(*int32)(unsafe.Add(b, uint32(e)+20))
	b8 = d8 + 1
	if b8 != 0 {
		goto aB
	}
aC:
	g = 6
	goto b
au:
	g = 8
	goto b
aw:
	w = 0
	goto p
ax:
	dX = 8550481
	dY = int32(*(*uint8)(unsafe.Add(b, _consts[186])))
	if dY == k&255 {
		goto aD
	}
	dZ = 8550482
	d0 = int32(*(*uint8)(unsafe.Add(b, _consts[187])))
	if d0 == k&255 {
		L = dZ
		N = 4
		goto h
	}
	d1 = 8550483
	d2 = int32(*(*uint8)(unsafe.Add(b, _consts[188])))
	if d2 == k&255 {
		L = d1
		N = 3
		goto h
	}
	bT = 2
	bU = 8550484
	bV = k & 255
	d3 = int32(*(*uint8)(unsafe.Add(b, _consts[189])))
	if base.B2i32(bV == d3)|1 == 0 {
		goto aE
	}
	b0 = bU
	a1 = bT
aF:
	if a1 == 0 {
		goto aG
	}
	L = b0
	N = a1
h:
	ap = L
	b1 = N
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if k&255 == d5 {
		goto aI
	}
	b2 = 1
	b3 = b1 - b2
	if b3 != 0 {
		ap = ap + b2
		b1 = b3
		goto aH
	}
aG:
	b4 = 0
aJ:
	if b4 == 0 {
		w = k
		goto p
	}
	goto ay
aD:
	L = dX
	N = 5
	goto h
aE:
	ao = bU
	aZ = bT
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(ao)))
	bW = d4 ^ bV*16843009
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		L = ao
		N = aZ
		goto h
	}
	bY = 4
	bZ = ao + bY
	a0 = aZ - bY
	if 3 < uint32(a0) {
		ao = bZ
		aZ = a0
		goto aK
	}
	b0 = bZ
	a1 = a0
	goto aF
aI:
	b4 = ap
	goto aJ
az:
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 1
	goto aA
aB:
	base.MemoryCopy(m, b7, t, b8)
	goto aC
aL:
	if j != 0 {
		goto aM
	}
	if i == 0 {
		goto F
	}
aN:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
F:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = r
	z = ca
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = r
	goto c
aO:
	cx = 1
	if p == 0 {
		aI = s
		aJ = f
		aK = q
		aL = i
		aM = cx
		aN = j
		goto g
	}
	az = 0
	aI = az
	aJ = f
	aK = az
	aL = az
	aM = cx
	aN = az
	goto g
ae:
	if g == 0 {
		goto v
	}
	if p != 0 {
		goto aP
	}
	b9 = 1
aQ:
	if b9 == 0 {
		goto z
	}
	ca = 0
	switch g - 1 {
	case 0:
		goto aO
	case 1:
		goto aL
	default:
		z = ca
		A = p
		B = c
		C = s
		D = f
		E = q
		F = i
		G = l
		H = j
		goto c
	}
aP:
	b9 = base.B2i32(K != 4) | base.B2i32(g != 7)
	goto aQ
af:
	cb = *(*int32)(unsafe.Add(b, uint32(d)+24))
	a2 = 0
	cc = int32(*(*uint8)(unsafe.Add(b, _consts[190])))
	if cc == a2 {
		aq = cb
		ar = a2
		goto q
	}
	a3 = 8516212
	O = cb
	P = cc
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if a4 == 0 {
		goto aS
	}
	if P == a4 {
		goto G
	}
	m.StepsLeft = a - 1
	d9 = Fn6049(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ea = Fn6049(m, a4)
	b = m.M
	a = m.StepsLeft
	if d9 == ea {
		goto G
	}
	aq = O
	ar = P
q:
	m.StepsLeft = a - 1
	eb = Fn6049(m, ar)
	b = m.M
	a = m.StepsLeft
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	m.StepsLeft = a - 1
	ed = Fn6049(m, ec)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = base.B2i32(eb-ed == 0)
	ab = p
	ac = c
	ad = s
	ae = f
	af = q
	ag = i
	ah = l
	ai = j
	goto f
aT:
	aq = ce
	ar = a2
	goto q
aS:
	aq = O
	ar = P
	goto q
G:
	cd = 1
	ce = O + cd
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if cf != 0 {
		a3 = a3 + cd
		O = ce
		P = cf
		goto aR
	}
	goto aT
ag:
	ch = *(*int32)(unsafe.Add(b, uint32(d)+24))
	a5 = 0
	ci = int32(*(*uint8)(unsafe.Add(b, _consts[191])))
	if ci == a5 {
		as = ch
		at = a5
		goto r
	}
	a6 = 8512369
	Q = ch
	R = ci
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if a7 == 0 {
		goto aV
	}
	if R == a7 {
		goto H
	}
	m.StepsLeft = a - 1
	ee = Fn6049(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ef = Fn6049(m, a7)
	b = m.M
	a = m.StepsLeft
	if ee == ef {
		goto H
	}
	as = Q
	at = R
r:
	m.StepsLeft = a - 1
	eg = Fn6049(m, at)
	b = m.M
	a = m.StepsLeft
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	m.StepsLeft = a - 1
	ei = Fn6049(m, eh)
	b = m.M
	a = m.StepsLeft
	z = base.B2i32(eg-ei == 0)
	A = p
	B = c
	C = s
	D = f
	E = q
	F = i
	G = 1
	H = j
	goto c
aW:
	as = ck
	at = a5
	goto r
aV:
	as = Q
	at = R
	goto r
H:
	cj = 1
	ck = Q + cj
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if cl != 0 {
		a6 = a6 + cj
		Q = ck
		R = cl
		goto aU
	}
	goto aW
aX:
	av = cp
	aw = S
	goto n
ai:
	av = T
	aw = U
	goto n
A:
	co = 1
	cp = T + co
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if cq != 0 {
		a8 = a8 + co
		T = cp
		U = cq
		goto ah
	}
	goto aX
aj:
	cr = 1
	z = S
	A = cr
	B = c
	C = cr
	D = f
	E = 0
	F = i
	G = l
	H = j
	goto c
aY:
	ax = cu
	ay = ba
	goto o
al:
	ax = V
	ay = W
	goto o
B:
	ct = 1
	cu = V + ct
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if cv != 0 {
		bb = bb + ct
		V = cu
		W = cv
		goto ak
	}
	goto aY
aM:
	if c&3 == 0 {
		x = c
		goto i
	}
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if eu == 0 {
		goto aZ
	}
	aA = c + 1
	if aA&3 == 0 {
		x = aA
		goto i
	}
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if ev == 0 {
		X = aA
		goto j
	}
	aB = c + 2
	if aB&3 == 0 {
		x = aB
		goto i
	}
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if ew == 0 {
		X = aB
		goto j
	}
	cy = 3
	aC = c + cy
	if aC&cy == 0 {
		x = aC
		goto i
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if ex == 0 {
		X = aC
		goto j
	}
	bd = c + 4
	if bd&3 != 0 {
		X = bd
		goto j
	}
	x = bd
i:
	cz = x - 5
	cA = x - 4
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = 4
	cC = cz + cB
	be = cA + cB
	cD = *(*int32)(unsafe.Add(b, uint32(be)))
	cE = -2139062144
	if (16843008-cD|cD)&cE == cE {
		cz = cC
		cA = be
		goto a0
	}
	cF = cC
	bf = be
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = 1
	cH = cF + cG
	ey = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if ey != 0 {
		cF = cH
		bf = bf + cG
		goto a1
	}
	X = cH
j:
	cI = X - c
a2:
	Y = c
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) < uint32(c+cI) {
		goto a4
	}
	if c&3 == 0 {
		y = c
		goto k
	}
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if eB == 0 {
		goto a5
	}
	aD = c + 1
	if aD&3 == 0 {
		y = aD
		goto k
	}
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if eC == 0 {
		Z = aD
		goto l
	}
	aE = c + 2
	if aE&3 == 0 {
		y = aE
		goto k
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if eD == 0 {
		Z = aE
		goto l
	}
	cJ = 3
	aF = c + cJ
	if aF&cJ == 0 {
		y = aF
		goto k
	}
	eE = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if eE == 0 {
		Z = aF
		goto l
	}
	bg = c + 4
	if bg&3 != 0 {
		Z = bg
		goto l
	}
	y = bg
k:
	cK = y - 5
	cL = y - 4
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cM = 4
	cN = cK + cM
	bh = cL + cM
	cO = *(*int32)(unsafe.Add(b, uint32(bh)))
	cP = -2139062144
	if (16843008-cO|cO)&cP == cP {
		cK = cN
		cL = bh
		goto a6
	}
	cQ = cN
	bi = bh
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = 1
	cS = cQ + cR
	eF = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if eF != 0 {
		cQ = cS
		bi = bi + cR
		goto a7
	}
	Z = cS
l:
	cT = Z - c
a8:
	if i != 0 {
		goto a9
	}
	cU = 8581403
ba:
	m.StepsLeft = a - 1
	Fn2854(m, l1, c, cT, cU)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if f != 0 {
		goto aN
	}
	goto F
aZ:
	cI = 0
	goto a2
a4:
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(ez)+uint32(_consts[181]))))
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(eA)
	Y = Y + 1
	goto a3
a5:
	cT = 0
	goto a8
a9:
	cU = f
	goto ba
aq:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto ar
as:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto at
ao:
	if c != 0 {
		goto bb
	}
bc:
	eP = *(*int32)(unsafe.Add(b, uint32(d)+24))
	eQ = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	cV = Fn4620(m, eP, eQ)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aa = cV
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = 0
	if aa == cW {
		goto E
	}
	bj = int32(*(*int8)(unsafe.Add(b, uint32(aa))))
	if bj == 0 {
		goto E
	}
	cX = 8570516
	cY = 13
	cZ = bj & 255
	eS = int32(*(*uint8)(unsafe.Add(b, _consts[192])))
	if base.B2i32(cZ == eS)|0 == 0 {
		goto be
	}
	c4 = cX
	bm = cY
bf:
	if bm == 0 {
		goto bg
	}
	c5 = c4
	c6 = bm
bh:
	aH = c5
	c7 = c6
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if bj&255 == eU {
		goto bj
	}
	c8 = 1
	c9 = c7 - c8
	if c9 != 0 {
		aH = aH + c8
		c7 = c9
		goto bi
	}
bg:
	da = 0
bk:
	if da != 0 {
		goto bl
	}
bm:
	aa = aa + 1
	goto bd
bb:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bc
be:
	aG = cX
	bk = cY
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eT = *(*int32)(unsafe.Add(b, uint32(aG)))
	c0 = eT ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		c5 = aG
		c6 = bk
		goto bh
	}
	c2 = 4
	c3 = aG + c2
	bl = bk - c2
	if 3 < uint32(bl) {
		aG = c3
		bk = bl
		goto bn
	}
	c4 = c3
	bm = bl
	goto bf
bj:
	da = aH
	goto bk
bl:
	eV = 95
	*(*uint8)(unsafe.Add(b, uint32(aa))) = uint8(eV)
	goto bm
ap:
	if f != 0 {
		goto bo
	}
bp:
	eX = *(*int32)(unsafe.Add(b, uint32(d)+24))
	eY = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	eZ = Fn4620(m, eX, eY)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aI = db
	aJ = eZ
	aK = 1
	aL = 1
	aM = l
	aN = j
	goto g
bo:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto bp
am:
	m.StepsLeft = a - 1
	Fn4610(m, dc)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto C
	goto C
}
func Fn2513(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, P, y, Q, R, z, g, au, b, av, aw, ax, ay, S, az, aA int32
	var T, aB, aC, aD, r, s, A, B, aE, aF, aG, U, aH, aI, aJ, V int32
	var W, aK, aL, X, aM, t, C, d, e, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, Y, a1, a2, Z, a3, a4, a5, u, v int32
	var D, a6, E, a7, a8, a9, aa, ba, bb, bc, ab, ac, bd, be, F, bf int32
	var l, ad, n, ae, G, af, ag, H, h, bg, f, bh, bi, o, ah, I int32
	var ai, aj, J, i, bj, K, bk, p, bl, ak, al, bm, bn, bo, bp, bq int32
	var am, br, bs, bt, an, ao, bu, bv, ap, bw, w, L, bx, q, aq, N int32
	var ar, as, O, j, by, x, at int32
	var bz, bA, bB, bC int64
	k = *(*int32)(unsafe.Add(a, _consts[193]))
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 328 <= uint32(P-y) {
		goto h
	}
	Q = 344
	R = P - k
	if uint32(R) <= uint32(Q) {
		goto i
	}
	z = R
j:
	m.StepsLeft = c - 1
	g = Fn4609(m, z)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[193])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + z
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 344
	b = g + 16
k:
	base.MemoryCopy(m, b, l0, int32(328))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av & -129
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	if aw&128 != 0 {
		goto l
	}
	S = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	T = Fn4609(m, aA<<4)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = aC
	s = T
	A = aD << 4
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bA
	B = 16
	r = r + B
	s = s + B
	A = A - B
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 328
	b = y
	goto k
i:
	z = Q
	goto j
a:
	m.StepsLeft = c
	return 0
l:
	m.StepsLeft = c - 1
	ax = Fn4557(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = ax
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1473
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if aE&8 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	U = Fn4609(m, aF*24-aG<<2)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = aJ << 2
	W = aI*24 - V
	if W != 0 {
		goto o
	}
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = U - aL<<2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	aM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = X
	C = aM * 24
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	e = Fn2522(m, d, b)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	aO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aO == d {
		goto r
	}
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d == aP {
		goto t
	}
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d == aQ {
		goto v
	}
w:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if d == aR {
		goto x
	}
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if d == aS {
		goto z
	}
A:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d == aT {
		goto B
	}
C:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d == aU {
		goto D
	}
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d == aV {
		goto F
	}
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if d == aW {
		goto H
	}
I:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d == aX {
		goto J
	}
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if d == aY {
		goto L
	}
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if d == aZ {
		goto N
	}
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if d == a0 {
		goto P
	}
Q:
	Y = 24
	t = t + Y
	C = C - Y
	goto q
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1 == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Z = Fn4609(m, a2<<4)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = a4
	v = Z
	D = a5 << 4
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = a6
	*(*int64)(unsafe.Add(a, uint32(v))) = bB
	E = 16
	u = u + E
	v = v + E
	D = D - E
	goto R
o:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, U, aK+V, W)
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
	goto Q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if a7&8 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	aa = Fn4609(m, a8*24-a9<<2)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = bc << 2
	ac = bb*24 - ab
	if ac != 0 {
		goto S
	}
T:
	be = *(*int32)(unsafe.Add(a, uint32(b)+96))
	F = aa - be<<2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = F
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == F+bf*24 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, _consts[193]))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 40 <= uint32(ae-G) {
		goto V
	}
	af = 56
	ag = ae - n
	if uint32(ag) <= uint32(af) {
		goto W
	}
	H = ag
X:
	m.StepsLeft = c - 1
	h = Fn4609(m, H)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[193])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + H
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 56
	f = h + 16
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	base.MemoryCopy(m, f, ad, int32(40))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f
	m.StepsLeft = c - 1
	Fn2518(m, f+24)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bi == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[193]))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 8 <= uint32(ah-I) {
		goto Z
	}
	ai = 24
	aj = ah - o
	if uint32(aj) <= uint32(ai) {
		goto aa
	}
	J = aj
ab:
	m.StepsLeft = c - 1
	i = Fn4609(m, J)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[193])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + J
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 24
	K = i + 16
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	bC = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bC
	p = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 8 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(bl+p)))
	if ak != 0 {
		goto ae
	}
af:
	p = p + 4
	goto ad
e:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bo&8 != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	am = Fn4609(m, bp*24-bq<<2)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	an = bt << 2
	ao = bs*24 - an
	if ao != 0 {
		goto ag
	}
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ap = am - bv<<2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
	bw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	w = ap
	L = bw * 24
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if L == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	q = *(*int32)(unsafe.Add(a, _consts[193]))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 40 <= uint32(aq-N) {
		goto aj
	}
	ar = 56
	as = aq - q
	if uint32(as) <= uint32(ar) {
		goto ak
	}
	O = as
al:
	m.StepsLeft = c - 1
	j = Fn4609(m, O)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[193])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + O
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 56
	x = j + 16
am:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	base.MemoryCopy(m, x, bx, int32(40))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = b
	at = 24
	w = w + at
	L = L - at
	goto ai
S:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, aa, bd+ab, ac)
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 40
	f = G
	goto Y
W:
	H = af
	goto X
f:
	l = l + 24
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 8
	K = I
	goto ac
aa:
	J = ai
	goto ab
ae:
	m.StepsLeft = c - 1
	al = Fn2522(m, ak, b)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(bn+p))) = al
	goto af
g:
	m.StepsLeft = c
	return b
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	base.MemoryCopy(m, am, bu+an, ao)
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 40
	x = N
	goto am
ak:
	O = ar
	goto al
}
func Fn2771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bi, c, d, bj, bk, bl, af, A, bm, ag, bn, ah, bo, bp, B, bq int32
	var br, k, bs, bt, bu, bv, g, ai, C, bw, aj, bx, ak, by, bz, D int32
	var bA, bB, l, bC, bD, bE, bF, h, al, E, bG, am, bH, an, bI, bJ int32
	var F, bK, bL, bM, bN, bO, G, bP, H, bQ, bR, bS, bT, bU, ao, bV int32
	var bW, bX, ap, bY, n, bZ, aq, ar, I, J, as, at, b0, b1, au, u int32
	var av, v, aw, ax, b2, K, b3, b4, ay, o, az, b5, b6, L, N, aA int32
	var b7, b8, b9, aB, ca, cb, aC, O, cc, aD, cd, aE, ce, cf, cg, ch int32
	var i, p, ci, aF, aG, P, Q, aH, aI, cj, ck, aJ, w, aK, x, aL int32
	var q, cl, aM, aN, R, S, aO, aP, cm, cn, aQ, y, aR, z, aS, aT int32
	var T, co, aU, cp, aV, cq, cr, U, cs, ct, r, cu, cv, cw, cx, e int32
	var aW, V, cy, aX, cz, aY, cA, cB, W, cC, cD, cE, cF, cG, X, cH int32
	var cI, cJ, cK, aZ, a0, cL, cM, cN, a1, cO, a2, cP, cQ, cR, Y, cS int32
	var a3, Z, cT, a4, cU, a5, cV, cW, aa, cX, cY, s, cZ, c0, c1, c2 int32
	var j, a6, ab, c3, a7, c4, a8, c5, c6, ac, c7, c8, t, c9, da, db int32
	var dc, f, a9, ad, dd, ba, de, bb, df, dg, ae, dh, di, dj, dk, dl int32
	var bc, dm, bd, be, dn, do, dp, bf, dq, dr, ds, bg, dt, du, dv, dw int32
	var bh, dx, dy, dz int32
	var dA int64
	bi = m.G0
	c = bi - 112
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	m.StepsLeft = b - 1
	Fn4337(m, 11252712)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[195])) = 0
	bk = *(*int32)(unsafe.Add(a, _consts[16]))
	if bk != d {
		goto s
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[196]))
	if af != A {
		goto u
	}
	ah = A
v:
	bo = *(*int32)(unsafe.Add(a, _consts[180]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+108))
	m.StepsLeft = b - 1
	B = Fn2912(m, ah, l0, bp, 0, c+96)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if br == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	bu = Fn4361(m, B)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = bu
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, _consts[196]))
	if ai != C {
		goto x
	}
	ak = C
y:
	by = *(*int32)(unsafe.Add(a, _consts[180]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = b - 1
	D = Fn2912(m, ak, l0, bz, 1, c+96)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bB == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	bE = Fn4361(m, D)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	h = bE
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	if al != E {
		goto A
	}
	an = E
B:
	bI = *(*int32)(unsafe.Add(a, _consts[180]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	m.StepsLeft = b - 1
	F = Fn2912(m, an, l0, bJ, 1, c+96)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bL == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	bN = Fn4350(m, F, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	G = bN
D:
	bP = *(*int32)(unsafe.Add(a, _consts[16]))
	if d == bP {
		goto E
	}
	H = 32832
F:
	m.StepsLeft = b - 1
	Fn2772(m, H, h, G, g)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[197]))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32, int32, int32, int32))(m, H, h, G, g)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bT&64 != 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = bU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
k:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bW&64 != 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = bX - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
b:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = dw - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh
	if bh == 0 {
		goto G
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dy&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
H:
	n = *(*int32)(unsafe.Add(a, _consts[198]))
	if n != d {
		goto I
	}
J:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)+220))
	K = 0
	m.StepsLeft = b - 1
	Fn4111(m, b2, l0, ax, c+80, K, K, K)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b4 != 0 {
		goto l
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if ay == 10 {
		goto K
	}
	aB = ay
L:
	if aB&255 != 6 {
		goto M
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[196]))
	if aC != O {
		goto N
	}
	aE = O
O:
	ce = *(*int32)(unsafe.Add(a, _consts[180]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+116))
	m.StepsLeft = b - 1
	Fn2907(m, aE, l0, cf, c+80)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4337(m, c+80)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[196]))
	if d == p {
		goto e
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ci&1 != 0 {
		goto P
	}
	aJ = d
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = base.B2i32(w == p)
	if w == p {
		x = aK
		goto f
	}
	if w != 0 {
		aJ = w
		goto Q
	}
	x = aK
f:
	aL = x
R:
	if aL != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[199]))
	if d == q {
		goto e
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if cl&1 != 0 {
		goto S
	}
	aQ = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = base.B2i32(y == q)
	if y == q {
		z = aR
		goto g
	}
	if y != 0 {
		aQ = y
		goto T
	}
	z = aR
g:
	aS = z
U:
	if aS == 0 {
		a2 = 0
		goto m
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, _consts[196]))
	if aT != T {
		goto V
	}
	aV = T
W:
	cq = *(*int32)(unsafe.Add(a, _consts[180]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.StepsLeft = b - 1
	U = Fn2912(m, aV, i, cr, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if ct == 6 {
		goto X
	}
	m.StepsLeft = b - 1
	cw = Fn4361(m, U)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e = cw
n:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = *(*int32)(unsafe.Add(a, _consts[196]))
	if aW != V {
		goto Y
	}
	aY = V
Z:
	cA = *(*int32)(unsafe.Add(a, _consts[180]))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	m.StepsLeft = b - 1
	W = Fn2912(m, aY, i, cB, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cD == 4 {
		goto aa
	}
	m.StepsLeft = b - 1
	cF = Fn4350(m, W, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	X = cF
ab:
	if e == 0 {
		a2 = X
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cK + aZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cJ + aZ
	if cH != 0 {
		goto ac
	}
	a0 = 0
ad:
	m.StepsLeft = b - 1
	Fn2773(m, 2, a0, X, 8563506, c+32)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cM&64 != 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, _consts[196]))
	if a3 != Z {
		goto ae
	}
	a5 = Z
af:
	cV = *(*int32)(unsafe.Add(a, _consts[180]))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+116))
	m.StepsLeft = b - 1
	aa = Fn2912(m, a5, l0, cW, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if cY == 6 {
		goto ag
	}
	m.StepsLeft = b - 1
	c1 = Fn4361(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	j = c1
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[196]))
	if a6 != ab {
		goto ah
	}
	a8 = ab
ai:
	c5 = *(*int32)(unsafe.Add(a, _consts[180]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.StepsLeft = b - 1
	ac = Fn2912(m, a8, l0, c6, 1, c+96)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if c8 == 6 {
		goto aj
	}
	m.StepsLeft = b - 1
	db = Fn4361(m, ac)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	f = db
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[196]))
	if a9 != ad {
		goto ak
	}
	bb = ad
al:
	df = *(*int32)(unsafe.Add(a, _consts[180]))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	m.StepsLeft = b - 1
	ae = Fn2912(m, bb, l0, dg, 1, c+96)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if di == 4 {
		goto am
	}
	m.StepsLeft = b - 1
	dk = Fn4350(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bc = dk
an:
	if f != 0 {
		goto ao
	}
	be = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn2773(m, l1|32768, be, bc, 8449617, c)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if do&64 != 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = dp - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
q:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dr&64 != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = ds - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
s:
	bl = *(*int32)(unsafe.Add(a, _consts[200]))
	if d != bl {
		goto H
	}
	goto t
u:
	m.StepsLeft = b - 1
	bm = Fn4407(m, af, A)
	a = m.M
	b = m.StepsLeft
	if bm&1 != 0 {
		goto aq
	}
	ag = 11250216
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bn
	goto v
aq:
	ag = 11250092
	goto ar
w:
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bs&64 != 0 {
		g = k
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bt + 1
	g = k
	goto i
x:
	m.StepsLeft = b - 1
	bw = Fn4407(m, ai, C)
	a = m.M
	b = m.StepsLeft
	if bw&1 != 0 {
		goto as
	}
	aj = 11250216
at:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bx
	goto y
as:
	aj = 11250092
	goto at
z:
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bC&64 != 0 {
		h = l
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
	h = l
	goto j
A:
	m.StepsLeft = b - 1
	bG = Fn4407(m, al, E)
	a = m.M
	b = m.StepsLeft
	if bG&1 != 0 {
		goto au
	}
	am = 11250216
av:
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bH
	goto B
au:
	am = 11250092
	goto av
C:
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	G = bM
	goto D
E:
	H = 32772
	goto F
aw:
	if base.B2i32(d == 11250240)|base.B2i32(d == 11250568) != 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = du + 16
	m.StepsLeft = b - 1
	Fn4545(m, l1, 8430770, c - -64)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
I:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bZ&1 != 0 {
		goto ax
	}
	au = d
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(u == n)
	if u == n {
		v = av
		goto h
	}
	if u != 0 {
		au = u
		goto ay
	}
	v = av
h:
	aw = v
az:
	if aw == 0 {
		goto aw
	}
	goto J
ax:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aq == 0 {
		goto aA
	}
	ar = aq + 1
	I = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = ar - 1
	as = 0
	at = base.B2i32(J != as)
	if J == as {
		v = at
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+284))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+I)))
	if b1 != n {
		ar = J
		I = I + 4
		goto aB
	}
	v = at
	goto h
aA:
	aw = 0
	goto az
K:
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if az == 1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az - 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aA
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	if aA&65280 == 0 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b8 + 1
r:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	aB = b9
	goto L
aC:
	dA = *(*int64)(unsafe.Add(a, uint32(o)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b5
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dA
	m.StepsLeft = b - 1
	Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto r
M:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8472767, c+48)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto l
N:
	m.StepsLeft = b - 1
	cc = Fn4407(m, aC, O)
	a = m.M
	b = m.StepsLeft
	if cc&1 != 0 {
		goto aD
	}
	aD = 11250216
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cd
	goto O
aD:
	aD = 11250092
	goto aE
m:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cR + Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cQ + Y
	m.StepsLeft = b - 1
	Fn2773(m, 2, 0, a2, 8563506, c+Y)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
P:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aF == 0 {
		goto aF
	}
	aG = aF + 1
	P = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aG - 1
	aH = 0
	aI = base.B2i32(Q != aH)
	if Q == aH {
		x = aI
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+284))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+P)))
	if ck != p {
		aG = Q
		P = P + 4
		goto aG
	}
	x = aI
	goto f
aF:
	aL = 0
	goto R
S:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if aM == 0 {
		goto aH
	}
	aN = aM + 1
	R = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aN - 1
	aO = 0
	aP = base.B2i32(S != aO)
	if S == aO {
		z = aP
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+284))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+R)))
	if cn != q {
		aN = S
		R = R + 4
		goto aI
	}
	z = aP
	goto g
aH:
	aS = 0
	goto U
V:
	m.StepsLeft = b - 1
	co = Fn4407(m, aT, T)
	a = m.M
	b = m.StepsLeft
	if co&1 != 0 {
		goto aJ
	}
	aU = 11250216
aK:
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cp
	goto W
aJ:
	aU = 11250092
	goto aK
X:
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cu&64 != 0 {
		e = r
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cv + 1
	e = r
	goto n
Y:
	m.StepsLeft = b - 1
	cy = Fn4407(m, aW, V)
	a = m.M
	b = m.StepsLeft
	if cy&1 != 0 {
		goto aL
	}
	aX = 11250216
aM:
	cz = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cz
	goto Z
aL:
	aX = 11250092
	goto aM
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	X = cE
	goto ab
ac:
	a0 = e
	goto ad
ae:
	m.StepsLeft = b - 1
	cT = Fn4407(m, a3, Z)
	a = m.M
	b = m.StepsLeft
	if cT&1 != 0 {
		goto aN
	}
	a4 = 11250216
aO:
	cU = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cU
	goto af
aN:
	a4 = 11250092
	goto aO
ag:
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cZ&64 != 0 {
		j = s
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
	j = s
	goto o
ah:
	m.StepsLeft = b - 1
	c3 = Fn4407(m, a6, ab)
	a = m.M
	b = m.StepsLeft
	if c3&1 != 0 {
		goto aP
	}
	a7 = 11250216
aQ:
	c4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = c4
	goto ai
aP:
	a7 = 11250092
	goto aQ
aj:
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if c9&64 != 0 {
		f = t
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = da + 1
	f = t
	goto p
ak:
	m.StepsLeft = b - 1
	dd = Fn4407(m, a9, ad)
	a = m.M
	b = m.StepsLeft
	if dd&1 != 0 {
		goto aR
	}
	ba = 11250216
aS:
	de = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = de
	goto al
aR:
	ba = 11250092
	goto aS
am:
	dj = *(*int32)(unsafe.Add(a, uint32(ae)))
	bc = dj
	goto an
ao:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dm != 0 {
		goto aT
	}
	bd = 0
aU:
	be = bd
	goto ap
aT:
	bd = f
	goto aU
G:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2842(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, n, bm, L, ap, bn, bo, g, h, aq, bp, bq, ar, br, bs, u int32
	var bt, bu, i, N, bv, O, bw, e, j, bx, as, by, at, au, bz, bA int32
	var v, av, bB, bC, P, Q, bD, aw, R, ax, w, x, bE, ay, bF, bG int32
	var az, S, aA, T, U, bH, o, bI, bJ, aB, aC, bK, bL, aD, bM, V int32
	var bN, bO, W, bP, X, bQ, bR, y, bS, aE, aF, bT, z, p, aG, Y int32
	var aH, aI, Z, k, bU, aJ, q, bV, bW, A, B, aa, aK, bX, r, aL int32
	var aM, bY, aN, bZ, aO, ab, aP, ac, ad, b0, b1, ae, b2, aQ, b3, b4 int32
	var b5, b6, b7, b8, C, af, b9, ag, ca, cb, aR, cc, cd, ce, aS, cf int32
	var cg, ch, ci, d, c, cj, aT, ck, aU, cl, cm, cn, aV, co, aW, cp int32
	var aX, aY, cq, cr, D, cs, ct, s, ah, aZ, cu, a0, cv, a1, l, a2 int32
	var cw, cx, cy, cz, a3, E, t, cA, cB, cC, a4, cD, a5, cE, a6, a7 int32
	var F, cF, cG, G, cH, a8, cI, cJ, cK, f, a9, cL, cM, ai, aj, cN int32
	var ba, ak, bb, H, I, cO, bc, cP, cQ, bd, al, be, am, an, cR, bf int32
	var cS, cT, cU, bg, cV, ao, cW, cX, J, cY, cZ, c0, bh, c1, c2, c3 int32
	var bi, c4, c5, c6, bj, bk, bl int32
	_, _, _, _ = bB, cJ, cL, cT
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K&4096 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		g = 0
		h = K
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(bm+n)))
	if L != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bn = Fn2840(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = bn
	h = K
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq != 0 {
		goto H
	}
I:
	if h&16777216 == 0 {
		goto o
	}
	if n != 0 {
		goto J
	}
	u = l0 + 128
p:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	i = bu
	N = bt * 24
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto o
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bv == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bw != 11 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	j = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if l0 != j {
		goto L
	}
	aB = j
	aC = O
M:
	m.StepsLeft = b - 1
	bK = Fn2841(m, aC, e, aB)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto c
	}
e:
	aD = 24
	i = i + aD
	N = N - aD
	goto K
c:
	m.StepsLeft = b
	return -1
q:
	m.StepsLeft = b
	return bl
b:
	bl = 0
	goto q
G:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ap&4096 == 0 {
		g = L
		h = ap
		goto n
	}
	goto b
a:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	bp = Fn2842(m, aq)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto c
	}
	goto I
o:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bM == 0 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if V&1 != 0 {
		goto O
	}
	W = V
P:
	if W != 0 {
		y = W
		goto f
	}
	m.StepsLeft = b - 1
	Fn2579(m, l0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if X&1 == 0 {
		y = X
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+X)))
	y = bR
f:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aE = 0
	if base.B2i32(n == aE)|base.B2i32(h&33554432 == aE) != 0 {
		ab = bS
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF != 0 {
		ab = aF
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = bT << 4
	p = *(*int32)(unsafe.Add(a, _consts[193]))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(z) <= uint32(aG-Y) {
		goto Q
	}
	aH = z + 16
	aI = aG - p
	if uint32(aI) < uint32(aH) {
		goto R
	}
	Z = aI
S:
	m.StepsLeft = b - 1
	k = Fn4609(m, Z)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[193])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + Z
	aJ = k + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ + z
	q = aJ
T:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + bW
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = 4
	bX = *(*int32)(unsafe.Add(a, uint32(B+aK)))
	r = q + A
	aL = 8
	aM = *(*int32)(unsafe.Add(a, uint32(B+aL)))
	*(*int32)(unsafe.Add(a, uint32(r+aL))) = aM
	*(*int32)(unsafe.Add(a, uint32(r+aK))) = bX
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aM&65280 != 0 {
		goto V
	}
W:
	aN = 12
	bZ = *(*int32)(unsafe.Add(a, uint32(B+aN)))
	*(*int32)(unsafe.Add(a, uint32(r+aN))) = bZ
	aO = 16
	if r+aO != q+bV<<4 {
		A = A + aO
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	ab = q
r:
	if h&100663296 == 0 {
		goto g
	}
	aP = 0
	ac = aP
	ad = aP
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ac) < uint32(b0) {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b6 == 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	C = b8
	af = b7 * 24
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if b9 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if ca&16 == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	aR = y + cb<<4
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if cc != 11 {
		goto h
	}
	m.StepsLeft = b - 1
	cd = Fn2843(m, aR, ag)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto c
	}
h:
	aS = 24
	C = C + aS
	af = af - aS
	goto Z
J:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ar != 0 {
		u = ar
		goto p
	}
	m.StepsLeft = b - 1
	br = Fn2839(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	u = br
	goto p
L:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if bx&1 == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if as == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(by+as)))
	if at != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	bz = Fn2839(m, j)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	v = bz
t:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av == 0 {
		goto ac
	}
	P = av
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(Q+(bD|P)<<2)))
	if aw == -1 {
		goto u
	}
	R = aw + Q
	ax = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if ax == e {
		T = R
		goto v
	}
	w = R
	x = ax
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bE != P) != 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ay != bF {
		goto w
	}
	m.StepsLeft = b - 1
	bG = Fn6131(m, x+16, e+16, ay)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		T = w
		goto v
	}
w:
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if az == -1 {
		goto u
	}
	S = az + Q
	aA = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aA != e {
		w = S
		x = aA
		goto ae
	}
	T = S
v:
	U = T
af:
	if U != 0 {
		goto ag
	}
	o = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bI != 11 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aB = bJ
	aC = o
	goto M
s:
	v = j + 128
	goto t
aa:
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au != 0 {
		v = au
		goto t
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	bB = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = bC
	goto ad
u:
	U = 0
	goto af
ag:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	o = bH
	goto ah
N:
	y = 0
	goto f
O:
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+V)))
	W = bO
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + z
	q = Y
	goto T
R:
	Z = aH
	goto S
V:
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY + 1
	goto W
g:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cf != 2 {
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cg&16 == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if ch == 0 {
		goto d
	}
	ci = m.G0
	d = ci - 48
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = b - 1
	Fn4429(m, c, aT, 80, aT)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aU == 0 {
		goto x
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cl != 2 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+aU)))
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = c
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if co&1 == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aW == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(cp+aW)))
	if aX != 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	cq = Fn2839(m, l0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	D = cq
z:
	cs = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+16))
	s = ct
	ah = cs * 24
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 0
	if ah == aZ {
		bj = aZ
		goto A
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if cu == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+12)))
	if cv&64 == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+56)))
	if a1 != a2 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s+20)))
	E = l + 32
	if a1 == 4 {
		goto an
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+48))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a9 == 0 {
		goto ao
	}
	ai = a9
ap:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aj+(cN|ai)<<2)))
	if ba == -1 {
		goto B
	}
	ak = ba + aj
	bb = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bb == f {
		am = ak
		goto C
	}
	H = ak
	I = bb
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if base.B2i32(I == 0)|base.B2i32(cO != ai) != 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bc != cP {
		goto D
	}
	m.StepsLeft = b - 1
	cQ = Fn6131(m, I+16, f+16, bc)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		am = H
		goto C
	}
D:
	bd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bd == -1 {
		goto B
	}
	al = bd + aj
	be = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if be != f {
		H = al
		I = be
		goto aq
	}
	am = al
C:
	an = am
ar:
	if an != 0 {
		goto as
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+41)))
	if cR != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	cT = Fn4455(m, c, f, E)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
i:
	bg = 24
	s = s + bg
	ah = ah - bg
	goto al
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ae = *(*int32)(unsafe.Add(a, uint32(b1+ad)))
	if ae == 0 {
		goto E
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQ = ab + (b2-32)&-16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if b3 != 11 {
		goto E
	}
	m.StepsLeft = b - 1
	b4 = Fn2843(m, aQ, ae)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto c
	}
E:
	ac = ac + 1
	ad = ad + 4
	goto X
d:
	bk = h&-117444609 | 4096
	if n != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bk
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = c
	goto ai
y:
	D = l0 + 128
	goto z
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY != 0 {
		D = aY
		goto z
	}
	goto ak
A:
	m.G0 = d + 48
	if bj == -1 {
		bl = -1
		goto q
	}
	goto d
j:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cZ&64 != 0 {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4476(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if c2&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
k:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if bi == 0 {
		goto F
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c4 != 2 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+bi)))
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = 0
ax:
	bj = -1
	goto A
as:
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a3 + J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV + J
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cX + J
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8433699, d+J)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto j
ay:
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + ao
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cV + ao
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8433699, d)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto j
am:
	cw = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[201])))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	cy = *(*int32)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cw
	m.StepsLeft = b - 1
	Fn4553(m, 8432157, d+32)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto j
an:
	t = *(*int32)(unsafe.Add(a, uint32(l)+48))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cA&4 != 0 {
		goto az
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = a5 + (cE|t)<<2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == -1 {
		goto l
	}
	F = a7 + a5
	cF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if t == cF {
		goto aB
	}
aC:
	a6 = F + 12
	goto aA
aD:
	if G != 0 {
		goto ay
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+41)))
	if cH != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	cJ = Fn4464(m, c, t, E)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto i
m:
	goto aD
l:
	G = 0
	goto m
az:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(cB) <= uint32(t) {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = cC + t<<4
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if cD != 0 {
		G = a4
		goto m
	}
	goto l
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cG == 0 {
		G = F
		goto m
	}
	goto aC
aE:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cI + 1
	goto aF
ao:
	m.StepsLeft = b - 1
	cL = Fn4509(m, f)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = cM
	goto ap
B:
	an = 0
	goto ar
at:
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	cS = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cS + 1
	goto au
aw:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 0
	goto ax
av:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk
	goto b
}
func Fn2894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, d, aQ, N, O, aR, aS, aT, k, P, u, Q, R, v, f, aU int32
	var q, aV, aW, w, c, aX, aY, aZ, a0, a1, g, S, a2, x, T, U int32
	var V, W, X, y, h, a3, r, Y, a4, a5, z, A, a6, Z, B, aa int32
	var s, t, a7, ab, a8, a9, ac, C, ad, D, l, E, ae, ba, bb, i int32
	var bc, af, bd, ag, be, bf, bg, bh, ah, ai, bi, aj, ak, bj, bk, bl int32
	var bm, bn, F, al, bo, am, bp, bq, br, bs, bt, bu, bv, G, an, bw int32
	var bx, n, by, bz, bA, ao, bB, bC, bD, bE, bF, ap, bG, aq, ar, as int32
	var at, bH, bI, bJ, bK, bL, au, bM, bN, bO, av, bP, bQ, bR, bS, H int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, aw, b3, e, b4, b5, ax int32
	var ay, b6, b7, b8, b9, ca, az, cb, cc, aA, cd, ce, cf, cg, aB, ch int32
	var ci, o, cj, ck, cl, I, cm, cn, co, aC, aD, cp, aE, aF, j, aG int32
	var cq, cr, aH, cs, ct, aI, aJ, cu, p, cv, cw, cx, aK, cy, cz, aL int32
	var aM, cA, cB, cC, cD, J, aN, cE, cF, cG, K, aO, cH, cI int32
	var cJ, cK, L int64
	_, _, _, _, _ = a0, a4, bf, bB, cA
	aP = m.G0
	d = aP - 48
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	N = aQ & 33554431
	if N == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O | 256
	if l3&128 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O | 2097408
g:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aR == 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, _consts[193]))
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 40 <= uint32(P-u) {
		goto r
	}
	Q = 56
	R = P - k
	if uint32(R) <= uint32(Q) {
		goto s
	}
	v = R
t:
	m.StepsLeft = b - 1
	f = Fn4609(m, v)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[193])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + v
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	q = f + 16
u:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aV != 11 {
		c = q
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = aW & -4097
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if l3&16 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 33554432
	c = q
e:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 6 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if aZ&64 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	a0 = Fn4157(m, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	g = l3 | base.B2i32(l3&7 == 0)
	if g&7297 == 129 {
		goto w
	}
	S = l3 & 7168
	if S == 0 {
		h = g
		goto i
	}
	if N == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g&7<<2)+uint32(_consts[202])))
	if uint32(S) < uint32(a2) {
		goto y
	}
	x = g & -7169
	T = 1025
	if g&T == T {
		goto z
	}
	U = g
A:
	V = 2050
	if l3&V == V {
		goto B
	}
	W = U
C:
	X = 4100
	if l3&X == X {
		goto D
	}
	y = W
E:
	h = int32(uint32(y)>>7)&32 | y
i:
	if h&512 == 0 {
		goto j
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
b:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bV&1 != 0 {
		goto F
	}
	e = l1
G:
	if h&1 != 0 {
		goto H
	}
	if h&4 != 0 {
		goto I
	}
	aA = 1
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ce&aA != 0 {
		goto J
	}
	aB = 0
K:
	m.StepsLeft = b - 1
	ch = Fn4172(m, 8558153, aA, e+16, cd, aB)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	o = ch
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	cj = *(*int32)(unsafe.Add(a, _consts[203]))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm&1 == I {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+76)))
	if co != 1 {
		goto k
	}
	if base.I32_wrap_i64(int64(uint64(L)>>32))&4194304 == 0 {
		goto L
	}
	aC = base.I32_wrap_i64(L)
	aD = aC + 4
	cp = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = aD
	aF = aD + cp<<3
M:
	j = aE
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aG&16777216 != 0 {
		goto O
	}
	if aG&4194304 == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = aI + 4
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	p = aJ
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	if cv&1 != 0 {
		goto Q
	}
R:
	aL = p + 8
	if uint32(aL) < uint32(aJ+cu<<3) {
		p = aL
		goto P
	}
l:
	aM = j + 8
	if uint32(aM) < uint32(aF) {
		j = aM
		goto N
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	m.StepsLeft = b - 1
	cA = Fn4453(m, l0+84, e, d+32)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = b
	return c
q:
	m.StepsLeft = b - 1
	aS = Fn4614(m, 40)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		c = aS
		goto e
	}
a:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 40
	q = u
	goto u
s:
	v = Q
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 67108864
	c = q
	goto e
S:
	m.StepsLeft = b - 1
	Fn4547(m, 16, 8501901, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cG + K
	if cF == 1 {
		goto T
	}
	aO = 64
U:
	m.StepsLeft = b - 1
	Fn4547(m, aO, 8390416, d+16)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + J
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + J
	if cC == 1 {
		goto V
	}
	aN = 64
W:
	m.StepsLeft = b - 1
	Fn4547(m, aN, 8483852, d)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = g | 2048
	goto i
z:
	U = x
	goto A
B:
	W = x
	goto C
D:
	y = x
	goto E
j:
	r = l0 + 84
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto X
	}
	z = Y
Y:
	A = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(A+(a6|z)<<2)))
	if Z == -1 {
		goto m
	}
	B = Z + A
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa == l1 {
		D = B
		goto n
	}
	s = B
	t = aa
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(a7 != z) != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab != a8 {
		goto o
	}
	m.StepsLeft = b - 1
	a9 = Fn6131(m, t+16, l1+16, ab)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		D = s
		goto n
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ac == -1 {
		goto m
	}
	C = ac + A
	ad = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ad != l1 {
		s = C
		t = ad
		goto Z
	}
	D = C
n:
	l = D
aa:
	if h&16 != 0 {
		goto ab
	}
	if l != 0 {
		goto ac
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = bF<<(uint(ap)%32) + 32
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = 1
	ar = bG + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar
	as = ar << (uint(ap) % 32)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bH == aq {
		goto ad
	}
	m.StepsLeft = b - 1
	bK = Fn4611(m, at, as)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	au = bK
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = au
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bM != 1 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	av = Fn4617(m, bN, bO<<2)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = av
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(av+bQ<<2-4))) = c
p:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bR + (bS-32)&-16
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(H))) = cK
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = base.B2i32(bU == 0)
	goto b
X:
	m.StepsLeft = b - 1
	a4 = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = a5
	goto Y
m:
	l = 0
	goto aa
ab:
	if l != 0 {
		goto af
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + ai
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = bi << 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bj == ai {
		goto ag
	}
	m.StepsLeft = b - 1
	bm = Fn4611(m, ak, aj)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	F = bm
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	al = F
ai:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	am = al + bo<<4
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(am))) = cJ
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bq != 0 {
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if br != 1 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+76)))
	if bt != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	bu = Fn4557(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bu
	goto b
af:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn4337(m, ba+ae<<4)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if i == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bc != l0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if af&64 != 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = bd - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto c
	}
	if af&128 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	bf = Fn4472(m, r, l1)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = bh
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn6156(m, i)
	a = m.M
	b = m.StepsLeft
	goto c
ag:
	m.StepsLeft = b - 1
	bk = Fn4617(m, ak, aj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	F = bk
	goto ah
ac:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn4337(m, bw+(an-32)&-16)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if n == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if by != l0 {
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bz&64 != 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = bA - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6156(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	bB = Fn4472(m, r, l1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bD+int32(uint32(bE-32)>>2)&1073741820))) = c
	goto p
ad:
	m.StepsLeft = b - 1
	bI = Fn4617(m, at, as)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	au = bI
	goto ae
F:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+76)))
	if bX == 1 {
		goto ak
	}
	aw = l1
al:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if b3 != 0 {
		goto S
	}
	e = aw
	goto G
ak:
	bY = *(*int32)(unsafe.Add(a, _consts[203]))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bZ&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	b1 = m.T0[bY].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aw = b1
	goto al
am:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b0 + 1
	goto an
H:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b4&64 != 0 {
		o = e
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
	o = e
	goto f
I:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = 16
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b8&1 != 0 {
		goto ao
	}
	az = 0
ap:
	m.StepsLeft = b - 1
	cb = Fn4172(m, ax+ay, b6, e+ay, b7, az)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	o = cb
	goto f
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+76)))
	az = base.B2i32(ca == 1)
	goto ap
J:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+76)))
	aB = base.B2i32(cg == 1)
	goto K
L:
	aE = c + 24
	aF = c + 32
	goto M
O:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	cr = *(*int32)(unsafe.Add(a, _consts[203]))
	m.StepsLeft = b - 1
	aH = m.T0[cr].(func(*base.Module, int32) int32)(m, cq)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4558(m, aH)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	goto l
Q:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	cx = *(*int32)(unsafe.Add(a, _consts[203]))
	m.StepsLeft = b - 1
	aK = m.T0[cx].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4558(m, aK)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	goto R
V:
	aN = J
	goto W
T:
	aO = K
	goto U
}
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, W, X, aF, Y, aG, aH, aI, y, aJ, aK, aL, z, Z, aa, aM int32
	var aN, aO, A, aP, aQ, d, aR, ab, aS, h, B, aT, ac, aU, aV, aW int32
	var q, aX, aY, aZ, a0, a1, C, a2, r, a3, a4, a5, s, t, a6, ad int32
	var a7, a8, a9, u, ba, bb, bc, bd, be, ae, bf, af, bg, bh, bi, D int32
	var bj, E, bk, bl, ag, ah, F, bm, bn, G, H, ai, aj, ak, e, al int32
	var am, c, f, i, I, an, bo, bp, g, k, bq, ao, l, v, n, J int32
	var K, br, ap, j, aq, bs, ar, bt, bu, bv, w, bw, bx, by, bz, as int32
	var at, bA, au, bB, bC, bD, L, bE, bF, av, N, bG, bH, bI, o, O int32
	var aw, bJ, bK, ax, bL, bM, bN, P, bO, bP, ay, bQ, az, bR, bS, bT int32
	var Q, bU, aA, bV, bW, aB, aC, R, S, bX, bY, T, bZ, b0, aD, U int32
	var b1, aE, b2, b3, b4, V, b5, b6, b7, b8, x int32
	var b9, ca int64
	p = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W == p {
		x = p
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X&2097152 != 0 {
		goto t
	}
	z = W
	Z = X
u:
	if Z&4194304 != 0 {
		goto v
	}
	d = z
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aR == 1 {
		x = p
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab&1048576 == 0 {
		goto x
	}
	C = ab
y:
	if C&524288 == 0 {
		ae = C
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != a2<<(uint(r)%32)-a3<<(uint(r)%32) {
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = be
z:
	if ae&134217728 != 0 {
		goto C
	}
D:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	if bk == 149 {
		goto E
	}
	ag = E
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+64))
	F = base.I32_div_s(ag-ah, int32(28))
	if l1 != 0 {
		goto G
	}
	aB = ah
	aC = E
H:
	if aC == aB {
		goto e
	}
	R = 0
	S = 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if uint32(bX) <= uint32(R) {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+92))
	T = bY + S
	bZ = *(*int32)(unsafe.Add(a, uint32(T-4)))
	if uint32(F) < uint32(bZ) {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(b0) <= uint32(F) {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(T-8)))
	if aD&6 != 0 {
		goto f
	}
	U = l0 + aD&-8
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if b1 == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aE == b2 {
		goto J
	}
	V = aE
K:
	ca = *(*int64)(unsafe.Add(a, uint32(U)))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(V))) = ca
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b6 + 16
f:
	R = R + 1
	S = S + 12
	goto I
c:
	m.StepsLeft = b
	return x
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y == aG {
		goto L
	}
	y = Y
M:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + 16
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = aK
	Z = aL
	goto u
L:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = aI
		goto M
	}
a:
	m.StepsLeft = b
	return 0
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa == aM {
		goto N
	}
	A = aa
O:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(A))) = z - 48
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = aQ
	goto w
N:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = aO
	goto O
x:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	h = l0 + 57
	B = aS
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		C = a1
		goto y
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aT != 0 {
		goto Q
	}
R:
	h = h + 16
	B = B - 1
	goto P
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ac == aU {
		goto S
	}
	q = ac
T:
	aX = *(*int32)(unsafe.Add(a, uint32(h-5)))
	aY = *(*int32)(unsafe.Add(a, uint32(h-9)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h-1)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0 + 16
	goto R
S:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = aW
	goto T
k:
	s = s + 16
	goto A
B:
	t = s + (l0 + a4<<(uint(r)%32) + a5<<(uint(r)%32))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+57))))
	if a6 == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ad == a7 {
		goto U
	}
	u = ad
V:
	ba = *(*int32)(unsafe.Add(a, uint32(t+48)))
	bb = *(*int32)(unsafe.Add(a, uint32(t+52)))
	bc = *(*int32)(unsafe.Add(a, uint32(t+56)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd + 16
	goto k
U:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = a9
	goto V
C:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if af == bg {
		goto W
	}
	D = af
X:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj + 16
	goto D
W:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = bi
	goto X
E:
	bl = *(*int32)(unsafe.Add(a, _consts[204]))
	ag = bl
	goto F
e:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if b7&16 == 0 {
		x = p
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = b8
	goto c
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+64))
	G = bn + F*28
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if uint32(H-68) < 2 {
		goto g
	}
	ai = H - 112
	if int32(1)<<(uint(ai)%32)&65603 != 0 {
		goto Y
	}
	aj = 0
Z:
	if aj != 0 {
		goto g
	}
	switch H - 59 {
	case 0, 2:
		goto g
	default:
		ak = G
	}
aa:
	e = l1
	al = ak
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = 0
	f = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	switch i - 106 {
	case 0, 10, 11, 14:
		goto h
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		g = c
		goto b
	case 6, 7, 12, 22:
		goto l
	case 13:
		goto i
	case 23, 24, 25:
		goto m
	default:
	}
	I = i - 50
	if 19 < uint32(I) {
		goto n
	}
	an = int32(1) << (uint(I) % 32)
	if an&229377 != 0 {
		goto h
	}
	if an&788992 != 0 {
		goto l
	}
	if I != 10 {
		goto n
	}
m:
	g = c + 1
b:
	c = g
	f = f - 28
	goto ac
g:
	ak = G - 28
	goto aa
Y:
	aj = base.B2i32(uint32(ai) <= 16)
	goto Z
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = bV
	aC = bW
	goto H
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bq == 0 {
		ap = f
		goto o
	}
	ao = i
	l = 0
	v = f - 28
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = ao & 255
	J = n - 59
	if uint32(J) <= 10 {
		goto ag
	}
ah:
	switch n - 128 {
	case 0:
		goto j
	case 1, 2, 3:
		goto p
	default:
	}
	if base.B2i32(n == 118)|base.B2i32(uint32(n-112) < 2) != 0 {
		goto j
	}
	if n != 202 {
		K = l
		goto q
	}
p:
	K = l + 1
q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(v+24))))
	ao = br
	l = K
	v = v - 28
	goto af
d:
	goto ae
i:
	if c == 0 {
		k = am
		goto d
	}
	g = c
	goto b
h:
	if c != 0 {
		g = c
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if bo == 1 {
		k = am
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f+8)))
	k = bp
	goto d
ai:
	if i == 165 {
		goto i
	}
	if i != 185 {
		g = c
		goto b
	}
	goto h
n:
	switch i - 199 {
	case 0:
		goto i
	case 1, 2:
		g = c
		goto b
	case 3:
		goto m
	default:
		goto ai
	}
l:
	if c == 0 {
		k = 0
		goto d
	}
	g = c - 1
	goto b
o:
	if k != 0 {
		goto aj
	}
ak:
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if at&2097152 != 0 {
		goto al
	}
	av = at
am:
	if av&134217728 == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(N)+20))
	o = bH
	O = bI
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto r
	}
	aw = o + 8
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bJ == 0 {
		goto s
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if bK == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ax == bL {
		goto ao
	}
	P = ax
ap:
	b9 = *(*int64)(unsafe.Add(a, uint32(o)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(P))) = b9
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP + 16
s:
	o = o + (bG<<1&8 ^ 24)
	O = O - 1
	goto an
j:
	if l == 0 {
		ap = v
		goto o
	}
	K = l - 1
	goto q
ag:
	if int32(1)<<(uint(J)%32)&1541 != 0 {
		goto j
	}
	if J == 1 {
		goto p
	}
	goto ah
aj:
	j = e + 57
	aq = k
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bs != 0 {
		goto ar
	}
as:
	as = aq - 1
	if as != 0 {
		j = j + 16
		aq = as
		goto aq
	}
	goto ak
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ar == bt {
		goto at
	}
	w = ar
au:
	bw = *(*int32)(unsafe.Add(a, uint32(j-5)))
	bx = *(*int32)(unsafe.Add(a, uint32(j-9)))
	by = *(*int32)(unsafe.Add(a, uint32(j-1)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bz + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = bv
	goto au
r:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+6)))
	if bQ&64 != 0 {
		goto av
	}
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aA != 0 {
		e = aA
		al = ap
		goto ab
	}
	goto ad
al:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if au == bB {
		goto ax
	}
	L = au
ay:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bE + 16
	bF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = bF
	goto am
ax:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = bD
	goto ay
ao:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = bN
	goto ap
av:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if az == bR {
		goto az
	}
	Q = az
aA:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay - 48
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU + 16
	goto aw
az:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = bT
	goto aA
J:
	m.StepsLeft = b - 1
	Fn4333(m, l2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = b4
	goto K
}
func Fn3737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, g, bd, W, ap, aq, be, h, ar, bf, bg, r, bh, X, as, Y int32
	var at, bi, x, y, Z, bj, bk, bl, bm, bn, au, K, k, z, bo, bp int32
	var bq, br, bs, A, B, bt, bu, av, bv, i, aw, bw, bx, d, by, bz int32
	var C, ax, o, D, ay, aa, ab, bA, az, bB, aA, bC, bD, bE, L, aB int32
	var bF, aC, bG, s, aD, E, bH, N, ac, bI, bJ, O, ad, bK, bL, aE int32
	var ae, aF, bM, j, P, bN, af, e, F, bO, bP, bQ, bR, t, bS, u int32
	var ag, aG, bT, bU, aH, aI, bV, G, bW, bX, bY, aJ, aK, bZ, Q, b0 int32
	var b1, aL, aM, b2, b3, R, ah, b4, aN, b5, aO, aP, ai, H, b6, b7 int32
	var b8, b9, aj, ca, cb, cc, cd, v, ce, cf, aQ, cg, aR, ch, ci, aS int32
	var cj, ck, cl, aT, S, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, ak, cy, cz, cA, cB, cC, cD, al, aU, cE, cF, cG, cH, cI, cJ int32
	var aV, aW, cK, aX, am, cL, cM, cN, cO, aY, T, cP, cQ, cR, cS, cT int32
	var aZ, cU, cV, cW, cX, l, n, cY, cZ, c0, c1, p, c2, c3, a0, c4 int32
	var c5, an, c6, c7, c8, c9, da, db, I, J, dc, a1, a2, dd, c, f int32
	var de, w, df, dg, dh, a3, U, ao, di, dj, q, dk, a4, dl, a5, dm int32
	var a6, dn, a7, a8, do, a9, dp, ba, dq, bb, dr, ds, V int32
	var dt, du int64
	_ = c8
	bc = m.G0
	g = bc - 48
	m.G0 = g
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = l0 + bd
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if ap == 10 {
		goto y
	}
	h = W
	ar = ap
z:
	switch ar&255 - 7 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aV == 10 {
		goto C
	}
	aX = h
	am = aV
D:
	switch am {
	case 0:
		aY = 8464064
		goto n
	default:
	case 2:
		goto E
	case 3:
		goto F
	case 8:
		goto G
	}
	m.StepsLeft = b - 1
	cO = Fn2802(m, am)
	a = m.M
	b = m.StepsLeft
	T = cO
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8457563, g)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
H:
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if cQ == 0 {
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cR&6 == 0 {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cS)+8)) = 0
c:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = ds
h:
	m.G0 = g + 48
	m.StepsLeft = b
	return V
b:
	if f&255 != 10 {
		goto I
	}
J:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dh == 8 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = dp + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+ba))) = dq
	bb = ba
L:
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = 778
M:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = dr + 28
	goto h
e:
	cY = *(*int32)(unsafe.Add(a, _consts[205]))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(cY+c0*12)+4)) = P + 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if c1 == 0 {
		c = l
		f = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if p == 0 {
		goto N
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if c4 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	c8 = Fn4173(m, p, g+44, g+40, g+36)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	db = *(*int32)(unsafe.Add(a, uint32(g)+40))
	I = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	J = Fn4609(m, I&-8+24)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	a1 = J + 16
	if I != 0 {
		goto P
	}
Q:
	a2 = l0 + da
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(a2))) = J
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(I+a1))) = uint8(dd)
	c = l
	f = n
	goto b
i:
	l = j
	n = af
	goto e
R:
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cX + 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 262
	c = k
	f = z
	goto b
d:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aZ = l1 + cT
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cU != 1 {
		V = aZ
		goto h
	}
	m.StepsLeft = b - 1
	cV = Fn2986(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	V = cV
	goto h
B:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if bv == 8582548 {
		goto S
	}
	i = 0
T:
	if i == 0 {
		goto U
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+68))
	aT = cl + 1
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aT
	S = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if aT == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.StepsLeft = b - 1
	m.T0[cm].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	if co != 0 {
		goto V
	}
	cr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != -1 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	if cu == 0 {
		goto d
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cv&6 == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cw)+8)) = 0
	goto c
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+bf)+12))
	m.StepsLeft = b - 1
	r = Fn4448(m, bg, h)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if uint32(as) < uint32(r) {
		goto W
	}
	Y = as
X:
	at = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if bi&4 != 0 {
		goto Y
	}
	K = r
	k = at + r*24
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == Y {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z == 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, _consts[205]))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+bp)+12))
	*(*int32)(unsafe.Add(a, uint32(bo+bq*12)+4)) = K + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if br == 0 {
		c = k
		f = z
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + bs
	B = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if B == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bu&64 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 6
	c = k
	f = z
	goto b
y:
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	h = aq + 8
	ar = be
	goto z
a:
	m.StepsLeft = b
	return 0
W:
	Y = r
	goto X
Y:
	x = r
	y = at + r<<4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == Y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if Z == 0 {
		goto ad
	}
	bj = *(*int32)(unsafe.Add(a, _consts[205]))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+bk)+12))
	*(*int32)(unsafe.Add(a, uint32(bj+bl*12)+4)) = x + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		c = y
		f = Z
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = l0 + bn
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	c = y
	f = Z
	goto b
ad:
	x = x + 1
	y = y + 16
	goto ac
aa:
	K = K + 1
	k = k + 24
	goto Z
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	c = k
	f = z
	goto b
S:
	i = av
	goto T
U:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	m.StepsLeft = b - 1
	d = m.T0[bx].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0+bz)+12))
	ax = *(*int32)(unsafe.Add(a, _consts[205]))
	o = ax + C*12
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == d {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if C != ay {
		goto ae
	}
	L = D
af:
	if 4294967293 < uint32(L-1) {
		goto p
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+10)))
	if aB == 255 {
		goto p
	}
	bF = aB - 1
	*(*uint8)(unsafe.Add(a, uint32(L)+10)) = uint8(bF)
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aC != 255 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aD) < uint32(s) {
		goto ai
	}
	E = aD
aj:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bH&4 != 0 {
		goto ak
	}
	O = s
	ad = s*24 + 8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == E {
		ae = E
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+ad))))
	if bL != 0 {
		aE = O
		goto q
	}
	O = O + 1
	ad = ad + 24
	goto al
am:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = bM + aF*24
	P = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bN) <= uint32(P) {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if af == 0 {
		goto l
	}
	if af == 12 {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	if ci == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if aS == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	cj = Fn2544(m, aR, aS, 1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto i
	}
l:
	j = j + 24
	P = P + 1
	goto an
j:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	goto am
ae:
	aa = ay
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == aa {
		m.StepsLeft = b - 1
		Fn4447(m, C)
		a = m.M
		b = m.StepsLeft
		bE = *(*int32)(unsafe.Add(a, uint32(o)))
		L = bE
		goto af
	}
	ab = ax + aa*12
	bA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if d != bA {
		bD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
		aa = bD
		goto ap
	}
	if 4294967293 < uint32(D-1) {
		goto r
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(D)+10)))
	if az == 255 {
		goto r
	}
	bB = az - 1
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(bB)
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aA != 255 {
		goto aq
	}
ar:
	dt = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dt
	m.StepsLeft = b - 1
	Fn4447(m, C)
	a = m.M
	b = m.StepsLeft
	goto j
aq:
	bC = aA + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bC)
	goto ar
ag:
	bG = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bG)
	goto ah
ai:
	E = s
	goto aj
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	goto j
q:
	ae = aE
	goto k
ak:
	N = s
	ac = s<<4 | 8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == E {
		ae = E
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+ac))))
	if bJ != 0 {
		aE = N
		goto q
	}
	N = N + 1
	ac = ac + 16
	goto as
ao:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	bP = *(*int32)(unsafe.Add(a, uint32(j+20)))
	m.StepsLeft = b - 1
	bQ = Fn2544(m, bO, bP, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto l
	}
	if F&255 == 10 {
		l = e
		n = F
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	if bS&64 != 0 {
		goto at
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+180))
	aL = *(*int32)(unsafe.Add(a, uint32(b1+(e-t-32)>>2)))
	if aL != 0 {
		H = aL
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)+104))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+100))
	R = b3
	ah = b2 * 24
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto av
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if b4 != 0 {
		goto aw
	}
ax:
	aO = 24
	R = R + aO
	ah = ah - aO
	goto au
s:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if b6&128 != 0 {
		goto ay
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if cd&33554431 == 0 {
		l = e
		n = F
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 111669149697
	du = *(*int64)(unsafe.Add(a, uint32(e)))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = du
	aQ = 778
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	m.StepsLeft = b - 1
	Fn2964(m, v+24, H)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	l = e
	n = aQ
	goto e
t:
	if ai == 0 {
		l = e
		n = F
		goto e
	}
	H = ai
	goto s
at:
	u = t
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = (e - u - 32) >> 4
	if ag < 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if bT <= ag {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aG)+180))
	aH = *(*int32)(unsafe.Add(a, uint32(bU+ag<<2)))
	if aH == 0 {
		aK = u
		goto v
	}
	Q = aH
m:
	ai = Q
	goto t
v:
	m.StepsLeft = b - 1
	bZ = Fn2637(m, aK, e)
	a = m.M
	b = m.StepsLeft
	Q = bZ
	goto m
aA:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+180))
	aJ = *(*int32)(unsafe.Add(a, uint32(bY+(e-G-32)>>2)))
	if aJ != 0 {
		Q = aJ
		goto m
	}
	aK = G
	goto v
u:
	aI = 0
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bV < aI {
		Q = aI
		goto m
	}
	m.StepsLeft = b - 1
	G = Fn70(m, u)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	if bW&64 != 0 {
		u = G
		goto az
	}
	goto aA
aB:
	ai = aP
	goto t
w:
	goto aB
av:
	aP = 0
	goto w
aw:
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b5 == e-t {
		aP = aN
		goto w
	}
	goto ax
ay:
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aj = 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b9 + aj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b8 + aj
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8427917, g+aj)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cb&6 == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cc)+8)) = 0
	goto c
o:
	cx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b - 1
	ak = m.T0[cx].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	if cz != 0 {
		goto aC
	}
	if ak == 0 {
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cC == 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = l0 + cD
	aU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aU != 0 {
		goto aD
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = ak
	f = cJ
	goto b
V:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cp&6 == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cq)+8)) = 0
	goto c
aC:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cA&6 == 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cB)+8)) = 0
	goto c
aD:
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, i, al)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	if cF == 0 {
		goto x
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cG&6 == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cH)+8)) = 0
	goto c
C:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	aX = aW + 8
	am = cK
	goto D
n:
	T = aY
	goto g
F:
	aY = 8477836
	goto n
E:
	T = 8481809
	goto g
G:
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	T = cN + 16
	goto g
N:
	c2 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = l0 + c3
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = c2
	c = l
	f = n
	goto b
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = l0 + c5
	*(*int32)(unsafe.Add(a, uint32(an))) = p
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if c6&64 == 0 {
		c7 = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = c7 + 1
		*(*int32)(unsafe.Add(a, uint32(an)+8)) = 262
		c = l
		f = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 6
	c = l
	f = n
	goto b
P:
	base.MemoryCopy(m, a1, db, I)
	goto Q
I:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	w = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = de
	goto J
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = l0 + a3
	if U == c {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = di + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if dj == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = dk - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 == 0 {
		goto aE
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a5 == 26 {
		goto aF
	}
	a7 = q
	a8 = a5
aG:
	if a8&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4321(m, a7)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(U))) = ao
	bb = a3
	goto L
aE:
	m.StepsLeft = b - 1
	Fn4336(m, q)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto f
aF:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if dm&2 == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = a6
	a8 = dn
	goto aG
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, o, B, C, h, D, c, aV, aW, Q, R, aX, S, p, T, q int32
	var U, aY, r, V, W, aZ, a0, s, a1, a2, a3, X, a4, Y, a5, Z int32
	var d, aa, ab, a6, ac, a7, a8, a9, ad, ba, bb, bc, bd, E, be, bf int32
	var ae, bg, e, bh, F, bi, bj, af, bk, ag, i, bl, G, t, j, bm int32
	var bn, ah, bo, bp, ai, H, aj, bq, ak, k, al, am, an, ao, ap, aq int32
	var ar, as, at, br, bs, au, I, av, aw, J, bt, bu, ax, u, bv, K int32
	var bw, v, bx, by, ay, bz, az, bA, aA, bB, bC, L, bD, w, bE, bF int32
	var aB, bG, aC, bH, aD, bI, bJ, bK, x, bL, bM, f, N, bN, y, bO int32
	var bP, aE, bQ, aF, bR, aG, bS, bT, aH, bU, aI, bV, bW, bX, aJ, bY int32
	var bZ, aK, aL, l, b0, aM, b1, aN, b2, b3, aO, b4, b5, b6, O, z int32
	var aP, b7, n, b8, aQ, b9, ca, cb, cc, cd, aR, P, ce, cf, cg, A int32
	var ch, ci, aS, aT, g int32
	var cj, ck int64
	_ = cd
	aU = m.G0
	o = aU - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto m
	}
	s = 0
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[207])) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a3&16 != 0 {
		goto o
	}
	X = 212
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+X)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Y
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if s != 0 {
		goto q
	}
	Z = 7
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Z
	if s != 0 {
		goto s
	}
	d = 10170688
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if a5&64 != 0 {
		goto u
	}
	aa = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aa
	ab = B & 134217728
	if ab == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a6 == 0 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a9) < 2 {
		goto x
	}
	m.StepsLeft = b - 1
	ad = Fn4449(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ad
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bb&64 != 0 {
		E = ad
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bc - 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = bd
h:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn4484(m, E, be, 117)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
g:
	if h == 11253396 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
z:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bh == 2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = l0
	if C != 0 {
		goto B
	}
	f = o
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if bN&260 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if y == 0 {
		goto c
	}
	if y&1 != 0 {
		goto D
	}
	aE = y
E:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bQ == 1 {
		goto F
	}
	aF = 11164416
G:
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aE + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bS == 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn284(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
c:
	aH = *(*int32)(unsafe.Add(a, _consts[208]))
	if aH != 0 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aI = bU
I:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, l0, f)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[209]))
	if bW == l0 {
		goto J
	}
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[207])) = bZ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 0 {
		goto L
	}
M:
	if ab != 0 {
		goto N
	}
O:
	if f != o {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4337(m, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
i:
	O = 1
	z = *(*int32)(unsafe.Add(a, _consts[207]))
	if z == 0 {
		g = O
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aP == 0 {
		g = O
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if B&131072|base.B2i32(b7 == 1) != 0 {
		g = O
		goto b
	}
	if B&2097152 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ == 0 {
		goto P
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ca&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
d:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cc&4 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = l0
R:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	if ch != 0 {
		goto S
	}
	g = A + 28 | 1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
m:
	m.StepsLeft = b - 1
	c = Fn4431(m, D)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4434(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Q = l0 + 48
	R = 4
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = Q
	T = S
	q = aX + S<<(uint(R)%32)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int64)(unsafe.Add(a, uint32(p)))
	U = 8
	aY = *(*int32)(unsafe.Add(a, uint32(p+U)))
	*(*int32)(unsafe.Add(a, uint32(q+U))) = aY
	*(*int64)(unsafe.Add(a, uint32(q))) = cj
	r = T + 1
	V = 16
	W = p + V
	if W != Q+D<<(uint(R)%32) {
		p = W
		T = r
		q = q + V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0 - aZ + r
	s = c
	goto n
a:
	m.StepsLeft = b
	return 0
o:
	X = 216
	goto p
q:
	Z = 775
	goto r
s:
	d = s
	goto t
u:
	aa = 6
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a8
	goto g
x:
	E = d
	goto h
y:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[211])) = ae
	*(*int32)(unsafe.Add(a, _consts[212])) = ae
	goto z
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if F&1 != 0 {
		goto U
	}
	af = F
V:
	if af == 0 {
		goto W
	}
X:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bl) < uint32(i) {
		goto Y
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bs&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + i*28
j:
	au = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if uint32(i) < uint32(au) {
		goto Z
	}
aa:
	J = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if J&1 != 0 {
		goto ab
	}
	ax = J
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ax
	*(*int32)(unsafe.Add(a, _consts[207])) = l0
	u = *(*int32)(unsafe.Add(a, _consts[213]))
	if u == 1426 {
		goto ad
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if bD&260 != 0 {
		x = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if w == 0 {
		x = u
		goto e
	}
	if w&1 != 0 {
		goto ae
	}
	aB = w
af:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bG == 1 {
		goto ag
	}
	aC = 11164416
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB + bH<<2
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bI == 3 {
		x = u
		goto e
	}
	m.StepsLeft = b - 1
	Fn284(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[213]))
	x = bK
e:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bL | 131072
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto i
U:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+F)))
	af = bj
	goto V
W:
	m.StepsLeft = b - 1
	Fn2975(m, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto X
Y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if bm&1 == 0 {
		goto ai
	}
aj:
	ah = G << 4
	bo = *(*int32)(unsafe.Add(a, uint32(t)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+56))
	ai = bo + bp
	if j == ai {
		goto ak
	}
	k = l0 + ah
	al = 0
	am = j - G
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = k + (ai-j)<<4
	ao = 40
	ap = k + ao
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = aq
	ar = 32
	ck = *(*int64)(unsafe.Add(a, uint32(k+ar)))
	*(*int64)(unsafe.Add(a, uint32(an+ar))) = ck
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	as = al | aq
	at = am + 1
	if at != 0 {
		k = k - 16
		al = as
		am = at
		goto al
	}
	if as&65280 == 0 {
		goto k
	}
am:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = br | 524288
k:
	goto j
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + j*28
	goto aj
ak:
	H = l0 + ah + 41
	aj = j - G
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bq != 0 {
		goto am
	}
	ak = aj + 1
	if ak != 0 {
		H = H - 16
		aj = ak
		goto an
	}
	goto k
Z:
	I = i<<4 + l0 + 56
	av = i - au
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	aw = av + 1
	if aw != 0 {
		I = I + 16
		av = aw
		goto ao
	}
	goto aa
ab:
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+J)))
	ax = bu
	goto ac
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if bw&260 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if v == 0 {
		goto f
	}
	if v&1 != 0 {
		goto ap
	}
	ay = v
aq:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bz == 1 {
		goto ar
	}
	az = 11164416
as:
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ay + bA<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bB == 3 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn284(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
f:
	g = bv | 1
	goto b
ap:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+v)))
	ay = by
	goto aq
ar:
	az = 11164420
	goto as
ae:
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+w)))
	aB = bF
	goto af
ag:
	aC = 11164420
	goto ah
B:
	f = C
	goto C
D:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+y)))
	aE = bP
	goto E
F:
	aF = 11164420
	goto G
H:
	aI = aH
	goto I
J:
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	if bX != 0 {
		goto at
	}
	aJ = f
au:
	m.StepsLeft = b - 1
	Fn288(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto K
at:
	aJ = 0
	goto au
L:
	aL = aK
	l = l0 + 48
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if b0 == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
l:
	aO = aL - 1
	if aO != 0 {
		aL = aO
		l = l + 16
		goto av
	}
	goto M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn2980(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn2636(m, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
Q:
	cd = 11252752
	aR = *(*int32)(unsafe.Add(a, _consts[214]))
	P = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, _consts[210])) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, _consts[215])) = cf
	*(*int32)(unsafe.Add(a, _consts[214])) = P
	m.StepsLeft = b - 1
	Fn4610(m, aR)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto R
S:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if ci != 149 {
		goto aw
	}
	aT = A
ax:
	g = aT | 1
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[204])) = A
	aS = 11253092
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	aT = aS
	goto ax
}
func Fn3887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, f, a3, a4, S, T, a5, a6, p, a7, a8, U, a9, ba, q, bb int32
	var V, bc, W, bd, be, bf, bg, d, h, X, r, bh, bi, s, Y, bj int32
	var bk, g, Z, bl, bm, aa, bn, bo, t, bp, ab, bq, ac, br, bs, e int32
	var bt, ad, ae, u, v, w, x, bu, bv, af, ag, y, bw, ah, i, bx int32
	var by, ai, bz, bA, z, bB, aj, bC, ak, bD, bE, bF, al, bG, am, an int32
	var bH, bI, j, ao, bJ, bK, A, B, bL, ap, C, aq, k, l, bM, ar int32
	var bN, bO, as, D, at, E, F, c, bP, au, av, bQ, bR, bS, aw, ax int32
	var ay, az, aA, bT, aB, bU, bV, aC, bW, bX, G, bY, aD, bZ, aE, b0 int32
	var b1, aF, b2, H, b3, b4, aG, b5, b6, I, b7, aH, b8, aI, b9, ca int32
	var J, aJ, cb, cc, cd, ce, cf, cg, ch, ci, K, cj, ck, cl, cm, cn int32
	var aK, co, cp, L, cq, aL, cr, aM, cs, ct, cu, aN, cv, cw, N, cx int32
	var aO, cy, aP, cz, cA, cB, cC, cD, cE, cF, aQ, cG, cH, O, cI, aR int32
	var cJ, aS, cK, cL, cM, aT, cN, cO, aU, cP, cQ, P, cR, aV, cS, aW int32
	var cT, cU, n, cV, cW, o, aX, aY, aZ, cX, cY, cZ, c0, Q, c1, a0 int32
	var c2, a1, c3, c4, c5, R int32
	_ = bJ
	a2 = m.G0
	f = a2 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(a3+a4)))
	if S == 0 {
		goto q
	}
	d = S
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if X&6 != 0 {
		goto s
	}
	s = l0 + h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if Y != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3447(m, h, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	g = 11252440
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Z != 6 {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bt != 5 {
		goto g
	}
	ad = e + 16
	ae = 8415985
	if ad == ae {
		goto v
	}
	u = ad
	v = ae
	w = 5
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto x
	}
	x = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[181]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[181]))))
	if af == ag {
		u = u + x
		v = v + x
		w = w - x
		goto w
	}
	y = af - ag
h:
	if y != 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + bw
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ah))) = i
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bx&64 != 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 1
	ai = 262
z:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ai
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bz&6 == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bB == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	bC = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bC - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4336(m, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
e:
	R = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return R
a:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = c5
	goto i
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	p = Fn4125(m, a5, a6, 512)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if p == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bf+bg))) = p
	d = p
	goto r
b:
	m.StepsLeft = b
	return 0
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a8)+8)) = U
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a9&6 == U {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bb == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bc - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto a
s:
	if X == 2 {
		goto B
	}
	r = l0 + h
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bh != 10 {
		g = r
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	g = bi + 8
	goto c
B:
	g = l0 + h
	goto c
t:
	if Y != 10 {
		g = s
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	g = bj + 8
	goto c
u:
	m.StepsLeft = b - 1
	Fn2930(m, Z)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = aa
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bn&6 == aa {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if bp == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
g:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bF&1 == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if al == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(bG+al)))
	if am != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bH = Fn2839(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	j = bH
k:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == 0 {
		goto E
	}
	A = ao
F:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(B+(bL|A)<<2)))
	if ap == -1 {
		goto l
	}
	C = ap + B
	aq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aq == e {
		E = C
		goto m
	}
	k = C
	l = aq
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bM != A) != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != bN {
		goto n
	}
	m.StepsLeft = b - 1
	bO = Fn6131(m, l+16, e+16, ar)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		E = k
		goto m
	}
n:
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == -1 {
		goto l
	}
	D = as + B
	at = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if at != e {
		k = D
		l = at
		goto G
	}
	E = D
m:
	F = E
H:
	if F != 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + aT
	*(*int32)(unsafe.Add(a, uint32(f))) = cM + aT
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8427248, f)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cO)+8)) = aU
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cP&6 == aU {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + cQ
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if cR == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cS - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn4336(m, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	goto a
v:
	y = 0
	goto h
x:
	y = 0
	goto h
y:
	ai = 6
	goto z
j:
	j = d + 128
	goto k
C:
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 0 {
		j = an
		goto k
	}
	goto D
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aX&65280 == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aY&15 != 8 {
		goto J
	}
	aZ = 0
K:
	if aZ == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4341(m, o)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
p:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cZ&6 == 0 {
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = l0 + c0
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if c1 == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4336(m, c3)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
f:
	R = l1 + 28
	goto i
E:
	m.StepsLeft = b - 1
	bJ = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = bK
	goto F
l:
	F = 0
	goto H
I:
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av&1 != 0 {
		goto M
	}
	if av&4 != 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bS = Fn2570(m, bR, au)
	a = m.M
	b = m.StepsLeft
	aw = bS
O:
	ax = aw
P:
	if ax == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aF&2 != 0 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = 0
	if base.B2i32(J&2048 == aJ)|J&16 == aJ {
		goto S
	}
	K = aF
T:
	if K&268435456 == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if base.B2i32(cj == 0)|K&4096 != 0 {
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ck != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	cl = Fn2842(m, d)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if cl != -1 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cn)+8)) = aK
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if co&6 == aK {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cq == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cr = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cr - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4336(m, cs)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	goto a
M:
	aw = 1
	goto O
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = base.B2i32(bQ == au)
	goto P
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay&4 != 0 {
		goto U
	}
	az = 8502116
V:
	if ay&1 != 0 {
		goto W
	}
	aA = az
X:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e + aB
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bT + aB
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8427122, f+32)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bV)+8)) = aC
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bW&6 == aC {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bY == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4336(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto a
U:
	az = 8480924
	goto V
W:
	aA = 8514846
	goto X
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e + H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b2 + H
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391413, f+H)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b4)+8)) = aG
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b5&6 == aG {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b7 == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4336(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	goto a
d:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cB != 11 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cD = Fn2841(m, c, e, cC)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	if cD == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cF)+8)) = aQ
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cG&6 == aQ {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cH
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cI == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4336(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	goto a
Y:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cu)+8)) = aN
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cv&6 == aN {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cx == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cy = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cy - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4336(m, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	goto a
S:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc == 2 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn2943(m, c, e)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if cf == 2 {
		goto ab
	}
ac:
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	if ch != 0 {
		goto Y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = ci
	goto T
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J | 16
	goto aa
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cg & -17
	goto ac
J:
	aZ = aY & 128
	goto K
L:
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cX + 1
	goto p
}
func Fn3891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, f, a0, d, a1, a2, R, a3, a4, p, a5, S, a6, T, a7, a8 int32
	var h, U, q, a9, ba, r, V, bb, bc, g, W, bd, be, X, bf, bg int32
	var s, bh, Y, bi, Z, bj, bk, e, bl, aa, ab, t, u, v, w, bm int32
	var bn, ac, ad, x, bo, ae, i, bp, bq, af, br, bs, y, bt, ag, bu int32
	var ah, bv, bw, bx, ai, by, aj, ak, bz, bA, j, al, bB, bC, z, A int32
	var bD, am, B, an, k, l, bE, ao, bF, bG, ap, C, aq, D, E, c int32
	var bH, ar, as, bI, bJ, bK, at, au, av, aw, ax, bL, ay, bM, bN, az int32
	var bO, bP, F, bQ, aA, bR, aB, bS, bT, aC, bU, G, bV, bW, aD, bX int32
	var bY, H, bZ, aE, b0, aF, b1, b2, I, aG, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, J, cb, cc, cd, ce, cf, aH, cg, ch, K, ci, aI, cj, aJ int32
	var ck, cl, cm, aK, cn, co, L, cp, aL, cq, aM, cr, cs, ct, cu, cv int32
	var cw, cx, aN, cy, cz, N, cA, aO, cB, aP, cC, cD, cE, aQ, cF, cG int32
	var aR, cH, cI, O, cJ, aS, cK, aT, cL, cM, n, cN, cO, o, aU, aV int32
	var aW, cP, cQ, cR, cS, P, cT, aX, cU, aY, cV, cW, cX, Q int32
	_ = bB
	aZ = m.G0
	f = aZ - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn4122(m, 0, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if d == 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if U&6 != 0 {
		goto r
	}
	r = l0 + h
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if V != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3447(m, h, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	g = 11252440
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if W != 6 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bl != 5 {
		goto g
	}
	aa = e + 16
	ab = 8415985
	if aa == ab {
		goto u
	}
	t = aa
	u = ab
	v = 5
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto w
	}
	w = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[181]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[181]))))
	if ac == ad {
		t = t + w
		u = u + w
		v = v - w
		goto v
	}
	x = ac - ad
h:
	if x != 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = l0 + bo
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bp&64 != 0 {
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bq + 1
	af = 262
y:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = af
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if br&6 == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bt == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bu - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4336(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
e:
	Q = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return Q
a:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = cX
	goto i
b:
	m.StepsLeft = b
	return 0
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = R
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a3&6 == R {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if a5 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
r:
	if U == 2 {
		goto z
	}
	q = l0 + h
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a9 != 10 {
		g = q
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	g = ba + 8
	goto c
z:
	g = l0 + h
	goto c
s:
	if V != 10 {
		g = r
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	g = bb + 8
	goto c
t:
	m.StepsLeft = b - 1
	Fn2930(m, W)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = X
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bf&6 == X {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if bh == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bi - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
g:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bx&1 == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ai == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(by+ai)))
	if aj != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	bz = Fn2839(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	j = bz
k:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al == 0 {
		goto C
	}
	z = al
D:
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(A+(bD|z)<<2)))
	if am == -1 {
		goto l
	}
	B = am + A
	an = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if an == e {
		D = B
		goto m
	}
	k = B
	l = an
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bE != z) != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ao != bF {
		goto n
	}
	m.StepsLeft = b - 1
	bG = Fn6131(m, l+16, e+16, ao)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		D = k
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ap == -1 {
		goto l
	}
	C = ap + A
	aq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aq != e {
		k = C
		l = aq
		goto E
	}
	D = C
m:
	E = D
F:
	if E != 0 {
		goto G
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + aQ
	*(*int32)(unsafe.Add(a, uint32(f))) = cE + aQ
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8427248, f)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cG)+8)) = aR
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cH&6 == aR {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cI
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cJ == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	cK = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cK - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4336(m, cL)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	goto a
u:
	x = 0
	goto h
w:
	x = 0
	goto h
x:
	af = 6
	goto y
j:
	j = d + 128
	goto k
A:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak != 0 {
		j = ak
		goto k
	}
	goto B
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cO
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aU&65280 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aV&15 != 8 {
		goto H
	}
	aW = 0
I:
	if aW == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4341(m, o)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
p:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cR&6 == 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + cS
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if cT == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	cU = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cU - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn4336(m, cV)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
f:
	Q = l1 + 28
	goto i
C:
	m.StepsLeft = b - 1
	bB = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = bC
	goto D
l:
	E = 0
	goto F
G:
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as&1 != 0 {
		goto K
	}
	if as&4 != 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bK = Fn2570(m, bJ, ar)
	a = m.M
	b = m.StepsLeft
	at = bK
M:
	au = at
N:
	if au == 0 {
		goto O
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aC&2 != 0 {
		goto P
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = 0
	if base.B2i32(I&2048 == aG)|I&16 == aG {
		goto Q
	}
	J = aC
R:
	if J&268435456 == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if base.B2i32(cb == 0)|J&4096 != 0 {
		goto d
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cc != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	cd = Fn2842(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	if cd != -1 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cf)+8)) = aH
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cg&6 == aH {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if ci == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cj - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4336(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
K:
	at = 1
	goto M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = base.B2i32(bI == ar)
	goto N
O:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av&4 != 0 {
		goto S
	}
	aw = 8502116
T:
	if av&1 != 0 {
		goto U
	}
	ax = aw
V:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e + ay
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bL + ay
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8427122, f+32)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bN)+8)) = az
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bO&6 == az {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bQ == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bR - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn4336(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto a
S:
	aw = 8480924
	goto T
U:
	ax = 8514846
	goto V
P:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e + G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bU + G
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8391413, f+G)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bW)+8)) = aD
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bX&6 == aD {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bZ == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4336(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	goto a
d:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ct != 11 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cv = Fn2841(m, c, e, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cx)+8)) = aN
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cy&6 == aN {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cA == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cB = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cB - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4336(m, cC)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto a
W:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cm)+8)) = aK
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cn&6 == aK {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cp == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cq - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4336(m, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	goto a
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if b4 == 2 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn2943(m, c, e)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b7 == 2 {
		goto Z
	}
aa:
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b9 != 0 {
		goto W
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = ca
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I | 16
	goto Y
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8 & -17
	goto aa
H:
	aW = aV & 128
	goto I
J:
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cP + 1
	goto p
}
func Fn3904(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, j, bA, d, bB, f, o, g, aj, bC, bD, F, G, bE, ak, H int32
	var al, p, q, bF, am, bG, bH, an, I, ao, J, r, bI, ap, bJ, aq int32
	var bK, bL, ar, bM, as, at, bN, au, bO, bP, s, bQ, bR, bS, av, bT int32
	var aw, bU, ax, ay, t, bV, bW, k, az, bX, aA, aB, bY, aC, bZ, b0 int32
	var K, b1, h, aD, b2, b3, L, N, b4, aE, O, aF, u, v, b5, aG int32
	var b6, b7, aH, P, aI, Q, w, b8, R, b9, aJ, ca, aK, cb, cc, aL int32
	var cd, aM, aN, ce, aO, cf, x, cg, ch, ci, aP, cj, aQ, ck, aR, aS int32
	var y, cl, cm, l, cn, S, co, aT, cp, aU, cq, cr, aV, cs, aW, aX int32
	var ct, aY, cu, n, T, aZ, cv, a0, U, a1, z, A, cw, a2, cx, cy int32
	var a3, V, a4, W, B, a5, cz, a6, a7, cA, a8, cB, a9, ba, cC, i int32
	var bb, cD, cE, X, Y, cF, bc, Z, bd, C, D, cG, be, cH, cI, bf int32
	var aa, bg, ab, E, cJ, ac, cK, bh, cL, bi, cM, cN, bj, cO, bk, bl int32
	var cP, bm, cQ, bn, cR, bo, ad, ae, af, cS, bp, cT, bq, cU, cV, cW int32
	var ag, cX, br, cY, bs, cZ, c0, c1, bt, bu, c2, c3, ah, c4, ai, c5 int32
	var bv, c6, bw, c7, c8, c9, bx, by, da, db, dc, e, dd, de, c int32
	_, _, _ = bC, b2, cD
	bz = m.G0
	j = bz - 16
	m.G0 = j
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + bB
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o == 6 {
		goto D
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bP != 0 {
		goto E
	}
	if uint32(o) <= 2 {
		goto F
	}
	if o != 10 {
		bn = f
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = a9 + 8
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+16)))
	if cC != 6 {
		bn = ba
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bb == 0 {
		goto G
	}
	X = bb
H:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Y+(cF|X)<<2)))
	if bc == -1 {
		goto j
	}
	Z = bc + Y
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if bd == i {
		ab = Z
		goto k
	}
	C = Z
	D = bd
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(cG != X) != 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if be != cH {
		goto l
	}
	m.StepsLeft = b - 1
	cI = Fn6131(m, D+16, i+16, be)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		ab = C
		goto k
	}
l:
	bf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bf == -1 {
		goto j
	}
	aa = bf + Y
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if bg != i {
		C = aa
		D = bg
		goto I
	}
	ab = aa
k:
	E = ab
J:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = l0 + cJ
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if cK == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = cL - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn4336(m, cM)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
m:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bj != 18 {
		goto K
	}
	if E != 0 {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cP == 1 {
		e = bl
		goto b
	}
	c = bl
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	dd = Fn2986(m, l0, e)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	c = dd
	goto a
D:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aj == 0 {
		goto M
	}
	F = aj
N:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(G+(bE|F)<<2)))
	if ak == -1 {
		goto n
	}
	H = ak + G
	al = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if al == g {
		J = H
		goto o
	}
	p = H
	q = al
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(bF != F) != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if am != bG {
		goto p
	}
	m.StepsLeft = b - 1
	bH = Fn6131(m, q+16, g+16, am)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		J = p
		goto o
	}
p:
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an == -1 {
		goto n
	}
	I = an + G
	ao = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ao != g {
		p = I
		q = ao
		goto O
	}
	J = I
o:
	r = J
P:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bI == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4610(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 18 {
		goto Q
	}
	if r != 0 {
		goto R
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if bN != 1 {
		c = at
		goto a
	}
	e = at
	goto b
M:
	m.StepsLeft = b - 1
	bC = Fn4509(m, g)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = bD
	goto N
n:
	r = 0
	goto P
c:
	m.StepsLeft = b
	return 0
S:
	if r == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if bO == 1 {
		e = au
		goto b
	}
	c = au
	goto a
Q:
	if ar == 34 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto U
	}
	as = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l0+bM)+8)) = as
	c = l1 + 28
	goto a
U:
	as = 3
	goto V
R:
	c = l1 + 56
	goto a
T:
	c = l1 + 56
	goto a
r:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = dc
	goto a
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = l0 + c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	if c5 == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	Fn4336(m, c7)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
s:
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c9 != 0 {
		goto r
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bx != 18 {
		goto W
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	da = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if da == 1 {
		e = by
		goto b
	}
	c = by
	goto a
E:
	if o == 4 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if b0 != 10 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	switch b1 - 4 {
	case 0:
		goto Y
	default:
		goto d
	case 2:
		goto Z
	}
X:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bQ&4 != 0 {
		goto aa
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = aw + (bU|s)<<2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == -1 {
		goto e
	}
	t = ay + aw
	bV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if s == bV {
		goto ac
	}
ad:
	ax = t + 12
	goto ab
ae:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az != 18 {
		goto af
	}
	if k != 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if bY == 1 {
		e = aB
		goto b
	}
	c = aB
	goto a
f:
	goto ae
e:
	k = 0
	goto f
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bR) <= uint32(s) {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = bS + s<<4
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if bT != 0 {
		k = av
		goto f
	}
	goto e
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bW == 0 {
		k = t
		goto f
	}
	goto ad
ah:
	if k == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if bZ == 1 {
		e = aC
		goto b
	}
	c = aC
	goto a
af:
	if az == 34 {
		goto ah
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto aj
	}
	aA = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+bX)+8)) = aA
	c = l1 + 28
	goto a
aj:
	aA = 3
	goto ak
ag:
	c = l1 + 56
	goto a
ai:
	c = l1 + 56
	goto a
Y:
	x = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cg&4 != 0 {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = aQ + (ck|x)<<2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == -1 {
		goto g
	}
	y = aS + aQ
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if x == cl {
		goto an
	}
ao:
	aR = y + 12
	goto am
Z:
	h = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aD == 0 {
		goto ap
	}
	L = aD
aq:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(N+(b4|L)<<2)))
	if aE == -1 {
		goto t
	}
	O = aE + N
	aF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aF == h {
		Q = O
		goto u
	}
	u = O
	v = aF
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(b5 != L) != 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aG != b6 {
		goto v
	}
	m.StepsLeft = b - 1
	b7 = Fn6131(m, v+16, h+16, aG)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		Q = u
		goto u
	}
v:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aH == -1 {
		goto t
	}
	P = aH + N
	aI = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aI != h {
		u = P
		v = aI
		goto ar
	}
	Q = P
u:
	w = Q
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if b9 == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4336(m, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL != 18 {
		goto at
	}
	if w != 0 {
		goto au
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if ce == 1 {
		e = aN
		goto b
	}
	c = aN
	goto a
ap:
	m.StepsLeft = b - 1
	b2 = Fn4509(m, h)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = b3
	goto aq
t:
	w = 0
	goto as
av:
	if w == 0 {
		goto aw
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cf == 1 {
		e = aO
		goto b
	}
	c = aO
	goto a
at:
	if aL == 34 {
		goto av
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 0 {
		goto ax
	}
	aM = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+cd)+8)) = aM
	c = l1 + 28
	goto a
ax:
	aM = 3
	goto ay
au:
	c = l1 + 56
	goto a
aw:
	c = l1 + 56
	goto a
az:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = l0 + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if co == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cp - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn4336(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
x:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV != 18 {
		goto aA
	}
	if l != 0 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if ct == 1 {
		e = aX
		goto b
	}
	c = aX
	goto a
h:
	goto az
g:
	l = 0
	goto h
al:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ch) <= uint32(x) {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = ci + x<<4
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if cj != 0 {
		l = aP
		goto h
	}
	goto g
an:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cm == 0 {
		l = y
		goto h
	}
	goto ao
aC:
	if l == 0 {
		goto aD
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cu == 1 {
		e = aY
		goto b
	}
	c = aY
	goto a
aA:
	if aV == 34 {
		goto aC
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto aE
	}
	aW = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(l0+cs)+8)) = aW
	c = l1 + 28
	goto a
aE:
	aW = 3
	goto aF
aB:
	c = l1 + 56
	goto a
aD:
	c = l1 + 56
	goto a
F:
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(T+(aZ|cv)<<2)))
	if a0 == -1 {
		goto y
	}
	U = a0 + T
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a1 == n {
		W = U
		goto z
	}
	z = U
	A = a1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if base.B2i32(A == 0)|base.B2i32(cw != aZ) != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if a2 != cx {
		goto A
	}
	m.StepsLeft = b - 1
	cy = Fn6131(m, A+16, n+16, a2)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		W = z
		goto z
	}
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a3 == -1 {
		goto y
	}
	V = a3 + T
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if a4 != n {
		z = V
		A = a4
		goto aG
	}
	W = V
z:
	B = W
aH:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a5 != 18 {
		goto aI
	}
	if B != 0 {
		goto aJ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cA == 1 {
		e = a7
		goto b
	}
	c = a7
	goto a
y:
	B = 0
	goto aH
aK:
	if B == 0 {
		goto aL
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cB == 1 {
		e = a8
		goto b
	}
	c = a8
	goto a
aI:
	if a5 == 34 {
		goto aK
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B != 0 {
		goto aM
	}
	a6 = 2
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+cz)+8)) = a6
	c = l1 + 28
	goto a
aM:
	a6 = 3
	goto aN
aJ:
	c = l1 + 56
	goto a
aL:
	c = l1 + 56
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = bo
	ae = cR * 24
	af = bo + 20
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if cS == 0 {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	cT = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cT&64 != 0 {
		goto aP
	}
	bq = 262
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bq
	m.StepsLeft = b - 1
	cU = Fn4392(m, bn, j)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	if cU != 0 {
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = l0 + cW
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if cX == 0 {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	cY = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = cY - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs != 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn4336(m, cZ)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto c
	}
C:
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c1 != 0 {
		goto r
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 18 {
		goto aR
	}
	if bt == 34 {
		goto aS
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+c3)+8)) = 3
	c = l1 + 28
	goto a
G:
	m.StepsLeft = b - 1
	cD = Fn4509(m, i)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = cE
	goto H
j:
	E = 0
	goto J
aT:
	if E == 0 {
		goto aU
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cQ == 1 {
		e = bm
		goto b
	}
	c = bm
	goto a
K:
	if bj == 34 {
		goto aT
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != 0 {
		goto aV
	}
	bk = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(l0+cO)+8)) = bk
	c = l1 + 28
	goto a
aV:
	bk = 3
	goto aW
L:
	c = l1 + 56
	goto a
aU:
	c = l1 + 56
	goto a
aR:
	c = l1 + 56
	goto a
B:
	ah = 24
	ad = ad + ah
	ae = ae - ah
	af = af + ah
	goto aO
aP:
	bq = 6
	goto aQ
aS:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if c2 == 1 {
		e = bu
		goto b
	}
	c = bu
	goto a
aX:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+db)+8)) = 2
	c = l1 + 28
	goto a
W:
	if bx != 34 {
		goto aX
	}
	c = l1 + 56
	goto a
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ai, c, aj, D, e, h, E, q, r, ak, al, am, an, ao, d int32
	var f, ap, F, G, aq, H, n, I, k, J, K, L, ar, as, at, N int32
	var O, au, av, P, aw, g, ax, Q, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ, o, aR, aS, aT int32
	var i, S, aU, s, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, p int32
	var T, a6, a7, a8, U, a9, ba, V, bb, bc, t, u, W, bd, be, bf int32
	var v, bg, X, l, Y, w, Z, aa, x, j, bh, y, bi, ab, ac, bj int32
	var bk, bl, bm, bn, ad, bo, ae, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, af, bz, bA, bB, bC, ag, bD, bE, bF, bG, z, bH, bI, bJ, bK int32
	var A, bL, bM, bN, bO, B, bP, bQ int32
	var ah int64
	C = 0
	ai = m.G0
	c = ai - 160
	m.G0 = c
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aj&128 == C {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8391560, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8565553, c+16)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h
	B = 16
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bO + B
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f + B
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bN + B
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8478382, c+96)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bK + A
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f + A
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bJ + A
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8514906, c+112)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bG + z
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f + z
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bF + z
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8493717, c+128)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = h
	ag = 16
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f + ag
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bC + ag
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8416779, c+144)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bA + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8400392, c+48)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	af = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = f + af
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by + af
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8565115, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8392944, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8480745, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8392904, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8480837, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8389308, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8389525, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, _consts[216]))
	h = l1 + 16
	E = D
	q = l3 + 12
	r = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) <= uint32(r) {
		goto w
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[11])) = ap
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = 4
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq&7 == G {
		goto x
	}
	H = 1
y:
	n = F | H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I&16 != 0 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	J = F & 32
	K = n & 4
	if K != 0 {
		goto z
	}
	L = 0
A:
	if L != 0 {
		goto s
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ar&1 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n | 64
	if k != 0 {
		goto r
	}
C:
	if K != 0 {
		goto q
	}
	if J == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8466200, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+276))
	*(*int32)(unsafe.Add(a, uint32(e)+276)) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(e)+252))
	if al == 0 {
		goto D
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an == 0 {
		goto F
	}
G:
	m.G0 = c + 160
	m.StepsLeft = b
	return
D:
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 59
	goto E
F:
	m.StepsLeft = b - 1
	Fn2489(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		goto G
	}
a:
	m.StepsLeft = b
	return
x:
	H = G
	goto y
z:
	L = J
	goto A
d:
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if at != 3 {
		goto b
	}
	N = f + 16
	O = 3
	m.StepsLeft = b - 1
	au = Fn4385(m, N, O, 8408102, O)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if av != 3 {
		goto b
	}
	P = 3
	m.StepsLeft = b - 1
	aw = Fn4385(m, N, P, 8407513, P)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto b
	}
	g = 1
e:
	if g == -1 {
		goto o
	}
	if k == 0 {
		goto f
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ax != 287 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, _consts[180]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	m.StepsLeft = b - 1
	aC = Fn306(m, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn309(m, 256, aC)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aH = Fn4276(m, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn306(m, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn310(m, 513, aE, aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn310(m, 518, aL, Q)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = aN
J:
	m.StepsLeft = b - 1
	aP = Fn318(m, 132, R)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aP
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto K
	}
	if o != 0 {
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[180]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	m.StepsLeft = b - 1
	a3 = Fn306(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(c+80))) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	a5 = m.G0
	p = a5 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c - -64
	m.StepsLeft = b - 1
	T = Fn315(m, 0, p+12)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.G0 = p + 16
	m.StepsLeft = b - 1
	a7 = Fn318(m, 136, T)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a7
	U = T + 8
M:
	a9 = *(*int32)(unsafe.Add(a, _consts[180]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+228))
	m.StepsLeft = b - 1
	V = Fn306(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	t = 0
	u = U
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	W = f + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	m.StepsLeft = b - 1
	bd = Fn4528(m, 0, 8427076, c+32)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bd
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	v = Fn4209(m, 0, d, 1, bf, g)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = l0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if X != 0 {
		goto O
	}
	l = *(*int32)(unsafe.Add(a, _consts[193]))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 8 <= uint32(Y-w) {
		goto P
	}
	Z = 24
	aa = Y - l
	if uint32(aa) <= uint32(Z) {
		goto Q
	}
	x = aa
R:
	m.StepsLeft = b - 1
	j = Fn4609(m, x)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[193])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + x
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 24
	y = j + 16
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ab = bi
T:
	ac = ab + g<<2
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bj != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = v
	if g != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	bk = Fn2492(m, l0, v)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	switch bk + 1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = bo - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto c
	}
	if ad&128 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	if t != 0 {
		goto X
	}
Y:
	if u != 0 {
		goto Z
	}
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = bq
	q = q + 4
	r = r + 1
	goto v
ab:
	if k == 0 {
		goto p
	}
	goto d
B:
	if base.B2i32(I&64 == 0)|k != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n | 64
	goto C
b:
	g = -1
	goto e
H:
	g = 0
	goto e
I:
	m.StepsLeft = b - 1
	ay = Fn309(m, 278, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = ay
	goto J
K:
	if o != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aR = Fn317(m, 136)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aR
	t = d + 36
	u = 0
	goto N
L:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aT != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if S&8 != 0 {
		goto l
	}
	if S&16 != 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aU != 0 {
		goto j
	}
	s = 0
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(aV == s)^base.B2i32(l2 != s) != 0 {
		U = s
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn2490(m, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ab = X
	goto T
P:
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 8
	y = w
	goto S
Q:
	x = Z
	goto R
U:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = bn + 1
	goto g
V:
	m.StepsLeft = b - 1
	Fn2491(m, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto aa
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, V, L, W, aS, X, k, aT, aU, Y, aV, aW, aX, aY, aZ int32
	var Z, a0, a1, E, a2, aa, a3, y, F, g, a4, ab, ac, a5, N, a6 int32
	var v, a7, a8, a9, ba, bb, ad, bc, bd, ae, be, af, bf, bg, ag, bh int32
	var O, c, d, G, e, f, w, bi, bj, p, bk, ah, bl, ai, bm, aj int32
	var bn, ak, al, bo, bp, am, an, bq, z, br, bs, q, bt, ao, bu, ap int32
	var bv, aq, bw, ar, as, bx, by, at, au, bz, P, Q, av, bA, aw, bB int32
	var bC, bD, ax, bE, ay, bF, r, bG, bH, s, bI, az, bJ, aA, bK, aB int32
	var bL, aC, aD, bM, bN, aE, bO, A, bP, bQ, x, bR, bS, aF, aG, bT int32
	var bU, B, aH, bV, bW, aI, bX, i, bY, aJ, bZ, t, b0, aK, b1, aL int32
	var b2, aM, b3, aN, aO, b4, h, j, l, n, b5, aP, b6, H, I, R int32
	var S, J, K, b7, b8, aQ, b9, o, C, T, ca, cb, aR, cc, u int32
	D = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch U - 6 {
	case 0:
		goto z
	default:
		X = U
		k = l1
	case 4:
		goto A
	}
B:
	if X != 8 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	if Y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aV = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto f
	}
j:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return u
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(-25-z) < uint32(w) {
		goto E
	}
	r = w + z
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0 == G {
		goto F
	}
	m.StepsLeft = b - 1
	i = Fn4609(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	if w != 0 {
		goto G
	}
H:
	if l0 != l1 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bZ == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL == 26 {
		goto J
	}
	aN = t
	aO = aL
K:
	if aO&-1008 != 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, aN)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b5 | Q&bG&512
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aP = h + 16
	if z != 0 {
		goto L
	}
M:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+r))) = uint8(b6)
	H = j
	I = l
	R = n
q:
	if R == 0 {
		o = H
		C = I
		goto g
	}
	J = H
	K = I
N:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b7&64 != 0 {
		o = J
		C = K
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		o = J
		C = K
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	o = J
	C = K
g:
	if C == 0 {
		goto j
	}
	T = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ca&64 != 0 {
		u = T
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = cb - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		u = T
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	u = T
	goto b
m:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch a4 - 6 {
	case 0:
		N = l2
		goto r
	default:
		v = l2
	case 4:
		goto O
	}
P:
	if F != 0 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 + 1
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a9 != 8 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if ad == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bc = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, y, v)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto j
	}
t:
	m.StepsLeft = b - 1
	ae = Fn4358(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ae != 0 {
		goto Q
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf&64 != 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bg - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
u:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
R:
	y = k
	F = aa
	g = E
	goto m
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = l1
	F = D
	g = a3
	goto m
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = V + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if W != 6 {
		X = W
		k = L
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	y = L
	F = D
	g = aS
	goto m
f:
	m.StepsLeft = b - 1
	E = Fn4358(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if E == 0 {
		goto S
	}
	aa = 1
	if base.B2i32(l0 != k)|base.B2i32(l2 != k) != 0 {
		goto R
	}
	O = l2
	c = E
	d = E
	G = l2
	e = D
	f = aa
	goto l
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 8 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	if Z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto j
	}
	goto f
a:
	m.StepsLeft = b
	return 0
S:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	c = a6
	d = g
	G = y
	e = D
	f = F
	goto l
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = ab + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if a5 != 6 {
		v = ac
		goto P
	}
	N = ac
	goto r
Q:
	af = 1
	O = v
	c = ae
	d = g
	G = y
	e = af
	f = af
	goto l
n:
	S = 0
	if f == S {
		u = S
		goto b
	}
	J = c
	K = S
	goto N
C:
	if l0 == O {
		goto T
	}
U:
	if l0 != l1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bj == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bk - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ai == 26 {
		goto W
	}
	ak = p
	al = ai
X:
	if al&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = bp & 64
	if e != 0 {
		goto Y
	}
	if am != 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto n
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4336(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
W:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if bm&2 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	al = bn
	goto X
Y:
	if am != 0 {
		goto aa
	}
	an = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	goto n
aa:
	an = 6
	goto ab
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto n
D:
	if l0 == G {
		goto ac
	}
ad:
	if l0 != l1 {
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bs == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = bt - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao == 0 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ap == 26 {
		goto af
	}
	ar = q
	as = ap
ag:
	if as&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4321(m, ar)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = by & 64
	if at != 0 {
		goto ah
	}
	au = 262
ai:
	if f != 0 {
		P = au
		goto v
	}
	if at != 0 {
		P = 6
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
	P = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	o = c
	C = e
	goto g
ac:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4336(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bv&2 == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = aq
	as = bw
	goto ag
ah:
	au = 6
	goto ai
E:
	av = 0
	if f&base.B2i32(Q&64 == av) == av {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
w:
	if e == 0 {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bC&64 != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
o:
	ay = 0
	m.StepsLeft = b - 1
	Fn4551(m, ay, 8396130, ay)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
h:
	h = B
	j = B
	l = 0
	n = aH
	goto c
F:
	if f != 0 {
		goto aj
	}
	aE = Q
ak:
	if aE&64 != 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	A = Fn4611(m, d, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bQ & -513
	B = A
y:
	aH = 0
	if c != d {
		h = B
		j = c
		l = e
		n = aH
		goto c
	}
	if e == 0 {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
x:
	m.StepsLeft = b - 1
	x = Fn4609(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = bS + 1
	if aF != 0 {
		goto al
	}
am:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bT&64 != 0 {
		B = x
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU - 1
	B = x
	goto y
aj:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bH == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	az = bI - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az == 0 {
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aA == 26 {
		goto ao
	}
	aC = s
	aD = aA
ap:
	if aD&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4321(m, aC)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = bN
	goto ak
an:
	m.StepsLeft = b - 1
	Fn4336(m, s)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
ao:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if bK&2 == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = aB
	aD = bL
	goto ap
al:
	aG = 16
	base.MemoryCopy(m, x+aG, d+aG, aF)
	goto am
G:
	aJ = 16
	base.MemoryCopy(m, i+aJ, d+aJ, w)
	goto H
I:
	m.StepsLeft = b - 1
	Fn4336(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
	goto c
J:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if b2&2 == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = aM
	aO = b3
	goto K
L:
	base.MemoryCopy(m, aP+w, j+16, z)
	goto M
}
func Fn4611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a8, a9, ba, bb, ag, bc, bd, be, bf, d, bg, ah, f, o, ai int32
	var y, p, aj, g, bh, z, ak, A, al, am, bi, B, an, ao, ap, aq int32
	var q, C, bj, bk, ar, as, bl, bm, D, bn, at, E, bo, au, F, r int32
	var av, G, aw, ax, bp, H, ay, az, aA, s, I, bq, br, aB, aC, bs int32
	var bt, J, bu, aD, K, bv, aE, aF, aG, e, aH, t, aI, k, bw, L int32
	var aJ, bx, l, u, aK, by, aL, aM, v, N, O, aN, aO, bz, aP, P int32
	var Q, aQ, bA, R, aR, bB, w, S, j, aS, i, n, T, bC, aT, U int32
	var V, aU, bD, W, aV, aW, bE, bF, aX, bG, X, aY, bH, Y, aZ, a0 int32
	var bI, a1, a2, x, Z, aa, a3, a4, bJ, ab, ac, a5, ad, ae, af, a6 int32
	var bK, h, a7, bL, bM, bN int32
	c = *(*int32)(unsafe.Add(a, _consts[217]))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 != 0 {
		goto f
	}
	ag = l0 & 2097151
	if ag == 0 {
		goto g
	}
	d = l0 & -2097152
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == bg {
		goto h
	}
c:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb == 0 {
		m.StepsLeft = b
		return ba
	}
b:
	m.StepsLeft = b
	return 0
g:
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	be = Fn4579(m, c, l0, l1, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	m.StepsLeft = b
	return be
i:
	m.StepsLeft = b - 1
	bc = Fn4573(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	m.StepsLeft = b
	return bc
a:
	if uint32(h) < uint32(l1) {
		goto j
	}
	a7 = l1
k:
	m.StepsLeft = b - 1
	bL = Fn4580(m, c, l0, f, a7)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	m.StepsLeft = b
	return bL
h:
	ah = 8
	if uint32(l1) <= uint32(ah) {
		goto l
	}
	f = l1
m:
	o = int32(uint32(ag) >> 12)
	ai = d | o<<2
	y = *(*int32)(unsafe.Add(a, uint32(ai)+416))
	if y < 0 {
		goto n
	}
	if l0&4095 != 0 {
		goto c
	}
	e = y << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto a
	}
	aH = f + 4095
	t = aH & 4190208
	if t == e {
		goto d
	}
	aI = ai + 416
	k = int32(uint32(aH) >> 12)
	if uint32(t) < uint32(e) {
		goto o
	}
	S = o + k
	if 512 < uint32(S) {
		h = e
		goto a
	}
	j = d + 352
	aS = int32(uint32(e) >> 12)
	i = aS + o
	n = int32(uint32(i) >> 5)
	T = k - aS
	if T == 1 {
		goto p
	}
	aT = i & 31
	U = S - 1
	V = int32(uint32(U) >> 5)
	if V != n {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	X = -1
	aY = bG & (X << (uint(aT) % 32) & int32(uint32(X)>>(uint(U^X)%32)))
r:
	if aY != 0 {
		h = e
		goto a
	}
s:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = bH + (t - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(Y) < uint32(aZ) {
		goto t
	}
	a0 = Y
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bI - T
	if T == 1 {
		goto v
	}
	a1 = i & 31
	a2 = 5
	x = int32(uint32(i) >> (uint(a2) % 32))
	Z = S - 1
	aa = int32(uint32(Z) >> (uint(a2) % 32))
	if x != aa {
		goto w
	}
	ad = -1
	ae = x
	af = ad << (uint(a1) % 32) & int32(uint32(ad)>>(uint(Z^ad)%32))
e:
	a6 = j + ae<<2
	bK = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bK | af
	*(*int32)(unsafe.Add(a, uint32(aI))) = k | 1073741824
d:
	m.StepsLeft = b
	return l0
l:
	f = ah
	goto m
n:
	p = y & 31
	aj = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[218])))
	if uint32(f) <= uint32(g) {
		goto x
	}
	if 3072 < uint32(l1) {
		h = g
		goto a
	}
	F = f - 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 64 {
		goto y
	}
	av = base.I32_clz(F)
	G = int32(uint32(F)>>(uint(29-av)%32)) - av<<2 + 104
z:
	aw = G << 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[218])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = ax + bp
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	if uint32(H) < uint32(r) {
		goto A
	}
	ay = H
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = c + 20
	aA = aw + az
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	if s != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bs = Fn4574(m, c, G)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	J = bs
D:
	if g != 0 {
		goto E
	}
F:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu - g
	aD = az + p<<2
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+g-4))) = bv ^ (base.I32_rotr(K, int32(24))&aE | base.I32_rotr(K&aE, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = l0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aF) < uint32(r) {
		goto G
	}
	aG = aF
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	m.StepsLeft = b
	return J
x:
	if p == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[219])))
	if uint32(bh) <= uint32(f) {
		goto d
	}
	z = f - 1
	if uint32(l1) <= 64 {
		goto I
	}
	ak = base.I32_clz(z)
	A = int32(uint32(z)>>(uint(29-ak)%32)) - ak<<2 + 104
J:
	al = A << 2
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[218])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = am + bi
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) < uint32(an) {
		goto K
	}
	ao = B
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ap = c + 20
	aq = al + ap
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bl = Fn4574(m, c, A)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	D = bl
N:
	if f != 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn - g
	at = ap + p<<2
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+g-4))) = bo ^ (base.I32_rotr(E, int32(24))&au | base.I32_rotr(E&au, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(at))) = l0
	m.StepsLeft = b
	return D
I:
	A = int32(uint32(z) >> 3)
	goto J
K:
	ao = an
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	D = q
	goto N
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(q+am-4)))
	ar = bj ^ bk
	as = 16711935
	if C != base.I32_rotr(ar&as, int32(8))|base.I32_rotr(ar, int32(24))&as {
		goto c
	}
	goto R
O:
	base.MemoryCopy(m, D, l0, f)
	goto P
y:
	G = int32(uint32(F) >> 3)
	goto z
A:
	ay = r
	goto B
C:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	J = s
	goto D
S:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(s+ax-4)))
	aB = bq ^ br
	aC = 16711935
	if I != base.I32_rotr(aB&aC, int32(8))|base.I32_rotr(aB, int32(24))&aC {
		goto c
	}
	goto T
E:
	base.MemoryCopy(m, J, l0, g)
	goto F
G:
	aG = r
	goto H
o:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = e - t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw - L
	*(*int32)(unsafe.Add(a, uint32(aI))) = k | 1073741824
	aJ = int32(uint32(L) >> 12)
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ + bx
	l = o + k
	u = d + 352
	if L == 4096 {
		goto U
	}
	aL = l & 31
	aM = 5
	v = int32(uint32(l) >> (uint(aM) % 32))
	N = l + aJ - 1
	O = int32(uint32(N) >> (uint(aM) % 32))
	if v != O {
		goto V
	}
	aR = u + v<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aR)))
	w = -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bB & (w<<(uint(aL)%32)&int32(uint32(w)>>(uint(N^w)%32)) ^ w)
	m.StepsLeft = b
	return l0
U:
	aK = u + int32(uint32(l)>>3)&262140
	by = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = by & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
V:
	aN = v << 2
	aO = u + aN
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bz & int32(int64(aP<<(uint(aL)%32))^int64(aP))
	P = v - O + 1
	Q = d + aN + 356
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		aQ = u + O<<2
		bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
		R = -1
		*(*int32)(unsafe.Add(a, uint32(aQ))) = bA & (int32(uint32(R)>>(uint(N^R)%32)) ^ R)
		m.StepsLeft = b
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	P = P + 1
	Q = Q + 4
	goto W
p:
	bC = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bC)>>(uint(i)%32))&1 == 0 {
		goto s
	}
	h = e
	goto a
q:
	aU = n << 2
	bD = *(*int32)(unsafe.Add(a, uint32(j+aU)))
	if int32(uint32(bD)>>(uint(aT)%32)) != 0 {
		h = e
		goto a
	}
	W = d + aU + 356
	aV = n - V
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV + 1
	if aW == 0 {
		bF = *(*int32)(unsafe.Add(a, uint32(j+V<<2)))
		aX = -1
		aY = bF & int32(uint32(aX)>>(uint(U^aX)%32))
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	if bE == 0 {
		W = W + 4
		aV = aW
		goto X
	}
	h = e
	goto a
t:
	a0 = aZ
	goto u
v:
	ae = int32(uint32(i) >> 5)
	af = int32(1) << (uint(i) % 32)
	goto e
w:
	a3 = x << 2
	a4 = j + a3
	bJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = int32(int64(bJ) | int64(int32(-1)<<(uint(a1)%32)))
	ab = x - aa + 1
	ac = d + a3 + 356
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		a5 = -1
		ae = aa
		af = int32(uint32(a5) >> (uint(Z^a5) % 32))
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
	ab = ab + 1
	ac = ac + 4
	goto Y
j:
	a7 = h
	goto k
}
func Fn4612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ba, bb, bc, bd, ai, be, bf, bg, bh, d, bi, aj, f, o, ak int32
	var y, p, al, g, bj, z, am, A, an, ao, bk, B, ap, aq, ar, as int32
	var q, C, bl, bm, at, au, bn, bo, D, E, bp, av, F, bq, aw, G int32
	var r, ax, H, ay, az, br, I, aA, aB, aC, s, J, bs, bt, aD, aE int32
	var bu, bv, K, L, bw, aF, N, bx, aG, aH, aI, e, aJ, t, aK, k int32
	var by, O, aL, bz, l, u, aM, bA, aN, aO, v, P, Q, aP, aQ, bB int32
	var aR, R, S, aS, bC, T, aT, bD, w, U, j, aU, i, n, V, bE int32
	var aV, W, X, aW, bF, Y, aX, aY, bG, bH, aZ, bI, Z, a0, bJ, aa int32
	var a1, a2, bK, a3, a4, x, ab, ac, a5, a6, bL, ad, ae, a7, af, ag int32
	var ah, a8, bM, h, a9, bN, bO, bP int32
	c = *(*int32)(unsafe.Add(a, _consts[217]))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba != 0 {
		goto f
	}
	ai = l0 & 2097151
	if ai == 0 {
		goto g
	}
	d = l0 & -2097152
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == bi {
		goto h
	}
c:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		m.StepsLeft = b
		return bc
	}
b:
	m.StepsLeft = b
	return 0
g:
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bg = Fn4579(m, c, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	m.StepsLeft = b
	return bg
i:
	m.StepsLeft = b - 1
	be = Fn4573(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	m.StepsLeft = b
	return be
a:
	if uint32(h) < uint32(l2) {
		goto j
	}
	a9 = l2
k:
	m.StepsLeft = b - 1
	bN = Fn4580(m, c, l0, f, a9)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	m.StepsLeft = b
	return bN
h:
	aj = 8
	if uint32(l1) <= uint32(aj) {
		goto l
	}
	f = l1
m:
	o = int32(uint32(ai) >> 12)
	ak = d | o<<2
	y = *(*int32)(unsafe.Add(a, uint32(ak)+416))
	if y < 0 {
		goto n
	}
	if l0&4095 != 0 {
		goto c
	}
	e = y << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto a
	}
	aJ = f + 4095
	t = aJ & 4190208
	if t == e {
		goto d
	}
	aK = ak + 416
	k = int32(uint32(aJ) >> 12)
	if uint32(t) < uint32(e) {
		goto o
	}
	U = o + k
	if 512 < uint32(U) {
		h = e
		goto a
	}
	j = d + 352
	aU = int32(uint32(e) >> 12)
	i = aU + o
	n = int32(uint32(i) >> 5)
	V = k - aU
	if V == 1 {
		goto p
	}
	aV = i & 31
	W = U - 1
	X = int32(uint32(W) >> 5)
	if X != n {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	Z = -1
	a0 = bI & (Z << (uint(aV) % 32) & int32(uint32(Z)>>(uint(W^Z)%32)))
r:
	if a0 != 0 {
		h = e
		goto a
	}
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bJ + (t - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aa) < uint32(a1) {
		goto t
	}
	a2 = aa
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bK - V
	if V == 1 {
		goto v
	}
	a3 = i & 31
	a4 = 5
	x = int32(uint32(i) >> (uint(a4) % 32))
	ab = U - 1
	ac = int32(uint32(ab) >> (uint(a4) % 32))
	if x != ac {
		goto w
	}
	af = -1
	ag = x
	ah = af << (uint(a3) % 32) & int32(uint32(af)>>(uint(ab^af)%32))
e:
	a8 = j + ag<<2
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM | ah
	*(*int32)(unsafe.Add(a, uint32(aK))) = k | 1073741824
d:
	m.StepsLeft = b
	return l0
l:
	f = aj
	goto m
n:
	p = y & 31
	al = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[218])))
	if uint32(f) <= uint32(g) {
		goto x
	}
	if 3072 < uint32(l1) {
		h = g
		goto a
	}
	G = f - 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 64 {
		goto y
	}
	ax = base.I32_clz(G)
	H = int32(uint32(G)>>(uint(29-ax)%32)) - ax<<2 + 104
z:
	ay = H << 2
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[218])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = az + br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	if uint32(I) < uint32(r) {
		goto A
	}
	aA = I
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	aB = c + 20
	aC = ay + aB
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	if s != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bu = Fn4574(m, c, H)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	K = bu
D:
	if uint32(g) < uint32(l2) {
		goto E
	}
	L = l2
F:
	if L != 0 {
		goto G
	}
H:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw - g
	aF = aB + p<<2
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+g-4))) = bx ^ (base.I32_rotr(N, int32(24))&aG | base.I32_rotr(N&aG, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aH) < uint32(r) {
		goto I
	}
	aI = aH
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	m.StepsLeft = b
	return K
x:
	if p == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[219])))
	if uint32(bj) <= uint32(f) {
		goto d
	}
	z = f - 1
	if uint32(l1) <= 64 {
		goto K
	}
	am = base.I32_clz(z)
	A = int32(uint32(z)>>(uint(29-am)%32)) - am<<2 + 104
L:
	an = A << 2
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[218])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = ao + bk
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) < uint32(ap) {
		goto M
	}
	aq = B
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	ar = c + 20
	as = an + ar
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	if q != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bn = Fn4574(m, c, A)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	D = bn
P:
	if uint32(f) < uint32(l2) {
		goto Q
	}
	E = l2
R:
	if E != 0 {
		goto S
	}
T:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp - g
	av = ar + p<<2
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+g-4))) = bq ^ (base.I32_rotr(F, int32(24))&aw | base.I32_rotr(F&aw, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(av))) = l0
	m.StepsLeft = b
	return D
K:
	A = int32(uint32(z) >> 3)
	goto L
M:
	aq = ap
	goto N
O:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(as))) = C
	D = q
	goto P
U:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(q+ao-4)))
	at = bl ^ bm
	au = 16711935
	if C != base.I32_rotr(at&au, int32(8))|base.I32_rotr(at, int32(24))&au {
		goto c
	}
	goto V
Q:
	E = f
	goto R
S:
	base.MemoryCopy(m, D, l0, E)
	goto T
y:
	H = int32(uint32(G) >> 3)
	goto z
A:
	aA = r
	goto B
C:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(aC))) = J
	K = s
	goto D
W:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(s+az-4)))
	aD = bs ^ bt
	aE = 16711935
	if J != base.I32_rotr(aD&aE, int32(8))|base.I32_rotr(aD, int32(24))&aE {
		goto c
	}
	goto X
E:
	L = g
	goto F
G:
	base.MemoryCopy(m, K, l0, L)
	goto H
I:
	aI = r
	goto J
o:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = e - t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by - O
	*(*int32)(unsafe.Add(a, uint32(aK))) = k | 1073741824
	aL = int32(uint32(O) >> 12)
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL + bz
	l = o + k
	u = d + 352
	if O == 4096 {
		goto Y
	}
	aN = l & 31
	aO = 5
	v = int32(uint32(l) >> (uint(aO) % 32))
	P = l + aL - 1
	Q = int32(uint32(P) >> (uint(aO) % 32))
	if v != Q {
		goto Z
	}
	aT = u + v<<2
	bD = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bD & (w<<(uint(aN)%32)&int32(uint32(w)>>(uint(P^w)%32)) ^ w)
	m.StepsLeft = b
	return l0
Y:
	aM = u + int32(uint32(l)>>3)&262140
	bA = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bA & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
Z:
	aP = v << 2
	aQ = u + aP
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bB & int32(int64(aR<<(uint(aN)%32))^int64(aR))
	R = aP + d + 356
	S = v - Q + 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		aS = u + Q<<2
		bC = *(*int32)(unsafe.Add(a, uint32(aS)))
		T = -1
		*(*int32)(unsafe.Add(a, uint32(aS))) = bC & (int32(uint32(T)>>(uint(P^T)%32)) ^ T)
		m.StepsLeft = b
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	R = R + 4
	S = S + 1
	goto aa
p:
	bE = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bE)>>(uint(i)%32))&1 == 0 {
		goto s
	}
	h = e
	goto a
q:
	aW = n << 2
	bF = *(*int32)(unsafe.Add(a, uint32(j+aW)))
	if int32(uint32(bF)>>(uint(aV)%32)) != 0 {
		h = e
		goto a
	}
	Y = d + aW + 356
	aX = n - X
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX + 1
	if aY == 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(j+X<<2)))
		aZ = -1
		a0 = bH & int32(uint32(aZ)>>(uint(W^aZ)%32))
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bG == 0 {
		Y = Y + 4
		aX = aY
		goto ab
	}
	h = e
	goto a
t:
	a2 = a1
	goto u
v:
	ag = int32(uint32(i) >> 5)
	ah = int32(1) << (uint(i) % 32)
	goto e
w:
	a5 = x << 2
	a6 = j + a5
	bL = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = int32(int64(bL) | int64(int32(-1)<<(uint(a3)%32)))
	ad = d + a5 + 356
	ae = x - ac + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		a7 = -1
		ag = ac
		ah = int32(uint32(a7) >> (uint(ab^a7) % 32))
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = -1
	ad = ad + 4
	ae = ae + 1
	goto ac
j:
	a9 = h
	goto k
}
func Fn4706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, be, c, o, at, bf, bg, H, bh, A, bi, bj, bk, d, au, av int32
	var W, aw, ax, ay, bl, B, X, Y, az, aA, s, aB, aC, aD, bm, t int32
	var aE, bn, h, bo, bp, bq, aF, br, e, aG, aH, bs, Z, aa, bt, bu int32
	var f, l, n, bv, ab, bw, bx, by, I, bz, bA, bB, bC, u, J, K int32
	var aI, bD, aJ, i, ac, p, q, bE, bF, bG, aK, bH, ad, L, ae, bI int32
	var bJ, bK, bL, af, N, ag, O, bM, aL, aM, v, C, bN, aN, bO, bP int32
	var bQ, bR, P, bS, aO, ah, bT, bU, bV, g, bW, bX, ai, bY, Q, bZ int32
	var R, b0, aP, S, b1, aj, w, aQ, aR, aS, aT, ak, aU, aV, aW, al int32
	var aX, aY, b2, D, x, E, b3, aZ, b4, b5, b6, am, F, an, b7, a0 int32
	var a1, b8, b9, ca, cb, cc, cd, ce, cf, a2, a3, cg, ch, ci, cj, ck int32
	var j, y, cl, cm, cn, T, co, cp, ao, a4, cq, a5, a6, cr, cs, ct int32
	var cu, G, a7, a8, a9, U, cv, cw, cx, z, r, cy, cz, ap, aq, cA int32
	var cB, cC, cD, V, ar, as, cE, ba, cF, cG, cH, bb, cI, cJ, cK, cL int32
	var bc, cM, cN, cO, cP, cQ, cR, bd int32
	_, _, _, _, _, _, _, _, _ = bU, b5, ca, ce, cj, cC, cG, cK, cO
	k = 0
	be = m.G0
	c = be - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l3 == k {
		d = k
		goto k
	}
	m.StepsLeft = b - 1
	at = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bg != 10 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bh != 0 {
		goto u
	}
	A = H + 8
v:
	m.StepsLeft = b - 1
	Fn4338(m, A)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	d = A
k:
	if l5 != 0 {
		goto w
	}
	aw = k
	ax = k
x:
	B = aw
	X = l4
	Y = ax
y:
	az = 0
	if uint32(az-l6) <= uint32(o) {
		goto z
	}
	aA = az
A:
	if l6 < 0 {
		goto B
	}
	s = l6
C:
	if uint32(o) < uint32(s) {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		t = k
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC == 0 {
		t = k
		goto f
	}
	m.StepsLeft = b - 1
	aD = Fn4707(m, aC, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if aD != 0 {
		t = aD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	bj = Fn2903(m, H, at)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == -1 {
		goto b
	}
	d = H + 8
	goto k
t:
	A = l3
	goto v
E:
	if l4 != 0 {
		goto F
	}
	ay = 1
G:
	if ay == 0 {
		B = au
		X = W
		Y = av
		goto y
	}
	m.StepsLeft = b - 1
	Fn2810(m, 4, 8405210, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
w:
	au = l5 & 512
	av = l5 & 256
	W = l5 & 255
	if W != 0 {
		goto E
	}
	aw = au
	ax = av
	goto x
F:
	ay = l4 & base.B2i32(2 < uint32(W))
	goto G
z:
	aA = l6 + o
	goto A
B:
	s = aA
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[220])) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
f:
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[220])) = aE
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[221])))
	h = aB + 1
	if bn|base.B2i32(32 < uint32(h)) == aE {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, _consts[222]))
	m.StepsLeft = b - 1
	aF = Fn4695(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if aF != 0 {
		e = aF
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
l:
	aG = 0
	if base.B2i32(l4 == aG)|base.B2i32(d == aG)|base.B2i32(X != 1) != 0 {
		f = k
		goto m
	}
	m.StepsLeft = b - 1
	aH = Fn4613(m, h, 4, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Z = aH
	aa = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		f = aH
		goto m
	}
	m.StepsLeft = b - 1
	bt = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt
	Z = Z + 4
	aa = aa - 1
	goto I
H:
	bo = *(*int32)(unsafe.Add(a, _consts[223]))
	e = bo
	goto l
m:
	l = l1 + 16
	n = e + 56
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bv&8 == 0 {
		I = 1073741824
		goto g
	}
	ab = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bw&2 == ab {
		I = ab
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bx != s {
		goto J
	}
K:
	I = 1073741824
g:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	bB = Fn4699(m, bz, l, o, s, I, e, bA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	u = bB
	J = 0
	K = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= u {
		goto M
	}
	if u == -1 {
		z = J
		r = K
		goto c
	}
	G = u
	a7 = J
	a8 = K
N:
	if G != -36 {
		goto O
	}
	U = 5
h:
	*(*int32)(unsafe.Add(a, _consts[220])) = U
	z = a7
	r = a8
c:
	cy = *(*int32)(unsafe.Add(a, _consts[223]))
	if cy != e {
		goto P
	}
Q:
	if f == 0 {
		goto i
	}
	if t == 0 {
		goto R
	}
	V = f
	ar = h
	as = t
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	if ba != 0 {
		goto T
	}
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cK = Fn4466(m, cJ, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bc = 4
	V = V + bc
	ar = ar - 1
	as = as + bc
	goto S
J:
	by = int32(*(*int8)(unsafe.Add(a, uint32(l+s))))
	if by < -64 {
		I = ab
		goto g
	}
	goto K
V:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn4709(m, cv, l, n, t, h, i, cw, l5)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	z = q
	r = p
	goto c
M:
	if u == 0 {
		goto W
	}
	aJ = u
X:
	i = aJ
	ac = J
	p = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = ac + 1
	if d == 0 {
		j = p
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bE) < uint32(bF) {
		goto Z
	}
	if l4 == 0 {
		goto V
	}
	if X == 1 {
		goto aa
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	a3 = Fn4431(m, i+base.B2i32(a2 != 0))
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	m.StepsLeft = b - 1
	Fn4709(m, a3, l, n, t, h, i, a2, l5)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cj = Fn4466(m, ci, c+16)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	j = p
j:
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if y != cl {
		a6 = y
		goto ab
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	T = Fn4699(m, cm, l, o, y, -1073741816, e, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if 0 <= T {
		goto ac
	}
	if T != -1 {
		goto ad
	}
	if uint32(o) <= uint32(y) {
		z = q
		r = j
		goto c
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if cp&8 != 0 {
		goto ae
	}
	a5 = 1
af:
	a6 = a5 + y
ab:
	if l4 == 0 {
		z = q
		r = j
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	ct = Fn4699(m, cr, l, o, a6, 1073741824, e, cs)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	u = ct
	J = q
	K = j
	goto L
W:
	aI = 0
	m.StepsLeft = b - 1
	Fn5906(m, aI, 8, 8421172, aI)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aJ = h
	goto X
Z:
	if f != 0 {
		goto ag
	}
ah:
	aK = 0
	m.StepsLeft = b - 1
	Fn5906(m, aK, 2, 8507079, aK)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ah
aa:
	if Y != 0 {
		goto ai
	}
	af = f
	N = n
	ag = i
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto ak
	}
	aL = O + l
	aM = *(*int32)(unsafe.Add(a, uint32(N+4)))
	v = aM - O
	if 2 <= uint32(v) {
		goto al
	}
	if O == aM {
		goto am
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[13])))
	P = bR
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if bS&64 != 0 {
		goto an
	}
	aO = 262
ao:
	ah = aO
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	bU = Fn4466(m, bT, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	af = af + 4
	N = N + 8
	ag = ag - 1
	goto aj
o:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g != 0 {
		goto ap
	}
	am = p
aq:
	if uint32(h) <= uint32(i) {
		j = am
		goto j
	}
	F = f + i<<2
	an = aB + 1 - i
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		j = am
		goto j
	}
	if Y != 0 {
		goto as
	}
	if B != 0 {
		goto at
	}
	cc = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	ce = Fn4466(m, cd, c)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
r:
	F = F + 4
	an = an - 1
	goto ar
ai:
	ad = i
	L = n
	ae = f
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	bK = *(*int32)(unsafe.Add(a, uint32(L+4)))
	m.StepsLeft = b - 1
	Fn4708(m, bI, l, bJ, bK, 0, B)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ad = ad - 1
	L = L + 8
	ae = ae + 4
	goto au
ak:
	if B != 0 {
		ah = 1
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	ah = 6
	goto q
al:
	m.StepsLeft = b - 1
	C = Fn4609(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	aN = C + 16
	if v != 0 {
		goto av
	}
aw:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(v+aN))) = uint8(bO)
	P = C
	goto p
av:
	base.MemoryCopy(m, aN, aL, v)
	goto aw
am:
	bP = *(*int32)(unsafe.Add(a, _consts[14]))
	P = bP
	goto p
an:
	aO = 6
	goto ao
ap:
	if p == 0 {
		goto ax
	}
	ai = p
ay:
	if g&3 == 0 {
		w = g
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bY == 0 {
		goto az
	}
	Q = g + 1
	if Q&3 == 0 {
		w = Q
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bZ == 0 {
		D = Q
		goto e
	}
	R = g + 2
	if R&3 == 0 {
		w = R
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if b0 == 0 {
		D = R
		goto e
	}
	aP = 3
	S = g + aP
	if S&aP == 0 {
		w = S
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b1 == 0 {
		D = S
		goto e
	}
	aj = g + 4
	if aj&3 != 0 {
		D = aj
		goto e
	}
	w = aj
d:
	aQ = w - 5
	aR = w - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 4
	aT = aQ + aS
	ak = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = ak
		goto aA
	}
	aW = aT
	al = ak
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if b2 != 0 {
		aW = aY
		al = al + aX
		goto aB
	}
	D = aY
e:
	x = D - g
aC:
	m.StepsLeft = b - 1
	E = Fn4609(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	aZ = E + 16
	if x != 0 {
		goto aD
	}
aE:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(x+aZ))) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	b5 = Fn4464(m, ai, ac, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	am = ai
	goto aq
ax:
	m.StepsLeft = b - 1
	bW = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ai = bW
	goto ay
az:
	x = 0
	goto aC
aD:
	base.MemoryCopy(m, aZ, g, x)
	goto aE
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = 0
	a1 = -1
	m.StepsLeft = b - 1
	Fn4708(m, b7, a0, a1, a1, a0, B)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	ca = Fn4466(m, b9, c)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto r
ac:
	if l4 != 0 {
		i = T
		ac = q
		p = j
		goto Y
	}
	z = q
	r = j
	goto c
ad:
	G = T
	a7 = q
	a8 = j
	goto N
ae:
	ao = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = ao + 1
	cq = int32(*(*int8)(unsafe.Add(a, uint32(y+(l1+17)+ao))))
	if cq < -64 {
		ao = a4
		goto aF
	}
	a5 = a4
	goto af
aG:
	if uint32(G+23) < 21 {
		goto aH
	}
	a9 = 1
aI:
	U = a9
	goto h
O:
	if G == -47 {
		U = 2
		goto h
	}
	if G != -53 {
		goto aG
	}
	U = 3
	goto h
aH:
	a9 = 4
	goto aI
P:
	m.StepsLeft = b - 1
	Fn4696(m, e)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto Q
i:
	cQ = *(*int32)(unsafe.Add(a, _consts[220]))
	if cQ == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
n:
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cO = Fn4459(m, cN, 8528768, 4, c)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto i
R:
	ap = f
	aq = h
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cC = Fn4466(m, cB, c)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ap = ap + 4
	aq = aq - 1
	goto aK
T:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cG = Fn4453(m, cF, ba, c)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cI + 1
	goto U
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if cR&8 == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bd&64|s != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bd | 512
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	goto b
}
func Fn4718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bx, aC, c, by, bz, aD, bA, bB, bC, aE, bD, o, I, bE, p int32
	var bF, bG, bH, bI, J, v, w, q, K, aF, ae, aG, aH, bJ, aI, aJ int32
	var aK, d, af, ag, x, ah, aL, bK, y, bL, bM, aM, bN, bO, ai, bP int32
	var aN, l, n, z, L, aO, aP, aQ, aR, N, O, aS, bQ, aT, A, bR int32
	var aj, aU, P, bS, aV, Q, bT, ak, aW, aX, bU, aY, aZ, a0, bV, bW int32
	var al, am, an, bX, i, R, bY, bZ, b0, B, b1, b2, C, b3, b4, a1 int32
	var a2, b5, b6, j, D, S, ao, ap, b7, a3, b8, k, aq, ar, T, U int32
	var a4, a5, V, W, a6, b9, a7, E, ca, as, a8, X, cb, a9, Y, ba int32
	var cc, bb, bc, at, cd, ce, bd, be, au, cf, av, cg, bf, Z, aw, g int32
	var ch, bg, ci, cj, aa, ck, bh, bi, bj, cl, ax, bk, cm, bl, bm, cn int32
	var co, cp, cq, ay, e, az, ab, bn, cr, cs, aA, h, ct, cu, F, cv int32
	var cw, r, cx, bo, bp, bq, br, cy, cz, ac, cA, s, bs, cB, t, G int32
	var bt, ad, H, cC, cD, bu, cE, bv, bw, cF, f, cG, cH, aB int32
	u = 0
	bx = m.G0
	aC = 32
	c = bx - aC
	m.G0 = c
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[220])) = u
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[221])))
	aD = by + 1
	if bz|base.B2i32(uint32(aC) < uint32(aD)) == u {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, _consts[222]))
	m.StepsLeft = b - 1
	aE = Fn4695(m, bB, bC)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aE != 0 {
		o = aE
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = 1
	aB = 0
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return aB
j:
	I = l4 + 16
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = o + 56
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	bH = Fn4699(m, bF, l2, l3, 0, (bE^-1)<<11&1073741824, o, bG)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	J = l5
	v = 0
	w = u
	q = bH
	K = u
	aF = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = l2 + v
	aG = 0
	if base.B2i32(J == aG)|base.B2i32(q < aG) != 0 {
		goto w
	}
	if q == 0 {
		goto x
	}
	aI = q
y:
	aJ = J
	aK = v
	d = w
	af = aI
	ag = ae
	x = K
	ah = aF
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(bK) < uint32(aL) {
		goto A
	}
	if l6 != 0 {
		goto B
	}
	ai = aL
C:
	bP = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aN = I + bP
	l = I
	n = x - aK + ai
	z = 0
	L = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(aN) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	if uint32(n) < uint32(ah) {
		j = d
		D = ah
		goto c
	}
	if 2147483636 <= uint32(n) {
		goto E
	}
	i = n << 1
	if d == 0 {
		goto F
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bZ&64 != 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0 != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	B = Fn4611(m, d, i&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b2 & -513
	j = B
	D = i
c:
	S = l2 + ai - ag
	if 0 < S {
		goto G
	}
	ao = x
H:
	ap = j + ao + 16
	if L != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	k = ap
	aq = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aN) <= uint32(T) {
		goto J
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(U != 92)&base.B2i32(U != 36) == 0 {
		goto K
	}
	bb = T
	bc = U
L:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb + at
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bc)
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd-at))))
	k = k + at
	aq = ce
	goto n
u:
	bA = *(*int32)(unsafe.Add(a, _consts[223]))
	o = bA
	goto j
a:
	m.StepsLeft = b
	return 0
b:
	cG = *(*int32)(unsafe.Add(a, _consts[223]))
	if o == cG {
		aB = f
		goto k
	}
	m.StepsLeft = b - 1
	Fn4696(m, o)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aB = f
	goto k
o:
	m.StepsLeft = b - 1
	Fn4610(m, bw)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	f = bv
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558745, c)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if G != -36 {
		goto M
	}
	ad = 5
e:
	*(*int32)(unsafe.Add(a, _consts[220])) = ad
	H = 0
	if t == H {
		f = H
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cC&64 != 0 {
		f = H
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = cD - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu == 0 {
		bv = H
		bw = t
		goto o
	}
	f = H
	goto b
f:
	bn = 0
	if base.B2i32(l1 == bn)|e == bn {
		goto N
	}
	aA = l3 - ay
	h = aA + ab
	if e != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	ac = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 94489280513
	s = ac
g:
	bs = s + 16
	if aA != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bs))) = uint8(cB)
	f = s
	goto b
w:
	if q == -1 {
		ay = v
		e = w
		az = ae
		ab = K
		goto f
	}
	if J != 0 {
		t = w
		G = q
		goto p
	}
	ay = v
	e = w
	az = ae
	ab = K
	goto f
x:
	aH = 0
	m.StepsLeft = b - 1
	Fn5906(m, aH, 8, 8421172, aH)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aI = aD
	goto y
q:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	cp = Fn4699(m, cn, l2, l3, bm, 1073741824, o, co)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	J = Z
	v = g
	w = j
	q = cp
	K = aw
	aF = D
	goto v
R:
	if Z != 0 {
		goto S
	}
	bj = 0
T:
	if bj != 0 {
		t = j
		G = aa
		goto p
	}
	if uint32(l3) <= uint32(g) {
		ay = g
		e = j
		az = bg
		ab = aw
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if cl&8 != 0 {
		goto U
	}
	bl = 1
V:
	bm = g + bl
	goto q
A:
	*(*int32)(unsafe.Add(a, _consts[220])) = 1
	y = 0
	if d == y {
		f = y
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bL&64 != 0 {
		f = y
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = bM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		f = y
		goto b
	}
	bv = y
	bw = d
	goto o
B:
	bN = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bN + 1
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = bO
	goto C
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(aO != 92)&base.B2i32(aO != 36) == 0 {
		goto W
	}
	ak = l
	aW = L
X:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak + aX
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = n + aX
	am = bU
	an = aW
r:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = bX
	n = al
	z = am
	L = an
	goto l
Y:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if af <= aZ {
		al = n
		am = z
		an = aY
		goto r
	}
	a0 = p + aZ<<3
	bV = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(a0)))
	al = bV + n - bW
	am = z
	an = aY
	goto r
W:
	if z&255 == 92 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aQ = c + 24
	aR = c + 28
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if aS == N {
		Q = N
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aT = base.B2i32(aS != 123) | base.B2i32(bQ != 36)
	if aT != 0 {
		goto aa
	}
	A = O + 1
ab:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	aj = (bR - 48) & 255
	if 9 < uint32(aj) {
		Q = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = aj
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if 9 < uint32((aU-48)&255) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = aj*10 + aU - 48
	P = A + 3
ad:
	if aT != 0 {
		goto ae
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bS != 125 {
		Q = N
		goto h
	}
	aV = P + 1
af:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aV
	Q = 1
h:
	if Q != 0 {
		goto Y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = bT
	aW = 0
	goto X
Z:
	aP = 0
	l = l + 1
	z = aP
	L = aP
	goto l
aa:
	A = O
	goto ab
ac:
	P = A + 2
	goto ad
ae:
	aV = P
	goto af
F:
	m.StepsLeft = b - 1
	R = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	j = R
	D = i
	goto c
m:
	m.StepsLeft = b - 1
	C = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = b4 + 1
	if a1 != 0 {
		goto ag
	}
ah:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b5&64 == 0 {
		goto ai
	}
aj:
	j = C
	D = i
	goto c
ag:
	a2 = 16
	base.MemoryCopy(m, C+a2, d+a2, a1)
	goto ah
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 - 1
	goto aj
G:
	if S != 0 {
		goto ak
	}
al:
	ao = S + x
	goto H
ak:
	base.MemoryCopy(m, j+x+16, ag, S)
	goto al
s:
	Z = aJ - 1
	aw = bf + ao
	g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if g != ch {
		goto am
	}
	bg = l2 + g
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	aa = Fn4699(m, ci, l2, l3, g, -1073741816, o, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bh = 0
	if Z != 0 {
		goto an
	}
	bi = bh
ao:
	if bi != 0 {
		aJ = Z
		aK = g
		d = j
		af = aa
		ag = bg
		x = aw
		ah = D
		goto z
	}
	goto R
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	a3 = b7 + 1
	if a3 != 0 {
		goto ap
	}
aq:
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bf = b8
	goto s
ap:
	base.MemoryCopy(m, ap, I, a3)
	goto aq
J:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cg)
	bf = k - ap
	goto s
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(be+4)))
	av = cf - au
	if av != 0 {
		goto as
	}
at:
	k = k + av
	aq = ar
	goto n
au:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if af <= bd {
		goto d
	}
	be = p + bd<<3
	au = *(*int32)(unsafe.Add(a, uint32(be)))
	if au == -1 {
		goto d
	}
	goto ar
K:
	if ar == 92 {
		goto av
	}
	a4 = c + 24
	a5 = c + 28
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if a6 == V {
		Y = V
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a7 = base.B2i32(a6 != 123) | base.B2i32(b9 != 36)
	if a7 != 0 {
		goto aw
	}
	E = W + 1
ax:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	as = (ca - 48) & 255
	if 9 < uint32(as) {
		Y = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = as
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if 9 < uint32((a8-48)&255) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = as*10 + a8 - 48
	X = E + 3
az:
	if a7 != 0 {
		goto aA
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cb != 125 {
		Y = V
		goto i
	}
	a9 = X + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a9
	Y = 1
i:
	if Y != 0 {
		goto au
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = ba
	bc = cc
	goto L
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T + 1
	*(*uint8)(unsafe.Add(a, uint32(k-1))) = uint8(U)
	ar = 0
	goto d
aw:
	E = W
	goto ax
ay:
	X = E + 2
	goto az
aA:
	a9 = X
	goto aB
as:
	base.MemoryCopy(m, k, l2+au, av)
	goto at
am:
	bm = g
	goto q
an:
	bi = base.B2i32(bh <= aa)
	goto ao
S:
	bj = base.B2i32(aa != -1)
	goto T
U:
	ax = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = ax + 1
	cm = int32(*(*int8)(unsafe.Add(a, uint32(ax+(g+(l2+1))))))
	if cm < -64 {
		ax = bk
		goto aC
	}
	bl = bk
	goto V
N:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cr&64 != 0 {
		f = l1
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs + 1
	f = l1
	goto b
O:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ct&64 != 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if cu != 1 {
		goto t
	}
	m.StepsLeft = b - 1
	F = Fn4611(m, e, h&-8+24)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	cw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cw & -513
	s = F
	goto g
t:
	m.StepsLeft = b - 1
	r = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(h) < uint32(bo) {
		goto aD
	}
	bp = bo
aE:
	bq = bp + 1
	if bq != 0 {
		goto aF
	}
aG:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cy&64 != 0 {
		s = r
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cz - 1
	s = r
	goto g
aD:
	bp = h
	goto aE
aF:
	br = 16
	base.MemoryCopy(m, r+br, e+br, bq)
	goto aG
P:
	base.MemoryCopy(m, bs+ab, az, aA)
	goto Q
aH:
	if uint32(G+23) < 21 {
		goto aI
	}
	bt = 1
aJ:
	ad = bt
	goto e
M:
	if G == -47 {
		ad = 2
		goto e
	}
	if G != -53 {
		goto aH
	}
	ad = 3
	goto e
aI:
	bt = 4
	goto aJ
}
func Fn4749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, c, aU, ab, ac, aV, ad, ae, af, P, aW, aX, aY, aZ, ag int32
	var a0, j, a1, o, a2, n, a3, a4, a5, a6, E, v, p, w, F, ah int32
	var Q, ai, aj, a7, ak, G, d, H, al, x, R, S, a8, a9, ba, am int32
	var an, ao, ap, bb, bc, aq, ar, bd, be, bf, as, bg, bh, at, bi, bj int32
	var f, bk, au, av, I, h, J, bl, bm, bn, y, bo, bp, z, bq, br int32
	var aw, ax, bs, bt, i, A, K, T, ay, az, bu, bv, bw, aA, bx, U int32
	var g, by, aB, aC, bz, bA, bB, L, bC, aD, aE, aF, bD, V, aG, bE int32
	var aH, bF, aI, aJ, bG, bH, bI, bJ, aK, bK, bL, e, W, N, X, bM int32
	var bN, bO, Y, k, bP, bQ, B, bR, bS, q, bT, aL, aM, aN, aO, bU int32
	var bV, C, aP, bW, Z, r, aQ, O, s, D, bX, bY, aR, bZ, l, b0 int32
	var b1, aa, aS int32
	var aT int64
	_ = bd
	t = 0
	u = m.G0
	c = u + -64
	m.G0 = c
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab == t {
		ad = t
		goto g
	}
	m.StepsLeft = b - 1
	ac = Fn4707(m, ab, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ac != 0 {
		ad = ac
		goto g
	}
	aS = 0
o:
	m.G0 = c - -64
	m.StepsLeft = b
	return aS
g:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[220])) = ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[221])))
	P = aU + 1
	if af|base.B2i32(32 < uint32(P)) == ae {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, _consts[222]))
	m.StepsLeft = b - 1
	ag = Fn4695(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ag != 0 {
		j = ag
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = 1
	aa = 0
i:
	*(*uint8)(unsafe.Add(a, _consts[221])) = uint8(af)
	aS = aa
	goto o
a:
	m.StepsLeft = b
	return 0
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = j + 56
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = l1 + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	a5 = Fn4699(m, a2, n, a3, 0, (a1^-1)<<11&1073741824, j, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	E = l4
	v = 0
	p = a5
	w = t
	F = t
	ah = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = w + n
	ai = 0
	if base.B2i32(E == ai)|base.B2i32(p < ai) != 0 {
		goto r
	}
	if p == 0 {
		goto s
	}
	ak = p
t:
	G = 1 - E
	d = v
	H = ak
	al = w
	x = F
	R = ah
	S = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(a8) < uint32(a9) {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ba + 1
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	ap = Fn4431(m, H+base.B2i32(ao != an))
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	m.StepsLeft = b - 1
	Fn4709(m, ap, n, o, ad, P, H, ao, l6)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = 1
	aq = u + -16
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aq
	ar = u + -32
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ar
	m.StepsLeft = b - 1
	bd = Fn4109(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, ar)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if as != 6 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f = bj
x:
	if f == 0 {
		Z = d
		r = H
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = bk + 24
	av = x - al + am
	aT = base.I64_extend_i32_u(au) + base.I64_extend_i32_u(av)
	if 4294967296 <= uint64(aT) {
		goto y
	}
	I = base.I32_wrap_i64(aT) - 24
	if uint32(I) < uint32(R) {
		i = d
		A = R
		goto d
	}
	if 2147483636 <= uint32(I) {
		goto z
	}
	h = I << 1
	if d == 0 {
		goto A
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	y = Fn4611(m, d, h&-8+24)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	bp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bp & -513
	i = y
	A = h
d:
	K = n + am - S
	if 0 < K {
		goto B
	}
	T = x
C:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay != 0 {
		goto D
	}
E:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bv&64 != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = bw - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	U = bu + T
	g = *(*int32)(unsafe.Add(a, uint32(o)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if g != by {
		goto F
	}
	aB = G + 1
	aC = g + n
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	L = Fn4699(m, bz, n, bA, g, -1073741816, j, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aD = 0
	if G != 0 {
		goto G
	}
	aE = aD
H:
	if aE != 0 {
		G = aB
		d = i
		H = L
		al = g
		x = U
		R = A
		S = aC
		goto u
	}
	if base.B2i32(L != -1)&base.B2i32(aB != 1) != 0 {
		Z = i
		r = L
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aF) <= uint32(g) {
		e = i
		W = g
		N = U
		X = aC
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bD&8 != 0 {
		goto I
	}
	aH = 1
J:
	aI = aF
	aJ = aH + g
K:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	bI = Fn4699(m, bG, n, aI, aJ, 1073741824, j, bH)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	E = 0 - G
	v = i
	p = bI
	w = g
	F = U
	ah = A
	goto q
p:
	aW = 1
	*(*uint8)(unsafe.Add(a, _consts[221])) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, _consts[223]))
	j = aX
	goto h
b:
	b0 = *(*int32)(unsafe.Add(a, _consts[223]))
	if j == b0 {
		aa = l
		goto i
	}
	m.StepsLeft = b - 1
	Fn4696(m, j)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aa = l
	goto i
l:
	D = 0
	if s == D {
		l = D
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bX&64 != 0 {
		l = D
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = bY - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		l = D
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, s)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	l = D
	goto b
c:
	if r != -36 {
		goto L
	}
	O = 5
f:
	*(*int32)(unsafe.Add(a, _consts[220])) = O
	s = Z
	goto l
e:
	if e == 0 {
		goto M
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = bO - W
	k = Y + N
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bP&64 != 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	B = Fn4611(m, e, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	bS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bS & -513
	C = B
n:
	aP = C + 16
	if Y != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aP))) = uint8(bW)
	l = C
	goto b
r:
	if p == -1 {
		e = v
		W = w
		N = F
		X = Q
		goto e
	}
	if E != 0 {
		Z = v
		r = p
		goto c
	}
	e = v
	W = w
	N = F
	X = Q
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558745, u+-48)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	m.StepsLeft = b - 1
	Fn4547(m, aK, 8558745, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = 0
	m.StepsLeft = b - 1
	Fn5906(m, aj, 8, 8421172, aj)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = P
	goto t
F:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = bF
	aJ = g
	goto K
v:
	*(*int32)(unsafe.Add(a, _consts[220])) = 1
	s = d
	goto l
w:
	if as != 0 {
		goto P
	}
	at = an
Q:
	m.StepsLeft = b - 1
	Fn4337(m, u+-16)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = at
	goto x
P:
	m.StepsLeft = b - 1
	bg = Fn4358(m, aq)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	at = bg
	goto Q
A:
	m.StepsLeft = b - 1
	J = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	i = J
	A = h
	goto d
j:
	m.StepsLeft = b - 1
	z = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = br + 1
	if aw != 0 {
		goto R
	}
S:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bs&64 == 0 {
		goto T
	}
U:
	i = z
	A = h
	goto d
R:
	ax = 16
	base.MemoryCopy(m, z+ax, d+ax, aw)
	goto S
T:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt - 1
	goto U
B:
	if K != 0 {
		goto V
	}
W:
	T = K + x
	goto C
V:
	base.MemoryCopy(m, i+x+16, S, K)
	goto W
D:
	az = 16
	base.MemoryCopy(m, i+T+az, f+az, ay)
	goto E
G:
	aE = base.B2i32(aD <= L)
	goto H
I:
	V = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = V + 1
	bE = int32(*(*int8)(unsafe.Add(a, uint32(V+(g+(l1+17))))))
	if bE < -64 {
		V = aG
		goto X
	}
	aH = aG
	goto J
M:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bM&64 != 0 {
		l = l1
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN + 1
	l = l1
	goto b
m:
	m.StepsLeft = b - 1
	q = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(k) < uint32(aL) {
		goto Y
	}
	aM = aL
Z:
	aN = aM + 1
	if aN != 0 {
		goto aa
	}
ab:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bU&64 != 0 {
		C = q
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bV - 1
	C = q
	goto n
Y:
	aM = k
	goto Z
aa:
	aO = 16
	base.MemoryCopy(m, q+aO, e+aO, aN)
	goto ab
N:
	base.MemoryCopy(m, aP+N, X, Y)
	goto O
ac:
	if uint32(r+23) < 21 {
		goto ad
	}
	aQ = 1
ae:
	O = aQ
	goto f
L:
	if r == -47 {
		O = 2
		goto f
	}
	if r != -53 {
		goto ac
	}
	O = 3
	goto f
ad:
	aQ = 4
	goto ae
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bP, b, U, V, W, X, bQ, bR, Y, bS, bT, bU, z, bV, bW, Z int32
	var aa, ab, g, A, B, ac, h, C, D, ad, ae, i, E, af, F, ag int32
	var j, ah, G, k, ai, l, r, aj, H, ak, f, s, I, al, n, am int32
	var J, an, ao, o, ap, K, L int32
	var aq, bX, bY, bZ, t, ar, p, as, at, N, au, av, aw, ax, ay, b0 int64
	var b1, b2, az, u, d, aA, aB, aC, aD, aE, aF, aG, v, aH, q, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, b3, aV, aW, b4 int64
	var b5, e, b6, b7, w, aX, x, aY, aZ, y, a0, a1, a2, a3, a4, b8 int64
	var a5, O, a6, a7, a8, a9, ba, bb, bc, bd, be, b9, ca, cb, cc, bf int64
	var bg, bh, bi, bj, bk, P, bl, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, bm, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var bn, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, bo, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bp, Q, R, bq int64
	var br, bs, bt, bu, bv, bw, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, bx, dc, dd, by, bz, bA, bB, bC, bD, bE, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, bF, dp, dq, dr, ds, bG, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, bH, S, T, bI, bJ, bK, bL, bM, bN, bO int64
	bP = m.G0
	b = bP - 192
	m.G0 = b
	if uint32(l2) <= 16 {
		if 9 <= uint32(l2) {
			U = b + 16
			aq = *(*int64)(unsafe.Add(a, uint32(l1+l2-8)))
			bX = *(*int64)(unsafe.Add(a, uint32(l1)))
			bY = *(*int64)(unsafe.Add(a, uint32(l4)+40))
			bZ = *(*int64)(unsafe.Add(a, uint32(l4)+32))
			t = aq ^ (bX ^ (bY ^ bZ - l3))
			ar = 0
			p = 32
			as = 2654435761
			at = int64(uint64(t) >> (uint(p) % 64))
			N = 4294967295
			au = 2246822535
			av = t & N
			aw = au * av
			ax = int64(uint64(aw)>>(uint(p)%64)) + au*at
			ay = av*as + ax&N
			*(*int64)(unsafe.Add(a, uint32(U)+8)) = t*ar + ar + as*at + int64(uint64(ax)>>(uint(p)%64)) + int64(uint64(ay)>>(uint(p)%64))
			*(*int64)(unsafe.Add(a, uint32(U))) = aw&N | ay<<(uint(p)%64)
			b0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
			b1 = *(*int64)(unsafe.Add(a, uint32(l4)+56))
			b2 = *(*int64)(unsafe.Add(a, uint32(l4)+48))
			az = aq ^ (b1 ^ b2 + l3)
			u = 4294967295
			d = b0 + (az&u*2246822519 + az&-4294967296)
			aA = 56
			aB = 65280
			aC = 40
			aD = 16711680
			aE = 24
			aF = 4278190080
			aG = 8
			v = t*-7046029288634856825 + base.I64_extend_i32_u(l2-1)<<54 ^ (d<<(uint(aA)%64) | d&aB<<(uint(aC)%64) | (d&aD<<(uint(aE)%64) | d&aF<<(uint(aG)%64)) | (int64(uint64(d)>>(uint(aG)%64))&aF | int64(uint64(d)>>(uint(aE)%64))&aD | (int64(uint64(d)>>(uint(aC)%64))&aB | int64(uint64(d)>>(uint(aA)%64)))))
			aH = 0
			q = 32
			aI = 3266489917
			aJ = int64(uint64(v) >> (uint(q) % 64))
			aK = 668265295
			aL = v & u
			aM = aK * aL
			aN = int64(uint64(aM)>>(uint(q)%64)) + aK*aJ
			aO = aL*aI + aN&u
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = v*aH + aH + aI*aJ + int64(uint64(aN)>>(uint(q)%64)) + int64(uint64(aO)>>(uint(q)%64))
			*(*int64)(unsafe.Add(a, uint32(b))) = aM&u | aO<<(uint(q)%64)
			aP = -4417276706812531889
			aQ = v * aP
			aR = 37
			aS = 1609587791953885689
			aT = (int64(uint64(aQ)>>(uint(aR)%64)) ^ aQ) * aS
			aU = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(aT)>>(uint(aU)%64)) ^ aT
			b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
			aV = b3 + d*aP
			aW = (int64(uint64(aV)>>(uint(aR)%64)) ^ aV) * aS
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(aW)>>(uint(aU)%64)) ^ aW
		} else {
			if 4 <= uint32(l2) {
				V = b + 32
				b4 = *(*int64)(unsafe.Add(a, uint32(l4)+24))
				b5 = *(*int64)(unsafe.Add(a, uint32(l4)+16))
				W = base.I32_wrap_i64(l3)
				X = 16711935
				e = 32
				b6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
				b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1+l2-4))))
				w = b4 ^ b5 + (base.I64_extend_i32_u(base.I32_rotr(W&X, int32(8))|base.I32_rotr(W, int32(24))&X)<<(uint(e)%64) ^ l3) ^ (b6 | b7<<(uint(e)%64))
				aX = 0
				x = base.I64_extend_i32_u(l2<<2) - 7046029288634856825
				aY = int64(uint64(x) >> (uint(e) % 64))
				aZ = int64(uint64(w) >> (uint(e) % 64))
				y = 4294967295
				a0 = x & y
				a1 = w & y
				a2 = a0 * a1
				a3 = int64(uint64(a2)>>(uint(e)%64)) + a0*aZ
				a4 = a1*aY + a3&y
				*(*int64)(unsafe.Add(a, uint32(V)+8)) = w*aX + aX*x + aY*aZ + int64(uint64(a3)>>(uint(e)%64)) + int64(uint64(a4)>>(uint(e)%64))
				*(*int64)(unsafe.Add(a, uint32(V))) = a2&y | a4<<(uint(e)%64)
				b8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
				a5 = w * x
				O = b8 + a5<<1
				a6 = (int64(uint64(O)>>37) ^ O) * 1609587791953885689
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(a6)>>32) ^ a6
				a7 = int64(uint64(O)>>3) ^ a5
				a8 = (int64(uint64(a7)>>35) ^ a7) * -6939452855193903323
				*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(a8)>>28) ^ a8
			} else {
				if l2 != 0 {
					bQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
					bR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
					Y = 1
					bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-Y))))
					bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l2)>>(uint(Y)%32))))))
					bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
					z = bS | (bT<<24 | bU<<16) | l2<<8
					bV = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					bW = *(*int32)(unsafe.Add(a, uint32(l4)))
					a9 = base.I64_extend_i32_u(z) ^ (l3 + base.I64_extend_i32_u(bV^bW))
					ba = (int64(uint64(a9)>>33) ^ a9) * -4417276706812531889
					bb = (int64(uint64(ba)>>29) ^ ba) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bb)>>32) ^ bb
					Z = 16711935
					bc = base.I64_extend_i32_u(base.I32_rotl(base.I32_rotr(z, int32(24))&Z|base.I32_rotr(z&Z, int32(8)), int32(13))) ^ (base.I64_extend_i32_u(bQ^bR) - l3)
					bd = (int64(uint64(bc)>>33) ^ bc) * -4417276706812531889
					be = (int64(uint64(bd)>>29) ^ bd) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(be)>>32) ^ be
				} else {
					b9 = *(*int64)(unsafe.Add(a, uint32(l4)+88))
					ca = *(*int64)(unsafe.Add(a, uint32(l4)+80))
					cb = *(*int64)(unsafe.Add(a, uint32(l4)+64))
					cc = *(*int64)(unsafe.Add(a, uint32(l4)+72))
					bf = cb ^ cc ^ l3
					bg = (int64(uint64(bf)>>33) ^ bf) * -4417276706812531889
					bh = (int64(uint64(bg)>>29) ^ bg) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bh)>>32) ^ bh
					bi = ca ^ b9 ^ l3
					bj = (int64(uint64(bi)>>33) ^ bi) * -4417276706812531889
					bk = (int64(uint64(bj)>>29) ^ bj) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(bk)>>32) ^ bk
				}
			}
		}
	} else {
		P = base.I64_extend_i32_u(l2)
		bl = P * -7046029288634856825
		if uint32(l2) <= 128 {
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
			if 33 <= uint32(l2) {
				if 65 <= uint32(l2) {
					if 97 <= uint32(l2) {
						cd = *(*int64)(unsafe.Add(a, uint32(b)+176))
						*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
						ce = *(*int64)(unsafe.Add(a, uint32(b)+184))
						*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
						aa = b + 160
						ab = 96
						g = b + ab
						A = l1 + 48
						B = l1 + l2 + -64
						cf = *(*int64)(unsafe.Add(a, uint32(B)+8))
						cg = *(*int64)(unsafe.Add(a, uint32(B)))
						ch = *(*int64)(unsafe.Add(a, uint32(g)))
						m.StepsLeft = c - 1
						ci = Fn4916(m, A, l4+ab, l3)
						a = m.M
						c = m.StepsLeft
						*(*int64)(unsafe.Add(a, uint32(g))) = cf + cg ^ (ch + ci)
						m.StepsLeft = c - 1
						cj = Fn4916(m, B, l4+112, l3)
						a = m.M
						c = m.StepsLeft
						ck = *(*int64)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(aa))) = ck
						cl = *(*int64)(unsafe.Add(a, uint32(A)+8))
						cm = *(*int64)(unsafe.Add(a, uint32(A)))
						cn = *(*int64)(unsafe.Add(a, uint32(g)+8))
						bm = cl + cm ^ (cj + cn)
						*(*int64)(unsafe.Add(a, uint32(g)+8)) = bm
						*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bm
						co = *(*int64)(unsafe.Add(a, uint32(b)+168))
						*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
						cp = *(*int64)(unsafe.Add(a, uint32(b)+160))
						*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
					} else {
					}
					cq = *(*int64)(unsafe.Add(a, uint32(b)+176))
					*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
					cr = *(*int64)(unsafe.Add(a, uint32(b)+184))
					*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
					ac = b + 160
					h = b + 80
					C = l1 + 32
					D = l1 + l2 - 48
					ad = l4 - -64
					cs = *(*int64)(unsafe.Add(a, uint32(D)+8))
					ct = *(*int64)(unsafe.Add(a, uint32(D)))
					cu = *(*int64)(unsafe.Add(a, uint32(h)))
					m.StepsLeft = c - 1
					cv = Fn4916(m, C, ad, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(h))) = cs + ct ^ (cu + cv)
					m.StepsLeft = c - 1
					cw = Fn4916(m, D, ad+16, l3)
					a = m.M
					c = m.StepsLeft
					cx = *(*int64)(unsafe.Add(a, uint32(h)))
					*(*int64)(unsafe.Add(a, uint32(ac))) = cx
					cy = *(*int64)(unsafe.Add(a, uint32(C)+8))
					cz = *(*int64)(unsafe.Add(a, uint32(C)))
					cA = *(*int64)(unsafe.Add(a, uint32(h)+8))
					bn = cy + cz ^ (cw + cA)
					*(*int64)(unsafe.Add(a, uint32(h)+8)) = bn
					*(*int64)(unsafe.Add(a, uint32(ac)+8)) = bn
					cB = *(*int64)(unsafe.Add(a, uint32(b)+168))
					*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
					cC = *(*int64)(unsafe.Add(a, uint32(b)+160))
					*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
				} else {
				}
				cD = *(*int64)(unsafe.Add(a, uint32(b)+176))
				*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
				cE = *(*int64)(unsafe.Add(a, uint32(b)+184))
				*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
				ae = b + 160
				i = b - -64
				E = l1 + 16
				af = 32
				F = l1 + l2 - af
				cF = *(*int64)(unsafe.Add(a, uint32(F)+8))
				cG = *(*int64)(unsafe.Add(a, uint32(F)))
				cH = *(*int64)(unsafe.Add(a, uint32(i)))
				m.StepsLeft = c - 1
				cI = Fn4916(m, E, l4+af, l3)
				a = m.M
				c = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(i))) = cF + cG ^ (cH + cI)
				m.StepsLeft = c - 1
				cJ = Fn4916(m, F, l4+48, l3)
				a = m.M
				c = m.StepsLeft
				cK = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(ae))) = cK
				cL = *(*int64)(unsafe.Add(a, uint32(E)+8))
				cM = *(*int64)(unsafe.Add(a, uint32(E)))
				cN = *(*int64)(unsafe.Add(a, uint32(i)+8))
				bo = cL + cM ^ (cJ + cN)
				*(*int64)(unsafe.Add(a, uint32(i)+8)) = bo
				*(*int64)(unsafe.Add(a, uint32(ae)+8)) = bo
				cO = *(*int64)(unsafe.Add(a, uint32(b)+168))
				*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
				cP = *(*int64)(unsafe.Add(a, uint32(b)+160))
				*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
			} else {
			}
			cQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
			cR = *(*int64)(unsafe.Add(a, uint32(b)+184))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
			ag = b + 160
			j = b + 48
			ah = 16
			G = l1 + l2 - ah
			cS = *(*int64)(unsafe.Add(a, uint32(G)+8))
			cT = *(*int64)(unsafe.Add(a, uint32(G)))
			cU = *(*int64)(unsafe.Add(a, uint32(j)))
			m.StepsLeft = c - 1
			cV = Fn4916(m, l1, l4, l3)
			a = m.M
			c = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(j))) = cS + cT ^ (cU + cV)
			m.StepsLeft = c - 1
			cW = Fn4916(m, G, l4+ah, l3)
			a = m.M
			c = m.StepsLeft
			cX = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(ag))) = cX
			cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
			c0 = *(*int64)(unsafe.Add(a, uint32(j)+8))
			bp = cY + cZ ^ (cW + c0)
			*(*int64)(unsafe.Add(a, uint32(j)+8)) = bp
			*(*int64)(unsafe.Add(a, uint32(ag)+8)) = bp
			Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
			R = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
			bq = Q + R
			br = 37
			bs = 1609587791953885689
			bt = (int64(uint64(bq)>>(uint(br)%64)) ^ bq) * bs
			bu = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bt)>>(uint(bu)%64)) ^ bt
			bv = R*-7046029288634856825 + (P-l3)*-4417276706812531889 + Q*-8796714831421723037
			bw = (int64(uint64(bv)>>(uint(br)%64)) ^ bv) * bs
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bw)>>(uint(bu)%64)) ^ bw)
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
			k = 0
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if k != 128 {
					c1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
					*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
					c2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
					*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
					ai = b + 160
					l = b + 144
					r = l1 + k
					aj = 16
					H = r + aj
					ak = l4 + k
					c3 = *(*int64)(unsafe.Add(a, uint32(H)+8))
					c4 = *(*int64)(unsafe.Add(a, uint32(H)))
					c5 = *(*int64)(unsafe.Add(a, uint32(l)))
					m.StepsLeft = c - 1
					c6 = Fn4916(m, r, ak, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(l))) = c3 + c4 ^ (c5 + c6)
					m.StepsLeft = c - 1
					c7 = Fn4916(m, H, ak+aj, l3)
					a = m.M
					c = m.StepsLeft
					c8 = *(*int64)(unsafe.Add(a, uint32(l)))
					*(*int64)(unsafe.Add(a, uint32(ai))) = c8
					c9 = *(*int64)(unsafe.Add(a, uint32(r)+8))
					da = *(*int64)(unsafe.Add(a, uint32(r)))
					db = *(*int64)(unsafe.Add(a, uint32(l)+8))
					bx = c9 + da ^ (c7 + db)
					*(*int64)(unsafe.Add(a, uint32(l)+8)) = bx
					*(*int64)(unsafe.Add(a, uint32(ai)+8)) = bx
					dc = *(*int64)(unsafe.Add(a, uint32(b)+168))
					*(*int64)(unsafe.Add(a, uint32(b)+184)) = dc
					dd = *(*int64)(unsafe.Add(a, uint32(b)+160))
					*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
					k = k + 32
					continue
				}
				break
				break
			}
			by = *(*int64)(unsafe.Add(a, uint32(b)+176))
			bz = 37
			bA = 1609587791953885689
			bB = (int64(uint64(by)>>(uint(bz)%64)) ^ by) * bA
			bC = 32
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = int64(uint64(bB)>>(uint(bC)%64)) ^ bB
			bD = *(*int64)(unsafe.Add(a, uint32(b)+184))
			bE = (int64(uint64(bD)>>(uint(bz)%64)) ^ bD) * bA
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(bE)>>(uint(bC)%64)) ^ bE
			f = l1 + 128
			s = l4 + 3
			I = int32(uint32(l2)>>5) - 4
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if I != 0 {
					de = *(*int64)(unsafe.Add(a, uint32(b)+176))
					*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
					df = *(*int64)(unsafe.Add(a, uint32(b)+184))
					*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
					al = b + 160
					n = b + 128
					am = 16
					J = f + am
					dg = *(*int64)(unsafe.Add(a, uint32(J)+8))
					dh = *(*int64)(unsafe.Add(a, uint32(J)))
					di = *(*int64)(unsafe.Add(a, uint32(n)))
					m.StepsLeft = c - 1
					dj = Fn4916(m, f, s, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(n))) = dg + dh ^ (di + dj)
					m.StepsLeft = c - 1
					dk = Fn4916(m, J, s+am, l3)
					a = m.M
					c = m.StepsLeft
					dl = *(*int64)(unsafe.Add(a, uint32(n)))
					*(*int64)(unsafe.Add(a, uint32(al))) = dl
					dm = *(*int64)(unsafe.Add(a, uint32(f)+8))
					dn = *(*int64)(unsafe.Add(a, uint32(f)))
					do = *(*int64)(unsafe.Add(a, uint32(n)+8))
					bF = dm + dn ^ (dk + do)
					*(*int64)(unsafe.Add(a, uint32(n)+8)) = bF
					*(*int64)(unsafe.Add(a, uint32(al)+8)) = bF
					dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
					*(*int64)(unsafe.Add(a, uint32(b)+184)) = dp
					dq = *(*int64)(unsafe.Add(a, uint32(b)+160))
					*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
					an = 32
					f = f + an
					s = s + an
					I = I - 1
					continue
				}
				break
				break
			}
			dr = *(*int64)(unsafe.Add(a, uint32(b)+176))
			*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
			ds = *(*int64)(unsafe.Add(a, uint32(b)+184))
			*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
			ao = b + 160
			o = b + 112
			ap = l1 + l2
			K = ap - 16
			L = ap - 32
			bG = 0 - l3
			dt = *(*int64)(unsafe.Add(a, uint32(L)+8))
			du = *(*int64)(unsafe.Add(a, uint32(L)))
			dv = *(*int64)(unsafe.Add(a, uint32(o)))
			m.StepsLeft = c - 1
			dw = Fn4916(m, K, l4+103, bG)
			a = m.M
			c = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(o))) = dt + du ^ (dv + dw)
			m.StepsLeft = c - 1
			dx = Fn4916(m, L, l4+119, bG)
			a = m.M
			c = m.StepsLeft
			dy = *(*int64)(unsafe.Add(a, uint32(o)))
			*(*int64)(unsafe.Add(a, uint32(ao))) = dy
			dz = *(*int64)(unsafe.Add(a, uint32(K)+8))
			dA = *(*int64)(unsafe.Add(a, uint32(K)))
			dB = *(*int64)(unsafe.Add(a, uint32(o)+8))
			bH = dz + dA ^ (dx + dB)
			*(*int64)(unsafe.Add(a, uint32(o)+8)) = bH
			*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bH
			S = *(*int64)(unsafe.Add(a, uint32(b)+168))
			*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
			T = *(*int64)(unsafe.Add(a, uint32(b)+160))
			*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
			bI = S + T
			bJ = 37
			bK = 1609587791953885689
			bL = (int64(uint64(bI)>>(uint(bJ)%64)) ^ bI) * bK
			bM = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bL)>>(uint(bM)%64)) ^ bL
			bN = T*-7046029288634856825 + (P-l3)*-4417276706812531889 + S*-8796714831421723037
			bO = (int64(uint64(bN)>>(uint(bJ)%64)) ^ bN) * bK
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bO)>>(uint(bM)%64)) ^ bO)
		}
	}
	m.G0 = b + 192
	m.StepsLeft = c
	return
}
func Fn4938(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, t, h, z, A, o, n, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, N, aw, ax, ay, O, d, B, C, p, P, i, az int32
	var aA, aB, aC, aD, aE, w, aF, Q, aG, R, aH, S, aI, T, U, aJ int32
	var aK, aL, V, e, D, E, q, j, aM, aN, aO, aP, W, aQ, aR, aS int32
	var F, aT, X, aU, aV, aW, aX, aY, Y, aZ, a0, f, G, H, r, k int32
	var a1, a2, a3, a4, a5, a6, u, a7, Z, a8, x, a9, I, ba, aa, ab int32
	var bb, y, ac, bc, ad, g, J, K, s, l, bd, be, bf, bg, bh, bi int32
	var ae, bj, bk, bl, af, bm, ag, bn, ah, bo, bp, bq, L, v, ai, br int32
	var bs, bt int32
	aj = m.G0
	c = aj - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6231(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	t = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if t == 32 {
			break
		}
		bt = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		*(*int32)(unsafe.Add(a, uint32(c+128+t))) = bt
		t = t + 4
		continue
		break
	}
	h = -64
	z = c
	A = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			o = c + 128
			n = 2
			ak = *(*int32)(unsafe.Add(a, uint32(z)))
			al = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[225]))))
			am = *(*int32)(unsafe.Add(a, uint32(al<<(uint(n)%32)+o)))
			an = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[226]))))
			ao = *(*int32)(unsafe.Add(a, uint32(an<<(uint(n)%32)+o)))
			ap = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[227]))))
			aq = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(n)%32)+o)))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[228]))))
			as = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(n)%32)+o)))
			at = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[229]))))
			au = *(*int32)(unsafe.Add(a, uint32(at<<(uint(n)%32)+o)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[230]))))
			N = *(*int32)(unsafe.Add(a, uint32(av<<(uint(n)%32)+o)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[231]))))
			ax = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(n)%32)+o)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[232]))))
			O = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(n)%32)+o)))
			*(*int32)(unsafe.Add(a, uint32(o+(A^-1)&7<<(uint(n)%32)))) = ak + base.I32_rotl(am, int32(21)) + base.I32_rotl(ao&aq^(as&au^N&ax)^N&O^O, int32(25))
			h = h + n
			z = z + 4
			A = A + 1
			continue
		}
		break
		break
	}
	d = -64
	B = 0
	C = 10374064
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			p = c + 128
			P = -1
			i = 2
			az = *(*int32)(unsafe.Add(a, uint32(C)))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[233]))))
			aB = *(*int32)(unsafe.Add(a, uint32(c+aA<<(uint(i)%32))))
			aC = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[225]))))
			aD = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(i)%32)+p)))
			aE = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[226]))))
			w = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32)+p)))
			aF = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[228]))))
			Q = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(i)%32)+p)))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[227]))))
			R = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32)+p)))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[231]))))
			S = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(i)%32)+p)))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[230]))))
			T = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(i)%32)+p)))
			U = S & T
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[232]))))
			aK = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(i)%32)+p)))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[229]))))
			V = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(i)%32)+p)))
			*(*int32)(unsafe.Add(a, uint32(p+(B^P)&7<<(uint(i)%32)))) = az + (aB + base.I32_rotl(aD, int32(21))) + base.I32_rotl(w&(Q&(R^P))^Q&S^U&w^T&R^aK&w^V&w^U^V, int32(25))
			d = d + i
			B = B + 1
			C = C + 4
			continue
		}
		break
		break
	}
	e = -64
	D = 10374256
	E = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			q = c + 128
			j = 2
			aM = *(*int32)(unsafe.Add(a, uint32(D)))
			aN = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
			aO = *(*int32)(unsafe.Add(a, uint32(c+aN<<(uint(j)%32))))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[231]))))
			W = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(j)%32)+q)))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[227]))))
			aR = *(*int32)(unsafe.Add(a, uint32(aQ<<(uint(j)%32)+q)))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))))
			F = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(j)%32)+q)))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[226]))))
			X = *(*int32)(unsafe.Add(a, uint32(aT<<(uint(j)%32)+q)))
			aU = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(j)%32)+q)))
			aW = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[230]))))
			aX = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(j)%32)+q)))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[229]))))
			Y = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(j)%32)+q)))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[225]))))
			a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(j)%32)+q)))
			*(*int32)(unsafe.Add(a, uint32(q+(E^-1)&7<<(uint(j)%32)))) = aM + (aO + (base.I32_rotl(W&aR^F&(W&X)^aV&X^aX&F^F&Y^Y, int32(25)) + base.I32_rotl(a0, int32(21))))
			e = e + j
			D = D + 4
			E = E + 1
			continue
		}
		break
		break
	}
	f = -64
	G = 10374448
	H = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			r = c + 128
			k = 2
			a1 = *(*int32)(unsafe.Add(a, uint32(G)))
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[235]))))
			a3 = *(*int32)(unsafe.Add(a, uint32(c+a2<<(uint(k)%32))))
			a4 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[225]))))
			a5 = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(k)%32)+r)))
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))))
			u = *(*int32)(unsafe.Add(a, uint32(a6<<(uint(k)%32)+r)))
			a7 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[228]))))
			Z = *(*int32)(unsafe.Add(a, uint32(a7<<(uint(k)%32)+r)))
			a8 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[230]))))
			x = *(*int32)(unsafe.Add(a, uint32(a8<<(uint(k)%32)+r)))
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[227]))))
			I = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(k)%32)+r)))
			ba = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[229]))))
			aa = *(*int32)(unsafe.Add(a, uint32(ba<<(uint(k)%32)+r)))
			ab = aa & u
			bb = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))))
			y = *(*int32)(unsafe.Add(a, uint32(bb<<(uint(k)%32)+r)))
			ac = u & x
			bc = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[232]))))
			ad = *(*int32)(unsafe.Add(a, uint32(bc<<(uint(k)%32)+r)))
			*(*int32)(unsafe.Add(a, uint32(r+(H^-1)&7<<(uint(k)%32)))) = a1 + (a3 + base.I32_rotl(a5, int32(21))) + base.I32_rotl(u&Z^x&(I&Z)^ab&I^x&aa^y&ac^y&I^x&y^u&y^ad&u^ab^ac^ad, int32(25))
			f = f + k
			G = G + 4
			H = H + 1
			continue
		}
		break
		break
	}
	g = -64
	J = 10374640
	K = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			s = c + 128
			l = 2
			bd = *(*int32)(unsafe.Add(a, uint32(J)))
			be = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[236]))))
			bf = *(*int32)(unsafe.Add(a, uint32(c+be<<(uint(l)%32))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[225]))))
			bh = *(*int32)(unsafe.Add(a, uint32(bg<<(uint(l)%32)+s)))
			bi = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[232]))))
			ae = *(*int32)(unsafe.Add(a, uint32(bi<<(uint(l)%32)+s)))
			bj = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[230]))))
			bk = *(*int32)(unsafe.Add(a, uint32(bj<<(uint(l)%32)+s)))
			bl = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[229]))))
			af = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(l)%32)+s)))
			bm = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[228]))))
			ag = *(*int32)(unsafe.Add(a, uint32(bm<<(uint(l)%32)+s)))
			bn = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))))
			ah = *(*int32)(unsafe.Add(a, uint32(bn<<(uint(l)%32)+s)))
			bo = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[227]))))
			bp = *(*int32)(unsafe.Add(a, uint32(bo<<(uint(l)%32)+s)))
			bq = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))))
			L = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(l)%32)+s)))
			*(*int32)(unsafe.Add(a, uint32(s+(K^-1)&7<<(uint(l)%32)))) = bd + (bf + base.I32_rotl(bh, int32(21))) + base.I32_rotl(ae&bk^(af&ag^ah&bp)^af&L^ag&ah&ae&L^L, int32(25))
			g = g + l
			J = J + 4
			K = K + 1
			continue
		}
		break
		break
	}
	v = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if v != 32 {
			ai = l0 + v
			br = *(*int32)(unsafe.Add(a, uint32(ai)))
			bs = *(*int32)(unsafe.Add(a, uint32(c+128+v)))
			*(*int32)(unsafe.Add(a, uint32(ai))) = br + bs
			v = v + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn5071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, g, bv, bw, c, bx, w, aw, by, ax, bz, j, x, y, k int32
	var ay, bA, az, aA, bB, aB, l, n, z, o, A, bC, bD, bE, aC, B int32
	var d, C, bF, D, bG, E, bH, bI, aD, F, bJ, bK, aE, G, bL, bM int32
	var p, H, e, I, aF, bN, bO, bP, q, aG, h, aH, bQ, J, aI, K int32
	var bR, L, bS, aJ, bT, aK, aL, aM, bU, bV, N, bW, O, bX, P, bY int32
	var bZ, Q, aN, b0, b1, b2, b3, R, b4, S, b5, T, b6, b7, U, aO int32
	var b8, b9, aP, r, V, aQ, aR, ca, W, cb, cc, s, aS, X, aT, aU int32
	var cd, Y, t, Z, aV, aa, ce, ab, cf, aW, cg, aX, aY, aZ, ch, ac int32
	var a0, ad, ci, ae, cj, a1, ck, a2, a3, a4, cl, cm, a5, af, cn, ag int32
	var co, ah, cp, cq, ai, a6, cr, cs, ct, aj, a7, ak, cu, al, cv, a8 int32
	var cw, a9, ba, bb, bc, cx, cy, cz, bd, u, am, be, an, cA, ao, cB int32
	var bf, cC, bg, bh, bi, bj, cD, ap, cE, aq, cF, ar, cG, cH, as, bk int32
	var cI, cJ, bl, f, cK, v, at, bm, au, cL, av, cM, bn, cN, bo, bp int32
	var bq, br, cO, bs, cP, bt, cQ int32
	i = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	m.StepsLeft = b - 1
	bv = Fn4639(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bx - 7 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	bl = 8581403
	m.StepsLeft = b - 1
	f = Fn328(m, bl, c+8, bl)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at != 0 {
		goto f
	}
	av = v
g:
	m.StepsLeft = b - 1
	Fn4634(m, l0, av)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = av
	bp = bn
	bq = cN
h:
	if v != 0 {
		goto i
	}
j:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = bo
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs&64 != 0 {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = cP - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto c
	}
	if bs&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
c:
	m.G0 = g + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = a7 + 7
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cu) {
		a9 = aj
		ba = ak
		bb = a7
		goto m
	}
	al = ak
n:
	m.StepsLeft = b - 1
	Fn4634(m, l0, al)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = al
	bb = cw
m:
	bc = a9 + bb
	cx = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(bc)+19)) = cx
	cy = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	u = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto o
	}
	ao = u
p:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = ao
	bh = bf
	bi = cC
q:
	if u != 0 {
		goto r
	}
s:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = bg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = cE + 1
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(cF) {
		as = aq
		bk = ap
		goto u
	}
	ar = aq
v:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = ar
	bk = cH
u:
	cI = 41
	*(*uint8)(unsafe.Add(a, uint32(as+bk+15))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = as
	goto c
d:
	w = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aw == 0 {
		d = w
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if by&4 != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = bB * 24
	n = aB + 20
	z = aB
	o = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = base.B2i32(l == 0)
	if l == 0 {
		d = A
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bC != 0 {
		goto y
	}
	aC = o
z:
	B = 24
	l = l - B
	n = n + B
	z = z + B
	o = aC
	goto x
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto A
	}
	E = w
B:
	m.StepsLeft = b - 1
	Fn4634(m, l0, E)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = bI
	F = E
C:
	bJ = 91
	*(*uint8)(unsafe.Add(a, uint32(aD+F+15))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = F
	aE = g + 31
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	p = 0
	H = 1
	e = bM
	I = bL
	aF = i
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto F
	}
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = cn + 1
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(co) {
		ai = ag
		a6 = af
		goto G
	}
	ah = ag
H:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah
	a6 = cq
G:
	cr = 93
	*(*uint8)(unsafe.Add(a, uint32(ai+a6+15))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = ai
	goto c
w:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aw == ax {
		d = w
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = ax << 4
	x = bz
	y = i
	k = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(j == 0)
	if j == 0 {
		d = ay
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bA != 0 {
		goto J
	}
	az = k
K:
	aA = 16
	j = j - aA
	x = x + aA
	y = y + 1
	k = az
	goto I
J:
	if y != k {
		d = ay
		goto b
	}
	az = k + 1
	goto K
y:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if bD != 0 {
		d = A
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if bE != o {
		d = A
		goto b
	}
	aC = o + 1
	goto z
A:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bG) {
		aD = C
		F = D
		goto C
	}
	E = D
	goto B
E:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bN&4 != 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = bP
	aG = p
	h = bO
	aH = e + 24
M:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bQ != 0 {
		goto N
	}
	a5 = H
O:
	p = aG
	H = a5
	e = aH
	I = I - 1
	aF = h
	goto D
L:
	q = p
	aG = p + 1
	h = aF
	aH = e + 16
	goto M
N:
	if H&1 == 0 {
		goto P
	}
Q:
	if d == 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn5071(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a5 = 0
	goto O
P:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aI + 2
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bR) {
		aK = J
		aL = K
		aM = aI
		goto U
	}
	L = K
V:
	m.StepsLeft = b - 1
	Fn4634(m, l0, L)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = L
	aM = bT
U:
	bU = 8236
	*(*uint16)(unsafe.Add(a, uint32(aK+aM)+16)) = uint16(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = aL
	goto Q
T:
	L = 2
	goto V
R:
	if h != 0 {
		goto W
	}
	if q < 0 {
		goto X
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(cc)
	s = q
	aS = aE
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aS - 1
	aT = 10
	aU = base.I32_div_u_s(s, aT)
	cd = s - aU*aT | 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cd)
	if 9 < uint32(s) {
		s = aU
		aS = X
		goto Y
	}
	Y = X
Z:
	t = aE - Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto aa
	}
	ab = t
ab:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = ab
	aY = aW
	aZ = cg
ac:
	if t != 0 {
		goto ad
	}
ae:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = aX
af:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = a0 + 4
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(ci) {
		a2 = ac
		a3 = ad
		a4 = a0
		goto ah
	}
	ae = ad
ai:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = ae
	a4 = ck
ah:
	*(*int32)(unsafe.Add(a, uint32(a2+a4)+16)) = 540949792
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = a3
	goto S
W:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bW + 1
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bX) {
		Q = O
		aN = N
		goto ak
	}
	P = O
al:
	m.StepsLeft = b - 1
	Fn4634(m, l0, P)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aN = bZ
ak:
	b0 = 39
	*(*uint8)(unsafe.Add(a, uint32(Q+aN+15))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = Q
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn4635(m, l0, h+16, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto am
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = b4 + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(b5) {
		U = S
		aO = R
		goto an
	}
	T = S
ao:
	m.StepsLeft = b - 1
	Fn4634(m, l0, T)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	aO = b7
an:
	b8 = 39
	*(*uint8)(unsafe.Add(a, uint32(U+aO+15))) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = U
	goto af
aj:
	P = 1
	goto al
am:
	T = 1
	goto ao
X:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aP)
	r = aP - q
	V = g + 30
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 10
	aR = base.I32_div_u_s(r, aQ)
	ca = r - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ca)
	W = V - 1
	if 9 < uint32(r) {
		r = aR
		V = W
		goto ap
	}
	cb = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cb)
	Y = W
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aV + t
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ce) {
		aX = aa
		aY = Z
		aZ = aV
		goto ac
	}
	ab = aa
	goto ab
ad:
	base.MemoryCopy(m, aY+aZ+16, Y, t)
	goto ae
ag:
	ae = 4
	goto ai
F:
	ah = 1
	goto H
l:
	al = 7
	goto n
o:
	be = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = be + u
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(cA) {
		bg = an
		bh = am
		bi = be
		goto q
	}
	ao = an
	goto p
r:
	bj = 16
	base.MemoryCopy(m, bh+bi+bj, bd+bj, u)
	goto s
t:
	ar = 1
	goto v
f:
	bm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bm + v
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au) < uint32(cL) {
		bo = au
		bp = at
		bq = bm
		goto h
	}
	av = au
	goto g
i:
	br = 16
	base.MemoryCopy(m, bp+bq+br, f+br, v)
	goto j
k:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bh, c, bi, e, am, bj, bk, an, bl, q, bm, F, bn, ao, r int32
	var bo, ap, aq, G, H, ar, as, bp, bq, at, s, au, t, av, br, I int32
	var aw, bs, bt, J, ax, ay, az, bu, K, bv, bw, aA, bx, by, bz, aB int32
	var bA, aC, aD, bB, bC, L, aE, aF, bD, N, bE, aG, aH, bF, bG, bH int32
	var O, P, Q, R, S, bI, bJ, u, bK, bL, bM, aI, v, w, x, y int32
	var z, bN, aJ, aK, bO, bP, bQ, bR, aL, bS, bT, aM, d, T, U, bU int32
	var A, bV, bW, bX, aN, V, bY, h, bZ, aO, b0, aP, b1, aQ, n, b2 int32
	var b3, b4, W, aR, b5, k, aS, b6, X, b7, b8, b9, ca, cb, aT, aU int32
	var cc, cd, B, ce, cf, cg, aV, ch, aW, ci, aX, aY, C, cj, ck, Y int32
	var Z, cl, aZ, a0, cm, cn, co, cp, cq, cr, cs, ct, cu, l, a1, cv int32
	var cw, a2, a3, cx, a4, cy, aa, ab, o, cz, a5, cA, ac, cB, p, cC int32
	var a6, cD, cE, cF, ad, a7, cG, cH, cI, cJ, D, cK, a8, cL, E, ae int32
	var a9, af, ag, ah, ba, bb, cM, bc, cN, j, ai, bd, g, cO, cP, be int32
	var cQ, aj, cR, ak, cS, bf, cT, al, cU, cV, i int32
	var cW, bg int64
	_, _, _, _ = bS, bV, cd, cG
	f = 0
	bh = m.G0
	c = bh - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(bi-16)))
	if e == f {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(q-3) <= 4294967293 {
		goto x
	}
	aD = l0 + 48
	m.StepsLeft = b - 1
	bB = Fn2832(m, aD, c+32, c+12, 0, c+4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn2833(m, c+12)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if q == 1 {
		goto j
	}
	N = l0 - -64
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bE == 4 {
		goto z
	}
	aH = 2
	m.StepsLeft = b - 1
	bF = Fn2822(m, N, c+8, aH)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = aH
	P = bH
	Q = N
	R = 9
	S = 0
k:
	m.StepsLeft = b - 1
	Fn2807(m, R, O, P, S, Q)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
v:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if am != 0 {
		goto A
	}
B:
	an = 0
	m.StepsLeft = b - 1
	Fn4551(m, an, 8408976, an)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
A:
	bj = *(*int32)(unsafe.Add(a, uint32(am)+16))
	bk = *(*int32)(unsafe.Add(a, _consts[239]))
	if bj == bk {
		goto b
	}
	goto B
a:
	m.StepsLeft = b
	return
l:
	T = c + 40
	U = c + 12
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bU != 0 {
		goto C
	}
	A = 0
	m.StepsLeft = b - 1
	bV = Fn2891(m, c+40, A, A, A, c+12, A)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = bX
D:
	V = (aN | l2) & 255
	bY = m.G0
	h = bY - 48
	m.G0 = h
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aO = *(*int32)(unsafe.Add(a, _consts[182]))
	if base.B2i32(bZ != 1)|base.B2i32(aO == e) == 0 {
		goto E
	}
	aQ = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if n == 0 {
		goto G
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(n == aO)|base.B2i32(b2 != 1) != 0 {
		aQ = n
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = 16
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b4 + W
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b3 + W
	aR = 0
	m.StepsLeft = b - 1
	Fn4551(m, aR, 8429739, h+W)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	i = aR
c:
	m.G0 = h + 48
	if l3|base.B2i32(i == 0) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 0 <= bQ {
		aM = aJ
		d = I
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, _consts[239]))
	aL = 0
	m.StepsLeft = b - 1
	bS = Fn2795(m, bR, aL, 8389032, aL)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
m:
	bO = *(*int32)(unsafe.Add(a, _consts[239]))
	m.StepsLeft = b - 1
	Fn2812(m, bO, aK, 8421439, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ&-25 == 0 {
		goto H
	}
	aK = 3
	goto m
e:
	m.StepsLeft = b - 1
	Fn2807(m, z, x, v, y, w)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
n:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = bM + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	v = aI
	w = F
	x = 1
	y = f
	z = 3
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if q&-2 != 2 {
		goto I
	}
	F = l0 + 48
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bn != 8 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if e != r {
		goto J
	}
	I = ao
K:
	aw = l0 - -64
	m.StepsLeft = b - 1
	bs = Fn2832(m, aw, c+32, c+12, 0, c+4)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn2833(m, c+12)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if q == 2 {
		goto f
	}
	K = l0 + 80
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bv == 4 {
		goto M
	}
	aA = 3
	m.StepsLeft = b - 1
	bx = Fn2822(m, K, c+8, aA)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = bz
	w = K
	x = aA
	y = f
	z = 9
	goto e
I:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	v = 0
	w = f
	x = f
	y = f
	z = 1
	goto e
J:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bo&1 != 0 {
		goto N
	}
	at = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(s == e)
	if s == e {
		t = au
		goto g
	}
	if s != 0 {
		at = s
		goto O
	}
	t = au
g:
	av = t
P:
	if av == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	I = br
	goto K
N:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+268))
	if ap == 0 {
		goto Q
	}
	aq = ap + 1
	G = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = aq - 1
	ar = 0
	as = base.B2i32(H != ar)
	if H == ar {
		t = as
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+284))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+G)))
	if bq != e {
		aq = H
		G = G + 4
		goto R
	}
	t = as
	goto g
Q:
	av = 0
	goto P
L:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != 0 {
		goto S
	}
	ax = 12
T:
	ay = 2
	if J != 0 {
		goto U
	}
	az = 9
V:
	v = J
	w = aw
	x = ay
	y = ax
	z = az
	goto e
S:
	ax = 0
	goto T
U:
	az = ay
	goto V
M:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	goto f
o:
	if u&-25 != 0 {
		aK = 2
		goto m
	}
	if uint32(u) < 16 {
		aM = u
		d = f
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, _consts[239]))
	m.StepsLeft = b - 1
	Fn2812(m, bK, 2, 8523985, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = bJ
	goto o
x:
	aB = 1
	m.StepsLeft = b - 1
	Fn2806(m, aB, 2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aC = 0
	O = aC
	P = f
	Q = f
	R = aB
	S = aC
	goto k
y:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 0 {
		goto W
	}
	aE = 9
X:
	if L != 0 {
		goto Y
	}
	aF = 12
Z:
	O = 1
	P = L
	Q = aD
	R = aE
	S = aF
	goto k
W:
	aE = 2
	goto X
Y:
	aF = 0
	goto Z
z:
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	u = aG
	goto o
C:
	aN = aM
	goto D
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = b0 + 16
	aP = 0
	m.StepsLeft = b - 1
	Fn4551(m, aP, 8465977, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	i = aP
	goto c
G:
	if d != 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a7&268435539 != 0 {
		goto ab
	}
	if a7&4096 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	cI = Fn2842(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		goto p
	}
q:
	i = 0
	goto c
r:
	if ai == 0 {
		i = j
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bd | -2147483648
	if V&1 != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	g = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cP
	cW = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cW
	bg = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bg
	if base.I32_wrap_i64(bg) == 11253396 {
		goto ae
	}
af:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aj != 0 {
		goto ag
	}
ah:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ak != 0 {
		goto ai
	}
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bf
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cT
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = al
	if bf&65280 != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ai
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(V)
	m.StepsLeft = b - 1
	Fn74(m, j, g)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	i = j
	goto c
p:
	m.StepsLeft = b - 1
	D = Fn2630(m, e)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	E = cL
	ae = f
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 4
	af = E
	ag = E<<2 - a9
	ah = D + 28 + E<<(uint(a9)%32)
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af <= 0 {
		j = D
		ai = ae
		goto r
	}
	ba = af - 1
	bb = 4
	*(*int64)(unsafe.Add(a, uint32(ah-bb))) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+180))
	bc = *(*int32)(unsafe.Add(a, uint32(cM+ag)))
	if bc == 0 {
		af = ba
		ag = ag - bb
		ah = ah - 16
		goto an
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(D+32+(cN-32)&-16)+12)) = 5
	E = ba
	ae = ae + 1
	goto am
aa:
	k = d
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aS == 0 {
		goto s
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+10)))
	if b6 == 0 {
		goto s
	}
	X = 0
	m.StepsLeft = b - 1
	Fn4551(m, X, 8454025, X)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	i = X
	goto c
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(aU) {
		goto aq
	}
	cd = 11253036
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[240])))
	if ce&4 != 0 {
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, _consts[241]))
	ci = *(*int32)(unsafe.Add(a, _consts[242]))
	aX = aW + (ci|B)<<2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == -1 {
		goto h
	}
	C = aY + aW
	cj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == cj {
		goto at
	}
au:
	aX = C + 12
	goto as
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b8&-1073741824 != 1073741824 {
		goto ap
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if b9&64 != 0 {
		goto av
	}
	aT = k
aw:
	k = aT
	goto ao
av:
	m.StepsLeft = b - 1
	ca = Fn69(m, k)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aT = cb
	goto aw
d:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cu & -257
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != 0 {
		goto ax
	}
ay:
	aa = f
	ab = f
	o = f
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cz <= aa {
		j = d
		ai = o
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(a5)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(cA+ab)))
	if ac == 0 {
		ad = o
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	p = d + 32 + (cB-32)&-16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cC != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5
	ad = o + 1
t:
	aa = aa + 1
	ab = ab + 4
	o = ad
	goto az
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU & 1073741823
	m.StepsLeft = b - 1
	Fn71(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto d
aC:
	if Y != 0 {
		goto aD
	}
	if 15 < uint32(V) {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ&256 != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if cm == 2 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ | 256
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp + 1
	cq = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cs - 1
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	if ct != 0 {
		goto q
	}
	goto d
i:
	goto aC
h:
	Y = 0
	goto i
ar:
	cf = *(*int32)(unsafe.Add(a, _consts[243]))
	if uint32(cf) <= uint32(B) {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, _consts[241]))
	aV = cg + B<<4
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if ch != 0 {
		Y = aV
		goto i
	}
	goto h
at:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ck == 0 {
		Y = C
		goto i
	}
	goto au
aD:
	Z = 0
	m.StepsLeft = b - 1
	Fn4551(m, Z, 8499596, Z)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	i = Z
	goto c
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+188))
	if co == 0 {
		goto d
	}
	goto aF
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(a1) {
		goto aG
	}
	a4 = l
aH:
	m.StepsLeft = b - 1
	Fn4483(m, a4, 3)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto ay
aG:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cv&64 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 - 1
	cw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = cw
aJ:
	m.StepsLeft = b - 1
	a3 = Fn4449(m, a2)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a3
	a4 = a3
	goto aH
aI:
	a2 = l
	goto aJ
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if a6&128 == 0 {
		goto u
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if cD&2 != 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if (cE|a6)&32 != 0 {
		ad = o
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn2626(m, d, p)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	goto aB
ab:
	m.StepsLeft = b - 1
	cG = Fn2846(m, h+32, e)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto q
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bd | -1073741824
	goto ad
ae:
	m.StepsLeft = b - 1
	be = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.MemoryCopy(m, be, int32(11253396), int32(152))
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	*(*int32)(unsafe.Add(a, _consts[211])) = 0
	goto af
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR + 1
	goto ah
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cS + 1
	goto aj
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cU + 1
	goto al
}
func Fn5267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, aY, c3, aZ, u, c4, c5, c6, c7, c, d, c8, v, c9, w, da int32
	var a0, x, db, J, e, a1, a2, a3, a4, K, a5, a6, a7, L, a8, a9 int32
	var dc, j, k, N, ba, O, dd, P, de, bb, df, bc, bd, be, dg, Q int32
	var bf, R, dh, S, di, bg, dj, bh, bi, bj, bk, dk, dl, T, dm, U int32
	var dn, V, do, dp, W, bl, dq, dr, X, bm, Y, ds, Z, dt, bn, du int32
	var bo, bp, bq, br, dv, dw, bs, aa, bt, ab, dx, ac, dy, bu, dz, bv int32
	var bw, bx, dA, dB, ad, by, ae, dC, af, dD, bz, dE, bA, bB, bC, bD int32
	var dF, ag, bE, ah, dG, ai, dH, bF, dI, bG, bH, bI, dJ, dK, aj, bJ int32
	var ak, dL, al, dM, bK, dN, bL, bM, bN, bO, dO, dP, am, bP, an, dQ int32
	var ao, dR, bQ, dS, bR, bS, bT, dT, dU, dV, y, dW, z, dX, bU, A int32
	var dY, ap, f, bV, bW, bX, bY, aq, bZ, b0, b1, ar, b2, b3, dZ, l int32
	var n, as, b4, at, d0, au, d1, b5, d2, b6, b7, b8, d3, av, d4, aw int32
	var d5, ax, d6, d7, b9, ay, d8, d9, ea, B, eb, C, ec, ca, D, ed int32
	var az, g, cb, cc, cd, ce, aA, cf, cg, ch, aB, ci, cj, ee, o, p int32
	var aC, ck, aD, ef, aE, eg, cl, eh, cm, cn, co, ei, aF, cp, aG, ej int32
	var aH, ek, cq, el, cr, cs, ct, cu, em, en, eo, ep, eq, cv, E, aI int32
	var cw, aJ, er, aK, es, cx, et, cy, cz, cA, cB, eu, q, r, ev, F int32
	var ew, G, ex, H, ey, aL, h, cC, cD, cE, cF, aM, cG, cH, cI, aN int32
	var cJ, cK, ez, s, t, aO, cL, aP, eA, aQ, eB, cM, eC, cN, cO, cP int32
	var eD, i, eE, I, aR, cQ, aS, eF, aT, eG, cR, eH, cS, cT, cU, cV int32
	var eI, eJ, eK, cW, eL, aU, cX, aV, eM, aW, eN, cY, eO, cZ, c0, c1 int32
	var c2, eP, eQ, eR int32
	var eS, eT, eU, eV, eW int64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX == 10 {
		goto p
	}
	aZ = l2
	u = aX
q:
	if u == 0 {
		goto r
	}
	if u == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	c7 = Fn2802(m, u)
	a = m.M
	b = m.StepsLeft
	c = c7
k:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3&3 == 0 {
		e = l3
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if c8 == 0 {
		goto t
	}
	v = l3 + 1
	if v&3 == 0 {
		e = v
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if c9 == 0 {
		j = v
		goto c
	}
	w = l3 + 2
	if w&3 == 0 {
		e = w
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if da == 0 {
		j = w
		goto c
	}
	a0 = 3
	x = l3 + a0
	if x&a0 == 0 {
		e = x
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if db == 0 {
		j = x
		goto c
	}
	J = l3 + 4
	if J&3 != 0 {
		j = J
		goto c
	}
	e = J
b:
	a1 = e - 5
	a2 = e - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	a4 = a1 + a3
	K = a2 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = -2139062144
	if (16843008-a5|a5)&a6 == a6 {
		a1 = a4
		a2 = K
		goto u
	}
	a7 = a4
	L = K
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	a9 = a7 + a8
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dc != 0 {
		a7 = a9
		L = L + a8
		goto v
	}
	j = a9
c:
	k = j - l3
w:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto x
	}
	P = k
y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, P)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = bb
	bd = P
	be = df
z:
	if k != 0 {
		goto A
	}
B:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = bd
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = bf + 11
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(dh) {
		bh = Q
		bi = bf
		bj = R
		goto D
	}
	S = R
E:
	m.StepsLeft = b - 1
	Fn4634(m, l0, S)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = bg
	bi = dj
	bj = S
D:
	bk = bh + bi
	dk = *(*int32)(unsafe.Add(a, _consts[244]))
	*(*int32)(unsafe.Add(a, uint32(bk)+23)) = dk
	eS = *(*int64)(unsafe.Add(a, _consts[245]))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = eS
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bj
	if d&7 != 0 {
		goto F
	}
G:
	if c&3 == 0 {
		f = c
		goto d
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dV == 0 {
		goto H
	}
	y = c + 1
	if y&3 == 0 {
		f = y
		goto d
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dW == 0 {
		l = y
		goto e
	}
	z = c + 2
	if z&3 == 0 {
		f = z
		goto d
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dX == 0 {
		l = z
		goto e
	}
	bU = 3
	A = c + bU
	if A&bU == 0 {
		f = A
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dY == 0 {
		l = A
		goto e
	}
	ap = c + 4
	if ap&3 != 0 {
		l = ap
		goto e
	}
	f = ap
d:
	bV = f - 5
	bW = f - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 4
	bY = bV + bX
	aq = bW + bX
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	b0 = -2139062144
	if (16843008-bZ|bZ)&b0 == b0 {
		bV = bY
		bW = aq
		goto I
	}
	b1 = bY
	ar = aq
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = 1
	b3 = b1 + b2
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dZ != 0 {
		b1 = b3
		ar = ar + b2
		goto J
	}
	l = b3
e:
	n = l - c
K:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != 0 {
		goto L
	}
	au = n
M:
	m.StepsLeft = b - 1
	Fn4634(m, l0, au)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = au
	b7 = d2
	b8 = b5
N:
	if n != 0 {
		goto O
	}
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = b6
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto Q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = d4 + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(d5) {
		b9 = av
		ay = aw
		goto R
	}
	ax = aw
S:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ax)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = d7
	ay = ax
R:
	d8 = 32
	*(*uint8)(unsafe.Add(a, uint32(b9+ay+15))) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = ay
	if l1&3 == 0 {
		g = l1
		goto f
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ea == 0 {
		goto T
	}
	B = l1 + 1
	if B&3 == 0 {
		g = B
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if eb == 0 {
		o = B
		goto g
	}
	C = l1 + 2
	if C&3 == 0 {
		g = C
		goto f
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ec == 0 {
		o = C
		goto g
	}
	ca = 3
	D = l1 + ca
	if D&ca == 0 {
		g = D
		goto f
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ed == 0 {
		o = D
		goto g
	}
	az = l1 + 4
	if az&3 != 0 {
		o = az
		goto g
	}
	g = az
f:
	cb = g - 5
	cc = g - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = 4
	ce = cb + cd
	aA = cc + cd
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	cg = -2139062144
	if (16843008-cf|cf)&cg == cg {
		cb = ce
		cc = aA
		goto U
	}
	ch = ce
	aB = aA
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 1
	cj = ch + ci
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if ee != 0 {
		ch = cj
		aB = aB + ci
		goto V
	}
	o = cj
g:
	p = o - l1
W:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC != 0 {
		goto X
	}
	aE = p
Y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aE)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	eh = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = aE
	cn = eh
	co = cl
Z:
	if p != 0 {
		goto aa
	}
ab:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = cm
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF == 0 {
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = cp + 5
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aG) < uint32(ej) {
		cr = aG
		cs = aF
		ct = cp
		goto ad
	}
	aH = aG
ae:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	el = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cr = aH
	cs = cq
	ct = el
ad:
	cu = cs + ct
	em = int32(*(*uint8)(unsafe.Add(a, _consts[246])))
	*(*uint8)(unsafe.Add(a, uint32(cu)+20)) = uint8(em)
	en = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = cr
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch ep - 6 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	m.StepsLeft = b - 1
	i = Fn4361(m, l2)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR != 0 {
		goto ah
	}
	aT = I
ai:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	cS = aT
	cT = eH
	cU = cR
aj:
	if I != 0 {
		goto ak
	}
al:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = cS
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if eJ&64 != 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = eK - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
h:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = cX + 3
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(eM) {
		cZ = aU
		c0 = cX
		c1 = aV
		goto an
	}
	aW = aV
ao:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aW)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eO = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = cY
	c0 = eO
	c1 = aW
an:
	c2 = cZ + c0
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[248])))
	*(*uint8)(unsafe.Add(a, uint32(c2)+18)) = uint8(eP)
	eQ = int32(*(*uint16)(unsafe.Add(a, _consts[249])))
	*(*uint16)(unsafe.Add(a, uint32(c2)+16)) = uint16(eQ)
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = c1
	m.StepsLeft = b
	return
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	aZ = aY + 8
	u = c3
	goto q
r:
	c = 8464064
	goto k
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c = c6 + 16
	goto k
t:
	k = 0
	goto w
x:
	ba = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ba + k
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(dd) {
		bc = N
		bd = O
		be = ba
		goto z
	}
	P = O
	goto y
a:
	m.StepsLeft = b
	return
A:
	base.MemoryCopy(m, bc+be+16, l3, k)
	goto B
C:
	S = 11
	goto E
F:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = dm + 1
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(dn) {
		W = U
		bl = T
		goto aq
	}
	V = U
ar:
	m.StepsLeft = b - 1
	Fn4634(m, l0, V)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V
	bl = dp
aq:
	dq = 60
	*(*uint8)(unsafe.Add(a, uint32(W+bl+15))) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = W
	if d&1 != 0 {
		goto as
	}
	if d&2 != 0 {
		goto l
	}
	if d&4 != 0 {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto at
	}
	bP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = bP + 2
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(dQ) {
		bR = an
		bS = am
		bT = bP
		goto au
	}
	ao = an
av:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = ao
	bS = bQ
	bT = dS
au:
	dT = 8254
	*(*uint16)(unsafe.Add(a, uint32(bS+bT)+16)) = uint16(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = bR
	goto G
ap:
	V = 1
	goto ar
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto aw
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bJ + 10
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(dL) {
		bL = ak
		bM = aj
		bN = bJ
		goto ax
	}
	al = ak
ay:
	m.StepsLeft = b - 1
	Fn4634(m, l0, al)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	dN = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = al
	bM = bK
	bN = dN
ax:
	bO = bM + bN
	dO = int32(*(*uint16)(unsafe.Add(a, _consts[250])))
	*(*uint16)(unsafe.Add(a, uint32(bO)+24)) = uint16(dO)
	eW = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(bO)+16)) = eW
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = bL
	goto n
o:
	if d&4 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto az
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = bE + 2
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(dG) {
		bG = ah
		bH = ag
		bI = bE
		goto aA
	}
	ai = ah
aB:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = ai
	bH = bF
	bI = dI
aA:
	dJ = 8236
	*(*uint16)(unsafe.Add(a, uint32(bH+bI)+16)) = uint16(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = bG
	goto m
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto aC
	}
	by = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = by + 13
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(dC) {
		bA = ad
		bB = by
		bC = ae
		goto aD
	}
	af = ae
aE:
	m.StepsLeft = b - 1
	Fn4634(m, l0, af)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = bz
	bB = dE
	bC = af
aD:
	bD = bA + bB
	eU = *(*int64)(unsafe.Add(a, _consts[252]))
	*(*int64)(unsafe.Add(a, uint32(bD)+21)) = eU
	eV = *(*int64)(unsafe.Add(a, _consts[253]))
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = eV
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = bC
	goto o
as:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto aF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bm + 10
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(ds) {
		bo = X
		bp = bm
		bq = Y
		goto aG
	}
	Z = Y
aH:
	m.StepsLeft = b - 1
	Fn4634(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	du = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = bn
	bp = du
	bq = Z
aG:
	br = bo + bp
	dv = int32(*(*uint16)(unsafe.Add(a, _consts[254])))
	*(*uint16)(unsafe.Add(a, uint32(br)+24)) = uint16(dv)
	eT = *(*int64)(unsafe.Add(a, _consts[255]))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = eT
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = bq
	bs = 2
	if d&bs == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		goto aI
	}
	ac = bs
aJ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ac)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = ac
	bw = dz
	bx = bu
aK:
	dA = 8236
	*(*uint16)(unsafe.Add(a, uint32(bw+bx)+16)) = uint16(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = bv
	goto l
aF:
	Z = 10
	goto aH
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bt + 2
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(dx) {
		bv = ab
		bw = bt
		bx = aa
		goto aK
	}
	ac = ab
	goto aJ
aC:
	af = 13
	goto aE
az:
	ai = 2
	goto aB
aw:
	al = 10
	goto ay
at:
	ao = 2
	goto av
H:
	n = 0
	goto K
L:
	b4 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = b4 + n
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(d0) {
		b6 = at
		b7 = b4
		b8 = as
		goto N
	}
	au = at
	goto M
O:
	base.MemoryCopy(m, b7+b8+16, c, n)
	goto P
Q:
	ax = 1
	goto S
T:
	p = 0
	goto W
X:
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = ck + p
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(ef) {
		cm = aD
		cn = ck
		co = aC
		goto Z
	}
	aE = aD
	goto Y
aa:
	base.MemoryCopy(m, cn+co+16, l1, p)
	goto ab
ac:
	aH = 5
	goto ae
af:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = q + 16
	if r&3 == 0 {
		h = r
		goto i
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ev == 0 {
		goto aL
	}
	F = q + 17
	if F&3 == 0 {
		h = F
		goto i
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ew == 0 {
		s = F
		goto j
	}
	G = q + 18
	if G&3 == 0 {
		h = G
		goto i
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ex == 0 {
		s = G
		goto j
	}
	H = q + 19
	if H&3 == 0 {
		h = H
		goto i
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ey == 0 {
		s = H
		goto j
	}
	aL = q + 20
	if aL&3 != 0 {
		s = aL
		goto j
	}
	h = aL
i:
	cC = h - 5
	cD = h - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 4
	cF = cC + cE
	aM = cD + cE
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	cH = -2139062144
	if (16843008-cG|cG)&cH == cH {
		cC = cF
		cD = aM
		goto aM
	}
	cI = cF
	aN = aM
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 1
	cK = cI + cJ
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ez != 0 {
		cI = cK
		aN = aN + cJ
		goto aN
	}
	s = cK
j:
	t = s - r
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO != 0 {
		goto aP
	}
	aQ = t
aQ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aQ)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	eC = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = cM
	cO = aQ
	cP = eC
aR:
	if t != 0 {
		goto aS
	}
aT:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = cO
	goto h
ag:
	eq = *(*int32)(unsafe.Add(a, _consts[180]))
	cv = *(*int32)(unsafe.Add(a, uint32(eq)+204))
	E = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aI != 0 {
		goto aU
	}
	aK = E
aV:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aK)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = aK
	cA = et
aW:
	if E != 0 {
		goto aX
	}
aY:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = cz
	goto h
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = cw + E
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aJ) < uint32(er) {
		cy = aI
		cz = aJ
		cA = cw
		goto aW
	}
	aK = aJ
	goto aV
aX:
	cB = 16
	base.MemoryCopy(m, cy+cA+cB, cv+cB, E)
	goto aY
aL:
	t = 0
	goto aO
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cL + t
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(eA) {
		cN = aO
		cO = aP
		cP = cL
		goto aR
	}
	aQ = aP
	goto aQ
aS:
	base.MemoryCopy(m, cN+cP+16, r, t)
	goto aT
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = cQ + I
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(eF) {
		cS = aS
		cT = cQ
		cU = aR
		goto aj
	}
	aT = aS
	goto ai
ak:
	cV = 16
	base.MemoryCopy(m, cT+cU+cV, i+cV, I)
	goto al
am:
	aW = 3
	goto ao
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var d, b2, g, al, N, am, b3, an, w, n, ao, b4, O, ap, aq, ar int32
	var x, b5, as, at, P, au, b6, av, y, o, aw, b7, Q, ax, ay, az int32
	var z, b8, aA, aB, R, aC, b9, aD, A, p, aE, ca, S, aF, aG, aH int32
	var B, cb, aI, aJ, T, aK, cc, aL, C, q, aM, cd, U, aN, aO, aP int32
	var ce, aQ, cf, aR, f, i, j, V, aS, aT, aU, aV, W, aW, aX, aY int32
	var X, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var D, E, Y, Z, aa, be, bf, cg, k, l, r, ab, bg, ac, bh, bi int32
	var bj, bk, bl, bm, c, ch, bn, ci, bo, cj, bp, ck, bq, cl, br, cm int32
	var bs, cn, bt, co, cp, bu, bv, bw, e, bx, ad, by, cq, bz, F, s int32
	var bA, cr, ae, bB, bC, bD, G, cs, bE, bF, af, bG, ct, bH, H, t int32
	var bI, cu, ag, bJ, bK, bL, I, cv, bM, bN, ah, bO, cw, bP, J, u int32
	var bQ, cx, ai, bR, bS, bT, K, cy, bU, bV, aj, bW, cz, bX, L, v int32
	var bY, cA, ak, bZ, b0, b1, cB, b int32
	_, _, _, _, _, _, _, _ = b4, b7, ca, cd, cr, cu, cx, cA
	d = 0
	b2 = m.G0
	g = b2 - 16
	switch l0 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 5
	m.StepsLeft = h
	return -1
a:
	m.StepsLeft = h
	return b
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aQ == 58 {
		goto i
	}
	aR = l1
j:
	f = 0
	i = aR
	j = -1
	V = aQ
k:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	aS = 0
	if base.B2i32(V&255 == 58)&base.B2i32(j < aS) == aS {
		goto l
	}
	X = 1
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<(uint(X)%32)))) = uint16(aZ)
	a0 = i + X
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if a1 == aZ {
		goto m
	}
	if f != 7 {
		bu = a0
		bv = f
		bw = a1
		goto e
	}
n:
	m.StepsLeft = h
	return 0
g:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	N = al - 48
	if 9 < uint32(N) {
		b = d
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32(am-48) {
		goto o
	}
	if al == 48 {
		b = d
		goto a
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	an = 48
	w = b3 - an
	n = 10
	ao = N*n + am - an
	b4 = base.B2i32(uint32(w) < uint32(n))
	if uint32(w) < uint32(n) {
		goto p
	}
	O = ao
q:
	if 255 < uint32(O) {
		b = d
		goto a
	}
	if uint32(w) < uint32(n) {
		goto r
	}
	ap = 2
s:
	aq = O
	ar = ap
t:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aq)
	x = l1 + ar
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b5 != 46 {
		b = d
		goto a
	}
	as = x + 1
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	P = at - 48
	if 9 < uint32(P) {
		b = d
		goto a
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if 9 < uint32(au-48) {
		goto u
	}
	if at == 48 {
		b = d
		goto a
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	av = 48
	y = b6 - av
	o = 10
	aw = P*o + au - av
	b7 = base.B2i32(uint32(y) < uint32(o))
	if uint32(y) < uint32(o) {
		goto v
	}
	Q = aw
w:
	if 255 < uint32(Q) {
		b = d
		goto a
	}
	if uint32(y) < uint32(o) {
		goto x
	}
	ax = 2
y:
	ay = Q
	az = ax
z:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(ay)
	z = az + as
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if b8 != 46 {
		b = d
		goto a
	}
	aA = z + 1
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	R = aB - 48
	if 9 < uint32(R) {
		b = d
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 9 < uint32(aC-48) {
		goto A
	}
	if aB == 48 {
		b = d
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	aD = 48
	A = b9 - aD
	p = 10
	aE = R*p + aC - aD
	ca = base.B2i32(uint32(A) < uint32(p))
	if uint32(A) < uint32(p) {
		goto B
	}
	S = aE
C:
	if 255 < uint32(S) {
		b = d
		goto a
	}
	if uint32(A) < uint32(p) {
		goto D
	}
	aF = 2
E:
	aG = S
	aH = aF
F:
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aG)
	B = aH + aA
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cb != 46 {
		b = d
		goto a
	}
	aI = B + 1
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	T = aJ - 48
	if 9 < uint32(T) {
		b = d
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if uint32(aK-48) <= 9 {
		goto G
	}
	aO = 1
	aP = T
H:
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(aP)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aI))))
	m.StepsLeft = h
	return base.B2i32(ce == 0)
o:
	aq = N
	ar = 1
	goto t
p:
	O = w + ao*n
	goto q
r:
	ap = 3
	goto s
u:
	ay = P
	az = 1
	goto z
v:
	Q = y + aw*o
	goto w
x:
	ax = 3
	goto y
A:
	aG = R
	aH = 1
	goto F
B:
	S = A + aE*p
	goto C
D:
	aF = 3
	goto E
G:
	if aJ == 48 {
		b = d
		goto a
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	aL = 48
	C = cc - aL
	q = 10
	aM = T*q + aK - aL
	cd = base.B2i32(uint32(C) < uint32(q))
	if uint32(C) < uint32(q) {
		goto I
	}
	U = aM
J:
	if 255 < uint32(U) {
		b = d
		goto a
	}
	if uint32(C) < uint32(q) {
		goto K
	}
	aN = 2
L:
	aO = aN
	aP = U
	goto H
I:
	U = C + aM*q
	goto J
K:
	aN = 3
	goto L
i:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if cf == 58 {
		aR = l1 + 1
		goto j
	}
	m.StepsLeft = h
	return 0
M:
	e = 0
	bx = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	ad = bx - 48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32(by-48) {
		goto N
	}
	if bx == 48 {
		b = e
		goto a
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	bz = 48
	F = cq - bz
	s = 10
	bA = ad*s + by - bz
	cr = base.B2i32(uint32(F) < uint32(s))
	if uint32(F) < uint32(s) {
		goto O
	}
	ae = bA
P:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(F) < uint32(s) {
		goto Q
	}
	bB = 2
R:
	bC = ae
	bD = bB
S:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(bC)
	G = l + bD
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cs != 46 {
		b = e
		goto a
	}
	bE = G + 1
	bF = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	af = bF - 48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if 9 < uint32(bG-48) {
		goto T
	}
	if bF == 48 {
		b = e
		goto a
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	bH = 48
	H = ct - bH
	t = 10
	bI = af*t + bG - bH
	cu = base.B2i32(uint32(H) < uint32(t))
	if uint32(H) < uint32(t) {
		goto U
	}
	ag = bI
V:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(H) < uint32(t) {
		goto W
	}
	bJ = 2
X:
	bK = ag
	bL = bJ
Y:
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(bK)
	I = bL + bE
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cv != 46 {
		b = e
		goto a
	}
	bM = I + 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	ah = bN - 48
	if 9 < uint32(ah) {
		b = e
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if 9 < uint32(bO-48) {
		goto Z
	}
	if bN == 48 {
		b = e
		goto a
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	bP = 48
	J = cw - bP
	u = 10
	bQ = ah*u + bO - bP
	cx = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		goto aa
	}
	ai = bQ
ab:
	if 255 < uint32(ai) {
		b = e
		goto a
	}
	if uint32(J) < uint32(u) {
		goto ac
	}
	bR = 2
ad:
	bS = ai
	bT = bR
ae:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(bS)
	K = bT + bM
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cy != 46 {
		b = e
		goto a
	}
	bU = K + 1
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	aj = bV - 48
	if 9 < uint32(aj) {
		b = e
		goto a
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if uint32(bW-48) <= 9 {
		goto af
	}
	b0 = 1
	b1 = aj
ag:
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(b1)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b0+bU))))
	b = base.B2i32(cB == 0)
	goto a
e:
	f = f + 1
	i = bu
	j = bv
	V = bw
	goto k
ah:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	bu = Y + 1
	bv = j
	bw = cp
	goto e
c:
	if r < 0 {
		goto d
	}
	bg = 1
	ac = g + r<<(uint(bg)%32)
	bh = (k-r)<<(uint(bg)%32) + 2
	if bh != 0 {
		goto ai
	}
aj:
	if 6 < k {
		goto d
	}
	bi = 1
	bj = 7 - k
	if bj <= bi {
		goto ak
	}
	bk = bj
al:
	bl = bk << 1
	if bl == 0 {
		goto d
	}
	base.MemoryFill(m, ac, int32(0), bl)
d:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	ch = bm<<(uint(c)%32) | int32(uint32(bm)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ch)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	ci = bn<<(uint(c)%32) | int32(uint32(bn)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(ci)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cj = bo<<(uint(c)%32) | int32(uint32(bo)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cj)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	ck = bp<<(uint(c)%32) | int32(uint32(bp)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(ck)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	cl = bq<<(uint(c)%32) | int32(uint32(bq)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(cl)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	cm = br<<(uint(c)%32) | int32(uint32(br)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(cm)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	cn = bs<<(uint(c)%32) | int32(uint32(bs)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(cn)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	co = bt<<(uint(c)%32) | int32(uint32(bt)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(co)
	if ab == 0 {
		goto M
	}
	m.StepsLeft = h
	return 1
b:
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<1))) = uint16(D)
	Y = i + E
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == 0 {
		goto am
	}
	aa = 0
	if f == 7 {
		b = aa
		goto a
	}
	if Z == 58 {
		goto ah
	}
	if base.B2i32(j < 0)&base.B2i32(uint32(f) <= 5)|base.B2i32(Z != 46) != 0 {
		b = aa
		goto a
	}
	be = 1
	bf = f + be
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(g|bf&7<<(uint(be)%32)))) = uint16(cg)
	k = bf
	l = i
	r = j
	ab = aa
	goto c
f:
	a3 = 4
	a4 = a2 + W<<(uint(a3)%32)
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	a6 = a5 - 48
	if 10 <= uint32(a6) {
		goto an
	}
	a8 = a6
ao:
	a9 = a4<<(uint(a3)%32) + a8
	ba = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	bb = ba - 48
	if 10 <= uint32(bb) {
		goto ap
	}
	bd = bb
aq:
	D = a9<<4 + bd
	E = 4
	goto b
ar:
	a2 = aY - 87
	goto f
l:
	aT = base.I32_extend8_s(V)
	aU = aT - 48
	if 10 <= uint32(aU) {
		goto as
	}
	W = aU
at:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	aX = aW - 48
	if uint32(aX) < 10 {
		a2 = aX
		goto f
	}
	aY = aW | 32
	if uint32(aY-97) <= 5 {
		goto ar
	}
	D = W
	E = 1
	goto b
as:
	aV = aT | 32
	if 5 < uint32(aV-97) {
		goto n
	}
	W = aV - 87
	goto at
m:
	k = f
	l = a0
	r = f
	ab = X
	goto c
au:
	D = a9
	E = 3
	goto b
av:
	D = a4
	E = 2
	goto b
an:
	a7 = a5 | 32
	if 5 < uint32(a7-97) {
		goto av
	}
	a8 = a7 - 87
	goto ao
ap:
	bc = ba | 32
	if 5 < uint32(bc-97) {
		goto au
	}
	bd = bc - 87
	goto aq
am:
	if base.B2i32(f == 7)|base.B2i32(0 <= j) != 0 {
		k = f
		l = i
		r = j
		ab = 1
		goto c
	}
	m.StepsLeft = h
	return 0
ai:
	base.MemoryCopy(m, ac-k<<1+14, ac, bh)
	goto aj
ak:
	bk = bi
	goto al
N:
	bC = ad
	bD = 1
	goto S
O:
	ae = F + bA*s
	goto P
Q:
	bB = 3
	goto R
T:
	bK = af
	bL = 1
	goto Y
U:
	ag = H + bI*t
	goto V
W:
	bJ = 3
	goto X
Z:
	bS = ah
	bT = 1
	goto ae
aa:
	ai = J + bQ*u
	goto ab
ac:
	bR = 3
	goto ad
af:
	if bV == 48 {
		b = e
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	bX = 48
	L = cz - bX
	v = 10
	bY = aj*v + bW - bX
	cA = base.B2i32(uint32(L) < uint32(v))
	if uint32(L) < uint32(v) {
		goto aw
	}
	ak = bY
ax:
	if 255 < uint32(ak) {
		b = e
		goto a
	}
	if uint32(L) < uint32(v) {
		goto ay
	}
	bZ = 2
az:
	b0 = bZ
	b1 = ak
	goto ag
aw:
	ak = L + bY*v
	goto ax
ay:
	bZ = 3
	goto az
}
func Fn6156(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var z, C, D, d, A, c, aJ, i, aK, k, E, aL, aM, s, R, S int32
	var T, U, V, l, t, F, u, W, X, Y, Z, g, aa, ab, aN, aO int32
	var aP, aQ, G, H, f, b, q, aR, aS, aT, ac, aU, ad, ae, aV, aW int32
	var B, v, n, I, aX, aY, w, af, ag, ah, ai, aj, o, x, J, y int32
	var ak, al, h, am, an, aZ, a0, a1, a2, K, L, j, N, ao, ap, aq int32
	var a3, O, ar, as, r, P, at, au, av, a4, Q, p, a5, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, a6, a7, aH, aI int32
	_, _, _, _, _, _, _ = aL, aO, aS, aV, aX, a0, a6
	if l0 == 0 {
		goto b
	}
	z = l0 - 8
	C = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	D = C & -8
	d = z + D
	if C&1 != 0 {
		f = D
		b = z
		goto a
	}
	if C&2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = z - A
	aJ = *(*int32)(unsafe.Add(a, _consts[256]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[257]))
	if aK != c {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[258])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
b:
	m.StepsLeft = e
	return
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&1 == 0 {
		goto b
	}
	if q&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q & -2
	*(*int32)(unsafe.Add(a, uint32(f+b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
j:
	if uint32(j) <= 255 {
		goto k
	}
	if uint32(j) <= 16777215 {
		goto l
	}
	r = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	P = r << 2
	at = *(*int32)(unsafe.Add(a, _consts[259]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto n
	}
	if r != 31 {
		goto o
	}
	av = 0
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[260])))
	Q = j << (uint(av) % 32)
	p = a4
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a5&-8 == j {
		goto r
	}
	aw = p + int32(uint32(Q)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		Q = Q << 1
		p = ax
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 24
	az = p
	aA = 8
s:
	aC = aA
	aD = b
	aE = ay
	aF = az
	aG = b
t:
	*(*int32)(unsafe.Add(a, uint32(aE+b))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aC+b))) = aG
	a6 = 28037180
	a7 = *(*int32)(unsafe.Add(a, _consts[261]))
	aH = a7 - 1
	if aH != 0 {
		goto u
	}
	aI = -1
v:
	*(*int32)(unsafe.Add(a, _consts[261])) = aI
	goto b
d:
	if s == 0 {
		f = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[260])))
	if aN == c {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c == aQ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
y:
	if g == 0 {
		f = i
		b = c
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 0 {
		goto A
	}
B:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H == 0 {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	f = i
	b = c
	goto a
C:
	g = 0
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	f = i
	b = c
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) <= 255 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S != 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto C
	}
	U = T
	V = c + 16
H:
	t = U
	u = V
	l = t
	F = u
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if W != 0 {
		t = W
		u = l + 20
		l = t
		F = u
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != 0 {
		t = X
		u = l + 16
		l = t
		F = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = l
	goto d
E:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != E {
		goto D
	}
	aL = 28037148
	aM = *(*int32)(unsafe.Add(a, _consts[262]))
	*(*int32)(unsafe.Add(a, _consts[262])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
	f = i
	b = c
	goto a
F:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	g = k
	goto d
G:
	U = S
	V = c + 20
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[260]))) = g
	if g != 0 {
		goto z
	}
	aO = 28037152
	aP = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, _consts[259])) = aP & base.I32_rotl(int32(-2), aa)
	f = i
	b = c
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(v+b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ae {
		j = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[258])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[260])))
	if aZ == d {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
K:
	if h == 0 {
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 0 {
		goto M
	}
N:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = h
	goto c
O:
	h = 0
	goto e
i:
	aR = *(*int32)(unsafe.Add(a, _consts[263]))
	if aR == d {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, _consts[257]))
	if ae == d {
		goto Q
	}
	v = q&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) <= 255 {
		goto R
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto O
	}
	ai = ah
	aj = d + 16
U:
	x = ai
	y = aj
	o = x
	J = y
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ak != 0 {
		x = ak
		y = o + 20
		o = x
		J = y
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 0 {
		x = al
		y = o + 16
		o = x
		J = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	h = o
	goto e
P:
	*(*int32)(unsafe.Add(a, _consts[263])) = b
	aS = 28037160
	aT = *(*int32)(unsafe.Add(a, _consts[264]))
	ac = aT + f
	*(*int32)(unsafe.Add(a, _consts[264])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[257]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[258])) = ad
	*(*int32)(unsafe.Add(a, _consts[257])) = ad
	m.StepsLeft = e
	return
Q:
	*(*int32)(unsafe.Add(a, _consts[257])) = b
	aV = 28037156
	aW = *(*int32)(unsafe.Add(a, _consts[258]))
	B = aW + f
	*(*int32)(unsafe.Add(a, _consts[258])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
	*(*int32)(unsafe.Add(a, uint32(B+b))) = B
	m.StepsLeft = e
	return
R:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
		*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
		goto c
	}
	aX = 28037148
	aY = *(*int32)(unsafe.Add(a, _consts[262]))
	*(*int32)(unsafe.Add(a, _consts[262])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
	goto c
S:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	h = n
	goto e
T:
	ai = ag
	aj = d + 20
	goto U
I:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[260]))) = h
	if h != 0 {
		goto L
	}
	a0 = 28037152
	a1 = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, _consts[259])) = a1 & base.I32_rotl(int32(-2), am)
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = h
	goto N
k:
	N = j & 248
	ao = N + 28037188
	ap = *(*int32)(unsafe.Add(a, _consts[262]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	O = a3
W:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	m.StepsLeft = e
	return
V:
	*(*int32)(unsafe.Add(a, _consts[262])) = int32(int64(aq) | int64(ap))
	O = ao
	goto W
l:
	ar = base.I32_clz(int32(uint32(j) >> 8))
	as = 1
	r = int32(uint32(j)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
	goto m
r:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	aC = 24
	aD = p
	aE = 8
	aF = aB
	aG = 0
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[260]))) = b
	*(*int32)(unsafe.Add(a, _consts[259])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 28037452
	aA = 8
	goto s
o:
	av = 25 - int32(uint32(r)>>1)
	goto p
u:
	aI = aH
	goto v
}
