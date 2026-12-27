package p44

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p38"
	"unsafe"
)

func Fn1866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, i, ar, bw, bx, as, L, by, f, bz, at, au, bA, av, N int32
	var bB, bC, bD, bE, aw, w, bF, j, bG, O, P, ax, x, bH, ay, az int32
	var bI, aA, Q, bJ, bK, bL, bM, aB, y, bN, bO, bP, bQ, p, R, S int32
	var T, aC, z, bR, aD, aE, bS, aF, U, bT, bU, bV, bW, aG, A, bX int32
	var aH, bY, aI, bZ, d, B, V, q, r, b0, b1, b2, aJ, b3, aK, aL int32
	var b4, aM, W, b5, b6, b7, b8, aN, C, b9, X, ca, cb, cc, s, Y int32
	var aO, aP, aQ, cd, ce, e, D, Z, cf, aa, ab, ac, aR, aS, aT, ad int32
	var aU, ae, cg, ch, aV, ci, cj, ck, aW, cl, cm, cn, aX, co, af, cp int32
	var aY, cq, aZ, k, E, cr, a0, a1, cs, a2, ag, ct, cu, cv, cw, a3 int32
	var F, cx, cy, cz, a4, cA, cB, a5, cC, G, ah, cD, cE, cF, t, ai int32
	var a6, a7, cG, cH, n, a8, cI, cJ, cK, cL, a9, cM, cN, cO, cP, cQ int32
	var aj, cR, cS, ba, bb, H, g, ak, bc, cT, cU, cV, I, bd, be, bf int32
	var bg, bh, cW, cX, cY, o, h, bi, cZ, c0, al, am, c1, bj, an, bk int32
	var J, K, c2, bl, c3, c4, bm, ao, bn, ap, bo, bp, c5, c6, c7, c8 int32
	var l, c9, da, u, bq, aq, db, br, dc, bs, bt, dd, de, bu, df int32
	var v, dg int64
	_, _ = cI, cZ
	bv = m.G0
	c = bv - 160
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto C
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bx&8 == 0 {
		goto D
	}
	as = 10
E:
	L = 0
	m.StepsLeft = b - 1
	Fn673(m, as, i, L, L, L)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
D:
	f = l0 + 48
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz != 7 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	switch bG {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	k = l0 - -64
	E = 1
	v = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != i {
		goto J
	}
	if v == 0 {
		goto K
	}
	if 33554432 <= uint64(v) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	a5 = 0
	m.StepsLeft = b - 1
	Fn4539(m, c+116, base.I32_wrap_i64(v), a5, a5)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	G = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != i {
		goto N
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	m.StepsLeft = b - 1
	cP = Fn4543(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cP
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ba = 0
	bb = ba
	H = ba
	g = cS
	ak = cR
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = c + 116
	if ak != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4598(m, c+116)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
C:
	ar = 1
	m.StepsLeft = b - 1
	Fn672(m, ar, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw == 0 {
		as = ar
		goto E
	}
a:
	m.StepsLeft = b
	return
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 10 {
		goto Q
	}
	av = f
	N = at
R:
	switch N {
	case 0:
		aw = 8599186
		goto n
	default:
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	}
	m.StepsLeft = b - 1
	bE = Fn668(m, N)
	a = m.M
	b = m.StepsLeft
	w = bE
g:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	m.StepsLeft = b - 1
	Fn679(m, 1, 8580129, c+80)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	N = bA
	goto R
n:
	w = aw
	goto g
T:
	aw = 8641412
	goto n
S:
	w = 8654103
	goto g
U:
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	w = bD + 16
	goto g
H:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = bP
	R = bQ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto W
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if aH == 6 {
		goto X
	}
	if aH != 0 {
		goto Y
	}
	p = p + (bO<<1&8 ^ 24)
	R = R - 1
	goto V
G:
	O = 1
	P = f
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == i {
		goto aa
	}
	ax = O + 1
	x = P + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(P+24))))
	if bH == 7 {
		O = ax
		P = x
		goto Z
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ay == 10 {
		goto ab
	}
	aA = x
	Q = ay
ac:
	switch Q {
	case 0:
		aB = 8599186
		goto o
	default:
	case 2:
		goto ad
	case 3:
		goto ae
	case 8:
		goto af
	}
	m.StepsLeft = b - 1
	bM = Fn668(m, Q)
	a = m.M
	b = m.StepsLeft
	y = bM
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	m.StepsLeft = b - 1
	Fn679(m, ax, 8580129, c+32)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
ab:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	aA = az + 8
	Q = bI
	goto ac
o:
	y = aB
	goto h
ae:
	aB = 8641412
	goto o
ad:
	y = 8654103
	goto h
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	y = bL + 16
	goto h
p:
	V = 0
	q = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != i {
		goto ah
	}
	if d == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cm&64 != 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
i:
	if V != 0 {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	if aY&65280 == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cq + 1
	goto b
Y:
	m.StepsLeft = b - 1
	aI = Fn4707(m, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = aI
	B = aI
	goto p
X:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	d = 0
	B = bY
	goto p
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
W:
	S = 1
	T = f
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == i {
		goto aj
	}
	aC = S + 1
	z = T + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T+24))))
	if bR == 7 {
		S = aC
		T = z
		goto ak
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD == 10 {
		goto al
	}
	aF = z
	U = aD
am:
	switch U {
	case 0:
		aG = 8599186
		goto q
	default:
	case 2:
		goto an
	case 3:
		goto ao
	case 8:
		goto ap
	}
	m.StepsLeft = b - 1
	bW = Fn668(m, U)
	a = m.M
	b = m.StepsLeft
	A = bW
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.StepsLeft = b - 1
	Fn679(m, aC, 8580129, c+48)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
al:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	aF = aE + 8
	U = bS
	goto am
q:
	A = aG
	goto j
ao:
	aG = 8641412
	goto q
an:
	A = 8654103
	goto j
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	A = bV + 16
	goto j
r:
	V = aZ
	q = q + 1
	goto ag
c:
	aZ = 1
	goto r
ah:
	r = f + q<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b0 != 7 {
		goto aq
	}
	if V != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+20))
	s = cb
	Y = cc
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if Y == aO {
		aZ = aO
		goto r
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aP != 6 {
		goto as
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	e = 0
	D = ce
at:
	if B != D {
		goto au
	}
av:
	if e == 0 {
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cg&64 != 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = ch - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
aq:
	if d == 0 {
		goto k
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b1&64 != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aK == 10 {
		goto aw
	}
	aM = r
	W = aK
ax:
	switch W {
	case 0:
		aN = 8599186
		goto s
	default:
	case 2:
		goto ay
	case 3:
		goto az
	case 8:
		goto aA
	}
	m.StepsLeft = b - 1
	b8 = Fn668(m, W)
	a = m.M
	b = m.StepsLeft
	C = b8
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	m.StepsLeft = b - 1
	Fn679(m, q+1, 8580129, c - -64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aw:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	aM = aL + 8
	W = b4
	goto ax
s:
	C = aN
	goto l
az:
	aN = 8641412
	goto s
ay:
	C = 8654103
	goto l
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	C = b7 + 16
	goto l
d:
	s = s + (ca<<1&8 ^ 24)
	Y = Y - 1
	goto ar
t:
	if e == 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cj&64 != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = ck - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
as:
	if aP == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn4707(m, s)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = aQ
	D = aQ
	goto at
au:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if Z != cf {
		goto t
	}
	aa = 0
	if Z == aa {
		ae = aa
		goto u
	}
	ab = B + 16
	ac = D + 16
	aR = Z
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aS == aT {
		goto aC
	}
	ae = aS - aT
u:
	if ae != 0 {
		goto t
	}
	goto av
aC:
	ad = 1
	aU = aR - ad
	if aU != 0 {
		ab = ab + ad
		ac = ac + ad
		aR = aU
		goto aB
	}
	ae = aa
	goto u
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
J:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if cr == 7 {
		cy = *(*int32)(unsafe.Add(a, uint32(k)))
		dg = int64(*(*uint32)(unsafe.Add(a, uint32(cy)+24)))
		k = k + 16
		E = E + 1
		v = v + dg
		goto I
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 10 {
		goto aD
	}
	a2 = k
	ag = a0
aE:
	switch ag {
	case 0:
		a3 = 8599186
		goto v
	default:
	case 2:
		goto aF
	case 3:
		goto aG
	case 8:
		goto aH
	}
	m.StepsLeft = b - 1
	cw = Fn668(m, ag)
	a = m.M
	b = m.StepsLeft
	F = cw
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	m.StepsLeft = b - 1
	Fn679(m, E+1, 8580129, c+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	ag = cs
	goto aE
v:
	F = a3
	goto m
aG:
	a3 = 8641412
	goto v
aF:
	F = 8654103
	goto m
aH:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	F = cv + 16
	goto m
K:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if a4&65280 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cA + 1
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 33554432
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8417413, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
N:
	ah = *(*int32)(unsafe.Add(a, uint32(f+G<<4)))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	t = cE
	ai = cF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aJ
	}
	G = G + 1
	goto M
e:
	t = t + (cD<<1&8 ^ 24)
	ai = ai - 1
	goto aI
w:
	m.StepsLeft = b - 1
	cI = Fn4571(m, c+116, a8, c+96)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cK&64 != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto e
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	n = 0
	a8 = cH
	goto w
aJ:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if a6 == 6 {
		goto aK
	}
	if a6 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn4707(m, t)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	n = a7
	a8 = a7
	goto w
f:
	bb = I
	H = bd
	g = bf
	ak = ak - 1
	goto O
x:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bi == 0 {
		goto aL
	}
	al = bi
aM:
	am = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(am+(c1|al)<<2)))
	if bj == -1 {
		goto y
	}
	an = bj + am
	bk = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bk == h {
		ap = an
		goto z
	}
	J = an
	K = bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if base.B2i32(K == 0)|base.B2i32(c2 != al) != 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bl != c3 {
		goto A
	}
	m.StepsLeft = b - 1
	c4 = Fn18572(m, K+16, h+16, bl)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		ap = J
		goto z
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bm == -1 {
		goto y
	}
	ao = bm + am
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bn != h {
		J = ao
		K = bn
		goto aN
	}
	ap = ao
z:
	bo = ap
aO:
	if bo == 0 {
		goto aP
	}
aQ:
	if o == 0 {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dd&64 != 0 {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	bu = de - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4966(m, o)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto f
aR:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 0
	h = cY
	goto x
P:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if cT&4 != 0 {
		goto aS
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = cU
	bd = H
	be = cV
	bf = g + 24
aT:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bg == 6 {
		goto aR
	}
	if bg == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn4707(m, g)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	o = bh
	h = bh
	goto x
aS:
	I = bb
	bd = H + 1
	be = H
	bf = g + 16
	goto aT
aL:
	m.StepsLeft = b - 1
	cZ = Fn4520(m, h)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = c0
	goto aM
y:
	bo = 0
	goto aO
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	c7 = Fn4585(m, bp, be, g)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	l = c7
aV:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if c9 == 0 {
		goto B
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(da != 10)|base.B2i32(bq != 1) == 0 {
		goto aW
	}
	bs = bq
	bt = u
aX:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
B:
	goto aQ
aU:
	m.StepsLeft = b - 1
	c5 = Fn4574(m, bp, I, g)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	l = c5
	goto aV
aW:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if br&65280 == 0 {
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	bs = dc
	bt = aq
	goto aX
}
func Fn4494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, c, y, e, i, ah, n, o, p, ai, z, A, B, aj, f int32
	var ak, al, am, an, ao, C, D, E, g, q, F, ap, aq, G, r, j int32
	var k, ar, as, H, I, at, J, K, h, L, au, av, aw, ax, N, s int32
	var ay, O, az, aA, P, aB, aC, aD, aE, aF, aG, aH, aI, aJ, Q, aK int32
	var aL, aM, aN, R, aO, aP, t, aQ, aR, S, aS, aT, T, aU, U, V int32
	var aV, W, aW, X, u, v, Y, Z, aX, aY, w, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var x, aa, bk, ab, bl, bm int32
	var l, bn, bo, ac, bp, ad, ae, af, bq, br, bs int64
	_, _, _, _, _, _ = ai, aQ, aS, aX, aZ, a0
	d = 0
	l = 0
	ag = m.G0
	c = ag - 112
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if y != 0 {
		goto n
	}
	e = l0 & 30719
	i = l0 & 4437
	if i == 0 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o != 0 {
		goto p
	}
	if n&1 == 0 {
		j = d
		k = d
		goto e
	}
h:
	m.StepsLeft = b - 1
	f = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if al&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if an&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = D + 1
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(g) < uint32(E) {
		goto u
	}
	G = C
	r = D
v:
	*(*int32)(unsafe.Add(a, uint32(G+r<<2))) = f
	*(*int32)(unsafe.Add(a, _consts[2])) = E
	if i == 0 {
		goto c
	}
	j = r
	k = g
e:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if ar == 1 {
		goto w
	}
x:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = H
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if I == H {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	if at == 2 {
		goto i
	}
	if i == 0 {
		goto b
	}
	J = 13689600
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == K {
		s = K
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L != 0 {
		goto z
	}
A:
	J = h + 32
	goto y
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = y + 1
	goto c
o:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ah != 0 {
		goto h
	}
	j = d
	k = d
	goto e
p:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(p)
	ai = 13689784
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = p
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	Fn4495(m, o, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = B
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	*(*int32)(unsafe.Add(a, _consts[2])) = o
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[9])) = z
	if n&1 != 0 {
		goto h
	}
	j = z
	k = A
	goto e
a:
	m.StepsLeft = b
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am + 1
	goto r
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 1
	goto t
u:
	if g != 0 {
		goto B
	}
	q = 2
C:
	m.StepsLeft = b - 1
	F = Fn5015(m, C, q<<2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = q
	*(*int32)(unsafe.Add(a, _consts[3])) = F
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	G = F
	r = aq
	goto v
B:
	q = int32(uint32(g)>>1) + g
	goto C
w:
	m.StepsLeft = b - 1
	Fn4682(m, 13689552)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
b:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if aD == 1 {
		goto D
	}
E:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if aF == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	if aG&e == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	if aH == 0 {
		goto F
	}
k:
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	if e != 4 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	if x == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aa == 0 {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bk == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+24)))
	if bl != 73 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bm == 1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[15])) = 255
	goto c
i:
	if i == 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if az&1 == 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if aA&1 == 0 {
		goto b
	}
	P = 0
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	m.StepsLeft = b - 1
	Fn492(m, 13689552, P, aB<<1&2, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn502(m, I, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = O
	if s == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	goto b
G:
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+24)))
	if ax == 149 {
		goto H
	}
	N = 0
I:
	s = N
	goto j
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if au != 1 {
		goto G
	}
	goto A
H:
	N = av
	goto I
D:
	m.StepsLeft = b - 1
	Fn151(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
F:
	if base.I32_popcnt(e) != 1 {
		goto l
	}
	Q = base.I32_ctz(e)
	if base.B2i32(7 < uint32(Q))|base.B2i32(int32(1)<<(uint(Q)%32)&245 == 0) != 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aM&64 == 0 {
		goto J
	}
	R = 6
K:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = R
	if l1 == 0 {
		t = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aO&64 != 0 {
		t = 6
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + 1
	t = 262
m:
	aQ = 13689800
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aR
	bn = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	S = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if S != 1 {
		goto L
	}
	aS = 13688856
	aT = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	if T != 0 {
		goto M
	}
	U = d
	ac = l
N:
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	if V != 0 {
		goto O
	}
	W = d
	ad = l
P:
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(aW)
	X = aT
	u = V
	v = T
	Y = U
	Z = W
	ae = ac
	af = ad
Q:
	aX = 13690532
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(w)
	aZ = 13690536
	bq = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, _consts[2])) = 0
	a0 = 13690544
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	m.StepsLeft = b - 1
	a2 = Fn3237(m, w, c+16, c+32, 4, c+48)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(aY)
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[2])) = br
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[3])) = a4
	if a2 == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a9 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	if S != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn4682(m, c+80)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c - -64)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if bh == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+16)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN + 1
	R = 262
	goto K
L:
	X = 0
	u = j
	v = k
	Y = d
	Z = d
	ae = l
	af = l
	goto Q
M:
	bo = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	*(*int64)(unsafe.Add(a, _consts[22])) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[26]))
	U = aU
	ac = bo
	goto N
O:
	bp = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	*(*int64)(unsafe.Add(a, _consts[23])) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	W = aV
	ad = bp
	goto P
R:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	switch a5 {
	case 0:
		goto g
	default:
	case 2:
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn4682(m, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto g
V:
	a6 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto W
S:
	*(*int32)(unsafe.Add(a, _consts[21])) = X
	if v != 0 {
		goto X
	}
Y:
	if u != 0 {
		goto Z
	}
aa:
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(be)
	goto T
X:
	m.StepsLeft = b - 1
	Fn420(m, 13688840)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[24])) = ae
	*(*int32)(unsafe.Add(a, _consts[22])) = v
	*(*int32)(unsafe.Add(a, _consts[26])) = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn420(m, 13689132)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[27])) = af
	*(*int32)(unsafe.Add(a, _consts[23])) = u
	*(*int32)(unsafe.Add(a, _consts[29])) = Z
	goto aa
U:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, _consts[11])) = bi
	bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[19])) = bs
	goto f
}
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn5014(m, r&-8+24)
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
	Fn4665(m, aN)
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
	Fn4966(m, d)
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
	Fn4966(m, o)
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
	ae = Fn4704(m, v)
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
	Fn4966(m, g)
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
	E = Fn4704(m, k)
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
	Fn4665(m, ak)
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
	Fn4681(m, p)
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
	Fn4665(m, ar)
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
	Fn4681(m, q)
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
	Fn4966(m, d)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
o:
	ay = 0
	m.StepsLeft = b - 1
	Fn4505(m, ay, 8413990, ay)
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
	A = Fn5019(m, d, 1, r, 24)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
x:
	m.StepsLeft = b - 1
	x = Fn5014(m, r&-8+24)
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
	Fn4665(m, aC)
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
	Fn4681(m, s)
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
	Fn4681(m, t)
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
func Fn5094(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bx, X, s, e, by, d, bz, ay, C, bA, D, bB, bC, az, aA int32
	var Y, bD, bE, aB, bF, E, aC, Z, aD, aE, bG, F, aF, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, aa, aG, bP, ab, aH, bQ, bR, aI, bS, bT, c int32
	var aJ, bU, aK, G, aL, ac, H, t, bV, aM, bW, bX, aN, bY, bZ, b0 int32
	var b1, aO, b2, h, ad, aP, ae, j, b3, I, f, af, b4, ag, aQ, u int32
	var v, b5, J, b6, ah, K, b7, aR, b8, b9, aS, ca, k, cb, aT, aU int32
	var ai, aj, aV, cc, aW, aX, cd, ce, L, aY, cf, l, n, aZ, o, w int32
	var N, cg, ak, a0, al, am, O, a1, a2, g, a3, ch, ci, a4, cj, ck int32
	var cl, a5, cm, an, a6, P, cn, co, cp, a7, i, x, a8, a9, ba, p int32
	var bb, bc, bd, be, bf, ao, bg, ap, bh, bi, bj, y, q, aq, ar, bk int32
	var Q, as, bl, cq, z, bm, A, bn, cr, cs, R, ct, r, bo, S, at int32
	var bp, au, cu, bq, T, br, U, bs, av, V, B, cv, bt, cw, cx, bu int32
	var cy, cz, cA, cB, bv, cC, W, aw, bw int32
	ax = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bx == ax {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if X <= 0 {
		N = X
		goto g
	}
	s = ax
	e = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(by+s<<2)))
	if d == 0 {
		c = e
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bz != 1 {
		c = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ay - 2 {
	case 0, 3:
		c = e
		goto a
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if bA != 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if base.B2i32(D < 0)|base.B2i32(s == D) != 0 {
		c = e
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(ay == 1)|base.B2i32(0 <= bB) != 0 {
		c = e
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 <= bC {
		c = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if az <= 0 {
		goto m
	}
	aA = az
	Y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aB = 2
	bF = *(*int32)(unsafe.Add(a, uint32(bE+Y<<(uint(aB)%32))))
	E = *(*int32)(unsafe.Add(a, uint32(bD+bF<<(uint(aB)%32))))
	aC = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if 0 < aC {
		goto v
	}
	ab = aA
w:
	aH = Y + 1
	if aH < ab {
		aA = ab
		Y = aH
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ != 2 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = 2
	bS = *(*int32)(unsafe.Add(a, uint32(bR+D<<(uint(aI)%32))))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aI
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = bT
a:
	aJ = s + 1
	if aJ < c {
		s = aJ
		e = c
		goto t
	}
	if c <= 0 {
		N = c
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aK = 0
	G = aK
	aL = aK
	ac = c
	H = bU
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if t == 0 {
		h = ac
		ad = H
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if bV != 5 {
		h = ac
		ad = H
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aM != 0 {
		goto y
	}
z:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if aN != 0 {
		goto A
	}
B:
	b0 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[b0].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(aO+G))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = b2
	ad = aO
n:
	aP = aL + 1
	if aP < h {
		G = G + 4
		aL = aP
		ac = h
		H = ad
		goto x
	}
	if h <= 0 {
		N = h
		goto g
	}
	ae = h
	j = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = ae - 1
	f = *(*int32)(unsafe.Add(a, uint32(b3+I<<2)))
	if f == 0 {
		o = j
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if af == 0 {
		goto D
	}
	if af <= 0 {
		o = j
		goto d
	}
	ag = 8
	aQ = 0
	u = af
	v = j
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	J = b5 + ag
	b6 = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b6 != 0 {
		l = u
		n = v
		goto e
	}
	ah = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(ah)))
	if K < 0 {
		l = u
		n = v
		goto e
	}
	if I == K {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if 0 <= b7 {
		l = u
		n = v
		goto e
	}
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ah))) = -2
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn5099(m, l0, I, K, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aS = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(ca+K<<2)))
	if k == aS {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cb) < 2 {
		goto h
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aU <= aT {
		goto h
	}
	ai = 4
	aj = aU
	aV = aS
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aW = cc + ai
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX < 0 {
		L = aj
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	if cd != 0 {
		L = aj
		goto o
	}
	m.StepsLeft = b - 1
	Fn5100(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(k)+24))
	L = ce
o:
	aY = aV + 1
	if aY < L {
		ai = ai + 20
		aj = L
		aV = aY
		goto G
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = cf
	n = aR
e:
	aZ = aQ + 1
	if aZ < l {
		ag = ag + 20
		aQ = aZ
		u = l
		v = n
		goto E
	}
	o = n
d:
	if 1 < ae {
		ae = I
		j = o
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o != 0 {
		goto H
	}
	N = w
g:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = N
	x = cg
I:
	a8 = 0
	if i <= a8 {
		y = i
		q = x
		aq = a8
		goto p
	}
	a9 = i & 3
	ba = 0
	if 4 <= uint32(i) {
		goto J
	}
	bg = ba
K:
	ap = x + bg<<2
	bh = a9
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bi != 0 {
		goto M
	}
N:
	bj = bh - 1
	if bj != 0 {
		ap = ap + 4
		bh = bj
		goto L
	}
O:
	y = i
	q = x
	aq = 1
p:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if ar == 0 {
		goto q
	}
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bk
	Q = ar
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 2
	as = 0
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if as < bl {
		goto Q
	}
	S = as
R:
	if S != 0 {
		goto S
	}
	if y < 2 {
		T = S
		goto i
	}
	at = q + 4
	bp = y - bk
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 0 {
		goto U
	}
V:
	bq = bp - 1
	if bq != 0 {
		at = at + 4
		bp = bq
		goto T
	}
q:
	if aq == 0 {
		goto l
	}
	br = 0
	U = br
	bs = br
	av = y
	V = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+V)))
	if B == 0 {
		W = av
		aw = V
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cv != 0 {
		W = av
		aw = V
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if bt != 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if bu != 0 {
		goto Z
	}
s:
	cA = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(bv+U))) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = cC
	aw = bv
r:
	bw = bs + 1
	if bw < W {
		U = U + 4
		bs = bw
		av = W
		V = aw
		goto W
	}
l:
	m.StepsLeft = b
	return
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = 0
	if w <= a0 {
		y = w
		q = ak
		aq = a0
		goto p
	}
	al = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if am == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if O <= 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+28))
	a2 = 0
	if O != 1 {
		goto ab
	}
	a6 = a2
ac:
	P = a1 + a6*20
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if cn != 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 0 <= co {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if cp < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = -1
c:
	a7 = al + 1
	if a7 != w {
		al = a7
		goto aa
	}
	i = w
	x = ak
	goto I
v:
	Z = 12
	aD = 0
	aE = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)+28))
	F = bG + Z
	aF = F - 8
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if s == bH {
		goto ae
	}
	aa = aE
af:
	aG = aD + 1
	if aG < aa {
		Z = Z + 20
		aD = aG
		aE = aa
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = bP
	goto w
ae:
	*(*int32)(unsafe.Add(a, uint32(aF))) = -1
	bI = *(*int32)(unsafe.Add(a, uint32(F-12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+D<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(F-4)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn5098(m, l0, E, bI, bK, bL, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(E)+24))
		aa = bO
		goto af
	}
b:
	m.StepsLeft = b
	return
y:
	bW = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto z
A:
	bY = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto B
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b4 == 2 {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	o = j
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(ah))) = -1
	l = u
	n = v
	goto e
ab:
	g = a1
	a3 = a2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if ch != 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if 0 <= ci {
		goto j
	}
	a4 = g + 4
	cj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cj < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = -1
j:
	ck = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if ck != 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if 0 <= cl {
		goto k
	}
	a5 = g + 24
	cm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cm < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = -1
k:
	an = a3 + 2
	if O&2147483646 != an {
		g = g + 40
		a3 = an
		goto ag
	}
	if O&1 == 0 {
		goto c
	}
	a6 = an
	goto ac
J:
	p = x
	bb = ba
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if bc != 0 {
		goto ai
	}
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bd != 0 {
		goto ak
	}
al:
	be = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if be != 0 {
		goto am
	}
an:
	bf = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bf != 0 {
		goto ao
	}
ap:
	ao = bb + 4
	if i&2147483644 != ao {
		p = p + 16
		bb = ao
		goto ah
	}
	if a9 == 0 {
		goto O
	}
	bg = ao
	goto K
ai:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 0
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 0
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 0
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 0
	goto ap
M:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 0
	goto N
Q:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	z = cq
	bm = bl
	A = as
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bn < 0 {
		r = A
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr == 0 {
		goto ar
	}
as:
	R = *(*int32)(unsafe.Add(a, uint32(q+bn<<2)))
	if R == 0 {
		r = A
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ct != 0 {
		r = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1
	r = R
f:
	bo = bm - 1
	if bo != 0 {
		z = z + 20
		bm = bo
		A = r
		goto aq
	}
	S = r
	goto R
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cs < 0 {
		r = A
		goto f
	}
	goto as
i:
	if T != 0 {
		Q = T
		goto P
	}
	goto q
S:
	T = S
	goto i
U:
	cu = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cu == 1 {
		T = au
		goto i
	}
	goto V
X:
	cw = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto Y
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	m.T0[cy].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ae, D, E, a0, q, t, h, r, af, ag, e, ah, s, u, ai int32
	var L, aj, ak, al, am, an, ao, N, ap, aq, ar, as, at, a1, x, y int32
	var z, a2, a3, O, au, F, a4, P, av, aw, ax, ay, a5, az, Q, aA int32
	var aB, aC, a6, G, aD, j, a7, aE, R, S, a8, T, aF, U, a9, A int32
	var ba, bb, bc, bd, be, V, aG, H, aH, bf, W, bg, aI, bh, X, B int32
	var bi, w, aJ, aK, bj, aL, Y, I, Z, v, bk, aa, C, bl, ab, J int32
	var aM, bm, l, k, n, o, g, aN, bn, bo, bp, bq, aO, aP, br, i int32
	var bs, aQ, bt, aR, aS, aT, bu, K, bv, bw, bx, by, ac, aU, bz, bA int32
	var p, aV, bB, ad, aW, aX, f, aY, bC, bD, aZ, d int32
	_, _, _ = a0, a3, bm
	c = 0
	if l0 == l1 {
		goto h
	}
	ae = 0
	if base.B2i32(l0 == ae)|base.B2i32(l1 == ae) != 0 {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 6 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 6 {
		goto h
	}
	a0 = base.B2i32(uint32(E) < uint32(D))
	if uint32(E) < uint32(D) {
		goto r
	}
	q = l0
s:
	t = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(E) < uint32(D) {
		goto t
	}
	h = l1
u:
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = 1
	ag = 6
	if base.B2i32(t == r)|base.B2i32(uint32(t-af) < uint32(ag))|base.B2i32(uint32(r-af) < uint32(ag)) != 0 {
		goto c
	}
	if uint32(r) < uint32(t) {
		goto v
	}
	e = r
w:
	if uint32(t) < uint32(r) {
		goto x
	}
	ah = r
y:
	switch ah - 7 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 4:
		goto B
	case 6:
		goto C
	case 8:
		goto D
	case 93:
		goto E
	case 94, 95, 96, 97, 98, 100, 101, 102, 104, 105, 106, 108, 109, 110, 111, 112, 113, 114, 116, 117, 118, 120, 121, 122, 123, 125, 126, 127, 128:
		d = c
		goto a
	case 99:
		goto F
	case 103:
		goto G
	case 107:
		goto H
	case 115:
		goto I
	case 119:
		goto J
	case 124:
		goto K
	}
c:
	switch t - 2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
h:
	d = 1
a:
	m.StepsLeft = b
	return d
r:
	q = l1
	goto s
t:
	h = l0
	goto u
v:
	e = t
	goto w
I:
	if 125 < uint32(e) {
		d = c
		goto a
	}
	goto c
K:
	if uint32(e) < 136 {
		goto c
	}
	d = c
	goto a
J:
	if uint32(e) < 131 {
		goto c
	}
	d = c
	goto a
H:
	if uint32(e) < 122 {
		goto c
	}
	d = c
	goto a
G:
	if uint32(e) < 114 {
		goto c
	}
	d = c
	goto a
F:
	if uint32(e) < 110 {
		goto c
	}
	d = c
	goto a
E:
	if uint32(e) < 106 {
		goto c
	}
	d = c
	goto a
D:
	if base.B2i32(uint32(e-114) < 22)|base.B2i32(uint32(e-106) < 4) != 0 {
		d = c
		goto a
	}
	if e != 14 {
		goto c
	}
	d = c
	goto a
C:
	switch e - 14 {
	case 0, 1, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121:
		d = c
		goto a
	default:
		goto c
	}
B:
	if base.B2i32(uint32(e-114) < 22)|base.B2i32(uint32(e-106) < 4) != 0 {
		d = c
		goto a
	}
	if e != 12 {
		goto c
	}
	d = c
	goto a
A:
	if uint32(e-106) < 30 {
		d = c
		goto a
	}
	if e != 10 {
		goto c
	}
	d = c
	goto a
z:
	if base.B2i32(uint32(e-100) < 22)|base.B2i32(uint32(e-126) < 5) != 0 {
		d = c
		goto a
	}
	if e != 8 {
		goto c
	}
	d = c
	goto a
x:
	ah = t
	goto y
b:
	aY = 0
	bC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bC == bD {
		goto O
	}
	aZ = base.B2i32(f == aY)
P:
	if aZ == 0 {
		d = aY
		goto a
	}
	goto h
M:
	if r != 3 {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if aK <= 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aL = aK
	Y = 0
	I = bj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < I {
		goto T
	}
	ad = aL
	aW = I
U:
	aX = Y + 1
	if aX < ad {
		aL = ad
		Y = aX
		I = aW
		goto S
	}
	f = 0
	goto b
L:
	j = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if r == 2 {
		goto V
	}
	aE = 0
	if j <= 255 {
		goto W
	}
	if base.B2i32(uint32(j) < 55296)|base.B2i32(uint32(j-57344) < 8190)|base.B2i32(uint32(j-65536) <= 1048575) != 0 {
		goto j
	}
	w = -1
i:
	if w < 0 {
		goto X
	}
	aJ = w
Y:
	f = aJ
	goto b
N:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if l2 == 0 {
		goto Z
	}
	if u == 0 {
		goto m
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ai == 0 {
		goto m
	}
	L = u
	aj = ai
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 124 == aj {
		goto ab
	}
	ak = L + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al != 0 {
		L = ak
		aj = al
		goto aa
	}
m:
	am = 0
ac:
	an = 0
	if s == an {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao == 0 {
		goto n
	}
	N = s
	ap = ao
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 124 == ap {
		goto ae
	}
	aq = N + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar != 0 {
		N = aq
		ap = ar
		goto ad
	}
n:
	as = 0
af:
	if base.B2i32(am != an) == base.B2i32(as == 0) {
		d = c
		goto a
	}
	if u == s {
		goto ag
	}
	at = 0
	if base.B2i32(u == at)|base.B2i32(s == at) != 0 {
		G = c
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x = u
	y = s
	z = a1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a2 != z {
		goto ai
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	az = x
	Q = a5
	aA = y + 1
aj:
	aB = az + 1
	if Q != 0 {
		x = aB
		y = aA
		z = Q
		goto ah
	}
	aC = aB
ak:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	G = base.B2i32(a6 == 0)
k:
	aD = G
al:
	f = aD
	goto b
Z:
	f = base.B2i32(u != s)
	goto b
ab:
	am = L
	goto ac
ae:
	as = N
	goto af
ag:
	aD = 1
	goto al
ai:
	a3 = base.B2i32(z == 42)
	if z == 42 {
		goto am
	}
	O = y
an:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if au == 0 {
		G = c
		goto k
	}
	if z == 42 {
		goto ao
	}
	F = x
ap:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a4 != 42 {
		G = c
		goto k
	}
	P = O
	av = au
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 124
	if av == aw {
		az = F
		Q = aw
		aA = P
		goto aj
	}
	ax = P + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay != 0 {
		P = ax
		av = ay
		goto aq
	}
	aC = F + 1
	goto ak
am:
	O = x
	goto an
ao:
	F = y
	goto ap
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	f = base.B2i32(j == a7)
	goto b
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+32))
	w = base.B2i32(j == bi)
	goto i
g:
	w = B
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(R-100) < 37 {
		goto o
	}
	switch R - 1 {
	case 0, 3, 4:
		B = -1
		goto g
	case 1:
		goto ar
	case 2:
		goto as
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto o
	default:
		X = aE
	}
p:
	B = X
	goto g
W:
	if 31 < j {
		goto j
	}
	if base.B2i32(int32(1)<<(uint(j)%32)&9728 == 0)|base.B2i32(13 < uint32(j)) != 0 {
		B = -1
		goto g
	}
	goto j
o:
	W = 0
	bg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	aI = Fn5135(m, R, j, W, W, bg)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bh == W {
		X = aI
		goto p
	}
	X = base.B2i32(aI == 0)
	goto p
as:
	S = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if a8 <= S {
		B = S
		goto g
	}
	T = S
	aF = 0
	U = aE
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	A = *(*int32)(unsafe.Add(a, uint32(a9+U)))
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	bb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	be = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	V = Fn5135(m, bb, j, bc, bd, be)
	a = m.M
	b = m.StepsLeft
	switch ba {
	case 0:
		goto au
	default:
	case 2:
		goto av
	}
	if V == 0 {
		H = 1
		goto l
	}
	w = 0
	goto i
aw:
	B = H
	goto g
l:
	aH = aF + 1
	bf = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aH < bf {
		T = H
		aF = aH
		U = U + 4
		goto at
	}
	goto aw
au:
	if V != 0 {
		goto ax
	}
	aG = T
ay:
	H = aG
	goto l
av:
	if V == 0 {
		H = T
		goto l
	}
	w = 0
	goto i
ax:
	aG = 1
	goto ay
X:
	aJ = 1
	goto Y
Q:
	f = 1
	goto b
R:
	f = 0
	goto b
T:
	Z = 0
	v = I
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(bk+Y<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if base.B2i32(C == 3)|base.B2i32(C&-2 == 4) != 0 {
		p = v
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(bl+Z<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aM = 3
	if uint32(J-aM) < uint32(aM) {
		p = v
		goto f
	}
	bm = base.B2i32(uint32(J) < uint32(C))
	if uint32(J) < uint32(C) {
		goto aA
	}
	l = ab
aB:
	k = 1
	if uint32(J) < uint32(C) {
		goto aC
	}
	n = aa
aD:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 6 {
		i = k
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if g == 6 {
		i = k
		goto d
	}
	aN = 1
	if base.B2i32(o == aN)|base.B2i32(g == aN) != 0 {
		p = v
		goto f
	}
	if g == o {
		goto aE
	}
	if o != 2 {
		goto aF
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if br == 0 {
		goto aG
	}
	if aP != 0 {
		goto q
	}
aH:
	aR = 0
	aS = 1
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bu < aT {
		p = v
		goto f
	}
	K = aT
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	ac = Fn5135(m, bv, K, bw, bx, by)
	a = m.M
	b = m.StepsLeft
	if 0 <= ac {
		goto aK
	}
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+52))
	p = bA
f:
	aV = Z + 1
	if aV < p {
		Z = aV
		v = p
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+52))
	ad = bB
	aW = p
	goto U
aA:
	l = aa
	goto aB
q:
	aR = 1
	aS = 0
	goto aI
d:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(bs == aQ) != base.B2i32(bt == aQ) {
		goto aM
	}
	if i == 0 {
		p = v
		goto f
	}
	f = 1
	goto b
aC:
	n = ab
	goto aD
e:
	i = 0
	goto d
aE:
	if o != 2 {
		i = k
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bn < bo {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i = base.B2i32(bq <= bp)
	goto d
aN:
	switch o - 100 {
	case 0:
		goto aO
	default:
	case 6:
		goto aP
	case 10:
		goto aQ
	case 14:
		goto aR
	case 22:
		goto aS
	case 26:
		goto aT
	case 31:
		goto aU
	}
	if 135 < uint32(g) {
		f = k
		goto b
	}
	goto e
aV:
	if g == 16 {
		goto e
	}
	f = k
	goto b
aW:
	if g == 14 {
		goto e
	}
	f = k
	goto b
aX:
	if g == 12 {
		goto e
	}
	f = k
	goto b
aY:
	if g == 10 {
		goto e
	}
	f = k
	goto b
aZ:
	if g == 8 {
		goto e
	}
	f = k
	goto b
aF:
	aO = 136
	if base.B2i32(o == aO)|base.B2i32(g == aO) != 0 {
		f = k
		goto b
	}
	if base.B2i32(99 < uint32(g))&base.B2i32(100 <= uint32(o)) != 0 {
		goto aN
	}
	switch o - 7 {
	case 0:
		goto aZ
	default:
		f = k
		goto b
	case 2:
		goto aY
	case 4:
		goto aX
	case 6:
		goto aW
	case 8:
		goto aV
	}
aG:
	if aP != 0 {
		goto aH
	}
	goto q
aU:
	i = base.B2i32(uint32(g-132) < 3)
	goto d
aT:
	i = base.B2i32(uint32(g-127) < 4)
	goto d
aS:
	i = base.B2i32(uint32(g-123) < 3)
	goto d
aR:
	i = base.B2i32(uint32(g-115) < 7)
	goto d
aQ:
	i = base.B2i32(uint32(g-111) < 3)
	goto d
aP:
	i = base.B2i32(uint32(g-107) < 3)
	goto d
aO:
	i = base.B2i32(uint32(g-101) < 5)
	goto d
aM:
	if i != 0 {
		p = v
		goto f
	}
	f = 1
	goto b
aK:
	aU = 1
	if aS&base.B2i32(ac == 0)|aR&base.B2i32(ac == aU) != 0 {
		f = aU
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.B2i32(bz <= K) == 0 {
		K = K + 1
		goto aJ
	}
	goto aL
O:
	aZ = f
	goto P
}
func Fn5129(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, f, g, J, D, ah, d, ai, v, aj, ak, al, E, am, an, ao int32
	var K, L, N, n, ap, aq, w, ar, i, O, as, P, Q, R, o, at int32
	var au, x, av, aw, F, ax, S, T, U, p, ay, az, y, aA, V, aB int32
	var W, X, Y, q, aC, aD, z, aE, aF, Z, G, aG, aa, ab, ac, r int32
	var aH, aI, A, aJ, s, aK, c, aL, B, aM, ad, ae, aN, aO, aP, af int32
	var aQ, aR, u, t, aS, aT, aU, aV, h, H, aW, e, aX, C, aY, aZ int32
	var a0, I, a1, a2, a3 int32
	var j, k, l int64
	_, _, _ = am, aT, a1
	ag = m.G0
	f = ag - 80
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 92 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if i != 80 {
		goto j
	}
	V = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if aB != 123 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 3
	m.StepsLeft = b - 1
	Fn5132(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aG != 125 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
b:
	m.G0 = f + 80
	m.StepsLeft = b
	return
i:
	if J == 46 {
		goto o
	}
	K = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 8778326
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	n = 0
	m.StepsLeft = b - 1
	ap = Fn5530(m, n, n, n, n, n, 14, K, 3, n, N, L, n, g-L, 8964781, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	w = 0
	m.StepsLeft = b - 1
	Fn5520(m, w, w, w, 14, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ak != 3 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 0
	m.StepsLeft = b - 1
	am = Fn5131(m, l0, D, al, 6, E, E, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao + 1
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	d = m.T0[ah].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	goto f
a:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	m.StepsLeft = b - 1
	Fn5520(m, v, v, v, 14, v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	goto f
r:
	if i&252 == 40 {
		goto g
	}
	switch i - 33 {
	case 0, 1, 2, 3, 4, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 77, 81, 83, 84, 90, 91, 92, 93:
		goto g
	default:
	case 34:
		goto s
	case 35:
		goto t
	case 40:
		goto u
	case 50:
		goto v
	case 54:
		goto w
	case 66:
		goto x
	case 67:
		goto y
	case 72:
		goto z
	case 82:
		h = 7
		goto c
	case 86:
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn5097(m, l0, 8930521)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
j:
	if i != 112 {
		goto r
	}
	O = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if as != 123 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 3
	m.StepsLeft = b - 1
	Fn5132(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ax != 125 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F + 1
	goto b
B:
	P = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 8924648
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	o = 0
	m.StepsLeft = b - 1
	at = Fn5530(m, o, o, o, o, o, 14, P, 3, o, R, Q, o, O-Q, 8964781, f+32)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 0 <= at {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	x = 0
	m.StepsLeft = b - 1
	Fn5520(m, x, x, x, 14, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
C:
	S = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 8924630
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	p = 0
	m.StepsLeft = b - 1
	ay = Fn5530(m, p, p, p, p, p, 14, S, 3, p, U, T, p, F-T, 8964781, f+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	m.StepsLeft = b - 1
	Fn5520(m, y, y, y, 14, y)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
k:
	W = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = 8924648
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Y
	q = 0
	m.StepsLeft = b - 1
	aC = Fn5530(m, q, q, q, q, q, 14, W, 3, q, Y, X, q, V-X, 8964781, f - -64)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 0 <= aC {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	m.StepsLeft = b - 1
	Fn5520(m, z, z, z, 14, z)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = 1
	goto m
n:
	aa = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 8924630
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ac
	r = 0
	m.StepsLeft = b - 1
	aH = Fn5530(m, r, r, r, r, r, 14, aa, 3, r, ac, ab, r, G-ab, 8964781, f+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	A = 0
	m.StepsLeft = b - 1
	Fn5520(m, A, A, A, 14, A)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H == 0 {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aZ != 3 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	m.StepsLeft = b - 1
	a1 = Fn5131(m, l0, H, a0, h, I, I, I)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
w:
	h = 16
	goto c
A:
	h = 15
	goto c
t:
	h = 14
	goto c
y:
	h = 13
	goto c
s:
	h = 12
	goto c
x:
	h = 11
	goto c
u:
	h = 10
	goto c
z:
	h = 9
	goto c
v:
	h = 8
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aP != 3 {
		goto d
	}
	switch i - 110 {
	case 0:
		goto F
	default:
		u = s
		t = i
	case 4:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aT = Fn5131(m, l0, u, aS, 2, t, t, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	goto b
E:
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	c = m.T0[aK].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	ad = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	switch i - 110 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	m.StepsLeft = b - 1
	Fn5520(m, B, B, B, 14, B)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
N:
	m.StepsLeft = b - 1
	ae = Fn5133(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ae < 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aO)+32)) = ae
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 13
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 10
	goto d
I:
	m.StepsLeft = b - 1
	af = Fn5133(m, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if af < 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = aR
	t = af
	goto e
H:
	u = s
	t = 9
	goto e
G:
	u = s
	t = 13
	goto e
F:
	u = s
	t = 10
	goto e
D:
	aW = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	e = m.T0[aW].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto O
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	C = 0
	m.StepsLeft = b - 1
	Fn5520(m, C, C, C, 14, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, s, hd, i, he, jN, t, hf, jO, u, v, w, hg, jP, jQ, x int32
	var y, z, hh, jR, A, B, C, hi, jS, jT, D, E, F, e, G, H int32
	var jU, I, hj, jV, J, K, L, hk, jW, jX, N, O, P, hl, jY, Q int32
	var R, S, hm, jZ, j0, T, U, V, j1, W, hn, j2, X, Y, Z, ho int32
	var j3, j4, aa, ab, ac, hp, j5, ad, ae, af, hq, j6, j7, ag, ah, ai int32
	var k, hr, hs, j8, aj, ht, j9, ak, al, am, hu, ka, kb, an, ao, ap int32
	var hv, kc, aq, ar, as, hw, kd, ke, at, au, av, l, kf, aw, hx, kg int32
	var ax, ay, az, hy, kh, ki, aA, aB, aC, hz, kj, aD, aE, aF, hA, kk int32
	var kl, aG, aH, n, km, aI, hB, kn, aJ, aK, aL, hC, ko, kp, aM, aN int32
	var aO, hD, kq, aP, aQ, aR, hE, kr, ks, aS, aT, o, kt, aU, hF, ku int32
	var aV, aW, aX, hG, kv, kw, aY, aZ, a0, hH, kx, a1, a2, a3, hI, ky int32
	var kz, a4, a5, a6, kA, a7, hJ, kB, a8, a9, ba, hK, kC, kD, bb, bc int32
	var bd, hL, kE, be, bf, bg, hM, kF, kG, bh, bi, bj, kH, bk, hN, kI int32
	var bl, bm, bn, hO, kJ, kK, bo, bp, bq, hP, kL, br, bs, bt, hQ, kM int32
	var kN, bu, bv, bw, kO, bx, hR, kP, by, bz, bA, hS, kQ, kR, bB, bC int32
	var bD, hT, kS, bE, bF, bG, hU, kT, kU, bH, bI, bJ, kV, bK, hV, kW int32
	var bL, bM, bN, hW, kX, kY, bO, bP, bQ, hX, kZ, bR, bS, bT, hY, k0 int32
	var k1, bU, bV, bW, k2, bX, hZ, k3, bY, bZ, b0, h0, k4, k5, b1, b2 int32
	var b3, h1, k6, b4, b5, b6, h2, k7, k8, b7, b8, b9, k9, ca, h3, la int32
	var cb, cc, cd, h4, lb, lc, ce, cf, cg, h5, ld, ch, ci, cj, h6, le int32
	var lf, ck, cl, cm, lg, cn, h7, lh, co, cp, cq, h8, li, lj, cr, cs int32
	var ct, h9, lk, cu, cv, cw, ia, ll, lm, cx, cy, cz, ln, cA, ib, lo int32
	var cB, cC, cD, ic, lp, lq, cE, cF, cG, id, lr, cH, cI, cJ, ie, ls int32
	var lt, cK, cL, cM, lu, cN, ig, lv, cO, cP, cQ, ih, lw, lx, cR, cS int32
	var cT, ii, ly, cU, cV, cW, ij, lz, lA, cX, cY, cZ, lB, c0, ik, lC int32
	var c1, c2, c3, il, lD, lE, c4, c5, c6, im, lF, c7, c8, c9, in, lG int32
	var lH, da, db, dc, lI, dd, io, lJ, de, df, dg, ip, lK, lL, dh, di int32
	var dj, iq, lM, dk, dl, dm, ir, lN, lO, dn, do, dp, is, lP, dq, it int32
	var lQ, dr, ds, dt, iu, lR, lS, du, dv, dw, iv, lT, dx, dy, dz, iw int32
	var lU, lV, dA, dB, dC, lW, dD, ix, lX, dE, dF, dG, iy, lY, lZ, dH int32
	var dI, dJ, iz, l5, dK, dL, dM, iA, l6, l7, dN, dO, dP, iB, iC, iD int32
	var iE, l8, dQ, iF, l9, dR, dS, dT, iG, ma, mb, dU, dV, dW, iH, mc int32
	var dX, dY, dZ, iI, md, me, d0, d1, d2, mf, d3, iJ, mg, d4, d5, d6 int32
	var iK, mh, mi, d7, d8, d9, iL, mj, ea, eb, ec, iM, mk, ml, ed, ee int32
	var ef, mm, eg, iN, mn, eh, ei, ej, iO, mo, mp, ek, el, em, iP, mq int32
	var en, eo, ep, iQ, mr, ms, eq, er, es, et, iR, iS, mt, eu, iT, mu int32
	var ev, ew, ex, iU, mv, mw, ey, ez, eA, iV, mx, eB, eC, eD, iW, my int32
	var mz, eE, eF, eG, mA, eH, iX, mB, eI, eJ, eK, iY, mC, mD, eL, eM int32
	var eN, iZ, mE, eO, eP, eQ, i0, mF, mG, eR, eS, eT, p, j, mH, eU int32
	var i1, mI, eV, eW, eX, i2, mJ, mK, eY, eZ, e0, i3, mL, e1, e2, e3 int32
	var i4, mM, mN, e4, e5, e6, mO, e7, i5, mP, e8, e9, fa, i6, mQ, mR int32
	var fb, fc, fd, i7, mS, fe, ff, fg, i8, mT, mU, fh, fi, fj, mV, fk int32
	var i9, mW, fl, fm, fn, ja, mX, mY, fo, fp, fq, jb, mZ, fr, fs, ft int32
	var jc, m0, m1, fu, fv, fw, m2, fx, jd, m3, fy, fz, fA, je, m4, m5 int32
	var fB, fC, fD, jf, m6, fE, fF, fG, jg, m7, m8, fH, fI, fJ, m9, fK int32
	var jh, na, fL, fM, fN, ji, nb, nc, fO, fP, fQ, jj, nd, fR, fS, fT int32
	var jk, ne, nf, fU, fV, fW, ng, fX, jl, nh, fY, fZ, f0, jm, ni, nj int32
	var f1, f2, f3, jn, nk, f4, f5, f6, jo, nl, nm, f7, f8, f9, nn, ga int32
	var jp, no, gb, gc, gd, jq, np, nq, ge, gf, gg, jr, nr, gh, gi, gj int32
	var js, ns, nt, gk, gl, gm, jt, ju, gn, gp, gq, h, jv, gr, jw, jx int32
	var gs, gt, gu, q, jy, gv, gw, r, nu, gx, gy, gz, jz, nv, gA, gB int32
	var gC, jA, nw, nx, gD, gE, gF, jB, ny, gG, gH, gI, jC, nz, nA, gJ int32
	var gK, gL, jD, jE, f, nB, gM, jF, nC, gN, gO, gP, jG, nD, nE, gQ int32
	var gR, gS, jH, nF, gT, gU, gV, jI, nG, nH, gW, gX, gY, nI, gZ, jJ int32
	var nJ, g0, g1, g2, jK, nK, nL, g3, g4, g5, jL, nM, g6, g7, g8, jM int32
	var nN, nO, g9, ha, hb, c, d, hc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jN, jU, j1, j8, kf, km, kt, kA, kH, kO, kV, k2, k9, lg, ln, lu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lB, lI, lP, lW, l8, mf, mm, mt, mA, mH, mO, mV, m2, m9, ng, nn
	_, _, _ = nu, nB, nI
	g = 0
	switch l0 - 1 {
	case 0, 2, 3, 4:
		hc = -1
		goto e
	case 1:
		goto aE
	case 5:
		goto aF
	case 6:
		s = g
		goto N
	case 7:
		goto aG
	case 8:
		i = g
		goto O
	case 9:
		goto aH
	case 10:
		e = g
		goto P
	case 11:
		goto aI
	case 12:
		hs = g
		goto Q
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15:
		l = g
		goto R
	default:
		f = g
	case 99:
		goto aL
	case 100:
		goto aM
	case 101:
		goto aN
	case 102:
		goto aO
	case 103:
		goto aP
	case 104:
		goto aQ
	case 105:
		goto aR
	case 106:
		goto aS
	case 107:
		goto aT
	case 108:
		goto aU
	case 109:
		goto aV
	case 110:
		goto aW
	case 111:
		goto aX
	case 112:
		goto aY
	case 113:
		goto aZ
	case 114:
		goto a0
	case 115:
		goto a1
	case 116:
		goto a2
	case 117:
		goto a3
	case 118:
		goto a4
	case 119:
		goto a5
	case 120:
		goto a6
	case 121:
		goto a7
	case 122:
		goto a8
	case 123:
		goto a9
	case 124:
		goto ba
	case 125:
		goto bb
	case 126:
		goto bc
	case 127:
		goto bd
	case 128:
		goto be
	case 129:
		goto bf
	case 130:
		goto bg
	case 131:
		goto bh
	case 132:
		goto bi
	case 133:
		goto bj
	case 135:
		goto bk
	}
b:
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a
	return hc
a:
	if d == 0 {
		hc = c
		goto e
	}
	hc = base.B2i32(c == 0)
	goto e
S:
	if l1 == 95 {
		c = k
		d = e
		goto a
	}
	if 256 <= l1 {
		goto bl
	}
	c = base.B2i32(l1 == 183)
	d = e
	goto a
bm:
	if l1 == 171 {
		f = et
		goto b
	}
	m.StepsLeft = a
	return base.B2i32(l1 == 8249)
T:
	m.StepsLeft = a
	return base.B2i32(l1 == 1114109)
bn:
	if int32(1)<<(uint(hr)%32)&8195 == 0 {
		goto S
	}
	c = k
	d = e
	goto a
bo:
	switch l1 - 1048573 {
	case 0, 3:
		f = jt
		goto b
	default:
		goto T
	}
bk:
	ju = 0
	if l4 == ju {
		jE = -1
		goto bp
	}
	gn = ju
	gp = 127
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = base.I32_div_s(gn+gp, int32(2))
	h = gq * 20
	jv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[32])))
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	jw = int32(*(*uint8)(unsafe.Add(b, uint32(jv))))
	if base.B2i32(gr == 0)|base.B2i32(gr != jw) != 0 {
		gv = gr
		gw = jw
		goto U
	}
	jx = 1
	gs = l4 + jx
	gt = jv + jx
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gu = int32(*(*uint8)(unsafe.Add(b, uint32(gt))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(gs))))
	if q == 0 {
		gv = q
		gw = gu
		goto U
	}
	jy = 1
	if q == gu {
		gs = gs + jy
		gt = gt + jy
		goto br
	}
	gv = q
	gw = gu
U:
	r = gv - gw
	if r != 0 {
		goto bs
	}
	if h+10645588 == 0 {
		goto c
	}
	if uint32(l1) <= 65535 {
		goto bt
	}
	gF = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[33])))
	jB = 0
	if base.B2i32(gF == jB)|base.B2i32(gF <= jB) != 0 {
		goto c
	}
	ny = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[34])))
	gG = gF - 1
	gH = 0
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gI = int32(uint32(gG+gH) >> 1)
	jC = ny + gI<<3
	nz = *(*int32)(unsafe.Add(b, uint32(jC)))
	if uint32(l1) < uint32(nz) {
		goto bv
	}
	nA = *(*int32)(unsafe.Add(b, uint32(jC)+4))
	if uint32(l1) <= uint32(nA) {
		goto bw
	}
	gJ = gG
	gK = gI + 1
bx:
	if gK <= gJ {
		gG = gJ
		gH = gK
		goto bu
	}
c:
	gL = 0
V:
	jD = gL
by:
	jE = jD
bp:
	f = jE
	goto b
bj:
	jt = 1
	if 1048572 < l1 {
		goto bo
	}
	if base.B2i32(l1 == 57344)|base.B2i32(l1 == 63743)|base.B2i32(l1 == 983040) != 0 {
		f = jt
		goto b
	}
	goto T
bi:
	nn = 10645488
	if uint32(l1) <= 65535 {
		goto bz
	}
	gg = *(*int32)(unsafe.Add(b, _consts[35]))
	jr = 0
	if base.B2i32(gg == jr)|base.B2i32(gg <= jr) != 0 {
		goto f
	}
	nr = *(*int32)(unsafe.Add(b, _consts[36]))
	gh = gg - 1
	gi = 0
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gj = int32(uint32(gh+gi) >> 1)
	js = nr + gj<<3
	ns = *(*int32)(unsafe.Add(b, uint32(js)))
	if uint32(l1) < uint32(ns) {
		goto bB
	}
	nt = *(*int32)(unsafe.Add(b, uint32(js)+4))
	if uint32(l1) <= uint32(nt) {
		goto bC
	}
	gk = gh
	gl = gj + 1
bD:
	if gl <= gk {
		gh = gk
		gi = gl
		goto bA
	}
f:
	gm = 0
W:
	m.StepsLeft = a
	return gm
bh:
	m.StepsLeft = a
	return base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1-127) < 33)
bg:
	ng = 10634644
	if uint32(l1) <= 65535 {
		goto bE
	}
	f3 = *(*int32)(unsafe.Add(b, _consts[37]))
	jn = 0
	if base.B2i32(f3 == jn)|base.B2i32(f3 <= jn) != 0 {
		goto g
	}
	nk = *(*int32)(unsafe.Add(b, _consts[38]))
	f4 = f3 - 1
	f5 = 0
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f6 = int32(uint32(f4+f5) >> 1)
	jo = nk + f6<<3
	nl = *(*int32)(unsafe.Add(b, uint32(jo)))
	if uint32(l1) < uint32(nl) {
		goto bG
	}
	nm = *(*int32)(unsafe.Add(b, uint32(jo)+4))
	if uint32(l1) <= uint32(nm) {
		goto bH
	}
	f7 = f4
	f8 = f6 + 1
bI:
	if f8 <= f7 {
		f4 = f7
		f5 = f8
		goto bF
	}
g:
	f9 = 0
X:
	m.StepsLeft = a
	return f9
bf:
	m9 = 10644968
	if uint32(l1) <= 65535 {
		goto bJ
	}
	fQ = *(*int32)(unsafe.Add(b, _consts[39]))
	jj = 0
	if base.B2i32(fQ == jj)|base.B2i32(fQ <= jj) != 0 {
		goto h
	}
	nd = *(*int32)(unsafe.Add(b, _consts[40]))
	fR = fQ - 1
	fS = 0
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fT = int32(uint32(fR+fS) >> 1)
	jk = nd + fT<<3
	ne = *(*int32)(unsafe.Add(b, uint32(jk)))
	if uint32(l1) < uint32(ne) {
		goto bL
	}
	nf = *(*int32)(unsafe.Add(b, uint32(jk)+4))
	if uint32(l1) <= uint32(nf) {
		goto bM
	}
	fU = fR
	fV = fT + 1
bN:
	if fV <= fU {
		fR = fU
		fS = fV
		goto bK
	}
h:
	fW = 0
Y:
	m.StepsLeft = a
	return fW
be:
	m2 = 10644852
	if uint32(l1) <= 65535 {
		goto bO
	}
	fD = *(*int32)(unsafe.Add(b, _consts[41]))
	jf = 0
	if base.B2i32(fD == jf)|base.B2i32(fD <= jf) != 0 {
		goto i
	}
	m6 = *(*int32)(unsafe.Add(b, _consts[42]))
	fE = fD - 1
	fF = 0
bP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fG = int32(uint32(fE+fF) >> 1)
	jg = m6 + fG<<3
	m7 = *(*int32)(unsafe.Add(b, uint32(jg)))
	if uint32(l1) < uint32(m7) {
		goto bQ
	}
	m8 = *(*int32)(unsafe.Add(b, uint32(jg)+4))
	if uint32(l1) <= uint32(m8) {
		goto bR
	}
	fH = fE
	fI = fG + 1
bS:
	if fI <= fH {
		fE = fH
		fF = fI
		goto bP
	}
i:
	fJ = 0
Z:
	m.StepsLeft = a
	return fJ
bd:
	mV = 10644784
	if uint32(l1) <= 65535 {
		goto bT
	}
	fq = *(*int32)(unsafe.Add(b, _consts[43]))
	jb = 0
	if base.B2i32(fq == jb)|base.B2i32(fq <= jb) != 0 {
		goto j
	}
	mZ = *(*int32)(unsafe.Add(b, _consts[44]))
	fr = fq - 1
	fs = 0
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ft = int32(uint32(fr+fs) >> 1)
	jc = mZ + ft<<3
	m0 = *(*int32)(unsafe.Add(b, uint32(jc)))
	if uint32(l1) < uint32(m0) {
		goto bV
	}
	m1 = *(*int32)(unsafe.Add(b, uint32(jc)+4))
	if uint32(l1) <= uint32(m1) {
		goto bW
	}
	fu = fr
	fv = ft + 1
bX:
	if fv <= fu {
		fr = fu
		fs = fv
		goto bU
	}
j:
	fw = 0
aa:
	m.StepsLeft = a
	return fw
bc:
	mO = 10644496
	if uint32(l1) <= 65535 {
		goto bY
	}
	fd = *(*int32)(unsafe.Add(b, _consts[45]))
	i7 = 0
	if base.B2i32(fd == i7)|base.B2i32(fd <= i7) != 0 {
		goto k
	}
	mS = *(*int32)(unsafe.Add(b, _consts[46]))
	fe = fd - 1
	ff = 0
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fg = int32(uint32(fe+ff) >> 1)
	i8 = mS + fg<<3
	mT = *(*int32)(unsafe.Add(b, uint32(i8)))
	if uint32(l1) < uint32(mT) {
		goto b0
	}
	mU = *(*int32)(unsafe.Add(b, uint32(i8)+4))
	if uint32(l1) <= uint32(mU) {
		goto b1
	}
	fh = fe
	fi = fg + 1
b2:
	if fi <= fh {
		fe = fh
		ff = fi
		goto bZ
	}
k:
	fj = 0
ab:
	m.StepsLeft = a
	return fj
bb:
	mH = 10643776
	if uint32(l1) <= 65535 {
		goto b3
	}
	e0 = *(*int32)(unsafe.Add(b, _consts[47]))
	i3 = 0
	if base.B2i32(e0 == i3)|base.B2i32(e0 <= i3) != 0 {
		goto l
	}
	mL = *(*int32)(unsafe.Add(b, _consts[48]))
	e1 = e0 - 1
	e2 = 0
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e3 = int32(uint32(e1+e2) >> 1)
	i4 = mL + e3<<3
	mM = *(*int32)(unsafe.Add(b, uint32(i4)))
	if uint32(l1) < uint32(mM) {
		goto b5
	}
	mN = *(*int32)(unsafe.Add(b, uint32(i4)+4))
	if uint32(l1) <= uint32(mN) {
		goto b6
	}
	e4 = e1
	e5 = e3 + 1
b7:
	if e5 <= e4 {
		e1 = e4
		e2 = e5
		goto b4
	}
l:
	e6 = 0
ac:
	m.StepsLeft = a
	return e6
ba:
	m.StepsLeft = a
	return base.B2i32(l1 == 8233)
a9:
	m.StepsLeft = a
	return base.B2i32(l1 == 8232)
a8:
	p = 1
	if l1 <= 5759 {
		goto b8
	}
	if base.B2i32(l1 == 5760)|base.B2i32(l1 == 6158) != 0 {
		j = p
		goto d
	}
b9:
	if base.B2i32(l1 == 8239)|base.B2i32(uint32(l1+-8192) < 11)|base.B2i32(l1 == 8287) != 0 {
		j = p
		goto d
	}
	j = base.B2i32(l1 == 12288)
d:
	m.StepsLeft = a
	return j
a7:
	mA = 10634592
	if uint32(l1) <= 65535 {
		goto ca
	}
	eN = *(*int32)(unsafe.Add(b, _consts[49]))
	iZ = 0
	if base.B2i32(eN == iZ)|base.B2i32(eN <= iZ) != 0 {
		goto m
	}
	mE = *(*int32)(unsafe.Add(b, _consts[50]))
	eO = eN - 1
	eP = 0
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eQ = int32(uint32(eO+eP) >> 1)
	i0 = mE + eQ<<3
	mF = *(*int32)(unsafe.Add(b, uint32(i0)))
	if uint32(l1) < uint32(mF) {
		goto cc
	}
	mG = *(*int32)(unsafe.Add(b, uint32(i0)+4))
	if uint32(l1) <= uint32(mG) {
		goto cd
	}
	eR = eO
	eS = eQ + 1
ce:
	if eS <= eR {
		eO = eR
		eP = eS
		goto cb
	}
m:
	eT = 0
ad:
	m.StepsLeft = a
	return eT
a6:
	mt = 10643452
	if uint32(l1) <= 65535 {
		goto cf
	}
	eA = *(*int32)(unsafe.Add(b, _consts[51]))
	iV = 0
	if base.B2i32(eA == iV)|base.B2i32(eA <= iV) != 0 {
		goto n
	}
	mx = *(*int32)(unsafe.Add(b, _consts[52]))
	eB = eA - 1
	eC = 0
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = int32(uint32(eB+eC) >> 1)
	iW = mx + eD<<3
	my = *(*int32)(unsafe.Add(b, uint32(iW)))
	if uint32(l1) < uint32(my) {
		goto ch
	}
	mz = *(*int32)(unsafe.Add(b, uint32(iW)+4))
	if uint32(l1) <= uint32(mz) {
		goto ci
	}
	eE = eB
	eF = eD + 1
cj:
	if eF <= eE {
		eB = eE
		eC = eF
		goto cg
	}
n:
	eG = 0
ae:
	m.StepsLeft = a
	return eG
a5:
	iS = 1
	switch l1 - 8217 {
	case 0, 4:
		f = iS
		goto b
	case 1, 2, 3:
		goto ck
	default:
	}
	if l1 == 187 {
		f = iS
		goto b
	}
ck:
	m.StepsLeft = a
	return base.B2i32(l1 == 8250)
a4:
	et = 1
	iR = l1 - 8216
	if base.B2i32(7 < uint32(iR))|base.B2i32(et<<(uint(iR)%32)&153 == 0) != 0 {
		goto bm
	}
	f = et
	goto b
a3:
	mm = 10643172
	if uint32(l1) <= 65535 {
		goto cl
	}
	em = *(*int32)(unsafe.Add(b, _consts[53]))
	iP = 0
	if base.B2i32(em == iP)|base.B2i32(em <= iP) != 0 {
		goto o
	}
	mq = *(*int32)(unsafe.Add(b, _consts[54]))
	en = em - 1
	eo = 0
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ep = int32(uint32(en+eo) >> 1)
	iQ = mq + ep<<3
	mr = *(*int32)(unsafe.Add(b, uint32(iQ)))
	if uint32(l1) < uint32(mr) {
		goto cn
	}
	ms = *(*int32)(unsafe.Add(b, uint32(iQ)+4))
	if uint32(l1) <= uint32(ms) {
		goto co
	}
	eq = en
	er = ep + 1
cp:
	if er <= eq {
		en = eq
		eo = er
		goto cm
	}
o:
	es = 0
af:
	m.StepsLeft = a
	return es
a2:
	mf = 10642892
	if uint32(l1) <= 65535 {
		goto cq
	}
	d9 = *(*int32)(unsafe.Add(b, _consts[55]))
	iL = 0
	if base.B2i32(d9 == iL)|base.B2i32(d9 <= iL) != 0 {
		goto p
	}
	mj = *(*int32)(unsafe.Add(b, _consts[56]))
	ea = d9 - 1
	eb = 0
cr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(uint32(ea+eb) >> 1)
	iM = mj + ec<<3
	mk = *(*int32)(unsafe.Add(b, uint32(iM)))
	if uint32(l1) < uint32(mk) {
		goto cs
	}
	ml = *(*int32)(unsafe.Add(b, uint32(iM)+4))
	if uint32(l1) <= uint32(ml) {
		goto ct
	}
	ed = ea
	ee = ec + 1
cu:
	if ee <= ed {
		ea = ed
		eb = ee
		goto cr
	}
p:
	ef = 0
ag:
	m.StepsLeft = a
	return ef
a1:
	l8 = 10642832
	if uint32(l1) <= 65535 {
		goto cv
	}
	dW = *(*int32)(unsafe.Add(b, _consts[57]))
	iH = 0
	if base.B2i32(dW == iH)|base.B2i32(dW <= iH) != 0 {
		goto q
	}
	mc = *(*int32)(unsafe.Add(b, _consts[58]))
	dX = dW - 1
	dY = 0
cw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dZ = int32(uint32(dX+dY) >> 1)
	iI = mc + dZ<<3
	md = *(*int32)(unsafe.Add(b, uint32(iI)))
	if uint32(l1) < uint32(md) {
		goto cx
	}
	me = *(*int32)(unsafe.Add(b, uint32(iI)+4))
	if uint32(l1) <= uint32(me) {
		goto cy
	}
	d0 = dX
	d1 = dZ + 1
cz:
	if d1 <= d0 {
		dX = d0
		dY = d1
		goto cw
	}
q:
	d2 = 0
ah:
	m.StepsLeft = a
	return d2
a0:
	iB = 1
	iC = l1 - 8255
	if iB<<(uint(iC)%32)&2097155 != 0 {
		goto cA
	}
	iD = 0
cB:
	if base.B2i32(l1 == 95)|base.B2i32(l1 == 12539)|iD|(base.B2i32(uint32(l1-65075) < 2)|base.B2i32(uint32(l1-65101) < 3)|base.B2i32(l1 == 65343)) != 0 {
		goto cC
	}
	iE = base.B2i32(l1 == 65381)
cD:
	m.StepsLeft = a
	return iE
aZ:
	lW = 10634224
	if uint32(l1) <= 65535 {
		goto cE
	}
	dJ = *(*int32)(unsafe.Add(b, _consts[59]))
	iz = 0
	if base.B2i32(dJ == iz)|base.B2i32(dJ <= iz) != 0 {
		goto r
	}
	l5 = *(*int32)(unsafe.Add(b, _consts[60]))
	dK = dJ - 1
	dL = 0
cF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dM = int32(uint32(dK+dL) >> 1)
	iA = l5 + dM<<3
	l6 = *(*int32)(unsafe.Add(b, uint32(iA)))
	if uint32(l1) < uint32(l6) {
		goto cG
	}
	l7 = *(*int32)(unsafe.Add(b, uint32(iA)+4))
	if uint32(l1) <= uint32(l7) {
		goto cH
	}
	dN = dK
	dO = dM + 1
cI:
	if dO <= dN {
		dK = dN
		dL = dO
		goto cF
	}
r:
	dP = 0
ai:
	m.StepsLeft = a
	return dP
aY:
	lP = 10642712
	if uint32(l1) <= 65535 {
		goto cJ
	}
	dw = *(*int32)(unsafe.Add(b, _consts[61]))
	iv = 0
	if base.B2i32(dw == iv)|base.B2i32(dw <= iv) != 0 {
		goto s
	}
	lT = *(*int32)(unsafe.Add(b, _consts[62]))
	dx = dw - 1
	dy = 0
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = int32(uint32(dx+dy) >> 1)
	iw = lT + dz<<3
	lU = *(*int32)(unsafe.Add(b, uint32(iw)))
	if uint32(l1) < uint32(lU) {
		goto cL
	}
	lV = *(*int32)(unsafe.Add(b, uint32(iw)+4))
	if uint32(l1) <= uint32(lV) {
		goto cM
	}
	dA = dx
	dB = dz + 1
cN:
	if dB <= dA {
		dx = dA
		dy = dB
		goto cK
	}
s:
	dC = 0
aj:
	m.StepsLeft = a
	return dC
aX:
	is = 3
	m.StepsLeft = a
	return base.B2i32(uint32(l1-5870) < uint32(is)) | base.B2i32(uint32(l1-12344) < uint32(is)) | (base.B2i32(l1 == 12295) | base.B2i32(uint32(l1-12321) < 9)) | base.B2i32(uint32(l1-8544) < 36) | base.B2i32(l1 == 66378)
aW:
	lI = 10634088
	if uint32(l1) <= 65535 {
		goto cO
	}
	dj = *(*int32)(unsafe.Add(b, _consts[63]))
	iq = 0
	if base.B2i32(dj == iq)|base.B2i32(dj <= iq) != 0 {
		goto t
	}
	lM = *(*int32)(unsafe.Add(b, _consts[64]))
	dk = dj - 1
	dl = 0
cP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dm = int32(uint32(dk+dl) >> 1)
	ir = lM + dm<<3
	lN = *(*int32)(unsafe.Add(b, uint32(ir)))
	if uint32(l1) < uint32(lN) {
		goto cQ
	}
	lO = *(*int32)(unsafe.Add(b, uint32(ir)+4))
	if uint32(l1) <= uint32(lO) {
		goto cR
	}
	dn = dk
	do = dm + 1
cS:
	if do <= dn {
		dk = dn
		dl = do
		goto cP
	}
t:
	dp = 0
ak:
	m.StepsLeft = a
	return dp
aV:
	lB = 10642480
	if uint32(l1) <= 65535 {
		goto cT
	}
	c6 = *(*int32)(unsafe.Add(b, _consts[65]))
	im = 0
	if base.B2i32(c6 == im)|base.B2i32(c6 <= im) != 0 {
		goto u
	}
	lF = *(*int32)(unsafe.Add(b, _consts[66]))
	c7 = c6 - 1
	c8 = 0
cU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c9 = int32(uint32(c7+c8) >> 1)
	in = lF + c9<<3
	lG = *(*int32)(unsafe.Add(b, uint32(in)))
	if uint32(l1) < uint32(lG) {
		goto cV
	}
	lH = *(*int32)(unsafe.Add(b, uint32(in)+4))
	if uint32(l1) <= uint32(lH) {
		goto cW
	}
	da = c7
	db = c9 + 1
cX:
	if db <= da {
		c7 = da
		c8 = db
		goto cU
	}
u:
	dc = 0
al:
	m.StepsLeft = a
	return dc
aU:
	if base.B2i32(l1 == 1758)|base.B2i32(uint32(l1-1160) < 2)|base.B2i32(uint32(l1-8413) < 4) != 0 {
		f = 1
		goto b
	}
	m.StepsLeft = a
	return base.B2i32(uint32(l1-8418) < 3)
aT:
	lu = 10642216
	if uint32(l1) <= 65535 {
		goto cY
	}
	cT = *(*int32)(unsafe.Add(b, _consts[67]))
	ii = 0
	if base.B2i32(cT == ii)|base.B2i32(cT <= ii) != 0 {
		goto v
	}
	ly = *(*int32)(unsafe.Add(b, _consts[68]))
	cU = cT - 1
	cV = 0
cZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = int32(uint32(cU+cV) >> 1)
	ij = ly + cW<<3
	lz = *(*int32)(unsafe.Add(b, uint32(ij)))
	if uint32(l1) < uint32(lz) {
		goto c0
	}
	lA = *(*int32)(unsafe.Add(b, uint32(ij)+4))
	if uint32(l1) <= uint32(lA) {
		goto c1
	}
	cX = cU
	cY = cW + 1
c2:
	if cY <= cX {
		cU = cX
		cV = cY
		goto cZ
	}
v:
	cZ = 0
am:
	m.StepsLeft = a
	return cZ
aS:
	ln = 10641728
	if uint32(l1) <= 65535 {
		goto c3
	}
	cG = *(*int32)(unsafe.Add(b, _consts[69]))
	id = 0
	if base.B2i32(cG == id)|base.B2i32(cG <= id) != 0 {
		goto w
	}
	lr = *(*int32)(unsafe.Add(b, _consts[70]))
	cH = cG - 1
	cI = 0
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(uint32(cH+cI) >> 1)
	ie = lr + cJ<<3
	ls = *(*int32)(unsafe.Add(b, uint32(ie)))
	if uint32(l1) < uint32(ls) {
		goto c5
	}
	lt = *(*int32)(unsafe.Add(b, uint32(ie)+4))
	if uint32(l1) <= uint32(lt) {
		goto c6
	}
	cK = cH
	cL = cJ + 1
c7:
	if cL <= cK {
		cH = cK
		cI = cL
		goto c4
	}
w:
	cM = 0
an:
	m.StepsLeft = a
	return cM
aR:
	lg = 10641200
	if uint32(l1) <= 65535 {
		goto c8
	}
	ct = *(*int32)(unsafe.Add(b, _consts[71]))
	h9 = 0
	if base.B2i32(ct == h9)|base.B2i32(ct <= h9) != 0 {
		goto x
	}
	lk = *(*int32)(unsafe.Add(b, _consts[72]))
	cu = ct - 1
	cv = 0
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = int32(uint32(cu+cv) >> 1)
	ia = lk + cw<<3
	ll = *(*int32)(unsafe.Add(b, uint32(ia)))
	if uint32(l1) < uint32(ll) {
		goto da
	}
	lm = *(*int32)(unsafe.Add(b, uint32(ia)+4))
	if uint32(l1) <= uint32(lm) {
		goto db
	}
	cx = cu
	cy = cw + 1
dc:
	if cy <= cx {
		cu = cx
		cv = cy
		goto c9
	}
x:
	cz = 0
ao:
	m.StepsLeft = a
	return cz
aQ:
	k9 = 10640176
	if uint32(l1) <= 65535 {
		goto dd
	}
	cg = *(*int32)(unsafe.Add(b, _consts[73]))
	h5 = 0
	if base.B2i32(cg == h5)|base.B2i32(cg <= h5) != 0 {
		goto y
	}
	ld = *(*int32)(unsafe.Add(b, _consts[74]))
	ch = cg - 1
	ci = 0
de:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(uint32(ch+ci) >> 1)
	h6 = ld + cj<<3
	le = *(*int32)(unsafe.Add(b, uint32(h6)))
	if uint32(l1) < uint32(le) {
		goto df
	}
	lf = *(*int32)(unsafe.Add(b, uint32(h6)+4))
	if uint32(l1) <= uint32(lf) {
		goto dg
	}
	ck = ch
	cl = cj + 1
dh:
	if cl <= ck {
		ch = ck
		ci = cl
		goto de
	}
y:
	cm = 0
ap:
	m.StepsLeft = a
	return cm
aP:
	k2 = 10640072
	if uint32(l1) <= 65535 {
		goto di
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[75]))
	h1 = 0
	if base.B2i32(b3 == h1)|base.B2i32(b3 <= h1) != 0 {
		goto z
	}
	k6 = *(*int32)(unsafe.Add(b, _consts[76]))
	b4 = b3 - 1
	b5 = 0
dj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(uint32(b4+b5) >> 1)
	h2 = k6 + b6<<3
	k7 = *(*int32)(unsafe.Add(b, uint32(h2)))
	if uint32(l1) < uint32(k7) {
		goto dk
	}
	k8 = *(*int32)(unsafe.Add(b, uint32(h2)+4))
	if uint32(l1) <= uint32(k8) {
		goto dl
	}
	b7 = b4
	b8 = b6 + 1
dm:
	if b8 <= b7 {
		b4 = b7
		b5 = b8
		goto dj
	}
z:
	b9 = 0
aq:
	m.StepsLeft = a
	return b9
aO:
	kV = 10640016
	if uint32(l1) <= 65535 {
		goto dn
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[77]))
	hX = 0
	if base.B2i32(bQ == hX)|base.B2i32(bQ <= hX) != 0 {
		goto A
	}
	kZ = *(*int32)(unsafe.Add(b, _consts[78]))
	bR = bQ - 1
	bS = 0
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(uint32(bR+bS) >> 1)
	hY = kZ + bT<<3
	k0 = *(*int32)(unsafe.Add(b, uint32(hY)))
	if uint32(l1) < uint32(k0) {
		goto dp
	}
	k1 = *(*int32)(unsafe.Add(b, uint32(hY)+4))
	if uint32(l1) <= uint32(k1) {
		goto dq
	}
	bU = bR
	bV = bT + 1
dr:
	if bV <= bU {
		bR = bU
		bS = bV
		goto do
	}
A:
	bW = 0
ar:
	m.StepsLeft = a
	return bW
aN:
	kO = 10638184
	if uint32(l1) <= 65535 {
		goto ds
	}
	bD = *(*int32)(unsafe.Add(b, _consts[79]))
	hT = 0
	if base.B2i32(bD == hT)|base.B2i32(bD <= hT) != 0 {
		goto B
	}
	kS = *(*int32)(unsafe.Add(b, _consts[80]))
	bE = bD - 1
	bF = 0
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(uint32(bE+bF) >> 1)
	hU = kS + bG<<3
	kT = *(*int32)(unsafe.Add(b, uint32(hU)))
	if uint32(l1) < uint32(kT) {
		goto du
	}
	kU = *(*int32)(unsafe.Add(b, uint32(hU)+4))
	if uint32(l1) <= uint32(kU) {
		goto dv
	}
	bH = bE
	bI = bG + 1
dw:
	if bI <= bH {
		bE = bH
		bF = bI
		goto dt
	}
B:
	bJ = 0
as:
	m.StepsLeft = a
	return bJ
aM:
	kH = 10636352
	if uint32(l1) <= 65535 {
		goto dx
	}
	bq = *(*int32)(unsafe.Add(b, _consts[81]))
	hP = 0
	if base.B2i32(bq == hP)|base.B2i32(bq <= hP) != 0 {
		goto C
	}
	kL = *(*int32)(unsafe.Add(b, _consts[82]))
	br = bq - 1
	bs = 0
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(uint32(br+bs) >> 1)
	hQ = kL + bt<<3
	kM = *(*int32)(unsafe.Add(b, uint32(hQ)))
	if uint32(l1) < uint32(kM) {
		goto dz
	}
	kN = *(*int32)(unsafe.Add(b, uint32(hQ)+4))
	if uint32(l1) <= uint32(kN) {
		goto dA
	}
	bu = br
	bv = bt + 1
dB:
	if bv <= bu {
		br = bu
		bs = bv
		goto dy
	}
C:
	bw = 0
at:
	m.StepsLeft = a
	return bw
aL:
	kA = 10634808
	if uint32(l1) <= 65535 {
		goto dC
	}
	bd = *(*int32)(unsafe.Add(b, _consts[83]))
	hL = 0
	if base.B2i32(bd == hL)|base.B2i32(bd <= hL) != 0 {
		goto D
	}
	kE = *(*int32)(unsafe.Add(b, _consts[84]))
	be = bd - 1
	bf = 0
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(uint32(be+bf) >> 1)
	hM = kE + bg<<3
	kF = *(*int32)(unsafe.Add(b, uint32(hM)))
	if uint32(l1) < uint32(kF) {
		goto dE
	}
	kG = *(*int32)(unsafe.Add(b, uint32(hM)+4))
	if uint32(l1) <= uint32(kG) {
		goto dF
	}
	bh = be
	bi = bg + 1
dG:
	if bi <= bh {
		be = bh
		bf = bi
		goto dD
	}
D:
	bj = 0
au:
	m.StepsLeft = a
	return bj
R:
	kf = 10634224
	if uint32(l1) <= 65535 {
		goto dH
	}
	aC = *(*int32)(unsafe.Add(b, _consts[59]))
	hz = 0
	if base.B2i32(aC == hz)|base.B2i32(aC <= hz) != 0 {
		goto E
	}
	kj = *(*int32)(unsafe.Add(b, _consts[60]))
	aD = aC - 1
	aE = 0
dI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(uint32(aD+aE) >> 1)
	hA = kj + aF<<3
	kk = *(*int32)(unsafe.Add(b, uint32(hA)))
	if uint32(l1) < uint32(kk) {
		goto dJ
	}
	kl = *(*int32)(unsafe.Add(b, uint32(hA)+4))
	if uint32(l1) <= uint32(kl) {
		goto dK
	}
	aG = aD
	aH = aF + 1
dL:
	if aH <= aG {
		aD = aG
		aE = aH
		goto dI
	}
E:
	n = 0
av:
	if n != 0 {
		c = n
		d = l
		goto a
	}
	km = 10634592
	if uint32(l1) <= 65535 {
		goto dM
	}
	aO = *(*int32)(unsafe.Add(b, _consts[49]))
	hD = 0
	if base.B2i32(aO == hD)|base.B2i32(aO <= hD) != 0 {
		goto F
	}
	kq = *(*int32)(unsafe.Add(b, _consts[50]))
	aP = aO - 1
	aQ = 0
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(uint32(aP+aQ) >> 1)
	hE = kq + aR<<3
	kr = *(*int32)(unsafe.Add(b, uint32(hE)))
	if uint32(l1) < uint32(kr) {
		goto dO
	}
	ks = *(*int32)(unsafe.Add(b, uint32(hE)+4))
	if uint32(l1) <= uint32(ks) {
		goto dP
	}
	aS = aP
	aT = aR + 1
dQ:
	if aT <= aS {
		aP = aS
		aQ = aT
		goto dN
	}
F:
	o = 0
aw:
	if o != 0 {
		c = o
		d = l
		goto a
	}
	kt = 10634644
	if uint32(l1) <= 65535 {
		goto dR
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[37]))
	hH = 0
	if base.B2i32(a0 == hH)|base.B2i32(a0 <= hH) != 0 {
		goto G
	}
	kx = *(*int32)(unsafe.Add(b, _consts[38]))
	a1 = a0 - 1
	a2 = 0
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(uint32(a1+a2) >> 1)
	hI = kx + a3<<3
	ky = *(*int32)(unsafe.Add(b, uint32(hI)))
	if uint32(l1) < uint32(ky) {
		goto dT
	}
	kz = *(*int32)(unsafe.Add(b, uint32(hI)+4))
	if uint32(l1) <= uint32(kz) {
		goto dU
	}
	a4 = a1
	a5 = a3 + 1
dV:
	if a5 <= a4 {
		a1 = a4
		a2 = a5
		goto dS
	}
G:
	a6 = 0
ax:
	c = a6
	d = l
	goto a
aK:
	l = 1
	goto R
Q:
	j8 = 10634088
	if uint32(l1) <= 65535 {
		goto dW
	}
	ap = *(*int32)(unsafe.Add(b, _consts[63]))
	hv = 0
	if base.B2i32(ap == hv)|base.B2i32(ap <= hv) != 0 {
		goto H
	}
	kc = *(*int32)(unsafe.Add(b, _consts[64]))
	aq = ap - 1
	ar = 0
dX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(uint32(aq+ar) >> 1)
	hw = kc + as<<3
	kd = *(*int32)(unsafe.Add(b, uint32(hw)))
	if uint32(l1) < uint32(kd) {
		goto dY
	}
	ke = *(*int32)(unsafe.Add(b, uint32(hw)+4))
	if uint32(l1) <= uint32(ke) {
		goto dZ
	}
	at = aq
	au = as + 1
d0:
	if au <= at {
		aq = at
		ar = au
		goto dX
	}
H:
	av = 0
ay:
	c = av
	d = hs
	goto a
aJ:
	hs = 1
	goto Q
P:
	if l1 <= 255 {
		goto d1
	}
	H = 1
	jU = 10633524
	if uint32(l1) <= 65535 {
		goto d2
	}
	P = *(*int32)(unsafe.Add(b, _consts[85]))
	hl = 0
	if base.B2i32(P == hl)|base.B2i32(P <= hl) != 0 {
		goto I
	}
	jY = *(*int32)(unsafe.Add(b, _consts[86]))
	Q = P - 1
	R = 0
d3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(uint32(Q+R) >> 1)
	hm = jY + S<<3
	jZ = *(*int32)(unsafe.Add(b, uint32(hm)))
	if uint32(l1) < uint32(jZ) {
		goto d4
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(hm)+4))
	if uint32(l1) <= uint32(j0) {
		goto d5
	}
	T = Q
	U = S + 1
d6:
	if U <= T {
		Q = T
		R = U
		goto d3
	}
I:
	V = 0
az:
	if V|base.B2i32(l1 == 12295)|(base.B2i32(uint32(l1-19968) < 20902)|base.B2i32(uint32(l1-12321) < 9)) != 0 {
		c = H
		d = e
		goto a
	}
	j1 = 10634008
	if uint32(l1) <= 65535 {
		goto d7
	}
	ac = *(*int32)(unsafe.Add(b, _consts[87]))
	hp = 0
	if base.B2i32(ac == hp)|base.B2i32(ac <= hp) != 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(b, _consts[88]))
	ad = ac - 1
	ae = 0
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(uint32(ad+ae) >> 1)
	hq = j5 + af<<3
	j6 = *(*int32)(unsafe.Add(b, uint32(hq)))
	if uint32(l1) < uint32(j6) {
		goto d9
	}
	j7 = *(*int32)(unsafe.Add(b, uint32(hq)+4))
	if uint32(l1) <= uint32(j7) {
		goto ea
	}
	ag = ad
	ah = af + 1
eb:
	if ah <= ag {
		ad = ag
		ae = ah
		goto d8
	}
J:
	ai = 0
aA:
	if ai != 0 {
		c = H
		d = e
		goto a
	}
	k = H
ec:
	hr = l1 - 45
	if uint32(hr) <= 13 {
		goto bn
	}
	goto S
aI:
	e = 1
	goto P
O:
	if l1 <= 255 {
		goto ed
	}
	jN = 10633524
	if uint32(l1) <= 65535 {
		goto ee
	}
	z = *(*int32)(unsafe.Add(b, _consts[85]))
	hh = 0
	if base.B2i32(z == hh)|base.B2i32(z <= hh) != 0 {
		goto K
	}
	jR = *(*int32)(unsafe.Add(b, _consts[86]))
	A = z - 1
	B = 0
ef:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(uint32(A+B) >> 1)
	hi = jR + C<<3
	jS = *(*int32)(unsafe.Add(b, uint32(hi)))
	if uint32(l1) < uint32(jS) {
		goto eg
	}
	jT = *(*int32)(unsafe.Add(b, uint32(hi)+4))
	if uint32(l1) <= uint32(jT) {
		goto eh
	}
	D = A
	E = C + 1
ei:
	if E <= D {
		A = D
		B = E
		goto ef
	}
K:
	F = 0
aB:
	if F|base.B2i32(l1 == 12295)|(base.B2i32(uint32(l1-19968) < 20902)|base.B2i32(uint32(l1-12321) < 9)) != 0 {
		c = 1
		d = i
		goto a
	}
ej:
	c = base.B2i32(l1 == 58)
	d = i
	goto a
aH:
	i = 1
	goto O
N:
	if uint32(l1) <= 13 {
		goto ek
	}
el:
	c = base.B2i32(l1 == 32)
	d = s
	goto a
aG:
	s = 1
	goto N
aE:
	m.StepsLeft = a
	return base.B2i32(l1 <= l3) & base.B2i32(l2 <= l1)
aF:
	m.StepsLeft = a
	return base.B2i32(l1 != 10) & base.B2i32(l1 != 13)
ek:
	hd = 1
	if hd<<(uint(l1)%32)&9728 != 0 {
		c = hd
		d = s
		goto a
	}
	goto el
ed:
	he = 1
	if base.B2i32(uint32(l1-192) < 23)|base.B2i32(uint32(l1&-33-65) < 26)|(base.B2i32(l1 == 95)|base.B2i32(247 < l1)) != 0 {
		c = he
		d = i
		goto a
	}
	if 31 <= uint32(l1-216) {
		goto ej
	}
	c = he
	d = i
	goto a
ee:
	t = *(*int32)(unsafe.Add(b, _consts[89]))
	hf = 0
	if base.B2i32(t == hf)|base.B2i32(t <= hf) != 0 {
		goto K
	}
	jO = *(*int32)(unsafe.Add(b, _consts[90]))
	u = t - 1
	v = 0
em:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(uint32(u+v) >> 1)
	hg = jO + w<<2
	jP = int32(*(*uint16)(unsafe.Add(b, uint32(hg))))
	if l1 < jP {
		goto en
	}
	jQ = int32(*(*uint16)(unsafe.Add(b, uint32(hg)+2)))
	if uint32(l1&65535) <= uint32(jQ) {
		goto eo
	}
	x = u
	y = w + 1
ep:
	if y <= x {
		u = x
		v = y
		goto em
	}
	goto K
en:
	x = w - 1
	y = v
	goto ep
eo:
	F = 1
	goto aB
eg:
	D = C - 1
	E = B
	goto ei
eh:
	F = 1
	goto aB
d1:
	G = 1
	if base.B2i32(uint32(l1-192) < 23)|base.B2i32(uint32(l1&-33-65) < 26)|(base.B2i32(uint32(l1-48) < 10)|base.B2i32(247 < l1)) != 0 {
		c = G
		d = e
		goto a
	}
	if 31 <= uint32(l1-216) {
		k = G
		goto ec
	}
	c = G
	d = e
	goto a
d2:
	I = *(*int32)(unsafe.Add(b, _consts[89]))
	hj = 0
	if base.B2i32(I == hj)|base.B2i32(I <= hj) != 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(b, _consts[90]))
	J = I - 1
	K = 0
eq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(uint32(J+K) >> 1)
	hk = jV + L<<2
	jW = int32(*(*uint16)(unsafe.Add(b, uint32(hk))))
	if l1 < jW {
		goto er
	}
	jX = int32(*(*uint16)(unsafe.Add(b, uint32(hk)+2)))
	if uint32(l1&65535) <= uint32(jX) {
		goto es
	}
	N = J
	O = L + 1
et:
	if O <= N {
		J = N
		K = O
		goto eq
	}
	goto I
er:
	N = L - 1
	O = K
	goto et
es:
	V = 1
	goto az
d4:
	T = S - 1
	U = R
	goto d6
d5:
	V = 1
	goto az
d7:
	W = *(*int32)(unsafe.Add(b, _consts[91]))
	hn = 0
	if base.B2i32(W == hn)|base.B2i32(W <= hn) != 0 {
		goto J
	}
	j2 = *(*int32)(unsafe.Add(b, _consts[92]))
	X = W - 1
	Y = 0
eu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(uint32(X+Y) >> 1)
	ho = j2 + Z<<2
	j3 = int32(*(*uint16)(unsafe.Add(b, uint32(ho))))
	if l1 < j3 {
		goto ev
	}
	j4 = int32(*(*uint16)(unsafe.Add(b, uint32(ho)+2)))
	if uint32(l1&65535) <= uint32(j4) {
		goto ew
	}
	aa = X
	ab = Z + 1
ex:
	if ab <= aa {
		X = aa
		Y = ab
		goto eu
	}
	goto J
ev:
	aa = Z - 1
	ab = Y
	goto ex
ew:
	ai = 1
	goto aA
d9:
	ag = af - 1
	ah = ae
	goto eb
ea:
	ai = 1
	goto aA
dW:
	aj = *(*int32)(unsafe.Add(b, _consts[93]))
	ht = 0
	if base.B2i32(aj == ht)|base.B2i32(aj <= ht) != 0 {
		goto H
	}
	j9 = *(*int32)(unsafe.Add(b, _consts[94]))
	ak = aj - 1
	al = 0
ey:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(uint32(ak+al) >> 1)
	hu = j9 + am<<2
	ka = int32(*(*uint16)(unsafe.Add(b, uint32(hu))))
	if l1 < ka {
		goto ez
	}
	kb = int32(*(*uint16)(unsafe.Add(b, uint32(hu)+2)))
	if uint32(l1&65535) <= uint32(kb) {
		goto eA
	}
	an = ak
	ao = am + 1
eB:
	if ao <= an {
		ak = an
		al = ao
		goto ey
	}
	goto H
ez:
	an = am - 1
	ao = al
	goto eB
eA:
	av = 1
	goto ay
dY:
	at = as - 1
	au = ar
	goto d0
dZ:
	av = 1
	goto ay
dH:
	aw = *(*int32)(unsafe.Add(b, _consts[95]))
	hx = 0
	if base.B2i32(aw == hx)|base.B2i32(aw <= hx) != 0 {
		goto E
	}
	kg = *(*int32)(unsafe.Add(b, _consts[96]))
	ax = aw - 1
	ay = 0
eC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(uint32(ax+ay) >> 1)
	hy = kg + az<<2
	kh = int32(*(*uint16)(unsafe.Add(b, uint32(hy))))
	if l1 < kh {
		goto eD
	}
	ki = int32(*(*uint16)(unsafe.Add(b, uint32(hy)+2)))
	if uint32(l1&65535) <= uint32(ki) {
		goto eE
	}
	aA = ax
	aB = az + 1
eF:
	if aB <= aA {
		ax = aA
		ay = aB
		goto eC
	}
	goto E
eD:
	aA = az - 1
	aB = ay
	goto eF
eE:
	n = 1
	goto av
dJ:
	aG = aF - 1
	aH = aE
	goto dL
dK:
	n = 1
	goto av
dM:
	aI = *(*int32)(unsafe.Add(b, _consts[97]))
	hB = 0
	if base.B2i32(aI == hB)|base.B2i32(aI <= hB) != 0 {
		goto F
	}
	kn = *(*int32)(unsafe.Add(b, _consts[98]))
	aJ = aI - 1
	aK = 0
eG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(uint32(aJ+aK) >> 1)
	hC = kn + aL<<2
	ko = int32(*(*uint16)(unsafe.Add(b, uint32(hC))))
	if l1 < ko {
		goto eH
	}
	kp = int32(*(*uint16)(unsafe.Add(b, uint32(hC)+2)))
	if uint32(l1&65535) <= uint32(kp) {
		goto eI
	}
	aM = aJ
	aN = aL + 1
eJ:
	if aN <= aM {
		aJ = aM
		aK = aN
		goto eG
	}
	goto F
eH:
	aM = aL - 1
	aN = aK
	goto eJ
eI:
	o = 1
	goto aw
dO:
	aS = aR - 1
	aT = aQ
	goto dQ
dP:
	o = 1
	goto aw
dR:
	aU = *(*int32)(unsafe.Add(b, _consts[99]))
	hF = 0
	if base.B2i32(aU == hF)|base.B2i32(aU <= hF) != 0 {
		goto G
	}
	ku = *(*int32)(unsafe.Add(b, _consts[100]))
	aV = aU - 1
	aW = 0
eK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(uint32(aV+aW) >> 1)
	hG = ku + aX<<2
	kv = int32(*(*uint16)(unsafe.Add(b, uint32(hG))))
	if l1 < kv {
		goto eL
	}
	kw = int32(*(*uint16)(unsafe.Add(b, uint32(hG)+2)))
	if uint32(l1&65535) <= uint32(kw) {
		goto eM
	}
	aY = aV
	aZ = aX + 1
eN:
	if aZ <= aY {
		aV = aY
		aW = aZ
		goto eK
	}
	goto G
eL:
	aY = aX - 1
	aZ = aW
	goto eN
eM:
	a6 = 1
	goto ax
dT:
	a4 = a3 - 1
	a5 = a2
	goto dV
dU:
	a6 = 1
	goto ax
dC:
	a7 = *(*int32)(unsafe.Add(b, _consts[101]))
	hJ = 0
	if base.B2i32(a7 == hJ)|base.B2i32(a7 <= hJ) != 0 {
		goto D
	}
	kB = *(*int32)(unsafe.Add(b, _consts[102]))
	a8 = a7 - 1
	a9 = 0
eO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(uint32(a8+a9) >> 1)
	hK = kB + ba<<2
	kC = int32(*(*uint16)(unsafe.Add(b, uint32(hK))))
	if l1 < kC {
		goto eP
	}
	kD = int32(*(*uint16)(unsafe.Add(b, uint32(hK)+2)))
	if uint32(l1&65535) <= uint32(kD) {
		goto eQ
	}
	bb = a8
	bc = ba + 1
eR:
	if bc <= bb {
		a8 = bb
		a9 = bc
		goto eO
	}
	goto D
eP:
	bb = ba - 1
	bc = a9
	goto eR
eQ:
	bj = 1
	goto au
dE:
	bh = bg - 1
	bi = bf
	goto dG
dF:
	bj = 1
	goto au
dx:
	bk = *(*int32)(unsafe.Add(b, _consts[103]))
	hN = 0
	if base.B2i32(bk == hN)|base.B2i32(bk <= hN) != 0 {
		goto C
	}
	kI = *(*int32)(unsafe.Add(b, _consts[104]))
	bl = bk - 1
	bm = 0
eS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(uint32(bl+bm) >> 1)
	hO = kI + bn<<2
	kJ = int32(*(*uint16)(unsafe.Add(b, uint32(hO))))
	if l1 < kJ {
		goto eT
	}
	kK = int32(*(*uint16)(unsafe.Add(b, uint32(hO)+2)))
	if uint32(l1&65535) <= uint32(kK) {
		goto eU
	}
	bo = bl
	bp = bn + 1
eV:
	if bp <= bo {
		bl = bo
		bm = bp
		goto eS
	}
	goto C
eT:
	bo = bn - 1
	bp = bm
	goto eV
eU:
	bw = 1
	goto at
dz:
	bu = bt - 1
	bv = bs
	goto dB
dA:
	bw = 1
	goto at
ds:
	bx = *(*int32)(unsafe.Add(b, _consts[105]))
	hR = 0
	if base.B2i32(bx == hR)|base.B2i32(bx <= hR) != 0 {
		goto B
	}
	kP = *(*int32)(unsafe.Add(b, _consts[106]))
	by = bx - 1
	bz = 0
eW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(uint32(by+bz) >> 1)
	hS = kP + bA<<2
	kQ = int32(*(*uint16)(unsafe.Add(b, uint32(hS))))
	if l1 < kQ {
		goto eX
	}
	kR = int32(*(*uint16)(unsafe.Add(b, uint32(hS)+2)))
	if uint32(l1&65535) <= uint32(kR) {
		goto eY
	}
	bB = by
	bC = bA + 1
eZ:
	if bC <= bB {
		by = bB
		bz = bC
		goto eW
	}
	goto B
eX:
	bB = bA - 1
	bC = bz
	goto eZ
eY:
	bJ = 1
	goto as
du:
	bH = bG - 1
	bI = bF
	goto dw
dv:
	bJ = 1
	goto as
dn:
	bK = *(*int32)(unsafe.Add(b, _consts[107]))
	hV = 0
	if base.B2i32(bK == hV)|base.B2i32(bK <= hV) != 0 {
		goto A
	}
	kW = *(*int32)(unsafe.Add(b, _consts[108]))
	bL = bK - 1
	bM = 0
e0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(uint32(bL+bM) >> 1)
	hW = kW + bN<<2
	kX = int32(*(*uint16)(unsafe.Add(b, uint32(hW))))
	if l1 < kX {
		goto e1
	}
	kY = int32(*(*uint16)(unsafe.Add(b, uint32(hW)+2)))
	if uint32(l1&65535) <= uint32(kY) {
		goto e2
	}
	bO = bL
	bP = bN + 1
e3:
	if bP <= bO {
		bL = bO
		bM = bP
		goto e0
	}
	goto A
e1:
	bO = bN - 1
	bP = bM
	goto e3
e2:
	bW = 1
	goto ar
dp:
	bU = bT - 1
	bV = bS
	goto dr
dq:
	bW = 1
	goto ar
di:
	bX = *(*int32)(unsafe.Add(b, _consts[109]))
	hZ = 0
	if base.B2i32(bX == hZ)|base.B2i32(bX <= hZ) != 0 {
		goto z
	}
	k3 = *(*int32)(unsafe.Add(b, _consts[110]))
	bY = bX - 1
	bZ = 0
e4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(uint32(bY+bZ) >> 1)
	h0 = k3 + b0<<2
	k4 = int32(*(*uint16)(unsafe.Add(b, uint32(h0))))
	if l1 < k4 {
		goto e5
	}
	k5 = int32(*(*uint16)(unsafe.Add(b, uint32(h0)+2)))
	if uint32(l1&65535) <= uint32(k5) {
		goto e6
	}
	b1 = bY
	b2 = b0 + 1
e7:
	if b2 <= b1 {
		bY = b1
		bZ = b2
		goto e4
	}
	goto z
e5:
	b1 = b0 - 1
	b2 = bZ
	goto e7
e6:
	b9 = 1
	goto aq
dk:
	b7 = b6 - 1
	b8 = b5
	goto dm
dl:
	b9 = 1
	goto aq
dd:
	ca = *(*int32)(unsafe.Add(b, _consts[111]))
	h3 = 0
	if base.B2i32(ca == h3)|base.B2i32(ca <= h3) != 0 {
		goto y
	}
	la = *(*int32)(unsafe.Add(b, _consts[112]))
	cb = ca - 1
	cc = 0
e8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = int32(uint32(cb+cc) >> 1)
	h4 = la + cd<<2
	lb = int32(*(*uint16)(unsafe.Add(b, uint32(h4))))
	if l1 < lb {
		goto e9
	}
	lc = int32(*(*uint16)(unsafe.Add(b, uint32(h4)+2)))
	if uint32(l1&65535) <= uint32(lc) {
		goto fa
	}
	ce = cb
	cf = cd + 1
fb:
	if cf <= ce {
		cb = ce
		cc = cf
		goto e8
	}
	goto y
e9:
	ce = cd - 1
	cf = cc
	goto fb
fa:
	cm = 1
	goto ap
df:
	ck = cj - 1
	cl = ci
	goto dh
dg:
	cm = 1
	goto ap
c8:
	cn = *(*int32)(unsafe.Add(b, _consts[113]))
	h7 = 0
	if base.B2i32(cn == h7)|base.B2i32(cn <= h7) != 0 {
		goto x
	}
	lh = *(*int32)(unsafe.Add(b, _consts[114]))
	co = cn - 1
	cp = 0
fc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(uint32(co+cp) >> 1)
	h8 = lh + cq<<2
	li = int32(*(*uint16)(unsafe.Add(b, uint32(h8))))
	if l1 < li {
		goto fd
	}
	lj = int32(*(*uint16)(unsafe.Add(b, uint32(h8)+2)))
	if uint32(l1&65535) <= uint32(lj) {
		goto fe
	}
	cr = co
	cs = cq + 1
ff:
	if cs <= cr {
		co = cr
		cp = cs
		goto fc
	}
	goto x
fd:
	cr = cq - 1
	cs = cp
	goto ff
fe:
	cz = 1
	goto ao
da:
	cx = cw - 1
	cy = cv
	goto dc
db:
	cz = 1
	goto ao
c3:
	cA = *(*int32)(unsafe.Add(b, _consts[115]))
	ib = 0
	if base.B2i32(cA == ib)|base.B2i32(cA <= ib) != 0 {
		goto w
	}
	lo = *(*int32)(unsafe.Add(b, _consts[116]))
	cB = cA - 1
	cC = 0
fg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = int32(uint32(cB+cC) >> 1)
	ic = lo + cD<<2
	lp = int32(*(*uint16)(unsafe.Add(b, uint32(ic))))
	if l1 < lp {
		goto fh
	}
	lq = int32(*(*uint16)(unsafe.Add(b, uint32(ic)+2)))
	if uint32(l1&65535) <= uint32(lq) {
		goto fi
	}
	cE = cB
	cF = cD + 1
fj:
	if cF <= cE {
		cB = cE
		cC = cF
		goto fg
	}
	goto w
fh:
	cE = cD - 1
	cF = cC
	goto fj
fi:
	cM = 1
	goto an
c5:
	cK = cJ - 1
	cL = cI
	goto c7
c6:
	cM = 1
	goto an
cY:
	cN = *(*int32)(unsafe.Add(b, _consts[117]))
	ig = 0
	if base.B2i32(cN == ig)|base.B2i32(cN <= ig) != 0 {
		goto v
	}
	lv = *(*int32)(unsafe.Add(b, _consts[118]))
	cO = cN - 1
	cP = 0
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(uint32(cO+cP) >> 1)
	ih = lv + cQ<<2
	lw = int32(*(*uint16)(unsafe.Add(b, uint32(ih))))
	if l1 < lw {
		goto fl
	}
	lx = int32(*(*uint16)(unsafe.Add(b, uint32(ih)+2)))
	if uint32(l1&65535) <= uint32(lx) {
		goto fm
	}
	cR = cO
	cS = cQ + 1
fn:
	if cS <= cR {
		cO = cR
		cP = cS
		goto fk
	}
	goto v
fl:
	cR = cQ - 1
	cS = cP
	goto fn
fm:
	cZ = 1
	goto am
c0:
	cX = cW - 1
	cY = cV
	goto c2
c1:
	cZ = 1
	goto am
cT:
	c0 = *(*int32)(unsafe.Add(b, _consts[119]))
	ik = 0
	if base.B2i32(c0 == ik)|base.B2i32(c0 <= ik) != 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(b, _consts[120]))
	c1 = c0 - 1
	c2 = 0
fo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = int32(uint32(c1+c2) >> 1)
	il = lC + c3<<2
	lD = int32(*(*uint16)(unsafe.Add(b, uint32(il))))
	if l1 < lD {
		goto fp
	}
	lE = int32(*(*uint16)(unsafe.Add(b, uint32(il)+2)))
	if uint32(l1&65535) <= uint32(lE) {
		goto fq
	}
	c4 = c1
	c5 = c3 + 1
fr:
	if c5 <= c4 {
		c1 = c4
		c2 = c5
		goto fo
	}
	goto u
fp:
	c4 = c3 - 1
	c5 = c2
	goto fr
fq:
	dc = 1
	goto al
cV:
	da = c9 - 1
	db = c8
	goto cX
cW:
	dc = 1
	goto al
cO:
	dd = *(*int32)(unsafe.Add(b, _consts[93]))
	io = 0
	if base.B2i32(dd == io)|base.B2i32(dd <= io) != 0 {
		goto t
	}
	lJ = *(*int32)(unsafe.Add(b, _consts[94]))
	de = dd - 1
	df = 0
fs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dg = int32(uint32(de+df) >> 1)
	ip = lJ + dg<<2
	lK = int32(*(*uint16)(unsafe.Add(b, uint32(ip))))
	if l1 < lK {
		goto ft
	}
	lL = int32(*(*uint16)(unsafe.Add(b, uint32(ip)+2)))
	if uint32(l1&65535) <= uint32(lL) {
		goto fu
	}
	dh = de
	di = dg + 1
fv:
	if di <= dh {
		de = dh
		df = di
		goto fs
	}
	goto t
ft:
	dh = dg - 1
	di = df
	goto fv
fu:
	dp = 1
	goto ak
cQ:
	dn = dm - 1
	do = dl
	goto cS
cR:
	dp = 1
	goto ak
cJ:
	dq = *(*int32)(unsafe.Add(b, _consts[121]))
	it = 0
	if base.B2i32(dq == it)|base.B2i32(dq <= it) != 0 {
		goto s
	}
	lQ = *(*int32)(unsafe.Add(b, _consts[122]))
	dr = dq - 1
	ds = 0
fw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dt = int32(uint32(dr+ds) >> 1)
	iu = lQ + dt<<2
	lR = int32(*(*uint16)(unsafe.Add(b, uint32(iu))))
	if l1 < lR {
		goto fx
	}
	lS = int32(*(*uint16)(unsafe.Add(b, uint32(iu)+2)))
	if uint32(l1&65535) <= uint32(lS) {
		goto fy
	}
	du = dr
	dv = dt + 1
fz:
	if dv <= du {
		dr = du
		ds = dv
		goto fw
	}
	goto s
fx:
	du = dt - 1
	dv = ds
	goto fz
fy:
	dC = 1
	goto aj
cL:
	dA = dz - 1
	dB = dy
	goto cN
cM:
	dC = 1
	goto aj
cE:
	dD = *(*int32)(unsafe.Add(b, _consts[95]))
	ix = 0
	if base.B2i32(dD == ix)|base.B2i32(dD <= ix) != 0 {
		goto r
	}
	lX = *(*int32)(unsafe.Add(b, _consts[96]))
	dE = dD - 1
	dF = 0
fA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dG = int32(uint32(dE+dF) >> 1)
	iy = lX + dG<<2
	lY = int32(*(*uint16)(unsafe.Add(b, uint32(iy))))
	if l1 < lY {
		goto fB
	}
	lZ = int32(*(*uint16)(unsafe.Add(b, uint32(iy)+2)))
	if uint32(l1&65535) <= uint32(lZ) {
		goto fC
	}
	dH = dE
	dI = dG + 1
fD:
	if dI <= dH {
		dE = dH
		dF = dI
		goto fA
	}
	goto r
fB:
	dH = dG - 1
	dI = dF
	goto fD
fC:
	dP = 1
	goto ai
cG:
	dN = dM - 1
	dO = dL
	goto cI
cH:
	dP = 1
	goto ai
cA:
	iD = base.B2i32(uint32(iC) <= 21)
	goto cB
cC:
	iE = iB
	goto cD
cv:
	dQ = *(*int32)(unsafe.Add(b, _consts[123]))
	iF = 0
	if base.B2i32(dQ == iF)|base.B2i32(dQ <= iF) != 0 {
		goto q
	}
	l9 = *(*int32)(unsafe.Add(b, _consts[124]))
	dR = dQ - 1
	dS = 0
fE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = int32(uint32(dR+dS) >> 1)
	iG = l9 + dT<<2
	ma = int32(*(*uint16)(unsafe.Add(b, uint32(iG))))
	if l1 < ma {
		goto fF
	}
	mb = int32(*(*uint16)(unsafe.Add(b, uint32(iG)+2)))
	if uint32(l1&65535) <= uint32(mb) {
		goto fG
	}
	dU = dR
	dV = dT + 1
fH:
	if dV <= dU {
		dR = dU
		dS = dV
		goto fE
	}
	goto q
fF:
	dU = dT - 1
	dV = dS
	goto fH
fG:
	d2 = 1
	goto ah
cx:
	d0 = dZ - 1
	d1 = dY
	goto cz
cy:
	d2 = 1
	goto ah
cq:
	d3 = *(*int32)(unsafe.Add(b, _consts[125]))
	iJ = 0
	if base.B2i32(d3 == iJ)|base.B2i32(d3 <= iJ) != 0 {
		goto p
	}
	mg = *(*int32)(unsafe.Add(b, _consts[126]))
	d4 = d3 - 1
	d5 = 0
fI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(uint32(d4+d5) >> 1)
	iK = mg + d6<<2
	mh = int32(*(*uint16)(unsafe.Add(b, uint32(iK))))
	if l1 < mh {
		goto fJ
	}
	mi = int32(*(*uint16)(unsafe.Add(b, uint32(iK)+2)))
	if uint32(l1&65535) <= uint32(mi) {
		goto fK
	}
	d7 = d4
	d8 = d6 + 1
fL:
	if d8 <= d7 {
		d4 = d7
		d5 = d8
		goto fI
	}
	goto p
fJ:
	d7 = d6 - 1
	d8 = d5
	goto fL
fK:
	ef = 1
	goto ag
cs:
	ed = ec - 1
	ee = eb
	goto cu
ct:
	ef = 1
	goto ag
cl:
	eg = *(*int32)(unsafe.Add(b, _consts[127]))
	iN = 0
	if base.B2i32(eg == iN)|base.B2i32(eg <= iN) != 0 {
		goto o
	}
	mn = *(*int32)(unsafe.Add(b, _consts[128]))
	eh = eg - 1
	ei = 0
fM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ej = int32(uint32(eh+ei) >> 1)
	iO = mn + ej<<2
	mo = int32(*(*uint16)(unsafe.Add(b, uint32(iO))))
	if l1 < mo {
		goto fN
	}
	mp = int32(*(*uint16)(unsafe.Add(b, uint32(iO)+2)))
	if uint32(l1&65535) <= uint32(mp) {
		goto fO
	}
	ek = eh
	el = ej + 1
fP:
	if el <= ek {
		eh = ek
		ei = el
		goto fM
	}
	goto o
fN:
	ek = ej - 1
	el = ei
	goto fP
fO:
	es = 1
	goto af
cn:
	eq = ep - 1
	er = eo
	goto cp
co:
	es = 1
	goto af
cf:
	eu = *(*int32)(unsafe.Add(b, _consts[129]))
	iT = 0
	if base.B2i32(eu == iT)|base.B2i32(eu <= iT) != 0 {
		goto n
	}
	mu = *(*int32)(unsafe.Add(b, _consts[130]))
	ev = eu - 1
	ew = 0
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(uint32(ev+ew) >> 1)
	iU = mu + ex<<2
	mv = int32(*(*uint16)(unsafe.Add(b, uint32(iU))))
	if l1 < mv {
		goto fR
	}
	mw = int32(*(*uint16)(unsafe.Add(b, uint32(iU)+2)))
	if uint32(l1&65535) <= uint32(mw) {
		goto fS
	}
	ey = ev
	ez = ex + 1
fT:
	if ez <= ey {
		ev = ey
		ew = ez
		goto fQ
	}
	goto n
fR:
	ey = ex - 1
	ez = ew
	goto fT
fS:
	eG = 1
	goto ae
ch:
	eE = eD - 1
	eF = eC
	goto cj
ci:
	eG = 1
	goto ae
ca:
	eH = *(*int32)(unsafe.Add(b, _consts[97]))
	iX = 0
	if base.B2i32(eH == iX)|base.B2i32(eH <= iX) != 0 {
		goto m
	}
	mB = *(*int32)(unsafe.Add(b, _consts[98]))
	eI = eH - 1
	eJ = 0
fU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eK = int32(uint32(eI+eJ) >> 1)
	iY = mB + eK<<2
	mC = int32(*(*uint16)(unsafe.Add(b, uint32(iY))))
	if l1 < mC {
		goto fV
	}
	mD = int32(*(*uint16)(unsafe.Add(b, uint32(iY)+2)))
	if uint32(l1&65535) <= uint32(mD) {
		goto fW
	}
	eL = eI
	eM = eK + 1
fX:
	if eM <= eL {
		eI = eL
		eJ = eM
		goto fU
	}
	goto m
fV:
	eL = eK - 1
	eM = eJ
	goto fX
fW:
	eT = 1
	goto ad
cc:
	eR = eQ - 1
	eS = eP
	goto ce
cd:
	eT = 1
	goto ad
b8:
	if l1 == 32 {
		j = p
		goto d
	}
	if l1 != 160 {
		goto b9
	}
	j = p
	goto d
b3:
	eU = *(*int32)(unsafe.Add(b, _consts[131]))
	i1 = 0
	if base.B2i32(eU == i1)|base.B2i32(eU <= i1) != 0 {
		goto l
	}
	mI = *(*int32)(unsafe.Add(b, _consts[132]))
	eV = eU - 1
	eW = 0
fY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eX = int32(uint32(eV+eW) >> 1)
	i2 = mI + eX<<2
	mJ = int32(*(*uint16)(unsafe.Add(b, uint32(i2))))
	if l1 < mJ {
		goto fZ
	}
	mK = int32(*(*uint16)(unsafe.Add(b, uint32(i2)+2)))
	if uint32(l1&65535) <= uint32(mK) {
		goto f0
	}
	eY = eV
	eZ = eX + 1
f1:
	if eZ <= eY {
		eV = eY
		eW = eZ
		goto fY
	}
	goto l
fZ:
	eY = eX - 1
	eZ = eW
	goto f1
f0:
	e6 = 1
	goto ac
b5:
	e4 = e3 - 1
	e5 = e2
	goto b7
b6:
	e6 = 1
	goto ac
bY:
	e7 = *(*int32)(unsafe.Add(b, _consts[133]))
	i5 = 0
	if base.B2i32(e7 == i5)|base.B2i32(e7 <= i5) != 0 {
		goto k
	}
	mP = *(*int32)(unsafe.Add(b, _consts[134]))
	e8 = e7 - 1
	e9 = 0
f2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fa = int32(uint32(e8+e9) >> 1)
	i6 = mP + fa<<2
	mQ = int32(*(*uint16)(unsafe.Add(b, uint32(i6))))
	if l1 < mQ {
		goto f3
	}
	mR = int32(*(*uint16)(unsafe.Add(b, uint32(i6)+2)))
	if uint32(l1&65535) <= uint32(mR) {
		goto f4
	}
	fb = e8
	fc = fa + 1
f5:
	if fc <= fb {
		e8 = fb
		e9 = fc
		goto f2
	}
	goto k
f3:
	fb = fa - 1
	fc = e9
	goto f5
f4:
	fj = 1
	goto ab
b0:
	fh = fg - 1
	fi = ff
	goto b2
b1:
	fj = 1
	goto ab
bT:
	fk = *(*int32)(unsafe.Add(b, _consts[135]))
	i9 = 0
	if base.B2i32(fk == i9)|base.B2i32(fk <= i9) != 0 {
		goto j
	}
	mW = *(*int32)(unsafe.Add(b, _consts[136]))
	fl = fk - 1
	fm = 0
f6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fn = int32(uint32(fl+fm) >> 1)
	ja = mW + fn<<2
	mX = int32(*(*uint16)(unsafe.Add(b, uint32(ja))))
	if l1 < mX {
		goto f7
	}
	mY = int32(*(*uint16)(unsafe.Add(b, uint32(ja)+2)))
	if uint32(l1&65535) <= uint32(mY) {
		goto f8
	}
	fo = fl
	fp = fn + 1
f9:
	if fp <= fo {
		fl = fo
		fm = fp
		goto f6
	}
	goto j
f7:
	fo = fn - 1
	fp = fm
	goto f9
f8:
	fw = 1
	goto aa
bV:
	fu = ft - 1
	fv = fs
	goto bX
bW:
	fw = 1
	goto aa
bO:
	fx = *(*int32)(unsafe.Add(b, _consts[137]))
	jd = 0
	if base.B2i32(fx == jd)|base.B2i32(fx <= jd) != 0 {
		goto i
	}
	m3 = *(*int32)(unsafe.Add(b, _consts[138]))
	fy = fx - 1
	fz = 0
ga:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fA = int32(uint32(fy+fz) >> 1)
	je = m3 + fA<<2
	m4 = int32(*(*uint16)(unsafe.Add(b, uint32(je))))
	if l1 < m4 {
		goto gb
	}
	m5 = int32(*(*uint16)(unsafe.Add(b, uint32(je)+2)))
	if uint32(l1&65535) <= uint32(m5) {
		goto gc
	}
	fB = fy
	fC = fA + 1
gd:
	if fC <= fB {
		fy = fB
		fz = fC
		goto ga
	}
	goto i
gb:
	fB = fA - 1
	fC = fz
	goto gd
gc:
	fJ = 1
	goto Z
bQ:
	fH = fG - 1
	fI = fF
	goto bS
bR:
	fJ = 1
	goto Z
bJ:
	fK = *(*int32)(unsafe.Add(b, _consts[139]))
	jh = 0
	if base.B2i32(fK == jh)|base.B2i32(fK <= jh) != 0 {
		goto h
	}
	na = *(*int32)(unsafe.Add(b, _consts[140]))
	fL = fK - 1
	fM = 0
ge:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fN = int32(uint32(fL+fM) >> 1)
	ji = na + fN<<2
	nb = int32(*(*uint16)(unsafe.Add(b, uint32(ji))))
	if l1 < nb {
		goto gf
	}
	nc = int32(*(*uint16)(unsafe.Add(b, uint32(ji)+2)))
	if uint32(l1&65535) <= uint32(nc) {
		goto gg
	}
	fO = fL
	fP = fN + 1
gh:
	if fP <= fO {
		fL = fO
		fM = fP
		goto ge
	}
	goto h
gf:
	fO = fN - 1
	fP = fM
	goto gh
gg:
	fW = 1
	goto Y
bL:
	fU = fT - 1
	fV = fS
	goto bN
bM:
	fW = 1
	goto Y
bE:
	fX = *(*int32)(unsafe.Add(b, _consts[99]))
	jl = 0
	if base.B2i32(fX == jl)|base.B2i32(fX <= jl) != 0 {
		goto g
	}
	nh = *(*int32)(unsafe.Add(b, _consts[100]))
	fY = fX - 1
	fZ = 0
gi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f0 = int32(uint32(fY+fZ) >> 1)
	jm = nh + f0<<2
	ni = int32(*(*uint16)(unsafe.Add(b, uint32(jm))))
	if l1 < ni {
		goto gj
	}
	nj = int32(*(*uint16)(unsafe.Add(b, uint32(jm)+2)))
	if uint32(l1&65535) <= uint32(nj) {
		goto gk
	}
	f1 = fY
	f2 = f0 + 1
gl:
	if f2 <= f1 {
		fY = f1
		fZ = f2
		goto gi
	}
	goto g
gj:
	f1 = f0 - 1
	f2 = fZ
	goto gl
gk:
	f9 = 1
	goto X
bG:
	f7 = f6 - 1
	f8 = f5
	goto bI
bH:
	f9 = 1
	goto X
bz:
	ga = *(*int32)(unsafe.Add(b, _consts[141]))
	jp = 0
	if base.B2i32(ga == jp)|base.B2i32(ga <= jp) != 0 {
		goto f
	}
	no = *(*int32)(unsafe.Add(b, _consts[142]))
	gb = ga - 1
	gc = 0
gm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gd = int32(uint32(gb+gc) >> 1)
	jq = no + gd<<2
	np = int32(*(*uint16)(unsafe.Add(b, uint32(jq))))
	if l1 < np {
		goto gn
	}
	nq = int32(*(*uint16)(unsafe.Add(b, uint32(jq)+2)))
	if uint32(l1&65535) <= uint32(nq) {
		goto gp
	}
	ge = gb
	gf = gd + 1
gq:
	if gf <= ge {
		gb = ge
		gc = gf
		goto gm
	}
	goto f
gn:
	ge = gd - 1
	gf = gc
	goto gq
gp:
	gm = 1
	goto W
bB:
	gk = gj - 1
	gl = gi
	goto bD
bC:
	gm = 1
	goto W
bs:
	nu = base.B2i32(r < 0)
	if r < 0 {
		goto gr
	}
	gx = gq + 1
gs:
	if r < 0 {
		goto gt
	}
	gy = gp
gu:
	if gx <= gy {
		gn = gx
		gp = gy
		goto bq
	}
	jD = -1
	goto by
gr:
	gx = gn
	goto gs
gt:
	gy = gq - 1
	goto gu
bt:
	gz = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[143])))
	jz = 0
	if base.B2i32(gz == jz)|base.B2i32(gz <= jz) != 0 {
		goto c
	}
	nv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[144])))
	gA = gz - 1
	gB = 0
gv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gC = int32(uint32(gA+gB) >> 1)
	jA = nv + gC<<2
	nw = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	if l1 < nw {
		goto gw
	}
	nx = int32(*(*uint16)(unsafe.Add(b, uint32(jA)+2)))
	if uint32(l1&65535) <= uint32(nx) {
		goto gx
	}
	gD = gA
	gE = gC + 1
gy:
	if gE <= gD {
		gA = gD
		gB = gE
		goto gv
	}
	goto c
gw:
	gD = gC - 1
	gE = gB
	goto gy
gx:
	gL = 1
	goto V
bv:
	gJ = gI - 1
	gK = gH
	goto bx
bw:
	gL = 1
	goto V
bl:
	nB = 10633932
	if uint32(l1) <= 65535 {
		goto gz
	}
	gS = *(*int32)(unsafe.Add(b, _consts[145]))
	jH = 0
	if base.B2i32(gS == jH)|base.B2i32(gS <= jH) != 0 {
		goto L
	}
	nF = *(*int32)(unsafe.Add(b, _consts[146]))
	gT = gS - 1
	gU = 0
gA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gV = int32(uint32(gT+gU) >> 1)
	jI = nF + gV<<3
	nG = *(*int32)(unsafe.Add(b, uint32(jI)))
	if uint32(l1) < uint32(nG) {
		goto gB
	}
	nH = *(*int32)(unsafe.Add(b, uint32(jI)+4))
	if uint32(l1) <= uint32(nH) {
		goto gC
	}
	gW = gT
	gX = gV + 1
gD:
	if gX <= gW {
		gT = gW
		gU = gX
		goto gA
	}
L:
	gY = 0
aC:
	if gY != 0 {
		c = k
		d = e
		goto a
	}
	nI = 10634072
	if uint32(l1) <= 65535 {
		goto gE
	}
	g5 = *(*int32)(unsafe.Add(b, _consts[147]))
	jL = 0
	if base.B2i32(g5 == jL)|base.B2i32(g5 <= jL) != 0 {
		goto M
	}
	nM = *(*int32)(unsafe.Add(b, _consts[148]))
	g6 = g5 - 1
	g7 = 0
gF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g8 = int32(uint32(g6+g7) >> 1)
	jM = nM + g8<<3
	nN = *(*int32)(unsafe.Add(b, uint32(jM)))
	if uint32(l1) < uint32(nN) {
		goto gG
	}
	nO = *(*int32)(unsafe.Add(b, uint32(jM)+4))
	if uint32(l1) <= uint32(nO) {
		goto gH
	}
	g9 = g6
	ha = g8 + 1
gI:
	if ha <= g9 {
		g6 = g9
		g7 = ha
		goto gF
	}
M:
	hb = 0
aD:
	c = base.B2i32(hb != 0)
	d = e
	goto a
gz:
	gM = *(*int32)(unsafe.Add(b, _consts[149]))
	jF = 0
	if base.B2i32(gM == jF)|base.B2i32(gM <= jF) != 0 {
		goto L
	}
	nC = *(*int32)(unsafe.Add(b, _consts[150]))
	gN = gM - 1
	gO = 0
gJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gP = int32(uint32(gN+gO) >> 1)
	jG = nC + gP<<2
	nD = int32(*(*uint16)(unsafe.Add(b, uint32(jG))))
	if l1 < nD {
		goto gK
	}
	nE = int32(*(*uint16)(unsafe.Add(b, uint32(jG)+2)))
	if uint32(l1&65535) <= uint32(nE) {
		goto gL
	}
	gQ = gN
	gR = gP + 1
gM:
	if gR <= gQ {
		gN = gQ
		gO = gR
		goto gJ
	}
	goto L
gK:
	gQ = gP - 1
	gR = gO
	goto gM
gL:
	gY = 1
	goto aC
gB:
	gW = gV - 1
	gX = gU
	goto gD
gC:
	gY = 1
	goto aC
gE:
	gZ = *(*int32)(unsafe.Add(b, _consts[151]))
	jJ = 0
	if base.B2i32(gZ == jJ)|base.B2i32(gZ <= jJ) != 0 {
		goto M
	}
	nJ = *(*int32)(unsafe.Add(b, _consts[152]))
	g0 = gZ - 1
	g1 = 0
gN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g2 = int32(uint32(g0+g1) >> 1)
	jK = nJ + g2<<2
	nK = int32(*(*uint16)(unsafe.Add(b, uint32(jK))))
	if l1 < nK {
		goto gO
	}
	nL = int32(*(*uint16)(unsafe.Add(b, uint32(jK)+2)))
	if uint32(l1&65535) <= uint32(nL) {
		goto gP
	}
	g3 = g0
	g4 = g2 + 1
gQ:
	if g4 <= g3 {
		g0 = g3
		g1 = g4
		goto gN
	}
	goto M
gO:
	g3 = g2 - 1
	g4 = g1
	goto gQ
gP:
	hb = 1
	goto aD
gG:
	g9 = g8 - 1
	ha = g7
	goto gI
gH:
	hb = 1
	goto aD
}
func Fn6116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bt, bu, bv, bw, bx, by, bz, bA, y, bB, i, h, an, ao, ap int32
	var z, aq, ar, A, as, at, K, bC, au, av, bD, aw, bE, ax, L, N int32
	var O, bF, f, ay, az, bG, aA, P, Q, bH, aB, aC, aD, aE, R, bI int32
	var bJ, d, aF, aG, aH, bK, aI, aJ, bL, aK, bM, bN, bO, s, bP, aL int32
	var aM, bQ, bR, aN, S, B, T, aO, C, aP, aQ, D, aR, aS, aT, U int32
	var bS, t, aU, aV, bT, bU, j, aW, V, W, X, bV, Y, bW, aX, q int32
	var Z, bX, bY, E, bZ, aa, aY, aZ, a0, a1, b0, a2, b1, u, a3, b2 int32
	var b3, b4, b5, b6, F, b7, G, ab, a4, b8, e, a5, b9, a6, k, c int32
	var a7, a8, ca, ac, a9, ba, cb, bb, cc, cd, g, v, ce, ad, ae, af int32
	var w, cf, cg, ch, ci, ag, H, x, n, bc, cj, bd, ck, cl, cm, I int32
	var be, cn, co, cp, r, ah, cq, cr, J, cs, ai, bf, bg, bh, bi, ct int32
	var aj, bj, cu, bk, bl, bm, cv, bn, bo, cw, ak, al, cx, o, bp, cy int32
	var bq, cz, cA, am, cB, p, br, cC, bs, cD, cE, cF int32
	_, _, _ = by, b4, ce
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if bv&64 != 0 {
		y = l
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 249 < bw-bx {
		y = l
		goto i
	}
	m.StepsLeft = b - 1
	by = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = bA
i:
	bB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	i = y
	h = bB
	an = 0
	ao = bt
	ap = bu
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z != 10 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ax = h
	L = bE + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	O = ax + N
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bF == 10 {
		ax = O
		L = L + N
		goto u
	}
	h = O
	goto f
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = W
	b8 = m.G0
	e = b8 - 352
	m.G0 = e
	m.StepsLeft = b - 1
	a5 = Fn6060(m, l0, e+28)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if a5 == 2097152 {
		goto w
	}
	a6 = a5
x:
	k = 0
	c = a6
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c == 38)|base.B2i32(c == 60) != 0 {
		goto c
	}
	if c <= 255 {
		goto z
	}
	if base.B2i32(uint32(c) < 55296)|base.B2i32(uint32(c-57344) < 8190) != 0 {
		goto j
	}
	if 1048576 <= uint32(c-65536) {
		goto c
	}
j:
	g = e + 32 + k
	v = 0
	if base.B2i32(g == v)|base.B2i32(c < v) != 0 {
		ag = v
		goto k
	}
	if 128 <= uint32(c) {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	ag = 1
k:
	H = ag
g:
	x = H + k
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cj == 10 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cl + 1
D:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bc + cm
	if x < 300 {
		goto E
	}
	I = 0
	be = e + 32
	*(*uint8)(unsafe.Add(a, uint32(be+x))) = uint8(I)
	m.StepsLeft = b - 1
	Fn6117(m, l0, be, x, I)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+52)))
	if cp&64 != 0 {
		aj = I
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = cq - cr
	if uint32(J) < 81 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	ai = Fn5163(m, cs, J-80)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto F
	}
	bi = J
G:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	Fn5175(m, ct, r, bi)
	a = m.M
	b = m.StepsLeft
m:
	aj = I
l:
	m.StepsLeft = b - 1
	bj = Fn6060(m, l0, e+28)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if bj == 2097152 {
		goto H
	}
	bk = bj
I:
	k = aj
	c = bk
	goto y
J:
	f = i
	ay = z
	az = h
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aA = ay
	P = az
	Q = bG
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aA&255)+uint32(_consts[153]))))
	if bH != 0 {
		goto M
	}
	d = P
	aF = Q
N:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aG != 10 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = d
	S = bR + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	T = aN + B
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aO == 10 {
		aN = T
		S = S + B
		goto P
	}
	aA = aO
	P = T
	Q = B
	goto L
t:
	if z == 32 {
		bD = *(*int32)(unsafe.Add(a, uint32(i)+32))
		aw = 1
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = bD + aw
		h = h + aw
		goto f
	}
	if z != 60 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(h) <= uint32(aq) {
		goto b
	}
	ar = i + 16
	A = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1000000000
	at = h - A
	if uint32(as) <= uint32(at) {
		goto R
	}
	K = at
S:
	*(*int32)(unsafe.Add(a, uint32(ar))) = A + K
	m.StepsLeft = b - 1
	Fn6117(m, l0, A, K, 1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if uint32(av) < uint32(h) {
		ar = au + 16
		A = av
		goto Q
	}
	goto b
R:
	K = as
	goto S
h:
	aP = f + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(aQ) < uint32(d) {
		goto T
	}
	j = f
	aW = aP
	V = ao
	W = ap
U:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if X != 13 {
		goto V
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bV != 10 {
		goto n
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d + Y
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Y
	bW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bW + Y
	G = j
	ab = d + 2
W:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(31 < a4)|base.B2i32(uint32((a4-9)&255) < 2) != 0 {
		i = G
		h = ab
		an = C
		ao = V
		ap = W
		goto f
	}
	goto v
X:
	C = an
	goto h
M:
	aB = P
	aC = Q
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aC + aD
	R = aB + aD
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[153]))))
	if bJ != 0 {
		aB = R
		aC = aE
		goto Y
	}
	d = R
	aF = aE
	goto N
O:
	if aG != 93 {
		goto X
	}
	aH = 1
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = bK - d
	if uint32(aI) < 2 {
		goto Z
	}
	aJ = 0
aa:
	if aJ != 0 {
		C = aH
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bL != 93 {
		s = f
		goto o
	}
	if uint32(aI) < 3 {
		goto ab
	}
	aK = 0
ac:
	if aK != 0 {
		C = aH
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bM != 62 {
		s = f
		goto o
	}
	m.StepsLeft = b - 1
	Fn6054(m, l0, 62, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = bO
o:
	bP = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bP + aL
	aM = d + aL
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	f = s
	ay = bQ
	az = aM
	goto K
Z:
	aJ = l1
	goto aa
ab:
	aK = l1
	goto ac
T:
	D = aQ
	aR = aP
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1000000000
	aT = d - D
	if uint32(aS) <= uint32(aT) {
		goto ae
	}
	U = aT
af:
	*(*int32)(unsafe.Add(a, uint32(aR))) = D + U
	m.StepsLeft = b - 1
	Fn6117(m, l0, D, U, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = t + 16
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if uint32(aV) < uint32(d) {
		D = aV
		aR = aU
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+32))
	j = t
	aW = aU
	V = bU
	W = bT
	goto U
ae:
	U = aS
	goto af
n:
	if C != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aX&64 != 0 {
		goto ag
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = bX - bY
	if uint32(E) < 81 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m.StepsLeft = b - 1
	aa = Fn5163(m, bZ, E-80)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto ah
	}
	a1 = E
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m.StepsLeft = b - 1
	Fn5175(m, b0, q, a1)
	a = m.M
	b = m.StepsLeft
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	u = a2
	a3 = b1
aj:
	if a3&64 != 0 {
		F = u
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if 249 < b2-b3 {
		F = u
		goto q
	}
	m.StepsLeft = b - 1
	b4 = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = b6
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	G = F
	ab = b7
	goto W
V:
	if base.B2i32(X == 38)|base.B2i32(X == 60) != 0 {
		goto b
	}
	goto n
ag:
	u = j
	a3 = aX
	goto aj
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+36))
	aZ = aY + aa
	if uint32(aZ) < uint32(aY) {
		goto ak
	}
	a0 = aZ
al:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = a0
	a1 = E - aa
	goto ai
ak:
	a0 = -1
	goto al
w:
	a6 = 65533
	goto x
am:
	if k != 0 {
		goto an
	}
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if uint32(cw) <= uint32(bo) {
		goto d
	}
	if c <= 59 {
		goto ap
	}
	if base.B2i32(c == 60)|base.B2i32(c == 93) != 0 {
		goto d
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	am = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 9, 3, am, am, am, c, 8974268, e)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	br = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cC == 10 {
		goto aq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = cE + 1
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = br + cF
d:
	m.G0 = e + 352
	goto b
c:
	goto am
e:
	*(*uint8)(unsafe.Add(a, uint32(e+32+k))) = uint8(c)
	x = k + 1
	goto B
as:
	if c == 93 {
		goto at
	}
	if 127 < uint32(c) {
		goto j
	}
	goto e
z:
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto au
	}
	a7 = 0
av:
	if a7 != 0 {
		goto e
	}
	if 31 < c {
		goto as
	}
	goto c
au:
	a7 = base.B2i32(uint32(c) <= 13)
	goto av
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	a9 = ca - ac
	if uint32(a9) < 2 {
		goto aw
	}
	ba = 0
ax:
	if ba != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if cb != 93 {
		goto e
	}
	if uint32(a9) < 3 {
		goto ay
	}
	bb = 0
az:
	if bb != 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if cc != 62 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6054(m, l0, 62, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
aw:
	ba = l1
	goto ax
ay:
	bb = l1
	goto az
A:
	ce = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto aA
	}
	if uint32(c) < 65536 {
		goto aB
	}
	if 1114111 < uint32(c) {
		ag = 0
		goto k
	}
	ad = 240
	ae = 18
	af = 1
	w = 12
s:
	cf = ad | int32(uint32(c)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cf)
	cg = int32(uint32(c)>>(uint(w)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cg)
	if uint32(c) < 2048 {
		goto aC
	}
	ch = int32(uint32(c)>>(uint(w-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ch)
	if af == 0 {
		goto aD
	}
	ci = int32(uint32(c)>>(uint(w-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(ci)
	H = g + 4 - g
	goto g
aA:
	ad = 192
	ae = 6
	af = v
	w = 0
	goto s
aB:
	ad = 224
	ae = 12
	af = v
	w = 6
	goto s
aC:
	H = g + 2 - g
	goto g
aD:
	H = g + 3 - g
	goto g
C:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bd
	ck = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ck + bd
	goto D
E:
	aj = x
	goto l
F:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+36))
	bg = bf + ai
	if uint32(bg) < uint32(bf) {
		goto aE
	}
	bh = bg
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = bh
	bi = J - ai
	goto G
aE:
	bh = -1
	goto aF
H:
	bk = 65533
	goto I
an:
	bl = e + 32
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+k))) = uint8(bm)
	m.StepsLeft = b - 1
	Fn6117(m, l0, bl, k, bm)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto ao
aG:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if ak == 0 {
		goto r
	}
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 9, 3, al, al, al, ak, 8975073, e+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cy == 10 {
		goto aH
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cA + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bp + 1
	goto d
ap:
	if c == 0 {
		goto aG
	}
	if c != 38 {
		goto r
	}
	goto d
aH:
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bq
	cz = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cz + bq
	goto aI
aq:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bs
	cD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cD + bs
	goto ar
}
func Fn6176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, ae, af, ag, ah, ai, aj, ak, v, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, w, aX, aY, aZ, a0, a1, a2, a3, a4, x, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, y, bd, be, z, bf, A, g, bg, B, C, bh, D, bi int32
	var h, bj, E, bk, bl, F, bm, bn, bo, k, f, bp, d, bq, G, br int32
	var bs, bt, bu, bv, bw, H, I, bx, by, bz, bA, e, bB, J, bC, bD int32
	var bE, bF, bG, bH, K, L, bI, bJ, bK, bL, N, bM, bN, bO, bP, O int32
	var bQ, bR, bS, bT, l, n, o, p, P, Q, q, r, s, j, R, t int32
	var u, bU, bV, bW, i, bX, bY, bZ, S, b0, b1, b2, b3, b4, T, b5 int32
	var b6, U, b7, V int32
	var W, X, Y, Z, aa, ab int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ag, aj, al, an, ap, ar, at, av, ax, az, aB, aD, aF, aH, aJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aN, aP, aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9, bt, bz, bE
	_, _, _, _, _, _ = bK, bO, bS, bY, b3, b7
	ac = m.G0
	c = ac - 528
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6177(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn401(m, 8807622, 14, 21504, 1, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn403(m, 8807700, 21, 8873475, 1, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	aj = Fn403(m, 8807722, 21, ai, 1, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 1
	m.StepsLeft = b - 1
	al = Fn401(m, 8802360, 14, v, v, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn401(m, 8785519, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn401(m, 8819753, 13, 8388608, 1, l1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn401(m, 8828226, 14, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn401(m, 8799768, 14, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn401(m, 8826741, 15, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn401(m, 8801521, 14, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn401(m, 8817724, 16, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn401(m, 8797395, 15, 256, 1, l1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn401(m, 8824154, 15, 1024, 1, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn401(m, 8808990, 14, 8192, 1, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn401(m, 8832104, 14, 16384, 1, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn401(m, 8787302, 12, 2048, 1, l1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn401(m, 8829064, 15, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn401(m, 8787849, 14, 65536, 1, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn401(m, 8812044, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn401(m, 8823937, 16, 524288, 1, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn401(m, 8798004, 15, 4194304, 1, l1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn401(m, 8818315, 17, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	w = 1
	m.StepsLeft = b - 1
	aX = Fn401(m, 8820692, 20, w, w, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn401(m, 8827902, 21, 8192, 1, l1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn401(m, 8825752, 20, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn401(m, 8821808, 15, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	a5 = Fn401(m, 8817629, 18, x, x, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn401(m, 8801219, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn401(m, 8812458, 16, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	bc = Fn4536(m, bb, 8537898, 28)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, _consts[156]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+336))
	z = 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = 0
	m.StepsLeft = b - 1
	g = Fn250(m, y+32, be, z, base.B2i32(bf != z), A, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[156]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+356))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bh&64 != 0 {
		goto g
	}
	D = 262
h:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = D
	bi = *(*int32)(unsafe.Add(a, uint32(B)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bi
	m.StepsLeft = b - 1
	h = Fn4964(m, 72)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 210453397504
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	base.MemoryCopy(m, h+16, int32(8444301), int32(49))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+65)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	bk = *(*int32)(unsafe.Add(a, _consts[156]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bl
	F = c + 196
	base.MemoryFill(m, F, E, int32(332))
	bm = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, 8525812, 11, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 10620308
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bn
	m.StepsLeft = b - 1
	f = Fn763(m, F, k, k)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	m.StepsLeft = b - 1
	d = Fn4964(m, 24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(G)
	br = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bs
	W = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	m.StepsLeft = b - 1
	bt = Fn774(m, f, d, c+176, 1, G, c+40)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bv&64 != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	H = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = I
	X = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = X
	bx = *(*int32)(unsafe.Add(a, _consts[156]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	m.StepsLeft = b - 1
	bz = Fn774(m, f, by, c+152, 1, I, c+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	m.StepsLeft = b - 1
	e = Fn4964(m, 24)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(J)
	bC = int32(*(*uint16)(unsafe.Add(a, _consts[160])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bD
	Y = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	m.StepsLeft = b - 1
	bE = Fn774(m, f, e, c+128, 1, J, c+24)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bG&64 != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	K = bH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
c:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = L
	Z = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Z
	bI = *(*int32)(unsafe.Add(a, _consts[156]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	m.StepsLeft = b - 1
	bK = Fn774(m, f, bJ, c+104, 1, L, c+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = N
	aa = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aa
	bM = *(*int32)(unsafe.Add(a, _consts[156]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	m.StepsLeft = b - 1
	bO = Fn774(m, f, bN, c+80, 1, N, c+8)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	ab = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ab
	bQ = *(*int32)(unsafe.Add(a, _consts[156]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	m.StepsLeft = b - 1
	bS = Fn774(m, f, bR, c+56, 1, O, c)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = f
	l = *(*int32)(unsafe.Add(a, _consts[163]))
	if l == 0 {
		goto d
	}
	n = 10699568
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(p == 0)|base.B2i32(p != P) != 0 {
		t = p
		u = P
		goto e
	}
	Q = 1
	q = l + Q
	r = o + Q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == 0 {
		t = j
		u = s
		goto e
	}
	R = 1
	if j == s {
		q = q + R
		r = r + R
		goto j
	}
	t = j
	u = s
e:
	if t-u != 0 {
		n = n + 4
		goto i
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(bU)
f:
	*(*int32)(unsafe.Add(a, _consts[165])) = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = 3031
	*(*int32)(unsafe.Add(a, _consts[167])) = 3032
	*(*int32)(unsafe.Add(a, _consts[168])) = 3033
k:
	bW = m.G0
	i = bW - 16
	m.G0 = i
	bX = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(i))) = 10699008
	m.StepsLeft = b - 1
	bY = Fn4583(m, 13683752, bX, i)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	b0 = Fn18585(m, S)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, _consts[169]))
	b2 = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	b3 = Fn401(m, S, b0, b1, 1, b2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn409(m, 8785151, 15)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 == 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(T)))
		U = 1
		*(*int32)(unsafe.Add(a, uint32(T))) = b6 + U
		b7 = 12462200
		V = *(*int32)(unsafe.Add(a, _consts[169]))
		*(*int32)(unsafe.Add(a, _consts[169])) = V + U
		m.G0 = i + 16
		*(*int32)(unsafe.Add(a, _consts[172])) = V
		m.G0 = c + 528
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	D = 6
	goto h
d:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if bV == 0 {
		goto k
	}
	goto f
	goto f
}
func Fn6353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, ba, c, e, n, i, o, W, X, j, Y, Z, y, z, p, q int32
	var aa, bb, ab, ac, bc, bd, be, bf, g, ad, r, k, s, bg, A, bh int32
	var ae, B, af, ag, bi, ah, bj, bk, ai, bl, aj, ak, al, bm, am, an int32
	var bn, ao, bo, bp, ap, C, aq, bq, ar, br, as, bs, bt, bu, t, D int32
	var bv, at, bw, bx, E, by, au, bz, bA, av, bB, u, bC, aw, ax, bD int32
	var ay, bE, bF, az, F, aA, bG, aB, aC, bH, aD, aE, G, H, aF, bI int32
	var aG, aH, h, f, v, aI, bJ, aJ, w, aK, I, J, K, aL, bK, aM int32
	var L, N, O, l, aN, aO, aP, bL, aQ, aR, bM, aS, bN, bO, P, bP int32
	var bQ, bR, bS, aT, bT, aU, aV, Q, aW, bU, aX, bV, bW, bX, bY, bZ int32
	var b0, aY, b1, b2, aZ, a0, a1, R, a2, b3, a3, b4, a4, b5, b6, x int32
	var b7, S, d int32
	var a5, b8, T, a6, a7, U, a8, a9 int64
	V = 0
	a5 = 0
	ba = m.G0
	c = ba - 1168
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = e
	n = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	switch n&255 - 34 {
	case 0, 5:
		goto m
	default:
		as = n
	case 9:
		goto n
	case 11:
		goto o
	case 14:
		goto p
	}
q:
	if base.B2i32(uint32(base.I32_extend8_s(as)-48) < 10) == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bs = Fn6355(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	d = bs
b:
	m.G0 = c + 1168
	m.StepsLeft = b
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	d = 1
	goto b
c:
	if x == 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	S = b7
	goto d
e:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, a4, 8625109)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	m.StepsLeft = b - 1
	Fn11734(m, 55, 106, 8504433, c+32)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	x = a4
	goto c
f:
	a1 = aZ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = a1 + 1
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if uint32(a2) <= 127 {
		goto u
	}
	a3 = 0
v:
	if a3 != 0 {
		a1 = R
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = R
	x = a0
	goto c
w:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aY = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, aY, 8410131)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	m.StepsLeft = b - 1
	Fn11734(m, 55, 102, 8515931, c - -64)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d = aY
	goto b
x:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8625109)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	m.StepsLeft = b - 1
	Fn11734(m, 55, 109, 8504558, c+48)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aZ = p
	a0 = ab
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = e + 1
	m.StepsLeft = b - 1
	bV = Fn6355(m, c+156, l2)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	x = bV
	goto c
r:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if uint32(aC) <= 127 {
		goto y
	}
	aD = 0
z:
	if aD == 0 {
		goto A
	}
	aE = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(H == aE)|base.B2i32(H == 44) != 0 {
		d = aE
		goto b
	}
	aF = base.I32_extend8_s(H)
	if uint32(aF) <= 127 {
		goto B
	}
	aG = 0
C:
	if aG == 0 {
		goto D
	}
	aH = 0
	h = G
	f = aH
	v = aH
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if uint32(aI) <= 127 {
		goto F
	}
	aJ = 0
G:
	if aJ != 0 {
		L = h
		N = f
		O = v
		goto g
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if w == 44 {
		L = h
		N = f
		O = v
		goto g
	}
	if 998 < uint32(f) {
		goto H
	}
	if uint32(w-65) < 26 {
		goto I
	}
	aK = w
J:
	*(*uint8)(unsafe.Add(a, uint32(c+160+f))) = uint8(aK)
	I = f + 1
	J = v
K:
	K = h + 1
	aL = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if uint32(aL) <= 127 {
		goto L
	}
	aM = 0
M:
	if aM != 0 {
		h = K
		f = I
		v = J
		goto E
	}
	L = K
	N = I
	O = J
g:
	l = L
	aN = N
	aO = base.B2i32(O == 0)
N:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if uint32(aP) <= 127 {
		goto O
	}
	aQ = 0
P:
	if aQ != 0 {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(aR == 0)|base.B2i32(aR == 44) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, aS, 8726436)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn11734(m, 55, 101, 8504558, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = aS
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = g
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = e
	D = bu
	U = a5
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D&254 != 56 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, at, 8453747)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	m.StepsLeft = b - 1
	Fn11734(m, 55, 104, 8504558, c+112)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = at
	goto b
p:
	g = e + 1
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if ad == 120 {
		goto U
	}
	if uint32(ad-48) < 10 {
		goto Q
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	as = br
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = e + 1
	m.StepsLeft = b - 1
	be = Fn6355(m, c+156, l2)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 0 - b8
	x = be
	goto c
m:
	i = e + 1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = i
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if o == 0 {
		goto i
	}
	W = n & 255
	if o == W {
		goto i
	}
	X = o
	j = V
	Y = i
	Z = V
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 998 < uint32(j) {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(c+160+j))) = uint8(X)
	y = j + 1
	z = Z
X:
	p = Y + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q != W {
		goto Y
	}
	aa = 0
Z:
	if aa != 0 {
		X = q
		j = y
		Y = p
		Z = z
		goto V
	}
	if q != 0 {
		goto aa
	}
	goto e
j:
	m.StepsLeft = b - 1
	bc = Fn6293(m, l0, c+160, l3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = bc
	aZ = ac
	a0 = 1
	goto f
aa:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(c+160+y))) = uint8(ab)
	if z != 0 {
		goto x
	}
	ac = p
	goto j
i:
	if o == 0 {
		goto e
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(bb)
	ac = i
	goto j
W:
	y = j
	z = 1
	goto X
Y:
	aa = q
	goto Z
a:
	m.StepsLeft = b
	return 0
U:
	r = e + 2
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = r
	k = g
	T = a5
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = k + 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if uint32(bg-48) < 10 {
		goto ac
	}
	if uint32(A) <= 127 {
		goto ad
	}
	ae = 0
ae:
	if ae == 0 {
		goto w
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	if uint32(B-65) < 26 {
		goto af
	}
	af = B
ag:
	ag = af - 87
ah:
	a6 = base.I64_extend_i32_s(ag)
	if int64(uint64(a6^9223372036854775792)>>4) < T {
		goto ai
	}
	a7 = T<<4 + a6
	ai = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	if uint32(ai) <= 127 {
		goto aj
	}
	aj = 0
ak:
	if aj != 0 {
		k = s
		T = a7
		goto ab
	}
	ak = k + 2
	al = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if uint32(al) <= 127 {
		goto al
	}
	am = 0
am:
	if am != 0 {
		goto k
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(an == 0)|base.B2i32(an == 44) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ao, 8410131)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = r
	m.StepsLeft = b - 1
	Fn11734(m, 55, 102, 8504558, c+96)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = ao
	goto b
ac:
	ag = A - 48
	goto ah
ad:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[173]))))
	ae = base.B2i32(16&bh != 0)
	goto ae
af:
	af = B ^ 32
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ah, 8410131)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r
	m.StepsLeft = b - 1
	Fn11734(m, 55, 108, 8460357, c+80)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = ah
	goto b
aj:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[173]))))
	aj = base.B2i32(16&bl != 0)
	goto ak
k:
	ap = s
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = ap + 1
	aq = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if uint32(aq) <= 127 {
		goto ao
	}
	ar = 0
ap:
	if ar != 0 {
		ap = C
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	S = C
	goto d
al:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[173]))))
	am = base.B2i32(8&bm != 0)
	goto am
ao:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[173]))))
	ar = base.B2i32(8&bq != 0)
	goto ap
aq:
	if uint32(u) <= 127 {
		goto ar
	}
	aw = 0
as:
	if aw != 0 {
		goto l
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(ax == 0)|base.B2i32(ax == 44) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, ay, 8453747)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = g
	m.StepsLeft = b - 1
	Fn11734(m, 55, 104, 8504558, c+144)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = ay
	goto b
at:
	E = t + 1
	a8 = int64(*(*int8)(unsafe.Add(a, uint32(E))))
	if int64(uint64(-9223372036854775761-a8)>>3) < U {
		goto au
	}
	a9 = U<<3 + a8 - 48
	av = t + 2
	bB = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	u = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if uint32(bB-48) < 10 {
		goto av
	}
aw:
	goto aq
S:
	if uint32(base.I32_extend8_s(D)-48) < 10 {
		goto at
	}
	goto T
au:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, au, 8453747)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
	m.StepsLeft = b - 1
	Fn11734(m, 55, 108, 8460357, c+128)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d = au
	goto b
av:
	if u&-2 != 56 {
		t = E
		D = u
		U = a9
		goto R
	}
	goto aw
l:
	az = E
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = az + 1
	aA = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if uint32(aA) <= 127 {
		goto ay
	}
	aB = 0
az:
	if aB != 0 {
		az = F
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	S = F
	goto d
ar:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[173]))))
	aw = base.B2i32(8&bC != 0)
	goto as
ay:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[173]))))
	aB = base.B2i32(8&bG != 0)
	goto az
y:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[173]))))
	aD = base.B2i32(3&bH != 0)
	goto z
A:
	d = 0
	goto b
B:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[173]))))
	aG = base.B2i32(256&bI != 0)
	goto C
D:
	l = G
	aN = 0
	aO = 1
	goto N
F:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[173]))))
	aJ = base.B2i32(8&bJ != 0)
	goto G
H:
	I = f
	J = 1
	goto K
I:
	aK = w ^ 32
	goto J
L:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[173]))))
	aM = base.B2i32(256&bK != 0)
	goto M
h:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c+160+aN))) = uint8(P)
	if aO == P {
		goto aA
	}
	m.StepsLeft = b - 1
	aT = Fn6293(m, l0, c+160, l3)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aT
	aU = base.B2i32(aT != 0)
aB:
	aV = l - 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aV + 1
	aW = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if uint32(aW) <= 127 {
		goto aD
	}
	aX = 0
aE:
	if aX != 0 {
		aV = Q
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	d = aU
	goto b
O:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[173]))))
	aQ = base.B2i32(8&bL != 0)
	goto P
aA:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8726436)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	m.StepsLeft = b - 1
	Fn11734(m, 55, 109, 8504558, c+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aU = P
	goto aB
aD:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[173]))))
	aX = base.B2i32(8&bU != 0)
	goto aE
u:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[173]))))
	a3 = base.B2i32(8&b3 != 0)
	goto v
s:
	d = 0
	goto b
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, eY, e, bW, eZ, e0, bX, e1, h, aV, i, e2, g, e3, bY, e4 int32
	var e5, bZ, e6, e7, e8, e9, fa, c, U, fb, al, fc, fd, am, fe, G int32
	var V, ff, b0, W, b1, fg, fh, fi, b2, an, b3, b4, fj, fk, b5, H int32
	var fl, aW, b6, b7, aX, ao, aY, aZ, b8, b9, a0, ca, cb, cc, cd, ce int32
	var cf, fm, a1, cg, ch, a2, ap, a3, a4, ci, cj, a5, ck, cl, cm, cn int32
	var co, cp, fn, cq, fo, X, fp, fq, aq, fr, I, Y, fs, cr, Z, cs int32
	var ft, fu, fv, ct, ar, cu, cv, fw, fx, cw, J, fy, a6, cx, cy, a7 int32
	var as, a8, a9, cz, cA, ba, cB, cC, cD, cE, cF, cG, fz, bb, cH, cI int32
	var bc, at, bd, be, cJ, cK, bf, cL, cM, cN, cO, cP, cQ, fA, cR, fB int32
	var fC, fD, cS, fE, cT, cU, fF, K, bg, fG, cV, fH, fI, bh, fJ, fK int32
	var fL, fM, fN, fO, fP, o, d, au, av, aw, ax, cW, L, cX, fQ, cY int32
	var ay, cZ, c0, c1, j, c2, bi, bj, fR, bk, az, fS, c3, aA, bl, aB int32
	var fT, c4, aC, bm, aD, fU, bn, aE, bo, aF, fV, c5, c6, B, C, aa int32
	var fW, aG, bp, fX, c7, c8, c9, da, bq, db, br, N, O, aH, dc, fY int32
	var dd, de, df, u, dg, dh, di, bs, aI, bt, bu, dj, dk, bv, dl, dm int32
	var dn, do, dp, dq, fZ, dr, ds, f0, f1, aJ, f2, P, ab, f3, dt, ac int32
	var du, f4, f5, f6, dv, aK, dw, dx, f7, f8, dy, Q, f9, dz, ga, dA int32
	var gb, gc, dB, gd, dC, dD, dE, ge, dF, dG, bw, aL, bx, by, dH, dI int32
	var bz, dJ, dK, dL, dM, dN, dO, gf, dP, bA, dQ, bB, aM, bC, bD, dR int32
	var dS, bE, dT, dU, dV, dW, dX, dY, gg, dZ, d0, d1, d2, bF, aN, bG int32
	var bH, d3, d4, bI, d5, d6, d7, d8, d9, ea, gh, gi, gj, eb, gk, ec int32
	var ed, gl, gm, ee, gn, gp, gq, ef, eg, gr, gs, gt, eh, gu, k, l int32
	var D, gv, gw, ei, gx, gy, gz, ad, f, gA, gB, ej, gC, ek, gD, ae int32
	var gE, bJ, aO, R, el, gF, em, en, gG, eo, af, gH, ep, S, ag, bK int32
	var eq, p, aP, t, aQ, ah, bL, T, er, es, bM, ai, aR, bN, bO, bP int32
	var et, eu, bQ, v, aj, w, aS, ev, bR, ew, aT, bS, ex, q, r, s int32
	var gI, gJ, gK, ey, ez, eA, eB, eC, bT, gL, gM, eD, gN, gO, gP, gQ int32
	var eE, bU, ak, gR, gS, gT, gU, eF, gV, aU, eG, gW, gX, eH, eI, gY int32
	var gZ, g0, eJ, g1, g2, g3, bV, g4, g5, g6, x, E, y, z, F, A int32
	var g7, eK, eL, eM, eN, g8, eO, g9, ha, eP, eQ, eR, eS, eT, hb, eU int32
	var eV, eW, hc, hd, he, hf int32
	var eX int64
	_, _, _ = gx, hc, he
	n = 0
	eY = m.G0
	e = eY - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	*(*int32)(unsafe.Add(b, uint32(l4))) = n
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	bW = 6
	if l5&bW == bW {
		goto A
	}
	h = l5 & 1
	if h != 0 {
		goto B
	}
	aV = 13230068
C:
	m.StepsLeft = a - 1
	i = Fn6314(m, aV)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6314(m, aV)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if g != 0 {
		goto D
	}
	bY = 0
E:
	if bY == 0 {
		goto F
	}
	if h != 0 {
		goto G
	}
	m.StepsLeft = a - 1
	e9 = Fn11736(m, 256, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	c = e9
H:
	if c == 0 {
		au = n
		av = g
		aw = h
		ax = i
		goto f
	}
	m.StepsLeft = a - 1
	U = Fn6331(m, l0, c, 255)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if U <= 0 {
		goto l
	}
	al = l5 & -5
	if 0|base.B2i32(uint32(U) < 4) != 0 {
		G = U
		goto m
	}
	fc = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if fc^48111|(fd^191) != 0 {
		G = U
		goto m
	}
	am = U - 3
	if am != 0 {
		goto I
	}
J:
	fe = 0
	*(*uint8)(unsafe.Add(b, uint32(c+am))) = uint8(fe)
	G = am
m:
	if al&2 != 0 {
		goto K
	}
	if al&4 != 0 {
		goto L
	}
	an = 0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = c + an
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(b3))))
	switch b4 - 10 {
	case 0, 3:
		H = an
		goto g
	default:
	}
	m.StepsLeft = a - 1
	fj = Fn6279(m, base.I32_extend8_s(b4), 64)
	b = m.M
	a = m.StepsLeft
	if fj != 0 {
		goto N
	}
O:
	b5 = an + 1
	if G != b5 {
		an = b5
		goto M
	}
P:
	H = G
g:
	fl = 10
	*(*uint16)(unsafe.Add(b, uint32(c+H))) = uint16(fl)
	aW = H + 1
	b6 = 8948665
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b7 == 0 {
		goto Q
	}
	aX = c + 1
	ao = b6
	aY = 10
	aZ = b7
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = 0
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if base.B2i32(aY == b8)|(base.B2i32(aZ != b9)|base.B2i32(b9 == b8)) != 0 {
		cc = ao
		cd = aZ
		goto S
	}
	a0 = 1
	ca = ao + a0
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if cb != 0 {
		aX = aX + a0
		ao = ca
		aY = aY - a0
		aZ = cb
		goto R
	}
	cc = ca
	cd = 0
S:
	ce = cc
	cf = cd
T:
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(ce))))
	if cf-fm|base.B2i32(aW < 6) == 0 {
		goto U
	}
V:
	m.StepsLeft = a - 1
	cq = Fn6331(m, l0, c, 255)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if cq <= 0 {
		goto l
	}
	X = cq
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 1|base.B2i32(uint32(X) < 4) != 0 {
		I = X
		goto n
	}
	fp = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if fp^48111|(fq^191) != 0 {
		I = X
		goto n
	}
	aq = X - 3
	if aq != 0 {
		goto X
	}
Y:
	fr = 0
	*(*uint8)(unsafe.Add(b, uint32(c+aq))) = uint8(fr)
	I = aq
n:
	if al&2 != 0 {
		goto Z
	}
	if al&4 != 0 {
		goto aa
	}
	ar = 0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = c + ar
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(cu))))
	switch cv - 10 {
	case 0, 3:
		J = ar
		goto h
	default:
	}
	m.StepsLeft = a - 1
	fw = Fn6279(m, base.I32_extend8_s(cv), 64)
	b = m.M
	a = m.StepsLeft
	if fw != 0 {
		goto ac
	}
ad:
	cw = ar + 1
	if I != cw {
		ar = cw
		goto ab
	}
ae:
	J = I
h:
	fy = 10
	*(*uint16)(unsafe.Add(b, uint32(c+J))) = uint16(fy)
	a6 = J + 1
	cx = 8948665
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cy == 0 {
		goto af
	}
	a7 = c + 1
	as = cx
	a8 = 10
	a9 = cy
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cz = 0
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if base.B2i32(a8 == cz)|(base.B2i32(a9 != cA)|base.B2i32(cA == cz)) != 0 {
		cD = as
		cE = a9
		goto ah
	}
	ba = 1
	cB = as + ba
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if cC != 0 {
		a7 = a7 + ba
		as = cB
		a8 = a8 - ba
		a9 = cC
		goto ag
	}
	cD = cB
	cE = 0
ah:
	cF = cD
	cG = cE
ai:
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(cF))))
	if cG-fz|base.B2i32(a6 < 6) == 0 {
		goto aj
	}
ak:
	m.StepsLeft = a - 1
	cR = Fn6331(m, l0, c, 255)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if 0 < cR {
		X = cR
		goto W
	}
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8671923)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cS = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 108, cS, cS)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
al:
	eO = 0
	m.StepsLeft = a - 1
	Fn6426(m, c, 256, 8993003, eO)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6271(m, 0)
	b = m.M
	a = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	eP = eO
	eQ = 0
	eR = g
	eS = i
am:
	eT = 0
	m.StepsLeft = a - 1
	Fn6426(m, eQ, eT, 8993003, eT)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	eU = eP
	eV = eR
	eW = eS
an:
	m.StepsLeft = a - 1
	hc = Fn6315(m, eW)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	he = Fn6315(m, eV)
	b = m.M
	a = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m.G0 = e + 16
	m.StepsLeft = a
	return eU
p:
	m.StepsLeft = a - 1
	Fn11740(m, eL, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	eU = eK
	eV = eM
	eW = eN
	goto an
c:
	m.StepsLeft = a - 1
	Fn6271(m, E)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if F != 0 {
		eP = x
		eQ = y
		eR = z
		eS = A
		goto am
	}
	eK = x
	eL = y
	eM = z
	eN = A
	goto p
ao:
	L = 1
	m.StepsLeft = a - 1
	cX = Fn6331(m, l0, d, 255)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if cX <= 0 {
		goto q
	}
	cY = 0
	ay = i
	cZ = cX
	c0 = n
	c1 = n
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = cZ
	c2 = cY
	bi = c0
	bj = c1
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 254 {
		goto ar
	}
	bk = 0
as:
	if bi == 0 {
		goto at
	}
	u = bi
au:
	if u == 1 {
		goto av
	}
	dg = -1
aw:
	dh = 8949551
	di = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if di == 0 {
		goto ax
	}
	bs = d + 1
	aI = dh
	bt = 8
	bu = di
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = 0
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if base.B2i32(bt == dj)|(base.B2i32(bu != dk)|base.B2i32(dk == dj)) != 0 {
		dn = aI
		do = bu
		goto az
	}
	bv = 1
	dl = aI + bv
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if dm != 0 {
		bs = bs + bv
		aI = dl
		bt = bt - bv
		bu = dm
		goto ay
	}
	dn = dl
	do = 0
az:
	dp = dn
	dq = do
aA:
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(dp))))
	if dq-fZ != 0 {
		goto aB
	}
	dr = -5
aC:
	ds = dr & l5
	if 1|base.B2i32(uint32(j) < 4) != 0 {
		P = j
		goto r
	}
	f0 = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(d+2))))
	if f0^48111|(f1^191) != 0 {
		P = j
		goto r
	}
	aJ = j - 3
	if aJ != 0 {
		goto aD
	}
aE:
	f2 = 0
	*(*uint8)(unsafe.Add(b, uint32(d+aJ))) = uint8(f2)
	P = aJ
r:
	if ds&2 != 0 {
		goto aF
	}
	if ds&4 != 0 {
		goto aG
	}
	aK = 0
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dw = d + aK
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(dw))))
	switch dx - 10 {
	case 0, 3:
		Q = aK
		goto i
	default:
	}
	m.StepsLeft = a - 1
	f7 = Fn6279(m, base.I32_extend8_s(dx), 64)
	b = m.M
	a = m.StepsLeft
	if f7 != 0 {
		goto aI
	}
aJ:
	dy = aK + 1
	if P != dy {
		aK = dy
		goto aH
	}
aK:
	Q = P
i:
	f9 = 10
	*(*uint16)(unsafe.Add(b, uint32(d+Q))) = uint16(f9)
	dz = Q + 1
	ga = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ga == 10 {
		goto aL
	}
	dF = 8949551
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if dG == 0 {
		goto aM
	}
	bw = d + 1
	aL = dF
	bx = 8
	by = dG
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dH = 0
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if base.B2i32(bx == dH)|(base.B2i32(by != dI)|base.B2i32(dI == dH)) != 0 {
		dL = aL
		dM = by
		goto aO
	}
	bz = 1
	dJ = aL + bz
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if dK != 0 {
		bw = bw + bz
		aL = dJ
		bx = bx - bz
		by = dK
		goto aN
	}
	dL = dJ
	dM = 0
aO:
	dN = dL
	dO = dM
aP:
	gf = int32(*(*uint8)(unsafe.Add(b, uint32(dN))))
	if dO-gf == 0 {
		goto aQ
	}
	if bj != 0 {
		goto aR
	}
	m.StepsLeft = a - 1
	gp = Fn6330(m, ay, d)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp < 0 {
		k = g
		l = i
		D = L
		goto d
	}
	if u == 2 {
		goto aS
	}
	ef = 0
aT:
	m.StepsLeft = a - 1
	eg = Fn6331(m, l0, d, 255)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if 0 < eg {
		j = eg
		c2 = bk
		bi = u
		bj = ef
		goto aq
	}
q:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770278)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	eh = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 102, eh, eh)
	b = m.M
	a = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	k = g
	l = i
	D = L
d:
	if h != 0 {
		goto aU
	}
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
aV:
	ei = 0
	if D != 0 {
		goto aW
	}
	m.StepsLeft = a - 1
	gx = Fn6329(m, k, 115, 0, e+4)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(b, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(b, uint32(gz)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = ad
	if ad == 0 {
		goto aX
	}
	m.StepsLeft = a - 1
	f = Fn7143(m)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if f == 0 {
		goto aY
	}
	eX = 0
	*(*int64)(unsafe.Add(b, uint32(f)+88)) = eX
	*(*int64)(unsafe.Add(b, uint32(f))) = eX
	ae = 0
	gE = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bJ = *(*int32)(unsafe.Add(b, uint32(gE)+4))
	aO = f + 8
	R = *(*int32)(unsafe.Add(b, uint32(f)))
	if R <= ae {
		af = ae
		goto k
	}
	el = R + aO
	gF = int32(*(*uint8)(unsafe.Add(b, uint32(el-1))))
	if gF != 61 {
		af = 0
		goto k
	}
	em = 1
	if R == em {
		af = em
		goto k
	}
	en = 2
	gG = int32(*(*uint8)(unsafe.Add(b, uint32(el-en))))
	if gG == 61 {
		goto aZ
	}
	eo = 1
a0:
	af = eo
k:
	if ad == 0 {
		q = R
		r = ae
		s = ae
		goto b
	}
	gH = int32(*(*uint8)(unsafe.Add(b, uint32(f)+92)))
	if ad <= 0 {
		goto a1
	}
	if gH&2 != 0 {
		goto a2
	}
	ep = 10745312
a3:
	S = -1
	ag = bJ
	bK = bJ
	eq = ad
	p = R
	aP = af
	t = 0
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*int8)(unsafe.Add(b, uint32(bK))))
	if aQ < 0 {
		q = p
		r = t
		s = S
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aQ+ep))))
	if ah == 255 {
		q = p
		r = t
		s = S
		goto b
	}
	if aQ == 61 {
		goto a5
	}
	if aP <= 0 {
		goto a6
	}
	if ah&236 != 224 {
		q = p
		r = t
		s = S
		goto b
	}
	bL = aP
a7:
	if 2 < bL {
		q = p
		r = t
		s = S
		goto b
	}
	T = bL
a8:
	er = 242
	es = base.B2i32(ah != er)
	if ah == er {
		bQ = ag
		v = p
		aj = T
		w = t
		aS = es
		goto s
	}
	if ah&236 != 224 {
		goto a9
	}
	bM = p
ba:
	if bM == 64 {
		goto bb
	}
	bN = ag
	bO = bM
	bP = t
bc:
	et = 1
	eu = eq - et
	if eu != 0 {
		ag = bN
		bK = bK + et
		eq = eu
		p = bO
		aP = T
		t = bP
		goto a4
	}
	bQ = bN
	v = bO
	aj = T
	w = bP
	aS = es
s:
	if v <= 0 {
		aT = v
		bS = w
		goto t
	}
	if v&3 == 0 {
		goto bd
	}
	if aS == 0 {
		q = v
		r = w
		s = -1
		goto b
	}
	aT = v
	bS = w
t:
	ex = 0
	q = aT
	r = bS
	s = aS & (base.B2i32(aj == ex) | base.B2i32(aT != ex))
b:
	*(*int32)(unsafe.Add(b, uint32(e+12))) = r
	*(*int32)(unsafe.Add(b, uint32(f))) = q
	if 0 <= s {
		goto be
	}
bf:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411170)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	eD = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 100, eD, eD)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	x = ae
	E = f
	y = o
	z = k
	F = h
	A = l
	goto c
f:
	cW = 0
	x = cW
	E = cW
	y = au
	z = av
	F = aw
	A = ax
	goto c
A:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411170)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bX = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 524550, bX, bX)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 == 0 {
		au = n
		av = n
		aw = l5 & 1
		ax = n
		goto f
	}
a:
	m.StepsLeft = a
	return 0
B:
	aV = 13230124
	goto C
D:
	bY = i
	goto E
F:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411170)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	bZ = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 524320, bZ, bZ)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	au = n
	av = g
	aw = h
	ax = i
	goto f
G:
	m.StepsLeft = a - 1
	e7 = Fn6423(m, 256, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	c = e7
	goto H
u:
	if d != 0 {
		goto ao
	}
	au = o
	av = g
	aw = h
	ax = i
	goto f
bg:
	if K != 0 {
		goto bh
	}
bi:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fO = Fn11736(m, 256, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	o = bg
	d = fO
	goto u
bj:
	m.StepsLeft = a - 1
	bh = Fn6423(m, K, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if bh == 0 {
		goto al
	}
	if K != 0 {
		goto bk
	}
bl:
	m.StepsLeft = a - 1
	Fn6426(m, c, 256, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fL = Fn6423(m, 256, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	o = bh
	d = fL
	goto u
o:
	cV = 0
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, cV)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6271(m, 0)
	b = m.M
	a = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	eK = cV
	eL = 0
	eM = g
	eN = i
	goto p
v:
	fF = 0
	*(*uint8)(unsafe.Add(b, uint32(cU))) = uint8(fF)
	K = cT - 16
	if h != 0 {
		goto bj
	}
	m.StepsLeft = a - 1
	bg = Fn11736(m, K, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if bg != 0 {
		goto bg
	}
	goto o
I:
	base.MemoryCopy(m, c, c+3, am)
	goto J
K:
	V = G
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ff = int32(*(*int8)(unsafe.Add(b, uint32(c+V))))
	if 32 < ff {
		goto bn
	}
	if 0 < V {
		V = V - 1
		goto bm
	}
	b0 = -1
bo:
	H = b0 + 1
	goto g
bn:
	b0 = V
	goto bo
L:
	W = 0
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = c + W
	fg = int32(*(*int8)(unsafe.Add(b, uint32(b1))))
	m.StepsLeft = a - 1
	fh = Fn6279(m, fg, 1024)
	b = m.M
	a = m.StepsLeft
	if fh == 0 {
		H = W
		goto g
	}
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	switch fi - 10 {
	case 0, 3:
		H = W
		goto g
	default:
	}
	b2 = W + 1
	if G != b2 {
		W = b2
		goto bp
	}
	goto P
N:
	fk = 32
	*(*uint8)(unsafe.Add(b, uint32(b3))) = uint8(fk)
	goto O
Q:
	ce = b6
	cf = 0
	goto T
U:
	a1 = c + aW - 6
	cg = 8987306
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if ch == 0 {
		goto bq
	}
	a2 = a1 + 1
	ap = cg
	a3 = 5
	a4 = ch
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = 0
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if base.B2i32(a3 == ci)|(base.B2i32(a4 != cj)|base.B2i32(cj == ci)) != 0 {
		cm = ap
		cn = a4
		goto bs
	}
	a5 = 1
	ck = ap + a5
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if cl != 0 {
		a2 = a2 + a5
		ap = ck
		a3 = a3 - a5
		a4 = cl
		goto br
	}
	cm = ck
	cn = 0
bs:
	co = cm
	cp = cn
bt:
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(co))))
	if cp-fn == 0 {
		cT = aW
		cU = a1
		goto v
	}
	goto V
bq:
	co = cg
	cp = 0
	goto bt
X:
	base.MemoryCopy(m, c, c+3, aq)
	goto Y
Z:
	Y = I
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fs = int32(*(*int8)(unsafe.Add(b, uint32(c+Y))))
	if 32 < fs {
		goto bv
	}
	if 0 < Y {
		Y = Y - 1
		goto bu
	}
	cr = -1
bw:
	J = cr + 1
	goto h
bv:
	cr = Y
	goto bw
aa:
	Z = 0
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = c + Z
	ft = int32(*(*int8)(unsafe.Add(b, uint32(cs))))
	m.StepsLeft = a - 1
	fu = Fn6279(m, ft, 1024)
	b = m.M
	a = m.StepsLeft
	if fu == 0 {
		J = Z
		goto h
	}
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(cs))))
	switch fv - 10 {
	case 0, 3:
		J = Z
		goto h
	default:
	}
	ct = Z + 1
	if I != ct {
		Z = ct
		goto bx
	}
	goto ae
ac:
	fx = 32
	*(*uint8)(unsafe.Add(b, uint32(cu))) = uint8(fx)
	goto ad
af:
	cF = cx
	cG = 0
	goto ai
aj:
	bb = c + a6 - 6
	cH = 8987306
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if cI == 0 {
		goto by
	}
	bc = bb + 1
	at = cH
	bd = 5
	be = cI
bz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = 0
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if base.B2i32(bd == cJ)|(base.B2i32(be != cK)|base.B2i32(cK == cJ)) != 0 {
		cN = at
		cO = be
		goto bA
	}
	bf = 1
	cL = at + bf
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if cM != 0 {
		bc = bc + bf
		at = cL
		bd = bd - bf
		be = cM
		goto bz
	}
	cN = cL
	cO = 0
bA:
	cP = cN
	cQ = cO
bB:
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	if cQ-fA == 0 {
		cT = a6
		cU = bb
		goto v
	}
	goto ak
by:
	cP = cH
	cQ = 0
	goto bB
bk:
	base.MemoryCopy(m, bh, c+11, K)
	goto bl
bh:
	base.MemoryCopy(m, bg, c+11, K)
	goto bi
ar:
	fR = int32(*(*uint8)(unsafe.Add(b, uint32(d)+253)))
	bk = base.B2i32(fR != 10)
	goto as
at:
	az = 0
	if base.B2i32(d&3 == az)|base.B2i32(j == az) == az {
		goto bC
	}
	B = d
	C = j
	aa = base.B2i32(j != az)
j:
	if aa == 0 {
		goto w
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if base.B2i32(58 == fW)|base.B2i32(uint32(C) < 4) == 0 {
		goto bD
	}
	db = B
	br = C
bE:
	if br == 0 {
		goto w
	}
	N = db
	O = br
e:
	aH = N
	dc = O
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fY = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if 58 == fY {
		goto bG
	}
	dd = 1
	de = dc - dd
	if de != 0 {
		aH = aH + dd
		dc = de
		goto bF
	}
w:
	df = 0
bH:
	u = base.B2i32(df != 0)
	goto au
bC:
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if fS == 58 {
		goto bI
	}
	c3 = 1
	aA = j - c3
	bl = 0
	aB = d + c3
	if base.B2i32(aB&3 == bl)|base.B2i32(aA == bl) != 0 {
		B = aB
		C = aA
		aa = base.B2i32(aA != bl)
		goto j
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if fT == 58 {
		N = aB
		O = aA
		goto e
	}
	c4 = 2
	aC = j - c4
	bm = 0
	aD = d + c4
	if base.B2i32(aD&3 == bm)|base.B2i32(aC == bm) != 0 {
		B = aD
		C = aC
		aa = base.B2i32(aC != bm)
		goto j
	}
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if fU == 58 {
		N = aD
		O = aC
		goto e
	}
	bn = 3
	aE = j - bn
	bo = 0
	aF = d + bn
	if base.B2i32(aF&bn == bo)|base.B2i32(aE == bo) != 0 {
		B = aF
		C = aE
		aa = base.B2i32(aE != bo)
		goto j
	}
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if fV == 58 {
		N = aF
		O = aE
		goto e
	}
	c5 = 4
	c6 = j - c5
	B = d + c5
	C = c6
	aa = base.B2i32(c6 != 0)
	goto j
bI:
	N = d
	O = j
	goto e
bD:
	aG = B
	bp = C
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = *(*int32)(unsafe.Add(b, uint32(aG)))
	c7 = fX ^ 976894522
	c8 = -2139062144
	if (16843008-c7|c7)&c8 != c8 {
		N = aG
		O = bp
		goto e
	}
	c9 = 4
	da = aG + c9
	bq = bp - c9
	if 3 < uint32(bq) {
		aG = da
		bp = bq
		goto bJ
	}
	db = da
	br = bq
	goto bE
bG:
	df = aH
	goto bH
av:
	dg = -5
	goto aw
ax:
	dp = dh
	dq = 0
	goto aA
aB:
	dr = dg
	goto aC
aD:
	base.MemoryCopy(m, d, d+3, aJ)
	goto aE
aF:
	ab = P
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f3 = int32(*(*int8)(unsafe.Add(b, uint32(d+ab))))
	if 32 < f3 {
		goto bL
	}
	if 0 < ab {
		ab = ab - 1
		goto bK
	}
	dt = -1
bM:
	Q = dt + 1
	goto i
bL:
	dt = ab
	goto bM
aG:
	ac = 0
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	du = d + ac
	f4 = int32(*(*int8)(unsafe.Add(b, uint32(du))))
	m.StepsLeft = a - 1
	f5 = Fn6279(m, f4, 1024)
	b = m.M
	a = m.StepsLeft
	if f5 == 0 {
		Q = ac
		goto i
	}
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(du))))
	switch f6 - 10 {
	case 0, 3:
		Q = ac
		goto i
	default:
	}
	dv = ac + 1
	if P != dv {
		ac = dv
		goto bN
	}
	goto aK
aI:
	f8 = 32
	*(*uint8)(unsafe.Add(b, uint32(dw))) = uint8(f8)
	goto aJ
aL:
	if c2&1 != 0 {
		dC = ay
		dD = u
		goto x
	}
	dA = 2
	if u != dA {
		dC = g
		dD = dA
		goto x
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770278)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dB = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 102, dB, dB)
	b = m.M
	a = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	k = g
	l = i
	D = L
	goto d
x:
	m.StepsLeft = a - 1
	dE = Fn6331(m, l0, d, 255)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if 0 < dE {
		cY = bk
		ay = dC
		cZ = dE
		c0 = dD
		c1 = bj
		goto ap
	}
	goto q
aM:
	dN = dF
	dO = 0
	goto aP
aQ:
	dP = d + 9
	m.StepsLeft = a - 1
	bA = Fn18585(m, o)
	b = m.M
	a = m.StepsLeft
	if bA == 0 {
		goto bO
	}
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(dP))))
	if dQ == 0 {
		goto bP
	}
	bB = d + 10
	aM = o
	bC = bA - 1
	bD = dQ
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dR = 0
	dS = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if base.B2i32(bC == dR)|(base.B2i32(bD != dS)|base.B2i32(dS == dR)) != 0 {
		dV = aM
		dW = bD
		goto bR
	}
	bE = 1
	dT = aM + bE
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if dU != 0 {
		bB = bB + bE
		aM = dT
		bC = bC - bE
		bD = dU
		goto bQ
	}
	dV = dT
	dW = 0
bR:
	dX = dV
	dY = dW
bS:
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(dX))))
	dZ = dY - gg
bT:
	if dZ == 0 {
		goto bU
	}
bV:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770278)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	eb = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 102, eb, eb)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	k = g
	l = i
	D = L
	goto d
bW:
	if u != 0 {
		goto bX
	}
	ec = g
bY:
	if u != 0 {
		goto bZ
	}
	ed = ay
b0:
	k = ed
	l = ec
	D = 0
	goto d
bO:
	dZ = 0
	goto bT
bP:
	dX = o
	dY = 0
	goto bS
bU:
	d0 = dP + bA
	d1 = 8987306
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(d0))))
	if d2 == 0 {
		goto b1
	}
	bF = d0 + 1
	aN = d1
	bG = 5
	bH = d2
b2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d3 = 0
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if base.B2i32(bG == d3)|(base.B2i32(bH != d4)|base.B2i32(d4 == d3)) != 0 {
		d7 = aN
		d8 = bH
		goto b3
	}
	bI = 1
	d5 = aN + bI
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(bF))))
	if d6 != 0 {
		bF = bF + bI
		aN = d5
		bG = bG - bI
		bH = d6
		goto b2
	}
	d7 = d5
	d8 = 0
b3:
	d9 = d7
	ea = d8
b4:
	gh = int32(*(*uint8)(unsafe.Add(b, uint32(d9))))
	if ea-gh == 0 {
		goto bW
	}
	goto bV
b1:
	d9 = d1
	ea = 0
	goto b4
bX:
	ec = i
	goto bY
bZ:
	ed = g
	goto b0
aR:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770278)
	b = m.M
	a = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	ee = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 102, ee, ee)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	k = g
	l = i
	D = L
	goto d
aS:
	if 65 < dz {
		k = g
		l = i
		D = L
		goto d
	}
	ef = base.B2i32(dz != 65)
	goto aT
aU:
	m.StepsLeft = a - 1
	Fn6426(m, d, 256, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto aV
aW:
	x = 0
	E = ei
	y = o
	z = k
	F = h
	A = l
	goto c
aX:
	x = 0
	E = ei
	y = o
	z = k
	F = h
	A = l
	goto c
aY:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ej = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ej, 8411170)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	ek = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 524294, ek, ek)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	x = 0
	E = ej
	y = o
	z = k
	F = h
	A = l
	goto c
b5:
	gO = *(*int32)(unsafe.Add(b, uint32(e)+4))
	gP = *(*int32)(unsafe.Add(b, uint32(e)+12))
	gQ = *(*int32)(unsafe.Add(b, uint32(e)+8))
	eE = gP + gQ
	*(*int32)(unsafe.Add(b, uint32(gO))) = eE
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = eE
	bU = 0
	m.StepsLeft = a - 1
	ak = Fn6329(m, l, 3, bU, bU)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gS = Fn7164(m, ak+1, l5)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = gS
	gU = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	eF = Fn7164(m, gU, l5)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = eF
	aU = *(*int32)(unsafe.Add(b, uint32(l2)))
	eG = 0
	if base.B2i32(aU == eG)|base.B2i32(eF == eG) != 0 {
		bV = aU
		goto y
	}
	if ak != 0 {
		goto b6
	}
	eI = aU
b7:
	gY = 0
	*(*uint8)(unsafe.Add(b, uint32(ak+eI))) = uint8(gY)
	gZ = *(*int32)(unsafe.Add(b, uint32(l3)))
	g0 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	eJ = Fn6323(m, k, gZ, g0)
	b = m.M
	a = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if eJ == g2 {
		goto b8
	}
	g3 = *(*int32)(unsafe.Add(b, uint32(l2)))
	bV = g3
y:
	m.StepsLeft = a - 1
	Fn7165(m, bV, l5)
	b = m.M
	a = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	g5 = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	Fn7165(m, g5, l5)
	b = m.M
	a = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	x = bU
	E = f
	y = o
	z = k
	F = h
	A = l
	goto c
aZ:
	eo = en
	goto a0
a1:
	bQ = bJ
	v = R
	aj = af
	w = 0
	aS = 1
	goto s
a2:
	ep = 10745184
	goto a3
a5:
	bL = aP + 1
	goto a7
a6:
	T = 0
	goto a8
a9:
	if 63 < p {
		q = p
		r = t
		s = S
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(p+aO))) = uint8(aQ)
	bM = p + 1
	goto ba
bb:
	ai = 0
	m.StepsLeft = a - 1
	aR = Fn7151(m, f, ag, aO, 64, T)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(aR < ai)|base.B2i32(aR == ai)&base.B2i32(ai < T) != 0 {
		q = ai
		r = t
		s = S
		goto b
	}
	bN = ag + aR
	bO = ai
	bP = t + aR
	goto bc
bd:
	ev = -1
	m.StepsLeft = a - 1
	bR = Fn7151(m, f, bQ, aO, v, aj)
	b = m.M
	a = m.StepsLeft
	if bR < 0 {
		goto b9
	}
	ew = 0
	if base.B2i32(aj <= ew)|bR == ew {
		goto ca
	}
	aT = 0
	bS = bR + w
	goto t
b9:
	q = 0
	r = w
	s = ev
	goto b
ca:
	q = 0
	r = w
	s = ev
	goto b
be:
	gI = *(*int32)(unsafe.Add(b, uint32(e)+4))
	gJ = *(*int32)(unsafe.Add(b, uint32(gI)+4))
	gK = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ey = e + 8
	ez = 0
	*(*int32)(unsafe.Add(b, uint32(ey))) = ez
	eA = *(*int32)(unsafe.Add(b, uint32(f)))
	if eA == ez {
		bT = 1
		goto z
	}
	eB = -1
	m.StepsLeft = a - 1
	eC = Fn7151(m, f, gJ+gK, f+8, eA, eB)
	b = m.M
	a = m.StepsLeft
	if eC < 0 {
		bT = eB
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	*(*int32)(unsafe.Add(b, uint32(ey))) = eC
	bT = 1
z:
	if 0 <= bT {
		goto b5
	}
	goto bf
b8:
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	*(*int32)(unsafe.Add(b, uint32(l4))) = eJ
	x = 1
	E = f
	y = 0
	z = k
	F = h
	A = l
	goto c
b6:
	m.StepsLeft = a - 1
	gW = Fn6323(m, l, aU, ak)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(b, uint32(l2)))
	if ak != gW {
		bV = eH
		goto y
	}
	eI = eH
	goto b7
}
func Fn7963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, aV, d, aW, aX, ab, aY, t, aZ, L, a0, ac, a1, a2, a3, ad int32
	var a4, a5, a6, a7, ae, af, a8, a9, ag, ba, N, ah, ai, bb, bc, bd int32
	var be, bf, aj, bg, ak, al, am, bh, bi, bj, bk, an, bl, ao, ap, bm int32
	var bn, aq, bo, bp, bq, br, ar, bs, bt, r, as, at, bu, j, bv, bw int32
	var bx, by, bz, bA, O, bB, au, P, D, bC, bD, av, bE, v, bF, bG int32
	var bH, Q, bI, R, bJ, bK, E, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, k, l, e, n, s, o, x, bX, aw, ax, y, S, bY int32
	var bZ, b0, T, b1, b2, ay, b3, az, b4, b5, f, b6, b7, aA, b8, aB int32
	var b9, aC, ca, cb, U, cc, F, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, G, cn, co, cp, cq, aD, aE, cr, cs, ct, cu, cv, cw, u, cx int32
	var cy, cz, aF, V, cA, aG, cB, cC, cD, cE, cF, cG, aH, z, W, cH int32
	var cI, cJ, A, H, cK, aI, cL, cM, aJ, cN, aK, w, cO, cP, cQ, X int32
	var aL, aM, cR, cS, cT, I, cU, cV, cW, cX, cY, cZ, c0, aN, c1, aO int32
	var c2, aP, c3, aQ, c4, c5, c6, c7, c8, aR, c9, da, db, B, dc, Y int32
	var dd, de, df, dg, dh, di, dj, dk, Z, dl, aS, dm, dn, aT, do, C int32
	var aa, dp, dq, aU, dr, J, ds, dt, p, q, g, h, i, du, dv, dw int32
	var dx, dy, K int32
	_, _, _, _, _, _, _ = ca, cj, co, c4, dd, dm, dp
	c = 0
	aV = m.G0
	d = aV - 112
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+104)) = c
	if l0 == c {
		goto s
	}
	if l0 != 0 {
		goto t
	}
	t = 0
u:
	if t == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(t)))
	L = aZ
w:
	if t == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(t)+4))
	ac = a0
y:
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if a1 == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	a6 = Fn6568(m, a5)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	switch a6 - 21 {
	case 0:
		l = c
		e = c
		n = c
		s = c
		o = c
		x = c
		goto e
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446323)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 112, ar, ar)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	p = c
	q = c
d:
	g = 0
	h = p
	i = q
b:
	m.StepsLeft = a - 1
	Fn6418(m, i)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8529(m, h)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(b, uint32(d)+104))
	m.StepsLeft = a - 1
	Fn6340(m, dw)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6340(m, g)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	K = 0
i:
	m.G0 = d + 112
	m.StepsLeft = a
	return K
s:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446323)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 143, ab, ab)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		K = c
		goto i
	}
a:
	m.StepsLeft = a
	return 0
t:
	t = l0 + 24
	goto u
v:
	L = 0
	goto w
x:
	ac = 0
	goto y
z:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446323)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 122, ad, ad)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = c
	goto i
e:
	if l == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(b, uint32(l)))
	aw = bX
F:
	if 0 < aw {
		goto G
	}
H:
	if x != 0 {
		goto I
	}
J:
	if n == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	f = Fn6314(m, 13248360)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if f == 0 {
		goto K
	}
	aC = 0
	m.StepsLeft = a - 1
	ca = Fn6329(m, f, 129, aC, d+12)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if n == 0 {
		goto L
	}
	cc = *(*int32)(unsafe.Add(b, uint32(n)+12))
	F = cc
M:
	m.StepsLeft = a - 1
	cd = Fn8565(m, n)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cf = Fn6558(m, cd)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(s))) = cf
	if 0 < F {
		goto N
	}
O:
	m.StepsLeft = a - 1
	cj = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cl = Fn8572(m, n)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn8554(m, L, cl, ac)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	co = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if G != 0 {
		goto P
	}
	aD = n
Q:
	aE = 0
	m.StepsLeft = a - 1
	cr = Fn8537(m, cq, aD, aE, aE, 1)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr <= 0 {
		g = f
		h = G
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn8529(m, G)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	cv = Fn8552(m, cu, d+32)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv <= 0 {
		goto R
	}
	u = 0
	cx = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	cy = Fn8537(m, cx, u, d+32, d+16, 1)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy <= 0 {
		g = f
		h = u
		i = e
		goto b
	}
	if F <= 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if aF == 0 {
		goto S
	}
	aG = aF
T:
	cB = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	cC = Fn8556(m, cB, aG)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if 0 < cC {
		goto m
	}
	cE = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	Fn6612(m, cE)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = 0
	g = f
	h = u
	i = e
	goto b
n:
	bu = m.G0
	j = bu - 16
	m.G0 = j
	bv = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	bw = Fn6568(m, bv)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 21 {
		goto U
	}
	by = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	bz = Fn6568(m, by)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if uint32(bz-21) < 6 {
		goto f
	}
	O = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if O == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(b, uint32(O)))
	if bB != 4 {
		goto f
	}
	au = O + 4
V:
	P = *(*int32)(unsafe.Add(b, uint32(au)))
	if P == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	D = Fn6416(m, P)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if D == 0 {
		goto o
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(P)+12)))
	if bD&16 == 0 {
		k = D
		goto c
	}
	av = 0
	m.StepsLeft = a - 1
	Fn6419(m, D, av, av)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = D
c:
	m.G0 = j + 16
	l = at
	e = k
	n = c
	s = c
	o = c
	x = as
	goto e
W:
	bt = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	r = af
	as = c
	at = bt
	goto n
D:
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if ap == 0 {
		goto X
	}
	bp = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	r = ap
	as = bp
	at = 0
	goto n
B:
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	am = *(*int32)(unsafe.Add(b, uint32(al)+12))
	if am != 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446323)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 116, an, an)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	p = c
	q = c
	goto d
C:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(b, uint32(N)+20))
	ai = *(*int32)(unsafe.Add(b, uint32(ah)+12))
	if ai != 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446323)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 116, aj, aj)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	p = c
	q = c
	goto d
A:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(b, uint32(ae)+20))
	if af != 0 {
		goto W
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446323)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 122, ag, ag)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	p = c
	q = c
	goto d
Z:
	bb = *(*int32)(unsafe.Add(b, uint32(N)+4))
	bc = *(*int32)(unsafe.Add(b, uint32(N)+24))
	bd = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	l = bb
	e = c
	n = ai
	s = bd
	o = bc
	x = c
	goto e
Y:
	bh = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	bi = *(*int32)(unsafe.Add(b, uint32(al)+4))
	l = c
	e = c
	n = am
	s = bi
	o = bh
	x = c
	goto e
X:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446323)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aq = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 122, aq, aq)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = c
	q = c
	goto d
o:
	k = 0
	goto c
f:
	v = 0
	bF = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	bG = Fn6568(m, bF)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if uint32(bG-21) < 6 {
		k = v
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if Q == 0 {
		k = v
		goto c
	}
	bI = *(*int32)(unsafe.Add(b, uint32(Q)))
	if bI != 16 {
		k = v
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	if R == 0 {
		k = v
		goto c
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(R)))
	if bJ <= 0 {
		k = v
		goto c
	}
	bK = *(*int32)(unsafe.Add(b, uint32(R)+8))
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = bK
	m.StepsLeft = a - 1
	E = Fn6420(m, 4)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if E == 0 {
		k = v
		goto c
	}
	bM = *(*int32)(unsafe.Add(b, uint32(r)+20))
	bN = *(*int32)(unsafe.Add(b, uint32(bM)+4))
	bO = *(*int32)(unsafe.Add(b, uint32(bN)))
	m.StepsLeft = a - 1
	bP = Fn6409(m, j+12, j+8, j+4, j, bO)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 32 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if bR != 16 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(b, uint32(j)+12))
	bT = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	bU = Fn6576(m, E, bS, bT)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto k
	}
	k = E
	goto c
U:
	au = r + 20
	goto V
k:
	m.StepsLeft = a - 1
	Fn6418(m, E)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto o
E:
	aw = -1
	goto F
G:
	ax = 0
	y = ax
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 0
	if base.B2i32(l == S)|base.B2i32(y < S) != 0 {
		T = S
		goto p
	}
	bY = *(*int32)(unsafe.Add(b, uint32(l)))
	if bY <= y {
		T = 0
		goto p
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(b, uint32(bZ+y<<2)))
	T = b0
p:
	m.StepsLeft = a - 1
	b1 = Fn7964(m, d+104, T, t)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		p = ax
		q = e
		goto d
	}
	ay = y + 1
	if l == 0 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(l)))
	az = b3
ac:
	if ay < az {
		y = ay
		goto aa
	}
	goto H
ab:
	az = -1
	goto ac
l:
	p = 0
	q = e
	goto d
I:
	m.StepsLeft = a - 1
	b4 = Fn7964(m, d+104, x, t)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto l
	}
	goto J
g:
	m.StepsLeft = a - 1
	Fn8405(m, w)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, J, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	g = f
	h = u
	i = e
	goto b
j:
	if l1 != 0 {
		C = l1
		goto h
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c7 = Fn6568(m, c6)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 22 {
		goto ad
	}
ae:
	if e == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(b, uint32(e)))
	if db <= 0 {
		goto q
	}
	m.StepsLeft = a - 1
	B = Fn6314(m, 13230068)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	Y = 0
	m.StepsLeft = a - 1
	dd = Fn6329(m, B, 130, Y, Y)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(b, uint32(e)+8))
	dg = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	dh = Fn6326(m, B, df, dg)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(b, uint32(e)))
	if dh == dj {
		C = B
		goto h
	}
	m.StepsLeft = a - 1
	Fn6340(m, B)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	p = Y
	q = e
	goto d
K:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aA, 8446323)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aB = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 524320, aB, aB)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	g = f
	h = aA
	i = e
	goto b
L:
	F = 0
	goto M
N:
	m.StepsLeft = a - 1
	ch = Fn8522(m, L, d+16, F, 0)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch <= 0 {
		g = f
		h = aC
		i = e
		goto b
	}
	goto O
P:
	aD = G
	goto Q
R:
	g = f
	h = 0
	i = e
	goto b
m:
	if o == 0 {
		goto af
	}
	cG = *(*int32)(unsafe.Add(b, uint32(o)))
	aH = cG
ag:
	if 0 < aH {
		goto ah
	}
ai:
	m.StepsLeft = a - 1
	Fn6408(m, d+32, U)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(d)+104))
	if aQ == 0 {
		goto aj
	}
	m.StepsLeft = a - 1
	c4 = Fn6336(m, aQ, f)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto j
S:
	m.StepsLeft = a - 1
	V = Fn6587(m, 13224372)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = V
	if V == 0 {
		g = f
		h = u
		i = e
		goto b
	}
	aG = V
	goto T
af:
	aH = -1
	goto ag
ah:
	z = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = 0
	if base.B2i32(o == W)|base.B2i32(z < W) != 0 {
		A = W
		goto r
	}
	cH = *(*int32)(unsafe.Add(b, uint32(o)))
	if cH <= z {
		A = 0
		goto r
	}
	cI = *(*int32)(unsafe.Add(b, uint32(o)+4))
	cJ = *(*int32)(unsafe.Add(b, uint32(cI+z<<2)))
	A = cJ
r:
	H = *(*int32)(unsafe.Add(b, uint32(A)+20))
	cK = *(*int32)(unsafe.Add(b, uint32(A)+16))
	m.StepsLeft = a - 1
	aI = Fn8464(m, cK)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if aI == 0 {
		g = f
		h = u
		i = e
		goto b
	}
	if H == 0 {
		goto al
	}
	cM = *(*int32)(unsafe.Add(b, uint32(H)))
	aJ = cM
am:
	if H == 0 {
		goto an
	}
	cN = *(*int32)(unsafe.Add(b, uint32(H)+4))
	aK = cN
ao:
	m.StepsLeft = a - 1
	w = Fn8406(m, aJ, aI, aK)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if w == 0 {
		g = f
		h = u
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	cP = Fn7945(m, w)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP <= 0 {
		goto ap
	}
	X = 0
	aL = d + 108
	aM = d + 32
	m.StepsLeft = a - 1
	cR = Fn7948(m, w, X, aL, aM, U)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR <= 0 {
		J = X
		goto g
	}
	cT = *(*int32)(unsafe.Add(b, uint32(d)+108))
	m.StepsLeft = a - 1
	I = Fn11736(m, cT, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if I == 0 {
		J = X
		goto g
	}
	m.StepsLeft = a - 1
	cV = Fn7948(m, w, I, aL, aM, U)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV <= 0 {
		goto aq
	}
	cX = *(*int32)(unsafe.Add(b, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(b, uint32(d)+108))
	m.StepsLeft = a - 1
	Fn6419(m, cX, I, cY)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8405(m, w)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = a - 1
	Fn11740(m, aN, 8993003, aN)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aO = z + 1
	if o == 0 {
		goto ar
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(o)))
	aP = c2
as:
	if aO < aP {
		z = aO
		goto ak
	}
	goto ai
al:
	aJ = 0
	goto am
an:
	aK = 0
	goto ao
ap:
	J = 0
	goto g
aq:
	J = I
	goto g
ar:
	aP = -1
	goto as
aj:
	*(*int32)(unsafe.Add(b, uint32(d)+104)) = f
	goto j
h:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+104))
	if aa == 0 {
		goto at
	}
	m.StepsLeft = a - 1
	dp = Fn6336(m, aa, C)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aU = aa
au:
	m.StepsLeft = a - 1
	Fn6418(m, e)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	K = aU
	goto i
av:
	m.StepsLeft = a - 1
	aT = Fn6314(m, 13248416)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if aT == 0 {
		p = aR
		q = e
		goto d
	}
	C = aT
	goto h
ad:
	aR = 0
	m.StepsLeft = a - 1
	c9 = Fn7970(m, l0, 2, aR)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto av
	}
	goto ae
q:
	m.StepsLeft = a - 1
	Z = Fn6314(m, 13230068)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if Z == 0 {
		goto l
	}
	aS = 0
	m.StepsLeft = a - 1
	dm = Fn6329(m, Z, 130, aS, aS)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	C = Z
	goto h
at:
	aU = C
	goto au
}
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, al, b, B, am, an, F, ao, ap, t, G, aq, u, H, ar, v int32
	var w, l, n, I, J, K, o, L, N, x, O, y, P, p, g, as int32
	var at, Q, au, z, av, aw, ax, R, ay, az, S, A, q, aA, aB, aC int32
	var aD, h, aE, aF, aG, aH, aI, aJ, aK, T, U, i, aL, aM, V, f int32
	var W, aN, aO, aP, X, aQ, aR, C, aS, aT, aU, aV, aW, aX, aY, Y int32
	var Z, j, aZ, a0, e, a1, a2, a3, a4, a5, a6, aa, a7, a8, D, a9 int32
	var ba, bb, bc, bd, be, ab, ac, r, bf, bg, bh, bi, s, bj, bk, bl int32
	var bm, ad, bn, ae, bo, af, bp, bq, br, k, bs, ag, bt, ah, bu, d int32
	var bv, bw, bx, by, ai, bz, bA, bB, bC, bD, bE, bF, bG, aj, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, ak, bP, bQ int64
	E = 0
	al = m.G0
	b = al - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	base.MemoryFill(m, b+32, E, int32(80))
	if l0 != 0 {
		goto i
	}
j:
	m.StepsLeft = c - 1
	Fn11732(m)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn11733(m, 8993003, 0, 8596881)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	F = 0
	m.StepsLeft = c - 1
	Fn11734(m, 6, 131, F, F)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	d = E
a:
	m.G0 = b + 128
	m.StepsLeft = c
	return d
k:
	ap = *(*int32)(unsafe.Add(a, uint32(B)+68))
	if ap != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if ad == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	bq = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	k = bq
e:
	if k != -1 {
		d = k
		goto a
	}
n:
	m.StepsLeft = c - 1
	Fn11732(m)
	a = m.M
	c = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	ag = 0
	m.StepsLeft = c - 1
	Fn11733(m, 8993003, ag, 8596881)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	ah = 0
	m.StepsLeft = c - 1
	Fn11734(m, 6, 133, ah, ah)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	d = ag
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto k
	}
	goto j
b:
	m.StepsLeft = c
	return 0
l:
	t = 1
	switch l1 {
	case 0:
		d = t
		goto a
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		S = t
		goto f
	case 4:
		goto q
	case 5:
		L = t
		goto g
	case 6:
		goto r
	default:
		goto n
	case 9:
		goto s
	case 16:
		goto t
	case 17:
		P = t
		goto h
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	case 24:
		goto z
	case 25:
		goto A
	case 26:
		goto B
	case 28:
		goto C
	case 39:
		goto D
	}
d:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	bl = Fn6741(m, bj, bk, b+32)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	k = bl
	goto e
r:
	s = b + 32
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(s))) = 8401700
	goto d
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	bh = Fn6742(m, bf, bg, b+32)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	k = bh
	goto e
y:
	if l2 < 0 {
		goto E
	}
	r = b + 32
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(r))) = 8401817
	goto c
B:
	j = b + 32
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(j))) = 8761550
	e = b + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8578091
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8641387
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	bL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	aa = Fn6742(m, a5, a6, j)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if aa <= 0 {
		d = aa
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8586027
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	bN = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	D = b + 52
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a9
	bP = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(D))) = bQ
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	bc = Fn6741(m, ba, bb, j)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = 0
	if ab < bc {
		goto F
	}
	ac = ab
G:
	d = ac
	goto a
A:
	if l2 < 16 {
		goto H
	}
	i = b + 32
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8756214
	V = 12
	f = b + V
	W = l3 + V
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8641387
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	bB = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bC
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	X = Fn6742(m, aO, aP, i)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if X <= 0 {
		d = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8585932
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	bD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8641387
	C = b + 52
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aS
	bF = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(C))) = bG
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	bH = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	aW = Fn6741(m, aU, aV, i)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Y = 0
	if Y < aW {
		goto I
	}
	Z = Y
J:
	d = Z
	goto a
C:
	q = b + 32
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q))) = 8632746
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	aC = Fn6742(m, aA, aB, q)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC <= 0 {
		goto K
	}
	h = b + 12
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8389603
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	bx = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	bz = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bA
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	aI = Fn6741(m, aG, aH, b+32)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	T = 0
	if T < aI {
		goto L
	}
	U = T
M:
	d = U
	goto a
f:
	A = b + 32
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(A))) = 8468029
	if S != 0 {
		goto c
	}
	goto d
p:
	S = 0
	goto f
x:
	g = b + 32
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8756177
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	Q = Fn6742(m, as, at, g)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if Q <= 0 {
		k = Q
		goto e
	}
	z = b + 12
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(z))) = 8749434
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	bv = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	R = Fn6741(m, aw, ax, g)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if R <= 0 {
		k = R
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = az
	goto a
h:
	p = b + 32
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(p))) = 8632742
	if P != 0 {
		goto c
	}
	goto d
t:
	P = 0
	goto h
D:
	O = 0
	if l2 < O {
		d = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	y = b + 32
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = 8747271
	goto c
g:
	N = 0
	if l2 < N {
		d = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	x = b + 32
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(x))) = 8500869
	if L != 0 {
		goto c
	}
	goto d
q:
	L = 0
	goto g
z:
	K = 0
	if l2 < K {
		d = K
		goto a
	}
	o = b + 32
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(o))) = 8415408
	goto c
v:
	n = b + 32
	if l2 < 0 {
		goto N
	}
	J = l2
O:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(n))) = 8586654
	goto d
u:
	l = b + 32
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(l))) = 8720590
	goto c
w:
	if uint32(l2-9) < 4294967289 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 15 - l2
	w = b + 32
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(w))) = 8585701
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	goto c
s:
	H = 0
	if l2 < H {
		d = H
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ar == l2 {
		d = 1
		goto a
	}
	v = b + 32
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(v))) = 8585701
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	goto c
o:
	G = 0
	if l2 < G {
		d = G
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aq == l2 {
		d = 1
		goto a
	}
	u = b + 32
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(u))) = 8585694
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -1
	goto c
P:
	d = 0
	goto a
N:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	J = I
	goto O
K:
	d = 0
	goto a
L:
	U = aK
	goto M
H:
	d = 0
	goto a
I:
	Z = aY
	goto J
F:
	ac = be
	goto G
E:
	d = -1
	goto a
m:
	m.StepsLeft = c - 1
	Fn11732(m)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	ae = 0
	m.StepsLeft = c - 1
	Fn11733(m, 8993003, ae, 8596881)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	af = 0
	m.StepsLeft = c - 1
	Fn11734(m, 6, 132, af, af)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	d = ae
	goto a
}
func Fn8670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cw, C, cx, d, cy, D, cz, g, cA, h, cB, E, cC, bk, cD int32
	var U, n, cE, e, cF, V, cG, cH, cI, cJ, cK, W, cL, cM, cN, cO int32
	var cP, cQ, w, X, Y, cR, cS, cT, F, Z, cU, cV, cW, cX, cY, bl int32
	var cZ, c0, c1, c2, x, aa, ab, ac, c3, bm, c4, ad, G, bn, bo, bp int32
	var ae, bq, br, af, ag, bs, bt, ah, ai, bu, aj, ak, bv, al, am, bw int32
	var bx, by, bz, bA, bB, bC, bD, c5, an, bE, bF, ao, bG, ap, aq, bH int32
	var ar, as, bI, at, au, bJ, bK, av, y, aw, ax, ay, c6, bL, c7, az int32
	var H, bM, bN, bO, aA, bP, bQ, aB, aC, bR, bS, aD, aE, bT, aF, aG int32
	var bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, c8, aJ, b3, b4, aK int32
	var b5, aL, aM, b6, aN, aO, b7, aP, aQ, b8, b9, aR, I, c9, da, db int32
	var dc, dd, j, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, J, dy, K, aS, dz, ca, aT, cb, cc int32
	var dA, dB, L, dC, N, aU, dD, cd, aV, ce, cf, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, i, dU, dV, dW, cg int32
	var dX, dY, dZ, d0, o, d1, d2, aW, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, f, ee, ef, eg, eh, r, ei, aX, ej, ek, el, em, en int32
	var eo, ep, eq, er, k, es, l, et, aY, eu, ev, aZ, z, a0, ew, a1 int32
	var a2, ex, ey, ez, u, eA, eB, a3, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, ch, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, s, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, p, fg, A, a4, a5, a6, fh, fi, fj, v, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var ci, fE, fF, cj, ck, fG, fH, fI, fJ, fK, O, fL, P, a7, fM, cl int32
	var a8, cm, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, B, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, t, f5, a9, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, Q, gf, R, ba, gg, cn, bb, co, c, cp, gh, cq, bc, gi, S int32
	var bd, T, be, cr, bf, cs, gj, gk, bg, bh, ct, bi, gl, gm, bj, gn int32
	var gp, cu, cv int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL int64
	q = 0
	cw = m.G0
	C = cw - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Fn6432(m, l3)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if h == 0 {
		c = q
		goto b
	}
	E = 1
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cC != E {
		n = q
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if bk == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bk)))
	U = cD
u:
	if 4294967293 <= uint32(U-4) {
		n = U
		goto g
	}
	c = q
b:
	if l3 != 0 {
		goto v
	}
h:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
g:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+92)))
	if cE&4 == 0 {
		I = E
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if e == 0 {
		c = q
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	gq = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gr
	cG = *(*int32)(unsafe.Add(a, uint32(V)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cG&-4 | (cH&1 | 4) | 2
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	m.StepsLeft = b - 1
	cJ = Fn6493(m, l2+100, cI, e, l3)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	gs = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gt
	cL = *(*int32)(unsafe.Add(a, uint32(W)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cL&-4 | (cM&1 | 4) | 2
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	m.StepsLeft = b - 1
	cO = Fn6493(m, l2+104, cN, e, l3)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto i
	}
	if n == 0 {
		goto w
	}
	w = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	Y = 0
	if base.B2i32(X == Y)|base.B2i32(w < Y) != 0 {
		F = Y
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if cR <= w {
		F = 0
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+w<<2)))
	F = cT
j:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	gu = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gv
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cU&-4 | (cV&1 | 4) | 2
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	m.StepsLeft = b - 1
	cX = Fn6493(m, F+16, cW, e, l3)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto y
	}
	bl = w + 1
	if bl != n {
		w = bl
		goto x
	}
w:
	m.StepsLeft = b - 1
	Fn6498(m, e)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if n != 0 {
		I = E
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+24))
	if c2 != 4046 {
		I = E
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ac = ab - 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if c3&4 != 0 {
		goto z
	}
	if ab == 0 {
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(c5+ac<<2)))
	bE = 0
	bF = 16
	ao = int32(uint32(an) >> (uint(bF) % 32))
	if ao != 0 {
		goto B
	}
	bG = bE
C:
	if ao != 0 {
		goto D
	}
	ap = an
E:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto F
	}
	bH = 0
G:
	if aq != 0 {
		goto H
	}
	ar = ap
I:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto J
	}
	bI = 0
K:
	if as != 0 {
		goto L
	}
	at = ar
M:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto N
	}
	bJ = 0
O:
	if au != 0 {
		goto P
	}
	bK = at
Q:
	av = ac<<5 | base.B2i32(an != bE) | bG | bH | bI | bJ + base.B2i32(1 < uint32(bK))
k:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ay = ax - 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if c6&4 != 0 {
		goto R
	}
	if ax == 0 {
		goto S
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c8+ay<<2)))
	b3 = 0
	b4 = 16
	aK = int32(uint32(aJ) >> (uint(b4) % 32))
	if aK != 0 {
		goto T
	}
	b5 = b3
U:
	if aK != 0 {
		goto V
	}
	aL = aJ
W:
	aM = int32(uint32(aL) >> 8)
	if aM != 0 {
		goto X
	}
	b6 = 0
Y:
	if aM != 0 {
		goto Z
	}
	aN = aL
aa:
	aO = int32(uint32(aN) >> 4)
	if aO != 0 {
		goto ab
	}
	b7 = 0
ac:
	if aO != 0 {
		goto ad
	}
	aP = aN
ae:
	aQ = int32(uint32(aP) >> 2)
	if aQ != 0 {
		goto af
	}
	b8 = 0
ag:
	if aQ != 0 {
		goto ah
	}
	b9 = aP
ai:
	aR = ay<<5 | base.B2i32(aJ != b3) | b5 | b6 | b7 | b8 + base.B2i32(1 < uint32(b9))
l:
	I = base.B2i32(av != aR)
e:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+92)))
	if c9&2 == 0 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	dc = Fn6493(m, l2+96, da, db, l3)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto m
	}
	c = 0
	goto b
t:
	U = -1
	goto u
i:
	m.StepsLeft = b - 1
	Fn6498(m, e)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	c = q
	goto b
y:
	m.StepsLeft = b - 1
	Fn6498(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c = 0
	goto b
z:
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 0 < bm {
		goto aj
	}
	bC = aa
ak:
	if ab != 0 {
		goto al
	}
	bD = 0
am:
	av = bD
	goto k
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = c4
	G = ac
	bn = aa
	bo = bm
	bp = aa
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto ao
	}
	ae = -1
ap:
	bq = 0
	br = 16
	af = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = int32(uint32(af) >> (uint(br) % 32))
	if ag != 0 {
		goto aq
	}
	bs = bq
ar:
	bt = 0
	if ag != 0 {
		goto as
	}
	ah = af
at:
	ai = int32(uint32(ah) >> 8)
	if ai != 0 {
		goto au
	}
	bu = bt
av:
	if ai != 0 {
		goto aw
	}
	aj = ah
ax:
	ak = int32(uint32(aj) >> 4)
	if ak != 0 {
		goto ay
	}
	bv = 0
az:
	if ak != 0 {
		goto aA
	}
	al = aj
aB:
	am = int32(uint32(al) >> 2)
	if am != 0 {
		goto aC
	}
	bw = 0
aD:
	if am != 0 {
		goto aE
	}
	bx = al
aF:
	if G != 0 {
		goto aG
	}
	by = bs | base.B2i32(af != bt) | bu | bv | bw + base.B2i32(1 < uint32(bx))
aH:
	bz = (ae^-1)&32 + bn + by
	bA = 1
	bB = bo - bA
	if bB != 0 {
		ad = ad + 4
		G = G - bA
		bn = bz
		bo = bB
		bp = ae
		goto an
	}
	bC = bz
	goto ak
ao:
	ae = bp
	goto ap
aq:
	bs = br
	goto ar
as:
	ah = ag
	goto at
au:
	bu = 8
	goto av
aw:
	aj = ai
	goto ax
ay:
	bv = 4
	goto az
aA:
	al = ak
	goto aB
aC:
	bw = 2
	goto aD
aE:
	bx = am
	goto aF
aG:
	by = bq
	goto aH
al:
	bD = bC
	goto am
A:
	av = 0
	goto k
B:
	bG = bF
	goto C
D:
	ap = ao
	goto E
F:
	bH = 8
	goto G
H:
	ar = aq
	goto I
J:
	bI = 4
	goto K
L:
	at = as
	goto M
N:
	bJ = 2
	goto O
P:
	bK = au
	goto Q
R:
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < bL {
		goto aI
	}
	b1 = aw
aJ:
	if ax != 0 {
		goto aK
	}
	b2 = 0
aL:
	aR = b2
	goto l
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	az = c7
	H = ay
	bM = aw
	bN = bL
	bO = aw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto aN
	}
	aA = -1
aO:
	bP = 0
	bQ = 16
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = int32(uint32(aB) >> (uint(bQ) % 32))
	if aC != 0 {
		goto aP
	}
	bR = bP
aQ:
	bS = 0
	if aC != 0 {
		goto aR
	}
	aD = aB
aS:
	aE = int32(uint32(aD) >> 8)
	if aE != 0 {
		goto aT
	}
	bT = bS
aU:
	if aE != 0 {
		goto aV
	}
	aF = aD
aW:
	aG = int32(uint32(aF) >> 4)
	if aG != 0 {
		goto aX
	}
	bU = 0
aY:
	if aG != 0 {
		goto aZ
	}
	aH = aF
a0:
	aI = int32(uint32(aH) >> 2)
	if aI != 0 {
		goto a1
	}
	bV = 0
a2:
	if aI != 0 {
		goto a3
	}
	bW = aH
a4:
	if H != 0 {
		goto a5
	}
	bX = bR | base.B2i32(aB != bS) | bT | bU | bV + base.B2i32(1 < uint32(bW))
a6:
	bY = (aA^-1)&32 + bM + bX
	bZ = 1
	b0 = bN - bZ
	if b0 != 0 {
		az = az + 4
		H = H - bZ
		bM = bY
		bN = b0
		bO = aA
		goto aM
	}
	b1 = bY
	goto aJ
aN:
	aA = bO
	goto aO
aP:
	bR = bQ
	goto aQ
aR:
	aD = aC
	goto aS
aT:
	bT = 8
	goto aU
aV:
	aF = aE
	goto aW
aX:
	bU = 4
	goto aY
aZ:
	aH = aG
	goto a0
a1:
	bV = 2
	goto a2
a3:
	bW = aI
	goto a4
a5:
	bX = bP
	goto a6
aK:
	b2 = b1
	goto aL
S:
	aR = 0
	goto l
T:
	b5 = b4
	goto U
V:
	aL = aK
	goto W
X:
	b6 = 8
	goto Y
Z:
	aN = aM
	goto aa
ab:
	b7 = 4
	goto ac
ad:
	aP = aO
	goto ae
af:
	b8 = 2
	goto ag
ah:
	b9 = aQ
	goto ai
m:
	if I == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	i = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if i == 0 {
		goto a8
	}
	gw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(i))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gx
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dV&-4 | (dW&1 | 4) | 2
	cg = 0
	dX = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	dY = Fn6460(m, cg, d, i, dX, l3)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	o = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if o == 0 {
		goto ba
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	gy = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = gz
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d3&-4 | (d4&1 | 4) | 2
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+24))
	m.StepsLeft = b - 1
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, d, o, d5, l3, d6)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn6498(m, o)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	f = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	ef = Fn6460(m, f, d, i, ee, l3)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, i)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if ef == 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if r == 0 {
		c = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	gA = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(r))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gB
	ej = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ej&-4 | (ek&1 | 4) | 2
	el = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	em = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	en = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+24))
	m.StepsLeft = b - 1
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, d, r, el, l3, em)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, r)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if ep == 0 {
		c = f
		goto b
	}
	if 0 < n {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	eR = Fn6464(m, l0, l0, g)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR == 0 {
		c = f
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eT != 0 {
		goto be
	}
bf:
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	m.StepsLeft = b - 1
	eY = Fn6452(m, d, l0, eX, l3)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if s == 0 {
		c = f
		goto b
	}
	gG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(s))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gH
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e1&-4 | (e2&1 | 4) | 2
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	e4 = Fn6460(m, 0, l0, s, e3, l3)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, s)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e4 == 0 {
		c = f
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e7 != 0 {
		goto bg
	}
bh:
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	fc = Fn6452(m, d, l0, fb, l3)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	fe = Fn6461(m, l0, d, g)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		c = f
		goto b
	}
	if n <= 0 {
		goto n
	}
	m.StepsLeft = b - 1
	p = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if p == 0 {
		c = f
		goto b
	}
	A = 0
	a4 = C + 4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	a6 = 0
	if base.B2i32(a5 == a6)|base.B2i32(A < a6) != 0 {
		v = a6
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fh <= A {
		v = 0
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+A<<2)))
	v = fj
o:
	fk = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	fl = Fn6464(m, d, fk, l0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl == 0 {
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	fo = Fn6452(m, D, d, fn, l3)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		goto c
	}
	gI = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(p))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = gJ
	fq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = fq&-4 | (fr&1 | 4) | 2
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	ft = Fn6460(m, 0, d, p, fs, l3)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fv != 0 {
		goto bj
	}
bk:
	fz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	fA = Fn6452(m, d, d, fz, l3)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	fC = Fn6461(m, l0, l0, d)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto c
	}
	ci = A + 1
	if ci != n {
		A = ci
		a4 = a4 + 4
		goto bi
	}
	m.StepsLeft = b - 1
	Fn6498(m, p)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
n:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cj == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ck == 0 {
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+24))
	if fH == 4046 {
		goto bl
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < O {
		goto bm
	}
	cm = O
bn:
	if cm == 0 {
		goto bo
	}
bp:
	fN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+24))
	m.StepsLeft = b - 1
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, l0, fN, fO, l3, fP)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != 0 {
		goto p
	}
	c = 0
	goto b
a7:
	j = 0
	de = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	m.StepsLeft = b - 1
	df = Fn6487(m, g, l1, de, l3)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		c = j
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	m.StepsLeft = b - 1
	di = Fn6488(m, g, g, dh, l3)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		c = j
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	m.StepsLeft = b - 1
	dl = Fn6487(m, d, l1, dk, l3)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		c = j
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	m.StepsLeft = b - 1
	do = Fn6488(m, d, d, dn, l3)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		c = j
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	du = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	m.StepsLeft = b - 1
	dw = Fn6915(m, g, g, dt, du, l3, dv)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		goto bq
	}
	cc = 0
br:
	m.StepsLeft = b - 1
	dA = Fn6915(m, d, d, dq, dr, l3, ds)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto bs
	}
	cf = 0
bt:
	if cf == 0 {
		c = j
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	dF = Fn6469(m, d, d, g, dE)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		c = j
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	m.StepsLeft = b - 1
	dI = Fn6488(m, d, d, dH, l3)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		c = j
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	m.StepsLeft = b - 1
	dM = Fn6484(m, d, d, dK, dL, l3)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		c = j
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	dP = Fn6453(m, l0, d, dO, l3)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		c = j
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	dS = Fn6467(m, l0, l0, g, dR)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto n
	}
	c = j
	goto b
bq:
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 < J {
		goto bu
	}
	cb = J
bv:
	if cb == 0 {
		goto bw
	}
bx:
	cc = 1
	goto br
bu:
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	K = J
	aS = dy + J<<2 - 4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dz != 0 {
		aT = K
		goto bz
	}
	ca = 1
	if ca < K {
		K = K - ca
		aS = aS - 4
		goto by
	}
	aT = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aT
	cb = aT
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto bx
bs:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < L {
		goto bA
	}
	ce = L
bB:
	if ce == 0 {
		goto bC
	}
bD:
	cf = cc
	goto bt
bA:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	N = L
	aU = dC + L<<2 - 4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dD != 0 {
		aV = N
		goto bF
	}
	cd = 1
	if cd < N {
		N = N - cd
		aU = aU - 4
		goto bE
	}
	aV = 0
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV
	ce = aV
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto bD
a8:
	c = 0
	goto b
a9:
	m.StepsLeft = b - 1
	Fn6498(m, i)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	c = cg
	goto b
ba:
	m.StepsLeft = b - 1
	Fn6498(m, i)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = 0
	goto b
bb:
	m.StepsLeft = b - 1
	Fn6498(m, i)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, o)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	c = 0
	goto b
bc:
	m.StepsLeft = b - 1
	k = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aY = 0
	if base.B2i32(l == aY)|base.B2i32(k == aY) == aY {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn6498(m, l)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, k)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	c = f
	goto b
bG:
	aZ = C + 4
	z = q
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a0 = Fn6434(m, l3)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	a2 = 0
	if base.B2i32(a1 == a2)|base.B2i32(z < a2) != 0 {
		u = a2
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ex <= z {
		u = 0
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+z<<2)))
	u = ez
q:
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gD
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = eA&-4 | (eB&1 | 4) | 2
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gE = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(k))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gF
	eC = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = eC&-4 | (eD&1 | 4) | 2
	eE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	eF = Fn6460(m, 0, d, l, eE, l3)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	eI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+24))
	m.StepsLeft = b - 1
	eL = m.T0[eK].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, a0, d, k, eH, l3, eI)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		goto f
	}
	ch = z + 1
	if ch != n {
		aZ = aZ + 4
		z = ch
		goto bH
	}
	m.StepsLeft = b - 1
	Fn6498(m, l)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, k)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bd
bI:
	m.StepsLeft = b - 1
	Fn6498(m, l)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, k)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	c = f
	goto b
f:
	goto bI
be:
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	eV = Fn6461(m, l0, l0, eU)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		c = f
		goto b
	}
	goto bf
bg:
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	e9 = Fn6461(m, l0, l0, e8)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 == 0 {
		c = f
		goto b
	}
	goto bh
bJ:
	m.StepsLeft = b - 1
	Fn6498(m, p)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c = 0
	goto b
c:
	goto bJ
bj:
	fw = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	fx = Fn6461(m, d, d, fw)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx == 0 {
		goto c
	}
	goto bk
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < Q {
		goto bK
	}
	co = Q
bL:
	if co == 0 {
		goto bM
	}
bN:
	c = 1
	goto b
p:
	m.StepsLeft = b - 1
	fU = Fn6464(m, h, h, l1)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU == 0 {
		goto bO
	}
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fW == 0 {
		goto d
	}
	B = 0
	fX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	fY = Fn6460(m, B, h, h, fX, l3)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY == 0 {
		c = B
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f0 != 0 {
		goto bP
	}
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f4 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if t == 0 {
		c = B
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	gK = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(t))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gL
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = f6&-4 | (f7&1 | 4) | 2
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	ga = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+24))
	m.StepsLeft = b - 1
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, t, f8, l3, f9)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, t)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gc == 0 {
		c = B
		goto b
	}
	goto d
bl:
	fI = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	m.StepsLeft = b - 1
	fJ = Fn6914(m, h, l0, cj, ck, l3, fI)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto p
	}
	c = 0
	goto b
bm:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = O
	a7 = fL + O<<2 - 4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fM != 0 {
		a8 = P
		goto bS
	}
	cl = 1
	if cl < P {
		P = P - cl
		a7 = a7 - 4
		goto bR
	}
	a8 = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
	cm = a8
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto bp
bO:
	c = 0
	goto b
bP:
	f1 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	f2 = Fn6461(m, h, h, f1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 == 0 {
		c = B
		goto b
	}
	goto bQ
bK:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Q
	ba = gf + Q<<2 - 4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if gg != 0 {
		bb = R
		goto bU
	}
	cn = 1
	if cn < R {
		R = R - cn
		ba = ba - 4
		goto bT
	}
	bb = 0
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	co = bb
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto bN
v:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cp != 0 {
		goto bV
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cq = gh - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cq
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	S = *(*int32)(unsafe.Add(a, uint32(gi+cq<<2)))
	if uint32(bc) <= uint32(S) {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	T = bc - S
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bd - T
	be = 1
	cr = (bd - be) & 15
	if T&be == 0 {
		bg = T
		bh = cr
		goto s
	}
	bf = 1
	cs = T - bf
	if bd&15 != bf {
		bg = cs
		bh = cr - bf
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gk
	bg = cs
	bh = 15
s:
	if bc == S+be {
		goto r
	}
	ct = bg
	bi = bh
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		goto bX
	}
	bj = bi - 1
bY:
	if bj != 0 {
		goto bZ
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gp
	cu = 15
b0:
	cv = ct - 2
	if cv != 0 {
		ct = cv
		bi = cu
		goto bW
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = S
	goto h
bV:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cp - 1
	goto h
bX:
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gm
	bj = 15
	goto bY
bZ:
	cu = bj - 1
	goto b0
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var c4, b, d, w, x, W, X, g, S, p, Y, Z, aa, ab, T, y int32
	var h, ac, ad, z, ae, af, ag, ah, ai, A, aj, ak, B, al, am, an int32
	var ao, C, ap, aq, ar, as, s, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, k, e, aL, c5, aM, aN, aO int32
	var c6, aP, aQ, aR, c7, aS, aT, aU, c8, aV, aW, aX, c9, aY, aZ, a0 int32
	var a1, da, a2, a3, a4, a5, db, a6, a7, a8, a9, dc, ba, bb, bc, l int32
	var dd, t, de, r, bd, df, be, bf, dg, bg, bh, dh, bi, bj, bk, bl int32
	var di, bm, bn, dj, bo, bp, dk, bq, br, bs, dl, bt, dm, bu, bv, dn int32
	var do, bw, dp, bx, dq, by, dr, bz, ds, dt, du, dv, dw, D, E, bA int32
	var bB, bC, i, U, q, bD, bE, bF, bG, F, V, j, bH, bI, G, bJ int32
	var bK, bL, bM, bN, H, bO, bP, I, bQ, bR, bS, bT, J, bU, bV, bW int32
	var bX, u, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, n, f, cg, dx, ch, ci, cj, dy, ck, cl, cm, dz int32
	var cn, co, cp, dA, cq, cr, cs, dB, ct, cu, cv, cw, dC, cx, cy, cz int32
	var cA, dD, cB, cC, cD, cE, dE, v, cF, K, dF, cG, dG, cH, cI, dH int32
	var dI, cJ, dJ, cK, dK, cL, dL, cM, dM, dN, dO, dP, dQ, L, N, o int32
	var dR, O, dS, P, cN, dT, cO, cP, dU, cQ, cR, dV, cS, cT, cU, cV int32
	var dW, cW, cX, dX, cY, cZ, dY, c0, c1, c2, c3, Q, R int32
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	if l2 <= 64 {
		goto F
	}
G:
	m.G0 = b + 32
	m.StepsLeft = c
	return
F:
	d = int32(uint32(l2+7) >> 3)
	w = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	if l8 != 0 {
		goto H
	}
	if uint32(l3) < uint32(d) {
		Q = x
		R = w
		goto a
	}
	bB = 8
	bC = base.I32_div_s(l2, bB)
	i = l2 - bC<<3
	if i != 0 {
		goto I
	}
	U = bB
J:
	q = 8 - i
	bD = d - 1
	bE = l0
	bF = l1
	bG = l3
	F = w
	V = x
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	j = b + 24
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = 4
	bJ = 252645135
	bK = (bH ^ int32(uint32(bI)>>(uint(G)%32))) & bJ
	bL = bK<<(uint(G)%32) ^ bI
	bM = 65535
	bN = bH ^ bK
	H = 16
	bO = bL&bM ^ int32(uint32(bN)>>(uint(H)%32))
	bP = bO ^ bL
	I = 2
	bQ = bO<<(uint(H)%32) ^ bN
	bR = 858993459
	bS = (int32(uint32(bP)>>(uint(I)%32)) ^ bQ) & bR
	bT = bS ^ bQ
	J = 8
	bU = bS<<(uint(I)%32) ^ bP
	bV = 16711935
	bW = (int32(uint32(bT)>>(uint(J)%32)) ^ bU) & bV
	bX = bW ^ bU
	u = 1
	bY = bW<<(uint(J)%32) ^ bT
	bZ = 1431655765
	b0 = (int32(uint32(bX)>>(uint(u)%32)) ^ bY) & bZ
	*(*int32)(unsafe.Add(a, uint32(j))) = b0 ^ bY
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b0<<(uint(u)%32) ^ bX
	m.StepsLeft = c - 1
	Fn9271(m, j, l4, u)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9271(m, j, l5, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9271(m, j, l6, u)
	a = m.M
	c = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = (b1 ^ int32(uint32(b2)>>(uint(u)%32))) & bZ
	b4 = b3 ^ b1
	b5 = b3<<(uint(u)%32) ^ b2
	b6 = (int32(uint32(b4)>>(uint(J)%32)) ^ b5) & bV
	b7 = b6 ^ b5
	b8 = b6<<(uint(J)%32) ^ b4
	b9 = (int32(uint32(b7)>>(uint(I)%32)) ^ b8) & bR
	ca = b9<<(uint(I)%32) ^ b7
	cb = b8 ^ b9
	cc = ca&bM ^ int32(uint32(cb)>>(uint(H)%32))
	cd = cc ^ ca
	ce = cc<<(uint(H)%32) ^ cb
	cf = (int32(uint32(cd)>>(uint(G)%32)) ^ ce) & bJ
	*(*int32)(unsafe.Add(a, uint32(j))) = cf ^ ce
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cf<<(uint(G)%32) ^ cd
	n = bE + d
	f = 0
	switch bD {
	case 0:
		cB = f
		cC = n
		cD = f
		goto b
	case 1:
		cx = f
		cy = n
		cz = f
		goto c
	case 2:
		ct = f
		cu = n
		cv = f
		goto d
	case 3:
		cq = f
		cr = n
		goto e
	case 4:
		cn = f
		co = n
		goto f
	case 5:
		ck = f
		cl = n
		goto g
	case 6:
		ch = f
		ci = n
		goto h
	case 7:
		goto L
	default:
		v = f
		cF = n
		K = f
	}
M:
	if l2 == 32 {
		goto N
	}
	if base.B2i32(l2 != 64) == 0 {
		L = v
		N = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if U != 0 {
		goto O
	}
P:
	if i != 0 {
		goto Q
	}
R:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = dP
	N = dQ
i:
	o = bF + d
	dR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = dR ^ K
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = dS ^ v
	switch bD {
	case 0:
		c0 = o
		goto j
	case 1:
		cY = o
		goto k
	case 2:
		cW = o
		goto l
	case 3:
		cU = o
		goto m
	case 4:
		cS = o
		goto n
	case 5:
		cQ = o
		goto o
	case 6:
		cO = o
		goto p
	case 7:
		goto S
	default:
		c2 = o
	}
T:
	c3 = bG - d
	if uint32(d) <= uint32(c3) {
		bE = cF + d
		bF = c2 + d
		bG = c3
		F = N
		V = L
		goto K
	}
	Q = L
	R = N
a:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l7))) = Q
	goto G
H:
	if uint32(l3) < uint32(d) {
		Q = x
		R = w
		goto a
	}
	W = 8
	X = base.I32_div_s(l2, W)
	g = l2 - X<<3
	if g != 0 {
		goto U
	}
	S = W
V:
	p = 8 - g
	Y = d - 1
	Z = l0
	aa = l1
	ab = l3
	T = x
	y = w
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	h = b + 24
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = 4
	ae = 252645135
	af = (ac ^ int32(uint32(ad)>>(uint(z)%32))) & ae
	ag = af<<(uint(z)%32) ^ ad
	ah = 65535
	ai = ac ^ af
	A = 16
	aj = ag&ah ^ int32(uint32(ai)>>(uint(A)%32))
	ak = aj ^ ag
	B = 2
	al = aj<<(uint(A)%32) ^ ai
	am = 858993459
	an = (int32(uint32(ak)>>(uint(B)%32)) ^ al) & am
	ao = an ^ al
	C = 8
	ap = an<<(uint(B)%32) ^ ak
	aq = 16711935
	ar = (int32(uint32(ao)>>(uint(C)%32)) ^ ap) & aq
	as = ar ^ ap
	s = 1
	at = ar<<(uint(C)%32) ^ ao
	au = 1431655765
	av = (int32(uint32(as)>>(uint(s)%32)) ^ at) & au
	*(*int32)(unsafe.Add(a, uint32(h))) = av ^ at
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = av<<(uint(s)%32) ^ as
	m.StepsLeft = c - 1
	Fn9271(m, h, l4, s)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9271(m, h, l5, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9271(m, h, l6, s)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = (aw ^ int32(uint32(ax)>>(uint(s)%32))) & au
	az = ay ^ aw
	aA = ay<<(uint(s)%32) ^ ax
	aB = (int32(uint32(az)>>(uint(C)%32)) ^ aA) & aq
	aC = aB ^ aA
	aD = aB<<(uint(C)%32) ^ az
	aE = (int32(uint32(aC)>>(uint(B)%32)) ^ aD) & am
	aF = aE<<(uint(B)%32) ^ aC
	aG = aD ^ aE
	aH = aF&ah ^ int32(uint32(aG)>>(uint(A)%32))
	aI = aH ^ aF
	aJ = aH<<(uint(A)%32) ^ aG
	aK = (int32(uint32(aI)>>(uint(z)%32)) ^ aJ) & ae
	*(*int32)(unsafe.Add(a, uint32(h))) = aK ^ aJ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aK<<(uint(z)%32) ^ aI
	k = Z + d
	e = 0
	switch Y {
	case 0:
		a6 = k
		a7 = e
		a8 = e
		goto q
	case 1:
		a2 = k
		a3 = e
		a4 = e
		goto r
	case 2:
		aY = k
		aZ = e
		a0 = e
		goto s
	case 3:
		aV = k
		aW = e
		goto t
	case 4:
		aS = k
		aT = e
		goto u
	case 5:
		aP = k
		aQ = e
		goto v
	case 6:
		aM = k
		aN = e
		goto w
	case 7:
		goto X
	default:
		ba = k
		bb = e
		bc = e
	}
Y:
	l = aa + d
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = dd ^ bc
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = de ^ bb
	switch Y {
	case 0:
		bq = l
		goto x
	case 1:
		bo = l
		goto y
	case 2:
		bm = l
		goto z
	case 3:
		bk = l
		goto A
	case 4:
		bi = l
		goto B
	case 5:
		bg = l
		goto C
	case 6:
		be = l
		goto D
	case 7:
		goto Z
	default:
		bs = l
	}
aa:
	if l2 == 32 {
		goto ab
	}
	if base.B2i32(l2 != 64) == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if S != 0 {
		goto ad
	}
ae:
	if g != 0 {
		goto af
	}
ag:
	dv = *(*int32)(unsafe.Add(a, uint32(b)))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = dv
	E = dw
E:
	bA = ab - d
	if uint32(d) <= uint32(bA) {
		Z = ba + d
		aa = bs + d
		ab = bA
		T = D
		y = E
		goto W
	}
	Q = D
	R = E
	goto a
U:
	S = 9
	goto V
q:
	a9 = a6 - 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = a9
	bb = a8 | dc
	bc = a7
	goto Y
r:
	a5 = a2 - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = a5
	a7 = a4
	a8 = db<<8 | a3
	goto q
s:
	a1 = aY - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = a1
	a3 = da<<16 | aZ
	a4 = a0
	goto r
t:
	aX = aV - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = aX
	aZ = c9 << 24
	a0 = aW
	goto s
u:
	aU = aS - 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = aU
	aW = aT | c8
	goto t
v:
	aR = aP - 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = aR
	aT = c7<<8 | aQ
	goto u
w:
	aO = aM - 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = aO
	aQ = c6<<16 | aN
	goto v
X:
	aL = k - 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = aL
	aN = c5 << 24
	goto w
x:
	br = bq - 1
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(r)
	bs = br
	goto aa
y:
	bp = bo - 1
	dk = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(dk)
	bq = bp
	goto x
z:
	bn = bm - 1
	dj = int32(uint32(r) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(dj)
	bo = bn
	goto y
A:
	bl = bk - 1
	di = int32(uint32(r) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(di)
	bm = bl
	goto z
B:
	bj = bi - 1
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(t)
	bk = bj
	goto A
C:
	bh = bg - 1
	dh = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(dh)
	bi = bh
	goto B
D:
	bf = be - 1
	dg = int32(uint32(t) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(dg)
	bg = bf
	goto C
Z:
	bd = l - 1
	df = int32(uint32(t) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(df)
	be = bd
	goto D
ab:
	D = y
	E = r
	goto E
ac:
	D = r
	E = t
	goto E
ad:
	base.MemoryCopy(m, b, X+b, S)
	goto ae
af:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dm = int32(int64(dl<<(uint(g)%32)) | int64(int32(uint32(bt)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dm)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dn = int32(int64(bu<<(uint(g)%32)) | int64(int32(uint32(bv)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dn)
	do = int32(int64(bt<<(uint(g)%32)) | int64(int32(uint32(bu)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(do)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dp = int32(int64(bv<<(uint(g)%32)) | int64(int32(uint32(bw)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dp)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dq = int32(int64(bw<<(uint(g)%32)) | int64(int32(uint32(bx)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dq)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dr = int32(int64(bx<<(uint(g)%32)) | int64(int32(uint32(by)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dr)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ds = int32(int64(by<<(uint(g)%32)) | int64(int32(uint32(bz)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	du = int32(int64(bz<<(uint(g)%32)) | int64(int32(uint32(dt)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(du)
	goto ag
I:
	U = 9
	goto J
b:
	cE = cC - 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	v = cB | dE
	cF = cE
	K = cD
	goto M
c:
	cA = cy - 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	cB = dD<<8 | cx
	cC = cA
	cD = cz
	goto b
d:
	cw = cu - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = dC<<16 | ct
	cy = cw
	cz = cv
	goto c
e:
	cs = cr - 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ct = dB << 24
	cu = cs
	cv = cq
	goto d
f:
	cp = co - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	cq = cn | dA
	cr = cp
	goto e
g:
	cm = cl - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	cn = dz<<8 | ck
	co = cm
	goto f
h:
	cj = ci - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	ck = dy<<16 | ch
	cl = cj
	goto g
L:
	cg = n - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	ch = dx << 24
	ci = cg
	goto h
N:
	L = F
	N = v
	goto i
O:
	base.MemoryCopy(m, b, bC+b, U)
	goto P
Q:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dG = int32(int64(dF<<(uint(i)%32)) | int64(int32(uint32(cG)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dH = int32(int64(cH<<(uint(i)%32)) | int64(int32(uint32(cI)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dH)
	dI = int32(int64(cG<<(uint(i)%32)) | int64(int32(uint32(cH)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dJ = int32(int64(cI<<(uint(i)%32)) | int64(int32(uint32(cJ)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dK = int32(int64(cJ<<(uint(i)%32)) | int64(int32(uint32(cK)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dL = int32(int64(cK<<(uint(i)%32)) | int64(int32(uint32(cL)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dM = int32(int64(cL<<(uint(i)%32)) | int64(int32(uint32(cM)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dM)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dO = int32(int64(cM<<(uint(i)%32)) | int64(int32(uint32(dN)>>(uint(q)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dO)
	goto R
j:
	c1 = c0 - 1
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(P)
	c2 = c1
	goto T
k:
	cZ = cY - 1
	dY = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(dY)
	c0 = cZ
	goto j
l:
	cX = cW - 1
	dX = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(dX)
	cY = cX
	goto k
m:
	cV = cU - 1
	dW = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(dW)
	cW = cV
	goto l
n:
	cT = cS - 1
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(O)
	cU = cT
	goto m
o:
	cR = cQ - 1
	dV = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(dV)
	cS = cR
	goto n
p:
	cP = cO - 1
	dU = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(dU)
	cQ = cP
	goto o
S:
	cN = o - 1
	dT = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(dT)
	cO = cN
	goto p
}
func Fn10393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aN, c, S, v, T, aO, U, V, w, aP, aQ, aR, aS, W, aT int32
	var aU, o, g, x, j, d, e, y, aV, aW, z, aX, X, aY, aZ, a0 int32
	var a1, a2, a3, r, a4, a5, a6, a7, k, a8, a9, Y, ba, bb, bc, Z int32
	var bd, aa, be, bf, bg, ab, bh, bi, ac, bj, bk, bl, ad, bm, A, s int32
	var bn, B, bo, bp, bq, ae, br, bs, bt, bu, C, bv, bw, af, bx, by int32
	var bz, bA, ag, D, ah, ai, p, bB, bC, aj, bD, bE, bF, bG, bH, bI int32
	var i, bJ, ak, bK, al, bL, am, an, E, t, bM, bN, bO, bP, ao, bQ int32
	var bR, bS, bT, bU, bV, u, bW, bX, ap, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, l, aq, b6, F, ar, as, at, G, b7, b8, b9, ca, H, I, cb int32
	var cc, cd, ce, au, J, av, cf, aw, ax, q, cg, ch, ay, K, ci, cj int32
	var az, ck, cl, cm, cn, co, cp, cq, cr, aA, L, aB, cs, aC, aD, N int32
	var ct, cu, aE, O, aF, cv, aG, aH, P, cw, cx, aI, Q, aJ, cy, aK int32
	var aL, n, cz, cA, cB, cC, R, cD, cE, aM, cF, cG, cH, cI, h int32
	var cJ, cK, cL, cM, cN, cO int64
	f = 0
	aN = m.G0
	c = aN - 240
	m.G0 = c
	if l0 == f {
		h = f
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	if S == 0 {
		goto k
	}
	v = l1
	T = S
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aO = Fn18578(m, 8719398, T)
	b = m.M
	a = m.StepsLeft
	if aO == 0 {
		goto t
	}
	U = v + 20
	V = *(*int32)(unsafe.Add(b, uint32(U)))
	if V != 0 {
		v = U
		T = V
		goto s
	}
k:
	w = 0
u:
	if w != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(b, uint32(l1)))
	if au == 0 {
		goto l
	}
	J = l1
	av = au
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cf = Fn18578(m, 8688260, av)
	b = m.M
	a = m.StepsLeft
	if cf == 0 {
		goto y
	}
	aw = J + 20
	ax = *(*int32)(unsafe.Add(b, uint32(aw)))
	if ax != 0 {
		J = aw
		av = ax
		goto x
	}
l:
	q = 0
z:
	if q == 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(b, uint32(q)+4))
	switch cg - 1 {
	case 0:
		goto A
	default:
		h = f
	case 3:
		goto B
	}
c:
	m.G0 = c + 240
	m.StepsLeft = a
	return h
t:
	w = v
	goto u
v:
	m.StepsLeft = a - 1
	aP = Fn6693(m, c+212, c - -64, 128)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto C
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch aU - 1 {
	case 0:
		goto D
	default:
	case 5:
		goto E
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8719014)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = b1
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524556, 8760144, c+16)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn6701(m, c+212)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 == 0 {
		h = f
		goto c
	}
a:
	m.StepsLeft = a
	return 0
C:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8719014)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524303, W, W)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = f
	goto c
F:
	l = c + 212
	aq = c + 60
	if aq == 0 {
		goto G
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(l)+12))
	*(*int32)(unsafe.Add(b, uint32(aq))) = b6
G:
	F = 0
	ar = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ar == F {
		goto H
	}
	G = ar
I:
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(l)+24)))
	if b7&1 != 0 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(b, uint32(l)+8))
	H = G + ca
m:
	I = H
K:
	m.StepsLeft = a - 1
	Fn6701(m, l)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if I == 0 {
		h = f
		goto c
	}
	cc = *(*int32)(unsafe.Add(b, uint32(c)+60))
	m.StepsLeft = a - 1
	cd = Fn6727(m, w, I, cc)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		h = f
		goto c
	}
	goto w
n:
	m.StepsLeft = a - 1
	b3 = Fn6696(m, c+212)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto F
	}
	goto d
E:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	switch Z + 4 {
	case 0:
		goto L
	default:
		A = Z
	case 3:
		goto M
	}
N:
	if 1 < uint32(A+3) {
		p = A
		goto O
	}
	s = -1
P:
	bn = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	B = Fn8576(m, bn)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if B <= 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(b, uint32(bs)+20))
	m.StepsLeft = a - 1
	bu = Fn6495(m, bt)
	b = m.M
	a = m.StepsLeft
	C = base.I32_div_s(bu+7, int32(8))
	if base.B2i32(3 <= C)&base.B2i32(B <= C-2) == 0 {
		goto R
	}
	by = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bz = *(*int32)(unsafe.Add(b, uint32(by)+20))
	m.StepsLeft = a - 1
	bA = Fn6495(m, bz)
	b = m.M
	a = m.StepsLeft
	if bA&7 == 1 {
		goto S
	}
	ag = -2
T:
	D = C - B + ag
	if D < s {
		goto U
	}
	ah = s
V:
	if s < 0 {
		goto W
	}
	ai = ah
X:
	p = ai
O:
	if p < 0 {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if p < bE {
		goto Z
	}
	i = c + 192
	if i == 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(b, _consts[174]))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = bJ
	cJ = *(*int64)(unsafe.Add(b, _consts[175]))
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = cJ
	cK = *(*int64)(unsafe.Add(b, _consts[176]))
	*(*int64)(unsafe.Add(b, uint32(i))) = cK
	ak = 1
ab:
	if ak == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = bK
	al = 1
ad:
	if al == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if i == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = bL
	am = 1
af:
	if am == 0 {
		goto g
	}
	if i == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = p
	an = 1
ah:
	if an == 0 {
		goto g
	}
	E = 0
	t = c + 212
	m.StepsLeft = a - 1
	bM = Fn9711(m, t)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		u = E
		goto i
	}
	if i == 0 {
		goto ai
	}
	bO = *(*int32)(unsafe.Add(b, uint32(c+208)))
	bP = *(*int32)(unsafe.Add(b, _consts[177]))
	cL = *(*int64)(unsafe.Add(b, uint32(i)))
	cM = *(*int64)(unsafe.Add(b, _consts[178]))
	cN = *(*int64)(unsafe.Add(b, _consts[179]))
	cO = *(*int64)(unsafe.Add(b, uint32(c+200)))
	ao = base.B2i32(base.I64_extend_i32_u(bO^bP)|(cL^cM|(cN^cO)) == 0)
aj:
	if ao != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	bQ = Fn10368(m, t, i)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto o
	}
	u = E
i:
	if u != 0 {
		goto n
	}
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8719014)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, ap, ap)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
D:
	o = c + 212
	g = 11
	x = -1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j <= 256 {
		goto ak
	}
	switch j - 1094 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	default:
	}
	switch j - 672 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	default:
	}
	if j != 257 {
		k = x
		goto e
	}
	d = 10850457
	e = g
b:
	y = 0
	m.StepsLeft = a - 1
	aV = Fn9711(m, o)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		k = y
		goto e
	}
	z = 0
	aX = m.G0
	X = aX - 16
	m.G0 = X
	m.StepsLeft = a - 1
	aY = Fn6697(m, o)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		r = z
		goto j
	}
	m.StepsLeft = a - 1
	a0 = Fn6690(m, o)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		r = z
		goto j
	}
	m.StepsLeft = a - 1
	a2 = Fn6698(m, o, 5, 1)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		r = z
		goto j
	}
	r = 1
j:
	m.G0 = X + 16
	if r == 0 {
		k = y
		goto e
	}
	m.StepsLeft = a - 1
	a4 = Fn9706(m, o, -1, d, e)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		k = y
		goto e
	}
	m.StepsLeft = a - 1
	a6 = Fn9712(m, o)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	k = base.B2i32(a6 != 0)
e:
	if 0 < k {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8719014)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if k == 0 {
		goto av
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = bb
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524556, 8760254, c+32)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
aq:
	d = 10850446
	e = g
	goto b
ap:
	d = 10850435
	e = g
	goto b
ao:
	d = 10850424
	e = g
	goto b
an:
	d = 10850413
	e = g
	goto b
am:
	d = 10850402
	e = g
	goto b
al:
	d = 10850391
	e = g
	goto b
at:
	d = 10850380
	e = g
	goto b
as:
	d = 10850369
	e = g
	goto b
ar:
	d = 10850358
	e = g
	goto b
au:
	d = 10850347
	e = g
	goto b
aw:
	if j != 64 {
		k = x
		goto e
	}
	d = 10850336
	e = g
	goto b
ax:
	d = 10850476
	e = 7
	goto b
ay:
	d = 10850325
	e = g
	goto b
ak:
	if j <= 94 {
		goto az
	}
	if j == 95 {
		goto ax
	}
	if j != 117 {
		k = x
		goto e
	}
	d = 10850468
	e = 8
	goto b
az:
	switch j - 3 {
	case 0:
		d = 10850314
		e = g
		goto b
	case 1:
		goto ay
	default:
		goto aw
	}
av:
	Y = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, Y, Y)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
L:
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	ac = Fn8576(m, bi)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 < ac {
		s = ac
		goto P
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
	Fn11733(m, 8993003, 0, 8585838)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 122, ad, ad)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
M:
	bd = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aa = Fn8576(m, bd)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if 0 < aa {
		A = aa
		goto N
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8585838)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 122, ab, ab)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
Q:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8585838)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 122, ae, ae)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
R:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8585838)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 158, af, af)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
S:
	ag = -3
	goto T
U:
	ah = D
	goto V
W:
	ai = D
	goto X
Y:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8585838)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, aj, aj)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
Z:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8585838)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = p
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = bH
	m.StepsLeft = a - 1
	Fn11734(m, 57, 172, 8759996, c+48)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
aa:
	ak = 0
	goto ab
ac:
	al = 0
	goto ad
ae:
	am = 0
	goto af
ag:
	an = 0
	goto ah
o:
	m.StepsLeft = a - 1
	bS = Fn9706(m, t, -1, 10850303, 11)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		u = E
		goto i
	}
	m.StepsLeft = a - 1
	bU = Fn9712(m, t)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	u = base.B2i32(bU != 0)
	goto i
ai:
	ao = 1
	goto aj
H:
	as = *(*int32)(unsafe.Add(b, uint32(l)))
	if as == 0 {
		H = F
		goto m
	}
	at = *(*int32)(unsafe.Add(b, uint32(as)+4))
	if at == 0 {
		H = F
		goto m
	}
	G = at
	goto I
J:
	b8 = *(*int32)(unsafe.Add(b, uint32(l)+16))
	b9 = *(*int32)(unsafe.Add(b, uint32(l)+8))
	I = G + b8 - b9
	goto K
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aA == 0 {
		goto p
	}
	L = l1
	aB = aA
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cs = Fn18578(m, 8426843, aB)
	b = m.M
	a = m.StepsLeft
	if cs == 0 {
		goto aB
	}
	aC = L + 20
	aD = *(*int32)(unsafe.Add(b, uint32(aC)))
	if aD != 0 {
		L = aC
		aB = aD
		goto aA
	}
p:
	N = 0
aC:
	if N != 0 {
		goto aD
	}
aE:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aE == 0 {
		goto q
	}
	O = l1
	aF = aE
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cv = Fn18578(m, 8426555, aF)
	b = m.M
	a = m.StepsLeft
	if cv == 0 {
		goto aG
	}
	aG = O + 20
	aH = *(*int32)(unsafe.Add(b, uint32(aG)))
	if aH != 0 {
		O = aG
		aF = aH
		goto aF
	}
q:
	P = 0
aH:
	if P != 0 {
		goto aI
	}
aJ:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aI == 0 {
		goto r
	}
	Q = l1
	aJ = aI
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cy = Fn18578(m, 8585874, aJ)
	b = m.M
	a = m.StepsLeft
	if cy == 0 {
		goto aL
	}
	aK = Q + 20
	aL = *(*int32)(unsafe.Add(b, uint32(aK)))
	if aL != 0 {
		Q = aK
		aJ = aL
		goto aK
	}
r:
	n = 0
aM:
	if n == 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(b, uint32(n)+4))
	switch cz - 1 {
	case 0:
		goto aN
	default:
	case 3:
		goto aO
	}
h:
	h = 1
	goto c
y:
	q = J
	goto z
aP:
	co = *(*int32)(unsafe.Add(b, uint32(K<<2)+uint32(_consts[180])))
	cp = *(*int32)(unsafe.Add(b, uint32(co)+4))
	m.StepsLeft = a - 1
	cq = Fn6725(m, q, cp)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		h = f
		goto c
	}
	goto f
A:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	cm = Fn6706(m, q, cl)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto f
	}
	h = f
	goto c
B:
	ch = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	ay = 1
	K = ch - ay
	if base.B2i32(uint32(K) <= 5)&(int32(base.Ui32(int32(53))>>(uint(K)%32))&ay) != 0 {
		goto aP
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8484711)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, az, az)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto f
aB:
	N = L
	goto aC
aD:
	m.StepsLeft = a - 1
	ct = Fn6725(m, N, l0+32)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		h = f
		goto c
	}
	goto aE
aG:
	P = O
	goto aH
aI:
	m.StepsLeft = a - 1
	cw = Fn6725(m, P, l0+96)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		h = f
		goto c
	}
	goto aJ
aL:
	n = Q
	goto aM
aO:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if uint32(R) <= 4294967291 {
		goto aQ
	}
	cG = *(*int32)(unsafe.Add(b, uint32(R<<2)+uint32(_consts[181])))
	m.StepsLeft = a - 1
	cH = Fn6725(m, n, cG)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		h = f
		goto c
	}
	goto h
aN:
	cA = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = a - 1
	cB = Fn6706(m, n, cA)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto h
	}
	h = f
	goto c
aQ:
	cD = *(*int32)(unsafe.Add(b, uint32(n)+12))
	cE = *(*int32)(unsafe.Add(b, uint32(n)+8))
	*(*int32)(unsafe.Add(b, uint32(c))) = R
	m.StepsLeft = a - 1
	aM = Fn6348(m, cE, cD, 8760288, c)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if aM <= 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(n)+16)) = aM
	goto h
}
func Fn11846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, ad, c, d, p, q, ae, af, r, s, ag, t, C, D, ah, u int32
	var E, F, ai, aj, ak, al, am, an, ao, ap, aq, ar, G, H, l, e int32
	var I, as, at, v, au, av, aw, w, ax, g, ay, az, aA, aB, aC, aD int32
	var aE, J, aF, K, L, N, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, f, O int32
	var P, Q, a4, R, S, a5, a6, a7, a8, a9, ba, bb, bc, x, T, bd int32
	var be, U, bf, V, W, bg, bh, bi, bj, bk, bl, bm, bn, y, X, Y int32
	var z, bo, bp, bq, br, A, Z, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, aa, bE, bF, bG, bH, n, o, bI, ab, ac, j, i, k int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, h int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, an, ap, as, aI, aM, aO, aQ, aS, aU, aW, aY, a0, a2, a5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a7, a9, bq, bs, bu, bw, by, bA, bC, bE, bG, bJ, bL, bN, bP, bR
	_, _, _ = bT, bV, bZ
	B = 0
	ad = m.G0
	c = ad - 352
	m.G0 = c
	if l3&2048 != 0 {
		goto j
	}
	d = 8992977
k:
	if l3&1024 != 0 {
		goto l
	}
	p = 8903187
m:
	q = 0
	if base.B2i32(l2 == q)|base.B2i32(l3&64 == q) == q {
		goto n
	}
	n = 8596178
	o = 0
	switch l4 - 22 {
	case 0:
		goto o
	case 1:
		j = o
		i = n
		k = 8770603
		goto d
	default:
	}
	if l4 == 786 {
		goto p
	}
	if l4 != 1059 {
		goto q
	}
	j = o
	i = n
	k = 8770618
d:
	*(*int32)(unsafe.Add(b, uint32(c)+272)) = d
	m.StepsLeft = a - 1
	bJ = Fn6342(m, l0, 8506136, c+272)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bL = Fn6342(m, l0, 8852224, 0)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+260)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+256)) = i
	m.StepsLeft = a - 1
	bN = Fn6342(m, l0, 8507100, c+256)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+240)) = p
	m.StepsLeft = a - 1
	bP = Fn6342(m, l0, 8852347, c+240)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if j == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(b, uint32(c)+212)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = i
	m.StepsLeft = a - 1
	bT = Fn6342(m, l0, 8507117, c+208)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+196)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+192)) = d
	m.StepsLeft = a - 1
	bV = Fn6342(m, l0, 8504125, c+192)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bX = Fn11845(m, l0, l1, l2, l3, l7)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(c)+176)) = d
	m.StepsLeft = a - 1
	bZ = Fn6342(m, l0, 8515931, c+176)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
u:
	h = 1
c:
	m.G0 = c + 352
	m.StepsLeft = a
	return h
j:
	d = 8992899
	goto k
l:
	p = 8903206
	goto m
g:
	h = 0
	goto c
n:
	m.StepsLeft = a - 1
	ae = Fn8522(m, l8, c+288, 32, 0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		h = B
		goto c
	}
	r = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = c + 288 + r
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	t = ag & 15
	if uint32(t) < 10 {
		goto w
	}
	C = t + 55
x:
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(C)
	D = s + 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	u = ah & 15
	if uint32(u) < 10 {
		goto y
	}
	E = u + 55
z:
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(E)
	F = r + 2
	if F != 32 {
		r = F
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = d
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+320)) = uint8(ai)
	m.StepsLeft = a - 1
	aj = Fn6342(m, l0, 8506136, c+160)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn6342(m, l0, 8852369, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = p
	m.StepsLeft = a - 1
	an = Fn6342(m, l0, 8852502, c+144)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn6330(m, l0, 8941198)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l6 == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l6)))
	G = ar
B:
	if 0 < G {
		goto C
	}
D:
	*(*int32)(unsafe.Add(b, uint32(c)+136)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+132)) = d
	S = c + 288
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = S
	m.StepsLeft = a - 1
	a5 = Fn6342(m, l0, 8504298, c+128)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+116)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = d
	m.StepsLeft = a - 1
	a7 = Fn6342(m, l0, 8504088, c+112)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = S
	m.StepsLeft = a - 1
	a9 = Fn6342(m, l0, 8504204, c+96)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+348)) = l1
	if l3&32832 != 64 {
		goto E
	}
	x = *(*int32)(unsafe.Add(b, uint32(l7)+16))
	if x != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770096)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 202, U, U)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
w:
	C = t | 48
	goto x
y:
	E = u | 48
	goto z
A:
	G = -1
	goto B
C:
	H = 0
	l = H
	e = H
	I = B
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I != 0 {
		goto I
	}
J:
	v = 0
	if base.B2i32(l6 == v)|base.B2i32(l < v) != 0 {
		w = v
		goto h
	}
	au = *(*int32)(unsafe.Add(b, uint32(l6)))
	if au <= l {
		w = 0
		goto h
	}
	av = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	aw = *(*int32)(unsafe.Add(b, uint32(av+l<<2)))
	w = aw
h:
	ax = *(*int32)(unsafe.Add(b, uint32(w)))
	m.StepsLeft = a - 1
	g = Fn6568(m, ax)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	switch g - 1100 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	m.StepsLeft = a - 1
	aD = Fn6560(m, g)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn8018(m, aD)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if J == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(J)+48))
	if K == 0 {
		goto e
	}
	L = 0
	m.StepsLeft = a - 1
	N = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, 2, L, c+336)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 < N {
		goto M
	}
	if N == -2 {
		goto e
	}
	h = 0
	goto c
I:
	m.StepsLeft = a - 1
	as = Fn6326(m, l0, 8903282, 1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto J
i:
	Q = l + 1
	if l6 == 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(l6)))
	R = a4
O:
	if Q < R {
		l = Q
		e = O
		I = P
		goto H
	}
	goto D
b:
	O = f
	P = 1
	goto i
L:
	m.StepsLeft = a - 1
	aB = Fn6330(m, l0, 8864474)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		f = e
		goto b
	}
	h = 0
	goto c
K:
	m.StepsLeft = a - 1
	az = Fn6330(m, l0, 8857655)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		f = e
		goto b
	}
	h = 0
	goto c
e:
	if g <= 808 {
		goto P
	}
	switch g - 982 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if g == 809 {
		goto S
	}
T:
	if e != 0 {
		goto U
	}
	m.StepsLeft = a - 1
	a0 = Fn6330(m, l0, 8555244)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = 1
	goto b
M:
	aH = *(*int32)(unsafe.Add(b, uint32(c)+336))
	m.StepsLeft = a - 1
	aI = Fn6330(m, l0, aH)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(b, uint32(c)+336))
	m.StepsLeft = a - 1
	Fn11740(m, aK, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = e
	goto b
S:
	m.StepsLeft = a - 1
	a2 = Fn6330(m, l0, 8869393)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = e
	goto b
R:
	m.StepsLeft = a - 1
	aY = Fn6330(m, l0, 8882083)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = e
	goto b
Q:
	m.StepsLeft = a - 1
	aW = Fn6330(m, l0, 8864760)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = e
	goto b
V:
	m.StepsLeft = a - 1
	aU = Fn6330(m, l0, 8881890)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = e
	goto b
W:
	m.StepsLeft = a - 1
	aS = Fn6330(m, l0, 8871456)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = e
	goto b
X:
	m.StepsLeft = a - 1
	aQ = Fn6330(m, l0, 8864484)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = e
	goto b
Y:
	m.StepsLeft = a - 1
	aO = Fn6330(m, l0, 8867055)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = e
	goto b
P:
	switch g - 672 {
	case 0:
		goto X
	case 1:
		goto W
	case 2:
		goto V
	default:
	}
	if g == 4 {
		goto Y
	}
	if g != 64 {
		goto T
	}
	m.StepsLeft = a - 1
	aM = Fn6330(m, l0, 8888843)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = e
	goto b
U:
	O = 1
	P = 0
	goto i
N:
	R = -1
	goto O
f:
	if A == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = d
	Z = c + 288
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = Z
	m.StepsLeft = a - 1
	bs = Fn6342(m, l0, 8504202, c+80)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = p
	m.StepsLeft = a - 1
	bu = Fn6342(m, l0, 8852320, c - -64)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a - 1
	bw = Fn6342(m, l0, 8507080, c+48)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = d
	m.StepsLeft = a - 1
	by = Fn6342(m, l0, 8506100, c+32)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn6342(m, l0, 8852224, 0)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	bC = Fn6342(m, l0, 8504272, c+16)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	bE = Fn11845(m, l0, l1, aa, aa, l7)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = Z
	m.StepsLeft = a - 1
	bG = Fn6342(m, l0, 8504185, c)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto u
E:
	m.StepsLeft = a - 1
	bb = Fn11844(m, l2, l0, l3)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	A = bb
	goto f
aa:
	*(*int64)(unsafe.Add(b, uint32(c)+340)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+336)) = l0
	V = c + 348
	W = c + 336
	m.StepsLeft = a - 1
	bg = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, V, l7, W)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(b, uint32(c)+340))
	m.StepsLeft = a - 1
	bj = Fn11844(m, l2, bi, l3)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(b, uint32(x)+16))
	m.StepsLeft = a - 1
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13, V, l7, W)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if 0 < bm {
		goto ab
	}
	y = 0
ac:
	X = *(*int32)(unsafe.Add(b, uint32(c)+340))
	if X == l0 {
		A = y
		goto f
	}
	Y = X
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn6337(m, Y)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, uint32(c)+340))
	m.StepsLeft = a - 1
	bq = Fn6315(m, bp)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+340)) = z
	if l0 != z {
		Y = z
		goto ad
	}
	A = y
	goto f
F:
	T = *(*int32)(unsafe.Add(b, uint32(x)+16))
	if T != 0 {
		goto aa
	}
	goto G
ab:
	y = bj
	goto ac
Z:
	h = 0
	goto c
q:
	j = 1
	i = n
	k = 0
	goto d
p:
	j = o
	i = 8389718
	k = 8770587
	goto d
o:
	if l5 == 204 {
		goto ae
	}
	if l6 == 0 {
		goto af
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l6)))
	ab = bI
ag:
	if 0 <= ab {
		goto ah
	}
	ac = 8398763
ai:
	j = o
	i = n
	k = ac
	goto d
ae:
	j = o
	i = n
	k = 8431995
	goto d
af:
	ab = -1
	goto ag
ah:
	ac = 8770637
	goto ai
r:
	*(*int32)(unsafe.Add(b, uint32(c)+224)) = k
	m.StepsLeft = a - 1
	bR = Fn6342(m, l0, 8852291, c+224)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto s
t:
	h = 0
	goto c
}
func Fn11931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aV, c, aW, t, aX, aY, V, aZ, W, a0, B, a1, X, a2, Y int32
	var Z, a3, a4, aa, a5, ab, a6, ac, a7, g, J, ad, a8, a9, ba, ae int32
	var bb, bc, af, C, bd, be, bf, ag, i, ah, bg, bh, bi, bj, K, bk int32
	var D, bl, bm, bn, bo, bp, bq, br, bs, o, p, q, bt, ai, bu, bv int32
	var e, bw, bx, aj, by, ak, bz, r, j, L, bA, E, s, u, bB, N int32
	var bC, O, bD, al, am, bE, an, ao, bF, bG, bH, P, bI, ap, bJ, bK int32
	var bL, bM, bN, aq, F, bO, ar, bP, as, Q, bQ, G, bR, bS, bT, R int32
	var bU, at, bV, au, bW, bX, bY, av, v, S, bZ, b0, b1, H, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aw, ax, ce, ay, cf, az int32
	var cg, aA, ch, k, aB, w, ci, aC, cj, aD, aE, ck, cl, aF, cm, aG int32
	var x, I, cn, co, cp, aH, cq, cr, T, cs, aI, ct, aJ, l, cu, cv int32
	var aK, cw, aL, cx, aM, aN, cy, n, cz, h, cA, cB, aO, cC, aP, cD int32
	var cE, aQ, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aR, cR int32
	var cS, cT, U, cU, cV, cW, aS, cX, y, z, A, cY, aT, cZ, c0, c1 int32
	var c2, c3, c4, aU, c5, c6, c7, c8, c9, d int32
	f = 0
	aV = m.G0
	c = aV - 16
	m.G0 = c
	aW = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch aW {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8430661)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 154, aU, aU)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
r:
	c6 = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	Fn6419(m, c6, n, U)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8529(m, l)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8531(m, h)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = 1
	goto b
q:
	m.StepsLeft = a - 1
	c1 = Fn11922(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	d = c1
	goto b
p:
	aB = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aB
	if l0 != 0 {
		goto s
	}
	w = aB
t:
	ci = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aC = Fn6568(m, ci)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aC == 1059 {
		goto u
	}
	aD = 0
v:
	if aC == 23 {
		goto w
	}
	aE = aD
x:
	switch aE - 1 {
	case 0, 1:
		goto y
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8660526)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aF = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 107, aF, aF)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = f
	goto b
o:
	bv = m.G0
	e = bv - 16
	m.G0 = e
	bw = *(*int32)(unsafe.Add(b, uint32(l1)))
	if bw != 1 {
		goto z
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	L = Fn11926(m, l0)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(r)+28))
	s = *(*int32)(unsafe.Add(b, uint32(L)+12))
	u = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if u == 0 {
		goto A
	}
	bB = *(*int32)(unsafe.Add(b, uint32(u)))
	N = bB
B:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = N
	if N != 0 {
		goto C
	}
	if s == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if s == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(b, uint32(s)+16))
	an = bE
E:
	if an&67108864 == 0 {
		goto j
	}
	ao = 0
	bF = *(*int32)(unsafe.Add(b, uint32(s)+48))
	m.StepsLeft = a - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, ao, 41, ao, e+12)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG <= 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if P == 0 {
		goto j
	}
	if P == 0 {
		goto F
	}
	bI = *(*int32)(unsafe.Add(b, uint32(P)+16))
	ap = bI & 983047
G:
	if ap != 65538 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	bK = Fn8572(m, bJ)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	F = bK
h:
	if E == 0 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(b, uint32(E)))
	ar = bO
I:
	if E == 0 {
		goto J
	}
	bP = *(*int32)(unsafe.Add(b, uint32(E)+4))
	as = bP
K:
	m.StepsLeft = a - 1
	Q = Fn8554(m, ar, F, as)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	G = 0
	m.StepsLeft = a - 1
	bR = Fn8545(m, u, Q, G, G, G)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8529(m, Q)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bR == 0 {
		k = G
		goto d
	}
L:
	R = *(*int32)(unsafe.Add(b, uint32(r)+4))
	bU = *(*int32)(unsafe.Add(b, uint32(R)))
	if bU == -1 {
		goto M
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, az, 8430783)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 196, aA, aA)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	k = az
d:
	m.G0 = e + 16
	d = k
	goto b
n:
	if l0 != 0 {
		goto N
	}
	t = 0
O:
	aX = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aX != 0 {
		goto P
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	X = Fn6568(m, a1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if X == 1059 {
		goto Q
	}
	Y = 0
R:
	if X == 23 {
		goto S
	}
	Z = Y
T:
	switch Z - 1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8660526)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 107, aa, aa)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = f
f:
	J = *(*int32)(unsafe.Add(b, uint32(B)+24))
	if J != 0 {
		goto W
	}
	if t == 0 {
		goto X
	}
	ba = *(*int32)(unsafe.Add(b, uint32(t)))
	ae = ba
Y:
	bb = *(*int32)(unsafe.Add(b, uint32(B)+20))
	if t == 0 {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(b, uint32(t)+4))
	af = bc
aa:
	m.StepsLeft = a - 1
	C = Fn8406(m, ae, bb, af)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if C == 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	be = Fn7945(m, C)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 < be {
		i = C
		goto k
	}
	ag = 0
	o = C
	p = ag
	q = ag
e:
	m.StepsLeft = a - 1
	Fn8405(m, o)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(B)+24)) = ai
	m.StepsLeft = a - 1
	Fn11740(m, q, 8993003, ai)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = p
	goto b
N:
	t = l0 + 8
	goto O
P:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, V, 8430720)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 124, W, W)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 == 0 {
		d = V
		goto b
	}
a:
	m.StepsLeft = a
	return 0
V:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ac == 0 {
		g = f
		goto f
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(ac)+12))
	g = a7
	goto f
U:
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ab == 0 {
		g = f
		goto f
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(ab)+12))
	g = a6
	goto f
Q:
	Y = 2
	goto R
S:
	Z = 1
	goto T
k:
	ah = 0
	bg = *(*int32)(unsafe.Add(b, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	bi = Fn7948(m, i, ah, c+4, bg, bh)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		goto ac
	}
	K = 0
	bk = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	D = Fn11736(m, bk, 8993003, K)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if D == 0 {
		goto ad
	}
	bm = *(*int32)(unsafe.Add(b, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(b, uint32(g)+20))
	m.StepsLeft = a - 1
	bo = Fn7948(m, i, D, c+4, bm, bn)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		o = i
		p = K
		q = D
		goto e
	}
	bq = *(*int32)(unsafe.Add(b, uint32(B)+12))
	br = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6419(m, bq, D, br)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = i
	p = 1
	q = 0
	goto e
W:
	ad = 0
	m.StepsLeft = a - 1
	a8 = Fn11925(m, l1, ad)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		i = J
		goto k
	}
	o = J
	p = 0
	q = ad
	goto e
X:
	ae = 0
	goto Y
Z:
	af = 0
	goto aa
ab:
	d = 0
	goto b
ac:
	o = i
	p = 0
	q = ah
	goto e
ad:
	o = i
	p = K
	q = 0
	goto e
z:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aj, 8430783)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 181, ak, ak)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = aj
	goto d
A:
	N = 0
	goto B
c:
	k = 0
	goto d
C:
	if u == 0 {
		goto ae
	}
	bC = *(*int32)(unsafe.Add(b, uint32(u)))
	O = bC
af:
	if O == 0 {
		goto ag
	}
	bD = *(*int32)(unsafe.Add(b, uint32(O)+16))
	al = bD & 983047
ah:
	if al == 65538 {
		goto L
	}
	goto c
ae:
	O = 0
	goto af
ag:
	al = 0
	goto ah
j:
	m.StepsLeft = a - 1
	bM = Fn8565(m, s)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 44 {
		F = 8547575
		goto h
	}
	if am < 17 {
		F = 8547667
		goto h
	}
	if uint32(am) < 25 {
		goto ai
	}
	aq = 8547717
aj:
	F = aq
	goto h
D:
	an = 0
	goto E
F:
	ap = 0
	goto G
ai:
	aq = 8547775
	goto aj
H:
	ar = 0
	goto I
J:
	as = 0
	goto K
M:
	*(*int32)(unsafe.Add(b, uint32(R))) = 2
	m.StepsLeft = a - 1
	at = Fn6587(m, 13447844)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(R)+4)) = at
	if at == 0 {
		goto c
	}
	au = 0
	m.StepsLeft = a - 1
	bW = Fn11925(m, l1, au)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		k = au
		goto d
	}
	if j == 0 {
		goto ak
	}
	bY = *(*int32)(unsafe.Add(b, uint32(j)))
	av = bY
al:
	if av <= 0 {
		k = 1
		goto d
	}
	v = 0
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 0
	if base.B2i32(j == S)|base.B2i32(v < S) != 0 {
		H = S
		goto l
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(j)))
	if bZ <= v {
		H = 0
		goto l
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(j)+4))
	b1 = *(*int32)(unsafe.Add(b, uint32(b0+v<<2)))
	H = b1
l:
	b2 = *(*int32)(unsafe.Add(b, uint32(r)+20))
	b3 = *(*int32)(unsafe.Add(b, uint32(H)+8))
	m.StepsLeft = a - 1
	b4 = Fn8271(m, b2, b3)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 <= 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(L)+16))
	b7 = *(*int32)(unsafe.Add(b, uint32(L)+20))
	m.StepsLeft = a - 1
	b8 = Fn11919(m, e+8, e+4, b6, b7, r, 1)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(b, uint32(H)+4))
	cb = *(*int32)(unsafe.Add(b, uint32(e)+8))
	cc = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn6419(m, ca, cb, cc)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aw = 1
	ax = v + aw
	if j == 0 {
		goto an
	}
	ce = *(*int32)(unsafe.Add(b, uint32(j)))
	ay = ce
ao:
	if ax < ay {
		v = ax
		goto am
	}
	k = aw
	goto d
ak:
	av = -1
	goto al
an:
	ay = -1
	goto ao
s:
	w = l0 + 8
	goto t
y:
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aG == 0 {
		d = f
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	if x == 0 {
		d = f
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if cn == 0 {
		goto ap
	}
	cr = *(*int32)(unsafe.Add(b, uint32(I)+20))
	switch cr - 16 {
	case 0:
		T = 8805713
		goto i
	default:
	case 8:
		goto aq
	case 16:
		goto ar
	}
as:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aK, 8430751)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 118, aL, aL)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aM = 0
	y = aM
	z = aM
	A = aK
g:
	m.StepsLeft = a - 1
	Fn8529(m, z)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = a - 1
	Fn11740(m, A, 8993003, aT)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8531(m, y)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = aT
	goto b
u:
	aD = 2
	goto v
w:
	aE = 1
	goto x
ap:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8430751)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aH = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 130, aH, aH)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = f
	goto b
at:
	aN = 0
	cy = *(*int32)(unsafe.Add(b, uint32(x)+20))
	m.StepsLeft = a - 1
	n = Fn11736(m, cy+8, 8993003, aN)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if n == 0 {
		goto au
	}
	m.StepsLeft = a - 1
	h = Fn8530(m)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if h == 0 {
		goto av
	}
	m.StepsLeft = a - 1
	Fn8583(m, h)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aQ = 0
	cF = *(*int32)(unsafe.Add(b, uint32(I)+16))
	m.StepsLeft = a - 1
	cG = Fn8545(m, h, l, aQ, cF, aQ)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(b, uint32(x)+16))
	cJ = *(*int32)(unsafe.Add(b, uint32(x)+20))
	m.StepsLeft = a - 1
	cK = Fn8539(m, h, n, c+12, cI, cJ)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	cN = Fn8543(m, h, n+cM, c+8)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto aw
	}
m:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8430751)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 159, aR, aR)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	y = h
	z = l
	A = n
	goto g
i:
	if w == 0 {
		goto ax
	}
	cs = *(*int32)(unsafe.Add(b, uint32(w)))
	aI = cs
ay:
	if w == 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(b, uint32(w)+4))
	aJ = ct
aA:
	m.StepsLeft = a - 1
	l = Fn8554(m, aI, T, aJ)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if l != 0 {
		goto at
	}
	goto as
ar:
	T = 8805726
	goto i
aq:
	T = 8805749
	goto i
ax:
	aI = 0
	goto ay
az:
	aJ = 0
	goto aA
au:
	y = aN
	z = l
	A = 0
	goto g
av:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aO, 8430751)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 524294, aP, aP)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	y = aO
	z = l
	A = n
	goto g
aw:
	cS = *(*int32)(unsafe.Add(b, uint32(c)+12))
	cT = *(*int32)(unsafe.Add(b, uint32(c)+8))
	U = cS + cT
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	cU = *(*int32)(unsafe.Add(b, uint32(x)+20))
	if U == cU+8 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8430751)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = a - 1
	Fn11734(m, 46, 159, aS, aS)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	y = h
	z = l
	A = n
	goto g
}
func Fn13388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, cE, e, p, ar, bk, cF, cG, cH, bl, cI, cJ, bm, cK, cL, cM int32
	var bn, bo, bp, bq, c, cN, d, as, f, x, t, at, cO, br, au, aS int32
	var av, cP, bs, aw, aT, ax, cQ, aU, ay, aV, az, cR, bt, bu, y, z int32
	var W, cS, aA, aW, cT, bv, bw, bx, by, aX, bz, aY, F, G, aB, bA int32
	var cU, bB, bC, l, q, aC, cV, cW, H, bD, I, cX, cY, aZ, cZ, bE int32
	var J, c0, c1, c2, c3, bF, bG, bH, bI, c4, a0, aD, h, a1, a2, bJ int32
	var bK, aE, X, bL, bM, n, a3, bN, i, a4, bO, bP, Y, c5, bQ, A int32
	var aF, aG, Z, c6, a5, K, bR, bS, bT, bU, L, g, B, bV, aa, aH int32
	var c7, c8, c9, bW, da, bX, N, db, dc, dd, de, a6, df, ab, bY, O int32
	var dg, dh, di, dj, dk, bZ, P, dl, dm, dn, do, b0, Q, dp, dq, dr int32
	var ds, r, a7, ac, b1, b2, R, dt, du, dv, dw, ad, dx, b3, ae, dy int32
	var af, dz, b4, j, b5, b6, ag, dA, dB, u, ah, b7, ai, aj, aI, b8 int32
	var a8, dC, dD, b9, S, dE, dF, dG, dH, a9, dI, dJ, ba, dK, ca, bb int32
	var T, cb, cc, cd, aJ, ce, aK, ak, cf, o, bc, cg, k, bd, ch, ci int32
	var al, dL, cj, C, aL, aM, am, dM, be, U, ck, cl, cm, cn, V, v int32
	var dN, w, an, co, cp, dO, bf, dP, aN, bg, cq, aO, dQ, cr, cs, bh int32
	var D, aP, E, ct, cu, dR, cv, dS, dT, dU, dV, cw, dW, dX, ao, bi int32
	var cx, cy, dY, dZ, aQ, d0, ap, d1, d2, cz, s, aq, d3, d4, cA, cB int32
	var d5, d6, bj, d7, cC, cD int32
	aR = 0
	cE = m.G0
	e = cE - 32
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 3 <= uint32(ar) {
		goto P
	}
	if ar != 2 {
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bl = cH
Q:
	switch bl&255 - 254 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
j:
	if e != 0 {
		goto T
	}
	bo = 9
U:
	if bo == 0 {
		goto V
	}
W:
	cz = 10560920
X:
	s = cz
	aq = 0
r:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + aq
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d4 - aq
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = s
	cA = l2 + 4192
	if s != 0 {
		goto Y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if d5 == 0 {
		goto u
	}
Z:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if d6 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = 11208956
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	d7 = base.B2i32(s == bj)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d7)
	if s == bj {
		goto aa
	}
	cC = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cC
	if s == bj {
		goto ac
	}
	cD = cA
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cD
	m.G0 = e + 32
	m.StepsLeft = b
	return
P:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bk != 239 {
		bl = bk
		goto Q
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cF != 187 {
		goto j
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if cG != 191 {
		goto j
	}
	s = 10560920
	aq = 3
	goto r
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cJ != 254 {
		goto j
	}
	s = 10560896
	aq = 2
	goto r
R:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cI != 255 {
		goto j
	}
	s = 10560872
	aq = 2
	goto r
T:
	m.StepsLeft = b - 1
	bm = Fn2397(m, e, 12, 8)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto d
	}
	if bm != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cL = Fn2397(m, e+16, 12, 8)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto d
	}
	bn = cL
af:
	bo = bn
	goto U
d:
	m.StepsLeft = b
	return
ae:
	bn = bm
	goto af
V:
	bp = 1024
	if uint32(bp) <= uint32(ar) {
		goto ag
	}
	bq = ar
ah:
	c = p + bq
	cN = m.G0
	d = cN - 32
	m.G0 = d
	as = e + 16
	f = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 0
	if uint32(c) <= uint32(f) {
		w = x
		goto c
	}
	t = c - f
	at = 0
	if base.B2i32(f&3 == at)|base.B2i32(t == at) == at {
		goto ai
	}
	y = f
	z = t
	W = base.B2i32(t != at)
m:
	if W == 0 {
		goto v
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(60 == cS)|base.B2i32(uint32(z) < 4) == 0 {
		goto aj
	}
	bz = y
	aY = z
ak:
	if aY == 0 {
		goto v
	}
	F = bz
	G = aY
k:
	aB = F
	bA = G
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if 60 == cU {
		goto am
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		aB = aB + bB
		bA = bC
		goto al
	}
v:
	l = 0
an:
	if l == 0 {
		w = x
		goto c
	}
	q = l + 1
	if q == c {
		w = x
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 63 {
		an = q
		goto n
	}
	if aC != 47 {
		goto ao
	}
	if uint32(c) < uint32(l+5) {
		w = x
		goto c
	}
	aZ = l + 2
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 25 < uint32((cZ&223-65)&255) {
		an = aZ
		goto n
	}
	bb = aZ
w:
	T = bb
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(T) {
		w = x
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cc = cb - 9
	cd = 0
	if base.B2i32(23 < uint32(cc))|base.B2i32(int32(1)<<(uint(cc)%32)&8388635 == cd) == cd {
		goto aq
	}
	if cb != 62 {
		goto ar
	}
	f = T + 1
	goto b
o:
	m.StepsLeft = b - 1
	Fn13375(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto d
	}
	goto W
as:
	if w != 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dO == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bf == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dP - aN
	if bg == 0 {
		ap = aR
		goto p
	}
	cq = aN + bg
	aO = aN
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cr = dQ - 9
	cs = 0
	if base.B2i32(23 < uint32(cr))|base.B2i32(int32(1)<<(uint(cr)%32)&8388635 == cs) == cs {
		goto au
	}
	D = aO
av:
	aP = cq
	E = aN + bg - D
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aP) <= uint32(D) {
		goto x
	}
	ct = 1
	cu = aP - ct
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = dR - 9
	if base.B2i32(23 < uint32(cv))|base.B2i32(ct<<(uint(cv)%32)&8388635 == 0) != 0 {
		goto x
	}
	aP = cu
	E = E - 1
	goto aw
ag:
	bq = bp
	goto ah
n:
	m.StepsLeft = b - 1
	co = Fn18571(m, an, 62, c-an)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		goto ax
	}
	cp = c
ay:
	f = cp
	goto b
c:
	m.G0 = d + 32
	goto as
ai:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cO == 60 {
		goto az
	}
	br = 1
	au = t - br
	aS = 0
	av = f + br
	if base.B2i32(av&3 == aS)|base.B2i32(au == aS) != 0 {
		y = av
		z = au
		W = base.B2i32(au != aS)
		goto m
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cP == 60 {
		F = av
		G = au
		goto k
	}
	bs = 2
	aw = t - bs
	aT = 0
	ax = f + bs
	if base.B2i32(ax&3 == aT)|base.B2i32(aw == aT) != 0 {
		y = ax
		z = aw
		W = base.B2i32(aw != aT)
		goto m
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cQ == 60 {
		F = ax
		G = aw
		goto k
	}
	aU = 3
	ay = t - aU
	aV = 0
	az = f + aU
	if base.B2i32(az&aU == aV)|base.B2i32(ay == aV) != 0 {
		y = az
		z = ay
		W = base.B2i32(ay != aV)
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cR == 60 {
		F = az
		G = ay
		goto k
	}
	bt = 4
	bu = t - bt
	y = f + bt
	z = bu
	W = base.B2i32(bu != 0)
	goto m
az:
	F = f
	G = t
	goto k
aj:
	aA = y
	aW = z
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	bv = cT ^ 1010580540
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		F = aA
		G = aW
		goto k
	}
	bx = 4
	by = aA + bx
	aX = aW - bx
	if 3 < uint32(aX) {
		aA = by
		aW = aX
		goto aA
	}
	bz = by
	aY = aX
	goto ak
am:
	l = aB
	goto an
aB:
	if uint32((aC&223-91)&255) < 230 {
		f = q
		goto b
	}
	if uint32(c) < uint32(l+7) {
		w = x
		goto c
	}
	bE = 4
	J = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != bE {
		goto aD
	}
aE:
	if base.B2i32(uint32(bE) <= uint32(J)) == 0 {
		bb = q
		goto w
	}
	bF = l + 6
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	bH = bG - 9
	if int32(1)<<(uint(bH)%32)&8388635 != 0 {
		goto aF
	}
	bI = 0
aG:
	if base.B2i32(bI == 0)&base.B2i32(bG != 47) != 0 {
		bb = bF
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != 0 {
		goto aH
	}
aI:
	a0 = 0
	aD = a0
	h = bF
	a1 = a0
	a2 = a0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(h) {
		ba = h
		goto y
	}
	bJ = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = d + 28
	aE = d + 24
	X = d + 20
	bL = d + 16
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	n = bJ
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(c) {
		goto aL
	}
	if n != c {
		goto z
	}
	g = n
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		ba = g
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = bV - B
	if uint32(aa) < 7 {
		h = g
		goto a
	}
	aH = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aH) < uint32(c7) {
		goto aN
	}
	m.StepsLeft = b - 1
	a6 = Fn2399(m, e)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto d
	}
	if a6 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(a6))) = B
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ab == 0 {
		h = g
		goto a
	}
	if aa == 10 {
		goto aO
	}
	b0 = 7
	Q = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != b0 {
		goto aQ
	}
aR:
	if uint32(b0) <= uint32(Q) {
		goto aS
	}
	b9 = 7
	S = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != b9 {
		goto aU
	}
aV:
	if base.B2i32(uint32(b9) <= uint32(S)) == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn2399(m, as)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto d
	}
	if a9 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dJ
	h = g
	a1 = 1
	goto a
ao:
	if aC != 33 {
		goto aB
	}
	if uint32(c) < uint32(l+6) {
		w = x
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if cV != 45 {
		an = q
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if cW != 45 {
		an = q
		goto n
	}
	H = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(H) {
		f = H
		goto b
	}
	m.StepsLeft = b - 1
	bD = Fn18571(m, H, 62, c-H)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto aW
	}
	I = c
aX:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(I-3))))
	if cX != 45 {
		H = I
		goto A
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(I-2))))
	if cY != 45 {
		H = I
		goto A
	}
	f = I
	goto b
aW:
	I = bD + 1
	goto aX
aD:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+J))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[182]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[183]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[182]))))
	if c1 == c3 {
		J = J + 1
		goto aC
	}
	goto aE
aF:
	bI = base.B2i32(uint32(bH) <= 23)
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto aI
q:
	w = 2
	goto c
aY:
	switch a1 {
	case 0:
		goto B
	default:
	case 2:
		goto aZ
	}
s:
	if ba != 0 {
		f = ba
		goto b
	}
	goto q
y:
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(bK))) = n
	i = n
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(c) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bP = i
a3:
	m.StepsLeft = b - 1
	Y = Fn13378(m, bP, c)
	a = m.M
	b = m.StepsLeft
	if Y == c {
		L = Y
		goto f
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if c5 != 61 {
		L = Y
		goto f
	}
	bQ = Y
a4:
	m.StepsLeft = b - 1
	A = Fn13378(m, bQ+1, c)
	a = m.M
	b = m.StepsLeft
	if A == c {
		L = A
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aF != 34 {
		goto a5
	}
a6:
	aG = A + 1
	if aG == c {
		L = aG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	Z = aG
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aF == c6 {
		goto a8
	}
	a5 = Z + 1
	if uint32(a5) < uint32(c) {
		Z = a5
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	g = a5
	goto e
z:
	goto a0
C:
	n = n + 1
	goto aK
a9:
	if a3 == 47 {
		goto C
	}
	if a3 != 62 {
		goto z
	}
	g = n + 1
	goto e
aL:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bN = a3 - 9
	if base.B2i32(23 < uint32(bN))|base.B2i32(int32(1)<<(uint(bN)%32)&8388635 == 0) != 0 {
		goto a9
	}
	goto C
D:
	i = i + 1
	goto a1
E:
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	g = i
	goto e
ba:
	if a4 != 47 {
		goto D
	}
	goto E
f:
	g = L
	goto e
a2:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch a4 - 61 {
	case 0:
		goto bb
	case 1:
		goto E
	default:
	}
	bO = a4 - 9
	if base.B2i32(23 < uint32(bO))|base.B2i32(int32(1)<<(uint(bO)%32)&8388635 == 0) != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bP = i + 1
	goto a3
bb:
	if n == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bQ = i
	goto a4
bc:
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	K = A + 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) < uint32(c) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	L = K
	goto f
a5:
	if aF == 62 {
		L = A
		goto f
	}
	if aF != 39 {
		goto bc
	}
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(bL))) = Z
	g = Z + 1
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bS - 1
	g = K
	goto e
F:
	goto bf
bg:
	if bT != 62 {
		K = bS
		goto bd
	}
	goto F
be:
	bR = 1
	bS = K + bR
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bU = bT - 9
	if base.B2i32(23 < uint32(bU))|base.B2i32(bR<<(uint(bU)%32)&8388635 == 0) != 0 {
		goto bg
	}
	goto F
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = c8 + c9*aH
	da = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if aa == da-bX {
		goto bh
	}
bi:
	aH = aH + 1
	goto aM
bh:
	N = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != aa {
		goto bk
	}
bl:
	if uint32(aa) <= uint32(N) {
		bJ = g
		goto aJ
	}
	goto bi
bk:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bX+N))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[182]))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(B+N))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[182]))))
	if dc == de {
		N = N + 1
		goto bj
	}
	goto bl
aO:
	bY = 10
	O = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != bY {
		goto bn
	}
bo:
	if base.B2i32(uint32(bY) <= uint32(O)) == 0 {
		h = g
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dk-ab != 12 {
		h = g
		goto a
	}
	bZ = 12
	P = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != bZ {
		goto bq
	}
br:
	h = g
	a2 = base.B2i32(uint32(bZ) <= uint32(P)) | a2
	goto a
bn:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[184]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[182]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(B+O))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[182]))))
	if dh == dj {
		O = O + 1
		goto bm
	}
	goto bo
bq:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[185]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[182]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ab+P))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[182]))))
	if dm == do {
		P = P + 1
		goto bp
	}
	goto br
aQ:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[186]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[182]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B+Q))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[182]))))
	if dq == ds {
		Q = Q + 1
		goto aP
	}
	goto aR
aS:
	if aD != 0 {
		aD = 1
		h = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = d + 24
	ac = ab
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = ac + 7
	if uint32(r) <= uint32(b1) {
		goto g
	}
	b2 = 7
	R = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != b2 {
		goto bt
	}
bu:
	if base.B2i32(uint32(b2) <= uint32(R)) == 0 {
		ac = ac + 1
		goto G
	}
	ad = b1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ad) {
		goto bw
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	b3 = dx - 9
	if base.B2i32(23 < uint32(b3))|base.B2i32(int32(1)<<(uint(b3)%32)&8388635 == 0) != 0 {
		ae = ad
		goto H
	}
	ad = ad + 1
	goto bv
I:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aI
	b8 = 0
	if aI == b8 {
		aD = b8
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn2399(m, as)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto d
	}
	if a8 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = aI
	dD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = dD
	aD = 1
	h = g
	a1 = 2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(a7))) = ai
	aI = aj
	goto I
g:
	aI = 0
	goto I
bx:
	af = ae + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(af) {
		goto bz
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b4 = dz - 9
	if base.B2i32(23 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&8388635 == 0) != 0 {
		j = af
		goto J
	}
	af = af + 1
	goto by
bt:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[187]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[182]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ac+R))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[182]))))
	if du == dw {
		R = R + 1
		goto bs
	}
	goto bu
bA:
	if uint32(r) <= uint32(ae) {
		goto g
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dy != 61 {
		ac = ae
		goto G
	}
	goto bx
H:
	goto bA
bw:
	ae = r
	goto H
bB:
	if uint32(r) <= uint32(j) {
		goto g
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(b5 != 39)&base.B2i32(b5 != 34) == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	u = j
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(u) {
		ai = u
		aj = j
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	b7 = 2
	if base.B2i32(uint32(ah-9) < uint32(b7))|base.B2i32(uint32(ah-12) < uint32(b7)) != 0 {
		ai = u
		aj = j
		goto l
	}
	switch ah - 32 {
	case 0:
		ai = u
		aj = j
		goto l
	case 1:
		goto bE
	case 2:
		goto g
	default:
	}
	if ah == 39 {
		goto g
	}
	if ah == 59 {
		ai = u
		aj = j
		goto l
	}
bE:
	u = u + 1
	goto bD
J:
	goto bB
bz:
	j = r
	goto J
bC:
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	b6 = j + 1
	ag = b6
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ag) {
		goto g
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dA != dB {
		ag = ag + 1
		goto bF
	}
	ai = ag
	aj = b6
	goto l
aU:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[187]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[182]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(B+S))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[182]))))
	if dF == dH {
		S = S + 1
		goto aT
	}
	goto aV
B:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c4 == dK {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if ca == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ca - 1
bG:
	goto s
aZ:
	if a2&1 != 0 {
		goto s
	}
	goto B
aq:
	aJ = T
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(aJ) {
		f = aJ
		goto b
	}
	ce = d + 12
	aK = d + 8
	ak = d + 4
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf
	o = aJ
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(c) {
		goto bJ
	}
	if o != c {
		goto K
	}
	v = o
h:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dN != 0 {
		aJ = v
		goto bH
	}
	f = v
	goto b
bK:
	*(*int32)(unsafe.Add(a, uint32(ce))) = o
	k = o
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(c) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	ci = k
bN:
	m.StepsLeft = b - 1
	al = Fn13378(m, ci, c)
	a = m.M
	b = m.StepsLeft
	if al == c {
		V = al
		goto i
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dL != 61 {
		V = al
		goto i
	}
	cj = al
bO:
	m.StepsLeft = b - 1
	C = Fn13378(m, cj+1, c)
	a = m.M
	b = m.StepsLeft
	if C == c {
		V = C
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aL != 34 {
		goto bP
	}
bQ:
	aM = C + 1
	if aM == c {
		V = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	am = aM
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aL == dM {
		goto bS
	}
	be = am + 1
	if uint32(be) < uint32(c) {
		am = be
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	v = be
	goto h
K:
	goto bK
L:
	o = o + 1
	goto bI
bT:
	if bc == 47 {
		goto L
	}
	if bc != 62 {
		goto K
	}
	v = o + 1
	goto h
bJ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cg = bc - 9
	if base.B2i32(23 < uint32(cg))|base.B2i32(int32(1)<<(uint(cg)%32)&8388635 == 0) != 0 {
		goto bT
	}
	goto L
M:
	k = k + 1
	goto bL
N:
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	v = k
	goto h
bU:
	if bd != 47 {
		goto M
	}
	goto N
i:
	v = V
	goto h
bM:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bd - 61 {
	case 0:
		goto bV
	case 1:
		goto N
	default:
	}
	ch = bd - 9
	if base.B2i32(23 < uint32(ch))|base.B2i32(int32(1)<<(uint(ch)%32)&8388635 == 0) != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	ci = k + 1
	goto bN
bV:
	if o == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	cj = k
	goto bO
bW:
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	U = C + 1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) < uint32(c) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	V = U
	goto i
bP:
	if aL == 62 {
		V = C
		goto i
	}
	if aL != 39 {
		goto bW
	}
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	v = am + 1
	goto h
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = cl - 1
	v = U
	goto h
O:
	goto bZ
b0:
	if cm != 62 {
		U = cl
		goto bX
	}
	goto O
bY:
	ck = 1
	cl = U + ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cn = cm - 9
	if base.B2i32(23 < uint32(cn))|base.B2i32(ck<<(uint(cn)%32)&8388635 == 0) != 0 {
		goto b0
	}
	goto O
ar:
	T = T + 1
	goto ap
ax:
	cp = co + 1
	goto ay
p:
	if ap == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn13375(m, e)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto d
	}
	cz = ap
	goto X
au:
	bh = aO + 1
	if uint32(bh) < uint32(cq) {
		aO = bh
		goto at
	}
	D = bh
	goto av
b1:
	if aP == D {
		ap = aR
		goto p
	}
	dS = 10561312
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(D+E-1))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[182]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[182]))))
	dW = *(*int32)(unsafe.Add(a, _consts[188]))
	dX = base.I32_rem_u_s(dU*(cw*cw)+E, dW)
	ao = dX<<4 + 10561328
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cx == bi {
		aQ = bi
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if E == cy {
		goto b3
	}
	if uint32(E) < uint32(cy) {
		aQ = bi
		goto t
	}
b4:
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ao = dS + dZ<<4
	goto b2
x:
	goto b1
b5:
	if aQ == 0 {
		ap = aR
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ap = d0
	goto p
t:
	goto b5
b3:
	m.StepsLeft = b - 1
	dY = Fn2614(m, cx, D, E)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto b4
	}
	aQ = ao
	goto t
Y:
	cB = 44
	base.MemoryFill(m, l2+cB, int32(0), cB)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cA
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = s
	goto Z
aa:
	cC = p
	goto ab
ac:
	cD = 0
	goto ad
}
func Fn13562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bb, d, u, v, i, L, bc, al, am, an, k, bd, ao, N, be int32
	var bf, bg, ap, bh, w, aq, ar, bi, as, at, au, bj, O, P, av, bk int32
	var Q, bl, aw, ax, ay, bm, R, az, bn, S, bo, bp, bq, br, l, aA int32
	var bs, x, aB, aC, bt, aD, aE, aF, bu, n, bv, o, bw, T, U, aG int32
	var bx, V, by, aH, aI, aJ, bz, W, aK, bA, X, bB, bC, bD, bE, Y int32
	var bF, y, aL, aM, aN, bG, bH, z, Z, A, B, aO, e, bI, aP, aQ int32
	var aR, g, aS, aT, aa, h, p, f, aU, ab, C, q, aV, bJ, D, aW int32
	var ac, ad, aX, bK, aY, j, ae, E, aZ, a0, F, a1, a2, af, ag, r int32
	var G, a3, a4, ah, a5, bL, bM, a6, ai, bN, bO, bP, bQ, bR, bS, bT int32
	var a7, bU, a8, H, bV, bW, bX, aj, bY, bZ, b0, c int32
	var ak, b1, b2, s, a9, b3, b4, I, J, K, b5, ba float64
	t = 0
	ak = float64(0)
	bb = m.G0
	d = bb - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != v {
		goto s
	}
	N = 0
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	if be != 0 {
		c = N
		goto b
	}
	if l1&268435456 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = N
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
v:
	if l2 == 0 {
		goto w
	}
	ap = 46
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	w = Fn4536(m, bh, 8604495, 7)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		l = ap
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aq == 10 {
		goto x
	}
	as = w
	at = aq
y:
	if at&255 != 6 {
		l = ap
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bj != 1 {
		goto z
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(au)+16)))
	l = br
d:
	aA = 8903124
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	x = Fn4536(m, bs, 8713487, 8)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		n = aA
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aB == 10 {
		goto A
	}
	aD = x
	aE = aB
B:
	if aE != 6 {
		n = aA
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if bu == 0 {
		goto C
	}
	n = aF + 16
e:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	o = Fn4536(m, bv, 8683860, 9)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		s = ak
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bw != 5 {
		goto D
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(o)))
	s = b1
f:
	Y = base.B2i32(o == 0)
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	y = Fn4536(m, bF, 8683850, 9)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto E
	}
	aL = l
	aM = n
	aN = Y
	a9 = s
F:
	z = aL
	Z = aM
	A = aN
	B = 1
	I = a9
	J = ak
g:
	aO = k + v
	m.StepsLeft = b - 1
	e = Fn5014(m, v-i+k+1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aO == i {
		goto G
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch aP - 43 {
	case 0, 2:
		goto H
	default:
	}
G:
	aQ = an
	aR = e
I:
	g = aO + u + 16
	aS = aR
	aT = aQ
	aa = 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aS
	p = 0
	f = aT
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((aU-48)&255) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aU)
	ab = 1
	h = h + ab
	p = p + ab
	f = f + ab
	goto K
s:
	L = i + u
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	al = bc - 9
	if int32(1)<<(uint(al)%32)&8388631 != 0 {
		goto L
	}
	am = 0
M:
	if am != 0 {
		goto N
	}
	an = L + 16
	k = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v+u+k+15))))
	ao = bd - 9
	if base.B2i32(23 < uint32(ao))|base.B2i32(int32(1)<<(uint(ao)%32)&8388631 == 0) != 0 {
		goto v
	}
	k = k - 1
	goto O
L:
	am = base.B2i32(uint32(al) <= 23)
	goto M
N:
	i = i + 1
	goto r
t:
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		c = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = N
	goto b
E:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bG == 5 {
		goto P
	}
	m.StepsLeft = b - 1
	b4 = Fn4706(m, y)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	z = l
	Z = n
	A = Y
	B = t
	I = s
	J = b4
	goto g
w:
	aL = 46
	aM = 8903124
	aN = 1
	a9 = ak
	goto F
x:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bi
	goto y
z:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	if P == O {
		R = O
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bk == 1 {
		ay = av
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn3224(m, P)
	a = m.M
	b = m.StepsLeft
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bl - 1 {
	case 0:
		ay = Q
		goto j
	case 1:
		goto Q
	default:
		R = O
	}
i:
	az = R
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	m.StepsLeft = b - 1
	Fn4509(m, 8621010, d+16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	S = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	if bo != 0 {
		c = S
		goto b
	}
	if l1&268435456 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = S
	goto b
j:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	R = bm + 16
	goto i
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aw != 0 {
		goto U
	}
	ax = 8578421
V:
	az = ax
	goto R
U:
	ax = aw + 16
	goto V
S:
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = S
	goto b
D:
	m.StepsLeft = b - 1
	b2 = Fn4706(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = b2
	goto f
C:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	if U == T {
		W = T
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bx == 1 {
		aJ = aG
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3224(m, U)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch by - 1 {
	case 0:
		aJ = V
		goto l
	case 1:
		goto W
	default:
		W = T
	}
k:
	aK = W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	m.StepsLeft = b - 1
	Fn4509(m, 8390853, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	X = 0
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	if bB != 0 {
		c = X
		goto b
	}
	if l1&268435456 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = X
	goto b
A:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = bt
	goto B
l:
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	W = bz + 16
	goto k
W:
	aH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aH != 0 {
		goto aa
	}
	aI = 8578421
ab:
	aK = aI
	goto X
aa:
	aI = aH + 16
	goto ab
Y:
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = X
	goto b
P:
	b3 = *(*float64)(unsafe.Add(a, uint32(y)))
	z = l
	Z = n
	A = Y
	B = t
	I = s
	J = b3
	goto g
H:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aP)
	aQ = L + 17
	aR = e + 1
	goto I
c:
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aj = 0
	bY = *(*int32)(unsafe.Add(a, _consts[7]))
	if bY != 0 {
		c = aj
		goto b
	}
	if l1&268435456 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = aj
	goto b
ae:
	if (ae|32)&255 == 101 {
		goto af
	}
	ah = j
	a5 = E
ag:
	if g != a5 {
		goto c
	}
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bL)
	bM = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bM {
		goto c
	}
	a6 = ah - e
	ai = 0
	m.StepsLeft = b - 1
	bN = Fn4688(m, e, a6, d+44, d+32, ai, ai, ai)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	switch bN - 4 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		goto c
	}
aj:
	if g == f {
		goto ak
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if z == C {
		q = f
		goto m
	}
	if C&255|32 != 101 {
		goto al
	}
	q = f
m:
	if (aa|base.B2i32(p == 3))&1 == 0 {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if aV != z {
		goto am
	}
	bJ = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bJ)
	D = 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = h + D
	ac = D + q
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(9 < uint32((ad-48)&255))|base.B2i32(uint32(g) <= uint32(ac)) != 0 {
		j = aW
		ae = ad
		E = ac
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ad)
	D = D + 1
	goto an
h:
	goto aj
n:
	goto ae
al:
	if l1&8192 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aX = Fn18577(m, Z, C)
	a = m.M
	b = m.StepsLeft
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bK == C&255 {
		goto ao
	}
	aY = 0
ap:
	if aY == 0 {
		goto c
	}
	if aa&1 != 0 {
		goto aq
	}
	if p != 3 {
		goto c
	}
ar:
	aS = h
	aT = f + 1
	aa = 0
	goto J
ak:
	q = g
	goto m
am:
	j = h
	ae = aV
	E = q
	goto n
ao:
	aY = aX
	goto ap
aq:
	if 4294967293 <= uint32(p-4) {
		goto ar
	}
	goto c
af:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	aZ = 1
	a0 = j + aZ
	F = E + aZ
	if uint32(g) <= uint32(F) {
		af = F
		ag = a0
		goto o
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch a1 - 43 {
	case 0, 2:
		goto as
	default:
		af = F
		ag = a0
	}
o:
	r = af
	G = ag
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(r) {
		goto p
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((a3-48)&255) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a3)
	a4 = 1
	r = r + a4
	G = G + a4
	goto at
as:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(a1)
	a2 = 2
	af = E + a2
	ag = j + a2
	goto o
au:
	ah = G
	a5 = r
	goto ag
p:
	goto au
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = ba
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = 0
	goto b
ai:
	K = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.B2i32(a6 < 2)|base.F64_ne(K, float64(0)) == 0 {
		goto av
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto c
	}
aw:
	H = 0
	if base.B2i32(B|base.B2i32(base.F64_lt(J, K) == H) == H)|base.B2i32(A|base.B2i32(base.F64_gt(I, K) == H) == H) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	ba = b5
	goto q
ah:
	if A == 0 {
		goto ax
	}
ay:
	if B == 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ba = base.F64_convert_i32_s(bS)
	goto q
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.F64_gt(I, base.F64_convert_i32_s(bP)) != 0 {
		goto c
	}
	goto ay
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.F64_lt(J, base.F64_convert_i32_s(bQ)) != 0 {
		goto c
	}
	goto aA
av:
	m.StepsLeft = b - 1
	bT = Fn18580(m, e, 8853903)
	a = m.M
	b = m.StepsLeft
	a7 = bT + e
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if bU != 0 {
		goto aB
	}
	a8 = 0
aC:
	if a8 != 0 {
		goto c
	}
	goto aw
aB:
	a8 = a7
	goto aC
ac:
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = aj
	goto b
}
func Fn13574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, A, d, B, C, D, k, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, l, ax, n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, p, e, bC, q, r, bD, s int32
	var bE, c, bF, i, t, bG, bH, bI, f, bJ, j, u, bK, v, bL, bM int32
	var bN, w, bO, bP, bQ, bR, h, bS, bT, bU, x, y, bV, bW, bX, bY int32
	var z, bZ, b0 int32
	var b1, b2, b3, b4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C, E, G, I, K, N, P, R, T, V, X, Z, ab, ad, af, ah
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, an, ap, ar, at, av, az, aB, aD, aF, aH, aJ, aL, aN, aP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9, bb, bd, bf, bh, bj, bl
	_, _, _, _, _, _ = bn, bp, br, bt, bv, bx
	g = 0
	A = m.G0
	d = A - 336
	m.G0 = d
	*(*int32)(unsafe.Add(b, _consts[189])) = 516
	*(*int32)(unsafe.Add(b, _consts[190])) = g
	*(*int32)(unsafe.Add(b, _consts[191])) = g
	*(*int32)(unsafe.Add(b, _consts[192])) = g
	*(*int32)(unsafe.Add(b, _consts[193])) = g
	*(*int32)(unsafe.Add(b, _consts[194])) = g
	m.StepsLeft = a - 1
	Fn316(m, 11233296, l1, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn401(m, 8784321, 10, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 1
	m.StepsLeft = a - 1
	E = Fn401(m, 8787356, 9, k, k, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn401(m, 8823813, 12, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn401(m, 8783724, 9, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn401(m, 8802017, 12, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn401(m, 8821907, 16, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn401(m, 8803725, 21, 33554432, 1, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn401(m, 8781673, 20, 16777216, 1, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn401(m, 8781694, 18, 67108864, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn401(m, 8821258, 22, 134217728, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn401(m, 8821234, 23, 268435456, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn401(m, 8785246, 19, 257, 1, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn401(m, 8808900, 23, 258, 1, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn401(m, 8810814, 20, 258, 1, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn401(m, 8787922, 21, 259, 1, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn401(m, 8804284, 22, 272, 1, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn401(m, 8808038, 22, 277, 1, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn401(m, 8810449, 19, 273, 1, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn401(m, 8811951, 21, 274, 1, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn401(m, 8804682, 18, 275, 1, l1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ar = Fn401(m, 8830099, 19, 276, 1, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	at = Fn401(m, 8786600, 14, 516, 1, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	av = Fn401(m, 8783348, 17, 516, 1, l1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn401(m, 8817120, 22, 513, 5, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn401(m, 8827736, 24, 513, 5, l1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn401(m, 8828109, 23, 514, 1, l1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aB = Fn401(m, 8796629, 29, 515, 1, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn401(m, 8796594, 34, 522, 1, l1)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aF = Fn401(m, 8811929, 21, 517, 1, l1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aH = Fn401(m, 8810429, 19, 518, 1, l1)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn401(m, 8785209, 26, 519, 1, l1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn401(m, 8787893, 28, 520, 1, l1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn401(m, 8798312, 27, 523, 1, l1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn401(m, 8813407, 15, 1024, 1, l1)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = a - 1
	aR = Fn401(m, 8812419, 23, o, o, l1)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn401(m, 8782152, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn401(m, 8782805, 21, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aX = Fn401(m, 8815343, 22, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn401(m, 8813283, 26, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a1 = Fn401(m, 8782827, 22, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a3 = Fn401(m, 8815366, 23, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a5 = Fn401(m, 8804577, 22, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a7 = Fn401(m, 8797896, 28, 128, 1, l1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a9 = Fn401(m, 8811125, 29, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn401(m, 8807241, 26, 4096, 1, l1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bd = Fn401(m, 8826051, 26, 8192, 1, l1)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bf = Fn401(m, 8829231, 28, 16384, 1, l1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bh = Fn401(m, 8827623, 25, 262144, 1, l1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bj = Fn401(m, 8827541, 26, 524288, 1, l1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bl = Fn401(m, 8869159, 16, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bn = Fn401(m, 8860172, 16, 2097152, 1, l1)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bp = Fn401(m, 8823980, 24, 4194304, 1, l1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn401(m, 8823954, 25, 8388608, 1, l1)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bt = Fn401(m, 8824005, 24, 536870912, 1, l1)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bv = Fn401(m, 8823078, 20, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bx = Fn401(m, 8824585, 25, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(b, _consts[156]))
	bA = *(*int32)(unsafe.Add(b, uint32(bz)+336))
	bB = *(*int32)(unsafe.Add(b, uint32(l)+12))
	p = 0
	m.StepsLeft = a - 1
	e = Fn250(m, l+24, bA, 2, base.B2i32(bB&-256 != 2147483392), p, p)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[156]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+360))
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = r
	bD = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if bD&64 != 0 {
		goto c
	}
	s = 262
d:
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = s
	bE = *(*int32)(unsafe.Add(b, uint32(q)+340))
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = bE
	m.StepsLeft = a - 1
	c = Fn4964(m, 48)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 128849018880
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+46)) = uint8(i)
	b1 = *(*int64)(unsafe.Add(b, _consts[195]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = b1
	b2 = *(*int64)(unsafe.Add(b, _consts[196]))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = b2
	b3 = *(*int64)(unsafe.Add(b, _consts[197]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = b3
	b4 = *(*int64)(unsafe.Add(b, _consts[198]))
	*(*int64)(unsafe.Add(b, uint32(c)+38)) = b4
	*(*int32)(unsafe.Add(b, uint32(e)+64)) = c
	*(*int32)(unsafe.Add(b, uint32(e)+72)) = 262
	t = *(*int32)(unsafe.Add(b, _consts[156]))
	bG = *(*int32)(unsafe.Add(b, uint32(t)+112))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = bG
	bH = *(*int32)(unsafe.Add(b, uint32(t)+336))
	bI = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	f = Fn250(m, n+24, bH, 2, base.B2i32(bI&-256 != 2147483392), i, i)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[156]))
	u = *(*int32)(unsafe.Add(b, uint32(j)+360))
	*(*int32)(unsafe.Add(b, uint32(f)+40)) = u
	bK = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if bK&64 != 0 {
		goto e
	}
	v = 262
f:
	*(*int32)(unsafe.Add(b, uint32(f)+48)) = v
	bL = *(*int32)(unsafe.Add(b, uint32(j)+340))
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = bL
	*(*int32)(unsafe.Add(b, uint32(f)+64)) = c
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if bM&64 != 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = bN + 1
	w = 262
h:
	*(*int32)(unsafe.Add(b, uint32(f)+72)) = w
	bO = *(*int32)(unsafe.Add(b, uint32(j)+112))
	*(*int32)(unsafe.Add(b, uint32(f)+56)) = bO
	bP = int32(*(*uint8)(unsafe.Add(b, _consts[199])))
	if bP == 1 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, _consts[200])) = 8736
	*(*int32)(unsafe.Add(b, _consts[201])) = 8735
j:
	bR = *(*int32)(unsafe.Add(b, _consts[202]))
	h = d + 4
	base.MemoryFill(m, h, int32(0), int32(332))
	bS = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, 8558843, 22, 1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(b, uint32(d)+324)) = x
	*(*int32)(unsafe.Add(b, uint32(d)+244)) = 10620308
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bT
	m.StepsLeft = a - 1
	y = Fn763(m, h, bR, x)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[203])) = y
	base.MemoryFill(m, h, int32(0), int32(332))
	bW = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 8559647, 28, 1)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(b, uint32(d)+324)) = z
	*(*int32)(unsafe.Add(b, uint32(d)+244)) = 10620308
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bX
	m.StepsLeft = a - 1
	bZ = Fn763(m, h, y, z)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 == 0 {
		*(*int32)(unsafe.Add(b, _consts[204])) = bZ
		m.G0 = d + 336
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	s = 6
	goto d
e:
	v = 6
	goto f
g:
	w = 6
	goto h
i:
	bQ = *(*int32)(unsafe.Add(b, _consts[14]))
	if bQ != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn13823(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, be, c, D, d, q, bf, ah, ai, bg, E, bh, bi, bj, aj, bk int32
	var bl, F, ak, al, bm, G, am, bn, bo, bp, bq, br, bs, bt, an, bu int32
	var bv, bw, bx, by, bz, bA, bB, ao, bC, bD, e, i, ap, bE, bF, H int32
	var bG, I, bH, aq, ar, bI, as, bJ, J, at, bK, r, bL, bM, s, bN int32
	var f, bO, bP, au, t, bQ, K, av, aw, ax, L, N, O, ay, az, aA int32
	var u, aB, aC, aD, P, aE, Q, v, j, R, aF, aG, bR, bS, aH, n int32
	var aI, bT, bU, aJ, o, aK, aL, S, T, U, aM, bV, bW, aN, V, aO int32
	var bX, bY, bZ, b0, aP, b1, b2, b3, aQ, b4, b5, aR, b6, b7, W, b8 int32
	var b9, X, k, Y, w, Z, aS, x, y, aT, aU, p, z, aV, aW, aa int32
	var ab, ac, aX, A, aY, aZ, ad, a0, a1, ca, cb, cc, a2, a3, a4, cd int32
	var ae, B, a5, a6, a7, l, a8, a9, af, ba, ag, bb, bc, ce, cf, cg int32
	var bd, g, ch, ci, cj int32
	var C int64
	h = 0
	be = m.G0
	c = be - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if bf != 0 {
		goto i
	}
	ah = 1735811442
j:
	ai = c + 24
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	E = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ah, d, ai)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	if E&255 == 142 {
		goto k
	}
	if E != 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if bl != 0 {
		goto f
	}
	F = 20
	ak = h
	al = 1
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bm) < uint32(F) {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	am = Fn13697(m, d, 11257488, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	br = Fn13676(m, d, c+28)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
o:
	an = c + 28
	m.StepsLeft = b - 1
	bu = Fn13676(m, d, an)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bu)
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bw != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bx = Fn13680(m, d, an)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA != 65536 {
		goto p
	}
	if D == 0 {
		goto q
	}
	e = D
	i = h
r:
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(ak)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ap != bE {
		goto s
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(int32(uint32(H)>>1)) < uint32(bF*ap) {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bH&I != 0 {
		goto u
	}
	aq = I
v:
	ar = (bG + I) << (uint(aq) % 32)
	if uint32(H-F) < uint32(ar) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = H
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	as = Fn13685(m, d, ar)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	if as != 0 {
		g = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	at = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	r = Fn13660(m, q, 4, at, bK+1, at, c+28)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = r
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bM != 0 {
		goto e
	}
	s = bI + G
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = bN + G
	bO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	au = bO - bP
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bQ&1 != 0 {
		goto x
	}
	if uint32(au) < uint32(t<<1) {
		goto y
	}
	P = t + 1
	if 2 <= uint32(P) {
		goto z
	}
	T = J
	U = h
	aM = h
A:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aN = bV<<1 | bW<<9 + s
	if uint32(aN) < uint32(U) {
		goto B
	}
	V = aN
C:
	if uint32(f) < uint32(V) {
		goto D
	}
	aO = V
E:
	*(*int32)(unsafe.Add(a, uint32(r+aM<<2))) = aO
g:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bX
	m.StepsLeft = b - 1
	Fn13687(m, d)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if bZ != 0 {
		goto F
	}
G:
	if D != 0 {
		goto b
	}
	ae = 1
	B = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if B == 0 {
		g = ae
		goto c
	}
	a5 = B & 7
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	a7 = 0
	if 8 <= uint32(B) {
		goto H
	}
	ba = a7
I:
	ag = a6 + ba<<2
	bb = a5
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = -131072
	bc = bb - 1
	if bc != 0 {
		ag = ag + 4
		bb = bc
		goto J
	}
	g = ae
c:
	if g == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ch == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13777(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
b:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return cj
i:
	ah = 1196835154
	goto j
a:
	m.StepsLeft = b
	return 0
f:
	F = 21
	ak = 1
	al = 0
	goto l
k:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	aj = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1196835154, d, ai)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	if aj != 0 {
		goto b
	}
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	goto b
n:
	m.StepsLeft = b - 1
	bo = Fn13695(m, d, c+28)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bq == 0 {
		goto o
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	goto b
q:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	ao = Fn13825(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	if ao != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	e = bD
	i = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	g = i
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	g = i
	goto c
u:
	aq = 2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	g = i
	goto c
d:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+80))
	m.StepsLeft = b - 1
	Fn13604(m, q, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bd
	g = i
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	goto d
e:
	m.StepsLeft = b - 1
	Fn13687(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto d
x:
	if !(uint32(t<<2) <= uint32(au)) {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
		goto d
	}
	K = 1
	av = t + K
	if uint32(av) <= uint32(K) {
		goto K
	}
	aw = av
L:
	ax = aw
	L = J
	N = r
	O = h
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	az = 16711935
	aA = base.I32_rotr(ay&az, int32(8)) | base.I32_rotr(ay, int32(24))&az + s
	if uint32(aA) < uint32(O) {
		goto N
	}
	u = aA
O:
	if uint32(f) < uint32(u) {
		goto P
	}
	aB = u
Q:
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	aC = 4
	aD = ax - 1
	if aD != 0 {
		ax = aD
		L = L + aC
		N = N + aC
		O = u
		goto M
	}
	goto g
K:
	aw = K
	goto L
N:
	u = O
	goto O
P:
	aB = f
	goto Q
z:
	aE = 1
	if uint32(P) <= uint32(aE) {
		goto R
	}
	Q = P
S:
	v = r
	j = J
	R = h
	aF = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j+aG))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aH = bR<<(uint(aG)%32) | bS<<9 + s
	if uint32(aH) < uint32(R) {
		goto U
	}
	n = aH
V:
	if uint32(f) < uint32(n) {
		goto W
	}
	aI = n
X:
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	aJ = bT<<1 | bU<<9 + s
	if uint32(aJ) < uint32(n) {
		goto Y
	}
	o = aJ
Z:
	if uint32(f) < uint32(o) {
		goto aa
	}
	aK = o
ab:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = aK
	aL = j + 4
	S = aF + 2
	if Q&-2 != S {
		v = v + 8
		j = aL
		R = o
		aF = S
		goto T
	}
	if Q&1 == 0 {
		goto g
	}
	T = aL
	U = o
	aM = S
	goto A
R:
	Q = aE
	goto S
U:
	n = R
	goto V
W:
	aI = f
	goto X
Y:
	o = n
	goto Z
aa:
	aK = f
	goto ab
B:
	V = U
	goto C
D:
	aO = f
	goto E
F:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aP = Fn13677(m, d, b0+G)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	if aP != 0 {
		goto d
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	aQ = Fn13685(m, d, b2*b3<<1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	if aQ != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aR = 0
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	W = Fn13660(m, q, 4, aR, b6*b7, aR, c+28)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = W
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b9 != 0 {
		goto e
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if X != 0 {
		goto ac
	}
ad:
	a1 = 0
	m.StepsLeft = b - 1
	ca = Fn13607(m, q, 4, a1, X, a1, c+28)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ca
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cc != 0 {
		goto e
	}
	a2 = 4096
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if uint32(a2) <= uint32(a3) {
		goto ae
	}
	a4 = a3
af:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = a4
	m.StepsLeft = b - 1
	Fn13687(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto G
ac:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = W
	w = b5
	Z = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		ad = w
		goto h
	}
	aS = 0
	if k != 1 {
		goto ah
	}
	ac = w
	aX = aS
ai:
	A = 2
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	aZ = 8
	*(*int32)(unsafe.Add(a, uint32(W+Z*k<<(uint(A)%32)+aX<<(uint(A)%32)))) = base.I32_extend16_s(aY<<(uint(aZ)%32)|int32(uint32(aY)>>(uint(aZ)%32))) << (uint(A) % 32)
	ad = ac + A
h:
	a0 = Z + 1
	if a0 != X {
		Y = Y + k<<2
		w = ad
		Z = a0
		goto ag
	}
	goto ad
ah:
	x = w
	y = Y
	aT = aS
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	p = 8
	z = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = base.I32_extend16_s(aU<<(uint(p)%32)|int32(uint32(aU)>>(uint(p)%32))) << (uint(z) % 32)
	aV = 4
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(x+z))))
	*(*int32)(unsafe.Add(a, uint32(y+aV))) = base.I32_extend16_s(aW<<(uint(p)%32)|int32(uint32(aW)>>(uint(p)%32))) << (uint(z) % 32)
	aa = x + aV
	ab = aT + z
	if k&65534 != ab {
		x = aa
		y = y + p
		aT = ab
		goto aj
	}
	if k&1 == 0 {
		ad = aa
		goto h
	}
	ac = aa
	aX = ab
	goto ai
ae:
	a4 = a2
	goto af
H:
	l = a6
	a8 = a7
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = -562945658585088
	*(*int64)(unsafe.Add(a, uint32(l))) = C
	*(*int64)(unsafe.Add(a, uint32(l+24))) = C
	*(*int64)(unsafe.Add(a, uint32(l+16))) = C
	a9 = 8
	*(*int64)(unsafe.Add(a, uint32(l+a9))) = C
	af = a8 + a9
	if B&-8 != af {
		l = l + 32
		a8 = af
		goto ak
	}
	if a5 == 0 {
		g = ae
		goto c
	}
	ba = af
	goto I
}
func Fn13932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var D, c, ad, d, E, t, aB, u, p, aC, aD, aE, aF, aG, aH, aI int32
	var ae, F, G, H, af, aJ, aK, ag, e, ah, f, I, v, aL, w, q int32
	var aM, aN, aO, aP, aQ, aR, aS, ai, J, K, L, aj, aT, aU, ak, g int32
	var al, h, N, x, aV, y, r, aW, aX, aY, aZ, a0, a1, a2, am, O int32
	var P, Q, an, a3, a4, ao, i, ap, j, R, z, a5, A, s, a6, a7 int32
	var a8, a9, ba, bb, bc, aq, S, T, U, ar, bd, be, as, bf, bg, bh int32
	var k, at, l, V, B, bi, bj, bk, bl, au, W, X, Y, av, bm, aw int32
	var n, ax, o, Z, C, bn, bo, bp, bq, ay, aa, ab, ac, az, br, aA int32
	var bs, bt, bu int32
	var bv int64
	D = 0
	base.MemoryFill(m, l1, D, int32(196))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(c)
	if c == D {
		goto a
	}
	ad = c & 3
	if 4 <= uint32(c) {
		goto g
	}
	F = D
h:
	G = F<<2 + l0 + 188
	H = F<<1 + l1 + 12
	af = ad
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	aK = int32(uint32(aJ+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aK)
	ag = af - 1
	if ag != 0 {
		G = G + 4
		H = H + 2
		af = ag
		goto i
	}
a:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+185)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(e)
	if e == 0 {
		goto b
	}
	ah = e & 3
	if 4 <= uint32(e) {
		goto j
	}
	J = 0
k:
	K = J<<2 + l0 + 244
	L = J<<1 + l1 + 40
	aj = ah
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	aU = int32(uint32(aT+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aU)
	ak = aj - 1
	if ak != 0 {
		K = K + 4
		L = L + 2
		aj = ak
		goto l
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+186)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(g)
	if g == 0 {
		goto c
	}
	al = g & 3
	if 4 <= uint32(g) {
		goto m
	}
	O = 0
n:
	P = O<<2 + l0 + 284
	Q = O<<1 + l1 + 60
	an = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	a4 = int32(uint32(a3+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(a4)
	ao = an - 1
	if ao != 0 {
		P = P + 4
		Q = Q + 2
		an = ao
		goto o
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+187)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(i)
	if i == 0 {
		goto d
	}
	ap = i & 3
	if 4 <= uint32(i) {
		goto p
	}
	S = 0
q:
	T = S<<2 + l0 + 340
	U = S<<1 + l1 + 88
	ar = ap
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	be = int32(uint32(bd+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(be)
	as = ar - 1
	if as != 0 {
		T = T + 4
		U = U + 2
		ar = as
		goto r
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = bf
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+384))
	*(*int64)(unsafe.Add(a, uint32(l1)+112)) = bv
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*uint16)(unsafe.Add(a, uint32(l1)+120)) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*uint16)(unsafe.Add(a, uint32(l1)+122)) = uint16(bh)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+400)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+124)) = uint8(k)
	if k == 0 {
		goto e
	}
	at = k & 3
	if 4 <= uint32(k) {
		goto s
	}
	W = 0
t:
	X = W<<2 + l0 + 404
	Y = W<<1 + l1 + 128
	av = at
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(bm)
	aw = av - 1
	if aw != 0 {
		X = X + 4
		Y = Y + 2
		av = aw
		goto u
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+401)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+125)) = uint8(n)
	if n == 0 {
		goto f
	}
	ax = n & 3
	if 4 <= uint32(n) {
		goto v
	}
	aa = 0
w:
	ab = aa<<2 + l0 + 456
	ac = aa<<1 + l1 + 154
	az = ax
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(br)
	aA = az - 1
	if aA != 0 {
		ab = ab + 4
		ac = ac + 2
		az = aA
		goto x
	}
f:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+508)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+126)) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bu
	m.StepsLeft = b
	return
g:
	d = l1 + 18
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = l0 + E
	aB = *(*int32)(unsafe.Add(a, uint32(t+188)))
	u = 32768
	p = 16
	aC = int32(uint32(aB+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d-6))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(t+192)))
	aE = int32(uint32(aD+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d-4))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(t+196)))
	aG = int32(uint32(aF+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d-2))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(t+200)))
	aI = int32(uint32(aH+u) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aI)
	ae = E + p
	if c<<2&1008 != ae {
		d = d + 8
		E = ae
		goto y
	}
	if ad == 0 {
		goto a
	}
	F = c & 252
	goto h
j:
	f = l1 + 46
	I = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l0 + I
	aL = *(*int32)(unsafe.Add(a, uint32(v+244)))
	w = 32768
	q = 16
	aM = int32(uint32(aL+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f-6))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(v+248)))
	aO = int32(uint32(aN+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f-4))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(v+252)))
	aQ = int32(uint32(aP+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f-2))) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(v+256)))
	aS = int32(uint32(aR+w) >> (uint(q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aS)
	ai = I + q
	if e<<2&1008 != ai {
		f = f + 8
		I = ai
		goto z
	}
	if ah == 0 {
		goto b
	}
	J = e & 252
	goto k
m:
	h = l1 + 66
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l0 + N
	aV = *(*int32)(unsafe.Add(a, uint32(x+284)))
	y = 32768
	r = 16
	aW = int32(uint32(aV+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h-6))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(x+288)))
	aY = int32(uint32(aX+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h-4))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(x+292)))
	a0 = int32(uint32(aZ+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h-2))) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(x+296)))
	a2 = int32(uint32(a1+y) >> (uint(r) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a2)
	am = N + r
	if g<<2&1008 != am {
		h = h + 8
		N = am
		goto A
	}
	if al == 0 {
		goto c
	}
	O = g & 252
	goto n
p:
	j = l1 + 94
	R = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = l0 + R
	a5 = *(*int32)(unsafe.Add(a, uint32(z+340)))
	A = 32768
	s = 16
	a6 = int32(uint32(a5+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j-6))) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(z+344)))
	a8 = int32(uint32(a7+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j-4))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(z+348)))
	ba = int32(uint32(a9+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j-2))) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(z+352)))
	bc = int32(uint32(bb+A) >> (uint(s) % 32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bc)
	aq = R + s
	if i<<2&1008 != aq {
		j = j + 8
		R = aq
		goto B
	}
	if ap == 0 {
		goto d
	}
	S = i & 252
	goto q
s:
	l = l1 + 134
	V = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = l0 + V
	bi = *(*int32)(unsafe.Add(a, uint32(B+404)))
	*(*uint16)(unsafe.Add(a, uint32(l-6))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(B+408)))
	*(*uint16)(unsafe.Add(a, uint32(l-4))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(B+412)))
	*(*uint16)(unsafe.Add(a, uint32(l-2))) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(B+416)))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bl)
	au = V + 16
	if k<<2&1008 != au {
		l = l + 8
		V = au
		goto C
	}
	if at == 0 {
		goto e
	}
	W = k & 252
	goto t
v:
	o = l1 + 160
	Z = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = l0 + Z
	bn = *(*int32)(unsafe.Add(a, uint32(C+456)))
	*(*uint16)(unsafe.Add(a, uint32(o-6))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(C+460)))
	*(*uint16)(unsafe.Add(a, uint32(o-4))) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(C+464)))
	*(*uint16)(unsafe.Add(a, uint32(o-2))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(C+468)))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bq)
	ay = Z + 16
	if n<<2&1008 != ay {
		o = o + 8
		Z = ay
		goto D
	}
	if ax == 0 {
		goto f
	}
	aa = n & 252
	goto w
}
func Fn14186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var B, aO, C, c, ae, d, D, af, t, aP, e, ag, aQ, aR, aS, ah int32
	var E, F, G, ai, aT, aj, f, ak, g, H, u, aU, q, al, aV, aW int32
	var aX, am, I, J, K, an, aY, ao, h, ap, i, L, v, aZ, r, aq int32
	var a0, a1, a2, ar, N, O, P, as, a3, at, j, au, k, Q, w, a4 int32
	var s, av, a5, a6, a7, aw, R, S, T, ax, a8, ay, a9, ba, bb, l int32
	var az, n, U, x, bc, aA, bd, be, bf, aB, V, W, X, aC, bg, aD int32
	var o, aE, p, Y, y, bh, aF, bi, bj, bk, aG, Z, aa, ab, aH, bl int32
	var aI, bm, bn, aJ, z, ac, aK, aL, ad, A, aM, aN int32
	var bo, bp int64
	B = 0
	aO = m.G0
	C = aO - 16
	base.MemoryFill(m, l2, B, int32(648))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+184)) = uint8(c)
	if c == B {
		goto a
	}
	ae = c & 3
	if 4 <= uint32(c) {
		goto h
	}
	E = B
i:
	F = E<<1 + l1 + 12
	G = E<<2 + l2 + 188
	ai = ae
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*int32)(unsafe.Add(a, uint32(G))) = aT << 16
	aj = ai - 1
	if aj != 0 {
		F = F + 2
		G = G + 4
		ai = aj
		goto j
	}
a:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+185)) = uint8(f)
	if f == 0 {
		goto b
	}
	ak = f & 3
	if 4 <= uint32(f) {
		goto k
	}
	I = 0
l:
	J = I<<1 + l1 + 40
	K = I<<2 + l2 + 244
	an = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	*(*int32)(unsafe.Add(a, uint32(K))) = aY << 16
	ao = an - 1
	if ao != 0 {
		J = J + 2
		K = K + 4
		an = ao
		goto m
	}
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+186)) = uint8(h)
	if h == 0 {
		goto c
	}
	ap = h & 3
	if 4 <= uint32(h) {
		goto n
	}
	N = 0
o:
	O = N<<1 + l1 + 60
	P = N<<2 + l2 + 284
	as = ap
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	*(*int32)(unsafe.Add(a, uint32(P))) = a3 << 16
	at = as - 1
	if at != 0 {
		O = O + 2
		P = P + 4
		as = at
		goto p
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+187)) = uint8(j)
	if j == 0 {
		goto d
	}
	au = j & 3
	if 4 <= uint32(j) {
		goto q
	}
	R = 0
r:
	S = R<<1 + l1 + 88
	T = R<<2 + l2 + 340
	ax = au
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*int32)(unsafe.Add(a, uint32(T))) = a8 << 16
	ay = ax - 1
	if ay != 0 {
		S = S + 2
		T = T + 4
		ax = ay
		goto s
	}
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l2)+380)) = a9
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(l2)+384)) = bo
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = ba
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+122)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = bb
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+400)) = uint8(l)
	if l == 0 {
		goto e
	}
	az = l & 3
	if 4 <= uint32(l) {
		goto t
	}
	V = 0
u:
	W = V<<1 + l1 + 128
	X = V<<2 + l2 + 404
	aC = az
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	*(*int32)(unsafe.Add(a, uint32(X))) = bg
	aD = aC - 1
	if aD != 0 {
		W = W + 2
		X = X + 4
		aC = aD
		goto v
	}
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+125)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+401)) = uint8(o)
	if o == 0 {
		goto f
	}
	aE = o & 3
	if 4 <= uint32(o) {
		goto w
	}
	Z = 0
x:
	aa = Z<<1 + l1 + 154
	ab = Z<<2 + l2 + 456
	aH = aE
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	aI = aH - 1
	if aI != 0 {
		aa = aa + 2
		ab = ab + 4
		aH = aI
		goto y
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+126)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+508)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+516)) = bn
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+180))
	*(*int64)(unsafe.Add(a, uint32(l2)+520)) = base.I64_rotl(bp, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l2)+548)) = l2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = *(*int32)(unsafe.Add(a, uint32(aJ)+60))
	if z == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+644)) = z
	if z == 0 {
		goto g
	}
	ac = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = ac<<13 ^ ac
	aL = int32(uint32(aK)>>17) ^ aK
	ad = aL<<5 ^ aL
	if ad < 0 {
		ac = ad
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+60)) = ad
	m.StepsLeft = b
	return
h:
	d = l2 + 200
	D = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 12
	t = l1 + D
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(t+af))))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(d-af))) = aP << (uint(e) % 32)
	ag = 8
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(t+14))))
	*(*int32)(unsafe.Add(a, uint32(d-ag))) = aQ << (uint(e) % 32)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(t+e))))
	*(*int32)(unsafe.Add(a, uint32(d-4))) = aR << (uint(e) % 32)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(t+18))))
	*(*int32)(unsafe.Add(a, uint32(d))) = aS << (uint(e) % 32)
	ah = D + ag
	if c<<1&504 != ah {
		d = d + e
		D = ah
		goto A
	}
	if ae == 0 {
		goto a
	}
	E = c & 252
	goto i
k:
	g = l2 + 256
	H = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = l1 + H
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(u+40))))
	q = 16
	*(*int32)(unsafe.Add(a, uint32(g-12))) = aU << (uint(q) % 32)
	al = 8
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(u+42))))
	*(*int32)(unsafe.Add(a, uint32(g-al))) = aV << (uint(q) % 32)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(u+44))))
	*(*int32)(unsafe.Add(a, uint32(g-4))) = aW << (uint(q) % 32)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(u+46))))
	*(*int32)(unsafe.Add(a, uint32(g))) = aX << (uint(q) % 32)
	am = H + al
	if f<<1&504 != am {
		g = g + q
		H = am
		goto B
	}
	if ak == 0 {
		goto b
	}
	I = f & 252
	goto l
n:
	i = l2 + 296
	L = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l1 + L
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(v+60))))
	r = 16
	*(*int32)(unsafe.Add(a, uint32(i-12))) = aZ << (uint(r) % 32)
	aq = 8
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(v+62))))
	*(*int32)(unsafe.Add(a, uint32(i-aq))) = a0 << (uint(r) % 32)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(v - -64))))
	*(*int32)(unsafe.Add(a, uint32(i-4))) = a1 << (uint(r) % 32)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(v+66))))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 << (uint(r) % 32)
	ar = L + aq
	if h<<1&504 != ar {
		i = i + r
		L = ar
		goto C
	}
	if ap == 0 {
		goto c
	}
	N = h & 252
	goto o
q:
	k = l2 + 352
	Q = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = l1 + Q
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(w+88))))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(k-12))) = a4 << (uint(s) % 32)
	av = 8
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(w+90))))
	*(*int32)(unsafe.Add(a, uint32(k-av))) = a5 << (uint(s) % 32)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(w+92))))
	*(*int32)(unsafe.Add(a, uint32(k-4))) = a6 << (uint(s) % 32)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(w+94))))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 << (uint(s) % 32)
	aw = Q + av
	if j<<1&504 != aw {
		k = k + s
		Q = aw
		goto D
	}
	if au == 0 {
		goto d
	}
	R = j & 252
	goto r
t:
	n = l2 + 416
	U = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l1 + U
	bc = int32(*(*int16)(unsafe.Add(a, uint32(x+128))))
	*(*int32)(unsafe.Add(a, uint32(n-12))) = bc
	aA = 8
	bd = int32(*(*int16)(unsafe.Add(a, uint32(x+130))))
	*(*int32)(unsafe.Add(a, uint32(n-aA))) = bd
	be = int32(*(*int16)(unsafe.Add(a, uint32(x+132))))
	*(*int32)(unsafe.Add(a, uint32(n-4))) = be
	bf = int32(*(*int16)(unsafe.Add(a, uint32(x+134))))
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	aB = U + aA
	if l<<1&504 != aB {
		n = n + 16
		U = aB
		goto E
	}
	if az == 0 {
		goto e
	}
	V = l & 252
	goto u
w:
	p = l2 + 468
	Y = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = l1 + Y
	bh = int32(*(*int16)(unsafe.Add(a, uint32(y+154))))
	*(*int32)(unsafe.Add(a, uint32(p-12))) = bh
	aF = 8
	bi = int32(*(*int16)(unsafe.Add(a, uint32(y+156))))
	*(*int32)(unsafe.Add(a, uint32(p-aF))) = bi
	bj = int32(*(*int16)(unsafe.Add(a, uint32(y+158))))
	*(*int32)(unsafe.Add(a, uint32(p-4))) = bj
	bk = int32(*(*int16)(unsafe.Add(a, uint32(y+160))))
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	aG = Y + aF
	if o<<1&504 != aG {
		p = p + 16
		Y = aG
		goto F
	}
	if aE == 0 {
		goto f
	}
	Z = o & 252
	goto x
g:
	A = C + 4 ^ (C + 8 ^ (C + 12))
	aM = int32(uint32(A)>>10) ^ int32(uint32(A)>>20)
	if A == aM {
		goto G
	}
	aN = aM ^ A
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+644)) = aN
	m.StepsLeft = b
	return
G:
	aN = 29572
	goto H
}
func Fn14391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, i, G, bg, an, bh, H, c, ao, s, ap, t, aq, ar, as, d int32
	var at, au, I, av, J, aw, ax, bi, ay, bj, bk, bl, bm, bn, w, bo int32
	var j, k, bp, az, bq, q, br, bs, aA, bt, bu, aB, l, x, y, z int32
	var A, aC, K, bv, aD, aE, L, aF, aG, aH, bw, bx, by, bz, n, r int32
	var bA, u, aI, bB, aJ, N, bC, aK, aL, O, aM, aN, aO, bD, bE, bF int32
	var bG, B, o, P, aP, bH, Q, bI, bJ, aQ, aR, R, aS, aT, S, bK int32
	var bL, bM, aU, bN, aV, bO, C, bP, bQ, aW, bR, bS, bT, T, bU, p int32
	var D, E, aX, aY, aZ, U, a0, e, g, V, W, X, Y, Z, aa, F int32
	var bV, v, a1, bW, a2, a3, ab, a4, a5, bX, ac, ad, a6, bY, a7, a8 int32
	var ae, a9, f, h, bZ, af, ag, ah, ai, aj, ak, ba, b0, b1, bb, b2 int32
	var bc, bd, be, al, b3, am int32
	bf = m.G0
	i = bf - 224
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 2147483647
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg
	an = l0 + 48
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = bh
	c = G
	ao = 1
	s = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = ap - H
	if 0 < t {
		goto u
	}
	ay = c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj + (t<<2+15)&-16
	if ao != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bm = Fn13668(m, an, 11338048, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	w = bm
x:
	if w != 98 {
		goto y
	}
	bc = t >> 1
	if bc == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	be = s + 4
	al = bc + bd
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = al
	c = b3
	ao = 0
	s = be
	goto t
B:
	m.G0 = i + 224
	m.StepsLeft = b
	return am
u:
	aq = t & 7
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	as = 0
	if uint32(H-ap) <= 4294967288 {
		goto C
	}
	av = as
D:
	J = ar + av<<2
	aw = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	ax = aw - 1
	if ax != 0 {
		J = J + 4
		aw = ax
		goto E
	}
F:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = bi
	goto v
C:
	d = ar
	at = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	au = 8
	*(*int32)(unsafe.Add(a, uint32(d+au))) = c
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	I = at + au
	if t&2147483640 != I {
		d = d + 32
		at = I
		goto G
	}
	if aq == 0 {
		goto F
	}
	av = I
	goto D
d:
	goto B
w:
	m.StepsLeft = b - 1
	bk = Fn13668(m, an, 11338048, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl == 0 {
		w = bk
		goto x
	}
c:
	m.StepsLeft = b
	return 0
y:
	if w != 0 {
		am = w
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = bo & 2
	if j != 0 {
		goto H
	}
	k = -2147483648
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bp != 0 {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bO <= aV {
		goto e
	}
	C = aV
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bP+(C-bQ)<<2)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW == bR {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = bS - C*bT
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = aW
	D = 0
	E = bU
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX <= E {
		goto b
	}
	aY = D >> 9
	if aY&k != 0 {
		goto M
	}
	aZ = 0
N:
	U = aY ^ aZ
	if j != 0 {
		goto O
	}
	a0 = 255
P:
	if 255 < U {
		goto Q
	}
	e = U
R:
	g = E + T
	V = aX - E
	switch V {
	case 0:
		goto b
	case 1:
		goto S
	case 2:
		aa = g
		goto g
	case 3:
		Z = g
		goto h
	case 4:
		Y = g
		goto i
	case 5:
		X = g
		goto j
	case 6:
		W = g
		goto k
	case 7:
		goto T
	default:
	}
	if V == 0 {
		goto b
	}
	base.MemoryFill(m, g, e, V)
b:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	v = bV<<9 + D
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if v == a1 {
		ac = F
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F < bW {
		ac = F
		goto l
	}
	a2 = (v - a1) >> 9
	if a2&k != 0 {
		goto U
	}
	a3 = 0
V:
	ab = a2 ^ a3
	if j != 0 {
		goto W
	}
	a4 = -1
X:
	if 255 < ab {
		goto Y
	}
	a5 = ab
Z:
	*(*uint8)(unsafe.Add(a, uint32(F+T))) = uint8(a5)
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = bX
l:
	ad = ac + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a6 != bY {
		p = a6
		D = v
		E = ad
		goto L
	}
	if v == 0 {
		goto a
	}
	a7 = v >> 9
	if a7&k != 0 {
		goto aa
	}
	a8 = 0
ab:
	ae = a7 ^ a8
	if j != 0 {
		goto ac
	}
	a9 = 255
ad:
	if 255 < ae {
		goto ae
	}
	f = ae
af:
	h = ad + T
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = bZ - ad
	switch af {
	case 0:
		goto a
	case 1:
		goto ag
	case 2:
		ak = h
		goto m
	case 3:
		aj = h
		goto n
	case 4:
		ai = h
		goto o
	case 5:
		ah = h
		goto p
	case 6:
		ag = h
		goto q
	case 7:
		goto ah
	default:
	}
	if af == 0 {
		goto a
	}
	base.MemoryFill(m, h, f, af)
a:
	ba = C + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ba < b0 {
		C = ba
		goto K
	}
e:
	if i == s {
		goto ai
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	bb = s - 4
	b2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = bb
	al = b2
	goto A
H:
	k = 256
	goto I
J:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bq <= az {
		goto e
	}
	q = az
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(br+(q-bs)<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA == bt {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = 0
	l = aA
	x = aB
	y = aB
	z = bu
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(x == 0)|base.B2i32(A <= z) != 0 {
		n = A
		r = y
		goto s
	}
	aC = i + 128
	K = aC + y*6
	bv = A - z
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(bv)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(z)
	aD = x >> 9
	if aD&k != 0 {
		goto al
	}
	aE = 0
am:
	L = aD ^ aE
	if j != 0 {
		goto an
	}
	aF = -1
ao:
	if 255 < L {
		goto ap
	}
	aG = L
aq:
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(aG)
	aH = y + 1
	if aH != 16 {
		n = A
		r = aH
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32, int32, int32, int32))(m, q, 16, aC, bw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	n = bz
	r = 0
s:
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = bA<<9 + x
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u == aI {
		B = n
		o = r
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n < bB {
		B = n
		o = r
		goto f
	}
	aJ = i + 128
	N = aJ + r*6
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(bC)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(n)
	aK = (u - aI) >> 9
	if aK&k != 0 {
		goto ar
	}
	aL = 0
as:
	O = aK ^ aL
	if j != 0 {
		goto at
	}
	aM = -1
au:
	if 255 < O {
		goto av
	}
	aN = O
aw:
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(aN)
	aO = r + 1
	if aO != 16 {
		B = n
		o = aO
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32, int32, int32))(m, q, 16, aJ, bD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	B = bG
	o = 0
f:
	P = B + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP != bH {
		l = aP
		x = u
		y = o
		z = P
		goto ak
	}
	if u != 0 {
		goto ax
	}
	S = o
ay:
	if S == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, q, S, i+128, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
r:
	aU = q + 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aU < bN {
		q = aU
		goto aj
	}
	goto e
al:
	aE = -1
	goto am
an:
	aF = L
	goto ao
ap:
	aG = aF
	goto aq
ar:
	aL = -1
	goto as
at:
	aM = O
	goto au
av:
	aN = aM
	goto aw
ax:
	Q = i + 128 + o*6
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(P)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = bI - P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(bJ)
	aQ = u >> 9
	if aQ&k != 0 {
		goto az
	}
	aR = 0
aA:
	R = aQ ^ aR
	if j != 0 {
		goto aB
	}
	aS = -1
aC:
	if 255 < R {
		goto aD
	}
	aT = R
aE:
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(aT)
	S = o + 1
	goto ay
az:
	aR = -1
	goto aA
aB:
	aS = R
	goto aC
aD:
	aT = aS
	goto aE
M:
	aZ = -1
	goto N
O:
	a0 = U
	goto P
Q:
	e = a0
	goto R
g:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(e)
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(e)
	aa = Z + 1
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(e)
	Z = Y + 1
	goto h
j:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(e)
	Y = X + 1
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(e)
	X = W + 1
	goto j
T:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	W = g + 1
	goto k
S:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto b
U:
	a3 = -1
	goto V
W:
	a4 = ab
	goto X
Y:
	a5 = a4
	goto Z
aa:
	a8 = -1
	goto ab
ac:
	a9 = ae
	goto ad
ae:
	f = a9
	goto af
m:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(f)
	goto a
n:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(f)
	ak = aj + 1
	goto m
o:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(f)
	aj = ai + 1
	goto n
p:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(f)
	ai = ah + 1
	goto o
q:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(f)
	ah = ag + 1
	goto p
ah:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	ag = h + 1
	goto q
ag:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	goto a
ai:
	am = 0
	goto d
z:
	am = 98
	goto d
}
func Fn14400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var al, am, bc, Z, an, bd, aa, ab, ao, f, v, ap, aq, ar, ac, as int64
	var K int64
	var L, at, n, q, c, d, au, w, N, o, av, e, r, be, bf, bg int32
	var bh, aw, ax, ay, az, x, aA, O, aB, aC, ad, g, bi, bj, aD, ae int32
	var bk, y, af, P, bl, bm, ag, bn, bo, bp, aE, aF, aG, aH, z, Q int32
	var aI, aJ, aK, ah, h, bq, br, s, aL, aM, aN, t, A, B, C, R int32
	var aO, aP, bs, bt, S, aQ, bu, bv, aR, T, aS, aT, bw, bx, U, by int32
	var bz, aU, i, j, D, E, bA, bB, bC, aV, aW, aX, aY, F, V, aZ int32
	var a0, a1, ai, k, bD, bE, G, bF, H, aj, a2, bG, bH, I, bI, bJ int32
	var bK, a3, a4, a5, a6, J, W, a7, a8, a9, ak, l, bL, bM, u, p int32
	var X, Y, ba, bb, bN, bO int32
	al = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	at = 8
	n = L >> (uint(at) % 32)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l2 >> (uint(at) % 32)
	if base.B2i32(q <= n)&base.B2i32(q <= c) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(n < d)&base.B2i32(c < d) != 0 {
		goto a
	}
	au = 255
	w = L & au
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = N & au
	av = 8
	e = N >> (uint(av) % 32)
	r = l1 >> (uint(av) % 32)
	if base.B2i32(n != c)|base.B2i32(e != r) == 0 {
		goto g
	}
	if l2 == L {
		goto h
	}
	ae = l2 - L
	if l1 == N {
		goto i
	}
	aM = l1 - N
	am = base.I64_extend_i32_s(aM)
	if e != r {
		goto j
	}
	Z = al
k:
	an = base.I64_extend_i32_s(ae)
	if n != c {
		goto l
	}
	aa = al
m:
	aN = 8
	ab = base.I64_extend_i32_s(ae << (uint(aN) % 32))
	ao = base.I64_extend_i32_s(aM << (uint(aN) % 32))
	t = w
	A = n
	B = e
	C = o
	f = am*base.I64_extend_i32_u(w) - base.I64_extend_i32_u(o)*an
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = f - ao
	ap = 0
	if base.B2i32(v <= ap)|base.B2i32(ap < f) == 0 {
		goto o
	}
	aq = v + ab
	ar = 0
	if base.B2i32(aq <= ar)|base.B2i32(ar < v) == 0 {
		goto p
	}
	ac = f + ab
	as = 0
	if base.B2i32(ac < as)|base.B2i32(as < aq) == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	by = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = by - t
	bz = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aU = base.I32_wrap_i64(int64(uint64(0-f*aa) >> 32))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bz - (C+aU)*t
	i = A - 1
	j = B
	D = aU
	K = f + ao
	E = 256
b:
	if base.B2i32(i < d)|base.B2i32(q <= i) == 0 {
		goto r
	}
s:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = bB
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	if base.B2i32(j != r)|base.B2i32(i != c) != 0 {
		t = E
		A = i
		B = j
		C = D
		f = K
		goto n
	}
	p = G
	X = E
	Y = D
d:
	ba = 255
	bb = l2&ba - X
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bb + bN
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bO + (Y+l1&ba)*bb
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	m.StepsLeft = b
	return
g:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = be
	X = w
	Y = o
	goto d
h:
	if base.B2i32(c < d)|base.B2i32(q <= c) == 0 {
		goto t
	}
u:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bg
	goto a
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aw = bh + (c-d)<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r < az {
		goto w
	}
	x = r
x:
	if ay <= x {
		goto y
	}
	ad = aw
z:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == bi {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g + 16
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
	aD = g
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aD
	goto a
t:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r < bf {
		goto v
	}
	goto u
w:
	x = az - 1
	goto x
y:
	aA = ay
	O = ax
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == x {
		aD = O
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC <= x {
		aA = aC
		O = aB
		goto C
	}
	ad = O + 12
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	goto a
D:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = bF
	aj = 256 - w
	a2 = n
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bG + aj
	bH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bH + aj*(o<<1)
	I = a2 + 1
	if base.B2i32(I < d)|base.B2i32(q <= I) == 0 {
		goto F
	}
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = bJ
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	if I != c {
		H = u
		aj = 256
		a2 = I
		goto E
	}
	p = u
	X = 0
	Y = o
	goto d
i:
	if 0 < ae {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = bk
	af = w
	P = n
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bl - af
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bm + af*(0-o<<1)
	ag = P - 1
	if base.B2i32(P <= d)|base.B2i32(q < P) == 0 {
		goto I
	}
J:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = bo
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	aL = 256
	if ag != c {
		y = s
		af = aL
		P = ag
		goto H
	}
	p = s
	X = aL
	Y = o
	goto d
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aE = bp + (ag-d)<<2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < aH {
		goto L
	}
	z = e
M:
	if aG <= z {
		goto N
	}
	ah = aE
O:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == bq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h + 16
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	s = h
	goto f
I:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < bn {
		goto K
	}
	goto J
L:
	z = aH - 1
	goto M
N:
	Q = aF
	aI = aG
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == aI {
		s = Q
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK <= z {
		Q = aJ
		aI = aK
		goto Q
	}
	ah = Q + 12
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	s = h
	goto f
j:
	bc = base.I64_div_s(int64(4294967295), am)
	Z = bc
	goto k
l:
	bd = base.I64_div_s(int64(4294967295), an)
	aa = bd
	goto m
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aO = base.I32_wrap_i64(int64(uint64(f*Z) >> 32))
	aP = aO - t
	bs = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aP + bs
	bt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bt + aP*C
	i = A
	j = B - 1
	D = 256
	K = f - ab
	E = aO
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = 256 - t
	bu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aQ + bu
	bv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aR = base.I32_wrap_i64(int64(uint64(0-v*aa) >> 32))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bv + (C+aR)*aQ
	i = A + 1
	j = B
	D = aR
	K = v
	E = 0
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aS = base.I32_wrap_i64(int64(uint64(ac*Z) >> 32))
	aT = aS - t
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aT + bw
	bx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bx + aT*(C+256)
	i = A
	j = B + 1
	D = 0
	K = ac
	E = aS
	goto b
R:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = bC + (i-d)<<2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < aY {
		goto S
	}
	F = j
T:
	if aX <= F {
		goto U
	}
	ai = aV
V:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == bD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 16
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = k
	G = k
	goto c
r:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < bA {
		goto R
	}
	goto s
S:
	F = aY - 1
	goto T
U:
	V = aW
	aZ = aX
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == F {
		G = V
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 <= F {
		V = a0
		aZ = a1
		goto X
	}
	ai = V + 12
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	G = k
	goto c
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a3 = bK + (I-d)<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < a6 {
		goto Z
	}
	J = e
aa:
	if a5 <= J {
		goto ab
	}
	ak = a3
ac:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == bL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l + 16
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	u = l
	goto e
F:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < bI {
		goto Y
	}
	goto G
Z:
	J = a6 - 1
	goto aa
ab:
	W = a4
	a7 = a5
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == a7 {
		u = W
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 <= J {
		W = a8
		a7 = a9
		goto ae
	}
	ak = W + 12
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 98
	u = l
	goto e
}
func Fn15116(m *base.Module, l0 int32, l1 int32) {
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
	Fn18727(m, c, l1, 128)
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
			al = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[205]))))
			am = *(*int32)(unsafe.Add(a, uint32(al<<(uint(n)%32)+o)))
			an = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[206]))))
			ao = *(*int32)(unsafe.Add(a, uint32(an<<(uint(n)%32)+o)))
			ap = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[207]))))
			aq = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(n)%32)+o)))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[208]))))
			as = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(n)%32)+o)))
			at = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[209]))))
			au = *(*int32)(unsafe.Add(a, uint32(at<<(uint(n)%32)+o)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[210]))))
			N = *(*int32)(unsafe.Add(a, uint32(av<<(uint(n)%32)+o)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[211]))))
			ax = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(n)%32)+o)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[212]))))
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
	C = 11411584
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
			aA = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[213]))))
			aB = *(*int32)(unsafe.Add(a, uint32(c+aA<<(uint(i)%32))))
			aC = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[205]))))
			aD = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(i)%32)+p)))
			aE = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[206]))))
			w = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32)+p)))
			aF = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[208]))))
			Q = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(i)%32)+p)))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[207]))))
			R = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32)+p)))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[211]))))
			S = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(i)%32)+p)))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[210]))))
			T = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(i)%32)+p)))
			U = S & T
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[212]))))
			aK = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(i)%32)+p)))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[209]))))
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
	D = 11411776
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
			aN = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[214]))))
			aO = *(*int32)(unsafe.Add(a, uint32(c+aN<<(uint(j)%32))))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))))
			W = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(j)%32)+q)))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[207]))))
			aR = *(*int32)(unsafe.Add(a, uint32(aQ<<(uint(j)%32)+q)))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[208]))))
			F = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(j)%32)+q)))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))))
			X = *(*int32)(unsafe.Add(a, uint32(aT<<(uint(j)%32)+q)))
			aU = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[212]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(j)%32)+q)))
			aW = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))))
			aX = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(j)%32)+q)))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))))
			Y = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(j)%32)+q)))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))))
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
	G = 11411968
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
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[215]))))
			a3 = *(*int32)(unsafe.Add(a, uint32(c+a2<<(uint(k)%32))))
			a4 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[205]))))
			a5 = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(k)%32)+r)))
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))))
			u = *(*int32)(unsafe.Add(a, uint32(a6<<(uint(k)%32)+r)))
			a7 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))))
			Z = *(*int32)(unsafe.Add(a, uint32(a7<<(uint(k)%32)+r)))
			a8 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[210]))))
			x = *(*int32)(unsafe.Add(a, uint32(a8<<(uint(k)%32)+r)))
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))))
			I = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(k)%32)+r)))
			ba = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[209]))))
			aa = *(*int32)(unsafe.Add(a, uint32(ba<<(uint(k)%32)+r)))
			ab = aa & u
			bb = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[211]))))
			y = *(*int32)(unsafe.Add(a, uint32(bb<<(uint(k)%32)+r)))
			ac = u & x
			bc = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[212]))))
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
	J = 11412160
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
			be = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[216]))))
			bf = *(*int32)(unsafe.Add(a, uint32(c+be<<(uint(l)%32))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))))
			bh = *(*int32)(unsafe.Add(a, uint32(bg<<(uint(l)%32)+s)))
			bi = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[212]))))
			ae = *(*int32)(unsafe.Add(a, uint32(bi<<(uint(l)%32)+s)))
			bj = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[210]))))
			bk = *(*int32)(unsafe.Add(a, uint32(bj<<(uint(l)%32)+s)))
			bl = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[209]))))
			af = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(l)%32)+s)))
			bm = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[208]))))
			ag = *(*int32)(unsafe.Add(a, uint32(bm<<(uint(l)%32)+s)))
			bn = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[206]))))
			ah = *(*int32)(unsafe.Add(a, uint32(bn<<(uint(l)%32)+s)))
			bo = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))))
			bp = *(*int32)(unsafe.Add(a, uint32(bo<<(uint(l)%32)+s)))
			bq = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[211]))))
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
func Fn15278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, R, S, f, e, v, c, T, aT, w int32
	var U, aU, n, V, x, W, X, Y, g, o, y, Z, z, l, aV, aa int32
	var ab, ac, aW, k, aX, ad, A, ae, af, ag, aY, aZ, a0, a1, a2, ah int32
	var p, q, a3, a4, a5, a6, a7, a8, a9, ba, bb, B, ai, r, aj, C int32
	var ak, D, al, am, an, ao, E, ap, s, aq, F, ar, G, as, at, au int32
	var av, H, aw, t, ax, I, ay, J, az, aA, aB, aC, bc, bd, be, bf int32
	var bg, bh, bi, aD, aE, aF, u, K, L, aG, j, i, h, aH, aI, bj int32
	var bk, bl, N, O, aJ, aK, aL, aM, P, Q, bm, bn int32
	aN = m.G0
	d = aN - 16
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aR = Fn15192(m, l2, d+12, d+8, l1+base.B2i32(aQ != 0))
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto s
	}
	S = 0
t:
	f = l0
	e = l1
	v = S
	c = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto u
	}
	w = c << 1
	if uint32(c) <= 1119 {
		n = w + 11450064
		goto g
	}
	if uint32(c+-8192) <= 4351 {
		n = w + 11435920
		goto g
	}
	if uint32(c-19968) <= 20991 {
		n = w + 11421072
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[217]))
	if uint32(c) < uint32(U) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[218]))
	if uint32(aU) <= uint32(c) {
		goto k
	}
	n = (c-U)<<1 + 11502992
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		g = V
		goto a
	}
v:
	switch c - 65504 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if c == 165 {
		g = 8559
		goto a
	}
	if c != 8741 {
		goto z
	}
	g = 8514
a:
	if base.B2i32(c == 0)|base.B2i32(4294934400 < uint32(g-32896)) != 0 {
		k = g
		goto f
	}
	o = 11553
	y = 11503456
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 11647 {
		goto B
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if c == aW {
		k = o
		goto f
	}
	o = o + 1
	y = y + 2
	goto A
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
C:
	S = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto C
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bn
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto h
u:
	if e == 0 {
		goto h
	}
	T = 1
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	e = e - T
	v = T
	c = aT
	goto j
f:
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) == 0 {
		goto E
	}
	if uint32(c-127464) <= 18 {
		goto F
	}
	if c == 169 {
		goto G
	}
	if c == 174 {
		goto H
	}
	if uint32(c-8194) <= 4759 {
		goto I
	}
	if uint32(c-126980) <= 1724 {
		goto J
	}
	if 1565 < uint32(c-1042477) {
		goto d
	}
	av = c - 983040
	H = 14
	aw = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= t {
		goto M
	}
	ax = t + (H - 1)
	I = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[219]))))
	if av < ay {
		goto N
	}
	if uint32(av) <= uint32(ay) {
		J = I
		goto l
	}
	t = I + 1
	goto L
O:
	g = 0
	goto a
y:
	g = 8780
	goto a
x:
	g = 8562
	goto a
w:
	g = 8561
	goto a
P:
	W = 65535
	X = 94
	Y = base.I32_div_u_s(x&W, X)
	k = (Y<<8 | (x - Y*X) + 32545) & W
	goto f
k:
	x = c - 57344
	if uint32(x) <= 1879 {
		goto P
	}
	goto v
Q:
	g = 8541
	goto a
z:
	if c == 65293 {
		goto Q
	}
	if c != 65340 {
		goto O
	}
	g = 8512
	goto a
B:
	Z = 0
	z = 11503984
	l = Z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 376 {
		k = Z
		goto f
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aV != c {
		z = z + 2
		l = l + 1
		goto R
	}
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(l&aa, ab)
	k = (l - ac*ab + ac<<8 + 31009) & aa
	goto f
m:
	goto D
i:
	f = P
	e = Q
	v = 0
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	P = aK
	Q = aL
	goto i
c:
	aH = int32(uint32(h)>>8) & 255
	if uint32(aH) < 95 {
		goto S
	}
	aI = 177
T:
	bj = int32(uint32(aH+511)>>1) + aI
	m.StepsLeft = b - 1
	bk = Fn15192(m, l2, d+12, d+8, i+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = h & 255
	if h&256 != 0 {
		goto U
	}
	aJ = O + 126
V:
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bj)
	aK = j
	aL = i
	aM = N + 2
	goto n
o:
	if uint32(u) <= 255 {
		goto W
	}
	j = L
	i = K
	h = u
	goto c
X:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220])))
	aE = 94
	aF = base.I32_div_u_s(aD, aE)
	u = aF<<8 | (aD - aF*aE) + 8481
	K = e - 1
	L = f + 4
	goto o
d:
	if k != 0 {
		goto Y
	}
	aC = c
Z:
	if aC == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	m.StepsLeft = b - 1
	Fn15439(m, c, 9931, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn15192(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
E:
	if e == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 8419 {
		goto d
	}
	if c == 48 {
		goto ac
	}
	ad = c + 10101
ad:
	if c == 35 {
		goto ae
	}
	A = ad
af:
	ae = 65535
	af = 94
	ag = base.I32_div_u_s(A&ae, af)
	j = f + 4
	i = e - 1
	h = (A - ag*af + ag<<8 + 8481) & ae
	goto c
ab:
	if l3 != 0 {
		goto d
	}
	goto m
ac:
	ad = 10288
	goto ad
ae:
	A = 9660
	goto af
F:
	if e == 0 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 19 < uint32(ah-127463) {
		goto p
	}
	p = 11773936
	q = -40
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto p
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if a3+127397 == c {
		goto ai
	}
aj:
	p = p + 2
	q = q + 4
	goto ah
ag:
	if l3 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	m.StepsLeft = b - 1
	Fn15439(m, c, 9931, l2)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	goto h
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	m.StepsLeft = b - 1
	Fn15439(m, c, 9931, l2)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	m.StepsLeft = b - 1
	ba = Fn15192(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
ai:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if ah == a4+127397 {
		goto X
	}
	goto aj
G:
	j = f
	i = e
	h = 36181
	goto c
H:
	j = f
	i = e
	h = 36182
	goto c
I:
	B = 112
	ai = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ai
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B <= r {
		goto am
	}
	aj = r + (B - 1)
	C = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[221]))))
	if c < ak {
		goto an
	}
	if uint32(c) <= uint32(ak) {
		D = C
		goto q
	}
	r = C + 1
	goto al
ao:
	if D < 0 {
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[222]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = f
	i = e
	h = an<<8 + (al-an*am+33)&65535 + 8448
	goto c
q:
	goto ao
am:
	D = -1
	goto q
an:
	B = C
	ai = r
	goto ak
J:
	ao = c - 65536
	E = 508
	ap = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= s {
		goto ar
	}
	aq = s + (E - 1)
	F = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[223]))))
	if ao < ar {
		goto as
	}
	if uint32(ao) <= uint32(ar) {
		G = F
		goto r
	}
	s = F + 1
	goto aq
at:
	if G < 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[224]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = f
	i = e
	h = au<<8 + (as-au*at+33)&65535 + 8448
	goto c
r:
	goto at
ar:
	G = -1
	goto r
as:
	E = F
	ap = s
	goto ap
au:
	if J < 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[225]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = f
	i = e
	h = aB<<8 + (az-aB*aA+33)&65535 + 8448
	goto c
l:
	goto au
M:
	J = -1
	goto l
N:
	H = I
	aw = t
	goto K
Y:
	aC = 0
	goto Z
aa:
	u = k
	K = e
	L = f
	goto o
W:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(u)
	aK = L
	aL = K
	aM = aG + 1
	goto n
S:
	aI = 113
	goto T
U:
	aJ = O - base.B2i32(uint32(O) < 96) + 32
	goto V
}
func Fn15280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, R, S, f, e, v, c, T, aT, w int32
	var U, aU, n, V, x, W, X, Y, g, o, y, Z, z, l, aV, aa int32
	var ab, ac, aW, k, aX, ad, A, ae, af, ag, aY, aZ, a0, a1, a2, ah int32
	var p, q, a3, a4, a5, a6, a7, a8, a9, ba, bb, B, ai, r, aj, C int32
	var ak, D, al, am, an, ao, E, ap, s, aq, F, ar, G, as, at, au int32
	var av, H, aw, t, ax, I, ay, J, az, aA, aB, aC, bc, bd, be, bf int32
	var bg, bh, bi, aD, aE, aF, u, K, L, aG, j, i, h, aH, aI, bj int32
	var bk, bl, N, O, aJ, aK, aL, aM, P, Q, bm, bn int32
	aN = m.G0
	d = aN - 16
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aR = Fn15192(m, l2, d+12, d+8, l1+base.B2i32(aQ != 0))
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto s
	}
	S = 0
t:
	f = l0
	e = l1
	v = S
	c = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto u
	}
	w = c << 1
	if uint32(c) <= 1119 {
		n = w + 11450064
		goto g
	}
	if uint32(c+-8192) <= 4351 {
		n = w + 11435920
		goto g
	}
	if uint32(c-19968) <= 20991 {
		n = w + 11421072
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[217]))
	if uint32(c) < uint32(U) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[218]))
	if uint32(aU) <= uint32(c) {
		goto k
	}
	n = (c-U)<<1 + 11502992
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		g = V
		goto a
	}
v:
	switch c - 65504 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if c == 165 {
		g = 8559
		goto a
	}
	if c != 8741 {
		goto z
	}
	g = 8514
a:
	if base.B2i32(c == 0)|base.B2i32(4294934400 < uint32(g-32896)) != 0 {
		k = g
		goto f
	}
	o = 11553
	y = 11503456
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 11647 {
		goto B
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if c == aW {
		k = o
		goto f
	}
	o = o + 1
	y = y + 2
	goto A
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
C:
	S = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto C
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bn
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto h
u:
	if e == 0 {
		goto h
	}
	T = 1
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	e = e - T
	v = T
	c = aT
	goto j
f:
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) == 0 {
		goto E
	}
	if uint32(c-127464) <= 18 {
		goto F
	}
	if c == 169 {
		goto G
	}
	if c == 174 {
		goto H
	}
	if uint32(c-8482) <= 4471 {
		goto I
	}
	if uint32(c-126980) <= 1724 {
		goto J
	}
	if 2488 < uint32(c-1041605) {
		goto d
	}
	av = c - 983040
	H = 15
	aw = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= t {
		goto M
	}
	ax = t + (H - 1)
	I = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[226]))))
	if av < ay {
		goto N
	}
	if uint32(av) <= uint32(ay) {
		J = I
		goto l
	}
	t = I + 1
	goto L
O:
	g = 0
	goto a
y:
	g = 8780
	goto a
x:
	g = 8562
	goto a
w:
	g = 8561
	goto a
P:
	W = 65535
	X = 94
	Y = base.I32_div_u_s(x&W, X)
	k = (Y<<8 | (x - Y*X) + 32545) & W
	goto f
k:
	x = c - 57344
	if uint32(x) <= 1879 {
		goto P
	}
	goto v
Q:
	g = 8541
	goto a
z:
	if c == 65293 {
		goto Q
	}
	if c != 65340 {
		goto O
	}
	g = 8512
	goto a
B:
	Z = 0
	z = 11503984
	l = Z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 376 {
		k = Z
		goto f
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aV != c {
		z = z + 2
		l = l + 1
		goto R
	}
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(l&aa, ab)
	k = (l - ac*ab + ac<<8 + 31009) & aa
	goto f
m:
	goto D
i:
	f = P
	e = Q
	v = 0
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	P = aK
	Q = aL
	goto i
c:
	aH = int32(uint32(h)>>8) & 255
	if uint32(aH) < 95 {
		goto S
	}
	aI = 177
T:
	bj = int32(uint32(aH+511)>>1) + aI
	m.StepsLeft = b - 1
	bk = Fn15192(m, l2, d+12, d+8, i+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = h & 255
	if h&256 != 0 {
		goto U
	}
	aJ = O + 126
V:
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bj)
	aK = j
	aL = i
	aM = N + 2
	goto n
o:
	if uint32(u) <= 255 {
		goto W
	}
	j = L
	i = K
	h = u
	goto c
X:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[227])))
	aE = 94
	aF = base.I32_div_u_s(aD, aE)
	u = aF<<8 | (aD - aF*aE) + 8481
	K = e - 1
	L = f + 4
	goto o
d:
	if k != 0 {
		goto Y
	}
	aC = c
Z:
	if aC == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	m.StepsLeft = b - 1
	Fn15439(m, c, 9932, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn15192(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
E:
	if e == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 8419 {
		goto d
	}
	if c == 48 {
		goto ac
	}
	ad = c + 10226
ad:
	if c == 35 {
		goto ae
	}
	A = ad
af:
	ae = 65535
	af = 94
	ag = base.I32_div_u_s(A&ae, af)
	j = f + 4
	i = e - 1
	h = (ag<<8 | (A - ag*af) + 8481) & ae
	goto c
ab:
	if l3 != 0 {
		goto d
	}
	goto m
ac:
	ad = 10284
	goto ad
ae:
	A = 10263
	goto af
F:
	if e == 0 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 19 < uint32(ah-127463) {
		goto p
	}
	p = 11773936
	q = -40
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto p
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if a3+127397 == c {
		goto ai
	}
aj:
	p = p + 2
	q = q + 4
	goto ah
ag:
	if l3 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	m.StepsLeft = b - 1
	Fn15439(m, c, 9932, l2)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	goto h
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	m.StepsLeft = b - 1
	Fn15439(m, c, 9932, l2)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	m.StepsLeft = b - 1
	ba = Fn15192(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
ai:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if ah == a4+127397 {
		goto X
	}
	goto aj
G:
	j = f
	i = e
	h = 36464
	goto c
H:
	j = f
	i = e
	h = 36465
	goto c
I:
	B = 70
	ai = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ai
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B <= r {
		goto am
	}
	aj = r + (B - 1)
	C = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[228]))))
	if c < ak {
		goto an
	}
	if uint32(c) <= uint32(ak) {
		D = C
		goto q
	}
	r = C + 1
	goto al
ao:
	if D < 0 {
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[229]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = f
	i = e
	h = an<<8 + (al-an*am+33)&65535 + 8448
	goto c
q:
	goto ao
am:
	D = -1
	goto q
an:
	B = C
	ai = r
	goto ak
J:
	ao = c - 65536
	E = 387
	ap = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= s {
		goto ar
	}
	aq = s + (E - 1)
	F = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[230]))))
	if ao < ar {
		goto as
	}
	if uint32(ao) <= uint32(ar) {
		G = F
		goto r
	}
	s = F + 1
	goto aq
at:
	if G < 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[231]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = f
	i = e
	h = au<<8 + (as-au*at+33)&65535 + 8448
	goto c
r:
	goto at
ar:
	G = -1
	goto r
as:
	E = F
	ap = s
	goto ap
au:
	if J < 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[232]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = f
	i = e
	h = aB<<8 + (az-aB*aA+33)&65535 + 8448
	goto c
l:
	goto au
M:
	J = -1
	goto l
N:
	H = I
	aw = t
	goto K
Y:
	aC = 0
	goto Z
aa:
	u = k
	K = e
	L = f
	goto o
W:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(u)
	aK = L
	aL = K
	aM = aG + 1
	goto n
S:
	aI = 113
	goto T
U:
	aJ = O - base.B2i32(uint32(O) < 96) + 32
	goto V
}
func Fn16419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, c, aM, L, aN, ab, aO, h, aP, N, aQ, aR, u, ac, aS, k int32
	var ad, o, v, aT, aU, aV, aW, aX, aY, ae, aZ, a0, a1, a2, a3, a4 int32
	var E, O, P, w, F, af, a5, ag, ah, ai, Q, aj, i, a6, ak, a7 int32
	var a8, a9, ba, al, bb, bc, bd, R, be, am, an, bf, bg, bh, S, T int32
	var U, ao, ap, aq, ar, l, p, e, d, V, bi, as, bj, bk, at, au int32
	var av, bl, j, x, aw, ax, bm, bn, bo, bp, bq, br, ay, y, bs, az int32
	var bt, bu, bv, bw, bx, by, bz, bA, q, bB, aA, bC, z, bD, bE, bF int32
	var aB, bG, bH, W, r, bI, G, bJ, bK, f, aC, aD, aE, aF, A, bL int32
	var bM, bN, bO, bP, bQ, aG, bR, bS, bT, bU, bV, bW, H, B, I, s int32
	var bX, J, bY, bZ, b0, b1, aH, b2, n, C, X, K, Y, Z, aI, t int32
	var D, aJ, b3, g int32
	var b4, aK, aa, b5 int64
	aL = m.G0
	c = aL - 96
	m.G0 = c
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(L)+24)))
	if uint32(aN) <= uint32(aM) {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn16375(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+40))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if uint32(aR-u) < uint32(N-aQ) {
		goto t
	}
	if uint32(l1) < uint32(u) {
		goto u
	}
	P = 0
	w = l2
	F = l1 - u
	af = l3
v:
	if P|base.B2i32(w == 0) != 0 {
		t = P
		D = w
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	ah = *(*int32)(unsafe.Add(a, uint32(N+ag)))
	ai = 16711935
	Q = base.I32_rotr(ah&ai, int32(8)) | base.I32_rotr(ah, int32(24))&ai
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Q
	aj = 4
	i = a5 - aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a6&aj == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = base.I32_div_u_s(F, i)
	T = *(*int32)(unsafe.Add(a, uint32(bh+S<<2)))
	if T == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = T
	ao = S
	ap = T
	aq = F - S*i
x:
	if l4 != 0 {
		goto y
	}
	ar = 2
z:
	l = w
	p = ap
	e = aq
	d = af
	V = ao << 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if uint32(bi) < uint32(p) {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = bk + V
	*(*int32)(unsafe.Add(a, uint32(at))) = p
	if uint32(i) <= uint32(e) {
		goto C
	}
	if uint32(i) < uint32(l+e) {
		goto D
	}
	j = l
E:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if l4|e != 0 {
		q = x
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		q = x
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+228))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != 0 {
		q = x
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp&32768 == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	y = d - 4
	if uint32(y) < uint32(l3) {
		q = ay
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+36)))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int64) int32)(m, az, y, j+4, b5*base.I64_extend_i32_u(p-1))
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bx | (by<<16 | bz<<24 | bA<<8)
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	n = bv
	C = 0
e:
	X = l - j
	if X == 0 {
		g = n
		goto b
	}
	if n != 0 {
		t = n
		D = X
		goto d
	}
	K = X
	Y = C
	Z = j + d
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aI != 0 {
		l = K
		p = aI
		e = Y
		d = Z
		V = V + 4
		goto A
	}
	t = 0
	D = K
d:
	if t|base.B2i32(D == 0) != 0 {
		g = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 79488
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8557890
	aJ = 11
	m.StepsLeft = b - 1
	Fn16233(m, aJ, 8777808, c+16)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = aJ
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 79308
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8557890
	ab = 11
	m.StepsLeft = b - 1
	Fn16233(m, ab, 8777808, c - -64)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO == 0 {
		g = ab
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79323
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	ac = 11
	m.StepsLeft = b - 1
	Fn16233(m, ac, 8777808, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = ac
	goto b
u:
	if uint32(u) < uint32(l1+l2) {
		goto G
	}
	k = l2
H:
	ad = l1 + N
	if l4 != 0 {
		goto I
	}
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, l3, ad, k)
f:
	O = 0
k:
	P = O
	w = l2 - k
	F = 0
	af = l3 + k
	goto v
G:
	k = u - l1
	goto H
I:
	o = *(*int32)(unsafe.Add(a, uint32(L)+72))
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if aT&4 == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(aU) < uint32(aV) {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if aW == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aX = Fn16321(m, o)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	E = aX
m:
	if E != 0 {
		O = E
		goto k
	}
J:
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, ad, l3, k)
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if ae != 0 {
		O = ae
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+156))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+168))
	if uint32(a0) < uint32(aZ) {
		goto K
	}
	m.StepsLeft = b - 1
	a3 = Fn16323(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	E = a3
	goto m
K:
	m.StepsLeft = b - 1
	a1 = Fn16322(m, o)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	E = a1
	goto m
i:
	U = 0
	if Q == U {
		t = U
		D = w
		goto d
	}
	ao = U
	ap = Q
	aq = F
	goto x
w:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	aK = base.I64_extend_i32_u(i)
	aa = base.I64_div_s(b4+(aK+(base.I64_extend_i32_u(ag)^-1)), aK)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(a8) < aa<<2 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = ba
L:
	an = base.I32_wrap_i64(aa) << 2
	if an != 0 {
		goto M
	}
N:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bg = bf | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bg)
	goto i
n:
	al = *(*int32)(unsafe.Add(a, _consts[234]))
	if al == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bb = m.T0[al].(func(*base.Module, int32) int32)(m, 413)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		g = 7
		goto b
	}
O:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	R = Fn16246(m, bd, aa<<3)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if R != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
		am = R
		goto L
	}
	g = 7
	goto b
M:
	base.MemoryFill(m, am, int32(0), an)
	goto N
y:
	ar = 0
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 79396
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8557890
	as = 11
	m.StepsLeft = b - 1
	Fn16233(m, as, 8777808, c+32)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	g = as
	goto b
C:
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if au != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	av = Fn16535(m, h, p, 0, c+92)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if av != 0 {
		t = av
		D = l
		goto d
	}
	K = l
	Y = e - i
	Z = d
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = au
	K = l
	Y = e - i
	Z = d
	goto j
D:
	j = i - e
	goto E
c:
	bB = *(*int32)(unsafe.Add(a, uint32(q)+220))
	m.StepsLeft = b - 1
	aA = m.T0[bB].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, p, c+88, ar)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aA != 0 {
		n = aA
		C = e
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if l4 == 0 {
		f = z
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if bD == 1 {
		goto Q
	}
R:
	aB = *(*int32)(unsafe.Add(a, _consts[234]))
	if aB != 0 {
		goto S
	}
	r = z
T:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if bI&32 == 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(G)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+128)) = bK - 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 79468
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8557890
	aH = 11
	m.StepsLeft = b - 1
	Fn16233(m, aH, 8777808, c+48)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g = aH
	goto b
F:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	q = br
	goto c
U:
	m.StepsLeft = b - 1
	Fn16289(m, r)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto o
g:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = base.I32_rotr(aD&aE, int32(8)) | base.I32_rotr(aD, int32(24))&aE
	aF = aC + e + 4
	if l4 != 0 {
		goto V
	}
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, d, aF, j)
h:
	B = 0
p:
	I = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if s == I {
		n = B
		C = I
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if bX&32 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn16289(m, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	n = B
	C = I
	goto e
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if bF == 0 {
		f = z
		goto g
	}
	goto R
S:
	m.StepsLeft = b - 1
	bG = m.T0[aB].(func(*base.Module, int32) int32)(m, 411)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bG != 0 {
		f = W
		goto g
	}
	if W == 0 {
		goto o
	}
	r = W
	goto T
V:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bL&4 == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(bM) < uint32(bN) {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if bO == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bP = Fn16321(m, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	H = bP
r:
	if H != 0 {
		B = H
		goto p
	}
X:
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, aF, d, j)
	goto h
q:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if aG != 0 {
		B = aG
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)+156))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+168))
	if uint32(bS) < uint32(bR) {
		goto Y
	}
	m.StepsLeft = b - 1
	bV = Fn16323(m, f)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	H = bV
	goto r
Y:
	m.StepsLeft = b - 1
	bT = Fn16322(m, f)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	H = bT
	goto r
W:
	J = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = bZ - 1
	n = B
	C = I
	goto e
}
func Fn16443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, v, K, L, N, O, n, o, ay, az, P, Q, R, S, T int32
	var U, V, p, aA, aB, w, x, y, W, aC, aD, X, Y, e, q, h int32
	var z, aE, aF, aG, r, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, Z, aa, A, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, ab int32
	var s, ac, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, ad, bg int32
	var bh, bi, t, bj, bk, bl, bm, bn, B, bo, bp, bq, C, br, bs, ae int32
	var bt, c, bu, i, af, D, ag, bv, j, bw, ah, bx, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, ai, bJ, aj, ak, al, am, k, d int32
	var an, bK, bL, f, ao, l, F, ap, aq, bM, bN, bO, g, ar, u, G int32
	var as, H, at int32
	var au, av, aw, ax int64
	_, _, _, _, _, _, _, _, _ = aN, aP, aY, a0, a8, ba, bp, bC, bE
	I = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 0 {
		goto i
	}
	n = I
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto k
	}
	Q = l0 + 4
	R = l0 + 8
l:
	S = 13710644
	T = *(*int32)(unsafe.Add(a, uint32(Q)))
	if T == 0 {
		e = S
		goto c
	}
	U = R
	V = T
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if n != aA {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = l1
	x = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if y == W {
		goto o
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[235]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[235]))))
	if aC != aD {
		goto f
	}
p:
	X = 1
	w = w + X
	x = x + X
	goto n
i:
	v = l1 + 1
	K = J
	L = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = (L + K&223) * -1640531535
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O != 0 {
		v = v + 1
		K = O
		L = N
		goto q
	}
	n = N
	goto j
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = base.I32_rem_u_s(n, ay)
	P = o + az<<3
	Q = P
	R = P + 4
	goto l
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q != 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
t:
	as = 0
u:
	m.StepsLeft = b
	return as
v:
	e = S
	goto c
f:
	Y = V - 1
	if Y != 0 {
		U = p
		V = Y
		goto m
	}
	goto v
o:
	if y != 0 {
		goto p
	}
	e = p
	goto c
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	m.StepsLeft = b
	return at
r:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
		m.StepsLeft = b
		return q
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
z:
	if h != 0 {
		goto A
	}
B:
	if o != 0 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, _consts[236]))
	if aJ != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, _consts[237]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = aT - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	if Z != 0 {
		as = q
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto G
	}
H:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	if aa != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	m.StepsLeft = b
	return q
y:
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	goto B
C:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = base.I32_rem_u_s(aE, aF)
	r = o + aG<<3
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e == aH {
		goto K
	}
L:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aI - 1
	goto D
K:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	goto L
E:
	aK = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		aN = 13710252
		aO = *(*int32)(unsafe.Add(a, _consts[238]))
		*(*int32)(unsafe.Add(a, _consts[238])) = aO - aL
		aP = 13710288
		aQ = *(*int32)(unsafe.Add(a, _consts[239]))
		*(*int32)(unsafe.Add(a, _consts[239])) = aQ - 1
		goto F
	}
a:
	m.StepsLeft = b
	return 0
G:
	aU = *(*int32)(unsafe.Add(a, _consts[236]))
	if aU != 0 {
		goto M
	}
N:
	a2 = *(*int32)(unsafe.Add(a, _consts[237]))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto H
M:
	aV = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 13710252
	aZ = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, _consts[238])) = aZ - aW
	a0 = 13710288
	a1 = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, _consts[239])) = a1 - 1
	goto N
I:
	s = aa
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, _consts[236]))
	if a4 != 0 {
		goto P
	}
Q:
	bc = *(*int32)(unsafe.Add(a, _consts[237]))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ac != 0 {
		s = ac
		goto O
	}
	goto J
P:
	a5 = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 13710252
	a9 = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, _consts[238])) = a9 - a6
	ba = 13710288
	bb = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, _consts[239])) = bb - 1
	goto Q
s:
	be = *(*int32)(unsafe.Add(a, _consts[236]))
	if be != 0 {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	ae = m.T0[bs].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ae != 0 {
		c = ae
		goto e
	}
	m.StepsLeft = b
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = bu + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if uint32(i) < 5 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(i) <= uint32(af<<1) {
		goto b
	}
	if 1024 < uint32(i*24) {
		goto S
	}
	D = i * 3
T:
	if D == af {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[241]))
	if ag != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	j = Fn16244(m, base.I64_extend_i32_u(D<<3))
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[242]))
	if ah != 0 {
		goto W
	}
X:
	if j == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	bI = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	ai = m.T0[bI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aj = int32(uint32(ai) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	ak = ai & -8
	if ak != 0 {
		goto aa
	}
ab:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	if al == am {
		goto b
	}
	k = 0
	d = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = base.I32_rem_u_s(bK, aj)
	f = j + bL<<3
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == 0 {
		goto ad
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	if F != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
af:
	ap = d
ag:
	if an != 0 {
		k = ap
		d = an
		goto ac
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = base.I32_rem_u_s(bM, bN)
	g = aq + bO<<3
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if G != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
aj:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	goto t
R:
	bf = *(*int32)(unsafe.Add(a, _consts[243]))
	m.StepsLeft = b - 1
	ad = m.T0[bf].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[244]))
	if uint32(bh) <= 19 {
		goto ak
	}
al:
	au = *(*int64)(unsafe.Add(a, _consts[245]))
	if au <= 0 {
		goto h
	}
	av = int64(*(*uint32)(unsafe.Add(a, _consts[238])))
	aw = base.I64_extend_i32_s(ad)
	if au-aw <= av {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = 0
h:
	bi = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	t = m.T0[bi].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if t == 0 {
		goto an
	}
	bk = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[238]))
	B = bl + bn
	*(*int32)(unsafe.Add(a, _consts[238])) = B
	bo = *(*int32)(unsafe.Add(a, _consts[247]))
	if uint32(bo) < uint32(B) {
		goto ao
	}
ap:
	bp = 13710288
	bq = *(*int32)(unsafe.Add(a, _consts[239]))
	C = bq + 1
	*(*int32)(unsafe.Add(a, _consts[239])) = C
	br = *(*int32)(unsafe.Add(a, _consts[248]))
	if uint32(C) <= uint32(br) {
		c = t
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[248])) = C
	c = t
	goto e
ak:
	*(*int32)(unsafe.Add(a, _consts[244])) = 20
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[246])) = 1
	ax = *(*int64)(unsafe.Add(a, _consts[249]))
	if base.B2i32(ax == 0)|base.B2i32(av < ax-aw) != 0 {
		goto h
	}
	m.StepsLeft = b
	return l2
an:
	m.StepsLeft = b
	return l2
ao:
	*(*int32)(unsafe.Add(a, _consts[247])) = B
	goto ap
S:
	D = 128
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto X
Y:
	by = *(*int32)(unsafe.Add(a, _consts[236]))
	if by != 0 {
		goto aq
	}
ar:
	bG = *(*int32)(unsafe.Add(a, _consts[237]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto Z
aq:
	bz = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 13710252
	bD = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, _consts[238])) = bD - bA
	bE = 13710288
	bF = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, _consts[239])) = bF - 1
	goto ar
aa:
	base.MemoryFill(m, j, int32(0), ak)
	goto ab
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	ap = k
	goto ag
as:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	goto at
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	goto aj
w:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	goto x
}
func Fn16698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, j, aU, aV, aW, g, aX, aY, q, ah, ai, aZ, a0, a1, a2, a3 int32
	var k, n, E, a4, a5, aj, a6, a7, a8, a9, l, s, ak, ba, bb, K int32
	var al, L, am, bc, N, c, f, an, bd, be, F, ao, ap, bf, bg, bh int32
	var bi, bj, bk, O, aq, bl, bm, bn, bo, t, P, G, bp, ar, as, at int32
	var Q, bq, br, bs, bt, bu, R, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, au, u, v, av, aw, bL, bM, bN, bO int32
	var h, bP, bQ, S, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, ax, b7, b8, T, ay, w, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, az, aA, ck, cl, cm, x, y, cn, co, H, cp int32
	var cq, cr, d, I, J, cs, r, aB, U, aC, V, z, aD, aE, ct, aF int32
	var aG, W, cu, cv, cw, aH, aI, o, cx, cy, cz, cA, cB, cC, cD, X int32
	var Y, A, cE, Z, cF, aa, ab, aJ, aK, ac, cG, cH, ad, ae, cI, B int32
	var C, D, aL, af, aM, cJ, cK, cL, cM, aN, cN, cO, cP, cQ, i, cR int32
	var cS, e int32
	var p, cT, aO, aP, cU, cV, aQ, cW, aR, aS, ag int64
	_, _, _, _ = bz, bB, bV, bX
	aT = m.G0
	j = aT - 32
	m.G0 = j
	m.StepsLeft = b - 1
	Fn16697(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if l1 == 0 {
		goto w
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = l0 + 176
	m.StepsLeft = b - 1
	aX = Fn16699(m, aW, g)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	ai = 514
	if ah&ai != ai {
		goto k
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if aZ != 1 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	k = q
	n = a0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = n
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if E&2 == 0 {
		goto m
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if a4 != 1 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = n
	s = a5
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = s
	if l == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ak = Fn16700(m, g, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+211)))
	if bb|base.B2i32(ak <= 0) != 0 {
		goto n
	}
	K = ak - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	L = K + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(K+l+al))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[250]))))
	if bc != 0 {
		K = L
		goto y
	}
	if am == 0 {
		goto i
	}
	N = L + l
	c = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = N + c
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch an - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto z
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto b
	case 38:
		goto A
	default:
	}
	switch an - 194 {
	case 0:
		goto B
	default:
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 45:
		goto F
	}
b:
	Q = c + L
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+l))))
	if bq != 0 {
		goto G
	}
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+213)) = uint8(br)
	if 0 < Q {
		goto i
	}
n:
	m.StepsLeft = b - 1
	Fn16702(m, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+211)))
	if bt != 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if R != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	bF = Fn16263(m, 8806922, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bF
	m.StepsLeft = b - 1
	Fn16697(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if bK != 0 {
		goto K
	}
	au = 7
L:
	e = au
c:
	m.G0 = j + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
w:
	e = 0
	goto c
i:
	if l1 == 3 {
		goto M
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if uint64(cV) <= uint64(aQ+1) {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cr = 36
	*(*uint8)(unsafe.Add(a, uint32(cq+base.I32_wrap_i64(aQ)))) = uint8(cr)
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = cW + 1
	d = H
f:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(J) <= uint32(d) {
		goto O
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r+d))))
	U = int32(uint32(aB) >> 4)
	if 192 <= uint32(aB) {
		goto P
	}
	ad = 1
	ae = U
Q:
	aS = base.I64_extend_i32_u(ad) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(ae)&255)
	if uint64(aS) <= uint64(base.I64_extend_i32_u(J)) {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(aS) <= uint64(base.I64_extend_i32_u(J-cI)) {
		goto o
	}
	B = 0
	C = I
	D = r
g:
	aL = B + d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL + C
	af = 0
	aM = d + D
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if uint32(cJ&15) < 11 {
		e = af
		goto c
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if cK != 0 {
		e = af
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cM = cL & 15
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aN != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	cP = Fn16244(m, 24)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	i = cP
S:
	if i == 0 {
		goto T
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(i))) = ag
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	e = af
	goto c
k:
	if ah&1 != 0 {
		k = q
		n = 0
		goto l
	}
	m.StepsLeft = b - 1
	a1 = Fn16251(m, q, 1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = a3
	n = a1
	goto l
m:
	if E&16 != 0 {
		goto U
	}
	if E&1 != 0 {
		l = n
		s = 0
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn16357(m, k, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	l = a9
	s = a7
	goto e
U:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E&1024 == 0 {
		l = n
		s = aj
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	l = n
	s = a6 + aj
	goto e
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = 0
	goto c
V:
	t = c + 2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = N + t
	G = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if G != 226 {
		goto X
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	if bp != 128 {
		goto p
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	if ar&254 == 168 {
		goto Y
	}
p:
	t = t + 1
	goto W
B:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bo != 160 {
		goto b
	}
	c = c + 2
	goto d
C:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bm != 154 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bn != 128 {
		goto b
	}
	c = c + 3
	goto d
D:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch bk - 128 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto b
	}
E:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bi != 128 {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bj != 128 {
		goto b
	}
	c = c + 3
	goto d
F:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bg != 187 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bh != 191 {
		goto b
	}
	c = c + 3
	goto d
A:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch bd - 42 {
	case 0:
		goto ab
	default:
		goto b
	case 5:
		goto V
	}
z:
	c = c + 1
	goto d
ab:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if be == 0 {
		goto b
	}
	F = c + 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = N + F
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao-1))))
	if ap != 47 {
		goto ad
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ao-2))))
	if bf == 42 {
		c = F
		goto d
	}
ae:
	F = F + 1
	goto ac
ad:
	if ap == 0 {
		goto b
	}
	goto ae
aa:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bl != 159 {
		goto b
	}
	c = c + 3
	goto d
Z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if 0 <= base.I32_extend8_s(O) {
		goto b
	}
	if 139 <= uint32(O) {
		goto af
	}
ag:
	c = c + 3
	goto d
af:
	aq = O - 168
	if base.B2i32(7 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&131 == 0) != 0 {
		goto b
	}
	goto ag
q:
	c = at + base.B2i32(as != 0)
	goto d
Y:
	as = ar
	at = t + 2
	goto q
X:
	if base.B2i32(int32(1)<<(uint(G)%32)&9217 == 0)|base.B2i32(13 < uint32(G)) != 0 {
		goto p
	}
	as = G
	at = t
	goto q
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = Q
	goto n
H:
	e = 7
	goto c
I:
	bv = *(*int32)(unsafe.Add(a, _consts[236]))
	if bv != 0 {
		goto ah
	}
ai:
	bD = *(*int32)(unsafe.Add(a, _consts[237]))
	m.StepsLeft = b - 1
	m.T0[bD].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto J
ah:
	bw = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = 13710252
	bA = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, _consts[238])) = bA - bx
	bB = 13710288
	bC = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, _consts[239])) = bC - 1
	goto ai
K:
	au = 1
	goto L
M:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if v == u {
		e = u
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	aw = 514
	if av&aw != aw {
		goto r
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+18)))
	if bL != 1 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h = bM
aj:
	if h == 0 {
		e = u
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bP != 36 {
		goto ak
	}
	m.StepsLeft = b - 1
	b7 = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b7 & 1073741823
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b8 == 0 {
		goto al
	}
	ay = 0
	m.StepsLeft = b - 1
	w = Fn16703(m, g, ay, h+1, ay)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if 4294967291 <= uint32(w) {
		goto am
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if aA != 0 {
		goto an
	}
	cl = 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cm
	x = w
s:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		d = x
		goto f
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	aP = base.I64_extend_i32_u(y)
	if uint64(cT) <= uint64(aO+aP) {
		goto ao
	}
	if y != 0 {
		goto ap
	}
aq:
	cU = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = cU + aP
	d = x
	goto f
r:
	if av&1 != 0 {
		e = u
		goto c
	}
	m.StepsLeft = b - 1
	bN = Fn16251(m, v, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = bN
	goto aj
ak:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if S != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	m.StepsLeft = b - 1
	b1 = Fn16263(m, 8804201, j+16)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b1
	m.StepsLeft = b - 1
	Fn16697(m, l0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if b6 != 0 {
		goto at
	}
	ax = 7
au:
	e = ax
	goto c
ar:
	bR = *(*int32)(unsafe.Add(a, _consts[236]))
	if bR != 0 {
		goto av
	}
aw:
	bZ = *(*int32)(unsafe.Add(a, _consts[237]))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto as
av:
	bS = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 13710252
	bW = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, _consts[238])) = bW - bT
	bX = 13710288
	bY = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, _consts[239])) = bY - 1
	goto aw
at:
	ax = 1
	goto au
al:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	x = T
	goto s
am:
	if w == -2 {
		goto ax
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	m.StepsLeft = b - 1
	Fn16245(m, cc)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	m.StepsLeft = b - 1
	ce = Fn16263(m, 8804201, j)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = ce
	m.StepsLeft = b - 1
	Fn16697(m, l0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if cj != 0 {
		goto ay
	}
	az = 7
az:
	e = az
	goto c
ax:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = u
	goto c
ay:
	az = 1
	goto az
an:
	ck = 12
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	x = w
	goto s
ao:
	m.StepsLeft = b - 1
	Fn16704(m, l0+48, h, y)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d = x
	goto f
ap:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, co+base.I32_wrap_i64(aO), h, y)
	goto aq
N:
	m.StepsLeft = b - 1
	Fn16704(m, l0+48, 8932188, 1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = H
	goto f
O:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 0
	C = I
	D = cs
	goto g
P:
	if U == 12 {
		goto aA
	}
	V = j + 28
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch U - 13 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	aH = d + 8
	if uint32(z) <= uint32(aH) {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	o = aI + d
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if cx != 0 {
		goto h
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if cy != 0 {
		goto h
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	if cz != 0 {
		goto h
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if cA != 0 {
		aa = 0
		ab = 0
		goto t
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	X = cB<<16 | cC<<24 | cD<<8
	Y = aH + aI
	A = 9
u:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = X | cE
	aR = base.I64_extend_i32_u(A) + (base.I64_extend_i32_u(Z) + base.I64_extend_i32_u(d))
	if uint64(aR) <= uint64(base.I64_extend_i32_u(z)) {
		aa = A
		ab = Z
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if uint64(base.I64_extend_i32_u(z-cF)) < uint64(aR) {
		goto j
	}
	aa = A
	ab = Z
t:
	*(*int32)(unsafe.Add(a, uint32(V))) = ab
	ac = aa
v:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	B = ac
	C = cG
	D = r
	goto g
aD:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aC+r))))
	ad = 2
	ae = cH
	goto Q
aA:
	aC = d + 1
	if uint32(aC) < uint32(J) {
		goto aD
	}
	B = 0
	C = I
	D = r
	goto g
h:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	ac = aK
	goto v
j:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ
	ac = aJ
	goto v
aC:
	aF = d + 4
	if uint32(z) <= uint32(aF) {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	W = aG + d
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	X = cu<<16 | cv<<24 | cw<<8
	Y = aF + aG
	A = 5
	goto u
aB:
	aD = d + 2
	if uint32(z) <= uint32(aD) {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d+aE+1))))
	X = ct << 8
	Y = aD + aE
	A = 3
	goto u
o:
	B = ad
	C = ae & 255
	D = r
	goto g
R:
	m.StepsLeft = b - 1
	cN = Fn16258(m, aN, 24)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	i = cN
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	e = 7
	goto c
}
func Fn16797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, p, c, bf, bg, ac, bh, ad, bi, bj, ae, af, bk, C, ag, D int32
	var E, bl, bm, bn, ah, bo, ai, bp, bq, br, bs, bt, bu, F, bv, aj int32
	var bw, bx, ak, by, bz, bA, al, bB, bC, am, bD, bE, bF, bG, bH, q int32
	var e, an, r, d, bI, ao, G, bJ, s, t, u, ap, aq, bK, ar, as int32
	var at, bL, au, av, bM, n, aw, ax, v, bN, H, I, J, ay, bO, bP int32
	var az, w, K, aA, bQ, bR, aB, aC, L, aD, aE, aF, N, aG, bS, bT int32
	var aH, aI, aJ, aK, aL, aM, aN, x, bU, bV, O, P, Q, aO, bW, bX int32
	var aP, aQ, R, aR, aS, o, aT, aU, bY, bZ, aV, S, aW, b0, f, aX int32
	var g, aY, T, b1, b2, b3, U, b4, b5, b6, b7, b8, aZ, b9, ca, cb int32
	var a0, cc, h, V, cd, a1, ce, cf, cg, y, z, ch, a2, ci, cj, a3 int32
	var W, a4, ck, i, a5, j, a6, X, cl, cm, cn, Y, co, cp, cq, cr int32
	var cs, a7, ct, cu, cv, a8, cw, k, Z, cx, a9, cy, cz, cA, A, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, ba, cT, cU, cV, bb, cW, l, aa, cX, ab, cY, cZ, c0, B, c1 int32
	var bc, c2 int32
	var bd int64
	_, _, _, _, _, _, _ = b1, ce, cl, cy, cM, cO, cY
	be = m.G0
	p = be - 16
	m.G0 = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if bf != 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(bh)
	ad = l0 + 4
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+78)))
	if bj&1 == 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 2 <= C {
		goto r
	}
s:
	if bi&1 == 0 {
		goto t
	}
u:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if bq == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = br | 16
h:
	if l1 == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bx != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ak = Fn16810(m, c, l1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if 0 <= ak {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bA != 0 {
		goto i
	}
	q = l1
	e = 0
j:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	d = Fn16258(m, c, base.I64_extend_i32_u(r)+1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if r != 0 {
		goto x
	}
y:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(ao)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(G)+uint32(_consts[251]))))
	if bJ < ao {
		goto z
	}
A:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if au < av {
		goto B
	}
C:
	o = 0
D:
	if o != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	z = Fn16392(m, l0, 0, d, e)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if a2 == 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	a3 = -1
	W = cj + 12
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 + 1
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if a2 != ck {
		a3 = a4
		W = W + 16
		goto G
	}
	i = a4
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a5 != 0 {
		goto I
	}
	j = l0
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	X = int32(1) << (uint(i) % 32)
	if a6&X != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = int32(int64(X) | int64(a6))
	if i != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	cl = Fn16312(m, j)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
k:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = int32(int64(cn) | int64(X))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y + 3
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn16961(m, l0, i, Y, co, 8602348)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn16962(m, l0, z, 0, Y, cq+1, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 == 0 {
		goto K
	}
	k = a7
L:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+108))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if cx <= Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = Z + 1
	cA = *(*int32)(unsafe.Add(a, uint32(k)+104))
	A = cA + Z*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A))) = 155
c:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(cB) <= uint32(d) {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(cC) <= uint32(d) {
		goto N
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(cE) {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
b:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if cS != 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ba == 0 {
		goto O
	}
	l = ba
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+108))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if cX <= aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = aa + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+104))
	B = c0 + aa*20
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(B)+1)) = bd
	c1 = 170
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(c1)
	*(*int64)(unsafe.Add(a, uint32(B)+9)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
d:
	m.G0 = p + 16
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bc
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c2 + 1
	goto d
p:
	ae = 0
	m.StepsLeft = b - 1
	af = Fn16403(m, c, ae, ad, ae)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if af != 0 {
		bc = af
		goto m
	}
	goto q
a:
	m.StepsLeft = b
	return
r:
	ag = 4
	D = C + 1
	E = C<<(uint(ag)%32) - ag
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+E)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+78)))
	if bn&1 == 0 {
		goto S
	}
T:
	ai = D - 1
	if 2 < uint32(ai) {
		D = ai
		E = E - 16
		goto R
	}
	goto s
S:
	m.StepsLeft = b - 1
	ah = Fn16403(m, c, D-2, ad, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if ah != 0 {
		bc = ah
		goto m
	}
	goto T
t:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp & -2
	goto u
v:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bs <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16960(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bu < 3 {
		goto b
	}
	F = 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16960(m, l0, F)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = F + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj < bw {
		F = aj
		goto U
	}
	goto b
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(al)+201)))
	if bB != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	am = Fn16810(m, al, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if am < 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bF == 0 {
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+am<<4)))
	q = l2
	e = bH
	goto j
w:
	m.StepsLeft = b - 1
	Fn16960(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
V:
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8655226, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8788150, p)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
X:
	q = l2
	e = 0
	goto j
x:
	base.MemoryCopy(m, d, an, r)
	goto y
z:
	if G == 91 {
		goto Y
	}
	s = G
Z:
	t = d
	u = 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
	if s == ap {
		goto ab
	}
	ar = ap
	as = u
ac:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ar)
	at = 1
	t = t + at
	u = as + at
	goto aa
Y:
	s = 93
	goto Z
ad:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bL)
	goto A
ab:
	aq = u + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aq))))
	if s != bK {
		goto ad
	}
	ar = s
	as = aq
	goto ac
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = au
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(uint32(n) < 2)
	ax = bM + (n^aw)<<4
	v = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if e == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	H = bN
	I = e
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J == ay {
		goto ag
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[235]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[235]))))
	if bO != bP {
		goto ah
	}
ai:
	az = 1
	H = H + az
	I = I + az
	goto af
f:
	aS = n + 1
	if aS != av {
		n = aS
		goto ae
	}
	goto C
e:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 0 {
		goto aj
	}
	aC = aB
	L = d + 1
	aD = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = (aD + aC&223) * -1640531535
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF != 0 {
		aC = aF
		L = L + 1
		aD = aE
		goto ak
	}
	N = aE
al:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if aG != 0 {
		goto am
	}
	aI = v + 28
	aJ = v + 32
an:
	aK = 13710644
	aL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aL == 0 {
		R = aK
		goto g
	}
	aM = aJ
	aN = aL
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if N != bU {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	O = bV
	P = d
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == aO {
		goto aq
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[235]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[235]))))
	if bW != bX {
		goto n
	}
ar:
	aP = 1
	O = O + aP
	P = P + aP
	goto ap
ah:
	if aw != n {
		goto f
	}
	w = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[252]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+e))))
	if K == aA {
		goto at
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[235]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[235]))))
	if bQ != bR {
		goto f
	}
au:
	w = w + 1
	goto as
ag:
	if J != 0 {
		goto ai
	}
	goto e
at:
	if K != 0 {
		goto au
	}
	goto e
aj:
	N = 0
	goto al
am:
	bS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bT = base.I32_rem_u_s(N, bS)
	aH = aG + bT<<3
	aI = aH
	aJ = aH + 4
	goto an
g:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aR != 0 {
		o = aR
		goto D
	}
	goto f
av:
	R = aK
	goto g
n:
	aQ = aN - 1
	if aQ != 0 {
		aM = x
		aN = aQ
		goto ao
	}
	goto av
aq:
	if Q != 0 {
		goto ar
	}
	R = x
	goto g
E:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+60))
	if aU == 0 {
		goto aw
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	aV = -1
	S = bZ + 12
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if aU != b0 {
		aV = aW
		S = S + 16
		goto ax
	}
	f = aW
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aX != 0 {
		goto az
	}
	g = l0
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+92))
	T = int32(1) << (uint(f) % 32)
	if aY&T != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = int32(int64(T) | int64(aY))
	if f != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	b1 = Fn16312(m, g)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = int32(int64(b3) | int64(T))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = U + 3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn16961(m, l0, f, U, b4, 8412043)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn16962(m, l0, aT, o, U, b6+1, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aZ == 0 {
		goto aB
	}
	h = aZ
aC:
	V = *(*int32)(unsafe.Add(a, uint32(h)+108))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if cd <= V {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = V + 1
	cg = *(*int32)(unsafe.Add(a, uint32(h)+104))
	y = cg + V*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y))) = 155
	goto c
aw:
	f = -32768
	goto ay
az:
	g = aX
	goto aA
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b9 == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	a0 = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	h = a0
	goto aC
aE:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cb = ca | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cb)
	goto aF
aD:
	a1 = 0
	m.StepsLeft = b - 1
	ce = Fn16410(m, h, 155, f, a1, a1)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
F:
	i = -32768
	goto H
I:
	j = a5
	goto J
K:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ct == 0 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	a8 = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if a8 == 0 {
		goto c
	}
	k = a8
	goto L
aG:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cv = cu | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cv)
	goto aH
M:
	a9 = 0
	m.StepsLeft = b - 1
	cy = Fn16410(m, k, 155, i, a9, a9)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
l:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if cG != 0 {
		goto aI
	}
	cI = *(*int32)(unsafe.Add(a, _consts[236]))
	if cI != 0 {
		goto aJ
	}
aK:
	cQ = *(*int32)(unsafe.Add(a, _consts[237]))
	m.StepsLeft = b - 1
	m.T0[cQ].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
N:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto b
aI:
	m.StepsLeft = b - 1
	Fn16238(m, c, d)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
aJ:
	cJ = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = 13710252
	cN = *(*int32)(unsafe.Add(a, _consts[238]))
	*(*int32)(unsafe.Add(a, _consts[238])) = cN - cK
	cO = 13710288
	cP = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, _consts[239])) = cP - 1
	goto aK
O:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cT == 0 {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	bb = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if bb == 0 {
		goto d
	}
	l = bb
	goto P
aL:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cV = cU | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cV)
	goto aM
Q:
	ab = 0
	m.StepsLeft = b - 1
	cY = Fn16410(m, l, 170, ab, ab, ab)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, e, D, f, o, E, F, G, p, H, g, I, h, q, J int32
	var K, L, r, N, i, O, j, s, P, Q, R, t, S, T, U, V int32
	var W, X, Y, u, v, n, d, w, Z, aa, ab, ac, x, k, ad, l int32
	var y, ae, af, ag, z, ah, A, B, ai int32
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = C + 1
	c = l1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if e == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	if D <= 0 {
		goto c
	}
	f = e + 8
	o = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	F = Fn17037(m, l0, E)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = F
	p = o + 1
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	if p < H {
		f = f + 16
		o = p
		goto j
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if g == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	if I <= 0 {
		goto d
	}
	h = g + 8
	q = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	K = Fn17037(m, l0, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = K
	r = q + 1
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	if r < N {
		h = h + 16
		q = r
		goto k
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(b, uint32(i)))
	if O <= 0 {
		goto e
	}
	j = i + 8
	s = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Q = Fn17037(m, l0, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = Q
	t = s + 1
	S = *(*int32)(unsafe.Add(b, uint32(i)))
	if t < S {
		j = j + 16
		s = t
		goto l
	}
e:
	T = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	U = Fn17037(m, l0, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = U
	W = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	X = Fn17037(m, l0, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = X
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if 0 < v {
		goto m
	}
n:
	if l2 != 0 {
		goto o
	}
f:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = ai - 1
	goto h
a:
	m.StepsLeft = a
	return
m:
	n = v
	d = u + 8
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d)+13)))
	if w&4 != 0 {
		goto q
	}
	x = w
r:
	if x&8 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if k == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(k)))
	if ad <= 0 {
		goto b
	}
	l = k + 8
	y = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	af = Fn17037(m, l0, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = af
	z = y + 1
	ah = *(*int32)(unsafe.Add(b, uint32(k)))
	if z < ah {
		l = l + 16
		y = z
		goto s
	}
b:
	A = 1
	if A < n {
		n = n - A
		d = d + 48
		goto p
	}
	goto n
q:
	Z = *(*int32)(unsafe.Add(b, uint32(d)+44))
	aa = *(*int32)(unsafe.Add(b, uint32(Z)))
	m.StepsLeft = a - 1
	Fn16868(m, l0, aa, 1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(d)+13)))
	x = ac
	goto r
o:
	B = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if B != 0 {
		c = B
		goto i
	}
	goto f
	goto f
}
func Fn16874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, k, aw, l, ax, d, O, ay, az, aA, aB, aC, c, aD, aE, aF int32
	var e, s, aG, aH, aI, aJ, h, P, t, aK, Q, aL, aM, aN, n, R int32
	var u, S, T, U, v, V, W, X, aO, Y, Z, aa, w, ab, ac, x int32
	var aP, ad, ae, y, aQ, aR, aS, z, aT, af, aU, aV, aW, o, ag, A int32
	var aX, aY, B, aZ, a0, a1, a2, i, ah, ai, aj, a3, ak, al, f, C int32
	var a4, D, a5, am, a6, a7, a8, p, an, E, a9, ba, F, bb, bc, bd int32
	var be, j int32
	var g, G, ao, q, H, ap, aq, I, ar, r, J, as, K, at, L, au int64
	var N int64
	_, _, _, _, _, _ = aH, aL, aU, a0, a6, bc
	av = m.G0
	k = av - 16
	m.G0 = k
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		goto f
	}
	c = O
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	aE = Fn16907(m, aD, k+12, l0, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn16808(m, l0, aR, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aT <= z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = z + 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	o = aW + z*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = 13
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ag != 0 {
		goto k
	}
	A = l0
l:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A)+27)))
	aY = aX | 2
	*(*uint16)(unsafe.Add(a, uint32(A)+27)) = uint16(aY)
	B = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aZ <= B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = a2 + B*20
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ak == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = al + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	C = al + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	m.StepsLeft = b - 1
	Fn16808(m, l0, ak, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 <= D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	p = a8 + D*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = 13
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if an != 0 {
		goto p
	}
	E = l0
q:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+27)))
	ba = a9 | 2
	*(*uint16)(unsafe.Add(a, uint32(E)+27)) = uint16(ba)
	F = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bb <= F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = be + F*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j))) = 164
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ay == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	aB = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aB
	goto g
s:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aA = az | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aA)
	goto t
a:
	m.StepsLeft = b
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(aj)
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a3 | 16384
	goto b
u:
	ai = 0
	if u <= ai {
		goto b
	}
	aj = ai
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aG <= s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = aJ + s*20
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = 72
w:
	if e == 0 {
		goto x
	}
	if e < 0 {
		goto b
	}
	g = base.I64_extend_i32_u(e)
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 8 <= uint32(e) {
		goto y
	}
	if e == 1 {
		goto u
	}
	x = 40
	K = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = K << 1
	if uint64(K) < 4 {
		x = x - 10
		K = at
		goto z
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(at)&6<<1)+uint32(_consts[253]))))
	if u <= base.I32_extend16_s(x+aP-20) {
		goto b
	}
	ad = 40
	L = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = L << 1
	ae = ad - 10
	if uint64(L) < 4 {
		ad = ae
		L = au
		goto A
	}
	y = ae
	N = au
e:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&7<<1)+uint32(_consts[253]))))
	aj = y + aQ - 10
	goto d
v:
	m.StepsLeft = b - 1
	aH = Fn16410(m, c, 72, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(aK <= t) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
		aN = *(*int32)(unsafe.Add(a, uint32(c)+104))
		n = aN + t*20
		R = 0
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(n))) = 9
		goto b
	}
	Q = 0
	m.StepsLeft = b - 1
	aL = Fn16410(m, c, 9, Q, l2, Q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
y:
	S = 40
	if 256 <= uint32(e) {
		goto B
	}
	v = S
	q = g
C:
	if 16 <= uint64(q) {
		goto D
	}
	X = v
	aq = q
E:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq)&7<<1)+uint32(_consts[253]))))
	if u <= base.I32_extend16_s(X+aO-10) {
		goto b
	}
	Y = 40
	if 256 <= uint32(e) {
		goto F
	}
	w = Y
	r = g
G:
	if uint64(r) < 16 {
		y = w
		N = r
		goto e
	}
	ab = w
	J = r
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int64(uint64(J) >> 1)
	ac = ab + 10
	if 31 < uint64(J) {
		ab = ac
		J = as
		goto H
	}
	y = ac
	N = as
	goto e
B:
	T = S
	G = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int64(uint64(G) >> 4)
	U = T + 40
	if 4095 < uint64(G) {
		T = U
		G = ao
		goto I
	}
	v = U
	q = ao
	goto C
D:
	V = v
	H = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int64(uint64(H) >> 1)
	W = V + 10
	if 31 < uint64(H) {
		V = W
		H = ap
		goto J
	}
	X = W
	aq = ap
	goto E
F:
	Z = Y
	I = g
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int64(uint64(I) >> 4)
	aa = Z + 40
	if 4095 < uint64(I) {
		Z = aa
		I = ar
		goto K
	}
	w = aa
	r = ar
	goto G
i:
	af = 0
	m.StepsLeft = b - 1
	aU = Fn16410(m, c, 13, d, af, af)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto j
k:
	A = ag
	goto l
m:
	m.StepsLeft = b - 1
	a0 = Fn16410(m, c, 17, d, l2, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
n:
	am = 0
	m.StepsLeft = b - 1
	a6 = Fn16410(m, c, 13, f, am, am)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto o
p:
	E = an
	goto q
r:
	m.StepsLeft = b - 1
	bc = Fn16410(m, c, 164, d, C, f)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aA, d, c, f, s, aB, t, aC, u, K, L, N, O, v, w int32
	var aD, P, aE, aF, aG, aH, Q, R, S, T, aI, x, aJ, aK, aL, aM int32
	var aN, aO, aP, U, y, V, W, g, aQ, aR, X, z, Y, A, aS, B int32
	var Z, aT, aU, aa, aV, aW, ab, h, ac, i, ad, aX, ae, af, aY, ag int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, ah, n, ai, bb int32
	var bc, bd, be, bf, bg, bh, aj, bi, bj, bk, bl, ak, bm, C, bn, bo int32
	var bp, bq, br, bs, al, j, bt, bu, bv, bw, D, bx, by, bz, bA, e int32
	var o, bB, am, E, an, bC, F, bD, ao, bE, bF, bG, p, ap, aq, ar int32
	var q, bH, bI, bJ, bK, bL, as, at, G, bM, au, bN, bO, bP, r, av int32
	var aw, ax, bQ, H, bR, bS, bT, bU, k, ay, I, bV, az, J, bW int32
	_, _, _, _ = by, bE, bN, bS
	l = 0
	aA = m.G0
	d = aA - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if base.B2i32(l1 == l)|base.B2i32(c == l) != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch f - 19 {
	case 0:
		goto k
	default:
		as = l3
	case 24, 25:
		goto l
	case 26, 27:
		goto m
	case 30:
		goto n
	case 31:
		goto o
	case 32, 33:
		goto p
	case 34, 35, 36, 37, 38, 39:
		h = l3
		ac = f
		goto f
	case 156:
		goto q
	}
r:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at&268435457 == 268435456 {
		goto s
	}
	if at&536870913 == 536870912 {
		goto b
	}
	aw = base.B2i32(as != 0)
	m.StepsLeft = b - 1
	ax = Fn16981(m, l0, l1, d+12)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bR <= H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = H + 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	k = bU + H*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(k))) = 16
b:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay == 0 {
		goto g
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(I) {
		goto g
	}
	bV = I + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(l0+I<<2)+132)) = ay
g:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(J) {
		goto c
	}
	bW = J + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l0+J<<2)+132)) = az
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = E
	if l3 != 0 {
		goto u
	}
	an = E
v:
	m.StepsLeft = b - 1
	Fn16986(m, l0, l1, E, an)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bD <= F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = F + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	p = bG + F*20
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(p))) = 9
x:
	aq = 0
	ar = aq - am
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+64))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bH+bI < aq {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(bK+ar<<2))) = bL
	goto b
n:
	m.StepsLeft = b - 1
	Fn16987(m, l0, l1, l2, 10805, l3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
p:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	C = Fn16981(m, l0, bm, d+12)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bo == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+83)))
	if bq == 0 {
		goto z
	}
	j = 13710664
A:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bt != C {
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bu != 95 {
		goto d
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	bw = bv | 128
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(bw)
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bx <= D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = bA + D*20
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(o)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(o)
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 176 {
		goto C
	}
	ae = ad
D:
	af = ae & 255
	if af != 177 {
		goto E
	}
	ag = i
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1 < a0 {
		as = h
		goto r
	}
G:
	if h == 128 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a1&4194304 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	a2 = Fn16983(m, l0, l1, d+4, d, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = a4
	n = a2
	ai = a5
H:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn16982(m, l0, bb, bc, ac, ah, ai, l2, h, int32(uint32(bd)>>10)&1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	if h != 0 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+83)))
	if bk != 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = bl + n*20
K:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bi
	goto b
m:
	if f == 45 {
		goto L
	}
	ab = 53
M:
	h = 128
	ac = ab
	goto f
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if V&532480 == 0 {
		A = y
		goto i
	}
	W = V
	g = y
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W&524288 != 0 {
		goto O
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aR != 114 {
		A = g
		goto i
	}
	X = g + 12
P:
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Y&532480 != 0 {
		W = Y
		g = z
		goto N
	}
	A = z
i:
	aS = base.B2i32(U == 46)
	if U == 46 {
		goto Q
	}
	B = 0
R:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	aa = 0
	if aS^base.B2i32(aU != aa) == aa {
		goto S
	}
	m.StepsLeft = b - 1
	Fn16890(m, l0, Z, l2, B)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn16890(m, l0, aO, l2, l3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((s-43)&255) {
		v = l1
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = Fn16991(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	u = Fn16991(m, aC)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if K&268435457 != 268435456 {
		goto T
	}
U:
	if s == 44 {
		goto V
	}
	N = u
W:
	w = N
X:
	if l1 != w {
		goto Y
	}
	P = l1 + 12
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+6)))
	if aF&64 == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+6)))
	if aH&64 != 0 {
		goto j
	}
	Q = P
	R = l1 + 16
Z:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if f == 44 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn16955(m, l0, T, l2, l3)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16955(m, l0, S, l2, l3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	w = v
	goto X
ab:
	if base.B2i32(K&536870913 != 536870912)&base.B2i32(L&268435457 != 268435456) != 0 {
		v = l1
		goto e
	}
	if s == 44 {
		goto ac
	}
	O = t
ad:
	v = O
	goto e
T:
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if L&536870913 != 536870912 {
		goto ab
	}
	goto U
V:
	N = t
	goto W
ac:
	O = u
	goto ad
Y:
	m.StepsLeft = b - 1
	Fn16955(m, l0, w, l2, l3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	Q = l1 + 16
	R = P
	goto Z
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = aI - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	m.StepsLeft = b - 1
	Fn16890(m, l0, T, x, l3^16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16955(m, l0, S, l2, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16877(m, c, x)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = aQ + 8
	goto P
Q:
	B = 16
	goto R
S:
	m.StepsLeft = b - 1
	Fn16955(m, l0, Z, l2, B)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
L:
	ab = 54
	goto M
C:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ae = aX
	goto D
E:
	if af != 139 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ag = aY
	goto F
h:
	m.StepsLeft = b - 1
	a6 = Fn16981(m, l0, i, d+12)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a9 = Fn16981(m, l0, a8, d+8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ah = a6
	n = 0
	ai = a9
	goto H
I:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+83)))
	if bg != 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aj = bh + n*20
af:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l2
	goto b
ae:
	aj = 13710664
	goto af
J:
	ak = 13710664
	goto K
z:
	br = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	al = 20
	j = br + bs*al - al
	goto A
B:
	m.StepsLeft = b - 1
	by = Fn16410(m, c, f, C, l2, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
u:
	an = l2
	goto v
w:
	ao = 0
	m.StepsLeft = b - 1
	bE = Fn16410(m, c, 9, ao, l2, ao)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn16954(m, q, c, ar)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(bM <= G) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = G + 1
		bP = *(*int32)(unsafe.Add(a, uint32(c)+104))
		r = bP + G*20
		av = 0
		*(*int32)(unsafe.Add(a, uint32(r)+16)) = av
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = av
		*(*int32)(unsafe.Add(a, uint32(r)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(r))) = 9
		goto b
	}
	au = 0
	m.StepsLeft = b - 1
	bN = Fn16410(m, c, 9, au, l2, au)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	bS = Fn16410(m, c, 16, ax, l2, aw)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, d, c, J, ao, ap, aq, K, w, ar, as, L, N, f, x int32
	var at, O, P, au, Q, av, aw, y, ax, ay, az, aA, aB, aC, aD, aE int32
	var n, aF, R, aG, aH, aI, z, S, e, aJ, aK, aL, aM, aN, aO, T int32
	var k, U, aP, aQ, V, A, W, B, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, C, a1, X, a2, a3, Y, a4, a5, i, a6, a7, o, D, g int32
	var Z, E, a8, aa, F, ab, a9, ac, ad, ba, bb, ae, bc, bd, be, bf int32
	var af, ag, bg, bh, bi, bj, G, bk, ah, bl, bm, h, bn, bo, bp, bq int32
	var br, bs, l, bt, bu, bv, ai, p, bw, bx, by, aj, bz, bA, q, bB int32
	var bC, bD, r, bE, ak, s, bF, bG, bH, al, bI, t, bJ, am, u, bK int32
	var bL, bM, an, bN, v int32
	var j int64
	H = 0
	I = m.G0
	d = I + -64
	m.G0 = d
	if l1 == H {
		v = H
		goto e
	}
	c = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J&3 == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao != ap {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K != 179 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bd != be {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bf == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bj
	h = c + 4
c:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	bo = Fn17037(m, l0, bn)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	br = Fn17037(m, l0, bq)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bt&16 != 0 {
		goto p
	}
	if l == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if bv <= 0 {
		goto d
	}
	ai = 0
	p = l + 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	bx = Fn17037(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	aj = ai + 1
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj < bz {
		ai = aj
		p = p + 16
		goto q
	}
d:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if bA&1 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	bC = Fn17037(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = bC
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if bE <= 0 {
		goto i
	}
	ak = 0
	s = r + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	bG = Fn17037(m, l0, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	al = ak + 1
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if al < bI {
		ak = al
		s = s + 16
		goto r
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if t == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if bJ <= 0 {
		goto b
	}
	am = 0
	u = t + 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	bL = Fn17037(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	an = am + 1
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if an < bN {
		am = an
		u = u + 16
		goto s
	}
b:
	v = c
e:
	m.G0 = d - -64
	m.StepsLeft = b
	return v
h:
	h = c + 4
	goto c
t:
	G = c + 4
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bk == 0 {
		h = G
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah < bl {
		h = G
		goto c
	}
	bm = ah - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bm)
	h = G
	goto c
n:
	switch K - 168 {
	case 0:
	case 1:
		goto t
	default:
		goto h
	}
	w = c + 4
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J&32|base.B2i32(ar != as) != 0 {
		h = w
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		h = w
		goto c
	}
	N = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	f = *(*int32)(unsafe.Add(a, uint32(L+N<<4+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x == 176 {
		goto u
	}
	O = x
v:
	P = O & 255
	if P != 177 {
		goto w
	}
	Q = f
x:
	av = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw < 2 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if ax&16 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn16295(m, y, 8733457, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aF == 0 {
		z = f
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 168 {
		goto z
	}
A:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	aH = 65437
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	aI = 179
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 262144
	z = I + -56
k:
	S = 0
	m.StepsLeft = b - 1
	e = Fn16828(m, n, z, S, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+83)))
	if aK != 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM != 0 {
		goto C
	}
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aO == 171 {
		goto E
	}
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aW = Fn16431(m, aV, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+N<<4+8)))
	m.StepsLeft = b - 1
	C = Fn16431(m, aY, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if aW == C {
		goto G
	}
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto I
	}
	Y = 12232624
J:
	m.StepsLeft = b - 1
	a4 = Fn17021(m, a2, e, Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = a4
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a6 & -513
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	o = a7 & 3
	if o != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn16239(m, n, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	v = i
	goto e
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	O = at
	goto v
w:
	if P != 139 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Q = au
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	m.StepsLeft = b - 1
	Fn16295(m, y, 8759673, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aG == R {
		z = f
		goto k
	}
	goto A
B:
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16239(m, n, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
C:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aN | 2097152
	goto D
E:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if T&532480 == 0 {
		B = e
		goto l
	}
	k = e
	U = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U&524288 != 0 {
		goto O
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aQ != 114 {
		B = k
		goto l
	}
	V = k + 12
P:
	A = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if W&532480 != 0 {
		k = A
		U = W
		goto N
	}
	B = A
l:
	aR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	aT = 156
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(aS == 0)
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU | 2048
	goto F
O:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	V = aP + 8
	goto P
G:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(X == 114)|base.B2i32(X == 168) != 0 {
		i = e
		goto K
	}
	goto H
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = a3
	goto J
L:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i != 0 {
		goto Q
	}
R:
	goto M
Q:
	g = i
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z | o
	if Z&4096 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if E == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a8 <= 0 {
		goto f
	}
	aa = E
	F = 8
	ab = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa+F)))
	m.StepsLeft = b - 1
	Fn16900(m, a9, D, o)
	a = m.M
	b = m.StepsLeft
	ac = ab + 1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ac < ba {
		aa = ad
		F = F + 16
		ab = ac
		goto T
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn16900(m, bb, D, o)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ae != 0 {
		g = ae
		goto S
	}
	goto R
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	Fn16239(m, bh, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if af != 0 {
		c = af
		goto m
	}
	v = ag
	goto e
p:
	m.StepsLeft = b - 1
	Fn16868(m, l0, l, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn17047(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, cv, d, cw, a5, bM, bN, cx, a6, cy, a7, cz, bO, cA, n, f int32
	var V, u, o, B, C, D, v, E, F, G, H, I, J, K, cB, a8 int32
	var bP, cC, cD, bQ, bR, W, c, a9, X, bS, Y, L, bT, g, w, ba int32
	var N, Z, x, y, aa, O, ab, P, ak, cE, cF, cG, bU, cH, cI, bV int32
	var cJ, cK, cL, cM, cN, cO, cP, bb, cQ, cR, al, ac, bW, bc, bX, bd int32
	var bY, be, bf, h, bg, i, bh, j, cS, cT, q, k, l, cU, cV, r int32
	var ad, Q, bZ, bi, bj, b0, b1, b2, b3, b4, p, bk, bl, cW, cX, am int32
	var bm, b5, bn, cY, bo, b6, bp, bq, br, cZ, bs, b7, b8, b9, c0, an int32
	var ca, cb, cc, ao, ap, cd, ce, cf, c1, bt, cg, ch, ci, cj, ck, c2 int32
	var cl, c3, aq, cm, s, cn, co, bu, ar, as, bv, at, au, av, aw, ax int32
	var ay, bw, az, aA, aB, aC, aD, aE, aF, aG, aH, cp, aI, bx, e, ae int32
	var aJ, af, by, bz, bA, ag, bB, bC, bD, bE, aK, bF, c4, c5, cq, cr int32
	var ah, bG, c6, c7, c8, bH, c9, aL, aM, R, aN, aO, S, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, ai, aX, aY, aZ, cs, bI, bJ int32
	var z, T, U, da, db, dc, dd, de, t, A, df, dg, aj, dh, ct, a0 int64
	var a1, bK, bL, cu, di, a2, a3 int64
	_, _ = cY, cZ
	a4 = 0
	z = 0
	cv = m.G0
	d = cv - 608
	m.G0 = d
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	a7 = cx + cy*48
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+20)))
	if cz&16|base.B2i32(bN <= a4) != 0 {
		bI = d
		bJ = a4
		goto g
	}
	bO = 8
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	n = l0
	T = l1
	U = l2
	f = d
	V = 0
	u = a6
	o = bM
	B = a4
	C = d + 120
	D = a5
	v = cA
	E = a6 + 24
	F = d + bO
	G = d - -64
	H = bM + bN*48
	I = a7 + bO
	J = d + 130
	K = d + 128
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	if cB&2 == 0 {
		goto m
	}
	da = *(*int64)(unsafe.Add(a, uint32(u)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	db = *(*int64)(unsafe.Add(a, uint32(a8)+416))
	if da&db == 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	if cC&1 == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bP)+36))
	if cD == v {
		goto h
	}
	aM = n
	a2 = T
	a3 = U
	R = f
	aN = V
	aO = u
	S = 0
	aP = o
	aQ = B
	aR = C
	aS = D
	aT = v
	aU = E
	aV = F
	aW = G
	ai = H
	aX = I
	aY = J
	aZ = K
d:
	if S != 0 {
		bI = R
		bJ = S
		goto g
	}
	cs = aP + 48
	if uint32(cs) < uint32(ai) {
		n = aM
		T = a2
		U = a3
		f = R
		V = aN
		u = aO
		o = cs
		B = aQ
		C = aR
		D = aS
		v = aT
		E = aU
		F = aV
		G = aW
		H = ai
		I = aX
		J = aY
		K = aZ
		goto l
	}
	bI = R
	bJ = S
g:
	m.G0 = bI + 608
	m.StepsLeft = b
	return bJ
m:
	aM = n
	a2 = T
	a3 = U
	R = f
	aN = V
	aO = u
	S = 0
	aP = o
	aQ = B
	aR = C
	aS = D
	aT = v
	aU = E
	aV = F
	aW = G
	ai = H
	aX = I
	aY = J
	aZ = K
	goto d
n:
	aM = n
	a2 = T
	a3 = U
	R = f
	aN = V
	aO = u
	S = 0
	aP = o
	aQ = B
	aR = C
	aS = D
	aT = v
	aU = E
	aV = F
	aW = G
	ai = H
	aX = I
	aY = J
	aZ = K
	goto d
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	dc = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+168)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = de
	bR = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = f + 56
	if bQ <= 0 {
		goto o
	}
	W = n
	t = T
	A = U
	c = f
	a9 = V
	X = u
	bS = 0
	Y = o
	L = bR
	bT = B
	g = C
	w = D
	ba = 1
	N = v
	Z = E
	x = F
	y = G
	aa = H
	O = I
	ab = J
	P = K
	ak = bR + bQ*48
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+13)))
	if cE&4 != 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if cG != N {
		ar = W
		a0 = t
		a1 = A
		as = c
		bv = a9
		at = X
		au = bS
		av = Y
		aw = bT
		ax = g
		ay = w
		bw = ba
		az = N
		aA = Z
		aB = x
		aC = y
		aD = aa
		aE = O
		aF = ab
		aG = P
		aH = ak
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = L
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = bU
	cH = 44
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = w
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cI
	bV = c + 192
r:
	cJ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bV
	cK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+43)))
	if cL == 1 {
		goto s
	}
	m.StepsLeft = b - 1
	cO = Fn17046(m, c+168, t)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto e
	}
	bb = cO
t:
	if bb == 0 {
		goto u
	}
	al = bb
v:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+56)))
	if ac == 0 {
		goto w
	}
	if ba != 0 {
		goto x
	}
	bc = a9 & 65535
	bX = bc << 4
	if bX != 0 {
		goto y
	}
z:
	bd = 0
	if bc != 0 {
		goto A
	}
	bu = bd
B:
	ar = W
	a0 = t
	a1 = A
	as = c
	bv = bu
	at = X
	au = al
	av = Y
	aw = bu
	ax = g
	ay = w
	bw = bd
	az = N
	aA = Z
	aB = x
	aC = y
	aD = aa
	aE = O
	aF = ab
	aG = P
	aH = ak
i:
	cp = L + 48
	if uint32(cp) < uint32(aH) {
		W = ar
		t = a0
		A = a1
		c = as
		a9 = bv
		X = at
		bS = au
		Y = av
		L = cp
		bT = aw
		g = ax
		w = ay
		ba = bw
		N = az
		Z = aA
		x = aB
		y = aC
		aa = aD
		O = aE
		ab = aF
		P = aG
		ak = aH
		goto p
	}
	aI = ar
	bK = a0
	bL = a1
	bx = as
	e = at
	ae = au
	aJ = av
	af = aw
	by = ax
	bz = ay
	bA = az
	ag = aA
	bB = aB
	bC = aC
	bD = aD
	bE = aE
	aK = aF
	bF = aG
j:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aJ
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 8192
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(cq)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cq)
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = cu
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = cu
	if ae != 0 {
		aL = ae
		goto f
	}
	cr = af & 65535
	if cr == 0 {
		aL = ae
		goto f
	}
	ah = aK
	bG = 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(c6)
	di = *(*int64)(unsafe.Add(a, uint32(ah-10)))
	*(*int64)(unsafe.Add(a, uint32(e))) = di
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(ah-2))))
	c8 = c7 + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(c8)
	m.StepsLeft = b - 1
	bH = Fn17092(m, aI, e)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto e
	}
	if bH != 0 {
		aL = bH
		goto f
	}
	if uint32(bG) < uint32(cr) {
		ah = ah + 16
		bG = bG + 1
		goto C
	}
	aL = bH
f:
	aM = aI
	a2 = bK
	a3 = bL
	R = bx
	aN = af
	aO = e
	S = aL
	aP = aJ
	aQ = af
	aR = by
	aS = bz
	aT = bA
	aU = ag
	aV = bB
	aW = bC
	ai = bD
	aX = bE
	aY = aK
	aZ = bF
	goto d
o:
	aI = n
	bK = T
	bL = U
	bx = f
	e = u
	ae = 0
	aJ = o
	af = B
	by = C
	bz = D
	bA = v
	ag = E
	bB = F
	bC = G
	bD = H
	bE = I
	aK = J
	bF = K
	goto j
q:
	cF = *(*int32)(unsafe.Add(a, uint32(L)+24))
	bV = cF
	goto r
s:
	m.StepsLeft = b - 1
	cM = Fn17045(m, c+168, t, A)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN == 0 {
		bb = cM
		goto t
	}
e:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	cQ = Fn17047(m, c+168, t, A)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto e
	}
	al = cQ
	goto v
w:
	aI = W
	bK = t
	bL = A
	bx = c
	e = X
	ae = al
	aJ = Y
	af = 0
	by = g
	bz = w
	bA = N
	ag = Z
	bB = x
	bC = y
	bD = aa
	bE = O
	aK = ab
	bF = P
	goto j
x:
	bW = ac << 4
	if bW != 0 {
		goto D
	}
E:
	ar = W
	a0 = t
	a1 = A
	as = c
	bv = ac
	at = X
	au = al
	av = Y
	aw = ac
	ax = g
	ay = w
	bw = 0
	az = N
	aA = Z
	aB = x
	aC = y
	aD = aa
	aE = O
	aF = ab
	aG = P
	aH = ak
	goto i
D:
	base.MemoryCopy(m, g, y, bW)
	goto E
y:
	base.MemoryCopy(m, x, g, bX)
	goto z
A:
	bY = bd
	be = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = x + be<<4
	h = bY
	bg = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*int16)(unsafe.Add(a, uint32(bf)+8)))
	bh = y + bg<<4
	j = int32(*(*int16)(unsafe.Add(a, uint32(bh)+8)))
	if j <= i {
		goto H
	}
	if i+49 < j {
		q = j
		goto a
	}
	if i+31 < j {
		goto I
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j-i)+uint32(_consts[254]))))
	q = j + cT
a:
	df = *(*int64)(unsafe.Add(a, uint32(bh)))
	k = int32(*(*int16)(unsafe.Add(a, uint32(bf)+10)))
	l = int32(*(*int16)(unsafe.Add(a, uint32(bh)+10)))
	if l <= k {
		goto J
	}
	if k+49 < l {
		r = l
		goto b
	}
	if k+31 < l {
		goto K
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l-k)+uint32(_consts[254]))))
	r = l + cV
b:
	dg = *(*int64)(unsafe.Add(a, uint32(bf)))
	aj = df | dg
	ad = h & 65535
	if ad == 0 {
		goto k
	}
	Q = P
	bZ = h
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = Q - 8
	bj = base.I32_extend16_s(q)
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
	if bj <= b0 {
		goto M
	}
N:
	if b0 <= bj {
		goto O
	}
P:
	b1 = bZ - 1
	if b1&65535 != 0 {
		Q = Q + 16
		bZ = b1
		goto L
	}
	if uint32(ad) < 3 {
		goto k
	}
	b2 = ad - 1
	b3 = 3
	b4 = b2 & b3
	if uint32(b3) <= uint32((h-2)&65535) {
		goto Q
	}
	cb = g
	cc = 1
R:
	ao = g + cc<<4
	ap = cb
	cd = b4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*int16)(unsafe.Add(a, uint32(ap)+8)))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(ao+8))))
	c1 = base.B2i32(ce < cf)
	if ce < cf {
		goto T
	}
	bt = ap
U:
	cg = cd - 1
	if cg != 0 {
		ao = ao + 16
		ap = bt
		cd = cg
		goto S
	}
	ch = bt
	ci = ap
	cj = c1
V:
	if cj != 0 {
		goto W
	}
	ck = ci + 8
X:
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(ck))))
	if c2 <= bj {
		s = h
		goto c
	}
	aq = ch
	cm = h
Y:
	*(*uint16)(unsafe.Add(a, uint32(aq)+8)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(aq))) = aj
	*(*uint16)(unsafe.Add(a, uint32(aq)+10)) = uint16(r)
	s = cm
c:
	cn = bg + 1
	if cn != ac {
		h = s
		bg = cn
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(s)
	co = be + 1
	if co != bc {
		bY = s
		be = co
		goto F
	}
	bu = s
	goto B
H:
	if j+49 < i {
		q = i
		goto a
	}
	if !(j+31 < i) {
		cS = int32(*(*uint8)(unsafe.Add(a, uint32(i-j)+uint32(_consts[254]))))
		q = i + cS
		goto a
	}
	q = i + 1
	goto a
I:
	q = j + 1
	goto a
J:
	if l+49 < k {
		r = k
		goto b
	}
	if !(l+31 < k) {
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(k-l)+uint32(_consts[254]))))
		r = k + cU
		goto b
	}
	r = k + 1
	goto b
K:
	r = l + 1
	goto b
k:
	aq = g + ad<<4
	cm = h + 1
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(bi))) = aj
	cl = Q + 2
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(cl))))
	if c3 <= base.I32_extend16_s(r) {
		s = h
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(r)
	s = h
	goto c
M:
	dh = *(*int64)(unsafe.Add(a, uint32(bi)))
	if dh&aj == aj {
		goto Z
	}
	goto N
O:
	ct = *(*int64)(unsafe.Add(a, uint32(bi)))
	if ct&aj == ct {
		s = h
		goto c
	}
	goto P
Q:
	p = c + 112
	bk = g
	bl = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*int16)(unsafe.Add(a, uint32(bk)+8)))
	cX = int32(*(*int16)(unsafe.Add(a, uint32(p+32))))
	if cW < cX {
		goto ab
	}
	am = bk
ac:
	bm = int32(*(*int16)(unsafe.Add(a, uint32(am)+8)))
	b5 = p + 48
	bn = int32(*(*int16)(unsafe.Add(a, uint32(b5))))
	cY = base.B2i32(bm < bn)
	if bm < bn {
		goto ad
	}
	bo = am
ae:
	if bm < bn {
		goto af
	}
	b6 = am + 8
ag:
	bp = int32(*(*int16)(unsafe.Add(a, uint32(b6))))
	bq = p - -64
	br = int32(*(*int16)(unsafe.Add(a, uint32(bq))))
	cZ = base.B2i32(bp < br)
	if bp < br {
		goto ah
	}
	bs = bo
ai:
	if bp < br {
		goto aj
	}
	b7 = bo + 8
ak:
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(b7))))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(p+80))))
	c0 = base.B2i32(b8 < b9)
	if b8 < b9 {
		goto al
	}
	an = bs
am:
	ca = bl + 4
	if b2&-4 != ca {
		p = bq
		bk = an
		bl = ca
		goto aa
	}
	if b4 == 0 {
		ch = an
		ci = bs
		cj = c0
		goto V
	}
	cb = an
	cc = bl + 5
	goto R
ab:
	am = p + 24
	goto ac
ad:
	bo = p + 40
	goto ae
af:
	b6 = b5
	goto ag
ah:
	bs = p + 56
	goto ai
aj:
	b7 = bq
	goto ak
al:
	an = p + 72
	goto am
T:
	bt = ao
	goto U
W:
	ck = c + 112 + ad<<4
	goto X
}
func Fn17058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, Q, az, aA, aB, aC, aD, b, aE, R, A, aF, S, T, U, V int32
	var W, aG, X, Y, Z, aH, aI, aa, f, e, ab, r, ac, k, aJ, aK int32
	var ad, B, ae, C, g, s, aL, af, aM, aN, aO, t, ag, D, aP, ah int32
	var aQ, aR, aS, u, ai, E, aT, aU, aV, aW, l, aj, F, aX, aY, aZ int32
	var a0, n, ak, G, a1, al, a2, a3, a4, v, am, w, a5, a6, a7, an int32
	var ao, H, a8, a9, ba, bb, o, ap, h, aq, bc, bd, x, be, bf, bg int32
	var bh, p, ar, as, I, bi, bj, bk, bl, i, J, K, bm, bn, bo, bp int32
	var q, y, bq, br, bs, at, bt, bu, bv, bw, j, L, bx, au, by, bz int32
	var bA, av, bB, bC, bD, bE, aw, bF, N, bG, bH, ax, ay, z, bI, bJ int32
	var bK, bL, O, bM, P, bN int32
	_, _, _, _, _, _, _, _, _ = aQ, aU, aY, a2, a9, bc, bj, bn, bu
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto h
	}
	b = Q
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if A == 0 {
		goto j
	}
	T = A - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(T)
	U = T & 255
	V = *(*int32)(unsafe.Add(a, uint32(d+U<<2)+132))
	if U != 0 {
		goto k
	}
	W = V
l:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	X = aG + 1
	aa = X
	f = W
	e = X
m:
	ab = 1
	r = aa + ab
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(d)+64))
	k = ac - ab
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	m.StepsLeft = c - 1
	Fn17102(m, l0, l2, f)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17102(m, l0, l4, e)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if l1 == 55 {
		goto n
	}
	ad = 58
o:
	if l1 == 58 {
		goto p
	}
	B = ad
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	C = ae & 1
	if C != 0 {
		goto r
	}
	g = l1
s:
	if ae&2 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aL <= s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = aO + s*20
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(t))) = 52
	ag = s
u:
	switch g - 55 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	case 3:
		goto x
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 <= G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = a4 + G*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(v))) = 9
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+83)))
	if a6 != 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = a7 + ag*20
B:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = w
	if g == 58 {
		goto C
	}
	ao = l5
D:
	if g == 55 {
		goto E
	}
	H = ao
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 <= w {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = bb + w*20
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o))) = 51
d:
	if C != 0 {
		goto H
	}
	h = f
I:
	aq = 0
	m.StepsLeft = c - 1
	bc = Fn16806(m, b, 118, aq, r, aq, 8993003, -1)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be <= x {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x + 1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = bh + x*20
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p))) = 58
	as = x
K:
	if C == 0 {
		goto L
	}
	if B&58 != 56 {
		goto c
	}
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi <= I {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = bl + I*20
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(J)
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm <= K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K + 1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bp + K*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = 107
P:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+83)))
	if br != 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = bs + as*20
R:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = y
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt <= y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = bw + y*20
	L = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(L)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(L)
T:
	bx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	m.StepsLeft = c - 1
	au = Fn16431(m, d, bx)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if au == 0 {
		goto U
	}
	av = au
V:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+83)))
	if bC == 0 {
		goto W
	}
X:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < N {
		goto Y
	}
Z:
	ax = 0
	ay = ax - ac
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(z)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if bI+bJ < ax {
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)+72))
	*(*int32)(unsafe.Add(a, uint32(bL+ay<<2))) = N
e:
	if f == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(O) {
		goto f
	}
	bM = O + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(d+O<<2)+132)) = f
f:
	if e == 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(P) {
		goto g
	}
	bN = P + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(d+P<<2)+132)) = e
g:
	m.StepsLeft = c
	return
h:
	az = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if az == 0 {
		goto ab
	}
ac:
	m.StepsLeft = c - 1
	aC = Fn16397(m, d)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b = aC
	goto i
ab:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	aB = aA | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(aB)
	goto ac
a:
	m.StepsLeft = c
	return
k:
	Y = 2
	Z = A - Y
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(Z)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aI = *(*int32)(unsafe.Add(a, uint32(d+Z&255<<(uint(Y)%32))+132))
	aa = aH
	f = V
	e = aI
	goto m
j:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	S = aF + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = S
	W = S
	goto l
n:
	ad = 57
	goto o
p:
	B = 56
	goto q
r:
	g = B
	goto s
t:
	af = 0
	m.StepsLeft = c - 1
	aM = Fn16410(m, b, 52, f, af, af)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ag = aM
	goto u
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX <= F {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = a0 + F*20
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = 51
	goto b
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aT <= E {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = aW + E*20
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l))) = 52
	goto b
x:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(aP <= D) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
		aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
		u = aS + D*20
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(u)+16)) = ai
		*(*int32)(unsafe.Add(a, uint32(u)+12)) = ai
		*(*int32)(unsafe.Add(a, uint32(u)+8)) = l5
		*(*int64)(unsafe.Add(a, uint32(u))) = 9
		goto b
	}
	ah = 0
	m.StepsLeft = c - 1
	aQ = Fn16410(m, b, 9, ah, l5, ah)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
ae:
	m.StepsLeft = c - 1
	aU = Fn16410(m, b, 52, e, l5, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
ad:
	m.StepsLeft = c - 1
	aY = Fn16410(m, b, 51, e, l5, 0)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
y:
	al = 0
	m.StepsLeft = c - 1
	a2 = Fn16410(m, b, 9, al, k, al)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto z
A:
	an = 13710664
	goto B
C:
	ao = k
	goto D
E:
	H = k
	goto F
G:
	m.StepsLeft = c - 1
	a9 = Fn16410(m, b, 51, e, H, 0)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
H:
	h = e
	goto I
J:
	m.StepsLeft = c - 1
	bf = Fn16410(m, b, 58, r, 0, h)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = bf
	goto K
L:
	if l1&62 != 56 {
		goto M
	}
	goto c
N:
	m.StepsLeft = c - 1
	bj = Fn16410(m, b, g, e, l5, f)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
O:
	m.StepsLeft = c - 1
	bn = Fn16410(m, b, 107, l3, h, h)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto P
Q:
	at = 13710664
	goto R
S:
	m.StepsLeft = c - 1
	bu = Fn16410(m, b, g, e, l5, f)
	a = m.M
	c = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto T
U:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	av = bA
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = bD + bE*20
	*(*int32)(unsafe.Add(a, uint32(aw-4))) = av
	bF = 254
	*(*uint8)(unsafe.Add(a, uint32(aw-19))) = uint8(bF)
	goto X
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bH = 128
	*(*uint16)(unsafe.Add(a, uint32(bG+N*20-18))) = uint16(bH)
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn16954(m, z, b, ay)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn17295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, aX, aY, aZ, a0, a1, a2, a3, W, X, a4, o, a5 int32
	var x, y, a6, z, p, Y, Z, A, q, B, C, aa, ab, D, ac, ad int32
	var ae, af, ag, ah, a7, ai, a8, a9, ba, aj, ak, al, i, bb, am, bc int32
	var bd, be, bf, bg, an, ao, ap, bh, E, aq, bi, bj, bk, bl, f, bm int32
	var r, s, c, j, ar, as, bn, bo, bp, at, bq, au, br, bs, bt, bu int32
	var bv, F, bw, bx, av, g, aw, G, by, ax, bz, H, I, bA, bB, bC int32
	var bD, t, bE, bF, ay, az, bG, h, J, bH, bI, aA, bJ, aB, bK, bL int32
	var bM, K, bN, aC, bO, bP, aD, bQ, bR, aE, aF, bS, u, aG, aH, bT int32
	var aI, aJ, bU, aK, v, bV, L, bW, bX, bY, bZ, b0, aL, N, b1, b2 int32
	var aM, aN, b3, O, P, aO, b4, b5, b6, b7, b8, b9, Q, aP, aQ, ca int32
	var k, aR, cb, aS, cc, l, aT, cd, ce, R, cf, cg, ch, ci, n, aU int32
	var cj, ck, cl, cm, aV, S, cn, co, cp, cq, cr, cs, ct, e int32
	var w, aW, cu int64
	T = 1
	if l2 != 2 {
		e = T
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U&4 != 0 {
		goto o
	}
	if U&2 != 0 {
		goto h
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aY&1 == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn16287(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	a2 = a1 | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a2)
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if a3 == 0 {
		e = T
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if W == -1 {
		goto p
	}
	i = W
q:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	switch bb {
	case 0:
		goto r
	case 1, 5:
		goto s
	default:
	case 3:
		goto t
	case 4:
		e = 0
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aM == 10 {
		goto u
	}
	O = l1
	P = aM
v:
	if P != 6 {
		goto w
	}
	Q = i
x:
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = aP + 16
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	aR = Fn16385(m, k, Q)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aR == 0 {
		goto y
	}
	aV = aR
z:
	S = aV
i:
	if S == 0 {
		e = 1
		goto b
	}
A:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn17301(m, cn, l0, 8765165, 223)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
c:
	e = 0
b:
	m.StepsLeft = b
	return e
o:
	V = 0
	m.StepsLeft = b - 1
	Fn4505(m, V, 8622643, V)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = a4 + 16
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	a5 = Fn18585(m, o)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if x == 0 {
		goto d
	}
	y = a5 & 1073741823
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = 2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = x + z<<2
	Y = p + 8
	if y == 0 {
		goto C
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == 0 {
		goto D
	}
	A = p + 9
	q = o
	B = y - 1
	C = Z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(B == aa)|(base.B2i32(C != ab)|base.B2i32(ab == aa)) != 0 {
		ae = q
		af = C
		goto F
	}
	D = 1
	ac = q + D
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ad != 0 {
		A = A + D
		q = ac
		B = B - D
		C = ad
		goto E
	}
	ae = ac
	af = 0
F:
	ag = ae
	ah = af
G:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ai = ah - a7
H:
	if ai != 0 {
		goto j
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+Y))))
	if a8 != 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = a9
I:
	al = ak - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = al
	i = al
	goto q
d:
	ak = 0
	goto I
j:
	ba = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aj = ba + z
	if aj < a6 {
		z = aj
		goto B
	}
	goto d
C:
	ai = 0
	goto H
D:
	ag = o
	ah = 0
	goto G
J:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cq = Fn16386(m, cp, i+1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		e = aD
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn17301(m, cs, l0, 8765165, 184)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ay == 10 {
		goto K
	}
	h = l1
	J = ay
L:
	switch J - 6 {
	case 0:
		goto k
	case 1, 2:
		goto M
	case 3:
		goto N
	default:
	}
	aD = 1
	if J == aD {
		goto J
	}
M:
	m.StepsLeft = b - 1
	bQ = Fn4703(m, h)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto c
	}
k:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = aE + 16
	bS = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	aH = Fn16385(m, u, aG)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aH == 0 {
		goto O
	}
	aL = aH
P:
	N = aL
l:
	if N == 0 {
		e = 1
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn17301(m, b1, l0, 8765165, 198)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
s:
	an = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ao == 10 {
		goto Q
	}
	E = l1
	aq = ao
R:
	if aq == 1 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4694(m, E)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = bm + 1
	w = int64(*(*int32)(unsafe.Add(a, uint32(E))))
	s = m.G0
	c = s + -64
	m.G0 = c
	if f != 0 {
		goto T
	}
	ar = 8441380
U:
	as = 21
	m.StepsLeft = b - 1
	Fn16233(m, as, ar, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96745
	*(*int32)(unsafe.Add(a, uint32(c))) = 8652203
	m.StepsLeft = b - 1
	Fn16233(m, 21, 8777808, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	t = as
f:
	m.G0 = c - -64
	if t == 0 {
		e = an
		goto b
	}
V:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn17301(m, bE, l0, 8765165, 160)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
r:
	am = 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bd = Fn16386(m, bc, i+am)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		e = am
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn17301(m, bf, l0, 8765165, 134)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	E = ap + 8
	aq = bh
	goto R
S:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bj = Fn16386(m, bi, i+1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto V
	}
	e = an
	goto b
W:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+151)))
	if bp != 1 {
		goto X
	}
	if 0 < r {
		goto Y
	}
Z:
	F = 25
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = F
	m.StepsLeft = b - 1
	Fn16303(m, j, F)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	t = F
	goto f
T:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto W
	}
	ar = 8441335
	goto U
X:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96749
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8652203
	at = 21
	m.StepsLeft = b - 1
	Fn16233(m, at, 8777808, s+-16)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = 21
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = au
	m.StepsLeft = b - 1
	Fn16303(m, j, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bs
	m.StepsLeft = b - 1
	Fn16233(m, 21, 8777988, s+-32)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96753
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8652203
	m.StepsLeft = b - 1
	Fn16233(m, 21, 8777808, s+-48)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = at
	goto f
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+100))
	av = r - 1
	g = bx + av*40
	aw = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if aw == 0 {
		goto e
	}
	if 32 < uint32(r) {
		goto ab
	}
	G = int32(1) << (uint(av) % 32)
ac:
	if aw&G == 0 {
		goto e
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	ax = by & 4
	bz = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if bz&G != 0 {
		goto ad
	}
	if ax == 0 {
		goto m
	}
	cu = *(*int64)(unsafe.Add(a, uint32(g)))
	if w == cu {
		goto e
	}
m:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(bA)
e:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bB&144 != 0 {
		goto ae
	}
	bD = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bD)
	*(*int64)(unsafe.Add(a, uint32(g))) = w
af:
	t = 0
	goto f
Y:
	bv = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if r <= bv {
		goto aa
	}
	goto Z
ab:
	G = -2147483648
	goto ac
ad:
	H = 0
	if ax == H {
		I = H
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(g)))
	if aW < 0 {
		I = H
		goto n
	}
	I = base.B2i32(uint64(aW) < 2)
n:
	if I != base.B2i32(uint64(w) < 2) {
		goto m
	}
	goto e
ae:
	m.StepsLeft = b - 1
	Fn16298(m, g, w)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto af
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	h = az + 8
	J = bG
	goto L
N:
	bH = *(*int32)(unsafe.Add(a, _consts[255]))
	bI = *(*int32)(unsafe.Add(a, _consts[256]))
	m.StepsLeft = b - 1
	aA = Fn86(m, h, 8596055, bH, bI)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aA != 0 {
		goto ag
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn16196(m, bO, l0, 8868415, 8701926)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto c
ag:
	m.StepsLeft = b - 1
	aB = Fn3180(m, aA, -1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, h)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[257]))
	if aB != 0 {
		goto ah
	}
	K = bM
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	bN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bN&64 != 0 {
		goto aj
	}
	aC = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	goto k
ah:
	K = aB
	goto ai
aj:
	aC = 6
	goto ak
O:
	aI = 0
	if aF == aI {
		N = aI
		goto l
	}
	aJ = 0
	bU = *(*int32)(unsafe.Add(a, uint32(u)+100))
	aK = bU + aG*40
	m.StepsLeft = b - 1
	v = Fn16299(m, aK, aF, base.I64_extend_i32_s(bS), aJ, -1)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(L)+80)))
	*(*uint8)(unsafe.Add(a, uint32(aK)+18)) = uint8(bW)
	if v == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = v
	m.StepsLeft = b - 1
	Fn16303(m, L, v)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	bZ = Fn16294(m, bY, v)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	N = bZ
	goto l
al:
	aL = aJ
	goto P
u:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	O = aN + 8
	P = b3
	goto v
w:
	aO = 1
	if P == aO {
		goto am
	}
	m.StepsLeft = b - 1
	b7 = Fn4703(m, O)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = b9
	goto x
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	b5 = Fn16386(m, b4, i+1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto A
	}
	e = aO
	goto b
y:
	aS = 0
	if aQ == aS {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)+100))
	l = cc + Q*40
	m.StepsLeft = b - 1
	aT = Fn16363(m, l, aQ, base.I64_extend_i32_s(ca), -1)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aT == 0 {
		goto an
	}
	n = aT
ao:
	if n == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aU)+64)) = n
	m.StepsLeft = b - 1
	Fn16303(m, aU, n)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	cl = Fn16294(m, ck, n)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	S = cl
	goto i
g:
	aV = aS
	goto z
an:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+80)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cf&2 == 0 {
		goto ap
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if cg == R {
		goto g
	}
	m.StepsLeft = b - 1
	ch = Fn16365(m, l, R)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	n = ch
	goto ao
ap:
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(R)
	S = 0
	goto i
}
func Fn17612(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, g, bv, bw, c, bx, w, aw, by, ax, bz, j, x, y, k int32
	var ay, bA, az, aA, bB, aB, l, n, z, o, A, bC, bD, bE, aC, B int32
	var d, C, bF, D, bG, E, bH, bI, bJ, aD, F, bK, bL, aE, G, bM int32
	var bN, p, H, e, I, aF, bO, bP, bQ, q, aG, h, aH, bR, J, aI int32
	var K, bS, L, bT, bU, aJ, bV, aK, aL, aM, bW, bX, N, bY, O, bZ int32
	var P, b0, b1, b2, Q, aN, b3, b4, b5, b6, R, b7, S, b8, T, b9 int32
	var ca, cb, U, aO, cc, cd, aP, r, V, aQ, aR, ce, W, cf, cg, s int32
	var aS, X, aT, aU, ch, Y, t, Z, aV, aa, ci, ab, cj, ck, aW, cl int32
	var aX, aY, aZ, cm, ac, a0, ad, cn, ae, co, cp, a1, cq, a2, a3, a4 int32
	var cr, cs, a5, af, ct, ag, cu, ah, cv, cw, cx, ai, a6, cy, cz, cA int32
	var aj, a7, ak, cB, al, cC, cD, a8, cE, a9, ba, bb, bc, cF, cG, cH int32
	var bd, u, am, be, an, cI, ao, cJ, cK, bf, cL, bg, bh, bi, bj, cM int32
	var ap, cN, aq, cO, ar, cP, cQ, cR, as, bk, cS, cT, bl, f, cU, v int32
	var at, bm, au, cV, av, cW, cX, bn, cY, bo, bp, bq, br, cZ, bs, c0 int32
	var bt, c1 int32
	_, _, _, _, _, _, _, _, _, _, _ = bH, bT, b0, b9, cj, co, cv, cC, cJ, cP, cW
	i = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	m.StepsLeft = b - 1
	bv = Fn5052(m, l0, l1, -1)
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
	bl = 8993003
	m.StepsLeft = b - 1
	f = Fn606(m, bl, c+8, bl)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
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
	cW = Fn5047(m, l0, av, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = av
	bp = bn
	bq = cY
h:
	if v != 0 {
		goto i
	}
j:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bo
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs&64 != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto c
	}
	if bs&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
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
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = a7 + 7
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cB) {
		a9 = aj
		ba = ak
		bb = a7
		goto m
	}
	al = ak
n:
	m.StepsLeft = b - 1
	cC = Fn5047(m, l0, al, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = al
	bb = cE
m:
	bc = a9 + bb
	cF = *(*int32)(unsafe.Add(a, _consts[258]))
	*(*int32)(unsafe.Add(a, uint32(bc)+19)) = cF
	cG = *(*int32)(unsafe.Add(a, _consts[259]))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	u = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto o
	}
	ao = u
p:
	m.StepsLeft = b - 1
	cJ = Fn5047(m, l0, ao, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = ao
	bh = bf
	bi = cL
q:
	if u != 0 {
		goto r
	}
s:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = cN + 1
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(cO) {
		as = aq
		bk = ap
		goto u
	}
	ar = aq
v:
	m.StepsLeft = b - 1
	cP = Fn5047(m, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = ar
	bk = cR
u:
	cS = 41
	*(*uint8)(unsafe.Add(a, uint32(as+bk+15))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = as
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
	bH = Fn5047(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = bJ
	F = E
C:
	bK = 91
	*(*uint8)(unsafe.Add(a, uint32(aD+F+15))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = F
	aE = g + 31
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	p = 0
	H = 1
	e = bN
	I = bM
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
	ct = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = ct + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(cu) {
		ai = ag
		a6 = af
		goto G
	}
	ah = ag
H:
	m.StepsLeft = b - 1
	cv = Fn5047(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah
	a6 = cx
G:
	cy = 93
	*(*uint8)(unsafe.Add(a, uint32(ai+a6+15))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ai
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
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bO&4 != 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = bQ
	aG = p
	h = bP
	aH = e + 24
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bR != 0 {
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
	Fn17612(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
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
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bS) {
		aK = J
		aL = K
		aM = aI
		goto U
	}
	L = K
V:
	m.StepsLeft = b - 1
	bT = Fn5047(m, l0, L, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = L
	aM = bV
U:
	bW = 8236
	*(*uint16)(unsafe.Add(a, uint32(aK+aM)+16)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = aL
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
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(cg)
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
	ch = s - aU*aT | 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ch)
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
	cj = Fn5047(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = ab
	aY = aW
	aZ = cl
ac:
	if t != 0 {
		goto ad
	}
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = aX
af:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = a0 + 4
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cn) {
		a2 = ac
		a3 = ad
		a4 = a0
		goto ah
	}
	ae = ad
ai:
	m.StepsLeft = b - 1
	co = Fn5047(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = ae
	a4 = cq
ah:
	*(*int32)(unsafe.Add(a, uint32(a2+a4)+16)) = 540949792
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = a3
	goto S
W:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bZ) {
		Q = O
		aN = N
		goto ak
	}
	P = O
al:
	m.StepsLeft = b - 1
	b0 = Fn5047(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aN = b2
ak:
	b3 = 39
	*(*uint8)(unsafe.Add(a, uint32(Q+aN+15))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn5048(m, l0, h+16, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto am
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(b8) {
		U = S
		aO = R
		goto an
	}
	T = S
ao:
	m.StepsLeft = b - 1
	b9 = Fn5047(m, l0, T, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	aO = cb
an:
	cc = 39
	*(*uint8)(unsafe.Add(a, uint32(U+aO+15))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = U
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
	ce = r - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ce)
	W = V - 1
	if 9 < uint32(r) {
		r = aR
		V = W
		goto ap
	}
	cf = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cf)
	Y = W
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aV + t
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ci) {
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
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(cI) {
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
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au) < uint32(cV) {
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
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
}
