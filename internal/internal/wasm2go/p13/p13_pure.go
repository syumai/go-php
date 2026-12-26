package p13

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p12"
	"unsafe"
)

func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dv, i, e, dw, bg, f, dx, P, bO, bP, Q, dy, R, bQ, bR, S int32
	var dz, T, bS, bT, bU, U, dA, bV, v, j, k, dB, aV, bh, dC, bW int32
	var bX, bY, bi, bj, aW, E, F, aX, bZ, dD, b0, g, C, aY, aZ, a0 int32
	var bk, b1, b2, b3, dE, dF, V, W, X, dG, b4, bl, b5, dH, Y, dI int32
	var dJ, dK, dL, a1, a2, dM, dN, Z, aa, dO, b6, bm, b7, dP, ab, dQ int32
	var dR, dS, ac, ad, dT, b8, bn, b9, dU, ae, dV, dW, dX, ca, dY, w int32
	var cb, dZ, cc, cd, bo, bp, bq, d0, d1, ce, cf, cg, br, d2, ch, u int32
	var ci, cj, d3, bs, d4, ck, cl, d5, cm, d6, d7, d8, d9, ea, cn, eb int32
	var ec, ed, ee, d, s, bt, co, cp, cq, bu, cr, cs, ef, af, h, ct int32
	var eg, ag, cu, cv, ah, eh, ai, cw, cx, aj, ei, ak, cy, cz, cA, al int32
	var ej, cB, x, l, n, ek, a3, bv, el, cC, cD, cE, bw, bx, a4, G int32
	var H, a5, cF, em, cG, a6, am, an, en, cH, by, cI, eo, ao, ep, eq int32
	var er, cJ, ap, aq, es, cK, bz, cL, et, ar, eu, ev, ew, as, ex, cM int32
	var bA, cN, ey, at, ez, eA, eB, D, eC, eD, bB, cO, cP, eE, I, eF int32
	var cQ, au, cR, cS, eG, cT, eH, eI, eJ, eK, cU, a7, J, eL, av, eM int32
	var cV, bC, cW, eN, aw, eO, eP, eQ, t, c, y, cX, eR, ax, cY, cZ int32
	var ay, eS, az, c0, c1, aA, eT, aB, c2, c3, c4, aC, eU, c5, z, o int32
	var p, eV, a8, bD, eW, c6, c7, c8, bE, bF, a9, K, L, ba, c9, eX int32
	var da, bb, bG, aD, aE, eY, db, bH, dc, eZ, aF, e0, e1, e2, e3, aG int32
	var A, dd, e4, aH, de, df, aI, e5, aJ, dg, dh, aK, e6, aL, di, dj int32
	var dk, aM, e7, dl, B, q, r, e8, bc, bI, e9, dm, dn, do, bJ, bK int32
	var bd, N, O, be, dp, fa, dq, aN, bL, aO, aP, fb, dr, bM, ds, fc int32
	var aQ, fd, fe, ff, fg, bf, aR, aS, fh, dt, bN, du, fi, aT, fj, fk int32
	var fl, aU int32
	dv = m.G0
	i = dv - 16
	m.G0 = i
	m.StepsLeft = b - 1
	e = Fn5424(m, 1, 32)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bg)
	f = l0 + l1
	if l0&3 == bg {
		goto x
	}
	if l1 == 0 {
		goto x
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dx != 58 {
		goto S
	}
	E = l0
	F = l1
j:
	aX = E
	bZ = F
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dD != 58 {
		goto U
	}
	g = aX
V:
	if g == 0 {
		goto y
	}
	if g == l0 {
		goto y
	}
	C = l0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(C) {
		goto W
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	aZ = C + 1
	if uint32((aY+-45)&255) < 2 {
		C = aZ
		goto o
	}
	if aY == 43 {
		C = aZ
		goto o
	}
	if uint32(aY|32+-97) < 26 {
		C = aZ
		goto o
	}
	if uint32(aY+-48) < 10 {
		C = aZ
		goto o
	}
	if uint32(f) <= uint32(g+1) {
		goto z
	}
	a0 = f
	bk = 8564974
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	if b1 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	b2 = Fn7206(m, l0, b1, a0-l0)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto Z
	}
	b3 = a0
aa:
	a0 = b3
	bk = bk + 1
	goto X
a:
	m.StepsLeft = b
	return 0
k:
	m.G0 = i + 16
	m.StepsLeft = b
	return aU
i:
	y = f - c
	cX = 0
	if c&3 == cX {
		goto A
	}
	if y == 0 {
		goto A
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eR != 35 {
		goto ab
	}
	K = c
	L = y
l:
	ba = K
	c9 = L
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if eX != 35 {
		goto ad
	}
	bb = ba
ae:
	if bb == 0 {
		aG = f
		goto B
	}
	bG = bb + 1
	if uint32(f) <= uint32(bG) {
		goto af
	}
	aD = f - bG
	m.StepsLeft = b - 1
	aE = Fn5415(m, aD&-8+24)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aD
	db = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(aE))) = 94489280513
	bH = aE + 16
	if aD == db {
		goto ag
	}
	base.MemoryCopy(m, bH, bG, aD)
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aE
	dc = bH + aD
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(eZ)
	aF = bH
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dc) <= uint32(aF) {
		goto C
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	m.StepsLeft = b - 1
	e1 = Fn7077(m, e0)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		goto ai
	}
	e2 = 95
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(e2)
ai:
	aF = aF + 1
	goto ah
b:
	c = t
	goto i
aj:
	m.StepsLeft = b - 1
	av = Fn5415(m, J&2147483640+24)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = J
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(av))) = 94489280513
	bC = av + 16
	if J == cV {
		goto ak
	}
	base.MemoryCopy(m, bC, D, J)
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	cW = bC + J
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(eN)
	aw = bC
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cW) <= uint32(aw) {
		goto am
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	m.StepsLeft = b - 1
	eP = Fn7077(m, eO)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		goto an
	}
	eQ = 95
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(eQ)
an:
	aw = aw + 1
	goto al
h:
	m.StepsLeft = b - 1
	Fn270(m, e)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aU = 0
	goto k
p:
	J = a7 - D
	if 0 < J {
		goto aj
	}
	goto h
D:
	a7 = s
	goto p
ao:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if eK == 58 {
		goto ap
	}
	cU = w
aq:
	c = cU
	goto i
c:
	s = f
	bt = 8564973
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	if co == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	cp = Fn7206(m, d, co, s-d)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto at
	}
	cq = s
au:
	s = cq
	bt = bt + 1
	goto ar
av:
	if uint32(l1) < 2 {
		t = l0
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ed != 47 {
		t = l0
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ee != 47 {
		t = l0
		goto b
	}
	d = l0 + 2
	goto c
q:
	ch = g + 1
	u = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ch + u
	if uint32(f) <= uint32(ci) {
		goto r
	}
	cj = u + 1
	if 6 < uint32(cj) {
		goto r
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	if 9 < uint32(d3+-48) {
		goto r
	}
	u = cj
	goto aw
y:
	if g == 0 {
		goto av
	}
	goto q
s:
	g = 0
	goto V
d:
	if v == 0 {
		goto s
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dB == 58 {
		bj = j
		aW = k
		goto E
	}
	if uint32(k) < 4 {
		bj = j
		aW = k
		goto E
	}
	aV = j
	bh = k
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aV)))
	bW = dC ^ 976894522
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		E = aV
		F = bh
		goto j
	}
	bY = aV + 4
	bi = bh + -4
	if 3 < uint32(bi) {
		aV = bY
		bh = bi
		goto ax
	}
	bj = bY
	aW = bi
E:
	if aW == 0 {
		goto s
	}
	E = bj
	F = aW
	goto j
x:
	v = base.B2i32(l1 != bg)
	j = l0
	k = l1
	goto d
S:
	P = l1 + -1
	bO = 0
	bP = base.B2i32(P != bO)
	Q = l0 + 1
	if Q&3 == bO {
		v = bP
		j = Q
		k = P
		goto d
	}
	if P == 0 {
		v = bP
		j = Q
		k = P
		goto d
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dy == 58 {
		E = Q
		F = P
		goto j
	}
	R = l1 + -2
	bQ = 0
	bR = base.B2i32(R != bQ)
	S = l0 + 2
	if S&3 == bQ {
		v = bR
		j = S
		k = R
		goto d
	}
	if R == 0 {
		v = bR
		j = S
		k = R
		goto d
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dz == 58 {
		E = S
		F = R
		goto j
	}
	T = l1 + -3
	bS = 0
	bT = base.B2i32(T != bS)
	bU = 3
	U = l0 + bU
	if U&bU == bS {
		v = bT
		j = U
		k = T
		goto d
	}
	if T == 0 {
		v = bT
		j = U
		k = T
		goto d
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dA == 58 {
		E = U
		F = T
		goto j
	}
	bV = l1 + -4
	v = base.B2i32(bV != 0)
	j = l0 + 4
	k = bV
	goto d
U:
	b0 = bZ + -1
	if b0 != 0 {
		aX = aX + 1
		bZ = b0
		goto T
	}
	goto s
W:
	V = g + 1
	if V != f {
		goto ay
	}
	W = g - l0
	m.StepsLeft = b - 1
	X = Fn5415(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(X))) = 94489280513
	bl = X + 16
	if W == b4 {
		goto az
	}
	base.MemoryCopy(m, bl, l0, W)
az:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	b5 = bl + W
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(dH)
	Y = bl
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b5) <= uint32(Y) {
		goto aB
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	m.StepsLeft = b - 1
	dJ = Fn7077(m, dI)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto aC
	}
	dK = 95
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(dK)
aC:
	Y = Y + 1
	goto aA
z:
	if uint32(l1) < 2 {
		t = l0
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dE != 47 {
		t = l0
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dF != 47 {
		t = l0
		goto b
	}
	d = l0 + 2
	goto c
Y:
	if uint32(g) < uint32(a0) {
		goto q
	}
	goto z
Z:
	b3 = b2
	goto aa
ay:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dL == 47 {
		goto aD
	}
	a1 = 1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = g + a1
	if uint32(f) <= uint32(a2) {
		goto F
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	if 9 < uint32(dM+-48) {
		goto F
	}
	a1 = a1 + 1
	goto aE
aB:
	aU = e
	goto k
aD:
	ac = g - l0
	m.StepsLeft = b - 1
	ad = Fn5415(m, ac&-8+24)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
	bn = ad + 16
	if ac == b8 {
		goto aF
	}
	base.MemoryCopy(m, bn, l0, ac)
aF:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	b9 = bn + ac
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(dU)
	ae = bn
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b9) <= uint32(ae) {
		goto aH
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	m.StepsLeft = b - 1
	dW = Fn7077(m, dV)
	a = m.M
	b = m.StepsLeft
	if dW == 0 {
		goto aI
	}
	dX = 95
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(dX)
aI:
	ae = ae + 1
	goto aG
F:
	if a2 == f {
		goto aJ
	}
	if 6 < a1 {
		goto G
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if dN&255 == 47 {
		goto q
	}
G:
	Z = g - l0
	m.StepsLeft = b - 1
	aa = Fn5415(m, Z&-8+24)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Z
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(aa))) = 94489280513
	bm = aa + 16
	if Z == b6 {
		goto aK
	}
	base.MemoryCopy(m, bm, l0, Z)
aK:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	b7 = bm + Z
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(dP)
	ab = bm
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b7) <= uint32(ab) {
		goto aM
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	m.StepsLeft = b - 1
	dR = Fn7077(m, dQ)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		goto aN
	}
	dS = 95
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(dS)
aN:
	ab = ab + 1
	goto aL
aJ:
	if f-g < 7 {
		goto q
	}
	goto G
aM:
	c = V
	goto i
aH:
	ca = g + 2
	if uint32(f) <= uint32(ca) {
		c = V
		goto i
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if dY != 47 {
		c = V
		goto i
	}
	w = g + 3
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if dZ != 4 {
		d = w
		goto c
	}
	cc = cb + 16
	cd = 8488336
	if cc != cd {
		goto aO
	}
	br = 0
H:
	if br != 0 {
		d = w
		goto c
	}
	if uint32(f) <= uint32(w) {
		d = w
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if d2 != 47 {
		d = w
		goto c
	}
	if uint32(g+5) < uint32(f) {
		goto ao
	}
	t = w
	goto b
aO:
	bo = cc
	bp = cd
	bq = 4
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 0 {
		goto aQ
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	ce = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[0]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[0]))))
	if cf == cg {
		bo = bo + ce
		bp = bp + ce
		bq = bq + -1
		goto aP
	}
	br = cf - cg
	goto H
aQ:
	br = 0
	goto H
r:
	bs = g + u + 1
	if 4 < uint32(u+-1) {
		goto aR
	}
	if bs == f {
		goto aS
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if d4 != 47 {
		goto t
	}
aS:
	if u == 0 {
		goto aT
	}
	base.MemoryCopy(m, i+10, ch, u)
aT:
	ck = 10
	cl = i + ck
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+u))) = uint8(d5)
	m.StepsLeft = b - 1
	cm = Fn7204(m, cl, i+4, ck)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if 65535 < uint32(cm) {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if d7 == i+10 {
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cm)
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d8)
	if uint32(l1) < 2 {
		d = l0
		goto c
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d9 != 47 {
		d = l0
		goto c
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ea == 47 {
		goto aU
	}
	cn = 0
aV:
	d = l0 + cn
	goto c
t:
	if uint32(l1) < 2 {
		t = l0
		goto b
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eb != 47 {
		t = l0
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ec != 47 {
		t = l0
		goto b
	}
	d = l0 + 2
	goto c
aR:
	if u != 0 {
		goto t
	}
	if bs == f {
		goto h
	}
	goto t
aU:
	cn = 2
	goto aV
I:
	if uint32(f) <= uint32(D) {
		goto J
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if eC != 91 {
		goto J
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(s+-1))))
	if eD == 93 {
		goto D
	}
J:
	bB = s - D
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB != 0 {
		goto aX
	}
	I = 0
aY:
	if I == 0 {
		goto D
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if eF != 0 {
		a7 = I
		goto p
	}
	cQ = I + 1
	au = s - cQ
	if 6 <= au {
		goto h
	}
	if au < 1 {
		a7 = I
		goto p
	}
	if au == 0 {
		goto aZ
	}
	base.MemoryCopy(m, i+10, cQ, au)
aZ:
	cR = 10
	cS = i + cR
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(cS+au))) = uint8(eG)
	m.StepsLeft = b - 1
	cT = Fn7204(m, cS, i, cR)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if 65535 < uint32(cT) {
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	if eI == i+10 {
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(cT)
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(eJ)
	a7 = I
	goto p
as:
	bu = s - d
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu != 0 {
		goto a1
	}
	af = 0
a2:
	if af == 0 {
		D = d
		goto I
	}
	h = af - d
	ct = 0
	if d&3 == ct {
		goto K
	}
	if h == 0 {
		goto K
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eg != 58 {
		goto a3
	}
	G = d
	H = h
m:
	a5 = G
	cF = H
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if em != 58 {
		goto a5
	}
	a6 = a5
a6:
	if a6 == 0 {
		goto a7
	}
	am = a6 - d
	m.StepsLeft = b - 1
	an = Fn5415(m, am&-8+24)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	by = an + 16
	if am == cH {
		goto a8
	}
	base.MemoryCopy(m, by, d, am)
a8:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	cI = by + am
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(eo)
	ao = by
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cI) <= uint32(ao) {
		goto ba
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	m.StepsLeft = b - 1
	eq = Fn7077(m, ep)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		goto bb
	}
	er = 95
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(er)
bb:
	ao = ao + 1
	goto a9
at:
	cq = cp
	goto au
bc:
	af = cs
	goto a2
a1:
	cr = bu + -1
	cs = cr + d
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ef != 64 {
		bu = cr
		goto a0
	}
	goto bc
L:
	D = af + 1
	goto I
a7:
	m.StepsLeft = b - 1
	as = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = h
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(as))) = 94489280513
	bA = as + 16
	if h == cM {
		goto bd
	}
	base.MemoryCopy(m, bA, d, h)
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	cN = bA + h
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(ey)
	at = bA
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cN) <= uint32(at) {
		goto L
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	m.StepsLeft = b - 1
	eA = Fn7077(m, ez)
	a = m.M
	b = m.StepsLeft
	if eA == 0 {
		goto bf
	}
	eB = 95
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eB)
bf:
	at = at + 1
	goto be
u:
	a6 = 0
	goto a6
e:
	if x == 0 {
		goto u
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ek == 58 {
		bx = l
		a4 = n
		goto M
	}
	if uint32(n) < 4 {
		bx = l
		a4 = n
		goto M
	}
	a3 = l
	bv = n
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(a3)))
	cC = el ^ 976894522
	cD = -2139062144
	if (16843008-cC|cC)&cD != cD {
		G = a3
		H = bv
		goto m
	}
	cE = a3 + 4
	bw = bv + -4
	if 3 < uint32(bw) {
		a3 = cE
		bv = bw
		goto bg
	}
	bx = cE
	a4 = bw
M:
	if a4 == 0 {
		goto u
	}
	G = bx
	H = a4
	goto m
K:
	x = base.B2i32(h != ct)
	l = d
	n = h
	goto e
a3:
	ag = h + -1
	cu = 0
	cv = base.B2i32(ag != cu)
	ah = d + 1
	if ah&3 == cu {
		x = cv
		l = ah
		n = ag
		goto e
	}
	if ag == 0 {
		x = cv
		l = ah
		n = ag
		goto e
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eh == 58 {
		G = ah
		H = ag
		goto m
	}
	ai = h + -2
	cw = 0
	cx = base.B2i32(ai != cw)
	aj = d + 2
	if aj&3 == cw {
		x = cx
		l = aj
		n = ai
		goto e
	}
	if ai == 0 {
		x = cx
		l = aj
		n = ai
		goto e
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ei == 58 {
		G = aj
		H = ai
		goto m
	}
	ak = h + -3
	cy = 0
	cz = base.B2i32(ak != cy)
	cA = 3
	al = d + cA
	if al&cA == cy {
		x = cz
		l = al
		n = ak
		goto e
	}
	if ak == 0 {
		x = cz
		l = al
		n = ak
		goto e
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ej == 58 {
		G = al
		H = ak
		goto m
	}
	cB = h + -4
	x = base.B2i32(cB != 0)
	l = d + 4
	n = cB
	goto e
a5:
	cG = cF + -1
	if cG != 0 {
		a5 = a5 + 1
		cF = cG
		goto a4
	}
	goto u
ba:
	cJ = a6 + 1
	ap = af - cJ
	m.StepsLeft = b - 1
	aq = Fn5415(m, ap&-8+24)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ap
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	bz = aq + 16
	if ap == cK {
		goto bh
	}
	base.MemoryCopy(m, bz, cJ, ap)
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	cL = bz + ap
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(et)
	ar = bz
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cL) <= uint32(ar) {
		goto L
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	m.StepsLeft = b - 1
	ev = Fn7077(m, eu)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto bj
	}
	ew = 95
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(ew)
bj:
	ar = ar + 1
	goto bi
bk:
	I = cP
	goto aY
aX:
	cO = bB + -1
	cP = cO + D
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if eE != 58 {
		bB = cO
		goto aW
	}
	goto bk
ap:
	cU = g + 4
	goto aq
am:
	if s != f {
		c = s
		goto i
	}
	aU = e
	goto k
B:
	A = aG - c
	dd = 0
	if c&3 == dd {
		goto N
	}
	if A == 0 {
		goto N
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e4 != 63 {
		goto bl
	}
	N = c
	O = A
n:
	be = N
	dp = O
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if fa != 63 {
		goto bn
	}
	aN = be
bo:
	if aN != 0 {
		goto bp
	}
	bf = aG
O:
	if uint32(c) < uint32(bf) {
		goto bq
	}
	if c != f {
		aU = e
		goto k
	}
bq:
	aR = bf - c
	m.StepsLeft = b - 1
	aS = Fn5415(m, aR&-8+24)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aR
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	bN = aS + 16
	if aR == dt {
		goto br
	}
	base.MemoryCopy(m, bN, c, aR)
br:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aS
	du = bN + aR
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(fi)
	aT = bN
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(du) <= uint32(aT) {
		goto P
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	m.StepsLeft = b - 1
	fk = Fn7077(m, fj)
	a = m.M
	b = m.StepsLeft
	if fk == 0 {
		goto bt
	}
	fl = 95
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(fl)
bt:
	aT = aT + 1
	goto bs
v:
	bb = 0
	goto ae
f:
	if z == 0 {
		goto v
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if eV == 35 {
		bF = o
		a9 = p
		goto Q
	}
	if uint32(p) < 4 {
		bF = o
		a9 = p
		goto Q
	}
	a8 = o
	bD = p
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	c6 = eW ^ 589505315
	c7 = -2139062144
	if (16843008-c6|c6)&c7 != c7 {
		K = a8
		L = bD
		goto l
	}
	c8 = a8 + 4
	bE = bD + -4
	if 3 < uint32(bE) {
		a8 = c8
		bD = bE
		goto bu
	}
	bF = c8
	a9 = bE
Q:
	if a9 == 0 {
		goto v
	}
	K = bF
	L = a9
	goto l
A:
	z = base.B2i32(y != cX)
	o = c
	p = y
	goto f
ab:
	ax = y + -1
	cY = 0
	cZ = base.B2i32(ax != cY)
	ay = c + 1
	if ay&3 == cY {
		z = cZ
		o = ay
		p = ax
		goto f
	}
	if ax == 0 {
		z = cZ
		o = ay
		p = ax
		goto f
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if eS == 35 {
		K = ay
		L = ax
		goto l
	}
	az = y + -2
	c0 = 0
	c1 = base.B2i32(az != c0)
	aA = c + 2
	if aA&3 == c0 {
		z = c1
		o = aA
		p = az
		goto f
	}
	if az == 0 {
		z = c1
		o = aA
		p = az
		goto f
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if eT == 35 {
		K = aA
		L = az
		goto l
	}
	aB = y + -3
	c2 = 0
	c3 = base.B2i32(aB != c2)
	c4 = 3
	aC = c + c4
	if aC&c4 == c2 {
		z = c3
		o = aC
		p = aB
		goto f
	}
	if aB == 0 {
		z = c3
		o = aC
		p = aB
		goto f
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eU == 35 {
		K = aC
		L = aB
		goto l
	}
	c5 = y + -4
	z = base.B2i32(c5 != 0)
	o = c + 4
	p = c5
	goto f
ad:
	da = c9 + -1
	if da != 0 {
		ba = ba + 1
		c9 = da
		goto ac
	}
	goto v
C:
	aG = bb
	goto B
af:
	e3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e3
	goto C
bp:
	bL = aN + 1
	if uint32(aG) <= uint32(bL) {
		goto bv
	}
	aO = aG - bL
	m.StepsLeft = b - 1
	aP = Fn5415(m, aO&-8+24)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aO
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(aP))) = 94489280513
	bM = aP + 16
	if aO == dr {
		goto bw
	}
	base.MemoryCopy(m, bM, bL, aO)
bw:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aP
	ds = bM + aO
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(fc)
	aQ = bM
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ds) <= uint32(aQ) {
		goto by
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	m.StepsLeft = b - 1
	fe = Fn7077(m, fd)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto bz
	}
	ff = 95
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ff)
bz:
	aQ = aQ + 1
	goto bx
w:
	aN = 0
	goto bo
g:
	if B == 0 {
		goto w
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if e8 == 63 {
		bK = q
		bd = r
		goto R
	}
	if uint32(r) < 4 {
		bK = q
		bd = r
		goto R
	}
	bc = q
	bI = r
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	dm = e9 ^ 1061109567
	dn = -2139062144
	if (16843008-dm|dm)&dn != dn {
		N = bc
		O = bI
		goto n
	}
	do = bc + 4
	bJ = bI + -4
	if 3 < uint32(bJ) {
		bc = do
		bI = bJ
		goto bA
	}
	bK = do
	bd = bJ
R:
	if bd == 0 {
		goto w
	}
	N = bK
	O = bd
	goto n
N:
	B = base.B2i32(A != dd)
	q = c
	r = A
	goto g
bl:
	aH = A + -1
	de = 0
	df = base.B2i32(aH != de)
	aI = c + 1
	if aI&3 == de {
		B = df
		q = aI
		r = aH
		goto g
	}
	if aH == 0 {
		B = df
		q = aI
		r = aH
		goto g
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if e5 == 63 {
		N = aI
		O = aH
		goto n
	}
	aJ = A + -2
	dg = 0
	dh = base.B2i32(aJ != dg)
	aK = c + 2
	if aK&3 == dg {
		B = dh
		q = aK
		r = aJ
		goto g
	}
	if aJ == 0 {
		B = dh
		q = aK
		r = aJ
		goto g
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if e6 == 63 {
		N = aK
		O = aJ
		goto n
	}
	aL = A + -3
	di = 0
	dj = base.B2i32(aL != di)
	dk = 3
	aM = c + dk
	if aM&dk == di {
		B = dj
		q = aM
		r = aL
		goto g
	}
	if aL == 0 {
		B = dj
		q = aM
		r = aL
		goto g
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if e7 == 63 {
		N = aM
		O = aL
		goto n
	}
	dl = A + -4
	B = base.B2i32(dl != 0)
	q = c + 4
	r = dl
	goto g
bn:
	dq = dp + -1
	if dq != 0 {
		be = be + 1
		dp = dq
		goto bm
	}
	goto w
bv:
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fg
	bf = aN
	goto O
by:
	bf = aN
	goto O
P:
	aU = e
	goto k
	goto P
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dP, d, dQ, Q, D, g, dR, dS, Z, dT, aa, dU, ab, dV, aD, E int32
	var bu, bv, bw, bx, aE, by, bz, bA, aF, bB, bC, dW, R, aG, l, dX int32
	var dY, dZ, bD, d0, bE, d1, d2, bF, f, n, ac, ad, d3, d4, bG, bH int32
	var bI, d5, bJ, d6, bK, d7, d8, bL, F, bM, d9, ea, eb, ec, bN, ed int32
	var ee, bO, ef, bP, eg, eh, ei, aH, aI, bQ, bR, bS, bT, bU, bV, ej int32
	var bW, ek, bX, el, em, h, o, c, aJ, i, en, bY, aK, eo, bZ, ae int32
	var ep, aL, aM, b0, af, G, eq, b1, b2, er, b3, x, es, et, eu, ev int32
	var ew, ex, b4, ey, b5, ez, eA, eB, eC, eD, u, aN, b6, aO, b7, eE int32
	var b8, b9, eF, ag, eG, ca, ah, ai, eH, aj, eI, ak, eJ, cb, al, eK int32
	var aP, H, cc, cd, ce, cf, aQ, cg, ch, ci, aR, cj, ck, eL, S, cl int32
	var eM, eN, cm, eO, am, eP, an, eQ, ao, eR, aS, I, cn, co, cp, cq int32
	var aT, cr, cs, ct, aU, cu, cv, eS, T, cw, aV, aW, aX, eT, eU, cx int32
	var eV, eW, eX, eY, cy, eZ, cz, e0, e1, e2, e3, e4, e5, cA, e6, cB int32
	var e7, cC, e8, e9, aY, fa, cD, ap, fb, aZ, a0, cE, aq, J, fc, cF int32
	var cG, fd, cH, y, ar, fe, ff, fg, cI, fh, cJ, fi, cK, cL, as, fj int32
	var fk, a1, cM, q, a2, U, s, cN, v, fl, fm, fn, fo, fp, fq, fr int32
	var fs, K, ft, cO, a3, fu, cP, a4, fv, cQ, a5, fw, cR, a6, fx, cS int32
	var a7, fy, cT, cU, fz, a8, cV, fA, cW, cX, at, fB, a9, fC, fD, cY int32
	var V, fE, fF, ba, fG, cZ, au, fH, bb, bc, c0, av, L, fI, c1, c2 int32
	var fJ, c3, z, fK, fL, fM, fN, fO, c4, c5, fP, j, c6, fQ, c7, fR int32
	var c8, fS, fT, fU, fV, W, fW, fX, fY, fZ, f0, A, c9, f1, da, db int32
	var f2, dc, bd, be, dd, f3, f4, f5, de, f6, df, f7, f8, k, p, e int32
	var f9, ga, gb, gc, dg, gd, dh, ge, di, gf, gg, gh, gi, bf, gj, dj int32
	var aw, gk, bg, bh, dk, ax, N, gl, dl, dm, gm, dn, B, ay, gn, gp int32
	var gq, do, gr, dp, gs, dq, dr, az, gt, gu, bi, ds, r, bj, X, t int32
	var dt, w, gv, gw, gx, gy, gz, gA, gB, gC, O, gD, du, bk, gE, dv int32
	var bl, gF, dw, bm, gG, dx, bn, gH, dy, bo, gI, dz, dA, gJ, bp, dB int32
	var gK, dC, dD, aA, gL, bq, gM, gN, dE, gO, dF, gP, dG, gQ, gR, br int32
	var gS, dH, aB, gT, bs, bt, dI, aC, P, gU, dJ, dK, gV, dL, C, gW int32
	var gX, gY, gZ, g0, Y, g1, g2, g3, g4, g5, dM, g6, g7, dN, dO int32
	_, _, _, _ = et, ev, gX, g2
	dP = m.G0
	d = dP - 48
	m.G0 = d
	if l2 == 0 {
		goto w
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dQ != 7 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto w
	}
	D = l0 + -1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = D + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dR == 32 {
		D = g
		goto al
	}
	if g&3 == 0 {
		E = g
		goto l
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dS != 0 {
		goto am
	}
	aG = g - g
an:
	l = aG + 1
	if uint32(l) < 32769 {
		goto ao
	}
	m.StepsLeft = b - 1
	dX = Fn5415(m, l)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	f = dX
ap:
	if l == 0 {
		goto aq
	}
	base.MemoryCopy(m, f, g, l)
aq:
	n = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = f + n
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad == 32 {
		goto E
	}
	if ad == 46 {
		goto E
	}
	if ad == 0 {
		goto as
	}
	if ad != 91 {
		goto F
	}
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(d3)
	bH = ac
	bI = 1
at:
	if n != 0 {
		goto au
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if d5 == 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if bK != 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, d7)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
G:
	if 32769 <= uint32(l) {
		goto d
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
ao:
	bF = d - (aG+16)&-16
	m.G0 = bF
	f = bF
	goto ap
w:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if dZ == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, d1)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
m:
	aG = R - g
	goto an
l:
	bu = E + -5
	bv = E + -4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 4
	bx = bu + bw
	aE = bv + bw
	by = *(*int32)(unsafe.Add(a, uint32(aE)))
	bz = -2139062144
	if (16843008-by|by)&bz == bz {
		bu = bx
		bv = aE
		goto av
	}
	bA = bx
	aF = aE
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	bC = bA + bB
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dW != 0 {
		bA = bC
		aF = aF + bB
		goto aw
	}
	R = bC
	goto m
am:
	Z = D + 2
	if Z&3 == 0 {
		E = Z
		goto l
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dT == 0 {
		R = Z
		goto m
	}
	dN = 3
	aa = D + dN
	if aa&dN == 0 {
		E = aa
		goto l
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dU == 0 {
		R = aa
		goto m
	}
	ab = D + 4
	if ab&3 == 0 {
		E = ab
		goto l
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dV == 0 {
		R = ab
		goto m
	}
	aD = D + 5
	if aD&3 != 0 {
		R = aD
		goto m
	}
	E = aD
	goto l
a:
	m.StepsLeft = b
	return
as:
	bG = 0
	bH = bG
	bI = bG
	goto at
F:
	n = n + 1
	goto ar
E:
	d4 = 95
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(d4)
	goto F
d:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto b
au:
	if n != 4 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	if bL == 0 {
		goto f
	}
	F = bL
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bM == 0 {
		goto H
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if d9 == 1 {
		goto H
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(F)+26)))
	if ea&16 == 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if eb != Q {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if ec != 1936287860 {
		goto f
	}
	bN = 0
	m.StepsLeft = b - 1
	Fn5351(m, bN, 8420733, bN)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ee == 0 {
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, eg)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
I:
	if 32769 <= uint32(l) {
		goto d
	}
	goto b
f:
	if Q != 11252608 {
		goto x
	}
	if n != 7 {
		goto x
	}
	aH = f
	aI = 8522611
	bQ = 7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bR != bS {
		goto az
	}
	bT = 1
	bU = bQ + -1
	if bU != 0 {
		aH = aH + bT
		aI = aI + bT
		bQ = bU
		goto ay
	}
	bV = 0
aA:
	if bV != 0 {
		goto x
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ej == 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX != 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, el)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
J:
	if 32769 <= uint32(l) {
		goto d
	}
	goto b
H:
	ei = *(*int32)(unsafe.Add(a, uint32(F)+32))
	F = ei
	goto ax
x:
	if bI != 0 {
		goto aB
	}
	dc = n
	bd = Q
	be = f
aC:
	if be != 0 {
		k = dc
		p = bd
		e = be
		goto K
	}
	dd = bd
aD:
	m.StepsLeft = b - 1
	f3 = Fn5240(m, dd, l1)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 != 0 {
		goto c
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if f5 == 0 {
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	f6 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	if df != 0 {
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, f7)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
c:
	if uint32(l) < 32769 {
		goto b
	}
	goto d
az:
	bV = bR - bS
	goto aA
K:
	if uint32(k) < 7 {
		goto y
	}
	m.StepsLeft = b - 1
	f9 = Fn7223(m, e, 8558069, 7)
	a = m.M
	b = m.StepsLeft
	if f9 != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	ga = Fn7223(m, g, 8558069, 7)
	a = m.M
	b = m.StepsLeft
	if ga != 0 {
		goto L
	}
aE:
	if uint32(k) < 9 {
		goto y
	}
	m.StepsLeft = b - 1
	gb = Fn7223(m, e, 8558077, 9)
	a = m.M
	b = m.StepsLeft
	if gb != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	gc = Fn7223(m, g, 8558077, 9)
	a = m.M
	b = m.StepsLeft
	if gc != 0 {
		goto L
	}
y:
	dg = 0
aF:
	if dg == 0 {
		goto aG
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gd == 0 {
		goto M
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	ge = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = ge + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	if di != 0 {
		goto M
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, gf)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
M:
	if 32769 <= uint32(l) {
		goto d
	}
	goto b
aB:
	h = Q
	o = bH
	c = f
	aJ = 0
	i = n
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, _consts[3]))
	if aJ < en {
		goto aI
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 57 < aK {
		goto r
	}
	if 47 < aK {
		goto aJ
	}
	if aK != 45 {
		goto r
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((eo+-58)&255) < 246 {
		goto r
	}
aJ:
	bZ = d + 8
	ae = 0
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aL = base.B2i32(ep == 45)
	aM = int32(*(*int8)(unsafe.Add(a, uint32(f+aL))))
	if uint32(n) < 2 {
		goto aK
	}
	if aM == 48 {
		x = ae
		goto g
	}
aK:
	b0 = n - aL
	if 10 < b0 {
		x = ae
		goto g
	}
	if aM < 51 {
		goto aL
	}
	if b0 == 10 {
		x = ae
		goto g
	}
aL:
	af = aL + 1
	G = aM + -48
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = G
	if n != af {
		goto aN
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eq != 45 {
		goto aO
	}
	b1 = 0
	if G+-1 < b1 {
		x = b1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0 - G
aP:
	x = 1
g:
	if x == 0 {
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	et = Fn5250(m, bY, es)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
aQ:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ex == 0 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ey = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = ey + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, ez)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
N:
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if eB != 0 {
		goto aR
	}
	eC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8557187, d)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
aR:
	if 32769 <= uint32(l) {
		goto d
	}
	goto b
aI:
	u = o + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	b6 = base.B2i32(aN&255 != 32) & base.B2i32(uint32(base.I32_extend8_s(aN)+-14) < 4294967291)
	if b6 != 0 {
		goto aS
	}
	aO = o + 2
aT:
	if b6 != 0 {
		goto aU
	}
	b7 = 2
aV:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(o+b7))))
	if eE != 93 {
		goto aW
	}
	aV = aO
	aW = 0
	aX = 0
aX:
	if c != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	eT = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eT
	m.StepsLeft = b - 1
	cx = Fn5240(m, h, d+24)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if cx != 0 {
		A = cx
		goto e
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn5253(m, eW)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if eY == 0 {
		goto O
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	if cz != 0 {
		goto O
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, e0)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
O:
	if 32769 <= uint32(l) {
		goto d
	}
	goto b
r:
	m.StepsLeft = b - 1
	ev = Fn5249(m, bY, f, n)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto aQ
aN:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(f+af))))
	b3 = (er + -48) & 255
	if 9 < uint32(b3) {
		x = ae
		goto g
	}
	af = af + 1
	G = G*10 + b3
	goto aM
aO:
	b2 = 0
	if G < b2 {
		x = b2
		goto g
	}
	goto aP
aS:
	aO = u
	goto aT
aW:
	b8 = 93
	m.StepsLeft = b - 1
	b9 = Fn7212(m, aO, b8)
	a = m.M
	b = m.StepsLeft
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eF == b8 {
		goto aZ
	}
	ag = 0
a0:
	if ag != 0 {
		goto a1
	}
	eG = 95
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(eG)
	ca = aN
	ah = o + 2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = ca & 255
	if ai == 32 {
		goto z
	}
	if ai == 46 {
		goto z
	}
	if ai == 91 {
		goto z
	}
	if ai != 0 {
		goto P
	}
	if c == 0 {
		dd = h
		goto aD
	}
	if c&3 == 0 {
		H = c
		goto n
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eH != 0 {
		goto a3
	}
	cl = c - c
a4:
	k = cl
	p = h
	e = c
	goto K
aU:
	b7 = 1
	goto aV
a1:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cm)
	if u&3 == cm {
		I = u
		goto o
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if eO != 0 {
		goto a5
	}
	cw = u - u
a6:
	aV = ag
	aW = u
	aX = cw
	goto aX
aZ:
	ag = b9
	goto a0
P:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ca = eN
	ah = ah + 1
	goto a2
z:
	eM = 95
	*(*uint8)(unsafe.Add(a, uint32(ah+-1))) = uint8(eM)
	goto P
p:
	cl = S - c
	goto a4
n:
	cc = H + -5
	cd = H + -4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 4
	cf = cc + ce
	aQ = cd + ce
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ch = -2139062144
	if (16843008-cg|cg)&ch == ch {
		cc = cf
		cd = aQ
		goto a7
	}
	ci = cf
	aR = aQ
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	ck = ci + cj
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eL != 0 {
		ci = ck
		aR = aR + cj
		goto a8
	}
	S = ck
	goto p
a3:
	aj = c + 1
	if aj&3 == 0 {
		H = aj
		goto n
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eI == 0 {
		S = aj
		goto p
	}
	ak = c + 2
	if ak&3 == 0 {
		H = ak
		goto n
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if eJ == 0 {
		S = ak
		goto p
	}
	cb = 3
	al = c + cb
	if al&cb == 0 {
		H = al
		goto n
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eK == 0 {
		S = al
		goto p
	}
	aP = c + 4
	if aP&3 != 0 {
		S = aP
		goto p
	}
	H = aP
	goto n
q:
	cw = T - u
	goto a6
o:
	cn = I + -5
	co = I + -4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 4
	cq = cn + cp
	aT = co + cp
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	cs = -2139062144
	if (16843008-cr|cr)&cs == cs {
		cn = cq
		co = aT
		goto a9
	}
	ct = cq
	aU = aT
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 1
	cv = ct + cu
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if eS != 0 {
		ct = cv
		aU = aU + cu
		goto ba
	}
	T = cv
	goto q
a5:
	am = o + 2
	if am&3 == 0 {
		I = am
		goto o
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eP == 0 {
		T = am
		goto q
	}
	dO = 3
	an = o + dO
	if an&dO == 0 {
		I = an
		goto o
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eQ == 0 {
		T = an
		goto q
	}
	ao = o + 4
	if ao&3 == 0 {
		I = ao
		goto o
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eR == 0 {
		T = ao
		goto q
	}
	aS = o + 5
	if aS&3 != 0 {
		T = aS
		goto q
	}
	I = aS
	goto o
e:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if f1 == 91 {
		goto bb
	}
	dc = aX
	bd = c9
	be = aW
	goto aC
aY:
	if uint32(i) < 7 {
		goto A
	}
	m.StepsLeft = b - 1
	e2 = Fn7223(m, c, 8558069, 7)
	a = m.M
	b = m.StepsLeft
	if e2 != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	e3 = Fn7223(m, g, 8558069, 7)
	a = m.M
	b = m.StepsLeft
	if e3 != 0 {
		goto Q
	}
bc:
	if uint32(i) < 9 {
		goto A
	}
	m.StepsLeft = b - 1
	e4 = Fn7223(m, c, 8558077, 9)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	e5 = Fn7223(m, g, 8558077, 9)
	a = m.M
	b = m.StepsLeft
	if e5 != 0 {
		goto Q
	}
A:
	cA = 0
bd:
	if cA == 0 {
		goto be
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if e6 == 0 {
		goto R
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	if cC != 0 {
		goto R
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, e8)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
R:
	if 32769 <= uint32(l) {
		goto d
	}
	goto b
be:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < aY {
		goto s
	}
	if 47 < aY {
		goto bf
	}
	if aY != 45 {
		goto s
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fa+-58)&255) < 246 {
		goto s
	}
bf:
	cD = d + 8
	ap = 0
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aZ = base.B2i32(fb == 45)
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(c+aZ))))
	if uint32(i) < 2 {
		goto bg
	}
	if a0 == 48 {
		y = ap
		goto h
	}
bg:
	cE = i - aZ
	if 10 < cE {
		y = ap
		goto h
	}
	if a0 < 51 {
		goto bh
	}
	if cE == 10 {
		y = ap
		goto h
	}
bh:
	aq = aZ + 1
	J = a0 + -48
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = J
	if i != aq {
		goto bj
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fc != 45 {
		goto bk
	}
	cF = 0
	if J+-1 < cF {
		y = cF
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0 - J
bl:
	y = 1
h:
	if y == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if fe&4 == 0 {
		goto bm
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ff) <= uint32(ar) {
		goto S
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cI = fg + ar<<4
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+8)))
	if fh != 0 {
		a1 = cI
		goto T
	}
S:
	a1 = 0
T:
	V = a1
bn:
	if V != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	fE = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fE
	ba = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < ba {
		goto t
	}
	if 47 < ba {
		goto bp
	}
	if ba != 45 {
		goto t
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((fG+-58)&255) < 246 {
		goto t
	}
bp:
	cZ = d + 44
	au = 0
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bb = base.B2i32(fH == 45)
	bc = int32(*(*int8)(unsafe.Add(a, uint32(c+bb))))
	if uint32(i) < 2 {
		goto bq
	}
	if bc == 48 {
		z = au
		goto i
	}
bq:
	c0 = i - bb
	if 10 < c0 {
		z = au
		goto i
	}
	if bc < 51 {
		goto br
	}
	if c0 == 10 {
		z = au
		goto i
	}
br:
	av = bb + 1
	L = bc + -48
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = L
	if i != av {
		goto bt
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fI != 45 {
		goto bu
	}
	c1 = 0
	if L+-1 < c1 {
		z = c1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0 - L
bv:
	z = 1
i:
	if z == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	fL = Fn5242(m, h, fK, d+8)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	A = fL
	goto e
Q:
	cA = 1
	goto bd
s:
	cM = 0
	q = 5381
	a2 = cM
	U = cM
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = c + a2
	cN = i + U
	if uint32(cN) < 8 {
		goto bx
	}
	v = 33
	fl = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	fm = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	fn = int32(*(*int8)(unsafe.Add(a, uint32(s+2))))
	fo = int32(*(*int8)(unsafe.Add(a, uint32(s+3))))
	fp = int32(*(*int8)(unsafe.Add(a, uint32(s+4))))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(s+5))))
	fr = int32(*(*int8)(unsafe.Add(a, uint32(s+6))))
	fs = int32(*(*int8)(unsafe.Add(a, uint32(s+7))))
	q = (((((((q*v+fl)*v+fm)*v+fn)*v+fo)*v+fp)*v+fq)*v+fr)*v + fs
	a2 = a2 + 8
	U = U + -8
	goto bw
bj:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c+aq))))
	cH = (fd + -48) & 255
	if 9 < uint32(cH) {
		y = ap
		goto h
	}
	aq = aq + 1
	J = J*10 + cH
	goto bi
bk:
	cG = 0
	if J < cG {
		y = cG
		goto h
	}
	goto bl
bm:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cK = cJ + (fi|ar)<<2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL == -1 {
		goto S
	}
	as = cJ + cL
	fj = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if fj != ar {
		goto bz
	}
	fk = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if fk == 0 {
		a1 = as
		goto T
	}
bz:
	cK = as + 12
	goto by
bA:
	V = cY
	goto bn
bx:
	K = c - U
	switch cN {
	default:
		a8 = q
	case 1:
		goto bB
	case 2:
		cS = q
		a7 = K
		goto U
	case 3:
		goto bC
	case 4:
		cQ = q
		a5 = K
		goto V
	case 5:
		goto bD
	case 6:
		cO = q
		a3 = K
		goto W
	case 7:
		goto bE
	}
bF:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cW = cV + (fA|a8)<<2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX != -1 {
		goto bH
	}
	cY = 0
bI:
	goto bA
X:
	fz = int32(*(*int8)(unsafe.Add(a, uint32(cU))))
	a8 = cT*33 + fz
	goto bF
U:
	fy = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	cT = cS*33 + fy
	cU = a7 + 1
	goto X
Y:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	cS = cR*33 + fx
	a7 = a6 + 1
	goto U
V:
	fw = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	cR = cQ*33 + fw
	a6 = a5 + 1
	goto Y
Z:
	fv = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	cQ = cP*33 + fv
	a5 = a4 + 1
	goto V
W:
	fu = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	cP = cO*33 + fu
	a4 = a3 + 1
	goto Z
bE:
	ft = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	cO = q*33 + ft
	a3 = c - U + 1
	goto W
bB:
	cT = q
	cU = K
	goto X
bC:
	cR = q
	a6 = K
	goto Y
bD:
	cP = q
	a4 = K
	goto Z
bH:
	at = cV + cX
	fB = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if fB != a8|-2147483648 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if a9 == 0 {
		goto B
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if fC != i {
		goto B
	}
	m.StepsLeft = b - 1
	fD = Fn7207(m, a9+16, c, i)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		cY = at
		goto bI
	}
B:
	cW = at + 12
	goto bG
bo:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if c4 != 12 {
		j = V
		c6 = c4
		goto bJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	j = c5
	c6 = fP
bJ:
	if c6&255 == 7 {
		goto bK
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if fQ == 0 {
		goto aa
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	fR = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = fR + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c8 != 0 {
		goto aa
	}
	fS = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, fS)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
aa:
	m.StepsLeft = b - 1
	fU = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = fU
	A = j
	goto e
t:
	m.StepsLeft = b - 1
	fN = Fn5233(m, h, c, i, d+8)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	A = fN
	goto e
bt:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+av))))
	c3 = (fJ + -48) & 255
	if 9 < uint32(c3) {
		z = au
		goto i
	}
	av = av + 1
	L = L*10 + c3
	goto bs
bu:
	c2 = 0
	if L < c2 {
		z = c2
		goto i
	}
	goto bv
bK:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	fW = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(fW) < 2 {
		A = j
		goto e
	}
	m.StepsLeft = b - 1
	fX = Fn5221(m, W)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = fX
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if fZ&64 != 0 {
		A = j
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f0 + -1
	A = j
	goto e
bb:
	da = 1
	db = aV + da
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(f2)
	h = c9
	o = db
	c = aW
	aJ = aJ + da
	i = aX
	goto aH
aG:
	gh = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if gh == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != gi {
		goto C
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bf {
		goto u
	}
	if 47 < bf {
		goto bL
	}
	if bf != 45 {
		goto u
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((gj+-58)&255) < 246 {
		goto u
	}
bL:
	dj = d + 8
	aw = 0
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bg = base.B2i32(gk == 45)
	bh = int32(*(*int8)(unsafe.Add(a, uint32(e+bg))))
	if uint32(k) < 2 {
		goto bM
	}
	if bh == 48 {
		B = aw
		goto j
	}
bM:
	dk = k - bg
	if 10 < dk {
		B = aw
		goto j
	}
	if bh < 51 {
		goto bN
	}
	if dk == 10 {
		B = aw
		goto j
	}
bN:
	ax = bg + 1
	N = bh + -48
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = N
	if k != ax {
		goto bP
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gl != 45 {
		goto bQ
	}
	dl = 0
	if N+-1 < dl {
		B = dl
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0 - N
bR:
	B = 1
j:
	if B == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if gn&4 == 0 {
		goto bS
	}
	gp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(gp) <= uint32(ay) {
		goto ab
	}
	gq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	do = gq + ay<<4
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(do)+8)))
	if gr != 0 {
		bi = do
		goto ac
	}
ab:
	bi = 0
ac:
	if bi != 0 {
		goto ad
	}
C:
	br = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < br {
		goto v
	}
	if 47 < br {
		goto bT
	}
	if br != 45 {
		goto v
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((gS+-58)&255) < 246 {
		goto v
	}
bT:
	dH = d + 8
	aB = 0
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bs = base.B2i32(gT == 45)
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e+bs))))
	if uint32(k) < 2 {
		goto bU
	}
	if bt == 48 {
		C = aB
		goto k
	}
bU:
	dI = k - bs
	if 10 < dI {
		C = aB
		goto k
	}
	if bt < 51 {
		goto bV
	}
	if dI == 10 {
		C = aB
		goto k
	}
bV:
	aC = bs + 1
	P = bt + -48
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = P
	if k != aC {
		goto bX
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gU != 45 {
		goto bY
	}
	dJ = 0
	if P+-1 < dJ {
		C = dJ
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0 - P
ae:
	C = 1
k:
	if C == 0 {
		goto v
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	gX = Fn5242(m, p, gW, l1)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto c
L:
	dg = 1
	goto aF
ad:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if gO == 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	gP = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = gP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if dG != 0 {
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, gQ)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto c
u:
	ds = 0
	r = 5381
	bj = ds
	X = ds
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + bj
	dt = k + X
	if uint32(dt) < 8 {
		goto b0
	}
	w = 33
	gv = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	gw = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	gz = int32(*(*int8)(unsafe.Add(a, uint32(t+4))))
	gA = int32(*(*int8)(unsafe.Add(a, uint32(t+5))))
	gB = int32(*(*int8)(unsafe.Add(a, uint32(t+6))))
	gC = int32(*(*int8)(unsafe.Add(a, uint32(t+7))))
	r = (((((((r*w+gv)*w+gw)*w+gx)*w+gy)*w+gz)*w+gA)*w+gB)*w + gC
	bj = bj + 8
	X = X + -8
	goto bZ
bP:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(e+ax))))
	dn = (gm + -48) & 255
	if 9 < uint32(dn) {
		B = aw
		goto j
	}
	ax = ax + 1
	N = N*10 + dn
	goto bO
bQ:
	dm = 0
	if N < dm {
		B = dm
		goto j
	}
	goto bR
bS:
	dp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dq = dp + (gs|ay)<<2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if dr == -1 {
		goto ab
	}
	az = dp + dr
	gt = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if gt != ay {
		goto b2
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if gu == 0 {
		bi = az
		goto ac
	}
b2:
	dq = az + 12
	goto b1
b3:
	if dE == 0 {
		goto C
	}
	goto ad
b0:
	O = e - X
	switch dt {
	default:
		bp = r
	case 1:
		goto b4
	case 2:
		dy = r
		bo = O
		goto af
	case 3:
		goto b5
	case 4:
		dw = r
		bm = O
		goto ag
	case 5:
		goto b6
	case 6:
		du = r
		bk = O
		goto ah
	case 7:
		goto b7
	}
b8:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dC = dB + (gK|bp)<<2
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD != -1 {
		goto ca
	}
	dE = 0
cb:
	goto b3
ai:
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	bp = dz*33 + gJ
	goto b8
af:
	gI = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	dz = dy*33 + gI
	dA = bo + 1
	goto ai
aj:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	dy = dx*33 + gH
	bo = bn + 1
	goto af
ag:
	gG = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	dx = dw*33 + gG
	bn = bm + 1
	goto aj
ak:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	dw = dv*33 + gF
	bm = bl + 1
	goto ag
ah:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	dv = du*33 + gE
	bl = bk + 1
	goto ak
b7:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	du = r*33 + gD
	bk = e - X + 1
	goto ah
b4:
	dz = r
	dA = O
	goto ai
b5:
	dx = r
	bn = O
	goto aj
b6:
	dv = r
	bl = O
	goto ak
ca:
	aA = dB + dD
	gL = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if gL != bp|-2147483648 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if bq == 0 {
		goto D
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if gM != k {
		goto D
	}
	m.StepsLeft = b - 1
	gN = Fn7207(m, bq+16, e, k)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		dE = aA
		goto cb
	}
D:
	dC = aA + 12
	goto b9
v:
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	Y = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, e, k, gZ)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g2 = Fn5227(m, p, Y, l1)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if g4&64 != 0 {
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dM = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM
	if dM != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, Y)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto c
bX:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(e+aC))))
	dL = (gV + -48) & 255
	if 9 < uint32(dL) {
		C = aB
		goto k
	}
	aC = aC + 1
	P = P*10 + dL
	goto bW
bY:
	dK = 0
	if P < dK {
		C = dK
		goto k
	}
	goto ae
	goto ae
}
func Fn985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ew, iD, c, bF, bG, w, d, aD, ex, Q, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, ai, iM, ey, bH, iN, ez, bI, iO, eA, bJ, iP, eB, bK, iQ int32
	var eC, bL, iR, eD, eE, iS, bM, eF, iT, eG, eH, bd, iU, bN, iV, iW int32
	var aj, iX, iY, eI, iZ, eJ, eK, eL, i0, eM, i1, bO, eN, i2, i3, i4 int32
	var eO, i5, i6, eP, i7, i8, i9, ja, jb, bP, jc, jd, be, je, jf, jg int32
	var jh, ji, jj, jk, eQ, jl, jm, jn, jo, bQ, bR, eR, x, e, aE, eS int32
	var R, jp, jq, jr, js, jt, ju, jv, jw, ak, jx, eT, bS, jy, eU, bT int32
	var jz, eV, bU, jA, eW, bV, jB, eX, bW, jC, eY, eZ, jD, bX, e0, jE int32
	var e1, e2, bf, jF, bY, jG, jH, aF, e3, jI, jJ, jK, e4, jL, jM, bZ int32
	var b0, e5, y, f, aG, e6, S, jN, jO, jP, jQ, jR, jS, jT, jU, al int32
	var jV, e7, b1, jW, e8, b2, jX, e9, b3, jY, fa, b4, jZ, fb, b5, j0 int32
	var fc, fd, j1, b6, fe, j2, ff, fg, bg, j3, b7, j4, j5, aH, fh, j6 int32
	var j7, j8, fi, j9, ka, b8, b9, fj, z, g, aI, fk, T, kb, kc, kd int32
	var ke, kf, kg, kh, ki, am, kj, fl, ca, kk, fm, cb, kl, fn, cc, km int32
	var fo, cd, kn, fp, ce, ko, fq, fr, kp, cf, fs, kq, ft, fu, bh, kr int32
	var cg, ks, kt, aJ, fv, ku, kv, kw, fw, kx, ky, ch, ci, fx, A, h int32
	var aK, fy, U, kz, kA, kB, kC, kD, kE, kF, kG, an, kH, fz, cj, kI int32
	var fA, ck, kJ, fB, cl, kK, fC, cm, kL, fD, cn, kM, fE, fF, kN, co int32
	var fG, kO, fH, fI, bi, kP, cp, kQ, kR, aL, fJ, kS, kT, kU, fK, kV int32
	var kW, cq, cr, fL, B, i, aM, fM, V, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, ao, k5, fN, cs, k6, fO, ct, k7, fP, cu, k8, fQ, cv, k9, fR int32
	var cw, la, fS, fT, lb, cx, fU, lc, fV, fW, bj, ld, cy, le, lf, aN int32
	var fX, lg, lh, li, fY, lj, lk, cz, cA, fZ, C, j, aO, f0, W, ll int32
	var lm, ln, lo, lp, lq, lr, ls, ap, lt, f1, cB, lu, f2, cC, lv, f3 int32
	var cD, lw, f4, cE, lx, f5, cF, ly, f6, f7, lz, cG, f8, lA, f9, ga int32
	var bk, lB, cH, lC, lD, aP, gb, lE, lF, lG, gc, lH, lI, cI, cJ, gd int32
	var D, k, aQ, ge, X, lJ, lK, lL, lM, lN, lO, lP, lQ, aq, lR, gf int32
	var cK, lS, gg, cL, lT, gh, cM, lU, gi, cN, lV, gj, cO, lW, gk, gl int32
	var lX, cP, gm, lY, gn, gp, bl, lZ, cQ, l2, l3, aR, l4, l5, l6, l7 int32
	var cR, l8, l9, cS, cT, cU, gq, E, l, aS, gr, Y, ma, mb, mc, md int32
	var me, mf, mg, mh, ar, mi, gs, cV, mj, gt, cW, mk, gu, cX, ml, gv int32
	var cY, mm, gw, cZ, mn, gx, gy, mo, c0, gz, mp, gA, gB, bm, mq, c1 int32
	var mr, ms, aT, gC, mt, mu, mv, bn, mw, mx, c2, c3, gD, F, n, aU int32
	var gE, Z, my, mz, mA, mB, mC, mD, mE, mF, as, mG, gF, c4, mH, gG int32
	var c5, mI, gH, c6, mJ, gI, c7, mK, gJ, c8, mL, gK, gL, mM, c9, gM int32
	var mN, gN, gO, bo, mO, da, mP, mQ, aV, gP, mR, mS, mT, bp, mU, mV int32
	var gQ, db, dc, gR, G, o, aW, gS, aa, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, at, m4, gT, dd, m5, gU, de, m6, gV, df, m7, gW, dg, m8, gX int32
	var dh, m9, gY, gZ, na, di, g0, nb, g1, g2, bq, nc, dj, nd, ne, aX int32
	var g3, nf, ng, nh, br, ni, nj, bs, dk, dl, H, p, aY, g4, ab, nk int32
	var nl, nm, nn, no, np, nq, nr, au, ns, g5, dm, nt, g6, dn, nu, g7 int32
	var do, nv, g8, dp, nw, g9, dq, nx, ha, hb, ny, dr, hc, nz, hd, he int32
	var bt, nA, ds, nB, nC, aZ, hf, nD, nE, nF, bu, nG, nH, dt, du, hg int32
	var I, q, a0, hh, ac, nI, nJ, nK, nL, nM, nN, nO, nP, av, nQ, hi int32
	var dv, nR, hj, dw, nS, hk, dx, nT, hl, dy, nU, hm, dz, nV, hn, ho int32
	var nW, dA, hp, nX, hq, hr, bv, nY, dB, nZ, n0, a1, dC, n1, n2, n3 int32
	var hs, n4, aw, ht, n5, n6, n7, n8, n9, hu, oa, ob, oc, bw, dD, dE int32
	var J, r, a2, hv, ad, od, oe, of, og, oh, oi, oj, ok, ax, ol, hw int32
	var dF, om, hx, dG, on, hy, dH, oo, hz, dI, op, hA, dJ, oq, hB, hC int32
	var or, dK, hD, os, hE, hF, bx, ot, dL, ou, ov, a3, hG, ow, ox, oy int32
	var by, oz, oA, dM, dN, hH, K, s, a4, hI, ae, oB, oC, oD, oE, oF int32
	var oG, oH, oI, ay, oJ, hJ, dO, oK, hK, dP, oL, hL, dQ, oM, hM, dR int32
	var oN, hN, dS, oO, hO, hP, oP, dT, hQ, oQ, hR, hS, bz, oR, dU, oS int32
	var oT, a5, hT, oU, hU, oV, az, hV, oW, oX, oY, oZ, o0, hW, o1, o2 int32
	var o3, a6, dV, dW, L, t, a7, hX, af, o4, o5, o6, o7, o8, o9, pa int32
	var pb, aA, pc, hY, dX, pd, hZ, dY, pe, h0, dZ, pf, h1, d0, pg, h2 int32
	var d1, ph, h3, h4, pi, d2, h5, pj, h6, h7, bA, pk, d3, pl, pm, a8 int32
	var h8, pn, po, pp, bB, pq, pr, d4, d5, h9, N, u, a9, ia, ag, ps int32
	var pt, pu, pv, pw, px, py, pz, aB, pA, ib, d6, pB, ic, d7, pC, id int32
	var d8, pD, ie, d9, pE, ig, ea, pF, ih, ii, pG, eb, ij, pH, ik, il int32
	var bC, pI, ec, pJ, pK, ba, im, pL, pM, pN, bD, pO, pP, ed, ee, in int32
	var O, v, bb, io, ah, pQ, pR, pS, pT, pU, pV, pW, pX, aC, pY, ip int32
	var ef, pZ, iq, eg, p0, ir, eh, p1, is, ei, p2, it, ej, p3, iu, iv int32
	var p4, ek, iw, p5, ix, iy, bE, p6, el, p7, p8, bc, p9, qa, qb, qc int32
	var qd, iz, qe, qf, qg int32
	var em, en, eo, ep, eq, er, es, et, eu, qh, qi int64
	var qj, qk, iA, P, iB, ev, iC float64
	ew = 0
	iD = m.G0
	c = iD - 32
	m.G0 = c
	bF = 8471665
	bG = 11
	w = 5381
	d = ew
	aD = ew
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = bG + aD
	if uint32(ex) < 8 {
		goto bJ
	}
	Q = 33
	iE = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	iF = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	iG = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	iH = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	iI = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	iK = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	iL = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	w = (((((((w*Q+iE)*Q+iF)*Q+iG)*Q+iH)*Q+iI)*Q+iJ)*Q+iK)*Q + iL
	d = d + 8
	aD = aD + -8
	goto bI
I:
	m.G0 = c + 32
	m.StepsLeft = b
	return
J:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(jk)))
	if eQ == 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn648(m, eQ)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
bK:
	m.StepsLeft = b - 1
	jm = Fn647(m)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jm
	em = -1
	bQ = 8394563
	bR = 1
	eR = 0
	x = 5381
	e = eR
	aE = eR
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = bR + aE
	if uint32(eS) < 8 {
		goto bM
	}
	R = 33
	jp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	jq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
	jr = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	js = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
	jt = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	ju = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
	jv = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
	jw = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	x = (((((((x*R+jp)*R+jq)*R+jr)*R+js)*R+jt)*R+ju)*R+jv)*R + jw
	e = e + 8
	aE = aE + -8
	goto bL
bN:
	if aj == 0 {
		goto J
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if iX != 6 {
		goto J
	}
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iY
	eI = *(*int32)(unsafe.Add(a, uint32(aj)))
	iZ = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if eJ != 0 {
		eK = eJ
		goto bO
	}
	eK = 9004296
bO:
	m.StepsLeft = b - 1
	eL = Fn786(m, eI+16, iZ, c+28, eK, 178)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i1 = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	if i1 < 1 {
		goto bP
	}
	bO = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	i3 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i3
	*(*int32)(unsafe.Add(a, uint32(c))) = i2 + 16
	if eN != 0 {
		goto bQ
	}
	eO = 32
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(eO)
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8434218, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
bS:
	m.StepsLeft = b - 1
	Fn644(m, eL)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn653(m, ji)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto I
bJ:
	ai = bF - aD
	switch ex {
	default:
		bM = w
	case 1:
		goto bT
	case 2:
		eC = w
		bL = ai
		goto K
	case 3:
		goto bU
	case 4:
		eA = w
		bJ = ai
		goto L
	case 5:
		goto bV
	case 6:
		ey = w
		bH = ai
		goto M
	case 7:
		goto bW
	}
bX:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eG = eF + (iT|bM)<<2
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH != -1 {
		goto bZ
	}
	aj = 0
b0:
	goto bN
N:
	iS = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	bM = eD*33 + iS
	goto bX
K:
	iR = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	eD = eC*33 + iR
	eE = bL + 1
	goto N
O:
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	eC = eB*33 + iQ
	bL = bK + 1
	goto K
L:
	iP = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	eB = eA*33 + iP
	bK = bJ + 1
	goto O
P:
	iO = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	eA = ez*33 + iO
	bJ = bI + 1
	goto L
M:
	iN = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	ez = ey*33 + iN
	bI = bH + 1
	goto P
bW:
	iM = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	ey = w*33 + iM
	bH = bF - aD + 1
	goto M
bT:
	eD = w
	eE = ai
	goto N
bU:
	eB = w
	bK = ai
	goto O
bV:
	ez = w
	bI = ai
	goto P
bZ:
	bd = eF + eH
	iU = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if iU != bM|-2147483648 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if bN == 0 {
		goto k
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if iV != bG {
		goto k
	}
	m.StepsLeft = b - 1
	iW = Fn7207(m, bN+16, bF, bG)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		aj = bd
		goto b0
	}
k:
	eG = bd + 12
	goto bY
a:
	m.StepsLeft = b
	return
bP:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eP = *(*int32)(unsafe.Add(a, uint32(i6)))
	if eP == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn648(m, eP)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
b1:
	m.StepsLeft = b - 1
	i8 = Fn649(m, eL+72)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = i8
	jb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(jb)+8)) = uint8(bP)
	jc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = bP
	jd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(jd)+9)) = uint8(bP)
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if je&64 != 0 {
		goto b2
	}
	jf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = jf + 1
b2:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jg)+12)) = be
	goto bS
bQ:
	eO = eN
	goto bR
l:
	jL = *(*int32)(unsafe.Add(a, uint32(l0)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int64)(unsafe.Add(a, uint32(jM))) = en
	bZ = 8462866
	b0 = 1
	e5 = 0
	y = 5381
	f = e5
	aG = e5
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = b0 + aG
	if uint32(e6) < 8 {
		goto b4
	}
	S = 33
	jN = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	jO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	jP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))))
	jR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	jS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	jT = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	jU = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	y = (((((((y*S+jN)*S+jO)*S+jP)*S+jQ)*S+jR)*S+jS)*S+jT)*S + jU
	f = f + 8
	aG = aG + -8
	goto b3
b5:
	if aF == 0 {
		en = em
		goto l
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if 6 < uint32(e3) {
		en = -1
		goto l
	}
	if e3 != 4 {
		goto b6
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aF)))
	e4 = jI
b7:
	en = base.I64_extend_i32_s(e4)
	goto l
bM:
	ak = bQ - aE
	switch eS {
	default:
		bX = x
	case 1:
		goto b8
	case 2:
		eX = x
		bW = ak
		goto Q
	case 3:
		goto b9
	case 4:
		eV = x
		bU = ak
		goto R
	case 5:
		goto ca
	case 6:
		eT = x
		bS = ak
		goto S
	case 7:
		goto cb
	}
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e1 = e0 + (jE|bX)<<2
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if e2 != -1 {
		goto ce
	}
	aF = 0
cf:
	goto b5
T:
	jD = int32(*(*int8)(unsafe.Add(a, uint32(eZ))))
	bX = eY*33 + jD
	goto cc
Q:
	jC = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	eY = eX*33 + jC
	eZ = bW + 1
	goto T
U:
	jB = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	eX = eW*33 + jB
	bW = bV + 1
	goto Q
R:
	jA = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	eW = eV*33 + jA
	bV = bU + 1
	goto U
V:
	jz = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	eV = eU*33 + jz
	bU = bT + 1
	goto R
S:
	jy = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	eU = eT*33 + jy
	bT = bS + 1
	goto V
cb:
	jx = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	eT = x*33 + jx
	bS = bQ - aE + 1
	goto S
b8:
	eY = x
	eZ = ak
	goto T
b9:
	eW = x
	bV = ak
	goto U
ca:
	eU = x
	bT = ak
	goto V
ce:
	bf = e0 + e2
	jF = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if jF != bX|-2147483648 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if bY == 0 {
		goto m
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if jG != bR {
		goto m
	}
	m.StepsLeft = b - 1
	jH = Fn7207(m, bY+16, bQ, bR)
	a = m.M
	b = m.StepsLeft
	if jH == 0 {
		aF = bf
		goto cf
	}
m:
	e1 = bf + 12
	goto cd
b6:
	m.StepsLeft = b - 1
	jJ = Fn5109(m, aF, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	e4 = jJ
	goto b7
n:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int64)(unsafe.Add(a, uint32(ka)+8)) = eo
	ep = -1
	b8 = 8513759
	b9 = 1
	fj = 0
	z = 5381
	g = fj
	aI = fj
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = b9 + aI
	if uint32(fk) < 8 {
		goto ch
	}
	T = 33
	kb = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	kc = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))))
	kd = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
	ke = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))))
	kf = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))))
	kg = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	kh = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))))
	ki = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	z = (((((((z*T+kb)*T+kc)*T+kd)*T+ke)*T+kf)*T+kg)*T+kh)*T + ki
	g = g + 8
	aI = aI + -8
	goto cg
ci:
	if aH == 0 {
		eo = em
		goto n
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if 6 < uint32(fh) {
		eo = em
		goto n
	}
	if fh != 4 {
		goto cj
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	fi = j6
ck:
	eo = base.I64_extend_i32_s(fi)
	goto n
b4:
	al = bZ - aG
	switch e6 {
	default:
		b6 = y
	case 1:
		goto cl
	case 2:
		fb = y
		b5 = al
		goto W
	case 3:
		goto cm
	case 4:
		e9 = y
		b3 = al
		goto X
	case 5:
		goto cn
	case 6:
		e7 = y
		b1 = al
		goto Y
	case 7:
		goto co
	}
cp:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ff = fe + (j2|b6)<<2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg != -1 {
		goto cr
	}
	aH = 0
cs:
	goto ci
Z:
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(fd))))
	b6 = fc*33 + j1
	goto cp
W:
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	fc = fb*33 + j0
	fd = b5 + 1
	goto Z
aa:
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	fb = fa*33 + jZ
	b5 = b4 + 1
	goto W
X:
	jY = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	fa = e9*33 + jY
	b4 = b3 + 1
	goto aa
ab:
	jX = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	e9 = e8*33 + jX
	b3 = b2 + 1
	goto X
Y:
	jW = int32(*(*int8)(unsafe.Add(a, uint32(b1))))
	e8 = e7*33 + jW
	b2 = b1 + 1
	goto ab
co:
	jV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	e7 = y*33 + jV
	b1 = bZ - aG + 1
	goto Y
cl:
	fc = y
	fd = al
	goto Z
cm:
	fa = y
	b4 = al
	goto aa
cn:
	e8 = y
	b2 = al
	goto ab
cr:
	bg = fe + fg
	j3 = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if j3 != b6|-2147483648 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if b7 == 0 {
		goto o
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if j4 != b0 {
		goto o
	}
	m.StepsLeft = b - 1
	j5 = Fn7207(m, b7+16, bZ, b0)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		aH = bg
		goto cs
	}
o:
	ff = bg + 12
	goto cq
cj:
	m.StepsLeft = b - 1
	j7 = Fn5109(m, aH, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	fi = j7
	goto ck
p:
	kx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int64)(unsafe.Add(a, uint32(ky)+16)) = eq
	ch = 8470412
	ci = 1
	fx = 0
	A = 5381
	h = fx
	aK = fx
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = ci + aK
	if uint32(fy) < 8 {
		goto cu
	}
	U = 33
	kz = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))))
	kA = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[42]))))
	kB = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))))
	kC = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))))
	kD = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[45]))))
	kE = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[46]))))
	kF = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	kG = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))))
	A = (((((((A*U+kz)*U+kA)*U+kB)*U+kC)*U+kD)*U+kE)*U+kF)*U + kG
	h = h + 8
	aK = aK + -8
	goto ct
cv:
	if aJ == 0 {
		eq = ep
		goto p
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if 6 < uint32(fv) {
		eq = -1
		goto p
	}
	if fv != 4 {
		goto cw
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fw = ku
cx:
	eq = base.I64_extend_i32_s(fw)
	goto p
ch:
	am = b8 - aI
	switch fk {
	default:
		cf = z
	case 1:
		goto cy
	case 2:
		fp = z
		ce = am
		goto ac
	case 3:
		goto cz
	case 4:
		fn = z
		cc = am
		goto ad
	case 5:
		goto cA
	case 6:
		fl = z
		ca = am
		goto ae
	case 7:
		goto cB
	}
cC:
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ft = fs + (kq|cf)<<2
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if fu != -1 {
		goto cE
	}
	aJ = 0
cF:
	goto cv
af:
	kp = int32(*(*int8)(unsafe.Add(a, uint32(fr))))
	cf = fq*33 + kp
	goto cC
ac:
	ko = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	fq = fp*33 + ko
	fr = ce + 1
	goto af
ag:
	kn = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	fp = fo*33 + kn
	ce = cd + 1
	goto ac
ad:
	km = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	fo = fn*33 + km
	cd = cc + 1
	goto ag
ah:
	kl = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	fn = fm*33 + kl
	cc = cb + 1
	goto ad
ae:
	kk = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	fm = fl*33 + kk
	cb = ca + 1
	goto ah
cB:
	kj = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	fl = z*33 + kj
	ca = b8 - aI + 1
	goto ae
cy:
	fq = z
	fr = am
	goto af
cz:
	fo = z
	cd = am
	goto ag
cA:
	fm = z
	cb = am
	goto ah
cE:
	bh = fs + fu
	kr = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if kr != cf|-2147483648 {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if cg == 0 {
		goto q
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	if ks != b9 {
		goto q
	}
	m.StepsLeft = b - 1
	kt = Fn7207(m, cg+16, b8, b9)
	a = m.M
	b = m.StepsLeft
	if kt == 0 {
		aJ = bh
		goto cF
	}
q:
	ft = bh + 12
	goto cD
cw:
	m.StepsLeft = b - 1
	kv = Fn5109(m, aJ, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fw = kv
	goto cx
r:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int64)(unsafe.Add(a, uint32(kW)+24)) = er
	es = -1
	cq = 8468903
	cr = 1
	fL = 0
	B = 5381
	i = fL
	aM = fL
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = cr + aM
	if uint32(fM) < 8 {
		goto cH
	}
	V = 33
	kX = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))))
	kY = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[50]))))
	kZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))))
	k0 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[52]))))
	k1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[53]))))
	k2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))))
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[55]))))
	k4 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))))
	B = (((((((B*V+kX)*V+kY)*V+kZ)*V+k0)*V+k1)*V+k2)*V+k3)*V + k4
	i = i + 8
	aM = aM + -8
	goto cG
cI:
	if aL == 0 {
		er = ep
		goto r
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if 6 < uint32(fJ) {
		er = ep
		goto r
	}
	if fJ != 4 {
		goto cJ
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aL)))
	fK = kS
cK:
	er = base.I64_extend_i32_s(fK)
	goto r
cu:
	an = ch - aK
	switch fy {
	default:
		co = A
	case 1:
		goto cL
	case 2:
		fD = A
		cn = an
		goto ai
	case 3:
		goto cM
	case 4:
		fB = A
		cl = an
		goto aj
	case 5:
		goto cN
	case 6:
		fz = A
		cj = an
		goto ak
	case 7:
		goto cO
	}
cP:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fH = fG + (kO|co)<<2
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fI != -1 {
		goto cR
	}
	aL = 0
cS:
	goto cI
al:
	kN = int32(*(*int8)(unsafe.Add(a, uint32(fF))))
	co = fE*33 + kN
	goto cP
ai:
	kM = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	fE = fD*33 + kM
	fF = cn + 1
	goto al
am:
	kL = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	fD = fC*33 + kL
	cn = cm + 1
	goto ai
aj:
	kK = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	fC = fB*33 + kK
	cm = cl + 1
	goto am
an:
	kJ = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	fB = fA*33 + kJ
	cl = ck + 1
	goto aj
ak:
	kI = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	fA = fz*33 + kI
	ck = cj + 1
	goto an
cO:
	kH = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))))
	fz = A*33 + kH
	cj = ch - aK + 1
	goto ak
cL:
	fE = A
	fF = an
	goto al
cM:
	fC = A
	cm = an
	goto am
cN:
	fA = A
	ck = an
	goto an
cR:
	bi = fG + fI
	kP = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if kP != co|-2147483648 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if cp == 0 {
		goto s
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if kQ != ci {
		goto s
	}
	m.StepsLeft = b - 1
	kR = Fn7207(m, cp+16, ch, ci)
	a = m.M
	b = m.StepsLeft
	if kR == 0 {
		aL = bi
		goto cS
	}
s:
	fH = bi + 12
	goto cQ
cJ:
	m.StepsLeft = b - 1
	kT = Fn5109(m, aL, 0)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	fK = kT
	goto cK
t:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int64)(unsafe.Add(a, uint32(lk)+32)) = et
	cz = 8435482
	cA = 1
	fZ = 0
	C = 5381
	j = fZ
	aO = fZ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = cA + aO
	if uint32(f0) < 8 {
		goto cU
	}
	W = 33
	ll = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))))
	lm = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))))
	ln = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[59]))))
	lo = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))))
	lp = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))))
	lq = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))))
	lr = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))))
	ls = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[64]))))
	C = (((((((C*W+ll)*W+lm)*W+ln)*W+lo)*W+lp)*W+lq)*W+lr)*W + ls
	j = j + 8
	aO = aO + -8
	goto cT
cV:
	if aN == 0 {
		et = es
		goto t
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	if 6 < uint32(fX) {
		et = -1
		goto t
	}
	if fX != 4 {
		goto cW
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	fY = lg
cX:
	et = base.I64_extend_i32_s(fY)
	goto t
cH:
	ao = cq - aM
	switch fM {
	default:
		cx = B
	case 1:
		goto cY
	case 2:
		fR = B
		cw = ao
		goto ao
	case 3:
		goto cZ
	case 4:
		fP = B
		cu = ao
		goto ap
	case 5:
		goto c0
	case 6:
		fN = B
		cs = ao
		goto aq
	case 7:
		goto c1
	}
c2:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fV = fU + (lc|cx)<<2
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if fW != -1 {
		goto c4
	}
	aN = 0
c5:
	goto cV
ar:
	lb = int32(*(*int8)(unsafe.Add(a, uint32(fT))))
	cx = fS*33 + lb
	goto c2
ao:
	la = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	fS = fR*33 + la
	fT = cw + 1
	goto ar
as:
	k9 = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	fR = fQ*33 + k9
	cw = cv + 1
	goto ao
ap:
	k8 = int32(*(*int8)(unsafe.Add(a, uint32(cu))))
	fQ = fP*33 + k8
	cv = cu + 1
	goto as
at:
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(ct))))
	fP = fO*33 + k7
	cu = ct + 1
	goto ap
aq:
	k6 = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	fO = fN*33 + k6
	ct = cs + 1
	goto at
c1:
	k5 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))))
	fN = B*33 + k5
	cs = cq - aM + 1
	goto aq
cY:
	fS = B
	fT = ao
	goto ar
cZ:
	fQ = B
	cv = ao
	goto as
c0:
	fO = B
	ct = ao
	goto at
c4:
	bj = fU + fW
	ld = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if ld != cx|-2147483648 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if cy == 0 {
		goto u
	}
	le = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	if le != cr {
		goto u
	}
	m.StepsLeft = b - 1
	lf = Fn7207(m, cy+16, cq, cr)
	a = m.M
	b = m.StepsLeft
	if lf == 0 {
		aN = bj
		goto c5
	}
u:
	fV = bj + 12
	goto c3
cW:
	m.StepsLeft = b - 1
	lh = Fn5109(m, aN, 0)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	fY = lh
	goto cX
v:
	lH = *(*int32)(unsafe.Add(a, uint32(l0)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int64)(unsafe.Add(a, uint32(lI)+40)) = eu
	cI = 8476363
	cJ = 1
	gd = 0
	D = 5381
	k = gd
	aQ = gd
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = cJ + aQ
	if uint32(ge) < 8 {
		goto c7
	}
	X = 33
	lJ = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[65]))))
	lK = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[66]))))
	lL = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[67]))))
	lM = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[68]))))
	lN = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))))
	lO = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[70]))))
	lP = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))))
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))))
	D = (((((((D*X+lJ)*X+lK)*X+lL)*X+lM)*X+lN)*X+lO)*X+lP)*X + lQ
	k = k + 8
	aQ = aQ + -8
	goto c6
c8:
	if aP == 0 {
		eu = es
		goto v
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if 6 < uint32(gb) {
		eu = es
		goto v
	}
	if gb != 4 {
		goto c9
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aP)))
	gc = lE
da:
	eu = base.I64_extend_i32_s(gc)
	goto v
cU:
	ap = cz - aO
	switch f0 {
	default:
		cG = C
	case 1:
		goto db
	case 2:
		f5 = C
		cF = ap
		goto au
	case 3:
		goto dc
	case 4:
		f3 = C
		cD = ap
		goto av
	case 5:
		goto dd
	case 6:
		f1 = C
		cB = ap
		goto aw
	case 7:
		goto de
	}
df:
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f9 = f8 + (lA|cG)<<2
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if ga != -1 {
		goto dh
	}
	aP = 0
di:
	goto c8
ax:
	lz = int32(*(*int8)(unsafe.Add(a, uint32(f7))))
	cG = f6*33 + lz
	goto df
au:
	ly = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	f6 = f5*33 + ly
	f7 = cF + 1
	goto ax
ay:
	lx = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	f5 = f4*33 + lx
	cF = cE + 1
	goto au
av:
	lw = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	f4 = f3*33 + lw
	cE = cD + 1
	goto ay
az:
	lv = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	f3 = f2*33 + lv
	cD = cC + 1
	goto av
aw:
	lu = int32(*(*int8)(unsafe.Add(a, uint32(cB))))
	f2 = f1*33 + lu
	cC = cB + 1
	goto az
de:
	lt = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))))
	f1 = C*33 + lt
	cB = cz - aO + 1
	goto aw
db:
	f6 = C
	f7 = ap
	goto ax
dc:
	f4 = C
	cE = ap
	goto ay
dd:
	f2 = C
	cC = ap
	goto az
dh:
	bk = f8 + ga
	lB = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if lB != cG|-2147483648 {
		goto w
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if cH == 0 {
		goto w
	}
	lC = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	if lC != cA {
		goto w
	}
	m.StepsLeft = b - 1
	lD = Fn7207(m, cH+16, cz, cA)
	a = m.M
	b = m.StepsLeft
	if lD == 0 {
		aP = bk
		goto di
	}
w:
	f9 = bk + 12
	goto dg
c9:
	m.StepsLeft = b - 1
	lF = Fn5109(m, aP, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	gc = lF
	goto da
aA:
	cS = -1
	cT = 8394432
	cU = 7
	gq = 0
	E = 5381
	l = gq
	aS = gq
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = cU + aS
	if uint32(gr) < 8 {
		goto dk
	}
	Y = 33
	ma = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[73]))))
	mb = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[74]))))
	mc = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[75]))))
	md = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[76]))))
	me = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[77]))))
	mf = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))))
	mg = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))))
	mh = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))))
	E = (((((((E*Y+ma)*Y+mb)*Y+mc)*Y+md)*Y+me)*Y+mf)*Y+mg)*Y + mh
	l = l + 8
	aS = aS + -8
	goto dj
dl:
	if aR == 0 {
		goto aA
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if l4 != 5 {
		goto dm
	}
	qj = *(*float64)(unsafe.Add(a, uint32(aR)))
	iA = qj
dn:
	P = base.F64_mul(iA, float64(1e+06))
	if base.I64_reinterpret_f64(P)&9223372036854775807 < 9218868437227405312 {
		goto do
	}
	m.StepsLeft = b - 1
	Fn5104(m, P)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	cR = 0
aB:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(l9)+48)) = base.I64_extend_i32_s(cR)
	goto aA
c7:
	aq = cI - aQ
	switch ge {
	default:
		cP = D
	case 1:
		goto dp
	case 2:
		gj = D
		cO = aq
		goto aC
	case 3:
		goto dq
	case 4:
		gh = D
		cM = aq
		goto aD
	case 5:
		goto dr
	case 6:
		gf = D
		cK = aq
		goto aE
	case 7:
		goto ds
	}
dt:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gn = gm + (lY|cP)<<2
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp != -1 {
		goto dv
	}
	aR = 0
dw:
	goto dl
aF:
	lX = int32(*(*int8)(unsafe.Add(a, uint32(gl))))
	cP = gk*33 + lX
	goto dt
aC:
	lW = int32(*(*int8)(unsafe.Add(a, uint32(cO))))
	gk = gj*33 + lW
	gl = cO + 1
	goto aF
aG:
	lV = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	gj = gi*33 + lV
	cO = cN + 1
	goto aC
aD:
	lU = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	gi = gh*33 + lU
	cN = cM + 1
	goto aG
aH:
	lT = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	gh = gg*33 + lT
	cM = cL + 1
	goto aD
aE:
	lS = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	gg = gf*33 + lS
	cL = cK + 1
	goto aH
ds:
	lR = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[65]))))
	gf = D*33 + lR
	cK = cI - aQ + 1
	goto aE
dp:
	gk = D
	gl = aq
	goto aF
dq:
	gi = D
	cN = aq
	goto aG
dr:
	gg = D
	cL = aq
	goto aH
dv:
	bl = gm + gp
	lZ = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if lZ != cP|-2147483648 {
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if cQ == 0 {
		goto x
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	if l2 != cJ {
		goto x
	}
	m.StepsLeft = b - 1
	l3 = Fn7207(m, cQ+16, cI, cJ)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		aR = bl
		goto dw
	}
x:
	gn = bl + 12
	goto du
dm:
	m.StepsLeft = b - 1
	qk = Fn5122(m, aR)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	iA = qk
	goto dn
do:
	if base.F64_gt(P, float64(2.147483647e+09)) != 0 {
		goto dx
	}
	if base.F64_lt(P, float64(-2.147483648e+09)) == 0 {
		goto dy
	}
dx:
	m.StepsLeft = b - 1
	Fn5104(m, P)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	iB = float64(4.294967296e+09)
	ev = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), iB)), P)
	if base.F64_lt(ev, float64(0)) != 0 {
		goto dz
	}
	iC = ev
dA:
	cR = base.I32_trunc_sat_f64_u(iC)
	goto aB
dy:
	cR = base.I32_trunc_sat_f64_s(P)
	goto aB
dz:
	iC = base.F64_add(base.F64_ceil(ev), iB)
	goto dA
d:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx)+56)) = bn
	c2 = 8439742
	c3 = 16
	gD = 0
	F = 5381
	n = gD
	aU = gD
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = c3 + aU
	if uint32(gE) < 8 {
		goto dC
	}
	Z = 33
	my = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))))
	mz = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))))
	mA = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[83]))))
	mB = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))))
	mC = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))))
	mD = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[86]))))
	mE = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))))
	mF = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[88]))))
	F = (((((((F*Z+my)*Z+mz)*Z+mA)*Z+mB)*Z+mC)*Z+mD)*Z+mE)*Z + mF
	n = n + 8
	aU = aU + -8
	goto dB
dD:
	if aT == 0 {
		bn = cS
		goto d
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if 6 < uint32(gC) {
		bn = -1
		goto d
	}
	if gC != 4 {
		goto dE
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aT)))
	bn = mt
	goto d
dk:
	ar = cT - aS
	switch gr {
	default:
		c0 = E
	case 1:
		goto dF
	case 2:
		gw = E
		cZ = ar
		goto aI
	case 3:
		goto dG
	case 4:
		gu = E
		cX = ar
		goto aJ
	case 5:
		goto dH
	case 6:
		gs = E
		cV = ar
		goto aK
	case 7:
		goto dI
	}
dJ:
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gA = gz + (mp|c0)<<2
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	if gB != -1 {
		goto dL
	}
	aT = 0
dM:
	goto dD
aL:
	mo = int32(*(*int8)(unsafe.Add(a, uint32(gy))))
	c0 = gx*33 + mo
	goto dJ
aI:
	mn = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	gx = gw*33 + mn
	gy = cZ + 1
	goto aL
aM:
	mm = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	gw = gv*33 + mm
	cZ = cY + 1
	goto aI
aJ:
	ml = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	gv = gu*33 + ml
	cY = cX + 1
	goto aM
aN:
	mk = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	gu = gt*33 + mk
	cX = cW + 1
	goto aJ
aK:
	mj = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	gt = gs*33 + mj
	cW = cV + 1
	goto aN
dI:
	mi = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[73]))))
	gs = E*33 + mi
	cV = cT - aS + 1
	goto aK
dF:
	gx = E
	gy = ar
	goto aL
dG:
	gv = E
	cY = ar
	goto aM
dH:
	gt = E
	cW = ar
	goto aN
dL:
	bm = gz + gB
	mq = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if mq != c0|-2147483648 {
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if c1 == 0 {
		goto y
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if mr != cU {
		goto y
	}
	m.StepsLeft = b - 1
	ms = Fn7207(m, c1+16, cT, cU)
	a = m.M
	b = m.StepsLeft
	if ms == 0 {
		aT = bm
		goto dM
	}
y:
	gA = bm + 12
	goto dK
dE:
	m.StepsLeft = b - 1
	mu = Fn5109(m, aT, 0)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	bn = mu
	goto d
e:
	mU = *(*int32)(unsafe.Add(a, uint32(l0)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV)+60)) = bp
	gQ = -1
	db = 8475156
	dc = 17
	gR = 0
	G = 5381
	o = gR
	aW = gR
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = dc + aW
	if uint32(gS) < 8 {
		goto dO
	}
	aa = 33
	mW = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[89]))))
	mX = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[90]))))
	mY = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))))
	mZ = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))))
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[93]))))
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))))
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[95]))))
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[96]))))
	G = (((((((G*aa+mW)*aa+mX)*aa+mY)*aa+mZ)*aa+m0)*aa+m1)*aa+m2)*aa + m3
	o = o + 8
	aW = aW + -8
	goto dN
dP:
	if aV == 0 {
		bp = cS
		goto e
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if 6 < uint32(gP) {
		bp = cS
		goto e
	}
	if gP != 4 {
		goto dQ
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aV)))
	bp = mR
	goto e
dC:
	as = c2 - aU
	switch gE {
	default:
		c9 = F
	case 1:
		goto dR
	case 2:
		gJ = F
		c8 = as
		goto aO
	case 3:
		goto dS
	case 4:
		gH = F
		c6 = as
		goto aP
	case 5:
		goto dT
	case 6:
		gF = F
		c4 = as
		goto aQ
	case 7:
		goto dU
	}
dV:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gN = gM + (mN|c9)<<2
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if gO != -1 {
		goto dX
	}
	aV = 0
dY:
	goto dP
aR:
	mM = int32(*(*int8)(unsafe.Add(a, uint32(gL))))
	c9 = gK*33 + mM
	goto dV
aO:
	mL = int32(*(*int8)(unsafe.Add(a, uint32(c8))))
	gK = gJ*33 + mL
	gL = c8 + 1
	goto aR
aS:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	gJ = gI*33 + mK
	c8 = c7 + 1
	goto aO
aP:
	mJ = int32(*(*int8)(unsafe.Add(a, uint32(c6))))
	gI = gH*33 + mJ
	c7 = c6 + 1
	goto aS
aT:
	mI = int32(*(*int8)(unsafe.Add(a, uint32(c5))))
	gH = gG*33 + mI
	c6 = c5 + 1
	goto aP
aQ:
	mH = int32(*(*int8)(unsafe.Add(a, uint32(c4))))
	gG = gF*33 + mH
	c5 = c4 + 1
	goto aT
dU:
	mG = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))))
	gF = F*33 + mG
	c4 = c2 - aU + 1
	goto aQ
dR:
	gK = F
	gL = as
	goto aR
dS:
	gI = F
	c7 = as
	goto aS
dT:
	gG = F
	c5 = as
	goto aT
dX:
	bo = gM + gO
	mO = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if mO != c9|-2147483648 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if da == 0 {
		goto z
	}
	mP = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if mP != c3 {
		goto z
	}
	m.StepsLeft = b - 1
	mQ = Fn7207(m, da+16, c2, c3)
	a = m.M
	b = m.StepsLeft
	if mQ == 0 {
		aV = bo
		goto dY
	}
z:
	gN = bo + 12
	goto dW
dQ:
	m.StepsLeft = b - 1
	mS = Fn5109(m, aV, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	bp = mS
	goto e
f:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nj)+64)) = br
	bs = 0
	dk = 8401557
	dl = 6
	H = 5381
	p = bs
	aY = bs
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = dl + aY
	if uint32(g4) < 8 {
		goto d0
	}
	ab = 33
	nk = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[97]))))
	nl = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[98]))))
	nm = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[99]))))
	nn = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[100]))))
	no = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[101]))))
	np = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[102]))))
	nq = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[103]))))
	nr = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[104]))))
	H = (((((((H*ab+nk)*ab+nl)*ab+nm)*ab+nn)*ab+no)*ab+np)*ab+nq)*ab + nr
	p = p + 8
	aY = aY + -8
	goto dZ
d1:
	if aX == 0 {
		br = gQ
		goto f
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if 6 < uint32(g3) {
		br = gQ
		goto f
	}
	if g3 != 4 {
		goto d2
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aX)))
	br = nf
	goto f
dO:
	at = db - aW
	switch gS {
	default:
		di = G
	case 1:
		goto d3
	case 2:
		gX = G
		dh = at
		goto aU
	case 3:
		goto d4
	case 4:
		gV = G
		df = at
		goto aV
	case 5:
		goto d5
	case 6:
		gT = G
		dd = at
		goto aW
	case 7:
		goto d6
	}
d7:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g1 = g0 + (nb|di)<<2
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if g2 != -1 {
		goto d9
	}
	aX = 0
ea:
	goto d1
aX:
	na = int32(*(*int8)(unsafe.Add(a, uint32(gZ))))
	di = gY*33 + na
	goto d7
aU:
	m9 = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	gY = gX*33 + m9
	gZ = dh + 1
	goto aX
aY:
	m8 = int32(*(*int8)(unsafe.Add(a, uint32(dg))))
	gX = gW*33 + m8
	dh = dg + 1
	goto aU
aV:
	m7 = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	gW = gV*33 + m7
	dg = df + 1
	goto aY
aZ:
	m6 = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	gV = gU*33 + m6
	df = de + 1
	goto aV
aW:
	m5 = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	gU = gT*33 + m5
	de = dd + 1
	goto aZ
d6:
	m4 = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[89]))))
	gT = G*33 + m4
	dd = db - aW + 1
	goto aW
d3:
	gY = G
	gZ = at
	goto aX
d4:
	gW = G
	dg = at
	goto aY
d5:
	gU = G
	de = at
	goto aZ
d9:
	bq = g0 + g2
	nc = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if nc != di|-2147483648 {
		goto A
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if dj == 0 {
		goto A
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if nd != dc {
		goto A
	}
	m.StepsLeft = b - 1
	ne = Fn7207(m, dj+16, db, dc)
	a = m.M
	b = m.StepsLeft
	if ne == 0 {
		aX = bq
		goto ea
	}
A:
	g1 = bq + 12
	goto d8
d2:
	m.StepsLeft = b - 1
	ng = Fn5109(m, aX, 0)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	br = ng
	goto f
g:
	nG = *(*int32)(unsafe.Add(a, uint32(l0)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH)+68)) = bu
	dt = 8411500
	du = 4
	hg = 0
	I = 5381
	q = hg
	a0 = hg
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = du + a0
	if uint32(hh) < 8 {
		goto ec
	}
	ac = 33
	nI = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[105]))))
	nJ = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[106]))))
	nK = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[107]))))
	nL = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[108]))))
	nM = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[109]))))
	nN = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[110]))))
	nO = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))))
	nP = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))))
	I = (((((((I*ac+nI)*ac+nJ)*ac+nK)*ac+nL)*ac+nM)*ac+nN)*ac+nO)*ac + nP
	q = q + 8
	a0 = a0 + -8
	goto eb
ed:
	if aZ == 0 {
		bu = bs
		goto g
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if 6 < uint32(hf) {
		bu = bs
		goto g
	}
	if hf != 4 {
		goto ee
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bu = nD
	goto g
d0:
	au = dk - aY
	switch g4 {
	default:
		dr = H
	case 1:
		goto ef
	case 2:
		g9 = H
		dq = au
		goto a0
	case 3:
		goto eg
	case 4:
		g7 = H
		do = au
		goto a1
	case 5:
		goto eh
	case 6:
		g5 = H
		dm = au
		goto a2
	case 7:
		goto ei
	}
ej:
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hd = hc + (nz|dr)<<2
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	if he != -1 {
		goto el
	}
	aZ = 0
em:
	goto ed
a3:
	ny = int32(*(*int8)(unsafe.Add(a, uint32(hb))))
	dr = ha*33 + ny
	goto ej
a0:
	nx = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	ha = g9*33 + nx
	hb = dq + 1
	goto a3
a4:
	nw = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	g9 = g8*33 + nw
	dq = dp + 1
	goto a0
a1:
	nv = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	g8 = g7*33 + nv
	dp = do + 1
	goto a4
a5:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	g7 = g6*33 + nu
	do = dn + 1
	goto a1
a2:
	nt = int32(*(*int8)(unsafe.Add(a, uint32(dm))))
	g6 = g5*33 + nt
	dn = dm + 1
	goto a5
ei:
	ns = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[97]))))
	g5 = H*33 + ns
	dm = dk - aY + 1
	goto a2
ef:
	ha = H
	hb = au
	goto a3
eg:
	g8 = H
	dp = au
	goto a4
eh:
	g6 = H
	dn = au
	goto a5
el:
	bt = hc + he
	nA = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if nA != dr|-2147483648 {
		goto B
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if ds == 0 {
		goto B
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if nB != dl {
		goto B
	}
	m.StepsLeft = b - 1
	nC = Fn7207(m, ds+16, dk, dl)
	a = m.M
	b = m.StepsLeft
	if nC == 0 {
		aZ = bt
		goto em
	}
B:
	hd = bt + 12
	goto ek
ee:
	m.StepsLeft = b - 1
	nE = Fn5109(m, aZ, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	bu = nE
	goto g
b:
	bw = 0
	dD = 8483145
	dE = 12
	J = 5381
	r = bw
	a2 = bw
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = dE + a2
	if uint32(hv) < 8 {
		goto eo
	}
	ad = 33
	od = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[113]))))
	oe = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[114]))))
	of = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[115]))))
	og = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[116]))))
	oh = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[117]))))
	oi = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[118]))))
	oj = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[119]))))
	ok = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[120]))))
	J = (((((((J*ad+od)*ad+oe)*ad+of)*ad+og)*ad+oh)*ad+oi)*ad+oj)*ad + ok
	r = r + 8
	a2 = a2 + -8
	goto en
a6:
	ob = *(*int32)(unsafe.Add(a, uint32(l0)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int64)(unsafe.Add(a, uint32(oc)+72)) = -1
	goto b
ep:
	if a1 == 0 {
		goto a6
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+8)))
	if dC != 2 {
		goto eq
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int64)(unsafe.Add(a, uint32(n2)+72)) = -9999999
	goto b
ec:
	av = dt - a0
	switch hh {
	default:
		dA = I
	case 1:
		goto er
	case 2:
		hm = I
		dz = av
		goto a7
	case 3:
		goto es
	case 4:
		hk = I
		dx = av
		goto a8
	case 5:
		goto et
	case 6:
		hi = I
		dv = av
		goto a9
	case 7:
		goto eu
	}
ev:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hq = hp + (nX|dA)<<2
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	if hr != -1 {
		goto ex
	}
	a1 = 0
ey:
	goto ep
ba:
	nW = int32(*(*int8)(unsafe.Add(a, uint32(ho))))
	dA = hn*33 + nW
	goto ev
a7:
	nV = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	hn = hm*33 + nV
	ho = dz + 1
	goto ba
bb:
	nU = int32(*(*int8)(unsafe.Add(a, uint32(dy))))
	hm = hl*33 + nU
	dz = dy + 1
	goto a7
a8:
	nT = int32(*(*int8)(unsafe.Add(a, uint32(dx))))
	hl = hk*33 + nT
	dy = dx + 1
	goto bb
bc:
	nS = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	hk = hj*33 + nS
	dx = dw + 1
	goto a8
a9:
	nR = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	hj = hi*33 + nR
	dw = dv + 1
	goto bc
eu:
	nQ = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[105]))))
	hi = I*33 + nQ
	dv = dt - a0 + 1
	goto a9
er:
	hn = I
	ho = av
	goto ba
es:
	hl = I
	dy = av
	goto bb
et:
	hj = I
	dw = av
	goto bc
ex:
	bv = hp + hr
	nY = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if nY != dA|-2147483648 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if dB == 0 {
		goto C
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if nZ != du {
		goto C
	}
	m.StepsLeft = b - 1
	n0 = Fn7207(m, dB+16, dt, du)
	a = m.M
	b = m.StepsLeft
	if n0 == 0 {
		a1 = bv
		goto ey
	}
C:
	hq = bv + 12
	goto ew
eq:
	if 6 < uint32(dC) {
		goto a6
	}
	if dC != 6 {
		goto ez
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aw = 0
	ht = n3
eA:
	m.StepsLeft = b - 1
	qh = Fn7202(m, ht+16, 0, 10)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int64)(unsafe.Add(a, uint32(n7)+72)) = qh
	if aw == 0 {
		goto b
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if n8&64 != 0 {
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	hu = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hu
	if hu != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, aw)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	goto b
ez:
	m.StepsLeft = b - 1
	hs = Fn5123(m, a1)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	aw = hs
	ht = hs
	goto eA
h:
	oz = *(*int32)(unsafe.Add(a, uint32(l0)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA)+80)) = by
	dM = 8402690
	dN = 14
	hH = 0
	K = 5381
	s = hH
	a4 = hH
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = dN + a4
	if uint32(hI) < 8 {
		goto eC
	}
	ae = 33
	oB = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[121]))))
	oC = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[122]))))
	oD = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[123]))))
	oE = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[124]))))
	oF = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[125]))))
	oG = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[126]))))
	oH = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[127]))))
	oI = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[128]))))
	K = (((((((K*ae+oB)*ae+oC)*ae+oD)*ae+oE)*ae+oF)*ae+oG)*ae+oH)*ae + oI
	s = s + 8
	a4 = a4 + -8
	goto eB
eD:
	if a3 == 0 {
		by = bw
		goto h
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if 6 < uint32(hG) {
		by = bw
		goto h
	}
	if hG != 4 {
		goto eE
	}
	ow = *(*int32)(unsafe.Add(a, uint32(a3)))
	by = ow
	goto h
eo:
	ax = dD - a2
	switch hv {
	default:
		dK = J
	case 1:
		goto eF
	case 2:
		hA = J
		dJ = ax
		goto bd
	case 3:
		goto eG
	case 4:
		hy = J
		dH = ax
		goto be
	case 5:
		goto eH
	case 6:
		hw = J
		dF = ax
		goto bf
	case 7:
		goto eI
	}
eJ:
	hD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	os = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hE = hD + (os|dK)<<2
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	if hF != -1 {
		goto eL
	}
	a3 = 0
eM:
	goto eD
bg:
	or = int32(*(*int8)(unsafe.Add(a, uint32(hC))))
	dK = hB*33 + or
	goto eJ
bd:
	oq = int32(*(*int8)(unsafe.Add(a, uint32(dJ))))
	hB = hA*33 + oq
	hC = dJ + 1
	goto bg
bh:
	op = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	hA = hz*33 + op
	dJ = dI + 1
	goto bd
be:
	oo = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	hz = hy*33 + oo
	dI = dH + 1
	goto bh
bi:
	on = int32(*(*int8)(unsafe.Add(a, uint32(dG))))
	hy = hx*33 + on
	dH = dG + 1
	goto be
bf:
	om = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	hx = hw*33 + om
	dG = dF + 1
	goto bi
eI:
	ol = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[113]))))
	hw = J*33 + ol
	dF = dD - a2 + 1
	goto bf
eF:
	hB = J
	hC = ax
	goto bg
eG:
	hz = J
	dI = ax
	goto bh
eH:
	hx = J
	dG = ax
	goto bi
eL:
	bx = hD + hF
	ot = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if ot != dK|-2147483648 {
		goto D
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if dL == 0 {
		goto D
	}
	ou = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if ou != dE {
		goto D
	}
	m.StepsLeft = b - 1
	ov = Fn7207(m, dL+16, dD, dE)
	a = m.M
	b = m.StepsLeft
	if ov == 0 {
		a3 = bx
		goto eM
	}
D:
	hE = bx + 12
	goto eK
eE:
	m.StepsLeft = b - 1
	ox = Fn5109(m, a3, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	by = ox
	goto h
c:
	a6 = 0
	dV = 8477484
	dW = 21
	L = 5381
	t = a6
	a7 = a6
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = dW + a7
	if uint32(hX) < 8 {
		goto eO
	}
	af = 33
	o4 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[129]))))
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[130]))))
	o6 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[131]))))
	o7 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[132]))))
	o8 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[133]))))
	o9 = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[134]))))
	pa = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[135]))))
	pb = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[136]))))
	L = (((((((L*af+o4)*af+o5)*af+o6)*af+o7)*af+o8)*af+o9)*af+pa)*af + pb
	t = t + 8
	a7 = a7 + -8
	goto eN
bj:
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int64)(unsafe.Add(a, uint32(o3)+88)) = -1
	goto c
eP:
	if a5 == 0 {
		goto bj
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	if 6 < uint32(hT) {
		goto bj
	}
	if hT != 6 {
		goto eQ
	}
	oU = *(*int32)(unsafe.Add(a, uint32(a5)))
	az = 0
	hV = oU
eR:
	m.StepsLeft = b - 1
	qi = Fn7202(m, hV+16, 0, 10)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(l0)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int64)(unsafe.Add(a, uint32(oY)+88)) = qi
	if az == 0 {
		goto c
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if oZ&64 != 0 {
		goto c
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(az)))
	hW = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hW
	if hW != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, az)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto c
eC:
	ay = dM - a4
	switch hI {
	default:
		dT = K
	case 1:
		goto eS
	case 2:
		hN = K
		dS = ay
		goto bk
	case 3:
		goto eT
	case 4:
		hL = K
		dQ = ay
		goto bl
	case 5:
		goto eU
	case 6:
		hJ = K
		dO = ay
		goto bm
	case 7:
		goto eV
	}
eW:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	oQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hR = hQ + (oQ|dT)<<2
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if hS != -1 {
		goto eY
	}
	a5 = 0
eZ:
	goto eP
bn:
	oP = int32(*(*int8)(unsafe.Add(a, uint32(hP))))
	dT = hO*33 + oP
	goto eW
bk:
	oO = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	hO = hN*33 + oO
	hP = dS + 1
	goto bn
bo:
	oN = int32(*(*int8)(unsafe.Add(a, uint32(dR))))
	hN = hM*33 + oN
	dS = dR + 1
	goto bk
bl:
	oM = int32(*(*int8)(unsafe.Add(a, uint32(dQ))))
	hM = hL*33 + oM
	dR = dQ + 1
	goto bo
bp:
	oL = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	hL = hK*33 + oL
	dQ = dP + 1
	goto bl
bm:
	oK = int32(*(*int8)(unsafe.Add(a, uint32(dO))))
	hK = hJ*33 + oK
	dP = dO + 1
	goto bp
eV:
	oJ = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[121]))))
	hJ = K*33 + oJ
	dO = dM - a4 + 1
	goto bm
eS:
	hO = K
	hP = ay
	goto bn
eT:
	hM = K
	dR = ay
	goto bo
eU:
	hK = K
	dP = ay
	goto bp
eY:
	bz = hQ + hS
	oR = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if oR != dT|-2147483648 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	if dU == 0 {
		goto E
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if oS != dN {
		goto E
	}
	m.StepsLeft = b - 1
	oT = Fn7207(m, dU+16, dM, dN)
	a = m.M
	b = m.StepsLeft
	if oT == 0 {
		a5 = bz
		goto eZ
	}
E:
	hR = bz + 12
	goto eX
eQ:
	m.StepsLeft = b - 1
	hU = Fn5123(m, a5)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	az = hU
	hV = hU
	goto eR
i:
	pq = *(*int32)(unsafe.Add(a, uint32(l0)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr)+96)) = bB
	d4 = 8477506
	d5 = 21
	h9 = 0
	N = 5381
	u = h9
	a9 = h9
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = d5 + a9
	if uint32(ia) < 8 {
		goto e1
	}
	ag = 33
	ps = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))))
	pt = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[138]))))
	pu = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[139]))))
	pv = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[140]))))
	pw = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[141]))))
	px = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[142]))))
	py = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[143]))))
	pz = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[144]))))
	N = (((((((N*ag+ps)*ag+pt)*ag+pu)*ag+pv)*ag+pw)*ag+px)*ag+py)*ag + pz
	u = u + 8
	a9 = a9 + -8
	goto e0
e2:
	if a8 == 0 {
		bB = a6
		goto i
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if 6 < uint32(h8) {
		bB = 0
		goto i
	}
	if h8 != 4 {
		goto e3
	}
	pn = *(*int32)(unsafe.Add(a, uint32(a8)))
	bB = pn
	goto i
eO:
	aA = dV - a7
	switch hX {
	default:
		d2 = L
	case 1:
		goto e4
	case 2:
		h2 = L
		d1 = aA
		goto bq
	case 3:
		goto e5
	case 4:
		h0 = L
		dZ = aA
		goto br
	case 5:
		goto e6
	case 6:
		hY = L
		dX = aA
		goto bs
	case 7:
		goto e7
	}
e8:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	pj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h6 = h5 + (pj|d2)<<2
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if h7 != -1 {
		goto fa
	}
	a8 = 0
fb:
	goto e2
bt:
	pi = int32(*(*int8)(unsafe.Add(a, uint32(h4))))
	d2 = h3*33 + pi
	goto e8
bq:
	ph = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	h3 = h2*33 + ph
	h4 = d1 + 1
	goto bt
bu:
	pg = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	h2 = h1*33 + pg
	d1 = d0 + 1
	goto bq
br:
	pf = int32(*(*int8)(unsafe.Add(a, uint32(dZ))))
	h1 = h0*33 + pf
	d0 = dZ + 1
	goto bu
bv:
	pe = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	h0 = hZ*33 + pe
	dZ = dY + 1
	goto br
bs:
	pd = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	hZ = hY*33 + pd
	dY = dX + 1
	goto bv
e7:
	pc = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[129]))))
	hY = L*33 + pc
	dX = dV - a7 + 1
	goto bs
e4:
	h3 = L
	h4 = aA
	goto bt
e5:
	h1 = L
	d0 = aA
	goto bu
e6:
	hZ = L
	dY = aA
	goto bv
fa:
	bA = h5 + h7
	pk = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if pk != d2|-2147483648 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if d3 == 0 {
		goto F
	}
	pl = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if pl != dW {
		goto F
	}
	m.StepsLeft = b - 1
	pm = Fn7207(m, d3+16, dV, dW)
	a = m.M
	b = m.StepsLeft
	if pm == 0 {
		a8 = bA
		goto fb
	}
F:
	h6 = bA + 12
	goto e9
e3:
	m.StepsLeft = b - 1
	po = Fn5109(m, a8, 0)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	bB = po
	goto i
j:
	pO = *(*int32)(unsafe.Add(a, uint32(l0)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pP)+100)) = bD
	ed = 8464206
	ee = 13
	in = 0
	O = 5381
	v = in
	bb = in
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = ee + bb
	if uint32(io) < 8 {
		goto fd
	}
	ah = 33
	pQ = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[145]))))
	pR = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[146]))))
	pS = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[147]))))
	pT = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[148]))))
	pU = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[149]))))
	pV = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[150]))))
	pW = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[151]))))
	pX = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[152]))))
	O = (((((((O*ah+pQ)*ah+pR)*ah+pS)*ah+pT)*ah+pU)*ah+pV)*ah+pW)*ah + pX
	v = v + 8
	bb = bb + -8
	goto fc
fe:
	if ba == 0 {
		bD = a6
		goto j
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	if 6 < uint32(im) {
		bD = a6
		goto j
	}
	if im != 4 {
		goto ff
	}
	pL = *(*int32)(unsafe.Add(a, uint32(ba)))
	bD = pL
	goto j
e1:
	aB = d4 - a9
	switch ia {
	default:
		eb = N
	case 1:
		goto fg
	case 2:
		ig = N
		ea = aB
		goto bw
	case 3:
		goto fh
	case 4:
		id = N
		d8 = aB
		goto bx
	case 5:
		goto fi
	case 6:
		ib = N
		d6 = aB
		goto by
	case 7:
		goto fj
	}
fk:
	ij = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	pH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ik = ij + (pH|eb)<<2
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	if il != -1 {
		goto fm
	}
	ba = 0
fn:
	goto fe
bz:
	pG = int32(*(*int8)(unsafe.Add(a, uint32(ii))))
	eb = ih*33 + pG
	goto fk
bw:
	pF = int32(*(*int8)(unsafe.Add(a, uint32(ea))))
	ih = ig*33 + pF
	ii = ea + 1
	goto bz
bA:
	pE = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	ig = ie*33 + pE
	ea = d9 + 1
	goto bw
bx:
	pD = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	ie = id*33 + pD
	d9 = d8 + 1
	goto bA
bB:
	pC = int32(*(*int8)(unsafe.Add(a, uint32(d7))))
	id = ic*33 + pC
	d8 = d7 + 1
	goto bx
by:
	pB = int32(*(*int8)(unsafe.Add(a, uint32(d6))))
	ic = ib*33 + pB
	d7 = d6 + 1
	goto bB
fj:
	pA = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))))
	ib = N*33 + pA
	d6 = d4 - a9 + 1
	goto by
fg:
	ih = N
	ii = aB
	goto bz
fh:
	ie = N
	d9 = aB
	goto bA
fi:
	ic = N
	d7 = aB
	goto bB
fm:
	bC = ij + il
	pI = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if pI != eb|-2147483648 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if ec == 0 {
		goto G
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if pJ != d5 {
		goto G
	}
	m.StepsLeft = b - 1
	pK = Fn7207(m, ec+16, d4, d5)
	a = m.M
	b = m.StepsLeft
	if pK == 0 {
		ba = bC
		goto fn
	}
G:
	ik = bC + 12
	goto fl
ff:
	m.StepsLeft = b - 1
	pM = Fn5109(m, ba, 0)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	bD = pM
	goto j
fo:
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p9)+4)) = 1
	if bc == 0 {
		goto fp
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if qa != 4 {
		goto fq
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bc)))
	iz = qb
fr:
	qe = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qe)+4)) = iz
fp:
	qf = *(*int32)(unsafe.Add(a, uint32(l0)))
	qg = 1
	*(*uint8)(unsafe.Add(a, uint32(qf)+8)) = uint8(qg)
	goto I
fd:
	aC = ed - bb
	switch io {
	default:
		ek = O
	case 1:
		goto fs
	case 2:
		it = O
		ej = aC
		goto bC
	case 3:
		goto ft
	case 4:
		ir = O
		eh = aC
		goto bD
	case 5:
		goto fu
	case 6:
		ip = O
		ef = aC
		goto bE
	case 7:
		goto fv
	}
fw:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ix = iw + (p5|ek)<<2
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if iy != -1 {
		goto fy
	}
	bc = 0
fz:
	goto fo
bF:
	p4 = int32(*(*int8)(unsafe.Add(a, uint32(iv))))
	ek = iu*33 + p4
	goto fw
bC:
	p3 = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	iu = it*33 + p3
	iv = ej + 1
	goto bF
bG:
	p2 = int32(*(*int8)(unsafe.Add(a, uint32(ei))))
	it = is*33 + p2
	ej = ei + 1
	goto bC
bD:
	p1 = int32(*(*int8)(unsafe.Add(a, uint32(eh))))
	is = ir*33 + p1
	ei = eh + 1
	goto bG
bH:
	p0 = int32(*(*int8)(unsafe.Add(a, uint32(eg))))
	ir = iq*33 + p0
	eh = eg + 1
	goto bD
bE:
	pZ = int32(*(*int8)(unsafe.Add(a, uint32(ef))))
	iq = ip*33 + pZ
	eg = ef + 1
	goto bH
fv:
	pY = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[145]))))
	ip = O*33 + pY
	ef = ed - bb + 1
	goto bE
fs:
	iu = O
	iv = aC
	goto bF
ft:
	is = O
	ei = aC
	goto bG
fu:
	iq = O
	eg = aC
	goto bH
fy:
	bE = iw + iy
	p6 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if p6 != ek|-2147483648 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if el == 0 {
		goto H
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	if p7 != ee {
		goto H
	}
	m.StepsLeft = b - 1
	p8 = Fn7207(m, el+16, ed, ee)
	a = m.M
	b = m.StepsLeft
	if p8 == 0 {
		bc = bE
		goto fz
	}
H:
	ix = bE + 12
	goto fx
fq:
	m.StepsLeft = b - 1
	qc = Fn5109(m, bc, 0)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	iz = qc
	goto fr
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, aC, aD, y, o, H, p, z, I, f, q, J, K, L, N int32
	var O, aE, u, i, P, Q, R, aF, S, v, e, j, g, aG, T, aH int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, k, r, l int32
	var aI, ah, aJ, ai, aj, ak, A, al, am, an, ao, ap, B, C, w, n int32
	var s, aK, aL, aM, aq, D, ar, E, as, F, at, G, au, av, aw, ax int32
	var ay, az, aA, x, t, aN, aO, aP, aB, h int32
	_, _ = aG, aI
	if l1 == 0 {
		goto o
	}
	if l3 != 0 {
		goto p
	}
o:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - base.B2i32(uint32(l1) < uint32(l3))
p:
	d = l2 + l3
	c = l0 + l1
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	y = aC
	o = l0 + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y&255 != 48 {
		goto d
	}
	if uint32(c) <= uint32(o) {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if uint32((H+-48)&255) < 10 {
		y = H
		o = o + 1
		goto q
	}
d:
	p = l2 + 1
	z = aD
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z&255 != 48 {
		goto e
	}
	if uint32(d) <= uint32(p) {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32((I+-48)&255) < 10 {
		p = p + 1
		z = I
		goto r
	}
e:
	f = o + -1
	q = y
	J = z
	K = p + -1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = q & 255
	N = L + -9
	if 23 < uint32(N) {
		goto g
	}
	if int32(1)<<(uint(N)%32)&8388639 == 0 {
		goto g
	}
	O = f + 1
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	f = O
	q = aE
	goto f
b:
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return h
s:
	if uint32(c) <= uint32(t) {
		goto t
	}
	aB = 1
u:
	h = aB
	goto a
g:
	u = J
	i = K
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = u & 255
	Q = P + -9
	if 23 < uint32(Q) {
		goto w
	}
	if int32(1)<<(uint(Q)%32)&8388639 != 0 {
		R = i + 1
		aF = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
		u = aF
		i = R
		goto v
	}
w:
	if 9 < uint32((q+-48)&255) {
		goto h
	}
	if 9 < uint32((u+-48)&255) {
		goto h
	}
	if L == 48 {
		goto i
	}
	if P == 48 {
		goto i
	}
	S = 0
	v = S
	e = S
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + v
	g = f + v
	aG = base.B2i32(g == c)
	if g == c {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if uint32((T+-48)&255) < 10 {
		W = T
		goto z
	}
y:
	if j == d {
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	U = aH + -58
	if g == c {
		goto j
	}
	if uint32(U&255) < 246 {
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if 9 < uint32((V+-48)&255) {
		goto b
	}
	W = V
z:
	X = 1
	if j == d {
		h = X
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if 9 < uint32((Y+-48)&255) {
		h = X
		goto a
	}
	Z = 255
	aa = W & Z
	ab = Y & Z
	if uint32(ab) <= uint32(aa) {
		goto B
	}
	if e != 0 {
		goto C
	}
	ac = -1
D:
	ag = ac
E:
	v = v + 1
	e = ag
	goto x
k:
	if l4 == 0 {
		av = D
		aw = E
		goto F
	}
	F = D & 255
	if uint32(F+-97) < 26 {
		goto G
	}
	at = F
H:
	G = E & 255
	if uint32(G+-97) < 26 {
		goto I
	}
	au = G
J:
	av = at
	aw = au
F:
	ax = 255
	ay = av & ax
	az = aw & ax
	if uint32(ay) < uint32(az) {
		goto b
	}
	if uint32(ay) <= uint32(az) {
		goto K
	}
	m.StepsLeft = a
	return 1
h:
	D = q
	ar = f
	E = u
	as = i
	goto k
l:
	aK = base.B2i32(n == c)
	if n == c {
		goto m
	}
	if s == d {
		goto m
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	D = aM
	ar = n
	E = aL
	as = s
	goto k
L:
	n = f + k
	s = i + k
	goto l
c:
	if w == 0 {
		n = B
		s = C
		goto l
	}
	h = w
	goto a
i:
	k = 0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = i + k
	l = f + k
	aI = base.B2i32(l == c)
	if l == c {
		goto N
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if uint32((ah+-48)&255) < 10 {
		ak = ah
		goto O
	}
N:
	if r == d {
		goto L
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	ai = aJ + -58
	if l == c {
		goto n
	}
	if uint32(ai&255) < 246 {
		goto n
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if 9 < uint32((aj+-48)&255) {
		goto b
	}
	ak = aj
O:
	A = 1
	if r == d {
		h = A
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if 9 < uint32((al+-48)&255) {
		h = A
		goto a
	}
	am = 255
	an = ak & am
	ao = al & am
	if uint32(an) < uint32(ao) {
		goto b
	}
	if uint32(ao) < uint32(an) {
		h = A
		goto a
	}
	k = k + 1
	goto M
A:
	B = g
	C = j
	w = e
	goto c
j:
	if 246 <= uint32(U&255) {
		goto b
	}
	B = g
	C = j
	w = e
	goto c
B:
	ad = 1
	if uint32(ad) < uint32(e) {
		goto P
	}
	ae = ad
Q:
	if uint32(ab) < uint32(aa) {
		goto R
	}
	af = e
S:
	ag = af
	goto E
C:
	ac = e
	goto D
P:
	ae = e
	goto Q
R:
	af = ae
	goto S
n:
	if 245 < uint32(ai&255) {
		goto T
	}
	ap = 0
U:
	B = l
	C = r
	w = ap
	goto c
T:
	ap = -1
	goto U
m:
	if n == c {
		goto V
	}
	aq = 1
W:
	m.StepsLeft = a
	return aq
V:
	aq = aK&base.B2i32(s == d) + -1
	goto W
G:
	at = F & 95
	goto H
I:
	au = G & 95
	goto J
K:
	aA = 1
	x = as + aA
	t = ar + aA
	aN = base.B2i32(uint32(c) <= uint32(t))
	if uint32(c) <= uint32(t) {
		goto X
	}
	if !(uint32(d) <= uint32(x)) {
		aO = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
		aP = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
		f = t
		q = aP
		J = aO
		K = x
		goto f
	}
X:
	goto s
t:
	aB = aN&base.B2i32(uint32(d) <= uint32(x)) + -1
	goto u
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a1, c, a2, ah, a3, a4, O, ai, aj, ak, al, am, P, A, Q int32
	var R, S, a5, a6, a7, h, an, ao, t, B, a8, a9, ba, bb, T, bc int32
	var U, bd, be, d, bf, C, ap, bg, j, V, bh, u, bi, aq, ar, bj int32
	var as, at, au, bk, bl, bm, bn, av, D, bo, k, bp, aw, ax, bq, br int32
	var bs, bt, bu, v, ay, az, aA, bv, E, i, F, bw, aB, bx, by, aC int32
	var o, l, W, bz, bA, aD, aE, aF, bB, bC, G, bD, bE, aG, bF, bG int32
	var bH, w, aH, X, aI, aJ, bI, Y, H, I, bJ, bK, n, x, bL, J int32
	var Z, p, aK, bM, bN, aa, bO, aL, e, aM, aN, bP, bQ, ab, bR, aO int32
	var ac, aP, bS, bT, bU, aQ, bV, aR, aS, bW, f, g, bX, bY, q, bZ int32
	var aT, aU, b0, b1, b2, b3, b4, b5, r, K, b6, b7, b8, ad, b9, s int32
	var aV, aW, ca, cb, cc, cd, ce, L, cf, cg, ch, ci, y, aX, ae, af int32
	var ag, cj, aY, ck, cl, cm, cn, co, cp, cq, aZ, cr int32
	var N, cs, a0, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH int64
	_, _, _, _, _, _, _ = a8, a9, ba, b1, b3, cb, cd
	z = 0
	N = 0
	a1 = m.G0
	c = a1 - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = N
	if l2 != 1 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 284
	if l3 != 0 {
		goto u
	}
	ah = 8558109
v:
	m.StepsLeft = b - 1
	a3 = Fn3462(m, a2, ah, c+16)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto c
	}
	if l3 != 0 {
		goto w
	}
	O = 362
x:
	h = 0
	an = 330
	ao = O
	t = O
	B = 0
y:
	base.MemoryCopy(m, c+88, int32(11247672), int32(48))
	a8 = 376
	cs = *(*int64)(unsafe.Add(a, _consts[153]))
	a0 = 0
	*(*int64)(unsafe.Add(a, _consts[153])) = a0
	a9 = 384
	ct = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[154])) = a0
	ba = 392
	bb = *(*int32)(unsafe.Add(a, _consts[155]))
	T = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = T
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cs
	bc = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	U = Fn5419(m, bc, 4, T)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	d = Fn5419(m, be, 4, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if l2 != 1 {
		goto g
	}
	if l3 == 0 {
		goto g
	}
	C = c + 160
	ap = c + 232
z:
	base.MemoryCopy(m, int32(11247672), ap, int32(48))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, _consts[155])) = bg
	cu = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, _consts[154])) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, _consts[153])) = cv
h:
	j = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+284))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(bh) <= uint32(j) {
		goto B
	}
	u = V + j<<4
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bi == 7 {
		goto C
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aq != 10 {
		as = u
		at = aq
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bj
D:
	au = at & 255
	switch au {
	case 0:
		av = 8464064
		goto i
	default:
	case 2:
		goto E
	case 3:
		goto F
	case 8:
		goto G
	}
	m.StepsLeft = b - 1
	bn = Fn3416(m, au)
	a = m.M
	b = m.StepsLeft
	D = bn
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn3432(m, j+1, 8457245, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = j
	y = 0
d:
	aX = 0
	ae = aX
	af = aX
	ag = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(cj) <= uint32(ae) {
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+284))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+af)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+4)))
	if cm&128 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7239(m, aY)
	a = m.M
	b = m.StepsLeft
j:
	ae = ae + 1
	af = af + 16
	ag = ag + 4
	goto H
c:
	m.G0 = c + 288
	m.StepsLeft = b
	return
t:
	if l4|l3 != 0 {
		goto K
	}
	ak = 362
	al = 8558109
L:
	P = z
	A = 374
	Q = ak
	R = 0
	S = al
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 284
	m.StepsLeft = b - 1
	a6 = Fn3462(m, a5, S, c+32)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == -1 {
		goto c
	}
	h = P
	an = A
	ao = A
	t = Q
	B = R
	goto y
u:
	ah = 8476362
	goto v
a:
	m.StepsLeft = b
	return
w:
	O = 373
	goto x
l:
	am = 375
	if l3 != 0 {
		goto m
	}
	if l4 == 0 {
		goto m
	}
	P = c + 160
	A = am
	Q = 362
	R = c + 232
	S = ai
	goto k
K:
	ai = 8476362
	aj = 373
	if l3 == 0 {
		goto l
	}
	if l4 != 0 {
		goto l
	}
	ak = aj
	al = ai
	goto L
m:
	P = c + 136
	A = am
	Q = aj
	R = c + 184
	S = 8476158
	goto k
g:
	if uint32(l2) < 2 {
		goto h
	}
	if l4 == 0 {
		goto h
	}
	C = h
	ap = B
	goto z
B:
	G = *(*int32)(unsafe.Add(a, uint32(V)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if bD == 0 {
		goto n
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if bE&192 != 0 {
		goto n
	}
	aG = 1
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if bF == aG {
		w = aG
		aH = G
		goto M
	}
n:
	m.StepsLeft = b - 1
	bG = Fn5221(m, G)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	w = 0
	aH = bG
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	X = 1
	aI = base.B2i32(uint32(X) < uint32(l2))
	aJ = 0
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = 11247672
	H = aJ
	I = bI
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bJ == 0 {
		y = w
		goto d
	}
	if aI&base.B2i32(l4 != aJ) == 0 {
		goto N
	}
	base.MemoryCopy(m, Y, B, int32(48))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, _consts[155])) = bK
	cA = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, _consts[154])) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, _consts[153])) = cB
N:
	n = H
	x = 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(bL) <= uint32(x) {
		goto P
	}
	J = d + x<<2
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if l2&X == 0 {
		goto Q
	}
	p = Z
	aK = n
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bM == 0 {
		f = p
		g = aK
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aa = m.T0[t].(func(*base.Module, int32, int32) int32)(m, bN, p)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aa < 1 {
		f = p
		g = aa
		goto b
	}
	aL = p + 24
	*(*int32)(unsafe.Add(a, uint32(J))) = aL
	p = aL
	aK = aa
	goto R
C:
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aw = 24
	ax = bp*aw + aw
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bq&128 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	br = Fn5420(m, ax)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	v = br
T:
	ay = j << 2
	*(*int32)(unsafe.Add(a, uint32(d+ay))) = v
	az = U + ay
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bv&4 == 0 {
		goto U
	}
	E = aA
	i = v
	F = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(bw) <= uint32(F) {
		aE = i
		goto o
	}
	aB = E + 8
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bx == 0 {
		aC = i
		goto W
	}
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	cw = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(i))) = cw
	aC = i + 24
W:
	E = E + 16
	i = aC
	F = F + 1
	goto V
i:
	D = av
	goto e
F:
	av = 8477836
	goto i
E:
	D = 8481809
	goto e
G:
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	D = bm + 16
	goto e
S:
	m.StepsLeft = b - 1
	bt = Fn5415(m, ax)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	v = bt
	goto T
o:
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(aF) < 2 {
		goto X
	}
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn130(m, bB, aF, 24, ao, 376)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
X:
	j = j + 1
	goto A
U:
	o = aA
	l = v
	W = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(bz) <= uint32(W) {
		aE = l
		goto o
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if bA == 0 {
		aD = l
		goto Z
	}
	cx = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cz
	aD = l + 24
Z:
	o = o + 24
	l = aD
	W = W + 1
	goto Y
p:
	H = n
	I = r + 24
	goto f
q:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	s = b9 + 32
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(s+-12)))
	if aW != 0 {
		goto ab
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s+-16)))
	m.StepsLeft = b - 1
	cb = Fn5250(m, aV, ca)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ac:
	L = s + -8
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cf == 0 {
		y = w
		goto d
	}
	if l2 != 1 {
		goto ad
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d+x<<2)))
	m.StepsLeft = b - 1
	ch = m.T0[t].(func(*base.Module, int32, int32) int32)(m, L, cg)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if -1 < ch {
		H = ad
		I = L
		goto f
	}
ae:
	s = s + 24
	goto aa
P:
	if n != 0 {
		ad = n
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = b5
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = r + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+32))))
	if b6 == 0 {
		y = w
		goto d
	}
	if l2 == 1 {
		goto af
	}
	if aI == 0 {
		r = K
		goto r
	}
	goto p
b:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bX != 0 {
		goto ag
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bY + 24
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+-16))))
	if bZ == 0 {
		y = w
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(q+-4)))
	if aU != 0 {
		goto ai
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q+-8)))
	m.StepsLeft = b - 1
	b1 = Fn5250(m, aT, b0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aj:
	q = q + 24
	goto ah
Q:
	if uint32(l2) < 2 {
		f = Z
		g = n
		goto b
	}
	e = Z
	aM = n
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = e + 8
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bP == 0 {
		ac = aM
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ab = m.T0[an].(func(*base.Module, int32, int32) int32)(m, bQ, e)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if ab < 1 {
		ac = ab
		goto s
	}
	aO = e + 24
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	e = aO
	aM = ab
	goto ak
s:
	if ac != 0 {
		f = e
		g = ac
		goto b
	}
	aP = 0
	if l2 != 6 {
		f = e
		g = aP
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bS&255 == 0 {
		f = e
		g = aP
		goto b
	}
	if l3 == 0 {
		goto al
	}
	base.MemoryCopy(m, Y, c+232, int32(48))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, _consts[155])) = bT
	cC = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, _consts[154])) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, _consts[153])) = cD
al:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aQ = m.T0[t].(func(*base.Module, int32, int32) int32)(m, bU, e)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aR = 0
	aS = base.B2i32(aQ != aR)
	if l4 == aR {
		f = e
		g = aS
		goto b
	}
	if aQ == 0 {
		f = e
		g = aS
		goto b
	}
	base.MemoryCopy(m, Y, B, int32(48))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, _consts[155])) = bW
	cE = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, _consts[154])) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, _consts[153])) = cF
	f = e
	g = 1
	goto b
ag:
	if g != 0 {
		ad = g
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 24
	n = 0
	x = x + 1
	goto O
ai:
	m.StepsLeft = b - 1
	b3 = Fn5247(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto aj
af:
	m.StepsLeft = b - 1
	b7 = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r, K)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto p
	}
	r = K
	goto r
ab:
	m.StepsLeft = b - 1
	cd = Fn5247(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ac
ad:
	if uint32(X) < uint32(l2) {
		H = ad
		I = L
		goto f
	}
	goto ae
I:
	base.MemoryCopy(m, int32(11247672), c+88, int32(48))
	co = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, _consts[155])) = co
	cG = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, _consts[154])) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, _consts[153])) = cH
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, U)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cr + 1
	goto c
J:
	m.StepsLeft = b - 1
	Fn5416(m, aY)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aO, c, aP, ac, aQ, aR, ad, O, ae, af, ag, ah, y, z, r int32
	var A, B, aS, aT, aU, C, ai, e, aj, s, aV, aW, aX, aY, P, aZ int32
	var Q, a0, a1, d, a2, D, ak, a3, i, al, a4, t, a5, am, an, a6 int32
	var ao, ap, aq, a7, a8, a9, ba, ar, E, bb, j, bc, as, at, bd, be int32
	var bf, bg, bh, u, au, av, aw, bi, F, f, G, bj, ax, bk, bl, ay int32
	var l, k, R, bm, bn, az, aA, aB, bo, bp, bq, br, bs, S, bt, T int32
	var U, bu, bv, aC, v, H, bw, V, g, bx, n, aD, by, bz, W, bA int32
	var aE, o, aF, bB, bC, aG, bD, bE, p, I, bF, bG, bH, J, K, w int32
	var X, Y, bI, aH, bJ, bK, bL, aI, bM, bN, x, bO, h, aJ, aK, bP int32
	var bQ, bR, bS, bT, L, bU, bV, bW, aL, Z, aa, ab, bX, aM, bY, bZ int32
	var b0, b1, b2, b3, b4 int32
	var N, b5, aN, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck int64
	_, _, _, _, _, _ = aV, aW, aX, bx, bQ, bS
	q = 0
	N = 0
	aO = m.G0
	c = aO - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = N
	if l2 != 1 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 284
	if l3 != 0 {
		goto t
	}
	ac = 8558109
u:
	m.StepsLeft = b - 1
	aQ = Fn3462(m, aP, ac, c+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto e
	}
	ad = 0
	if l3 != 0 {
		goto v
	}
	O = 362
w:
	C = ad
	ai = 374
	e = ad
	aj = O
	s = O
x:
	base.MemoryCopy(m, c+88, int32(11247672), int32(48))
	aV = 376
	b5 = *(*int64)(unsafe.Add(a, _consts[153]))
	aN = 0
	*(*int64)(unsafe.Add(a, _consts[153])) = aN
	aW = 384
	b6 = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[154])) = aN
	aX = 392
	aY = *(*int32)(unsafe.Add(a, _consts[155]))
	P = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = P
	*(*uint8)(unsafe.Add(a, _consts[156])) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b5
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	Q = Fn5419(m, aZ, 4, P)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	d = Fn5419(m, a1, 4, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l2 != 1 {
		goto i
	}
	if l3 == 0 {
		goto i
	}
	D = c + 160
	ak = c + 232
y:
	base.MemoryCopy(m, int32(11247672), ak, int32(48))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, _consts[155])) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, _consts[154])) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[153])) = b8
j:
	i = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+284))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(a4) <= uint32(i) {
		goto A
	}
	t = al + i<<4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if a5 == 7 {
		goto B
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if am != 10 {
		ao = t
		ap = am
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	ao = an + 8
	ap = a6
C:
	aq = ap & 255
	switch aq {
	case 0:
		ar = 8464064
		goto k
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	ba = Fn3416(m, aq)
	a = m.M
	b = m.StepsLeft
	E = ba
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn3432(m, i+1, 8457245, c)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i
g:
	aL = 0
	Z = aL
	aa = aL
	ab = Q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(bX) <= uint32(Z) {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+284))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+aa)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+4)))
	if b0&128 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn7239(m, aM)
	a = m.M
	b = m.StepsLeft
l:
	Z = Z + 1
	aa = aa + 16
	ab = ab + 4
	goto G
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
s:
	ae = 374
	if l4|l3 != 0 {
		goto J
	}
	y = q
	z = 0
	r = ae
	A = 362
	B = 8558109
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 284
	m.StepsLeft = b - 1
	aT = Fn3462(m, aS, B, c+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == -1 {
		goto e
	}
	C = y
	ai = r
	e = z
	aj = r
	s = A
	goto x
t:
	ac = 8476362
	goto u
a:
	m.StepsLeft = b
	return
v:
	O = 373
	goto w
J:
	af = 8476362
	ag = 373
	if l3 == 0 {
		goto K
	}
	if l4 == 0 {
		y = q
		z = 0
		r = ae
		A = ag
		B = af
		goto h
	}
K:
	ah = 375
	if l3 != 0 {
		goto L
	}
	if l4 != 0 {
		y = c + 232
		z = c + 160
		r = ah
		A = 362
		B = af
		goto h
	}
L:
	y = c + 184
	z = c + 136
	r = ah
	A = ag
	B = 8476158
	goto h
i:
	if uint32(l2) < 2 {
		goto j
	}
	if l4 == 0 {
		goto j
	}
	D = e
	ak = C
	goto y
A:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	br = Fn5221(m, bq)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = br
	S = base.B2i32(1 < uint32(l2))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 11247672
	U = bt
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if bu == 0 {
		goto g
	}
	if S&base.B2i32(l4 != 0) == 0 {
		goto M
	}
	base.MemoryCopy(m, T, C, int32(48))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[155])) = bv
	cd = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[154])) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[153])) = ce
M:
	aC = 1
	v = aC
	H = aC
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(bw) <= uint32(H) {
		goto O
	}
	V = d + H<<2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	bx = base.B2i32(l2 != 1)
	if l2 != 1 {
		goto P
	}
	n = g
	aD = v
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if by == 0 {
		J = n
		K = g
		w = aD
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	W = m.T0[s].(func(*base.Module, int32, int32) int32)(m, bz, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if W < 1 {
		J = n
		K = g
		w = W
		goto d
	}
	aE = n + 24
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	n = aE
	aD = W
	goto Q
B:
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	as = 24
	at = bc*as + as
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bd&128 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	be = Fn5420(m, at)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	u = be
S:
	au = i << 2
	*(*int32)(unsafe.Add(a, uint32(d+au))) = u
	av = Q + au
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bi&4 == 0 {
		goto T
	}
	F = aw
	f = u
	G = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bj) <= uint32(G) {
		aA = f
		goto n
	}
	ax = F + 8
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bk == 0 {
		ay = f
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	b9 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(f))) = b9
	ay = f + 24
V:
	F = F + 16
	f = ay
	G = G + 1
	goto U
k:
	E = ar
	goto f
E:
	ar = 8477836
	goto k
D:
	E = 8481809
	goto f
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	E = a9 + 16
	goto f
R:
	m.StepsLeft = b - 1
	bg = Fn5415(m, at)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	u = bg
	goto S
n:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(aB) < 2 {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	Fn130(m, bo, aB, 24, aj, 376)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
W:
	i = i + 1
	goto z
T:
	l = aw
	k = u
	R = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bm) <= uint32(R) {
		aA = k
		goto n
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bn == 0 {
		az = k
		goto Y
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cc
	az = k + 24
Y:
	l = l + 24
	k = az
	R = R + 1
	goto X
o:
	U = p + 24
	goto m
b:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	h = bO
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if aK != 0 {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	bQ = Fn5250(m, aJ, bP)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
aa:
	L = h + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	if bU == 0 {
		goto g
	}
	if l2 != 1 {
		goto ab
	}
	m.StepsLeft = b - 1
	bV = m.T0[s].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		h = L
		goto p
	}
ac:
	U = h + 24
	goto m
c:
	v = x
	H = H + 1
	goto N
q:
	if l2 != 1 {
		goto ad
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if bI == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 24
	goto b
d:
	if w != 0 {
		x = w
		goto c
	}
	X = J
	Y = K
	goto q
O:
	if v == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	p = bE
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = p + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p+32))))
	if bF == 0 {
		goto g
	}
	if l2 == 1 {
		goto ae
	}
	if S == 0 {
		p = I
		goto r
	}
	goto o
P:
	if !(2 <= uint32(l2)) {
		J = g
		K = g
		w = v
		goto d
	}
	o = g
	aF = v
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if bB == 0 {
		J = g
		K = o
		w = aF
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aG = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, bC, o)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aG == 0 {
		X = g
		Y = o
		goto q
	}
	o = o + 24
	aF = aG
	goto af
ae:
	m.StepsLeft = b - 1
	bG = m.T0[s].(func(*base.Module, int32, int32) int32)(m, p, I)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto o
	}
	p = I
	goto r
ad:
	aH = 0
	switch l2 + -2 {
	case 0:
		goto b
	default:
		x = aH
		goto c
	case 4:
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if bJ == 0 {
		x = aH
		goto c
	}
	if l3 == 0 {
		goto ag
	}
	base.MemoryCopy(m, T, c+232, int32(48))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, _consts[155])) = bK
	cf = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, _consts[154])) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, _consts[153])) = cg
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aI = m.T0[s].(func(*base.Module, int32, int32) int32)(m, bL, Y)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if l4 == 0 {
		goto ah
	}
	if aI != 0 {
		base.MemoryCopy(m, T, C, int32(48))
		bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
		*(*int32)(unsafe.Add(a, _consts[155])) = bN
		ch = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, _consts[154])) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, _consts[153])) = ci
		x = -1
		goto c
	}
ah:
	if aI == 0 {
		goto b
	}
	x = -1
	goto c
Z:
	m.StepsLeft = b - 1
	bS = Fn5247(m, aJ, aK)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto aa
ab:
	if S == 0 {
		h = L
		goto p
	}
	goto ac
H:
	base.MemoryCopy(m, int32(11247672), c+88, int32(48))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, _consts[155])) = b2
	cj = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, _consts[154])) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, _consts[153])) = ck
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto e
I:
	m.StepsLeft = b - 1
	Fn5416(m, aM)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1342(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bh, c, J, ay, bi, K, L, bj, N, az, bk, bl, O, aA, aB int32
	var bm, bn, bo, P, Q, R, S, T, bp, i, j, bq, aC, aD, br, aE int32
	var aF, aG, bs, bt, bu, bv, aH, v, bw, g, bx, aI, by, aJ, bz, bA int32
	var bB, d, bC, bD, aK, U, aL, aM, V, bE, bF, w, x, y, W, z int32
	var bG, bH, bI, bJ, bK, aN, aO, bL, bM, bN, aP, aQ, aR, aS, bO, bP int32
	var e, bQ, bR, bS, bT, l, X, bU, f, bV, bW, bX, bY, aT, bZ, aU int32
	var r, b0, b1, b2, b3, b4, b5, b6, b7, aV, b8, b9, aW, ca, cb, cc int32
	var cd, ce, cf, Y, n, A, cg, k, B, o, ch, aX, aY, ci, aZ, a0 int32
	var a1, cj, ck, cl, cm, a2, C, cn, co, a3, a4, cp, cq, cr, Z, cs int32
	var ct, s, aa, p, D, a5, ab, cu, E, ac, cv, ad, a6, cw, ae, cx int32
	var a7, cy, F, af, cz, ag, a8, cA, ah, cB, a9, cC, cD, cE, cF, cG int32
	var cH, cI, ba, h, cJ, ai, t, aj, q, u, G, bb, ak, cK, H, al int32
	var cL, am, bc, cM, an, cN, ao, bd, cO, I, ap, cP, aq, be, cQ, ar int32
	var cR, as, bf, cS, cT, cU, bg, cV, cW, cX, at, au, cY, cZ, av, aw int32
	var c0, c1, c2, c3, c4, c5 int32
	var c6, c7 int64
	_, _, _, _, _, _, _ = bH, bW, ce, cE, cH, cT, c2
	ax = 0
	bh = m.G0
	c = bh - 128
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ax
	ay = 1
	if uint32(ay) < uint32(J) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	K = 0
	P = K
	Q = K
	R = ax
	S = ay
	T = K
g:
	m.StepsLeft = b - 1
	Fn3421(m, S, Q, R, P, T)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
o:
	i = l0 + 64
	j = J + -1
	if j != 1 {
		goto p
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bq == 7 {
		goto q
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC != 10 {
		aE = i
		aF = aC
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	aE = aD + 8
	aF = br
r:
	aG = aF & 255
	switch aG {
	case 0:
		aH = 8464064
		goto h
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	bv = Fn3416(m, aG)
	a = m.M
	b = m.StepsLeft
	v = bv
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn3432(m, 2, 8457245, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
n:
	L = l0 + 48
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bj != 1 {
		goto v
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
w:
	m.StepsLeft = b - 1
	Fn3458(m, c+44)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bn&8 == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	P = 0
	Q = J
	R = bo
	S = 11
	T = L
	goto g
a:
	m.StepsLeft = b
	return
v:
	az = 0
	m.StepsLeft = b - 1
	bk = Fn3457(m, L, az, c+64, c+44, az, c+112)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if O != 0 {
		goto x
	}
	aA = 13
y:
	if O != 0 {
		goto z
	}
	aB = 9
A:
	P = aA
	Q = 1
	R = O
	S = aB
	T = L
	goto g
x:
	aA = 0
	goto y
z:
	aB = 12
	goto A
p:
	Y = 0
	if Y < j {
		goto B
	}
	n = Y
C:
	m.StepsLeft = b - 1
	A = Fn5424(m, j, 4)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	k = i
	B = 0
	o = Y
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == B {
		goto E
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if ch == 7 {
		goto F
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aX != 10 {
		aZ = k
		a0 = aX
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	aZ = aY + 8
	a0 = ci
G:
	a1 = a0 & 255
	switch a1 {
	case 0:
		a2 = 8464064
		goto i
	default:
	case 2:
		goto H
	case 3:
		goto I
	case 8:
		goto J
	}
	m.StepsLeft = b - 1
	cm = Fn3416(m, a1)
	a = m.M
	b = m.StepsLeft
	C = cm
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	Fn3432(m, B+2, 8457245, c+16)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn5416(m, A)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bx == 0 {
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aI != 0 {
		goto L
	}
K:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if aJ&65280 == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bz + 1
	goto b
h:
	v = aH
	goto c
t:
	aH = 8477836
	goto h
s:
	v = 8481809
	goto c
u:
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	v = bu + 16
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 112
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bA&4 == 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	d = Fn5201(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn5205(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aK = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aM = 4
	V = aL + U
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = bF
	x = bE + U<<(uint(aM)%32)
	y = aK - U
	W = aL << (uint(aM) % 32)
	z = aK
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto O
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if bG == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	m.StepsLeft = b - 1
	bH = Fn4816(m, c+64, c+44)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bJ == 0 {
		goto Q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aQ = bK
	aR = z
R:
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(x))) = c6
	*(*int32)(unsafe.Add(a, uint32(x+8))) = aQ
	aS = 16
	w = w + aS
	x = x + aS
	y = y + -1
	W = W + -16
	z = aR
	goto N
M:
	m.StepsLeft = b - 1
	e = Fn5201(m, aI)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn5206(m, e)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = bT
	X = bS * 24
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bU == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bV = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	m.StepsLeft = b - 1
	bW = Fn4816(m, c+64, c+44)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bY == 0 {
		goto T
	}
	if f == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aT + 1
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = aT * 24
	r = bZ + aU
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(r))) = c7
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b1&64 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b2 & -17
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b3&64 != 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b4 + 1
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b5 == 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
		m.StepsLeft = b - 1
		b7 = Fn5286(m, f+16, b6)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = b7
	}
V:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aV
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = (aV | b9) << 2
	ca = *(*int32)(unsafe.Add(a, uint32(b8+aW)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cb+aW))) = aU
	cc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc + 1
k:
	l = l + 24
	X = X + -24
	goto S
O:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V + bP - (bO + z)
	goto b
P:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aP
	aQ = aP
	aR = z + 1
	goto R
Q:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aN
	aO = aN - y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aO
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bM - bL - y
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
U:
	m.StepsLeft = b - 1
	ce = Fn5239(m, e, bV, c+112)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto k
T:
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
B:
	n = j
	goto C
E:
	m.StepsLeft = b - 1
	cp = Fn5201(m, o)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cp
	cr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cr != 0 {
		goto X
	}
	Z = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == o {
		goto j
	}
	m.StepsLeft = b - 1
	cs = Fn5201(m, j)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cs
	s = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == n {
		goto aa
	}
	aa = A + s<<2
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = *(*int32)(unsafe.Add(a, uint32(i+s<<4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if uint32(a5) < uint32(p) {
		goto ab
	}
	ab = a5
ac:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cu&4 == 0 {
		goto ad
	}
	E = p
	ac = p << 4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == E {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ad = cv + ac
	a6 = ad + 8
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cw == 0 {
		goto af
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	cx = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	if a7&65280 == 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(aa))) = E + 1
m:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	cH = Fn5241(m, cG, c+24)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	s = s + 1
	goto Z
F:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+24))
	if uint32(o) < uint32(a3) {
		goto ah
	}
	a4 = o
ai:
	k = k + 16
	B = B + 1
	o = a4
	goto D
i:
	C = a2
	goto d
I:
	a2 = 8477836
	goto i
H:
	C = 8481809
	goto d
J:
	cj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	C = cl + 16
	goto d
ah:
	a4 = a3
	goto ai
X:
	ba = 0
	m.StepsLeft = b - 1
	h = Fn5419(m, j, 16, ba)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ai = ba
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == o {
		goto ak
	}
	t = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == n {
		goto am
	}
	aj = A + t<<2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	u = t << 4
	G = *(*int32)(unsafe.Add(a, uint32(i+u)))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if uint32(bb) < uint32(q) {
		goto an
	}
	ak = bb
ao:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if cK&4 == 0 {
		goto ap
	}
	H = q
	al = q << 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak != H {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h+u)+8)) = 1
e:
	t = t + 1
	goto al
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	goto m
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cE = Fn5241(m, cD, c+112)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Z = Z + 1
	goto Y
ab:
	ab = p
	goto ac
ad:
	F = p
	af = p * 24
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == F {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ag = cz + af
	a8 = ag + 8
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cA == 0 {
		goto at
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	cB = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	if a9&65280 == 0 {
		goto au
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(aa))) = F + 1
	goto m
af:
	E = E + 1
	ac = ac + 16
	goto ae
at:
	F = F + 1
	af = af + 24
	goto as
ak:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 112
	m.StepsLeft = b - 1
	cT = Fn4816(m, c+64, c+44)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if bg != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5416(m, A)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5253(m, cW)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	at = n
	au = h
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn5095(m, au)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	at = at + -1
	au = au + 16
	goto aw
an:
	ak = q
	goto ao
ap:
	I = q
	ap = q * 24
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak != I {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h+u)+8)) = 1
	goto e
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+16))
	am = cL + al
	bc = am + 8
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cM == 0 {
		goto aA
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	cN = *(*int32)(unsafe.Add(a, uint32(am+4)))
	ao = h + u
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	if bd&65280 == 0 {
		goto aB
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
	goto e
aA:
	H = H + 1
	al = al + 16
	goto aq
az:
	cP = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aq = cP + ap
	be = aq + 8
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cQ == 0 {
		goto aC
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	cR = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	as = h + u
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	if bf&65280 == 0 {
		goto aD
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(aj))) = I + 1
	goto e
aC:
	I = I + 1
	ap = ap + 24
	goto ay
f:
	if bg != 0 {
		ai = ai + 1
		goto aj
	}
	goto b
av:
	av = n
	aw = h
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn5095(m, aw)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	av = av + -1
	aw = aw + 16
	goto aE
ax:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c2 = Fn5241(m, c1, c+112)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, av, c, aw, ax, ay, H, az, aA, aB, aC, aD, I, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, J, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, q, a7, a8, a9, K int32
	var ba, bb, bc, bd, r, be, bf, bg, L, bh, bi, bj, bk, s, bl, bm int32
	var bn, N, bo, bp, bq, br, t, bs, bt, O, P, bu, bv, bw, u, bx int32
	var d, by, bz, bA, bB, h, bC, Q, bD, bE, R, bF, S, bG, w, T int32
	var l, bH, bI, bJ, bK, bL, bM, bN, bO, U, bP, V, x, y, W, f int32
	var e, n, X, g, bQ, bR, bS, bT, bU, bV, bW, bX, i, bY, Y, z int32
	var bZ, Z, A, b0, aa, B, b1, ab, C, b2, ac, D, b3, ad, ae, b4 int32
	var E, af, b5, ag, ah, v, b6, F, b7, b8, ai, aj, ak, b9, ca, al int32
	var cb, j, cc, am, an, cd, ao, ce, o, cf, G, ap, cg, ch, ci, k int32
	var cj, aq, ar, ck, as, cl, p, cm, at, cn, co int32
	var cp, cq, cr int64
	_, _ = bD, bN
	au = 0
	av = m.G0
	c = av - 448
	m.G0 = c
	base.MemoryFill(m, c+120, au, int32(328))
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, 8485335, 13, 1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9194496
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ax
	m.StepsLeft = b - 1
	H = Fn3530(m, c+120)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = H
	aA = 0
	base.MemoryFill(m, c+120, aA, int32(328))
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, 8485311, 23, 1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aC
	m.StepsLeft = b - 1
	I = Fn3530(m, c+120)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = H
	m.StepsLeft = b - 1
	Fn3528(m, I, 1, c+80)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = I
	aH = *(*int32)(unsafe.Add(a, _consts[159]))
	base.MemoryFill(m, c+120, aG, int32(328))
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, 8439373, 18, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aJ
	m.StepsLeft = b - 1
	J = Fn3526(m, c+120, aH, 8192)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = J
	aN = 0
	base.MemoryFill(m, c+120, aN, int32(328))
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, 8439467, 30, 1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aP
	m.StepsLeft = b - 1
	aS = Fn3526(m, c+120, J, 8192)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = aS
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[162]))
	base.MemoryFill(m, c+120, aU, int32(328))
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, 8451869, 22, 1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aX
	m.StepsLeft = b - 1
	a0 = Fn3526(m, c+120, aV, 8192)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = a0
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[157]))
	base.MemoryFill(m, c+120, a2, int32(328))
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, 8551643, 21, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9194576
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a5
	m.StepsLeft = b - 1
	q = Fn3526(m, c+120, 0, 8224)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a3
	m.StepsLeft = b - 1
	Fn3528(m, q, 1, c+64)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[164])) = q
	*(*int32)(unsafe.Add(a, uint32(q)+248)) = 381
	K = 11168176
	*(*int32)(unsafe.Add(a, uint32(q)+236)) = K
	base.MemoryCopy(m, K, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[165])) = 382
	*(*int32)(unsafe.Add(a, _consts[166])) = 383
	*(*int32)(unsafe.Add(a, _consts[167])) = 8
	ba = *(*int32)(unsafe.Add(a, _consts[157]))
	base.MemoryFill(m, c+120, a9, int32(328))
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, 8552744, 33, 1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9194848
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bc
	m.StepsLeft = b - 1
	r = Fn3526(m, c+120, 0, 8224)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ba
	m.StepsLeft = b - 1
	Fn3528(m, r, 1, c+48)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = r
	*(*int32)(unsafe.Add(a, uint32(r)+248)) = 384
	L = 11168284
	*(*int32)(unsafe.Add(a, uint32(r)+236)) = L
	base.MemoryCopy(m, L, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[169])) = 382
	*(*int32)(unsafe.Add(a, _consts[170])) = 383
	*(*int32)(unsafe.Add(a, _consts[171])) = 8
	bh = *(*int32)(unsafe.Add(a, _consts[157]))
	base.MemoryFill(m, c+120, bg, int32(328))
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, 8445270, 32, 1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9195120
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bj
	m.StepsLeft = b - 1
	s = Fn3526(m, c+120, 0, 8224)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	m.StepsLeft = b - 1
	Fn3528(m, s, 1, c+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+248)) = 385
	N = 11168392
	*(*int32)(unsafe.Add(a, uint32(s)+236)) = N
	base.MemoryCopy(m, N, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[173])) = 382
	*(*int32)(unsafe.Add(a, _consts[174])) = 383
	*(*int32)(unsafe.Add(a, _consts[175])) = 8
	bo = *(*int32)(unsafe.Add(a, _consts[158]))
	base.MemoryFill(m, c+120, bn, int32(328))
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, 8482503, 20, 1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9195360
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bq
	m.StepsLeft = b - 1
	t = Fn3526(m, c+120, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	m.StepsLeft = b - 1
	Fn3528(m, t, 1, c+16)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = t
	*(*int32)(unsafe.Add(a, uint32(t)+248)) = 386
	P = 11168500
	*(*int32)(unsafe.Add(a, uint32(t)+236)) = P
	base.MemoryCopy(m, P, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[177])) = 383
	*(*int32)(unsafe.Add(a, _consts[178])) = 8
	*(*int32)(unsafe.Add(a, _consts[179])) = O
	base.MemoryFill(m, c+120, O, int32(328))
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, 8440447, 17, 1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 9195424
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bv
	m.StepsLeft = b - 1
	u = Fn3526(m, c+120, 0, 8224)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	m.StepsLeft = b - 1
	d = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bA
	bB = int32(*(*uint16)(unsafe.Add(a, _consts[181])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bB)
	m.StepsLeft = b - 1
	h = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+29)) = uint8(Q)
	cp = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(h)+21)) = cp
	cq = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = h
	cr = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cr
	m.StepsLeft = b - 1
	bD = Fn3541(m, u, d, c+104, 129, Q, c+8)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R&64 != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto b
	}
	if R&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+248)) = 387
	T = 11168608
	*(*int32)(unsafe.Add(a, uint32(u)+236)) = T
	base.MemoryCopy(m, T, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[185])) = 388
	*(*int32)(unsafe.Add(a, _consts[186])) = 16
	*(*int32)(unsafe.Add(a, _consts[187])) = w
	m.StepsLeft = b - 1
	l = Fn411(m, 8391311, w, w)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, l, 8460290, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, l, 8505312, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, l, 8505301, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, l, 8460256, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = l
	m.StepsLeft = b - 1
	bN = Fn238(m, 8551717, 15, bM, 1, l1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn238(m, 8525844, 11, 1, 5, l1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[189]))
	x = 8478044
	y = 9
	W = 0
	f = 5381
	e = W
	n = W
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = y + n
	if uint32(X) < 8 {
		goto l
	}
	g = 33
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[191]))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[192]))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[193]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[194]))))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[196]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))))
	f = (((((((f*g+bQ)*g+bR)*g+bS)*g+bT)*g+bU)*g+bV)*g+bW)*g + bX
	e = e + 8
	n = n + -8
	goto k
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[198]))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+312))
	al = 2
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	m.StepsLeft = b - 1
	j = Fn222(m, aj+32, ca, al, base.B2i32(cb != al), ak, ak)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[198]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+344))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = an
	cd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if cd&64 != 0 {
		goto n
	}
	ao = 262
o:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ao
	ce = *(*int32)(unsafe.Add(a, uint32(am)+316))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ce
	m.StepsLeft = b - 1
	o = Fn5420(m, 64)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(o))) = 644245094401
	base.MemoryCopy(m, o+16, int32(8511370), int32(42))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+58)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = o
	ap = *(*int32)(unsafe.Add(a, _consts[198]))
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ap)+312))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	k = Fn222(m, U+24, ch, 2, base.B2i32(ci&-256 != 2147483392), G, G)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[198]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+340))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = ar
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if ck&64 != 0 {
		goto p
	}
	as = 262
q:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = as
	cl = *(*int32)(unsafe.Add(a, uint32(aq)+316))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = cl
	m.StepsLeft = b - 1
	p = Fn5420(m, 72)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 219043332096
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	base.MemoryCopy(m, p+16, int32(8551665), int32(51))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+67)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = p
	cn = *(*int32)(unsafe.Add(a, _consts[198]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+108))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = co
	m.G0 = c + 448
	m.StepsLeft = b
	return at
l:
	i = x - n
	switch X {
	default:
		E = f
	case 1:
		goto r
	case 2:
		ac = f
		D = i
		goto d
	case 3:
		goto s
	case 4:
		aa = f
		B = i
		goto e
	case 5:
		goto t
	case 6:
		Y = f
		z = i
		goto f
	case 7:
		goto u
	}
v:
	af = *(*int32)(unsafe.Add(a, uint32(V)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ag = af + (b5|E)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != -1 {
		goto x
	}
	ai = 0
y:
	goto m
g:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	E = ad*33 + b4
	goto v
d:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ad = ac*33 + b3
	ae = D + 1
	goto g
h:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ac = ab*33 + b2
	D = C + 1
	goto d
e:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	ab = aa*33 + b1
	C = B + 1
	goto h
i:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	aa = Z*33 + b0
	B = A + 1
	goto e
f:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	Z = Y*33 + bZ
	A = z + 1
	goto i
u:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))))
	Y = f*33 + bY
	z = x - n + 1
	goto f
r:
	ad = f
	ae = i
	goto g
s:
	ab = f
	C = i
	goto h
t:
	Z = f
	A = i
	goto i
x:
	v = af + ah
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if b6 != E|-2147483648 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if F == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if b7 != y {
		goto c
	}
	m.StepsLeft = b - 1
	b8 = Fn7207(m, F+16, x, y)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		ai = v
		goto y
	}
c:
	ag = v + 12
	goto w
n:
	ao = 6
	goto o
p:
	as = 6
	goto q
}
func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, c, b5, b6, b7, b8, b9, aH, aI, h, Y, aJ, aK, ca, cb, cc int32
	var aL, aM, Z, aN, aO, aP, cd, ce, y, aa, aQ, cf, aR, cg, z, I int32
	var aS, aT, ch, ci, cj, ck, cl, aU, cm, cn, aV, aW, co, aX, cp, cq int32
	var aY, cr, cs, aZ, ct, cu, cv, a0, cw, u, a1, J, cx, ab, cy, cz int32
	var a2, ak, i, j, K, A, cA, cB, L, a3, cC, p, a4, cD, a5, cE int32
	var a6, a7, a8, a9, cF, ba, bb, N, O, P, al, cG, cH, cI, cJ, bc int32
	var am, d, e, v, ac, cK, cL, cM, B, bd, be, bf, cN, q, cO, w int32
	var bg, cP, bh, bi, cQ, bj, bk, bl, bm, cR, bn, bo, cS, Q, R, C int32
	var cT, cU, cV, cW, bp, bq, br, bs, cX, k, l, S, ad, ae, an, bt int32
	var r, x, T, bu, cY, bv, bw, n, cZ, bx, f, ao, U, o, by, s int32
	var c0, c1, c2, c3, c4, c5, c6, c7, D, c8, bz, ap, c9, bA, aq, da int32
	var bB, ar, db, bC, as, dc, bD, at, dd, bE, bF, de, au, bG, df, bH int32
	var bI, af, dg, av, dh, di, V, dj, dk, bJ, dl, aw, E, ag, ax, bK int32
	var ay, dm, az, dn, bL, do, ah, bM, bN, bO, aA, aB, dp, dq, bP, dr int32
	var bQ, bR, bS, ds, W, ai, dt, du, bT, dv, aC, bU, aD, aj, dw, dx int32
	var bV, dy, bW, bX, bY, dz, dA, g, t, dB, dC, X, dD, dE, F, dF int32
	var bZ, b0, b1, b2, dG, dH, aE, aF, dI, b3, dJ, dK, aG, dL, dM, G int32
	var H, dN, dO, dP, dQ int32
	_ = cT
	b4 = m.G0
	c = b4 - 320
	m.G0 = c
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	switch b5 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	a1 = 4
	m.StepsLeft = b - 1
	J = Fn5424(m, int32(uint32(u+a1)>>2), a1)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ab = 0
	base.MemoryFill(m, c, ab, int32(256))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a2 = ab
	ak = cy
	i = 131072
	j = ab
	K = cz
	A = ab
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto x
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cA&4 == 0 {
		goto y
	}
	L = a2
	a3 = K + 16
z:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if cC == 0 {
		N = i
		O = j
		P = A
		goto e
	}
	if L != 0 {
		goto A
	}
	N = i
	O = j
	P = 1
e:
	a2 = L
	ak = ak + -1
	i = N
	j = O
	K = a3
	A = P
	goto w
b:
	m.G0 = c + 320
	m.StepsLeft = b
	return
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aH = 0
	aI = b8 + 1
	h = b9
	Y = aH
	aJ = aH
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = aI + -1
	if aK == 0 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ca&4 == 0 {
		goto C
	}
	aL = h + 16
	aM = Y + 1
	Z = aJ
	aN = Y
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aO == 0 {
		aI = aK
		h = aL
		Y = aM
		aJ = Z
		goto B
	}
	if Z != 0 {
		y = 0
		aa = Z
		aQ = aO
		goto E
	}
	m.StepsLeft = b - 1
	aP = Fn5115(m, aN)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	y = aP
	aa = aP
	aQ = ce
E:
	if aQ&255 != 6 {
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	z = 0
	I = cf
G:
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	switch aS {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aW = 16
	co = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	aX = Fn1479(m, l1, aa+aW, aS, I+aW, co, c)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	cq = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if cq&64 != 0 {
		goto J
	}
	aY = 262
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
f:
	if y == 0 {
		goto g
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cr&64 != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = cs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
g:
	if z == 0 {
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cu&64 != 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	a0 = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b6&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto b
C:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = h + 24
	aM = Y
	Z = cb
	aN = cc
	goto D
a:
	m.StepsLeft = b
	return
F:
	m.StepsLeft = b - 1
	aR = Fn5123(m, h)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	z = aR
	I = aR
	goto G
I:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(aa)+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	aU = Fn1478(m, l1, ck, I+16, cl, 1, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	cn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if cn&64 != 0 {
		goto L
	}
	aV = 262
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	goto f
H:
	aT = 0
	m.StepsLeft = b - 1
	Fn6840(m, aT, 2, 8471892, aT)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ci&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto f
L:
	aV = 6
	goto M
J:
	aY = 6
	goto K
x:
	if A&1 == 0 {
		S = l2
		ad = i
		ae = j
		goto N
	}
	al = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	Fn5199(m, c+276, cG, al, al)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bc = al
	am = cI
	d = i
	e = j
	v = cJ
	ac = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 0 {
		goto P
	}
	S = c + 276
	ad = d
	ae = e
N:
	if uint32(ae) < uint32(ad) {
		goto Q
	}
	an = l1 + 16
	bt = 0
	r = bt
	x = bt
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u-ad) < uint32(r) {
		goto S
	}
	T = an + r
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cY = *(*int32)(unsafe.Add(a, uint32(c+bu&252)))
	if int32(uint32(cY)>>(uint(bu&3)%32))&1 == 0 {
		G = r
		H = x
		goto d
	}
	bv = u - r
	if uint32(ae) < uint32(bv) {
		goto T
	}
	bw = bv
U:
	n = bw
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(ad) {
		G = r
		H = x
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J+n&-4)))
	if int32(uint32(cZ)>>(uint(n&3)%32))&1 == 0 {
		goto i
	}
	bx = 0
	f = 5381
	ao = bx
	U = bx
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = T + ao
	by = n + U
	if uint32(by) < 8 {
		goto X
	}
	s = 33
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(o+4))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(o+5))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(o+6))))
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(o+7))))
	f = (((((((f*s+c0)*s+c1)*s+c2)*s+c3)*s+c4)*s+c5)*s+c6)*s + c7
	ao = ao + 8
	U = U + -8
	goto W
y:
	cB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	L = cB
	a3 = K + 24
	goto z
A:
	p = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if p != 0 {
		goto Y
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn6840(m, a4, 2, 8471892, a4)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	N = i
	O = j
	P = A
	goto e
Y:
	if uint32(u) < uint32(p) {
		N = i
		O = j
		P = A
		goto e
	}
	a5 = J + p&-4
	cE = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = 1
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(cE) | int64(a6<<(uint(p&a7)%32)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	a9 = c + a8&252
	cF = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = int32(int64(a6<<(uint(a8&a7)%32)) | int64(cF))
	if uint32(p) < uint32(i) {
		goto Z
	}
	ba = i
aa:
	if uint32(j) < uint32(p) {
		goto ab
	}
	bb = j
ac:
	N = ba
	O = bb
	P = A
	goto e
Z:
	ba = p
	goto aa
ab:
	bb = p
	goto ac
P:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cK&4 == 0 {
		goto ad
	}
	B = bc
	bd = v + 16
	be = ac
	bf = ac + 1
ae:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if cN == 0 {
		k = d
		l = e
		goto c
	}
	if B != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	q = Fn5115(m, be)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(w) <= uint32(u) {
		goto ag
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bg&64 != 0 {
		k = d
		l = e
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		k = d
		l = e
		goto c
	}
	if bg&128 == 0 {
		bq = d
		br = e
		bs = q
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, q)
	a = m.M
	b = m.StepsLeft
	k = d
	l = e
c:
	bc = B
	am = am + -1
	d = k
	e = l
	v = bd
	ac = bf
	goto O
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	B = cL
	bd = v + 24
	be = cM
	bf = ac
	goto ae
j:
	m.StepsLeft = b - 1
	Fn5416(m, bs)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	k = bq
	l = br
	goto c
k:
	m.StepsLeft = b - 1
	cT = Fn5225(m, c+276, C, v)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if B != 0 {
		k = Q
		l = R
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if cV&64 != 0 {
		k = Q
		l = R
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	bp = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		k = Q
		l = R
		goto c
	}
	bq = Q
	br = R
	bs = C
	goto j
af:
	cS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if uint32(u) < uint32(cS) {
		k = d
		l = e
		goto c
	}
	Q = d
	R = e
	C = B
	goto k
ag:
	bi = J + w&-4
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 1
	bk = 3
	*(*int32)(unsafe.Add(a, uint32(bi))) = int32(int64(cQ) | int64(bj<<(uint(w&bk)%32)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	bm = c + bl&252
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = int32(int64(bj<<(uint(bl&bk)%32)) | int64(cR))
	if uint32(w) < uint32(d) {
		goto ah
	}
	bn = d
ai:
	if uint32(e) < uint32(w) {
		goto aj
	}
	bo = e
ak:
	Q = bn
	R = bo
	C = q
	goto k
ah:
	bn = w
	goto ai
aj:
	bo = w
	goto ak
Q:
	if S != c+276 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn5251(m, c+276)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
al:
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dP&64 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
d:
	r = G + 1
	x = H
	goto R
S:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if aC == 0 {
		goto an
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = u - x
	aj = bU + aD
	dw = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(aj) < uint32(dw) {
		bW = bU
		bX = aC
		goto ao
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+264, aj)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dy = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = dy
	bX = bV
ao:
	if aD == 0 {
		goto ap
	}
	base.MemoryCopy(m, bX+bW+16, an+x, aD)
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(bY+aj)+16)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = aj
	dA = *(*int32)(unsafe.Add(a, uint32(c)+268))
	g = *(*int32)(unsafe.Add(a, uint32(c)+264))
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(t) < uint32(dA) {
		goto aq
	}
	aF = g
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if dI&64 != 0 {
		goto as
	}
	b3 = 262
at:
	aG = b3
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	if S != c+276 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn5251(m, c+276)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
au:
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
T:
	bw = ae
	goto U
i:
	n = n + -1
	goto V
av:
	if V == 0 {
		goto i
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if dj != 6 {
		goto aw
	}
	dk = *(*int32)(unsafe.Add(a, uint32(V)))
	aw = dk
	E = 0
ax:
	ag = r - x
	ax = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if ax == 0 {
		az = ag
		goto ay
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = bK + ag
	dm = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(ay) < uint32(dm) {
		ah = ay
		bM = ax
		bN = bK
		goto az
	}
	az = ay
ay:
	m.StepsLeft = b - 1
	Fn5447(m, c+264, az)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+264))
	do = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ah = az
	bM = bL
	bN = do
az:
	if ag == 0 {
		goto aA
	}
	base.MemoryCopy(m, bM+bN+16, an+x, ag)
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = ah
	aA = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	aB = aA + ah
	dp = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(aB) < uint32(dp) {
		bQ = ah
		bR = bO
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+264, aB)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = dr
	bR = bP
aB:
	if aA == 0 {
		goto aC
	}
	bS = 16
	base.MemoryCopy(m, bR+bQ+bS, aw+bS, aA)
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = aB
	W = r + n
	ai = W + -1
	if E == 0 {
		G = ai
		H = W
		goto d
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if dt&64 != 0 {
		G = ai
		H = W
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	bT = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		G = ai
		H = W
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	G = ai
	H = W
	goto d
X:
	D = T - U
	switch by {
	default:
		au = f
	case 1:
		goto aD
	case 2:
		bD = f
		at = D
		goto m
	case 3:
		goto aE
	case 4:
		bB = f
		ar = D
		goto n
	case 5:
		goto aF
	case 6:
		bz = f
		ap = D
		goto o
	case 7:
		goto aG
	}
aH:
	bG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	df = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bH = bG + (df|au)<<2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI != -1 {
		goto aJ
	}
	V = 0
aK:
	goto av
p:
	de = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	au = bE*33 + de
	goto aH
m:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bE = bD*33 + dd
	bF = at + 1
	goto p
q:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bD = bC*33 + dc
	at = as + 1
	goto m
n:
	db = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bC = bB*33 + db
	as = ar + 1
	goto q
r:
	da = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bB = bA*33 + da
	ar = aq + 1
	goto n
o:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bA = bz*33 + c9
	aq = ap + 1
	goto r
aG:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	bz = f*33 + c8
	ap = T - U + 1
	goto o
aD:
	bE = f
	bF = D
	goto p
aE:
	bC = f
	as = D
	goto q
aF:
	bA = f
	aq = D
	goto r
aJ:
	af = bG + bI
	dg = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dg != au|-2147483648 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if av == 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if dh != n {
		goto h
	}
	m.StepsLeft = b - 1
	di = Fn7207(m, av+16, T, n)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		V = af
		goto aK
	}
h:
	bH = af + 12
	goto aI
aw:
	m.StepsLeft = b - 1
	bJ = Fn5123(m, V)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aw = bJ
	E = bJ
	goto ax
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dJ&64 != 0 {
		aG = 6
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dK + 1
	aG = 262
	goto l
aq:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dB&64 != 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if dC != 1 {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn5417(m, g, t&-8+24)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = t
	dE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dE & -513
	aE = X
t:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = t
	aF = aE
	goto ar
s:
	m.StepsLeft = b - 1
	F = Fn5415(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(t) < uint32(bZ) {
		goto aL
	}
	b0 = bZ
aM:
	b1 = b0 + 1
	if b1 == 0 {
		goto aN
	}
	b2 = 16
	base.MemoryCopy(m, F+b2, g+b2, b1)
aN:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dG&64 != 0 {
		aE = F
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dH + -1
	aE = F
	goto t
aL:
	b0 = t
	goto aM
as:
	b3 = 6
	goto at
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto b
}
func Fn1550(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, I, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var d, u, a0, a1, a2, a3, v, J, a4, a5, a6, a7, a8, a9, ba, K int32
	var bb, bc, L, w, h, s, N, bd, be, bf, O, l, P, Q, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, x, br, R, bs, bt, bu, bv int32
	var bw, bx, j, S, T, by, bz, i, U, V, bA, bB, e, bC, W, bD int32
	var bE, f, bF, y, X, Y, z, Z, aa, ab, A, bG, ac, bH, bI, ad int32
	var B, bJ, bK, bL, bM, bN, bO, ae, bP, C, bQ, bR, af, g, t, D int32
	var ag, bS, bT, bU, ah, ai, n, aj, ak, al, o, p, bV, bW, bX, bY int32
	var am, bZ, E, F, b0, an, q, r, b1, b2, b3, b4, b5, b6, b7, G int32
	var ao, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, k, ck, cl int32
	var cm, ap, cn, aq, co, cp, cq, cr, ar, cs, ct, cu, cv, cw, cx, as int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, at, cH, cI, H, au, cJ, cK int32
	var av, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ float64
	var c0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ax, aA, aC, aE, aH, aK, aO, aR, aW, aY, a0, a7, a9, bh, bj, bm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bo, bu, bw, bA, bL, b2, b4, b6, b9, cb, ce, ch, cl, cu, cz, cB
	_, _, _, _, _ = cL, cP, cT, cV, cX
	aw = m.G0
	c = aw - 400
	m.G0 = c
	if l1 < 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l1 + -1
	m.StepsLeft = b - 1
	ax = Fn6835(m, 8515465, c+384)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
n:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch az + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	default:
	}
	m.StepsLeft = b - 1
	cX = Fn2725(m, 8580125, 10)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
b:
	m.G0 = c + 400
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
x:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = cO
	m.StepsLeft = b - 1
	cP = Fn6835(m, 8572428, c+368)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1550(m, cR+8, l1+2)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if l1 < 2 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l1 + -1
	m.StepsLeft = b - 1
	cT = Fn6835(m, 8515465, c+352)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
y:
	m.StepsLeft = b - 1
	cV = Fn2725(m, 8571959, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
w:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	m.StepsLeft = b - 1
	at = Fn5264(m, 11252012, cG)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto z
	}
	H = 0
A:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = cK
	if H != 0 {
		goto B
	}
	av = 8449684
C:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cJ
	m.StepsLeft = b - 1
	cL = Fn6835(m, 8580381, c+336)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
v:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(T)+19)))
	if by&64 == S {
		i = S
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(T)+20))
	i = j + bz<<4 + 44
D:
	if i == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&32 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U | 32
F:
	m.StepsLeft = b - 1
	e = Fn3173(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+68))
	m.StepsLeft = b - 1
	f = m.T0[bE].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(X) < 1073741824 {
		z = 8581403
		goto G
	}
	if X&1073741824 != 0 {
		goto H
	}
	Y = 8569310
I:
	z = Y
G:
	Z = f + 16
	aa = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if e == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab&32 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	A = Fn5215(m, e)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if A != bG {
		ad = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab & -33
	B = A
i:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(c+320))) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = z
	m.StepsLeft = b - 1
	bL = Fn6835(m, 8571989, c+304)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bN&64 != 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
j:
	C = l1 + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = 0
	g = bR
	t = af
	D = bQ
	ag = af
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto M
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bS&4 == 0 {
		goto N
	}
	ah = t + 1
	ai = g + 16
	n = ag
	aj = t
O:
	ak = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if al == 12 {
		goto P
	}
	if al != 0 {
		q = g
		r = ak
		goto e
	}
c:
	g = ai
	t = ah
	D = D + -1
	ag = n
	goto L
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		goto k
	}
	if u&32 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a0 = Fn2725(m, 8580368, 12)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
t:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aN
	m.StepsLeft = b - 1
	aO = Fn6835(m, 8568105, c+48)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	aR = Fn2725(m, I+16, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aT == 0 {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	m.StepsLeft = b - 1
	aW = Fn6835(m, 8580421, c+32)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
s:
	cZ = *(*float64)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cZ
	m.StepsLeft = b - 1
	aK = Fn6837(m, 8580580, c+16)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	m.StepsLeft = b - 1
	aH = Fn6835(m, 8580569, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	aE = Fn2725(m, 8573299, 5)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	aC = Fn2725(m, 8580506, 11)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	aA = Fn2725(m, 8580520, 12)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
R:
	m.StepsLeft = b - 1
	aY = Fn2725(m, 8573120, 11)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
k:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a3&4 != 0 {
		goto S
	}
	v = 8581403
T:
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a4 == 0 {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = a6 + -1
	m.StepsLeft = b - 1
	a7 = Fn6835(m, 8571962, c+128)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
V:
	K = l1 + 1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = 0
	w = bb
	h = bc
	s = L
	N = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto X
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bd&4 == 0 {
		goto Y
	}
	O = s
	l = N
	P = s + 1
	Q = h + 16
Z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bg == 0 {
		goto aa
	}
	if l != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = K
	m.StepsLeft = b - 1
	bh = Fn6835(m, 8579665, c+80)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
ac:
	m.StepsLeft = b - 1
	Fn1550(m, h, l1+2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
aa:
	w = w + -1
	h = Q
	s = P
	N = l
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u | 32
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
	goto k
S:
	v = 8569746
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = J
	m.StepsLeft = b - 1
	a9 = Fn6835(m, 8572098, c+112)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto V
X:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&64 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x & -97
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	R = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
f:
	if l1 < 2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 + -1
	m.StepsLeft = b - 1
	bu = Fn6835(m, 8515465, c+64)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
ae:
	m.StepsLeft = b - 1
	bw = Fn2725(m, 8571959, 2)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
Y:
	be = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	O = bf
	l = be
	P = s
	Q = h + 24
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	m.StepsLeft = b - 1
	bj = Fn6835(m, 8566267, c+96)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	bm = Fn2725(m, l+16, bl)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bo = Fn6835(m, 8579676, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto ac
ad:
	if x&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V | 32
	goto F
g:
	m.StepsLeft = b - 1
	bA = Fn2725(m, 8580368, 12)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
E:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if V&32 == 0 {
		goto af
	}
	goto g
H:
	Y = 8569131
	goto I
d:
	if l1 < 2 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l1 + -1
	m.StepsLeft = b - 1
	cz = Fn6835(m, 8515465, c+144)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
ag:
	m.StepsLeft = b - 1
	cB = Fn2725(m, 8571959, 2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if i == 0 {
		goto ah
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cD & -33
	goto b
J:
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c+176))) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = z
	m.StepsLeft = b - 1
	cu = Fn6835(m, 8571989, c+160)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cw&64 != 0 {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	as = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto d
h:
	B = ad
	goto i
K:
	ac = 11252608
	if e == ac {
		m.StepsLeft = b - 1
		bH = Fn5215(m, ac)
		a = m.M
		b = m.StepsLeft
		B = bH
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ad = bI
	goto h
M:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cq&64 != 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
N:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = t
	ai = g + 24
	n = bT
	aj = bU
	goto O
e:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if b1 != 0 {
		goto ai
	}
	if r == 0 {
		goto c
	}
ai:
	if n != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = C
	m.StepsLeft = b - 1
	b2 = Fn6835(m, 8579665, c+224)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
ak:
	if r == 0 {
		goto l
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cj != 0 {
		goto l
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = c0
	m.StepsLeft = b - 1
	k = Fn4904(m, c+216)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = k + 16
	m.StepsLeft = b - 1
	cl = Fn6835(m, 8580453, c+192)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ap&64 != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto c
	}
	if ap&128 == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
P:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		q = o
		r = ak
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if bV&64 == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bW = Fn125(m, p, o)
	a = m.M
	b = m.StepsLeft
	E = bW
an:
	if E == 0 {
		goto ao
	}
	F = E
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if b0&33554431 != 0 {
		an = F
		goto aq
	}
ao:
	an = 0
aq:
	q = o
	r = an
	goto e
am:
	bX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+180))
	am = *(*int32)(unsafe.Add(a, uint32(bY+(o-p+-32)>>2)))
	if am != 0 {
		F = am
		goto ap
	}
	m.StepsLeft = b - 1
	bZ = Fn3233(m, p, o)
	a = m.M
	b = m.StepsLeft
	E = bZ
	goto an
aj:
	m.StepsLeft = b - 1
	b4 = Fn4906(m, n, c+392, c+396, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = C
	m.StepsLeft = b - 1
	b6 = Fn6835(m, 8519240, c+288)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if G == 0 {
		goto ar
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+396))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b8 != 42 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = ao
	m.StepsLeft = b - 1
	b9 = Fn6835(m, 8502097, c+256)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
m:
	cg = *(*int32)(unsafe.Add(a, _consts[200]))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, 8579677, 4)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ak
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = cd
	m.StepsLeft = b - 1
	ce = Fn6835(m, 8565687, c+240)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto m
as:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = ao
	m.StepsLeft = b - 1
	cb = Fn6835(m, 8480567, c+272)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto m
l:
	m.StepsLeft = b - 1
	Fn1550(m, q, l1+2)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto c
al:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto c
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cE & -33
	goto b
z:
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	H = cI
	goto A
B:
	av = H
	goto C
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var j, aD, k, l, n, o, aE, aF, p, aG, aH, aI, q, r, aJ, aK int32
	var aL, s, g, h, aM, aN, t, u, aO, b, aP, v, aQ, w, x, aR int32
	var aS, y, z, A, aT, aU, B, aV, aW, aX, aY, e, C, D, aZ, a0 int32
	var a1, E, F, a2, a3, G, a4, H, a5, a6, I, J, K, L, a7, a8 int32
	var N, a9, ba, bb, bc, O, bd, P, Q, be, bf, R, S, T, bg, bh int32
	var U, bi, bj, bk, bl, bm, bn, bo, V, W, X, bp, bq, Y, br, bs int32
	var bt, bu, Z, aa, ab, ac, bv, bw, ad, bx, by, bz, bA, bB, ae, i int32
	var af, bC, bD, ag, ah, ai, bE, aj, ak, bF, bG, bH, bI, bJ, bK, al int32
	var bL, am, an, ao, bM, ap, aq, bN, bO, bP, bQ, ar, bR, as, bS, at int32
	var au, av, bT, bU, bV, bW, aw, bX, bY, bZ, b0, b1, f, b2, ax, b3 int32
	var ay, az, aA, b4, b5, aB, b6, b7, b8, b9, ca, cb, aC, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	j = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aD != j {
		goto h
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == k {
		d = j
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n+o) <= uint32(aE) {
		goto n
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aF)
b:
	m.StepsLeft = c
	return 15
c:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c
	return 1
f:
	m.StepsLeft = c
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if r == 0 {
		goto o
	}
	if uint32(l2) <= uint32(q) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aK) <= uint32(aJ) {
		goto b
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aL)
	s = 1
p:
	g = s
	h = r
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch g {
	case 0:
		goto q
	default:
	}
	b = h
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch aP {
	case 0:
		goto s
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
	default:
	}
a:
	g = 0
	h = b
	goto i
n:
	p = n << 2
	if p == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aG+o<<2, l, p)
z:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH + aI
	goto h
e:
	aC = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aC
	d = aC
	goto f
o:
	if uint32(l2) <= uint32(q) {
		goto c
	}
	s = 0
	goto p
q:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aN) <= uint32(aM) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + u
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	g = u
	h = aO
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	ax = 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if b3 != ax {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 0 {
		d = ax
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(az+aA) <= uint32(b4) {
		goto B
	}
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(b5)
	goto b
C:
	f = 1
	goto g
D:
	f = 0
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch bQ + -36 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
j:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bR + -1
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(as)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bS
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == as {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(au+av) <= uint32(bT) {
		goto G
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bV)
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bW)
	goto b
x:
	switch b&255 + -36 {
	case 0, 4:
		goto H
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bK + -1
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(al)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bL
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == al {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(an+ao) <= uint32(bM) {
		goto I
	}
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(ap)
	goto b
w:
	Z = b & 255
	if Z != 27 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab+ac) <= uint32(bv) {
		goto K
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bw)
	goto b
v:
	if b&255 != 27 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bm) < uint32(l2) {
		goto a
	}
	goto e
u:
	O = b & 255
	if O != 27 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bd) < uint32(l2) {
		goto a
	}
	goto e
t:
	e = b & 255
	if uint32(e+-14) < 2 {
		goto k
	}
	if e == 126 {
		goto N
	}
	if e != 92 {
		goto O
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ+D<<2))) = 165
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(a0) {
		d = C
		goto f
	}
	goto a
s:
	v = b & 255
	if v != 27 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aQ) < uint32(l2) {
		goto a
	}
	goto e
P:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(w)
	if base.I32_extend8_s(b) < w {
		goto l
	}
	if 253 < uint32((b+-16)&255) {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aR+x<<2))) = v
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(aS) {
		goto c
	}
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(z+A) <= uint32(aT)) {
		aU = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aU)
		goto b
	}
	B = z << 2
	if B == 0 {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aV+A<<2, y, B)
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW + aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(aY) {
		goto c
	}
	goto a
k:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == I {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(K+L) <= uint32(a7) {
		goto R
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a8)
	goto b
S:
	G = 0
	if base.I32_extend8_s(b) < G {
		goto k
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(a4)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a5+H<<2))) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a6) < uint32(l2) {
		goto a
	}
	d = G
	goto f
N:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+F<<2))) = 8254
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a3) < uint32(l2) {
		goto a
	}
	d = E
	goto f
O:
	if e != 27 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a1) < uint32(l2) {
		goto a
	}
	goto e
R:
	N = K << 2
	if N == 0 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a9+L<<2, J, N)
T:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bc) {
		goto c
	}
	goto a
M:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(P)
	if 62 < uint32((b+-33)&255) {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(be+Q<<2))) = O + 65344
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bf) < uint32(l2) {
		goto a
	}
	d = P
	goto f
U:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(S+T) <= uint32(bg)) {
		bh = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bh)
		goto b
	}
	U = S << 2
	if U == 0 {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bi+T<<2, R, U)
V:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj + bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bl) {
		goto c
	}
	goto a
L:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bn)
	if 93 < uint32((b+-33)&255) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bo) < uint32(l2) {
		goto a
	}
	goto e
W:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(W+X) <= uint32(bp)) {
		bq = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bq)
		goto b
	}
	Y = W << 2
	if Y == 0 {
		goto X
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, br+X<<2, V, Y)
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bs + bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bu) {
		goto c
	}
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((b+-33)&255) {
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ae = Z + bB*94 + -3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	i = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	if i == 2097151 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bC+af<<2))) = i
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bD) {
		goto c
	}
	goto a
K:
	ad = ab << 2
	if ad == 0 {
		goto Y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bx+ac<<2, aa, ad)
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = by + bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bA) {
		goto c
	}
	goto a
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(ah+ai) <= uint32(bE)) {
		aj = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aj)
		*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aj)
		goto b
	}
	ak = ah << 2
	if ak == 0 {
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bF+ai<<2, ag, ak)
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG + bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bI) {
		goto c
	}
	goto a
H:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bJ) < uint32(l2) {
		goto a
	}
	goto e
I:
	aq = an << 2
	if aq == 0 {
		goto aa
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bN+ao<<2, am, aq)
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bO + bP
	goto a
ab:
	if ar == 66 {
		goto D
	}
	goto j
E:
	if b&253 != 64 {
		goto j
	}
	f = 3
	goto g
F:
	ar = b & 255
	switch ar + -73 {
	case 0:
		f = 2
		goto g
	case 1:
		goto C
	default:
		goto ab
	}
G:
	aw = au << 2
	if aw == 0 {
		goto ac
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bX+av<<2, at, aw)
ac:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b0 + b1
	b = bY
	goto r
A:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(cb) {
		goto e
	}
	goto a
B:
	aB = az << 2
	if aB == 0 {
		goto ad
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b6+aA<<2, ay, aB)
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b7 + b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b9) {
		goto c
	}
	goto a
	goto a
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, ac, H, aH, ad, b3, b4, ae, aI, I, b5, b6, af, aJ, aK int32
	var b7, aL, b8, b9, e, j, d, p, J, aM, i, aN, q, K, ca, aO int32
	var aP, cb, cc, aQ, cd, ce, ag, cf, cg, L, z, f, h, aR, ch, g int32
	var aS, ci, cj, ah, ck, cl, aT, ai, aU, cm, aV, cn, co, cp, aW, cq int32
	var N, aX, aY, aj, aZ, cr, a0, cs, ct, cu, cv, cw, cx, a1, cy, O int32
	var a2, a3, ak, a4, cz, a5, cA, cB, cC, al, u, a6, cD, cE, cF, cG int32
	var a7, cH, am, cI, a8, an, a9, cJ, ba, cK, cL, cM, cN, bb, bc, ao int32
	var ap, A, k, v, cO, cP, cQ, bd, cR, be, cS, cT, cU, bf, bg, cV int32
	var aq, P, cW, cX, bh, r, cY, cZ, ar, c0, as, c1, bi, at, bj, c2 int32
	var bk, c3, c4, c5, bl, c6, bm, c7, c8, c9, da, db, bn, au, av, B int32
	var l, w, dc, dd, de, bo, df, bp, dg, dh, di, bq, br, dj, aw, Q int32
	var dk, dl, bs, s, dm, bt, dn, ax, do, bu, ay, bv, dp, bw, dq, dr int32
	var ds, dt, du, dv, bx, az, dw, by, aA, bz, dx, bA, dy, dz, dA, dB int32
	var dC, dD, C, D, x, dE, dF, dG, dH, bB, bC, dI, dJ, dK, dL, dM int32
	var bD, bE, R, bF, S, bG, T, bH, U, bI, E, bJ, aB, dN, bK, dO int32
	var dP, dQ, dR, dS, t, bL, dT, dU, V, aC, bM, F, bN, W, bO, aD int32
	var dV, dW, dX, dY, bP, dZ, X, aE, bQ, G, bR, Y, bS, aF, d0, d1 int32
	var d2, d3, bT, d4, n, o, d5, bU, Z, aG, bV, bW, bX, aa, y, bY int32
	var d6, d7, bZ, b0, b1, d8, d9, ab int32
	_, _, _, _, _, _, _, _, _, _ = ca, co, ct, cB, cL, c4, dr, dz, dK, dT
	b2 = m.G0
	c = b2 - 1040
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1024)) = l2
	ac = c + 1024
	H = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if H != 0 {
		goto T
	}
	af = c
	aJ = ac
	aK = c
U:
	b7 = 47
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(b7)
	aL = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = aL
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	e = b9
	j = aJ
	d = aK
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(e) {
		goto V
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = base.I32_extend8_s(p)
	if -1 < J {
		goto W
	}
	aM = c + 1024
	i = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	q = aN & 255
	if aN < 0 {
		goto X
	}
	K = 1
	ca = base.B2i32(l3-i < K)
	if l3-i < K {
		goto Y
	}
	aO = i + K
Z:
	if l3-i < K {
		goto aa
	}
	aP = q
ab:
	z = aO
	f = aP
m:
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	if 2096991 < uint32(f+-160) {
		goto ac
	}
	h = 0
	if 1114111 < uint32(f) {
		g = h
		goto b
	}
	if f&2095104 == 55296 {
		g = h
		goto b
	}
	if uint32(f+-64976) < 32 {
		g = h
		goto b
	}
	if uint32(f+-65534) < 2 {
		g = h
		goto b
	}
	if uint32(f+-131070) < 2 {
		g = h
		goto b
	}
	if uint32(f+-196606) < 2 {
		g = h
		goto b
	}
	if uint32(f+-262142) < 2 {
		g = h
		goto b
	}
	if uint32(f+-327678) < 2 {
		g = h
		goto b
	}
	if uint32(f+-393214) < 2 {
		g = h
		goto b
	}
	if uint32(f+-458750) < 2 {
		g = h
		goto b
	}
	if uint32(f+-524286) < 2 {
		g = h
		goto b
	}
	if uint32(f+-589822) < 2 {
		g = h
		goto b
	}
	if uint32(f+-655358) < 2 {
		g = h
		goto b
	}
	if uint32(f+-720894) < 2 {
		g = h
		goto b
	}
	if uint32(f+-786430) < 2 {
		g = h
		goto b
	}
	if uint32(f+-851966) < 2 {
		g = h
		goto b
	}
	if uint32(f+-917502) < 2 {
		g = h
		goto b
	}
	if uint32(f+-983038) < 2 {
		g = h
		goto b
	}
	if uint32(f+-1048574) < 2 {
		g = h
		goto b
	}
	if uint32(f+-1114110) < 2 {
		g = h
		goto b
	}
	aS = 1
ad:
	if aS != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	ci = Fn2262(m, l0, e, 19)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		t = d
		goto e
	}
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if uint32(j) <= uint32(ah+(ck-e)*3+1) {
		goto af
	}
	bV = j
	bW = ah
	bX = d
ag:
	aa = e
	y = bW
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if uint32(bY) <= uint32(aa) {
		goto ai
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	d7 = 37
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(d7)
	bZ = 1
	b0 = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(d6<<(uint(b0)%32))+uint32(_consts[202])))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(y+bZ))) = uint8(d8)
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(y+b0))) = uint8(d9)
	aa = aa + bZ
	y = y + 3
	goto ah
n:
	m.G0 = c + 1040
	m.StepsLeft = b
	return ab
c:
	ab = 0
	goto n
T:
	if uint32(c+H+2) <= uint32(ac) {
		ae = H
		aI = ac
		I = c
		goto aj
	}
	aH = H + 1024
	m.StepsLeft = b - 1
	ad = Fn1958(m, aH)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ae = b4
	aI = ad + aH
	I = ad
aj:
	if ae == 0 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, I, b5, ae)
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	af = I + b6
	aJ = aI
	aK = I
	goto U
a:
	m.StepsLeft = b
	return 0
u:
	aG = Z + aT
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = aG + (cl - d)
	bV = Z + ai
	bW = aG
	bX = Z
	goto ag
d:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	bU = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1024)) = bU
	e = bU
	j = n
	d = o
	goto r
v:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	if aF != 0 {
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d0 != 7 {
		goto f
	}
	switch G - Y + -2 {
	case 0:
		goto w
	case 1:
		goto al
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = G
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = aF + bT
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if uint32(d4+bT) < uint32(l3) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = aF + 2
am:
	n = bR
	o = bS
	goto d
x:
	aE = X + aY
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = aE
	bQ = aE + (aX - d)
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = bQ
	G = aE
	bR = X + aj
	Y = bQ
	bS = X
	goto v
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	if aD != 0 {
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dV != 7 {
		goto g
	}
	switch F - W + -2 {
	case 0:
		goto z
	case 1:
		goto an
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = F
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = aD + bP
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if uint32(dZ+bP) < uint32(l3) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = aD + 2
ao:
	n = bN
	o = bO
	goto d
A:
	aC = V + a3
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = aC
	bM = aC + (a2 - d)
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = bM
	F = aC
	bN = V + ak
	W = bM
	bO = V
	goto y
e:
	bL = 0
	if t == c {
		ab = bL
		goto n
	}
	m.StepsLeft = b - 1
	dT = Fn1961(m, t)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ab = bL
	goto n
B:
	dN = 37
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dN)
	bK = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[202])))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(dO)
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = E + 3
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	m.StepsLeft = b - 1
	dR = Fn2262(m, l0, dQ, 19)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		n = bJ
		o = aB
		goto d
	}
	t = aB
	goto e
C:
	bI = U + a8
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = bI + (cI - d)
	E = bI
	bJ = U + an
	aB = U
	goto B
D:
	bH = T + bi
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = bH + (c1 - d)
	n = T + at
	o = T
	goto d
E:
	bG = S + bu
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = bG + (do - d)
	n = S + ay
	o = S
	goto d
F:
	bF = R + by
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = bF + (dw - d)
	n = R + aA
	o = R
	goto d
G:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1024)) = bE
	e = bE
	goto r
H:
	if C == 0 {
		goto ap
	}
	if uint32(x) <= uint32(D) {
		bC = C
		goto aq
	}
ap:
	if C != 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dE != 7 {
		goto h
	}
	switch x - D + -2 {
	case 0:
		goto I
	case 1:
		goto ar
	default:
	}
h:
	bB = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = bB
	bC = bB
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = bC
	m.StepsLeft = b - 1
	dI = Fn2277(m, l1, d, x-d)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		t = d
		goto e
	}
	if d == c {
		goto as
	}
	m.StepsLeft = b - 1
	dK = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
as:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	ab = dM
	goto n
V:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	C = dD
	D = dC
	x = dB
	goto H
W:
	if p == 92 {
		goto at
	}
	if p != 47 {
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	cq = 47
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cq)
	N = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = N
	aX = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	if uint32(j) <= uint32(N) {
		goto au
	}
	G = N
	bR = j
	Y = aX
	bS = d
	goto v
X:
	if q&224 != 192 {
		goto av
	}
	if l3-i < 2 {
		L = l3
		goto o
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	z = i + 2
	f = q<<6&1984 | cb&127
	goto m
Y:
	aO = l3
	goto Z
aa:
	aP = 2097151
	goto ab
o:
	z = L
	f = 2097151
	goto m
av:
	if q&240 != 224 {
		goto aw
	}
	if l3-i < 3 {
		L = l3
		goto o
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aQ = 127
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	z = i + 3
	f = cc&aQ<<6 | q<<12&61440 | cd&aQ
	goto m
aw:
	if q&248 != 240 {
		goto ax
	}
	if l3-i < 4 {
		L = l3
		goto o
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ag = 127
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	z = i + 4
	f = ce&ag<<12 | q<<18&1835008 | cf&ag<<6 | cg&ag
	goto m
ax:
	L = i + 1
	goto o
b:
	aS = g
	goto ad
ac:
	aR = 255
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f&aR)+uint32(_consts[203]))))
	g = base.B2i32(ch != aR)
	goto b
af:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	aT = ah - d
	ai = aT << 1
	if d != c {
		goto ay
	}
	m.StepsLeft = b - 1
	aU = Fn1958(m, ai)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aU == 0 {
		goto c
	}
	Z = aU
	goto u
ay:
	m.StepsLeft = b - 1
	aV = Fn1959(m, d, ai)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aV != 0 {
		Z = aV
		goto u
	}
	m.StepsLeft = b - 1
	co = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto c
J:
	if l4 == 0 {
		goto K
	}
	if base.B2i32(J == 63)|base.B2i32(J == 35) == 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	u = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	if a6 != 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cD != 7 {
		goto i
	}
	switch u - al + -2 {
	case 0:
		goto L
	case 1:
		goto az
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = u
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = a7
	C = a7
	D = u
	x = u
	goto H
at:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cv == 1 {
		goto J
	}
	m.StepsLeft = b - 1
	cw = Fn2262(m, l0, e, 22)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		t = d
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	cy = 47
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cy)
	O = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = O
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	if uint32(j) <= uint32(O) {
		goto aA
	}
	F = O
	bN = j
	W = a2
	bO = d
	goto y
au:
	aY = N - d
	aj = aY << 1
	if d != c {
		goto aB
	}
	m.StepsLeft = b - 1
	aZ = Fn1958(m, aj)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aZ == 0 {
		goto c
	}
	X = aZ
	goto x
aB:
	m.StepsLeft = b - 1
	a0 = Fn1959(m, d, aj)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if a0 != 0 {
		X = a0
		goto x
	}
	m.StepsLeft = b - 1
	ct = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
aA:
	a3 = O - d
	ak = a3 << 1
	if d != c {
		goto aC
	}
	m.StepsLeft = b - 1
	a4 = Fn1958(m, ak)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if a4 == 0 {
		goto c
	}
	V = a4
	goto A
aC:
	m.StepsLeft = b - 1
	a5 = Fn1959(m, d, ak)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if a5 != 0 {
		V = a5
		goto A
	}
	m.StepsLeft = b - 1
	cB = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
K:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[204]))))
	if cH&16 == 0 {
		goto aD
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if uint32(am+4) < uint32(j) {
		E = am
		bJ = j
		aB = d
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	a8 = am - d
	an = a8 << 1
	if d != c {
		goto aE
	}
	m.StepsLeft = b - 1
	a9 = Fn1958(m, an)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if a9 == 0 {
		goto c
	}
	U = a9
	goto C
L:
	m.StepsLeft = b - 1
	cF = Fn2271(m, al, u)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto i
	}
	cG = 58
	*(*uint8)(unsafe.Add(a, uint32(al)+1)) = uint8(cG)
	goto i
az:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(u+-1))))
	if cE != 47 {
		goto i
	}
	goto L
aD:
	if p == 37 {
		goto aF
	}
	if p != 46 {
		goto aG
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if cN != bb {
		ar = bb
		goto aH
	}
	bc = c + 1028
	ao = c + 1032
	ap = c + 1036
	A = 3
	k = e
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(k) {
		goto s
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v == 92 {
		goto aJ
	}
	if v != 47 {
		goto M
	}
s:
	if uint32(0-A) < 4294967294 {
		r = e
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cR != 7 {
		goto N
	}
	be = 1
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cS != be {
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	cU = Fn2276(m, d+1, cT+-1)
	a = m.M
	b = m.StepsLeft
	if cU != 0 {
		goto p
	}
	if A == 1 {
		bg = be
		goto O
	}
p:
	r = k
j:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if r != cY {
		bD = r
		goto G
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	ar = cZ
aH:
	c0 = 46
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(c0)
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = as
	if uint32(as) < uint32(j) {
		n = j
		o = d
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	bi = as - d
	at = bi << 1
	if d != c {
		goto aK
	}
	m.StepsLeft = b - 1
	bj = Fn1958(m, at)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bj == 0 {
		goto c
	}
	T = bj
	goto D
aE:
	m.StepsLeft = b - 1
	ba = Fn1959(m, d, an)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if ba != 0 {
		U = ba
		goto C
	}
	m.StepsLeft = b - 1
	cL = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto c
aG:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[203]))))
	if dt != 255 {
		goto aL
	}
	m.StepsLeft = b - 1
	du = Fn2262(m, l0, e, 19)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		t = d
		goto e
	}
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(J)
	az = bx + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = az
	if uint32(az) < uint32(j) {
		n = j
		o = d
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	by = az - d
	aA = by << 1
	if d != c {
		goto aM
	}
	m.StepsLeft = b - 1
	bz = Fn1958(m, aA)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if bz == 0 {
		goto c
	}
	R = bz
	goto F
aF:
	if l3-e < 3 {
		goto P
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[205]))))
	if c6 == 255 {
		goto P
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[205]))))
	if c7 != 255 {
		goto aN
	}
P:
	m.StepsLeft = b - 1
	c8 = Fn2262(m, l0, e, 19)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto k
	}
	t = d
	goto e
M:
	if l4 == 0 {
		goto aO
	}
	if base.B2i32(v == 63)|base.B2i32(v == 35) != 0 {
		goto s
	}
aO:
	if v == 46 {
		bd = k
		goto aP
	}
	if v != 37 {
		r = e
		goto j
	}
	if uint32(l3) < uint32(k+3) {
		r = e
		goto j
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cP != 50 {
		r = e
		goto j
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if cQ|32 != 101 {
		r = e
		goto j
	}
	bd = k + 2
aP:
	A = A + -1
	k = bd + 1
	goto aI
aJ:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cO != 1 {
		goto s
	}
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg + -1
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = cV
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = aq + -1
	if uint32(P) <= uint32(d) {
		goto aR
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-2))))
	if cW != 47 {
		aq = P
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = P
	bh = P
aS:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh
	goto p
N:
	if A != 1 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bf == 0 {
		goto p
	}
	bg = bf
	goto O
aR:
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	bh = cX
	goto aS
aK:
	m.StepsLeft = b - 1
	bk = Fn1959(m, d, at)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if bk != 0 {
		T = bk
		goto D
	}
	m.StepsLeft = b - 1
	c4 = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto c
k:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	dn = 37
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(dn)
	ax = bt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = ax
	if uint32(ax) < uint32(j) {
		n = j
		o = d
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	bu = ax - d
	ay = bu << 1
	if d != c {
		goto aT
	}
	m.StepsLeft = b - 1
	bv = Fn1958(m, ay)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if bv == 0 {
		goto c
	}
	S = bv
	goto E
aN:
	if bl != 50 {
		goto k
	}
	if bm|32 != 101 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+1032))
	db = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if da != db {
		goto k
	}
	bn = c + 1028
	au = c + 1032
	av = c + 1036
	B = 3
	l = e
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(l) {
		goto t
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == 92 {
		goto aV
	}
	if w != 47 {
		goto Q
	}
t:
	if uint32(0-B) < 4294967294 {
		s = e
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if df != 7 {
		goto R
	}
	bp = 1
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if dg != bp {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	di = Fn2276(m, d+1, dh+-1)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		goto q
	}
	if B == 1 {
		br = bp
		goto S
	}
q:
	s = l
l:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if s != dm {
		bD = s
		goto G
	}
	goto k
Q:
	if l4 == 0 {
		goto aW
	}
	if base.B2i32(w == 63)|base.B2i32(w == 35) != 0 {
		goto t
	}
aW:
	if w == 46 {
		bo = l
		goto aX
	}
	if w != 37 {
		s = e
		goto l
	}
	if uint32(l3) < uint32(l+3) {
		s = e
		goto l
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if dd != 50 {
		s = e
		goto l
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if de|32 != 101 {
		s = e
		goto l
	}
	bo = l + 2
aX:
	B = B + -1
	l = bo + 1
	goto aU
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dc != 1 {
		goto t
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(av))) = br + -1
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = dj
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aw + -1
	if uint32(Q) <= uint32(d) {
		goto aZ
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aw+-2))))
	if dk != 47 {
		aw = Q
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	bs = Q
a0:
	*(*int32)(unsafe.Add(a, uint32(au))) = bs
	goto q
R:
	if B != 1 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if bq == 0 {
		goto q
	}
	br = bq
	goto S
aZ:
	dl = *(*int32)(unsafe.Add(a, uint32(bn)))
	bs = dl
	goto a0
aT:
	m.StepsLeft = b - 1
	bw = Fn1959(m, d, ay)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bw != 0 {
		S = bw
		goto E
	}
	m.StepsLeft = b - 1
	dr = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
aM:
	m.StepsLeft = b - 1
	bA = Fn1959(m, d, aA)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if bA != 0 {
		R = bA
		goto F
	}
	m.StepsLeft = b - 1
	dz = Fn1961(m, d)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	dG = Fn2271(m, D, x)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto h
	}
	dH = 58
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(dH)
	goto h
ar:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(x+-1))))
	if dF != 47 {
		goto h
	}
	goto I
z:
	m.StepsLeft = b - 1
	dX = Fn2271(m, W, F)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto g
	}
	dY = 58
	*(*uint8)(unsafe.Add(a, uint32(W)+1)) = uint8(dY)
	goto g
an:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F+-1))))
	if dW != 47 {
		goto g
	}
	goto z
w:
	m.StepsLeft = b - 1
	d2 = Fn2271(m, Y, G)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		goto f
	}
	d3 = 58
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(d3)
	goto f
al:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(G+-1))))
	if d1 != 47 {
		goto f
	}
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = y
	e = bY
	j = bV
	d = bX
	goto r
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var b4, c, b5, f, b6, aB, b7, aC, aD, O, A, b8, aE, ad, b9, aF int32
	var aG, aH, e, p, B, C, ca, aI, P, g, D, aJ, aK, aL, cb, aM int32
	var aN, aO, aP, h, E, u, aQ, cc, ae, aR, v, F, af, aS, aT, aU int32
	var cd, aV, ce, ag, ah, aW, aX, cf, cg, aY, aZ, a0, a1, a2, w, a3 int32
	var a4, ch, a5, ci, a6, cj, ck, x, G, Q, cl, a7, y, R, S, ai int32
	var a8, a9, aj, ba, cm, bb, cn, bc, bd, be, bf, co, cp, T, bg, bh int32
	var bi, bj, cq, cr, cs, ct, cu, cv, bk, bl, bm, cw, bn, cx, cy, bo int32
	var cz, cA, bp, cB, cC, ak, q, al, z, bq, br, cD, bs, cE, bt, bu int32
	var U, am, r, V, W, cF, an, bv, ao, s, i, k, cG, ap, cH, cI int32
	var bw, aq, bx, ar, by, bz, X, cJ, H, j, t, l, cK, bA, bB, cL int32
	var bC, bD, bE, cM, cN, cO, cP, cQ, as, bF, I, at, bG, bH, au, Y int32
	var av, bI, cR, bJ, Z, aa, ab, J, cS, cT, K, L, bK, cU, bL, bM int32
	var bN, aw, bO, bP, ac, bQ, ax, bR, bS, cV, bT, cW, bU, bV, n, o int32
	var bW, cX, bX, d int32
	var bY, bZ, b0, ay, b1, az, N, b2, cY, aA, b3, cZ int64
	_, _, _ = cu, cG, cS
	b4 = m.G0
	c = b4 - 64
	m.G0 = c
	if uint32(l2) <= uint32(l1) {
		goto l
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if b5 != 91 {
		goto l
	}
	f = l2 + -1
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if b6 == 93 {
		goto G
	}
	m.StepsLeft = a - 1
	aB = Fn2262(m, l0, f, 9)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aB != 0 {
		goto H
	}
	aC = 12
I:
	d = aC
b:
	m.G0 = c + 64
	m.StepsLeft = a
	return d
i:
	d = 0
	goto b
c:
	m.StepsLeft = a - 1
	bW = Fn2262(m, l0, n, o)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if bW != 0 {
		goto J
	}
	bX = 12
K:
	d = bX
	goto b
m:
	if bV-O == 16 {
		goto i
	}
	n = bU
	o = 14
	goto c
n:
	if B != 0 {
		goto L
	}
	bU = bO
	bV = aw
	goto m
o:
	aw = bN
	bO = bM
	goto n
d:
	m.StepsLeft = a - 1
	bK = Fn2262(m, l0, K, L)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if bK != 0 {
		goto M
	}
	bL = 12
N:
	d = bL
	goto b
p:
	K = v
	L = 16
	goto d
l:
	if l5&1 == 0 {
		goto O
	}
	w = l1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(w) {
		goto P
	}
	a3 = w + 1
	a4 = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	if a4 < 0 {
		w = a3
		goto q
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(a4)+uint32(_consts[206]))))
	if ch == 255 {
		w = a3
		goto q
	}
	m.StepsLeft = a - 1
	a5 = Fn2262(m, l0, w, 3)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if a5 != 0 {
		goto Q
	}
	a6 = 12
R:
	d = a6
	goto b
G:
	aD = 4
	*(*int32)(unsafe.Add(b, uint32(l3))) = aD
	O = l3 + aD
	A = l1 + 1
	if uint32(A) < uint32(f) {
		goto S
	}
	bU = A
	bV = O
	goto m
a:
	m.StepsLeft = a
	return 0
H:
	aC = aB
	goto I
S:
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if b8 == 58 {
		goto T
	}
	aF = A
	aG = 0
	aH = 0
U:
	e = aF
	p = aG
	B = aH
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = O + p
	if uint32(f) <= uint32(e) {
		bM = e
		bN = C
		goto o
	}
	if p != 16 {
		goto V
	}
	n = e
	o = 11
	goto c
T:
	aE = 10
	ad = l1 + 2
	if !(uint32(ad) < uint32(f)) {
		n = A
		o = aE
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if b9 != 58 {
		n = ad
		o = aE
		goto c
	}
	aF = l1 + 3
	aG = 2
	aH = l3 + 6
	goto U
V:
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ca == 58 {
		goto W
	}
	aI = 0
	P = aI
	g = aI
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = e + g
	if 3 < uint32(g) {
		goto s
	}
	if uint32(f) <= uint32(D) {
		goto s
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+uint32(_consts[205]))))
	if aK == 255 {
		aM = aJ
		goto t
	}
	P = P<<4 | aK
	g = g + 1
	goto X
t:
	aN = aM & 255
	if aN == 58 {
		goto Y
	}
	if aN == 46 {
		goto Z
	}
	a2 = e + g
aa:
	n = a2
	o = 13
	goto c
s:
	if uint32(D) < uint32(f) {
		goto ab
	}
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	aw = C + 2
	bO = D
	goto n
W:
	if B != 0 {
		n = e
		o = 12
		goto c
	}
	aL = p + 2
	e = e + 1
	p = aL
	B = O + aL
	goto r
ab:
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aM = cb
	goto t
ac:
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	e = a1
	p = p + 2
	goto r
Y:
	a0 = e + g
	a1 = a0 + 1
	if uint32(a1) < uint32(f) {
		goto ac
	}
	a2 = a0 + 1
	goto aa
Z:
	aO = e + g
	if g == 0 {
		n = aO
		o = 16
		goto c
	}
	aP = aO - g
	if !(uint32(p) <= 12) {
		n = aP
		o = 15
		goto c
	}
	h = aP
	E = C
	u = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= uint32(h) {
		goto ae
	}
	if u == 0 {
		aR = h
		goto af
	}
	aQ = 16
	if 3 < uint32(u) {
		K = h
		L = aQ
		goto d
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if cc&255 != 46 {
		K = h
		L = aQ
		goto d
	}
	ae = h + 1
	if uint32(f) <= uint32(ae) {
		aZ = ae
		goto u
	}
	aR = ae
af:
	v = aR
	F = 65535
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if 245 < uint32((af+-58)&255) {
		goto ah
	}
	aS = 65535
	if F&aS != aS {
		aW = v
		aX = F
		goto v
	}
	goto p
u:
	K = aZ
	L = 18
	goto d
ae:
	if u == 4 {
		bM = h
		bN = E
		goto o
	}
	aZ = h
	goto u
v:
	cf = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	cg = cf<<8 + aX
	*(*uint16)(unsafe.Add(b, uint32(E))) = uint16(cg)
	if u&-3 == 1 {
		goto ai
	}
	aY = 0
aj:
	h = aW
	E = E + aY
	u = u + 1
	goto ad
ak:
	aW = ah
	aX = ag
	goto v
ah:
	aT = 65535
	aU = F & aT
	if aU == aT {
		goto al
	}
	if aU == 0 {
		goto p
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[207]))))
	aV = base.I32_extend16_s(F*10 + cd)
	if aV <= 255 {
		ag = aV
		goto w
	}
	K = v
	L = 17
	goto d
w:
	ah = v + 1
	if uint32(ah) < uint32(f) {
		v = ah
		F = ag
		goto ag
	}
	goto ak
al:
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[207]))))
	ag = ce
	goto w
ai:
	aY = 2
	goto aj
O:
	x = l3 + 4
	G = l2 - l1
	m.StepsLeft = a - 1
	Q = Fn2263(m, x, l4, G+1)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if l5&2 == 0 {
		goto am
	}
	if Q != 0 {
		d = Q
		goto b
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(x)))
	y = l1
	R = l5
	S = a7
	ai = a7
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(y) {
		goto ao
	}
	a8 = y + 1
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a9 != 37 {
		T = a9
		goto e
	}
	aj = 37
	ba = y + 3
	if uint32(l2) < uint32(ba) {
		T = aj
		goto e
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(cm)+uint32(_consts[205]))))
	if bb == 255 {
		T = aj
		goto e
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(y)+2)))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(cn)+uint32(_consts[205]))))
	if bc == 255 {
		T = aj
		goto e
	}
	bd = 4
	be = base.I32_extend8_s(bc | bb<<(uint(bd)%32))
	if be < 0 {
		goto ap
	}
	bf = R
aq:
	bg = ba
	bh = bf
	bi = be
ar:
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(bi)
	bj = 1
	y = bg
	R = bh
	S = S + bj
	ai = ai + bj
	goto an
P:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 2
	m.StepsLeft = a - 1
	cj = Fn2266(m, l1, l2, l3+4, l4, 1)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d = cj
	goto b
Q:
	a6 = a5
	goto R
j:
	ak = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if ak != 0 {
		goto as
	}
	d = 12
	goto b
x:
	if bk&4 == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if bl != 0 {
		bo = bl
		goto at
	}
	m.StepsLeft = a - 1
	bm = Fn2227(m)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = bm
	m.StepsLeft = a - 1
	bn = Fn2228(m, bm)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if bn != 0 {
		d = bn
		goto b
	}
	cy = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	bo = cy
at:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	cz = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	cA = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	m.StepsLeft = a - 1
	bp = Fn2236(m, bo, cz, cA, 740, c+8, 24)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn2198(m, cC)
	b = m.M
	a = m.StepsLeft
	if bp != 0 {
		d = bp
		goto b
	}
	goto j
am:
	if Q != 0 {
		d = Q
		goto b
	}
	if l5 == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = G
	if G == 0 {
		goto av
	}
	cq = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	base.MemoryCopy(m, cq, l1, G)
av:
	cr = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	cs = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	ct = 0
	*(*uint8)(unsafe.Add(b, uint32(cr+cs))) = uint8(ct)
	bk = l5
	goto x
e:
	bg = a8
	bh = R
	bi = T
	goto ar
ao:
	co = 0
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(co)
	cp = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = ai - cp
	bk = R
	goto x
ap:
	bf = bd
	goto aq
au:
	m.StepsLeft = a - 1
	cu = Fn2253(m, x, l4, l1, G)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto j
as:
	q = *(*int32)(unsafe.Add(b, uint32(x)))
	al = q + ak
	z = q
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(al) <= uint32(z) {
		goto aw
	}
	bq = z + 1
	br = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	if br < 0 {
		z = bq
		goto y
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(br)+uint32(_consts[208]))))
	if cD == 255 {
		z = bq
		goto y
	}
	m.StepsLeft = a - 1
	bs = Fn2262(m, l0, z, 2)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bs != 0 {
		goto ax
	}
	bt = 12
ay:
	d = bt
	goto b
aw:
	bu = 1
	U = bu
	am = bu
	r = q + ak + -1
	V = al
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[205]))))
	if cF != 255 {
		goto z
	}
	if W != 46 {
		goto aA
	}
	if r+1 != V {
		goto aB
	}
	if am&1 != 0 {
		an = U
		bv = 0
		ao = r
		goto A
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	goto i
ax:
	bt = bs
	goto ay
B:
	cG = base.B2i32(i == k)
	if i == k {
		goto C
	}
	if s&1 != 0 {
		goto C
	}
	bY = 0
	if uint32(i) < uint32(k) {
		goto aC
	}
	N = bY
	H = 1
f:
	*(*int64)(unsafe.Add(b, uint32(c+16))) = N
	if H != 1 {
		goto D
	}
	goto k
aB:
	s = U
	i = r + 1
	k = V
	goto B
aD:
	s = an
	i = q
	k = ao
	goto B
A:
	if uint32(q) < uint32(r) {
		U = an
		am = bv
		r = r + -1
		V = ao
		goto az
	}
	goto aD
z:
	an = base.B2i32(uint32((W+-48)&255) < 10) & U
	bv = am
	ao = V
	goto A
aA:
	if W&223 != 88 {
		goto k
	}
	goto z
D:
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	j = q
	t = q
	l = 0
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(al) <= uint32(j) {
		goto aF
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if cK != 46 {
		bC = t
		bD = l
		goto aG
	}
	if l == 4 {
		goto E
	}
	bA = l + 1
	m.StepsLeft = a - 1
	bB = Fn2306(m, l0, t, j, c+16, c+60, bA)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if bB != 0 {
		ab = s
		J = bB
		goto g
	}
	bC = j + 1
	bD = bA
aG:
	j = j + 1
	t = bC
	l = bD
	goto aE
C:
	if i == k {
		goto k
	}
	goto D
aC:
	ap = i + 1
	if uint32(k) <= uint32(ap) {
		goto F
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if cH != 48 {
		goto F
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if cI|32 == 120 {
		goto aH
	}
	bw = 10110368
	bZ = 8
	aq = ap
aI:
	bx = 20
	if uint32(k) <= uint32(aq) {
		N = bY
		H = bx
		goto f
	}
	ar = bx
	by = bw
	b0 = bZ
	bz = aq
aJ:
	ay = 0
	X = bz
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) <= uint32(X) {
		N = ay
		H = ar
		goto f
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	b1 = int64(*(*uint8)(unsafe.Add(b, uint32(by+cJ))))
	if b1 != 255 {
		goto aL
	}
	N = 0
	H = 1
	goto f
F:
	ar = 0
	by = 10109728
	b0 = 10
	bz = i
	goto aJ
aH:
	bw = 10107264
	bZ = 16
	aq = i + 2
	goto aI
aM:
	N = az
	H = ar
	goto f
aL:
	az = ay*b0 + b1
	if uint64(az) < 4294967296 {
		ay = az
		X = X + 1
		goto aK
	}
	goto aM
g:
	m.StepsLeft = a - 1
	cS = Fn2249(m, x, l4, 0)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if J != 0 {
		d = J
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 3
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = ab
	goto i
h:
	ab = Z
	J = aa
	goto g
E:
	m.StepsLeft = a - 1
	bI = Fn2262(m, l0, t, 5)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if bI != 0 {
		goto aN
	}
	bJ = 12
aO:
	Z = s
	aa = bJ
	goto h
aF:
	if uint32(j) <= uint32(t) {
		goto aP
	}
	if l == 4 {
		goto E
	}
	bE = l + 1
	m.StepsLeft = a - 1
	cM = Fn2306(m, l0, t, j, c+16, c+60, bE)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	as = cM
	bF = bE
aQ:
	if as != 0 {
		ab = s
		J = as
		goto g
	}
	I = bF
aR:
	at = 13
	bG = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if bG == -1 {
		goto aS
	}
	if bG != I {
		Z = s
		aa = at
		goto h
	}
aS:
	bH = 3
	b2 = *(*int64)(unsafe.Add(b, uint32(c+16+I<<(uint(bH)%32))))
	cY = *(*int64)(unsafe.Add(b, uint32((5-I)<<(uint(bH)%32))+uint32(_consts[209])))
	if uint64(cY) <= uint64(b2) {
		Z = s
		aa = at
		goto h
	}
	au = c + 16 | 8
	Y = 10110648
	av = 1
	aA = b2
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(I+-1) < uint32(av) {
		goto aU
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(au)))
	if 255 < uint64(b3) {
		Z = Y
		aa = at
		goto h
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(Y)))
	au = au + 8
	Y = Y + -8
	av = av + 1
	aA = cZ*b3 + aA
	goto aT
aP:
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(j+-1))))
	if cO != 46 {
		I = l
		goto aR
	}
	m.StepsLeft = a - 1
	cP = Fn2262(m, l0, t, 4)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	as = cP
	bF = l
	goto aQ
aU:
	ab = base.I32_wrap_i64(aA)
	J = 0
	goto g
aN:
	bJ = bI
	goto aO
M:
	bL = bK
	goto N
L:
	bP = int32(uint32(aw-B) >> 1)
	ac = 18
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = 0
	if ac == 4 {
		d = bQ
		goto b
	}
	ax = bP & 65535
	if ax == 0 {
		d = bQ
		goto b
	}
	bR = -2
	bS = B + ax<<1 + bR
	cV = int32(*(*uint16)(unsafe.Add(b, uint32(bS))))
	bT = l3 + ac
	cW = int32(*(*uint16)(unsafe.Add(b, uint32(bT))))
	*(*uint16)(unsafe.Add(b, uint32(bS))) = uint16(cW)
	*(*uint16)(unsafe.Add(b, uint32(bT))) = uint16(cV)
	bP = ax + -1
	ac = ac + bR
	goto aV
J:
	bX = bW
	goto K
}
func Fn2414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, aV, c, aW, aX, aY, t, aZ, T, y, z, U, j, e, q, V int32
	var l, a0, a1, a2, a3, a4, a5, a6, a7, o, a8, W, A, a9, X, B int32
	var ba, Y, C, bb, Z, D, bc, aa, E, bd, ab, ac, be, F, ad, bf int32
	var ae, af, u, bg, G, bh, bi, ag, ah, ai, bj, bk, bl, bm, bn, bo int32
	var aj, ak, bp, bq, br, v, bs, al, H, I, am, k, f, r, an, n int32
	var bt, bu, bv, bw, bx, by, bz, bA, p, bB, ao, J, bC, ap, K, bD int32
	var aq, L, bE, ar, N, bF, as, O, bG, at, au, bH, P, av, bI, aw int32
	var ax, w, bJ, Q, bK, bL, ay, az, aA, bM, bN, bO, bP, bQ, aB, aC int32
	var R, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aD, cg, ch, ci, cj, ck int32
	var aE, cl, g, cm, aF, cn, co, cp, cq, aG, cr, aH, cs, ct, cu, cv int32
	var cw, x, cx, h, cy, aI, cz, cA, cB, cC, aJ, cD, aK, cE, s, cF int32
	var aL, cG, cH, cI, cJ, i, cK, aM, cL, cM, cN, cO, aN, cP, aO, cQ int32
	var aP, d, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, aQ, S int32
	var aR, aS, dt, aT int64
	_, _, _, _, _, _ = bm, bP, cp, cB, cI, cN
	aU = 0
	aV = m.G0
	c = aV - 432
	m.G0 = c
	base.MemoryFill(m, c+104, aU, int32(328))
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, 8468007, 15, 1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 10111360
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aX
	m.StepsLeft = b - 1
	t = Fn3526(m, c+104, 0, 73760)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	T = t + 40
	y = 8448926
	z = 12
	U = 0
	j = 5381
	e = U
	q = U
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = z + q
	if uint32(V) < 8 {
		goto u
	}
	l = 33
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[212]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[213]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[214]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[215]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[217]))))
	j = (((((((j*l+a0)*l+a1)*l+a2)*l+a3)*l+a4)*l+a5)*l+a6)*l + a7
	e = e + 8
	q = q + -8
	goto t
a:
	m.StepsLeft = b
	return 0
v:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 0
	bj = *(*int32)(unsafe.Add(a, _consts[198]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+304))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	m.StepsLeft = b - 1
	bm = Fn222(m, ah+32, bk, ai, base.B2i32(bl != 2), 1, ai)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[218])) = t
	*(*int32)(unsafe.Add(a, uint32(t)+248)) = 772
	aj = 11247108
	*(*int32)(unsafe.Add(a, uint32(t)+236)) = aj
	ak = 104
	base.MemoryCopy(m, aj, int32(10147600), ak)
	*(*int32)(unsafe.Add(a, _consts[219])) = 773
	*(*int32)(unsafe.Add(a, _consts[220])) = 774
	*(*int32)(unsafe.Add(a, _consts[221])) = 8
	base.MemoryFill(m, c+ak, bo, int32(328))
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, 8463209, 14, 1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 10112816
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bq
	m.StepsLeft = b - 1
	v = Fn3526(m, c+104, 0, 73760)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	al = v + 40
	H = 8496106
	I = 12
	am = 0
	k = 5381
	f = am
	r = am
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = I + r
	if uint32(an) < 8 {
		goto x
	}
	n = 33
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[222]))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[223]))))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[225]))))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[227]))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[228]))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[229]))))
	k = (((((((k*n+bt)*n+bu)*n+bv)*n+bw)*n+bx)*n+by)*n+bz)*n + bA
	f = f + 8
	r = r + -8
	goto w
u:
	o = y - q
	switch V {
	default:
		F = j
	case 1:
		goto y
	case 2:
		aa = j
		E = o
		goto g
	case 3:
		goto z
	case 4:
		Y = j
		C = o
		goto h
	case 5:
		goto A
	case 6:
		W = j
		A = o
		goto i
	case 7:
		goto B
	}
C:
	ad = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ae = ad + (bf|F)<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != -1 {
		goto E
	}
	ag = 0
F:
	goto v
j:
	be = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	F = ab*33 + be
	goto C
g:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ab = aa*33 + bd
	ac = E + 1
	goto j
k:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	aa = Z*33 + bc
	E = D + 1
	goto g
h:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	Z = Y*33 + bb
	D = C + 1
	goto k
l:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	Y = X*33 + ba
	C = B + 1
	goto h
i:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	X = W*33 + a9
	B = A + 1
	goto l
B:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))))
	W = j*33 + a8
	A = y - q + 1
	goto i
y:
	ab = j
	ac = o
	goto j
z:
	Z = j
	D = o
	goto k
A:
	X = j
	B = o
	goto l
E:
	u = ad + af
	bg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bg != F|-2147483648 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if G == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bh != z {
		goto b
	}
	m.StepsLeft = b - 1
	bi = Fn7207(m, G+16, y, z)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		ag = u
		goto F
	}
b:
	ae = u + 12
	goto D
G:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	bM = *(*int32)(unsafe.Add(a, _consts[198]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+304))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	m.StepsLeft = b - 1
	bP = Fn222(m, az+32, bN, aA, base.B2i32(bO != 2), 1, aA)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[230])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+248)) = 775
	aC = 11247212
	*(*int32)(unsafe.Add(a, uint32(v)+236)) = aC
	base.MemoryCopy(m, aC, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[231])) = 773
	*(*int32)(unsafe.Add(a, _consts[232])) = 774
	*(*int32)(unsafe.Add(a, _consts[233])) = 8
	m.StepsLeft = b - 1
	R = Fn411(m, 8492653, aB, aB)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, R, 8404383, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, R, 8404367, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[234])) = R
	bV = *(*int32)(unsafe.Add(a, _consts[162]))
	base.MemoryFill(m, c+104, bU, int32(328))
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 8451995, 16, 1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bX
	m.StepsLeft = b - 1
	b0 = Fn3526(m, c+104, bV, 8192)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = b0
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[159]))
	base.MemoryFill(m, c+104, b2, int32(328))
	b4 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, 8439392, 12, 1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = b5
	m.StepsLeft = b - 1
	b8 = Fn3526(m, c+104, b3, 8192)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[236])) = b8
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[235]))
	base.MemoryFill(m, c+104, ca, int32(328))
	cc = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, 8451971, 23, 1)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cd
	m.StepsLeft = b - 1
	aD = Fn3526(m, c+104, cb, 8192)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[237])) = aD
	ch = 0
	base.MemoryFill(m, c+104, ch, int32(328))
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, 8451892, 30, 1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 10113904
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cj
	m.StepsLeft = b - 1
	aE = Fn3526(m, c+104, aD, 8192)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	m.StepsLeft = b - 1
	g = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(aF)
	cn = int32(*(*uint16)(unsafe.Add(a, _consts[238])))
	*(*uint16)(unsafe.Add(a, uint32(g)+20)) = uint16(cn)
	co = *(*int32)(unsafe.Add(a, _consts[239]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = co
	aR = 549755813888
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aR
	m.StepsLeft = b - 1
	cp = Fn3541(m, aE, g, c+88, 129, aF, c+24)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG&64 != 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = cr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto c
	}
	if aG&128 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
c:
	ct = 0
	*(*int32)(unsafe.Add(a, _consts[240])) = aE
	base.MemoryFill(m, c+104, ct, int32(328))
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	cv = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, 8439343, 29, 1)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 10114048
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cv
	m.StepsLeft = b - 1
	x = Fn3526(m, c+104, 0, 73760)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	m.StepsLeft = b - 1
	h = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(aI)
	cz = *(*int32)(unsafe.Add(a, _consts[241]))
	*(*int32)(unsafe.Add(a, uint32(h)+19)) = cz
	cA = *(*int32)(unsafe.Add(a, _consts[242]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cA
	aS = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	m.StepsLeft = b - 1
	cB = Fn3541(m, x, h, c+88, 129, aI, c+16)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aJ&64 != 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto d
	}
	if aJ&128 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	s = Fn5420(m, 56)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(s))) = 644245094401
	base.MemoryCopy(m, s+16, int32(8484174), int32(33))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+49)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	cG = *(*int32)(unsafe.Add(a, _consts[198]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	dt = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dt
	m.StepsLeft = b - 1
	cI = Fn3541(m, x, cH, c+64, 129, aL, c+8)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	i = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+23)) = uint8(aM)
	cL = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, uint32(i)+19)) = cL
	cM = *(*int32)(unsafe.Add(a, _consts[244]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cM
	aT = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	m.StepsLeft = b - 1
	cN = Fn3541(m, x, i, c+40, 129, aM, c)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aN&64 != 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto e
	}
	if aN&128 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
e:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[245])) = x
	m.StepsLeft = b - 1
	d = Fn411(m, 8484174, aP, aP)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8468693, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8492209, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8402990, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8402969, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8401690, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8413108, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8401781, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8401718, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8401762, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8505139, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8455079, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8425103, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8455055, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8403019, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8425121, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8425097, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8403013, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8401737, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8413125, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8406063, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8412177, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8463173, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8412155, 0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8420328, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8471292, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8491112, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8499105, 0)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8440843, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn413(m, d, 8398942, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[246])) = d
	m.StepsLeft = b - 1
	Fn5199(m, 11247028, 4, dl, 1)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dn = Fn2411(m, 9206508)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == -1 {
		S = -1
		goto m
	}
	m.StepsLeft = b - 1
	dp = Fn2411(m, 10110928)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == -1 {
		S = -1
		goto m
	}
	m.StepsLeft = b - 1
	dr = Fn2411(m, 10111244)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == -1 {
		goto K
	}
	aQ = 0
L:
	S = aQ
m:
	m.G0 = c + 432
	m.StepsLeft = b
	return S
x:
	p = H - r
	switch an {
	default:
		P = k
	case 1:
		goto M
	case 2:
		as = k
		O = p
		goto n
	case 3:
		goto N
	case 4:
		aq = k
		L = p
		goto o
	case 5:
		goto O
	case 6:
		ao = k
		J = p
		goto p
	case 7:
		goto P
	}
Q:
	av = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aw = av + (bI|P)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != -1 {
		goto S
	}
	ay = 0
T:
	goto G
q:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	P = at*33 + bH
	goto Q
n:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	at = as*33 + bG
	au = O + 1
	goto q
r:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	as = ar*33 + bF
	O = N + 1
	goto n
o:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ar = aq*33 + bE
	N = L + 1
	goto r
s:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aq = ap*33 + bD
	L = K + 1
	goto o
p:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ap = ao*33 + bC
	K = J + 1
	goto s
P:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[222]))))
	ao = k*33 + bB
	J = H - r + 1
	goto p
M:
	at = k
	au = p
	goto q
N:
	ar = k
	N = p
	goto r
O:
	ap = k
	K = p
	goto s
S:
	w = av + ax
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bJ != P|-2147483648 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bK != I {
		goto f
	}
	m.StepsLeft = b - 1
	bL = Fn7207(m, Q+16, H, I)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		ay = w
		goto T
	}
f:
	aw = w + 12
	goto R
H:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto d
J:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto e
K:
	aQ = -1
	goto L
}
func Fn2486(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, dI, c, dJ, dK, G, g, bg, s, dL, dM, dN, e, bh, bi, bj int32
	var bk, dO, d, bl, j, bm, H, I, J, dP, dQ, bn, bo, bp, K, dR int32
	var dS, dT, bq, L, N, O, dU, dV, br, bs, bt, P, dW, dX, bu, bv int32
	var dY, bw, bx, by, dZ, d0, d1, d2, bz, t, d3, d4, Q, k, bA, R int32
	var S, T, d5, d6, bB, bC, bD, U, d7, V, l, bE, W, X, Y, d8 int32
	var d9, bF, bG, bH, Z, ea, eb, ec, ed, bI, aa, ab, ac, ee, ef, bJ int32
	var bK, bL, ad, eg, eh, bM, bN, ei, bO, bP, bQ, ej, ek, el, em, bR int32
	var u, en, eo, ep, bS, ae, af, ag, eq, er, bT, bU, bV, ah, es, et int32
	var bW, bX, eu, bY, bZ, b0, ev, ew, ex, ey, b1, v, ez, eA, ai, n int32
	var b2, aj, ak, al, eB, eC, b3, b4, b5, am, eD, an, h, b6, ao, ap int32
	var aq, eE, eF, b7, b8, b9, ar, eG, eH, eI, eJ, ca, as, at, au, eK int32
	var eL, cb, cc, cd, av, eM, eN, ce, cf, eO, cg, ch, ci, eP, eQ, eR int32
	var eS, cj, w, eT, ck, cl, aw, ax, ay, eU, eV, cm, cn, co, az, eW int32
	var eX, eY, cp, aA, aB, aC, eZ, e0, cq, cr, cs, aD, e1, e2, ct, cu int32
	var e3, cv, cw, cx, e4, e5, e6, e7, cy, x, e8, e9, y, o, cz, aE int32
	var aF, aG, fa, fb, cA, cB, cC, aH, fc, aI, f, cD, aJ, aK, aL, fd int32
	var fe, cE, cF, cG, aM, ff, fg, fh, fi, cH, aN, aO, aP, fj, fk, cI int32
	var cJ, cK, aQ, fl, fm, cL, cM, fn, cN, cO, cP, fo, fp, fq, fr, cQ int32
	var z, fs, ft, fu, cR, aR, aS, aT, fv, fw, cS, cT, cU, aU, fx, fy int32
	var cV, cW, fz, cX, cY, cZ, fA, fB, fC, fD, c0, A, fE, c1, c2, aV int32
	var aW, aX, fF, fG, c3, c4, c5, aY, fH, fI, fJ, c6, aZ, a0, a1, fK int32
	var fL, c7, c8, c9, a2, fM, fN, da, db, fO, dc, dd, de, fP, fQ, fR int32
	var fS, df, B, fT, fU, C, p, dg, a3, a4, a5, fV, fW, dh, di, dj int32
	var a6, fX, dk, dl, dm, a7, a8, a9, fY, fZ, dn, do, dp, ba, f0, f1 int32
	var f2, f3, dq, bb, bc, bd, f4, f5, dr, ds, dt, be, f6, f7, du, dv int32
	var f8, dw, dx, dy, f9, ga, gb, gc, dz, D, gd, ge, gf, gg, dA, dB int32
	var gh, dC, dD, dE, gi, gj, gk, gl, dF, E, gm, gn, q, r, gp, gq int32
	var dG, gr, gs, F, gt, dH, gu, gv, i int32
	bf = 0
	dI = m.G0
	c = dI - 320
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = dJ
	g = dK
	bg = bf
	s = bf
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto p
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dL&4 == 0 {
		goto ai
	}
	e = bg
	bh = s
	bi = s + 1
	bj = g + 16
aj:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bk == 0 {
		goto q
	}
	if e == 0 {
		goto ak
	}
	if bk != 10 {
		d = g
		goto al
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	d = dO + 8
al:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bl != 9 {
		Q = bl
		goto r
	}
	j = e + 16
	bm = 8481356
	if j != bm {
		goto am
	}
	K = 0
s:
	if K != 0 {
		goto an
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch dR + -6 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bu != 10 {
		bw = d
		bx = bu
		goto aq
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+16)))
	bw = bv + 8
	bx = dY
aq:
	by = bx & 255
	switch by {
	case 0:
		bz = 8464064
		goto t
	default:
	case 2:
		goto ar
	case 3:
		goto as
	case 8:
		goto at
	}
	m.StepsLeft = b - 1
	d2 = Fn3416(m, by)
	a = m.M
	b = m.StepsLeft
	t = d2
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+16)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
b:
	gn = *(*int32)(unsafe.Add(a, _consts[247]))
	if gn == 0 {
		goto q
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if r == q {
		i = q
		goto c
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if gp&64 != 0 {
		i = q
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(r)))
	dG = gq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		i = q
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	i = q
c:
	m.G0 = c + 320
	m.StepsLeft = b
	return i
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if F != 0 {
		goto au
	}
	i = 0
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	m.StepsLeft = b - 1
	Fn5353(m, 8459477, c)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto p
ai:
	dM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = dM
	bh = dN
	bi = s
	bj = g + 24
	goto aj
q:
	G = G + -1
	g = bj
	bg = e
	s = bi
	goto ah
r:
	if Q != 4 {
		V = Q
		goto av
	}
	k = e + 16
	bA = 8461433
	if k != bA {
		goto aw
	}
	U = 0
u:
	if U == 0 {
		goto ax
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = d7
av:
	if V != 6 {
		ai = V
		goto v
	}
	l = e + 16
	bE = 8443540
	if l != bE {
		goto ay
	}
	Z = 0
w:
	if Z != 0 {
		goto az
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ea + -6 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bW != 10 {
		bY = d
		bZ = bW
		goto aC
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+16)))
	bY = bX + 8
	bZ = eu
aC:
	b0 = bZ & 255
	switch b0 {
	case 0:
		b1 = 8464064
		goto x
	default:
	case 2:
		goto aD
	case 3:
		goto aE
	case 8:
		goto aF
	}
	m.StepsLeft = b - 1
	ey = Fn3416(m, b0)
	a = m.M
	b = m.StepsLeft
	v = ey
e:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+80)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto b
an:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = d4
	goto r
am:
	H = j
	I = bm
	J = 9
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto aH
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bn = 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[0]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[0]))))
	if bo == bp {
		H = H + bn
		I = I + bn
		J = J + -1
		goto aG
	}
	K = bo - bp
	goto s
aH:
	K = 0
	goto s
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dT != 9 {
		goto y
	}
	bq = 8481356
	if j != bq {
		goto aI
	}
	P = 0
z:
	if P != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8481356
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+32)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
ao:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
aI:
	L = j
	N = bq
	O = 9
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto aK
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	br = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[0]))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[0]))))
	if bs == bt {
		L = L + br
		N = N + br
		O = O + -1
		goto aJ
	}
	P = bs - bt
	goto z
aK:
	P = 0
	goto z
t:
	t = bz
	goto d
as:
	bz = 8477836
	goto t
ar:
	t = 8481809
	goto d
at:
	dZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	t = d1 + 16
	goto d
v:
	if ai != 8 {
		an = ai
		goto aL
	}
	n = e + 16
	b2 = 8448340
	if n != b2 {
		goto aM
	}
	am = 0
A:
	if am == 0 {
		goto aN
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = eD
aL:
	if an != 2 {
		y = an
		goto f
	}
	h = e + 16
	b6 = 8448355
	if h != b6 {
		goto aO
	}
	ar = 0
B:
	if ar != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8444106, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto b
az:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = eA
	goto v
aB:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ep != 6 {
		goto C
	}
	bS = 8443540
	if l != bS {
		goto aQ
	}
	ah = 0
D:
	if ah != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8443540
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+96)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto b
aA:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto b
ax:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch eb + -6 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bM != 10 {
		bO = d
		bP = bM
		goto aT
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	bO = bN + 8
	bP = ei
aT:
	bQ = bP & 255
	switch bQ {
	case 0:
		bR = 8464064
		goto E
	default:
	case 2:
		goto aU
	case 3:
		goto aV
	case 8:
		goto aW
	}
	m.StepsLeft = b - 1
	em = Fn3416(m, bQ)
	a = m.M
	b = m.StepsLeft
	u = em
g:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+48)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto b
aw:
	R = k
	S = bA
	T = 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto aY
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bB = 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[0]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[0]))))
	if bC == bD {
		R = R + bB
		S = S + bB
		T = T + -1
		goto aX
	}
	U = bC - bD
	goto u
aY:
	U = 0
	goto u
ay:
	W = l
	X = bE
	Y = 6
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto a0
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bF = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[0]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[0]))))
	if bG == bH {
		W = W + bF
		X = X + bF
		Y = Y + -1
		goto aZ
	}
	Z = bG - bH
	goto w
a0:
	Z = 0
	goto w
aS:
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ed != 4 {
		goto F
	}
	bI = 8461433
	if k != bI {
		goto a1
	}
	ad = 0
G:
	if ad != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8461433
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+64)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
aR:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
F:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
a1:
	aa = k
	ab = bI
	ac = 4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto a3
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bJ = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[0]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[0]))))
	if bK == bL {
		aa = aa + bJ
		ab = ab + bJ
		ac = ac + -1
		goto a2
	}
	ad = bK - bL
	goto G
a3:
	ad = 0
	goto G
E:
	u = bR
	goto g
aV:
	bR = 8477836
	goto E
aU:
	u = 8481809
	goto g
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(bO)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	u = el + 16
	goto g
C:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
aQ:
	ae = l
	af = bS
	ag = 6
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto a5
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bT = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[0]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[0]))))
	if bU == bV {
		ae = ae + bT
		af = af + bT
		ag = ag + -1
		goto a4
	}
	ah = bU - bV
	goto D
a5:
	ah = 0
	goto D
x:
	v = b1
	goto e
aE:
	b1 = 8477836
	goto x
aD:
	v = 8481809
	goto e
aF:
	ev = *(*int32)(unsafe.Add(a, uint32(bY)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	v = ex + 16
	goto e
f:
	if y != 3 {
		aI = y
		goto a6
	}
	o = e + 16
	cz = 8515155
	if o != cz {
		goto a7
	}
	aH = 0
H:
	if aH == 0 {
		goto a8
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = fc
a6:
	if aI != 10 {
		C = aI
		goto h
	}
	f = e + 16
	cD = 8499283
	if f != cD {
		goto a9
	}
	aM = 0
I:
	if aM != 0 {
		goto ba
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ff + -6 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cV != 10 {
		cX = d
		cY = cV
		goto bd
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	cX = cW + 8
	cY = fz
bd:
	cZ = cY & 255
	switch cZ {
	case 0:
		c0 = 8464064
		goto J
	default:
	case 2:
		goto be
	case 3:
		goto bf
	case 8:
		goto bg
	}
	m.StepsLeft = b - 1
	fD = Fn3416(m, cZ)
	a = m.M
	b = m.StepsLeft
	A = fD
i:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+208)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto b
aP:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck != 2 {
		y = ck
		goto f
	}
	cl = 8515183
	if h != cl {
		goto bh
	}
	az = 0
K:
	if az != 0 {
		goto bi
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch eW + -6 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ct != 10 {
		cv = d
		cw = ct
		goto bl
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	cv = cu + 8
	cw = e3
bl:
	cx = cw & 255
	switch cx {
	case 0:
		cy = 8464064
		goto L
	default:
	case 2:
		goto bm
	case 3:
		goto bn
	case 8:
		goto bo
	}
	m.StepsLeft = b - 1
	e7 = Fn3416(m, cx)
	a = m.M
	b = m.StepsLeft
	x = e7
j:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+144)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
aN:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch eH + -6 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ce != 10 {
		cg = d
		ch = ce
		goto br
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+16)))
	cg = cf + 8
	ch = eO
br:
	ci = ch & 255
	switch ci {
	case 0:
		cj = 8464064
		goto M
	default:
	case 2:
		goto bs
	case 3:
		goto bt
	case 8:
		goto bu
	}
	m.StepsLeft = b - 1
	eS = Fn3416(m, ci)
	a = m.M
	b = m.StepsLeft
	w = eS
k:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = n
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+112)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto b
aM:
	aj = n
	ak = b2
	al = 8
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto bw
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	b3 = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[0]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[0]))))
	if b4 == b5 {
		aj = aj + b3
		ak = ak + b3
		al = al + -1
		goto bv
	}
	am = b4 - b5
	goto A
bw:
	am = 0
	goto A
aO:
	ao = h
	ap = b6
	aq = 2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto by
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b7 = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[0]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[0]))))
	if b8 == b9 {
		ao = ao + b7
		ap = ap + b7
		aq = aq + -1
		goto bx
	}
	ar = b8 - b9
	goto B
by:
	ar = 0
	goto B
bq:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eJ != 8 {
		goto N
	}
	ca = 8448340
	if n != ca {
		goto bz
	}
	av = 0
O:
	if av != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8448340
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+128)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto b
bp:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto b
N:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto b
bz:
	as = n
	at = ca
	au = 8
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto bB
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cb = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[0]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[0]))))
	if cc == cd {
		as = as + cb
		at = at + cb
		au = au + -1
		goto bA
	}
	av = cc - cd
	goto O
bB:
	av = 0
	goto O
M:
	w = cj
	goto k
bt:
	cj = 8477836
	goto M
bs:
	w = 8481809
	goto k
bu:
	eP = *(*int32)(unsafe.Add(a, uint32(cg)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	w = eR + 16
	goto k
bi:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = e9
	goto f
bh:
	aw = h
	ax = cl
	ay = 2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 0 {
		goto bD
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cm = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[0]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[0]))))
	if cn == co {
		aw = aw + cm
		ax = ax + cm
		ay = ay + -1
		goto bC
	}
	az = cn - co
	goto K
bD:
	az = 0
	goto K
bk:
	eY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eY != 2 {
		goto P
	}
	cp = 8515183
	if h != cp {
		goto bE
	}
	aD = 0
Q:
	if aD != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8515183
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+160)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto b
bj:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto b
P:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto b
bE:
	aA = h
	aB = cp
	aC = 2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto bG
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cq = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[0]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[0]))))
	if cr == cs {
		aA = aA + cq
		aB = aB + cq
		aC = aC + -1
		goto bF
	}
	aD = cr - cs
	goto Q
bG:
	aD = 0
	goto Q
L:
	x = cy
	goto j
bn:
	cy = 8477836
	goto L
bm:
	x = 8481809
	goto j
bo:
	e4 = *(*int32)(unsafe.Add(a, uint32(cv)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	x = e6 + 16
	goto j
h:
	if C != 11 {
		dk = C
		goto bH
	}
	p = e + 16
	dg = 8448337
	if p != dg {
		goto bI
	}
	a6 = 0
R:
	if a6 == 0 {
		goto bJ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dk = fX
bH:
	if dk != 7 {
		goto S
	}
	dl = e + 16
	dm = 8408482
	if dl != dm {
		goto bK
	}
	ba = 0
T:
	if ba != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8444047, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto b
ba:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c1 != 10 {
		C = c1
		goto h
	}
	c2 = 8425086
	if f != c2 {
		goto bL
	}
	aY = 0
U:
	if aY != 0 {
		goto bM
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch fH + -6 {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if da != 10 {
		dc = d
		dd = da
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(db)+16)))
	dc = db + 8
	dd = fO
bP:
	de = dd & 255
	switch de {
	case 0:
		df = 8464064
		goto V
	default:
	case 2:
		goto bQ
	case 3:
		goto bR
	case 8:
		goto bS
	}
	m.StepsLeft = b - 1
	fS = Fn3416(m, de)
	a = m.M
	b = m.StepsLeft
	B = fS
l:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+240)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto b
bc:
	fu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fu != 10 {
		goto W
	}
	cR = 8499283
	if f != cR {
		goto bT
	}
	aU = 0
X:
	if aU != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8499283
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+224)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto b
bb:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto b
a8:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch fg + -6 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cL != 10 {
		cN = d
		cO = cL
		goto bW
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+16)))
	cN = cM + 8
	cO = fn
bW:
	cP = cO & 255
	switch cP {
	case 0:
		cQ = 8464064
		goto Y
	default:
	case 2:
		goto bX
	case 3:
		goto bY
	case 8:
		goto bZ
	}
	m.StepsLeft = b - 1
	fr = Fn3416(m, cP)
	a = m.M
	b = m.StepsLeft
	z = fr
m:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = o
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+176)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto b
a7:
	aE = o
	aF = cz
	aG = 3
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto b1
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cA = 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[0]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[0]))))
	if cB == cC {
		aE = aE + cA
		aF = aF + cA
		aG = aG + -1
		goto b0
	}
	aH = cB - cC
	goto H
b1:
	aH = 0
	goto H
a9:
	aJ = f
	aK = cD
	aL = 10
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		goto b3
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cE = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[0]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[0]))))
	if cF == cG {
		aJ = aJ + cE
		aK = aK + cE
		aL = aL + -1
		goto b2
	}
	aM = cF - cG
	goto I
b3:
	aM = 0
	goto I
bV:
	fi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fi != 3 {
		goto Z
	}
	cH = 8515155
	if o != cH {
		goto b4
	}
	aQ = 0
aa:
	if aQ != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8515155
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+192)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
bU:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto b
b4:
	aN = o
	aO = cH
	aP = 3
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto b6
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cI = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[0]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[0]))))
	if cJ == cK {
		aN = aN + cI
		aO = aO + cI
		aP = aP + -1
		goto b5
	}
	aQ = cJ - cK
	goto aa
b6:
	aQ = 0
	goto aa
Y:
	z = cQ
	goto m
bY:
	cQ = 8477836
	goto Y
bX:
	z = 8481809
	goto m
bZ:
	fo = *(*int32)(unsafe.Add(a, uint32(cN)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	z = fq + 16
	goto m
W:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto b
bT:
	aR = f
	aS = cR
	aT = 10
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == 0 {
		goto b8
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cS = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[0]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+uint32(_consts[0]))))
	if cT == cU {
		aR = aR + cS
		aS = aS + cS
		aT = aT + -1
		goto b7
	}
	aU = cT - cU
	goto X
b8:
	aU = 0
	goto X
J:
	A = c0
	goto i
bf:
	c0 = 8477836
	goto J
be:
	A = 8481809
	goto i
bg:
	fA = *(*int32)(unsafe.Add(a, uint32(cX)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	A = fC + 16
	goto i
bM:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = fU
	goto h
bL:
	aV = f
	aW = c2
	aX = 10
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 0 {
		goto ca
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c3 = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+uint32(_consts[0]))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[0]))))
	if c4 == c5 {
		aV = aV + c3
		aW = aW + c3
		aX = aX + -1
		goto b9
	}
	aY = c4 - c5
	goto U
ca:
	aY = 0
	goto U
bO:
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fJ != 10 {
		goto ab
	}
	c6 = 8425086
	if f != c6 {
		goto cb
	}
	a2 = 0
ac:
	if a2 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8425086
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+256)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto b
bN:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto b
ab:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto b
cb:
	aZ = f
	a0 = c6
	a1 = 10
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 0 {
		goto cd
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	c7 = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[0]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+uint32(_consts[0]))))
	if c8 == c9 {
		aZ = aZ + c7
		a0 = a0 + c7
		a1 = a1 + -1
		goto cc
	}
	a2 = c8 - c9
	goto ac
cd:
	a2 = 0
	goto ac
V:
	B = df
	goto l
bR:
	df = 8477836
	goto V
bQ:
	B = 8481809
	goto l
bS:
	fP = *(*int32)(unsafe.Add(a, uint32(dc)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	B = fR + 16
	goto l
S:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ge + -6 {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dA != 10 {
		dC = d
		dD = dA
		goto cg
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+16)))
	dC = dB + 8
	dD = gh
cg:
	dE = dD & 255
	switch dE {
	case 0:
		dF = 8464064
		goto ad
	default:
	case 2:
		goto ch
	case 3:
		goto ci
	case 8:
		goto cj
	}
	m.StepsLeft = b - 1
	gl = Fn3416(m, dE)
	a = m.M
	b = m.StepsLeft
	E = gl
n:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = e + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+304)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto b
bJ:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch f1 + -6 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if du != 10 {
		dw = d
		dx = du
		goto cm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+16)))
	dw = dv + 8
	dx = f8
cm:
	dy = dx & 255
	switch dy {
	case 0:
		dz = 8464064
		goto ae
	default:
	case 2:
		goto cn
	case 3:
		goto co
	case 8:
		goto cp
	}
	m.StepsLeft = b - 1
	gc = Fn3416(m, dy)
	a = m.M
	b = m.StepsLeft
	D = gc
o:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = p
	m.StepsLeft = b - 1
	Fn5353(m, 8458579, c+272)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto b
bI:
	a3 = p
	a4 = dg
	a5 = 11
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		goto cr
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	dh = 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[0]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[0]))))
	if di == dj {
		a3 = a3 + dh
		a4 = a4 + dh
		a5 = a5 + -1
		goto cq
	}
	a6 = di - dj
	goto R
cr:
	a6 = 0
	goto R
bK:
	a7 = dl
	a8 = dm
	a9 = 7
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 0 {
		goto ct
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	dn = 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+uint32(_consts[0]))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[0]))))
	if do == dp {
		a7 = a7 + dn
		a8 = a8 + dn
		a9 = a9 + -1
		goto cs
	}
	ba = do - dp
	goto T
ct:
	ba = 0
	goto T
cl:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f3 != 11 {
		goto af
	}
	dq = 8448337
	if p != dq {
		goto cu
	}
	be = 0
ag:
	if be != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 8448337
	m.StepsLeft = b - 1
	Fn5353(m, 8456968, c+288)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto b
ck:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto b
af:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto b
cu:
	bb = p
	bc = dq
	bd = 11
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == 0 {
		goto cw
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dr = 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[0]))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[0]))))
	if ds == dt {
		bb = bb + dr
		bc = bc + dr
		bd = bd + -1
		goto cv
	}
	be = ds - dt
	goto ag
cw:
	be = 0
	goto ag
ae:
	D = dz
	goto o
co:
	dz = 8477836
	goto ae
cn:
	D = 8481809
	goto o
cp:
	f9 = *(*int32)(unsafe.Add(a, uint32(dw)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	D = gb + 16
	goto o
cf:
	m.StepsLeft = b - 1
	Fn2488(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto b
ce:
	m.StepsLeft = b - 1
	Fn2487(m, c+312, e, d)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto b
ad:
	E = dF
	goto n
ci:
	dF = 8477836
	goto ad
ch:
	E = 8481809
	goto n
cj:
	gi = *(*int32)(unsafe.Add(a, uint32(dC)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	E = gk + 16
	goto n
au:
	gt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dH = gt + -2
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dH
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(F+dH)+16)) = uint8(gu)
	gv = *(*int32)(unsafe.Add(a, uint32(c)+312))
	i = gv
	goto c
}
func Fn2642(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, dk, c, bm, aA, bn, dl, bo, aB, dm, bp, bq, dn, do, br, A int32
	var aC, bs, aD, dp, B, dq, dr, ds, dt, C, aE, aF, du, dv, dw, dx int32
	var dy, bt, dz, D, aG, dA, bu, bv, aH, bw, Z, aa, dB, bx, dC, dD int32
	var by, aI, bz, aJ, E, bA, bB, bC, dE, dF, F, aK, dG, bD, bE, aL int32
	var bF, ab, ac, dH, bG, dI, dJ, bH, aM, bI, aN, G, bJ, bK, bL, H int32
	var ad, j, bM, dK, I, p, dL, aO, dM, dN, dO, J, aP, ae, bN, bO int32
	var dP, aQ, dQ, af, dR, ag, dS, ah, dT, aR, q, bP, bQ, bR, bS, aS int32
	var bT, bU, bV, aT, bW, bX, dU, K, bY, aU, aV, l, bZ, b0, ai, dV int32
	var aW, L, n, aX, b1, b2, dW, dX, aY, dY, b3, b4, dZ, b5, b6, b7 int32
	var aZ, d0, d1, d2, e, a0, N, b8, b9, d3, d4, r, ca, f, d5, d6 int32
	var aj, d7, ak, d8, cb, al, d9, a1, s, cc, cd, ce, cf, a2, cg, ch int32
	var ci, a3, cj, ck, ea, O, P, cl, eb, ec, cm, ed, ee, cn, ef, eg int32
	var eh, co, am, ei, ej, cp, ek, Q, el, cq, em, a4, t, en, eo, ep int32
	var a5, eq, er, es, cr, d, g, et, an, eu, ao, ev, cs, ap, ew, a6 int32
	var u, ct, cu, cv, cw, a7, cx, cy, cz, a8, cA, cB, ex, R, v, S int32
	var ey, cC, cD, ez, cE, eA, aq, eB, ar, eC, cF, as, eD, a9, w, cG int32
	var cH, cI, cJ, ba, cK, cL, cM, bb, cN, cO, eE, T, o, cP, at, eF int32
	var eG, U, au, eH, eI, eJ, cQ, eK, cR, eL, cS, cT, av, eM, eN, x int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, cU, cV, h, bc, V, i, cW int32
	var k, eX, eY, eZ, e0, e1, e2, e3, e4, y, e5, cX, bd, e6, cY, be int32
	var e7, cZ, bf, e8, c0, bg, e9, c1, bh, fa, c2, c3, fb, bi, c4, fc int32
	var c5, c6, aw, fd, bj, fe, ff, W, fg, fh, fi, fj, fk, fl, fm, fn int32
	var X, fo, fp, fq, fr, fs, ft, ax, fu, c7, fv, fw, c8, c9, bk, bl int32
	var da, fx, fy, z, db, fz, fA, ay, fB, fC, dc, fD, Y, dd, de, df int32
	var dg, dh, di, dj, fE int32
	_, _, _, _, _, _, _ = dr, dE, eR, eV, fj, fm, fq
	az = 0
	dk = m.G0
	c = dk - 48
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bn = -4
	if uint32(bn) < uint32(aA+bn) {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bo = 0
	dg = az
	dh = bm
	di = bo
	dj = bo
O:
	m.StepsLeft = b - 1
	Fn3421(m, dh, dj, 0, dg, di)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
N:
	aB = l0 + 48
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dm != 6 {
		goto P
	}
	br = aB
Q:
	A = *(*int32)(unsafe.Add(a, uint32(br)))
	aC = 1
	bs = 0
	if aA != aC {
		goto R
	}
	C = 0
	aE = aC
	aF = bs
u:
	du = int32(*(*uint8)(unsafe.Add(a, _consts[248])))
	if du == 7 {
		goto S
	}
	dv = *(*int32)(unsafe.Add(a, _consts[198]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+288))
	m.StepsLeft = b - 1
	dx = Fn4908(m, dw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto n
	}
S:
	bt = *(*int32)(unsafe.Add(a, _consts[249]))
	dz = *(*int32)(unsafe.Add(a, _consts[198]))
	D = *(*int32)(unsafe.Add(a, uint32(dz)+196))
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aG+(dA|bu)<<2)))
	if bv == -1 {
		goto v
	}
	aH = aG + bv
	bw = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if bw == D {
		aJ = aH
		goto w
	}
	Z = aH
	aa = bw
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if dB != bu {
		goto o
	}
	if aa == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bx != dC {
		goto o
	}
	m.StepsLeft = b - 1
	dD = Fn7207(m, aa+16, D+16, bx)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		aJ = Z
		goto w
	}
o:
	by = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if by == -1 {
		goto v
	}
	aI = aG + by
	bz = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if bz != D {
		Z = aI
		aa = bz
		goto T
	}
	aJ = aI
w:
	E = aJ
U:
	if E == 0 {
		goto V
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bA != 12 {
		H = E
		ad = bA
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+8)))
	if bC != 0 {
		H = bB
		ad = bC
		goto p
	}
V:
	dE = 11252608
	dF = *(*int32)(unsafe.Add(a, _consts[198]))
	F = *(*int32)(unsafe.Add(a, uint32(dF)+196))
	aK = *(*int32)(unsafe.Add(a, _consts[250]))
	dG = *(*int32)(unsafe.Add(a, _consts[251]))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aK+(dG|bD)<<2)))
	if bE == -1 {
		goto x
	}
	aL = aK + bE
	bF = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if bF == F {
		aN = aL
		goto y
	}
	ab = aL
	ac = bF
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dH != bD {
		goto q
	}
	if ac == 0 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bG != dI {
		goto q
	}
	m.StepsLeft = b - 1
	dJ = Fn7207(m, ac+16, F+16, bG)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		aN = ab
		goto y
	}
q:
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if bH == -1 {
		goto x
	}
	aM = aK + bH
	bI = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if bI != F {
		ab = aM
		ac = bI
		goto W
	}
	aN = aM
y:
	G = aN
X:
	if G == 0 {
		goto n
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bJ != 12 {
		H = G
		ad = bJ
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	if bL == 0 {
		goto n
	}
	H = bK
	ad = bL
p:
	if ad == 7 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
a:
	m.StepsLeft = b
	return
z:
	dg = dd
	dh = 9
	di = de
	dj = df
	goto O
P:
	bp = c + 16
	bq = 1
	m.StepsLeft = b - 1
	dn = Fn3453(m, aB, bp, bq)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		br = bp
		goto Q
	}
	dd = 4
	de = aB
	df = bq
	goto z
R:
	aD = l0 + 64
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dp != 7 {
		dd = 6
		de = aD
		df = 2
		goto z
	}
	if aA != 3 {
		C = aD
		aE = aC
		aF = bs
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if dq == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	dr = Fn3545(m, B, 1)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
aa:
	C = aD
	aE = 0
	aF = l0 + 80
	goto u
Z:
	m.StepsLeft = b - 1
	Fn5096(m, B+8)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1
	goto aa
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	E = 0
	goto U
x:
	G = 0
	goto X
Y:
	j = A + 16
	bM = 0
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(dK)+24))
	m.StepsLeft = b - 1
	p = Fn5419(m, 4, I+1, bM)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	dM = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	J = dN
	aP = dO
	ae = bM
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto ac
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	if bN == 6 {
		goto ad
	}
	if bN == 0 {
		Y = ae
		goto k
	}
	m.StepsLeft = b - 1
	bO = Fn5123(m, J)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	z = bO
	db = bO
ae:
	m.StepsLeft = b - 1
	fz = Fn5425(m, db+16)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p+ae<<2))) = fz
	ay = ae + 1
	if z == 0 {
		Y = ay
		goto k
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if fB&64 != 0 {
		Y = ay
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(z)))
	dc = fC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dc
	if dc != 0 {
		Y = ay
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Y = ay
k:
	J = J + (dM<<1&8 ^ 24)
	aP = aP + -1
	ae = Y
	goto ab
A:
	*(*int64)(unsafe.Add(a, uint32(a4)+4)) = 0
	en = 45
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(en)
	m.StepsLeft = b - 1
	eo = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = eo
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a5 = Fn2492(m, I, p, t, c+40, c+36, 0, 1)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	switch a5 + 2 {
	case 0:
		goto B
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	if a5 == 1 {
		goto ah
	}
	cr = a5
ai:
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(cr)
	d = c + 46
aj:
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g != 0 {
		goto ak
	}
	cE = 2
al:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cE
	if d&3 == 0 {
		w = d
		goto c
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eA != 0 {
		goto am
	}
	o = d - d
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cP = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(1 < uint32(o))&base.B2i32(cP == 48) != 0 {
		goto r
	}
	if 57 < base.I32_extend8_s(cP) {
		goto r
	}
	at = 0
	m.StepsLeft = b - 1
	eF = Fn5102(m, d, o, c+12, at, at, at, at)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 4 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if eH&4 == 0 {
		goto ao
	}
	eI = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if uint32(eI) <= uint32(au) {
		goto C
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cQ = eJ + au<<4
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if eK != 0 {
		x = cQ
		goto D
	}
C:
	x = 0
D:
	if x == 0 {
		goto ap
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if eO == 7 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn5119(m, x)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
aq:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	eR = Fn5240(m, eQ, c+16)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto B
ar:
	m.StepsLeft = b - 1
	cq = Fn5417(m, ai, aW+12)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	a4 = cq + l*12
	t = cq
	goto A
ad:
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	z = 0
	db = el
	goto ae
ac:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(p+I<<2))) = aQ
	if j&3 == aQ {
		q = j
		goto d
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dQ != 0 {
		goto as
	}
	bY = j - j
at:
	aU = bY
	aV = j
	l = aQ
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		goto av
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	b0 = 255
	aU = aU + -1
	aV = aV + 1
	l = l + (base.B2i32(uint32((bZ+-48)&b0) < 10) | base.B2i32(uint32((bZ&223+-65)&b0) < 26))
	goto au
e:
	bY = K - j
	goto at
d:
	bP = q + -5
	bQ = q + -4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 4
	bS = bP + bR
	aS = bQ + bR
	bT = *(*int32)(unsafe.Add(a, uint32(aS)))
	bU = -2139062144
	if (16843008-bT|bT)&bU == bU {
		bP = bS
		bQ = aS
		goto aw
	}
	bV = bS
	aT = aS
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	bX = bV + bW
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if dU != 0 {
		bV = bX
		aT = aT + bW
		goto ax
	}
	K = bX
	goto e
as:
	af = A + 17
	if af&3 == 0 {
		q = af
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dR == 0 {
		K = af
		goto e
	}
	ag = A + 18
	if ag&3 == 0 {
		q = ag
		goto d
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dS == 0 {
		K = ag
		goto e
	}
	ah = A + 19
	if ah&3 == 0 {
		q = ah
		goto d
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dT == 0 {
		K = ah
		goto e
	}
	aR = A + 20
	if aR&3 != 0 {
		K = aR
		goto e
	}
	q = aR
	goto d
av:
	m.StepsLeft = b - 1
	ai = Fn5419(m, 12, l, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	aW = l * 12
	if aW == 0 {
		goto ay
	}
	base.MemoryFill(m, ai, int32(0), aW)
ay:
	L = ai
	n = j
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((aX+-48)&255) < 10 {
		goto aA
	}
	if 25 < uint32((aX&-33+-65)&255) {
		goto aB
	}
aA:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aX)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = 0
	b2 = L + 4
	dW = base.B2i32(b1 == 58)
	*(*int32)(unsafe.Add(a, uint32(b2))) = dW
	if b1 == 58 {
		goto aC
	}
	aY = n + 1
E:
	L = L + 12
	n = aY
	goto az
aB:
	if C == 0 {
		goto ar
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	b3 = *(*int32)(unsafe.Add(a, uint32(dY)+24))
	m.StepsLeft = b - 1
	b4 = Fn5421(m, ai, 12, l+b3+1, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	b5 = 12
	b6 = b4 + l*b5
	b7 = b3 * b5
	if b7 == 0 {
		goto aD
	}
	base.MemoryFill(m, b6, int32(0), b7)
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	e = b6
	a0 = d2
	N = d1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 == 0 {
		a4 = e
		t = b4
		goto A
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	if b8 == 6 {
		goto aF
	}
	if b8 == 0 {
		Q = e
		goto l
	}
	m.StepsLeft = b - 1
	b9 = Fn5123(m, N)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	r = b9
	ca = b9
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	f = Fn5425(m, ca+16)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	if f&3 == 0 {
		s = f
		goto f
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d6 != 0 {
		goto aH
	}
	P = f - f
aI:
	if P == 0 {
		goto m
	}
	cl = f + P + -1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if eb != 58 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ec + cm
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(ed)
	if P == cm {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cn = ee + P + -2
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if ef != 58 {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eg + 1
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(eh)
m:
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(co)
	am = e + 12
	if r == co {
		Q = am
		goto l
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ei&64 != 0 {
		Q = am
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	cp = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	if cp != 0 {
		Q = am
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Q = am
l:
	e = Q
	a0 = a0 + -1
	N = N + (d0<<1&8 ^ 24)
	goto aE
aC:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if dX != 58 {
		aY = n + 2
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 2
	aY = n + 3
	goto E
aF:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	r = 0
	ca = d4
	goto aG
g:
	P = O - f
	goto aI
f:
	cc = s + -5
	cd = s + -4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 4
	cf = cc + ce
	a2 = cd + ce
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	ch = -2139062144
	if (16843008-cg|cg)&ch == ch {
		cc = cf
		cd = a2
		goto aJ
	}
	ci = cf
	a3 = a2
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	ck = ci + cj
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ea != 0 {
		ci = ck
		a3 = a3 + cj
		goto aK
	}
	O = ck
	goto g
aH:
	aj = f + 1
	if aj&3 == 0 {
		s = aj
		goto f
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if d7 == 0 {
		O = aj
		goto g
	}
	ak = f + 2
	if ak&3 == 0 {
		s = ak
		goto f
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if d8 == 0 {
		O = ak
		goto g
	}
	cb = 3
	al = f + cb
	if al&cb == 0 {
		s = al
		goto f
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if d9 == 0 {
		O = al
		goto g
	}
	a1 = f + 4
	if a1&3 != 0 {
		O = a1
		goto g
	}
	s = a1
	goto f
af:
	if aE != 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(aF)))
	fo = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if fo == 0 {
		goto aL
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	fq = Fn3545(m, X, fp)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
F:
	if t == 0 {
		goto G
	}
	ax = t
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if fu == 45 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if c7 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn5416(m, c7)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
aN:
	ax = ax + 12
	goto aM
ag:
	er = *(*int32)(unsafe.Add(a, _consts[252]))
	es = *(*int32)(unsafe.Add(a, uint32(t+er*12)+8))
	d = es
	goto aj
ah:
	cr = 45
	goto ai
ak:
	if g&3 == 0 {
		u = g
		goto h
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if et != 0 {
		goto aO
	}
	v = g - g
aP:
	m.StepsLeft = b - 1
	S = Fn5415(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = v
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(S))) = 94489280513
	cD = S + 16
	if v == cC {
		goto aQ
	}
	base.MemoryCopy(m, cD, g, v)
aQ:
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(cD+v))) = uint8(ez)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	cE = 262
	goto al
i:
	v = R - g
	goto aP
h:
	ct = u + -5
	cu = u + -4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = 4
	cw = ct + cv
	a7 = cu + cv
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	cy = -2139062144
	if (16843008-cx|cx)&cy == cy {
		ct = cw
		cu = a7
		goto aR
	}
	cz = cw
	a8 = a7
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = 1
	cB = cz + cA
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ex != 0 {
		cz = cB
		a8 = a8 + cA
		goto aS
	}
	R = cB
	goto i
aO:
	an = g + 1
	if an&3 == 0 {
		u = an
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eu == 0 {
		R = an
		goto i
	}
	ao = g + 2
	if ao&3 == 0 {
		u = ao
		goto h
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ev == 0 {
		R = ao
		goto i
	}
	cs = 3
	ap = g + cs
	if ap&cs == 0 {
		u = ap
		goto h
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ew == 0 {
		R = ap
		goto i
	}
	a6 = g + 4
	if a6&3 != 0 {
		R = a6
		goto i
	}
	u = a6
	goto h
j:
	o = T - d
	goto an
c:
	cG = w + -5
	cH = w + -4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 4
	cJ = cG + cI
	ba = cH + cI
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	cL = -2139062144
	if (16843008-cK|cK)&cL == cL {
		cG = cJ
		cH = ba
		goto aT
	}
	cM = cJ
	bb = ba
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 1
	cO = cM + cN
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if eE != 0 {
		cM = cO
		bb = bb + cN
		goto aU
	}
	T = cO
	goto j
am:
	aq = d + 1
	if aq&3 == 0 {
		w = aq
		goto c
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if eB == 0 {
		T = aq
		goto j
	}
	ar = d + 2
	if ar&3 == 0 {
		w = ar
		goto c
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if eC == 0 {
		T = ar
		goto j
	}
	cF = 3
	as = d + cF
	if as&cF == 0 {
		w = as
		goto c
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eD == 0 {
		T = as
		goto j
	}
	a9 = d + 4
	if a9&3 != 0 {
		T = a9
		goto j
	}
	w = a9
	goto c
r:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = 0
	h = 5381
	bc = cV
	V = cV
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = d + bc
	cW = o + V
	if uint32(cW) < 8 {
		goto aW
	}
	k = 33
	eX = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	eY = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(i+7))))
	h = (((((((h*k+eX)*k+eY)*k+eZ)*k+e0)*k+e1)*k+e2)*k+e3)*k + e4
	bc = bc + 8
	V = V + -8
	goto aV
ap:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	eV = Fn5242(m, eT, eU, c+16)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto s
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cS = cR + (eL|au)<<2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT == -1 {
		goto C
	}
	av = cR + cT
	eM = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if eM != au {
		goto aY
	}
	eN = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if eN == 0 {
		x = av
		goto D
	}
aY:
	cS = av + 12
	goto aX
aZ:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	fm = Fn5231(m, fl, d, o, c+16)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto s
a0:
	if W == 0 {
		goto aZ
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if fg == 7 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn5119(m, W)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
a1:
	fi = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	fj = Fn5240(m, fi, c+16)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto s
aW:
	y = d - V
	switch cW {
	default:
		bi = h
	case 1:
		goto a2
	case 2:
		c1 = h
		bh = y
		goto H
	case 3:
		goto a3
	case 4:
		cZ = h
		bf = y
		goto I
	case 5:
		goto a4
	case 6:
		cX = h
		bd = y
		goto J
	case 7:
		goto a5
	}
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	c5 = c4 + (fc|bi)<<2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 != -1 {
		goto a8
	}
	W = 0
a9:
	goto a0
K:
	fb = int32(*(*int8)(unsafe.Add(a, uint32(c3))))
	bi = c2*33 + fb
	goto a6
H:
	fa = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	c2 = c1*33 + fa
	c3 = bh + 1
	goto K
L:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	c1 = c0*33 + e9
	bh = bg + 1
	goto H
I:
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	c0 = cZ*33 + e8
	bg = bf + 1
	goto L
M:
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	cZ = cY*33 + e7
	bf = be + 1
	goto I
J:
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	cY = cX*33 + e6
	be = bd + 1
	goto M
a5:
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	cX = h*33 + e5
	bd = d - V + 1
	goto J
a2:
	c2 = h
	c3 = y
	goto K
a3:
	c0 = h
	bg = y
	goto L
a4:
	cY = h
	be = y
	goto M
a8:
	aw = c4 + c6
	fd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if fd != bi|-2147483648 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bj == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if fe != o {
		goto t
	}
	m.StepsLeft = b - 1
	ff = Fn7207(m, bj+16, d, o)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		W = aw
		goto a9
	}
t:
	c5 = aw + 12
	goto a7
aL:
	m.StepsLeft = b - 1
	Fn5096(m, X+8)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 4
	ft = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ft
	goto F
G:
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	c8 = 0
	if c8 < I {
		goto ba
	}
	c9 = c8
bb:
	bk = c9
	bl = p
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 0 {
		goto bd
	}
	da = *(*int32)(unsafe.Add(a, uint32(bl)))
	if da == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn5416(m, da)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
be:
	bk = bk + -1
	bl = bl + 4
	goto bc
ba:
	c9 = I
	goto bb
bd:
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	aK := m.StepsLeft
	a := m.M
	var a9, ba, bb, bc, b, a1, I, e, d, aZ, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, aL, f int32
	var g, aM, h, aN, i, j, k, l, n, o, p, q, r, s, ae, t int32
	var u, aO, v, aP, w, aQ, x, y, z, A, B, C, D, E, F, G int32
	var H, af, aR, a2, ag, ah, aS, ai, aj, aT, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, c, aU, ax, aV, ay, aW, az, aX, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aY, a0, a3, a4, a5, a6, a7 int32
	var a8 int32
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = l1
	a1 = l2
	I = a9
	e = ba
	d = bb
	aZ = bc
	for {
		aK--
		if aK < 0 {
			aK = base.StepsOut(m, aK)
		}
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
		K = 4
		L = *(*int32)(unsafe.Add(a, uint32(b+K)))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
		O = 12
		P = *(*int32)(unsafe.Add(a, uint32(b+O)))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = P
		Q = 16
		R = *(*int32)(unsafe.Add(a, uint32(b+Q)))
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = R
		S = 20
		T = *(*int32)(unsafe.Add(a, uint32(b+S)))
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = T
		U = *(*int32)(unsafe.Add(a, uint32(b+24)))
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b+28)))
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V
		W = *(*int32)(unsafe.Add(a, uint32(b+32)))
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = W
		X = *(*int32)(unsafe.Add(a, uint32(b+36)))
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = X
		Y = *(*int32)(unsafe.Add(a, uint32(b+40)))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Y
		Z = *(*int32)(unsafe.Add(a, uint32(b+44)))
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(b+48)))
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aa
		ab = *(*int32)(unsafe.Add(a, uint32(b+52)))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ab
		ac = *(*int32)(unsafe.Add(a, uint32(b+56)))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b+60)))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ad
		aL = 7
		f = base.I32_rotl(J+(aZ+(d&(I^e)^I))+-680876936, aL) + d
		g = base.I32_rotl(I+L+(f&(d^e)^e)+-389564586, O) + f
		aM = 17
		h = base.I32_rotl(e+N+(g&(f^d)^d)+606105819, aM) + g
		aN = 22
		i = base.I32_rotl(d+P+(h&(g^f)^f)+-1044525330, aN) + h
		j = base.I32_rotl(f+R+(i&(h^g)^g)+-176418897, aL) + i
		k = base.I32_rotl(g+T+(j&(i^h)^h)+1200080426, O) + j
		l = base.I32_rotl(U+h+(k&(j^i)^i)+-1473231341, aM) + k
		n = base.I32_rotl(i+V+(l&(k^j)^j)+-45705983, aN) + l
		o = base.I32_rotl(j+W+(n&(l^k)^k)+1770035416, aL) + n
		p = base.I32_rotl(k+X+(o&(n^l)^l)+-1958414417, O) + o
		q = base.I32_rotl(Y+l+(p&(o^n)^n)+-42063, aM) + p
		r = base.I32_rotl(n+Z+(q&(p^o)^o)+-1990404162, aN) + q
		s = base.I32_rotl(aa+o+(r&(q^p)^p)+1804603682, aL) + r
		ae = base.I32_rotl(ab+p+(s&(r^q)^q)+-40341101, O) + s
		t = base.I32_rotl(ac+q+(ae&(s^r)^r)+-1502002290, aM) + ae
		u = base.I32_rotl(ad+r+(t&(ae^s)^s)+1236535329, aN) + t
		aO = 5
		v = base.I32_rotl(L+s+((u^t)&ae^t)+-165796510, aO) + u
		aP = 9
		w = base.I32_rotl(U+ae+((v^u)&t^u)+-1069501632, aP) + v
		aQ = 14
		x = base.I32_rotl(Z+t+((w^v)&u^v)+643717713, aQ) + w
		y = base.I32_rotl(J+u+((x^w)&v^w)+-373897302, S) + x
		z = base.I32_rotl(T+v+((y^x)&w^x)+-701558691, aO) + y
		A = base.I32_rotl(Y+w+((z^y)&x^y)+38016083, aP) + z
		B = base.I32_rotl(ad+x+((A^z)&y^z)+-660478335, aQ) + A
		C = base.I32_rotl(R+y+((B^A)&z^A)+-405537848, S) + B
		D = base.I32_rotl(X+z+((C^B)&A^B)+568446438, aO) + C
		E = base.I32_rotl(ac+A+((D^C)&B^C)+-1019803690, aP) + D
		F = base.I32_rotl(P+B+((E^D)&C^D)+-187363961, aQ) + E
		G = base.I32_rotl(W+C+((F^E)&D^E)+1163531501, S) + F
		H = base.I32_rotl(ab+D+((G^F)&E^F)+-1444681467, aO) + G
		af = base.I32_rotl(N+E+((H^G)&F^G)+-51403784, aP) + H
		aR = base.I32_rotl(V+F+((af^H)&G^H)+1735328473, aQ) + af
		a2 = aR ^ af
		ag = base.I32_rotl(aa+G+(a2&H^af)+-1926607734, S) + aR
		ah = base.I32_rotl(T+H+(a2^ag)+-378558, K) + ag
		aS = 11
		ai = base.I32_rotl(W+af+(ag^aR^ah)+-2022574463, aS) + ah
		aj = base.I32_rotl(Z+aR+(ah^ag^ai)+1839030562, Q) + ai
		aT = 23
		ak = base.I32_rotl(ac+ag+(ai^ah^aj)+-35309556, aT) + aj
		al = base.I32_rotl(L+ah+(aj^ai^ak)+-1530992060, K) + ak
		am = base.I32_rotl(R+ai+(ak^aj^al)+1272893353, aS) + al
		an = base.I32_rotl(V+aj+(al^ak^am)+-155497632, Q) + am
		ao = base.I32_rotl(Y+ak+(am^al^an)+-1094730640, aT) + an
		ap = base.I32_rotl(ab+al+(an^am^ao)+681279174, K) + ao
		aq = base.I32_rotl(J+am+(ao^an^ap)+-358537222, aS) + ap
		ar = base.I32_rotl(P+an+(ap^ao^aq)+-722521979, Q) + aq
		as = base.I32_rotl(U+ao+(aq^ap^ar)+76029189, aT) + ar
		at = base.I32_rotl(X+ap+(ar^aq^as)+-640364487, K) + as
		au = base.I32_rotl(aa+aq+(as^ar^at)+-421815835, aS) + at
		av = base.I32_rotl(ad+ar+(at^as^au)+530742520, Q) + au
		aw = base.I32_rotl(N+as+(au^at^av)+-995338651, aT) + av
		c = -1
		aU = 6
		ax = base.I32_rotl(J+at+(aw|(au^c)^av)+-198630844, aU) + aw
		aV = 10
		ay = base.I32_rotl(V+au+(ax|(av^c)^aw)+1126891415, aV) + ax
		aW = 15
		az = base.I32_rotl(ac+av+(ay|(aw^c)^ax)+-1416354905, aW) + ay
		aX = 21
		aA = base.I32_rotl(T+aw+(az|(ax^c)^ay)+-57434055, aX) + az
		aB = base.I32_rotl(aa+ax+(aA|(ay^c)^az)+1700485571, aU) + aA
		aC = base.I32_rotl(P+ay+(aB|(az^c)^aA)+-1894986606, aV) + aB
		aD = base.I32_rotl(Y+az+(aC|(aA^c)^aB)+-1051523, aW) + aC
		aE = base.I32_rotl(L+aA+(aD|(aB^c)^aC)+-2054922799, aX) + aD
		aF = base.I32_rotl(W+aB+(aE|(aC^c)^aD)+1873313359, aU) + aE
		aG = base.I32_rotl(ad+aC+(aF|(aD^c)^aE)+-30611744, aV) + aF
		aH = base.I32_rotl(U+aD+(aG|(aE^c)^aF)+-1560198380, aW) + aG
		aI = base.I32_rotl(ab+aE+(aH|(aF^c)^aG)+1309151649, aX) + aH
		aJ = base.I32_rotl(R+aF+(aI|(aG^c)^aH)+-145523070, aU) + aI
		aY = base.I32_rotl(Z+aG+(aJ|(aH^c)^aI)+-1120210379, aV) + aJ
		a0 = base.I32_rotl(N+aH+(aY|(aI^c)^aJ)+718787259, aW) + aY
		a3 = a0 + d + base.I32_rotl(X+aI+(a0|(aJ^c)^aY)+-343485551, aX)
		a4 = a0 + e
		a5 = aY + I
		a6 = aJ + aZ
		a7 = b + 64
		a8 = a1 + -64
		if a8 != 0 {
			b = a7
			a1 = a8
			I = a5
			e = a4
			d = a3
			aZ = a6
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	m.StepsLeft = aK
	return a7
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, c, U, z, bk, V, W, A, X, p, q, bl, Y, bm, bn, Z int32
	var B, aa, C, D, d, ab, bo, bp, r, bq, br, bs, bt, e, ac, ad int32
	var s, ae, af, ag, ah, ai, aj, bu, E, bv, ak, al, am, bw, bx, by int32
	var bz, bA, an, bB, ao, ap, aq, ar, bC, bD, bE, bF, bG, F, bH, t int32
	var bI, as, bJ, u, at, bK, G, bL, au, bM, av, bN, bO, bP, aw, ax int32
	var bQ, ay, az, bR, bS, bT, bU, bV, bW, bX, aA, h, k, aB, aC, aD int32
	var aE, aF, f, H, i, v, aG, aH, aI, bY, I, aJ, aK, J, aL, aM int32
	var aN, bZ, b0, b1, b2, b3, b4, b5, aO, b6, g, aP, b7, aQ, aR, aS int32
	var b8, K, aT, b9, ca, aU, cb, l, aV, L, aW, aX, N, j, cc, O int32
	var cd, ce, cf, P, cg, w, ch, ci, x, cj, ck, cl, cm, aY, aZ, Q int32
	var a0, a1, cn, co, cp, cq, a2, R, a3, a4, a5, cr, cs, ct, cu, a6 int32
	var a7, a8, a9, cv, cw, cx, cy, ba, bb, bc, bd, cz, cA, cB, be, cC int32
	var cD, cE, cF, cG, bf, cH, bg, n, cI, cJ, cK, cL, cM, cN, cO, bh int32
	var cP, cQ, bi, cR, cS, cT, cU, S, cV, cW, y, cX, cY, cZ, c0, c1 int32
	var o, c2, c3, c4, c5, c6, c7, c8, c9, da, T, db int32
	var dc, dd int64
	_, _ = b1, c3
	bj = m.G0
	c = bj - 192
	m.G0 = c
	U = l2 + 84
	z = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(z+(bk|V)<<2)))
	if W == -1 {
		goto k
	}
	A = z + W
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X == l1 {
		C = A
		goto l
	}
	p = A
	q = X
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bl != V {
		goto d
	}
	if q == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != bm {
		goto d
	}
	m.StepsLeft = b - 1
	bn = Fn7207(m, q+16, l1+16, Y)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		C = p
		goto l
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Z == -1 {
		goto k
	}
	B = z + Z
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa != l1 {
		p = B
		q = aa
		goto w
	}
	C = B
l:
	D = C
x:
	if D == 0 {
		goto y
	}
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ab&12 == 0 {
		r = ab
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bo | 8
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = bp
z:
	if r&32 != 0 {
		goto A
	}
	if r&4 != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if br&1 != 0 {
		e = r
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = bt
B:
	ac = 16
	ad = e & ac
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = s & ac
	if ad != ae {
		goto C
	}
	af = 128
	ag = s & af
	ah = e & af
	if ag == ah {
		goto D
	}
	if e&64 == 0 {
		goto E
	}
D:
	ai = s & 7168
	if ai == 0 {
		goto m
	}
	if e&512 == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aj == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bu == 0 {
		goto m
	}
n:
	E = e & 7168
	if E != 0 {
		ak = E
		goto F
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e&7<<2)+uint32(_consts[253])))
	ak = bv
F:
	if uint32(ak) < uint32(ai) {
		goto G
	}
m:
	al = 7
	if uint32(e&al) < uint32(s&al) {
		goto H
	}
	if e&528 != 0 {
		goto I
	}
	am = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bw != 0 {
		t = am
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bx == 0 {
		t = am
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by == -1 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(uint32(bz+-32) >> 4)
	at = 1
K:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	G = bK + u<<4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bL == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn5094(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
o:
	if at == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(bP+u<<4)+8)) = 0
p:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bV & -513
I:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bW != 0 {
		goto M
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bX == 0 {
		goto q
	}
M:
	aA = 0
	h = aA
	k = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 2 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aB == 0 {
		goto O
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB+k)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aD != 0 {
		f = aC
		H = aD
		goto r
	}
	g = aC
	aP = 0
P:
	if g == 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if b7&64 == 0 {
		aU = aP
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ&512 != 0 {
		goto R
	}
	aR = 1
	if h == 0 {
		K = aR
		goto f
	}
	if aQ&128 == 0 {
		K = aR
		goto f
	}
R:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aS != 0 {
		goto S
	}
	aT = 0
T:
	if aT != 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = b9 | 16
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aU = ca
Q:
	if aU != 0 {
		goto U
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+276))
	*(*int32)(unsafe.Add(a, uint32(l2)+276)) = cb + 1
	l = *(*int32)(unsafe.Add(a, _consts[254]))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aV-L) < 8 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 8
	O = L
W:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = O
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
U:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cd != 1 {
		goto X
	}
	m.StepsLeft = b - 1
	ce = Fn3078(m, g, l2)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	x = ce
g:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(cj+k))) = x
b:
	h = h + 1
	k = k + 4
	goto N
Y:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	da = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + T
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = da + T
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c9 + T
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8429548, c+32)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 192
	m.StepsLeft = b
	return
q:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if cU&2 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if S == 0 {
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if cV != 0 {
		goto Z
	}
	y = 1
s:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cX&33554431 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	cY = Fn3080(m, l0, d, y, 1, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != -1 {
		goto i
	}
	m.StepsLeft = b - 1
	c0 = Fn3081(m, l2)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn5403(m)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = o
	m.StepsLeft = b - 1
	c3 = Fn5240(m, c0, c+176)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c6 != l2 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c7 & -268435457
	goto c
y:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cD == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+276))
	*(*int32)(unsafe.Add(a, uint32(l2)+276)) = cE + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cF&64 == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = cG | 16
t:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = bf + 1
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	bg = bf * 24
	n = cH + bg
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cI&64 != 0 {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = cJ & -17
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cK&64 != 0 {
		goto ac
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cL + 1
ac:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cM == 0 {
		cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.StepsLeft = b - 1
		cO = Fn5286(m, l1+16, cN)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cO
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l1
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bh
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bi = (bh | cQ) << 2
	cR = *(*int32)(unsafe.Add(a, uint32(cP+bi)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	*(*int32)(unsafe.Add(a, uint32(cS+bi))) = bg
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = cT + 1
	goto c
k:
	D = 0
	goto x
A:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	be = 16
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = l1 + be
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cB + be
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8428277, c+160)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = 16
	bb = l1 + ba
	*(*int32)(unsafe.Add(a, uint32(c+148))) = bb
	*(*int32)(unsafe.Add(a, uint32(c+144))) = cy + ba
	if ae != 0 {
		goto ad
	}
	bc = 8569754
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bb
	if ad != 0 {
		goto af
	}
	bd = 8569754
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cx + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8427675, c+128)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = 16
	a7 = l1 + a6
	*(*int32)(unsafe.Add(a, uint32(c+116))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+112))) = cu + a6
	if ag != 0 {
		goto ah
	}
	a8 = 8391534
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a7
	if ah != 0 {
		goto aj
	}
	a9 = 8391534
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ct + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8428715, c+96)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E != 0 {
		goto al
	}
	a2 = 8581403
am:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = a2
	R = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1 + R
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cq + R
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cp + R
	if e&2048 != 0 {
		goto an
	}
	a3 = 8500898
ao:
	if e&4096 != 0 {
		goto ap
	}
	a4 = a3
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	a5 = 64
	m.StepsLeft = b - 1
	Fn5345(m, a5, 8427506, c+a5)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = e & 1
	if aY != 0 {
		goto ar
	}
	aZ = 8442684
as:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aZ
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + Q
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl + Q
	if e&4 != 0 {
		goto at
	}
	a0 = 8502116
au:
	if aY != 0 {
		goto av
	}
	a1 = a0
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8427452, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	goto p
ax:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(bS+as<<4)+8)) = base.B2i32(bT&33554431 == 0)
	if t != 0 {
		goto p
	}
	goto u
e:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = int32(uint32(bI+-32) >> 4)
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ == -1 {
		goto ax
	}
	u = as
	at = t
	goto K
J:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = bA<<(uint(an)%32) + 32
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ao = 1
	ap = bB + ao
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ap
	aq = ap << (uint(an) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bC != ao {
		goto ay
	}
	m.StepsLeft = b - 1
	bD = Fn5423(m, ar, aq)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	F = bD
az:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = F
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(F+(bH+-32)&-16)+8)) = 4294967296
	t = 1
	goto e
ay:
	m.StepsLeft = b - 1
	bF = Fn5417(m, ar, aq)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG == 0 {
		F = bF
		goto az
	}
a:
	m.StepsLeft = b
	return
L:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ax = aw + u<<4
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = (bQ + -32) & -16
	az = aw + ay
	dc = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = dd
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(bR+ay)+8)) = 0
	goto u
r:
	i = *(*int32)(unsafe.Add(a, uint32(H+k)))
	if i == 0 {
		g = f
		aP = H
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v&268435456 == 0 {
		J = v
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG&512 != 0 {
		goto aA
	}
	aH = 1
	if h == 0 {
		I = aH
		goto j
	}
	if aG&128 == 0 {
		I = aH
		goto j
	}
aA:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aI != 0 {
		goto aB
	}
	aJ = 0
aC:
	if aJ == 0 {
		J = v
		goto v
	}
	aK = v & -268435457
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aK
	J = aK
v:
	if f == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aL != 0 {
		goto aD
	}
	aM = f
aE:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aN&4 == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J | 8
	goto b
O:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aF == aE {
		goto b
	}
	f = aE
	H = aF
	goto r
j:
	aJ = I
	goto aC
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(aI+h<<2)))
	I = base.B2i32(bY != 0)
	goto j
aD:
	aM = aL
	goto aE
aF:
	if aN&32 != 0 {
		goto aG
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	b1 = Fn3077(m, i, bZ, f, b0, l2, 0, 124)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
aG:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b5 + aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b4 + aO
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8562894, c+48)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = K
	goto T
S:
	b8 = *(*int32)(unsafe.Add(a, uint32(aS+h<<2)))
	K = base.B2i32(b8 != 0)
	goto f
V:
	aW = aV - l
	aX = 24
	if uint32(aX) < uint32(aW) {
		goto aH
	}
	N = aX
aI:
	m.StepsLeft = b - 1
	j = Fn5415(m, N)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[254])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + N
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 24
	O = j + 16
	goto W
aH:
	N = aW
	goto aI
X:
	P = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if P == 0 {
		goto aJ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cg + 1
aJ:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w == 0 {
		x = g
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ch&64 != 0 {
		x = g
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
	x = g
	goto g
ar:
	aZ = 8581403
	goto as
at:
	a0 = 8480924
	goto au
av:
	a1 = 8514846
	goto aw
al:
	a2 = 8442684
	goto am
an:
	a3 = 8559034
	goto ao
ap:
	a4 = 8559021
	goto aq
ah:
	a8 = 8391655
	goto ai
aj:
	a9 = 8391655
	goto ak
ad:
	bc = 8569758
	goto ae
af:
	bd = 8569758
	goto ag
h:
	y = 0
	goto s
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(S)))
	if cW != 0 {
		goto h
	}
	y = 2
	goto s
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c5&33554431 != 0 {
		goto Y
	}
	goto i
	goto i
}
func Fn3077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, c, e, O, a8, a9, q, P, A, Q, R, B, g, ba, x, S int32
	var T, bb, bc, bd, U, V, W, be, X, bf, bg, y, Y, Z, aa, ab int32
	var bh, bi, ac, ad, ae, af, bj, ag, bk, ah, bl, ai, aj, bm, ak, bn int32
	var bo, al, am, an, ao, bp, ap, bq, aq, br, ar, bs, as, at, bt, bu int32
	var bv, au, av, aw, ax, bw, ay, bx, az, by, aA, bz, bA, bB, r, aB int32
	var C, aC, aD, D, h, bC, s, bD, aE, E, aF, n, o, aG, t, bE int32
	var i, bF, bG, bH, u, aH, F, aI, aJ, G, j, bI, z, aK, H, k int32
	var d, aL, aM, bJ, bK, bL, aN, aO, aP, aQ, bM, aR, bN, aS, bO, aT int32
	var aU, aV, aW, aX, bP, I, bQ, bR, bS, p, bT, aY, aZ, bU, a0, bV int32
	var bW, bX, bY, J, a1, bZ, b0, v, a2, K, a3, a4, L, l, b1, w int32
	var b2, a5, a6, N, b3, f int32
	_ = bW
	a7 = m.G0
	c = a7 - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e&2097220 != 4 {
		goto o
	}
	O = 2
	if l6&16 == 0 {
		f = O
		goto b
	}
	if l1 == l4 {
		goto c
	}
	if l6&1 == 0 {
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a8&2 != 0 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 != 2 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[254]))
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(P-A) < 152 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 152
	x = A
q:
	base.MemoryCopy(m, x, l0, int32(152))
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	N = x
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b3 | 8
	f = O
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return f
c:
	N = l0
	goto r
o:
	S = l6 & 4
	if S == 0 {
		goto i
	}
	if e&32 == 0 {
		goto i
	}
	if l6&2 != 0 {
		goto d
	}
	T = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bb != 2 {
		U = T
		V = T
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	U = bd
	V = bc
s:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if W == 0 {
		X = 8581403
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = be + 16
t:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bf + 16
	m.StepsLeft = b - 1
	Fn5344(m, 64, U, V, 8563159, c+80)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Q = P - q
	R = 168
	if uint32(R) < uint32(Q) {
		goto u
	}
	B = R
v:
	m.StepsLeft = b - 1
	g = Fn5415(m, B)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[254])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + B
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 168
	x = g + 16
	goto q
u:
	B = Q
	goto v
a:
	m.StepsLeft = b
	return 0
d:
	f = 0
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		goto j
	}
	Y = 16
	Z = y & Y
	if Z == e&Y {
		goto w
	}
	if l6&2 != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z == 0 {
		goto x
	}
	ab = 0
	if aa&255 != 2 {
		ac = ab
		ad = ab
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ac = bi
	ad = bh
y:
	ae = 8581403
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if af == 0 {
		ag = ae
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = bj + 16
z:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ah == 0 {
		ai = ae
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bl + 16
A:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bk + 16
	aj = 64
	m.StepsLeft = b - 1
	Fn5344(m, aj, ac, ad, 8429681, c+aj)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if l6&16 == 0 {
		goto k
	}
	if e&12 == 0 {
		goto k
	}
	if l1 == l4 {
		goto e
	}
	if l6&1 == 0 {
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bA&2 != 0 {
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bB != 2 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[254]))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aB-C) < 152 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 152
	s = C
C:
	base.MemoryCopy(m, s, l0, int32(152))
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	bD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = l6 & 126
	E = s
	aF = bD
D:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aF | 8
	n = aE
	o = E
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aG != 0 {
		goto F
	}
	t = l2
G:
	if e&2097152 == 0 {
		i = l2
		goto l
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bE&64 != 0 {
		i = t
		goto l
	}
	f = 2
	goto b
w:
	as = 64
	if uint32(y&as) <= uint32(e&as) {
		goto j
	}
	if l6&2 != 0 {
		goto d
	}
	at = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bt != 2 {
		au = at
		av = at
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	au = bv
	av = bu
H:
	aw = 8581403
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ax == 0 {
		ay = aw
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bw + 16
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if az == 0 {
		aA = aw
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = by + 16
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bx + 16
	m.StepsLeft = b - 1
	Fn5344(m, 64, au, av, 8429486, c+32)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ak = 0
	if aa&255 != 2 {
		al = ak
		am = ak
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	al = bo
	am = bn
K:
	an = 8581403
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ao == 0 {
		ap = an
		goto L
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bp + 16
L:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq == 0 {
		ar = an
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = br + 16
M:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bq + 16
	m.StepsLeft = b - 1
	Fn5344(m, 64, al, am, 8429623, c+48)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = l6
	o = l0
	goto E
e:
	aE = l6
	E = l0
	aF = y
	goto D
B:
	aC = aB - r
	aD = 168
	if uint32(aD) < uint32(aC) {
		goto N
	}
	D = aD
O:
	m.StepsLeft = b - 1
	h = Fn5415(m, D)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[254])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + D
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 168
	s = h + 16
	goto C
N:
	D = aC
	goto O
F:
	t = aG
	goto G
l:
	if n&32 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bF == t {
		goto m
	}
	if l1 == l4 {
		goto f
	}
	if n&1 == 0 {
		goto f
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bG&2 != 0 {
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bH != 2 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[254]))
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aH-F) < 152 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 152
	z = F
Q:
	base.MemoryCopy(m, z, o, int32(152))
	*(*int32)(unsafe.Add(a, uint32(l5))) = z
	aK = n & -2
	H = z
R:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = t
	k = aK
	d = H
S:
	if k&8 == 0 {
		goto n
	}
	aL = 7
	if uint32(y&aL) <= uint32(e&aL) {
		goto n
	}
	if k&2 != 0 {
		goto d
	}
	aM = 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bJ != 2 {
		aN = aM
		aO = aM
		goto T
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+100))
	aN = bK
	aO = bL
T:
	aP = 8581403
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ == 0 {
		aR = aP
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aR = bM + 16
U:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aS == 0 {
		aT = aP
		goto V
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = bO + 16
V:
	aU = e & 1
	if aU != 0 {
		goto W
	}
	aV = 8442684
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bN + 16
	if e&4 != 0 {
		goto Y
	}
	aW = 8502116
Z:
	if aU != 0 {
		goto aa
	}
	aX = aW
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	m.StepsLeft = b - 1
	Fn5344(m, 64, aO, aN, 8427564, c)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	k = n
	d = o
	goto S
f:
	aK = n
	H = o
	goto R
P:
	aI = aH - u
	aJ = 168
	if uint32(aJ) < uint32(aI) {
		goto ac
	}
	G = aJ
ad:
	m.StepsLeft = b - 1
	j = Fn5415(m, G)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[254])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + G
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 168
	z = j + 16
	goto Q
ac:
	G = aI
	goto ad
n:
	if k&4 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	I = Fn3102(m, d, l1, i, l3)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if k&2 != 0 {
		f = I
		goto b
	}
	switch I + 1 {
	case 0:
		goto ae
	default:
	case 3:
		goto h
	}
	m.StepsLeft = b - 1
	Fn3103(m, d, l1, i, l3, I)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
h:
	J = 2
	if k&64 == 0 {
		f = J
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1&268435456 == 0 {
		f = J
		goto b
	}
	if l1 == l4 {
		goto g
	}
	if k&1 == 0 {
		goto g
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bZ&2 != 0 {
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b0 != 2 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[254]))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a2-K) < 152 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 152
	w = K
ag:
	base.MemoryCopy(m, w, d, int32(152))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = b2
	a6 = w
ah:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a5 & -268435457
	f = J
	goto b
W:
	aV = 8581403
	goto X
Y:
	aW = 8480924
	goto Z
aa:
	aX = 8514846
	goto ab
ae:
	m.StepsLeft = b - 1
	bR = Fn3081(m, l4)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn5403(m)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	aZ = p + 156
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bU != aY {
		goto ai
	}
	base.MemoryCopy(m, aZ, d, int32(88))
aj:
	a0 = p + 4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bV != 1 {
		goto ak
	}
	base.MemoryCopy(m, a0, i, int32(88))
al:
	*(*int32)(unsafe.Add(a, uint32(p)+312)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+308)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = p
	m.StepsLeft = b - 1
	bW = Fn5240(m, bR, c+96)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
ai:
	base.MemoryCopy(m, aZ, d, int32(152))
	goto aj
ak:
	base.MemoryCopy(m, a0, i, int32(152))
	goto al
g:
	a5 = a1
	a6 = d
	goto ah
af:
	a3 = a2 - v
	a4 = 168
	if uint32(a4) < uint32(a3) {
		goto am
	}
	L = a4
an:
	m.StepsLeft = b - 1
	l = Fn5415(m, L)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[254])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + L
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 168
	w = l + 16
	goto ag
am:
	L = a3
	goto an
}
func Fn3243(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, f, D, h, q, E, c, d, F, G, H, r, s, I, J int32
	var K, i, t, L, N, O, P, Q, R, u, S, T, U, V, W, v int32
	var X, e, w, x, y, j, Y, Z, k, aa, z, ab, l, ac, ad, ae int32
	var n, A, af, ag, B, ah, ai, aj, o, C, ak int32
	_, _ = K, O
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	p = 0
	f = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		c = f
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if D == 1 {
		goto h
	}
	h = l0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+128))
	E = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if E != 0 {
		h = q
		goto i
	}
	c = h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn3244(m, d+128, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[247]))
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if H&1 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if I != 166 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	if J != 0 {
		goto j
	}
	K = 320
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if c != l0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = i
l:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[255]))
	m.StepsLeft = b - 1
	O = Fn3385(m, N, 8489657, L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = i
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if Q&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3245(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if W != 0 {
		goto n
	}
	m.StepsLeft = b
	return l0
h:
	C = *(*int32)(unsafe.Add(a, uint32(f)+136))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+48))
	p = ak
	f = C
	goto f
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return o
b:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
j:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	z = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	if z&65280 == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
p:
	l = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	n = ad + ae
	A = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
	goto l
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if v != 0 {
		j = v
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	e = X
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if w != 0 {
		e = w
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if x == 0 {
		goto s
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = y
s:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
	j = e
q:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if Y == 0 {
		goto e
	}
	o = j
	goto c
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai&-1008 != 0 {
		o = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = c
	goto c
}
func Fn3245(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, J, ax, e, K, L, N, w, ay, az, aA, k, aB, c, aC, O int32
	var aD, l, aE, aF, aG, P, aH, aI, aJ, aK, Q, aL, aM, R, aN, aO int32
	var n, S, aP, aQ, aR, T, U, d, h, V, x, aS, o, y, W, X int32
	var Y, aT, aU, z, A, Z, aV, aa, aW, aX, B, C, p, ab, ac, aY int32
	var aZ, i, D, a0, ad, a1, E, a2, j, a3, a4, a5, q, r, ae, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, s, bg, bh, bi, F, bj, af int32
	var bk, ag, bl, bm, ah, bn, bo, bp, bq, br, ai, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, G, bI, bJ, bK, t int32
	var aj, bL, bM, bN, bO, bP, bQ, bR, u, bS, ak, bT, al, bU, bV, am int32
	var bW, f, an, ao, ap, H, bX, bY, bZ, v, b0, b1, b2, b3, b4, aq int32
	var b5, b6, b7, ar, b8, g, as, at, au, I, b9, ca, cb, cc, cd, av int32
	_, _, _, _ = aM, aO, aP, b0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aw == 0 {
		k = l0
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J != 0 {
		w = J
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	e = ax
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if K != 0 {
		e = K
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if L == 0 {
		goto q
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = N
q:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
	w = e
o:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if ay != 0 {
		k = w
		goto g
	}
	m.StepsLeft = b - 1
	az = Fn3243(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = az
g:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if aB == 0 {
		goto h
	}
	c = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if aC&1 == 0 {
		goto r
	}
	O = 0
	m.StepsLeft = b - 1
	Fn5351(m, O, 8438404, O)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b
	return
s:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	cd = cc & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(cd)
	goto h
r:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if l&8 == 0 {
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aE != 0 {
		aF = l & 247
		*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(aF)
		m.StepsLeft = b
		return
	}
t:
	aG = *(*int32)(unsafe.Add(a, _consts[256]))
	if aG == 0 {
		Q = l
		goto u
	}
	P = 16
	aH = l | P
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	aJ = aI | P
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	Q = aK
u:
	aL = Q & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(aL)
	aM = 328
	R = *(*int32)(unsafe.Add(a, _consts[257]))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, _consts[257])) = 0
	aO = 320
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = aN
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = base.B2i32(c != l0)
	if c != l0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = n
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	aR = aQ | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(aR)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if T == 0 {
		goto i
	}
	U = c + 112
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	if T != 7 {
		goto x
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+124))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(V) < uint32(h) {
		goto y
	}
	x = V
z:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS&4 == 0 {
		goto A
	}
	o = h
	y = h<<4 + -16
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == o {
		goto b
	}
	W = o + 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = y + 16
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X+y+24))))
	if aT == 0 {
		o = W
		y = Y
		goto B
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	z = X + Y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = 4
	aV = *(*int32)(unsafe.Add(a, uint32(z+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(z+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	av = 0
	if aa&65280 == av {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
C:
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o + av
	q = Z
	r = W
e:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
j:
	*(*int32)(unsafe.Add(a, _consts[257])) = R
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	bz = by & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	bB = bA & 238
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(bB)
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = n
	goto w
k:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	bM = bL & 238
	*(*uint8)(unsafe.Add(a, uint32(c)+196)) = uint8(bM)
	if t == aj {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bN == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bO = Fn3235(m, t)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
l:
	*(*int32)(unsafe.Add(a, _consts[257])) = R
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	bQ = *(*int32)(unsafe.Add(a, _consts[247]))
	if bQ == 0 {
		goto D
	}
	if c != l0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3236(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3379(m, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aq == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+24)))
	if b6 != 166 {
		goto m
	}
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b7 == 0 {
		c = l0
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ar != 0 {
		I = ar
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = b8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if as != 0 {
		g = as
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if at == 0 {
		goto J
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(at)+140)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = au
J:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	I = g
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if b9 != 0 {
		c = I
		goto d
	}
	m.StepsLeft = b - 1
	ca = Fn3243(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	c = ca
	goto d
f:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = bK
	goto k
K:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn386(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, _consts[258]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if G == 0 {
		t = bE
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, _consts[259]))
	if G != bI {
		goto f
	}
	m.StepsLeft = b - 1
	Fn389(m, G, c+56)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto f
L:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bx
	goto j
i:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bq == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn3234(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
M:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 28
	bt = *(*int32)(unsafe.Add(a, _consts[260]))
	if bt != -1 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bv = *(*int32)(unsafe.Add(a, _consts[258]))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto f
b:
	m.StepsLeft = b - 1
	Fn5095(m, U)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	goto i
x:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ae + 1
	if ae == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[247]))
	if a9 != 0 {
		goto b
	}
N:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == -1 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	m.StepsLeft = b - 1
	s = m.T0[bf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[247]))
	if bh != 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	if af&65280 == 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bk + 1
O:
	ag = c + 72
	m.StepsLeft = b - 1
	Fn5095(m, ag)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if ah == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32))(m, d, ag)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[247]))
	if bo == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	goto b
y:
	x = h
	goto z
A:
	B = h
	C = h*24 + -24
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == B {
		goto b
	}
	p = B + 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = C + 24
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ab+C+32))))
	if aY == 0 {
		B = p
		C = ac
		goto P
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	i = ab + ac
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	if ad&65280 == 0 {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a1 + 1
Q:
	E = c + 72
	m.StepsLeft = b - 1
	Fn5095(m, E)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if j == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a3&64 != 0 {
		q = 6
		r = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a4 + 1
	q = 262
	r = p
	goto e
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	q = 4
	r = p
	goto e
m:
	goto s
D:
	if c == l0 {
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if b4 != 0 {
		goto G
	}
	goto c
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bV == 0 {
		v = l0
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if am != 0 {
		H = am
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = bW
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if an != 0 {
		f = an
		goto T
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if ao == 0 {
		goto U
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+140)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = ap
U:
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f
	H = f
S:
	bX = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if bX != 0 {
		v = H
		goto n
	}
	m.StepsLeft = b - 1
	bY = Fn3243(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	v = bY
n:
	m.StepsLeft = b - 1
	b0 = Fn3246(m, v, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	b3 = b2 & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(b3)
	c = v
	goto d
F:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ak == 0 {
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bT == 1 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+24)))
	if bU == 149 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[261])) = al
	*(*int32)(unsafe.Add(a, uint32(u))) = 11253092
	goto c
}
func Fn4061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aL, aM, aN, n, y, aO, e, aP, I, aQ, J, aR, K, aS, L int32
	var N, aT, k, aU, O, aV, aW, aX, P, o, aY, Q, aZ, a0, a1, R int32
	var p, a2, a3, S, T, a4, a5, a6, q, z, a7, f, a8, U, a9, V int32
	var ba, W, bb, X, Y, bc, bd, be, bf, bg, A, bh, Z, bi, bj, bk int32
	var r, aa, bl, g, bm, ab, bn, ac, bo, ad, bp, ae, af, bq, ag, l int32
	var br, ah, bs, bt, bu, ai, s, bv, aj, bw, bx, by, ak, bz, al, B int32
	var bA, bB, bC, t, bD, bE, am, an, ao, bF, bG, bH, ap, C, bI, bJ int32
	var bK, bL, bM, h, bN, aq, D, bO, bP, bQ, bR, bS, bT, bU, u, bV int32
	var bW, ar, as, bX, bY, bZ, v, E, b0, i, b1, at, b2, au, b3, av int32
	var b4, aw, ax, b5, b6, b7, F, b8, ay, b9, ca, cb, w, az, cc, j int32
	var cd, aA, ce, aB, cf, aC, cg, aD, aE, ch, aF, ci, cj, aG, aH, x int32
	var ck, aI, cl, cm, cn, co, cp, cq, cr, G, d, aJ, aK, cs, ct, cu int32
	var cv, H int32
	_, _ = bz, bN
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c&136249344 != 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	n = l0 + 48
	y = aN
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto p
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if aO == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	I = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	n = n + 16
	y = y + -1
	goto o
n:
	if c&196608 != 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	q = l0 + 48
	z = a6
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto t
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	if a7 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	U = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	q = q + 16
	z = z + -1
	goto s
p:
	if c&2097152 == 0 {
		goto v
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	O = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3232(m, k)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[262])) = l0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	a2 = *(*int32)(unsafe.Add(a, _consts[247]))
	if a2 == 0 {
		goto x
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if a3 == 149 {
		T = p
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[261])) = p
	S = 11253092
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	T = S
y:
	m.StepsLeft = b
	return T | 1
q:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J != 26 {
		L = e
		N = J
		goto z
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aR&2 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = K
	N = aS
z:
	if N&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, L)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
v:
	if c&4194304 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = P + -48
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3232(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
w:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aW&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(P+-44)))
	if a0&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, o)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b
	return p + 28 | 1
r:
	if c&131072 != 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if bF < 1 {
		ap = ao
		C = c
		goto C
	}
	m.StepsLeft = b - 1
	Fn4838(m, l0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = bH
	C = c | 1073741824
C:
	m.StepsLeft = b - 1
	Fn3015(m, ap)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3008(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5412(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = h
	if C&262144 == 0 {
		goto D
	}
	bN = 312
	aq = *(*int32)(unsafe.Add(a, _consts[263]))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, _consts[262])) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, _consts[264])) = bP
	*(*int32)(unsafe.Add(a, _consts[263])) = D
	m.StepsLeft = b - 1
	Fn5416(m, aq)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
E:
	if C&1073741824 == 0 {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bS < 1 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4837(m, h)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, _consts[247]))
	if bV == 0 {
		goto G
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	if bW == 149 {
		as = u
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[261])) = u
	ar = 11253092
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	as = ar
H:
	m.StepsLeft = b
	return as | 1
t:
	if c&1048576 == 0 {
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn3640(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
I:
	if c&134217728 == 0 {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3653(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
J:
	if c&524288 == 0 {
		goto K
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+56))
	Z = 4
	bi = *(*int32)(unsafe.Add(a, uint32(A)+44))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = l0 + bh<<(uint(Z)%32) + bi<<(uint(Z)%32) + 48
	aa = bj - bk
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if bl == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
f:
	ag = aa + 1
	if ag != 0 {
		r = r + 16
		aa = ag
		goto L
	}
K:
	if c&2097152 == 0 {
		goto N
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn3232(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c&262144 == 0 {
		goto P
	}
	bz = 312
	al = *(*int32)(unsafe.Add(a, _consts[263]))
	B = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, _consts[262])) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, _consts[264])) = bB
	*(*int32)(unsafe.Add(a, _consts[263])) = B
	m.StepsLeft = b - 1
	Fn5416(m, al)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
Q:
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	bD = *(*int32)(unsafe.Add(a, _consts[247]))
	if bD == 0 {
		goto R
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if bE == 149 {
		an = t
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[261])) = t
	am = 11253092
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	an = am
S:
	m.StepsLeft = b
	return an | 1
u:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V != 26 {
		X = f
		Y = V
		goto T
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if ba&2 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = W
	Y = bb
T:
	if Y&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, X)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
M:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac != 26 {
		ae = g
		af = ac
		goto U
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bo&2 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = ad
	af = bp
U:
	if af&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5072(m, ae)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto f
N:
	if c&4194304 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = ai + -48
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn3232(m, s)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
O:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
V:
	bx = *(*int32)(unsafe.Add(a, uint32(ai+-44)))
	if bx&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, s)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto c
P:
	*(*int32)(unsafe.Add(a, _consts[262])) = l0
	goto Q
R:
	m.StepsLeft = b
	return t + 28 | 1
B:
	if c&65536 != 0 {
		goto W
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+56))
	v = l0 + 48
	E = bZ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto Y
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+9))))
	if b0 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	at = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn5094(m, i)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
g:
	v = v + 16
	E = E + -1
	goto X
D:
	*(*int32)(unsafe.Add(a, _consts[262])) = l0
	goto E
F:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bU | 1073741824
	goto k
G:
	m.StepsLeft = b
	return u + 28 | 1
j:
	m.StepsLeft = b
	return H
W:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if cq < 1 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4838(m, l0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
ab:
	G = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if d == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ == 0 {
		G = d
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK&1048576 == 0 {
		G = d
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cs != co {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	if ct < 1 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4837(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
h:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = cv
	H = 1
	goto j
Y:
	if c&135790592 == 0 {
		goto m
	}
	if c&1048576 == 0 {
		goto ad
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn3640(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
ad:
	if c&524288 == 0 {
		goto ae
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+56))
	ay = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = l0 + b8<<(uint(ay)%32) + b9<<(uint(ay)%32) + 48
	az = ca - cb
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w+9))))
	if cc == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
i:
	aF = az + 1
	if aF != 0 {
		w = w + 16
		az = aF
		goto af
	}
ae:
	if c&134217728 == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3653(m, ci)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
m:
	aG = 1
	if c&4194304 == 0 {
		H = aG
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = aH + -48
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn3232(m, x)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if au != 26 {
		aw = i
		ax = au
		goto ai
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if b3&2 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = av
	ax = b4
ai:
	if ax&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, aw)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto g
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aB != 26 {
		aD = j
		aE = aB
		goto aj
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if cf&2 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = aC
	aE = cg
aj:
	if aE&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5072(m, aD)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto i
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(aH+-44)))
	if cm&-1008 != 0 {
		H = aG
		goto j
	}
	m.StepsLeft = b - 1
	Fn5072(m, x)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
aa:
	if c&1073741824 == 0 {
		goto h
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK | 1073741824
	goto h
}
func Fn4402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, B, K, am, bw, bx, g, an, by, ao, ap, bz, r, aq, ar int32
	var bA, as, at, au, bB, bC, bD, bE, av, C, bF, bG, bH, L, bI, aw int32
	var bJ, ax, bK, bL, bM, bN, N, bO, ay, bP, az, bQ, bR, aA, i, s int32
	var t, O, bS, bT, P, aB, bU, aC, n, bV, aD, Q, bW, bX, aE, bY int32
	var aF, bZ, b0, aG, R, aH, d, S, T, b1, b2, u, aI, b3, aJ, b4 int32
	var b5, b6, U, b7, aK, b8, aL, b9, ca, aM, cb, cc, cd, V, ce, aN int32
	var cf, aO, cg, ch, j, aP, D, ci, o, E, cj, aQ, ck, W, aR, aS int32
	var cl, cm, aT, aU, cn, co, cp, aV, cq, v, cr, cs, aW, ct, cu, k int32
	var X, cv, aX, cw, aY, cx, aZ, cy, Y, Z, cz, e, F, w, cA, a0 int32
	var a1, cB, cC, cD, cE, a2, a3, cF, a4, a5, a6, cG, cH, cI, cJ, a7 int32
	var G, cK, cL, cM, aa, cN, a8, cO, a9, cP, cQ, cR, cS, ab, cT, ba int32
	var cU, bb, cV, cW, cX, x, bc, H, ac, I, cY, bd, cZ, c0, be, c1 int32
	var bf, ad, c2, c3, c4, ae, J, f, h, y, bg, af, p, c5, c6, q int32
	var z, c7, c8, bh, bi, c9, da, bj, bk, db, dc, dd, bl, de, A, df int32
	var dg, dh, di, l, ag, dj, bm, dk, bn, dl, bo, dm, bp, ah, ai, aj int32
	var dn, do, ak, dp, bq, dq, br, dr, ds, dt, du, al, dv, bs, dw, bt int32
	var dx, dy, dz, dA, bu int32
	var dB, dC int64
	_ = c7
	bv = m.G0
	c = bv - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K&6 == 0 {
		goto z
	}
	g = l0 + B
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if an == 7 {
		aA = g
		goto p
	}
	if an != 10 {
		r = g
		goto q
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if by&12 == 0 {
		r = g
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = ao + 8
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if bz == 7 {
		aA = ap
		goto p
	}
	r = ap
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aq != 10 {
		as = r
		at = aq
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bA
A:
	au = at & 255
	switch au {
	case 0:
		av = 8464064
		goto r
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	bE = Fn3416(m, au)
	a = m.M
	b = m.StepsLeft
	C = bE
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	Fn5353(m, 8457201, c+16)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bG&6 == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if bI == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn5094(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
j:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bM&6 == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = l0 + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bO == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn5094(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
b:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = dA
E:
	m.G0 = c + 48
	m.StepsLeft = b
	return bu
z:
	if K == 8 {
		goto F
	}
	if K != 1 {
		g = 0
		goto g
	}
	g = B
	goto g
F:
	am = l0 + B
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bw != 0 {
		g = am
		goto g
	}
	m.StepsLeft = b - 1
	Fn4129(m, B, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		g = 11252440
		goto g
	}
a:
	m.StepsLeft = b
	return 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if s == 0 {
		goto G
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s&6 == 0 {
		goto H
	}
	if s != 2 {
		goto I
	}
	e = l0 + t
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch cA + -1 {
	case 0:
		goto J
	default:
	case 3:
		goto K
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if cC < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	cD = Fn3445(m, e, c+32, 3)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto M
	}
L:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a2 != 10 {
		a4 = e
		a5 = a2
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	a4 = a3 + 8
	a5 = cF
N:
	a6 = a5 & 255
	switch a6 {
	case 0:
		a7 = 8464064
		goto s
	default:
	case 2:
		goto O
	case 3:
		goto P
	case 8:
		goto Q
	}
	m.StepsLeft = b - 1
	cJ = Fn3416(m, a6)
	a = m.M
	b = m.StepsLeft
	G = cJ
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn5353(m, 8457363, c)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cL&6 == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = l0 + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+9)))
	if cN == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	cO = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cO + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if a9 != 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn5094(m, cP)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
l:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cR&6 == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = l0 + cS
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+9)))
	if cT == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	Fn5094(m, cV)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
r:
	C = av
	goto i
C:
	av = 8477836
	goto r
B:
	C = 8481809
	goto i
D:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	C = bD + 16
	goto i
d:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dt&6 == 0 {
		goto m
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = l0 + du
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if dv == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	dw = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	Fn5094(m, dx)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
m:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = dz + 28
	goto E
R:
	m.StepsLeft = b - 1
	Fn4129(m, t, l0)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e = 11252440
	goto c
G:
	aC = 4
	n = l0 + aC
	bV = *(*int32)(unsafe.Add(a, _consts[264]))
	aD = *(*int32)(unsafe.Add(a, _consts[262]))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32((bV-aD)>>(uint(aC)%32)) <= uint32(Q) {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[262])) = aD + Q<<4
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = bW
T:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = 0
	R = aF + 48
	aH = aG
	d = b0
	S = bZ
	T = aG
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b1&4 == 0 {
		goto V
	}
	u = aH
	aI = d + 16
W:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b3 == 0 {
		Y = R
		Z = T
		goto n
	}
	if u == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	aJ = Fn3655(m, n, u, c+44, c+32)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aJ != 0 {
		j = aJ
		goto t
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b5&6 == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = l0 + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if b7 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	Fn5094(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
H:
	if s == 8 {
		goto Y
	}
	if s != 1 {
		e = 0
		goto c
	}
	e = t
	goto c
I:
	O = l0 + t
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bS != 10 {
		e = O
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	e = bT + 8
	goto c
Y:
	P = l0 + t
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aB == 0 {
		goto R
	}
	if aB != 10 {
		e = P
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	e = bU + 8
	goto c
S:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	aE = Fn3648(m, bX, 0, Q)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	aF = aE
	goto T
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = b2
	aI = d + 24
	goto W
n:
	R = Y
	aH = u
	d = aI
	S = S + -1
	T = Z
	goto U
t:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = aP + -1
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(E) <= uint32(D) {
		goto Z
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	W = cj
	aR = D
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR<<4)+11)))
	if cl&6 == 0 {
		aW = W
		goto u
	}
	if W&255 == 10 {
		k = d
		goto e
	}
	if uint32(D) < uint32(E) {
		aT = D
		goto ab
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if cm&64 == 0 {
		goto ac
	}
	aT = E
ab:
	aU = 4
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aT<<(uint(aU)%32))+11)))
	if cn&aU != 0 {
		k = d
		goto e
	}
ac:
	m.StepsLeft = b - 1
	Fn3614(m, o, aP)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cp == 0 {
		goto ad
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cq + 1
ad:
	m.StepsLeft = b - 1
	v = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 111669149697
	dB = *(*int64)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = v
v:
	if u != 0 {
		Y = j
		Z = 1
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aY)+28)) = cx + aZ
	cy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cy + aZ
	Y = j + 16
	Z = 0
	goto n
X:
	if T&1 == 0 {
		j = R
		goto t
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn5351(m, aM, 8404057, aM)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cc&6 == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = l0 + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if ce == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	cf = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn5094(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
e:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if aX&65280 == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
	goto v
u:
	if aW&255 != 10 {
		k = d
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if ct&4 != 0 {
		k = d
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	k = cu + 8
	goto e
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if ck&64 == 0 {
		aW = aQ
		goto u
	}
	W = aQ
	aR = E
	goto aa
o:
	if -1 < x {
		H = x
		goto ae
	}
	bc = F - w + x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bc
	H = bc
ae:
	if uint32(F) <= uint32(w) {
		goto h
	}
	if H < 1 {
		goto h
	}
	ac = F - w
	if H <= ac {
		I = H
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
	I = ac
af:
	cY = *(*int32)(unsafe.Add(a, _consts[264]))
	bd = *(*int32)(unsafe.Add(a, _consts[262]))
	if uint32((cY-bd)>>4) <= uint32(I) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[262])) = bd + I<<4
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = cZ
ah:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ae = c4
	J = w
	f = c3
	h = bf + 48
	y = ad
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto h
	}
	bg = f + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if af == 0 {
		ah = J
		ai = h
		aj = y
		goto w
	}
	if J == 0 {
		goto aj
	}
	ah = J + -1
	ai = h
	aj = y
w:
	ae = ae + -1
	J = ah
	f = f + (c2<<(uint(ad)%32)&8 ^ 24)
	h = ai
	y = aj
	goto ai
J:
	a1 = F - w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a1
	x = a1
	goto o
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	x = a0
	goto o
M:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	x = cX
	goto o
s:
	G = a7
	goto k
P:
	a7 = 8477836
	goto s
O:
	G = 8481809
	goto k
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(a4)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	G = cI + 16
	goto k
h:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dn&6 == 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = l0 + do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if dp == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	dq = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	Fn5094(m, dr)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto d
ag:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	be = Fn3648(m, c0, 0, I)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	bf = be
	goto ah
aj:
	p = y + -1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if c5 <= p {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	c7 = base.B2i32(uint32(p) < uint32(z))
	if uint32(p) < uint32(z) {
		bh = p
		goto ak
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if c8&64 == 0 {
		goto x
	}
	bh = z
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(q)+28))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bh<<4)+11)))
	if c9&6 == 0 {
		goto x
	}
	if af == 10 {
		l = f
		goto f
	}
	if uint32(p) < uint32(z) {
		bj = p
		goto al
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if da&64 == 0 {
		goto am
	}
	bj = z
al:
	bk = 4
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj<<(uint(bk)%32))+11)))
	if db&bk != 0 {
		l = f
		goto f
	}
am:
	m.StepsLeft = b - 1
	Fn3614(m, q, y)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if dd == 0 {
		goto an
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = de + 1
an:
	m.StepsLeft = b - 1
	A = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 111669149697
	dg = *(*int32)(unsafe.Add(a, uint32(bg)))
	dC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dg
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = A
y:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(bn)+28)) = dl + bo
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = dm + bo
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bp
	ah = 0
	ai = h + 16
	aj = bp
	goto w
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if bm&65280 == 0 {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	goto y
x:
	if af != 10 {
		l = f
		goto f
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if dh&4 != 0 {
		l = f
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	l = di + 8
	goto f
}
func Fn4542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cr, c, A, aQ, cs, ct, aR, cu, cv, aS, cw, B, cx, aT, d int32
	var cy, ae, aU, r, cz, C, aV, aW, D, aX, aY, aZ, cA, cB, a0, cC int32
	var cD, af, a1, a2, ag, cE, e, ah, y, z, a3, ai, cF, a4, h, aj int32
	var E, a5, cG, ak, a6, cH, s, cI, cJ, cK, cL, cM, cN, F, cO, a7 int32
	var cP, cQ, a8, a9, cR, ba, cS, j, cT, G, cU, bb, bc, al, am, bd int32
	var be, cV, cW, bf, H, bg, I, bh, J, cX, bi, cY, cZ, bj, bk, c0 int32
	var bl, c1, k, c2, K, c3, bm, bn, an, ao, bo, bp, c4, c5, bq, L int32
	var br, N, bs, ap, bt, c6, c7, c8, c9, t, aq, da, db, ar, dc, dd int32
	var de, as, l, df, O, dg, bu, bv, at, au, bw, bx, dh, di, by, P int32
	var bz, Q, bA, dj, av, dk, bB, bC, dl, aw, dm, dn, do, dp, dq, dr int32
	var ax, bD, ds, dt, du, bE, bF, dv, bG, bH, bI, ay, bJ, R, dw, dx int32
	var bK, dy, f, bL, dz, dA, u, dB, dC, dD, dE, dF, dG, bM, bN, dH int32
	var g, az, aA, dI, aB, bO, i, dJ, S, bP, dK, aC, bQ, dL, v, dM int32
	var dN, dO, dP, dQ, dR, T, dS, bR, dT, dU, bS, bT, dV, bU, dW, n int32
	var dX, U, dY, bV, bW, aD, aE, bX, bY, dZ, d0, bZ, V, b0, W, b1 int32
	var X, d1, b2, d2, d3, b3, b4, d4, b5, d5, o, d6, Y, d7, b6, b7 int32
	var aF, aG, b8, b9, d8, d9, ca, Z, cb, aa, cc, aH, cd, ea, eb, ec int32
	var ed, w, aI, ee, ef, aJ, eg, eh, ei, aK, p, ej, ab, ek, ce, cf int32
	var aL, aM, cg, ch, el, em, ci, ac, cj, ad, ck, en, aN, eo, cl, cm int32
	var ep, aO, eq, er, es, et, eu, ev, ew, cn, ex, ey, ez, eA, eB, co int32
	var eC, eD, eE, eF, eG, eH, eI, cp, eJ, eK, q, aP, eL, eM, eN, cq int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	_, _ = ez, eQ
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + cr
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) < uint32(x) {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	m.StepsLeft = b - 1
	aR = Fn5201(m, A-x+1)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	m.StepsLeft = b - 1
	Fn5205(m, aR)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	B = 4
	cx = *(*int32)(unsafe.Add(a, uint32(aS)+44))
	aT = l0 + cw<<(uint(B)%32) + cx<<(uint(B)%32)
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = cy + ae<<(uint(B)%32)
	r = cs + ct<<(uint(B)%32)
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cz&33554431 != 0 {
		goto G
	}
	C = 0
	aV = x
	aW = ae
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = aT + C
	aX = D + 56
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY&65280 == 0 {
		a0 = aY
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D+48)))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cA + 1
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	a0 = cB
I:
	cC = *(*int32)(unsafe.Add(a, uint32(D+48)))
	cD = *(*int32)(unsafe.Add(a, uint32(D+52)))
	af = aU + C
	*(*int32)(unsafe.Add(a, uint32(af+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(af+4))) = cD
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	a1 = 1
	a2 = aW + a1
	ag = aV + a1
	if uint32(ag) <= uint32(A) {
		C = C + 16
		aV = ag
		aW = a2
		goto H
	}
	bJ = ag
	R = a2
J:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	dx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R - dw + dx
	bK = bJ
K:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dy&8 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	u = dz + dA<<4
	dB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dB&33554431 == 0 {
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(dC) < 2 {
		goto w
	}
	m.StepsLeft = b - 1
	dD = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dF&64 != 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dG + -1
w:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	g = bN
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == bN+dH*24 {
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if az == 0 {
		goto N
	}
	if az != 10 {
		aB = 0
		bO = az
		i = g
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	aB = aA
	bO = dI
	i = aA + 8
O:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bP = bO & 255
	if int32(uint32(S)>>(uint(bP)%32))&1 != 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S&29360128 == 0 {
		goto d
	}
	if bP != 8 {
		goto d
	}
	if S&4194304 == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if S&524288 != 0 {
		goto Q
	}
	bQ = aC + 4
	dL = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = bQ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bQ+dL<<3) <= uint32(v) {
		goto d
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	if dM&8 == 0 {
		goto S
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v)))
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	m.StepsLeft = b - 1
	dQ = Fn3592(m, dN, dP)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		goto g
	}
b:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ew == 0 {
		goto T
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	ex = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ex + 1
T:
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ez = Fn5228(m, ey, dJ, g)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
N:
	g = g + 24
	goto M
x:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return eX
o:
	m.StepsLeft = b - 1
	Fn3576(m, cG, r, ah, e)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	eW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y - eV + eW
	goto x
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	bK = x
	goto K
a:
	m.StepsLeft = b
	return 0
G:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cE | 524288
	e = aT + 48
	ah = x
	y = ae
	z = aU
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a3 != 10 {
		a4 = a3
		h = e
		aj = 0
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	a4 = cF
	h = ai + 8
	aj = ai
V:
	E = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = a4 & 255
	if int32(uint32(E)>>(uint(a5)%32))&1 != 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E&29360128 == 0 {
		goto e
	}
	if a5 != 8 {
		goto e
	}
	if E&4194304 == 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if E&524288 != 0 {
		goto X
	}
	a6 = ak + 4
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = a6
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a6+cH<<3) <= uint32(s) {
		goto e
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	if cI&8 == 0 {
		goto Z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	m.StepsLeft = b - 1
	cM = Fn3592(m, cJ, cL)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto h
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD&65280 == 0 {
		bE = ax
		bF = bD
		goto aa
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds + 1
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = du
	bF = dt
aa:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	bG = 16
	bH = 1
	bI = y + bH
	ay = ah + bH
	if uint32(ay) <= uint32(A) {
		e = e + bG
		ah = ay
		y = bI
		z = z + bG
		goto U
	}
	bJ = ay
	R = bI
	goto J
X:
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+16))
	m.StepsLeft = b - 1
	dq = Fn3592(m, ak, dp)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto o
	}
	goto c
e:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ap&4096 == 0 {
		goto ab
	}
	bt = 0
	m.StepsLeft = b - 1
	c6 = Fn3538(m, h, bt, bt)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto c
	}
ab:
	if ap&32768 == 0 {
		goto p
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if c8 != 8 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	t = c9
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if da != 8 {
		goto ad
	}
	db = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = db
z:
	l = as
ae:
	if l == 0 {
		goto p
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(df)+16))
	if O == l {
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dg&1 == 0 {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)+268))
	if bu != 0 {
		goto ag
	}
	bA = 0
ah:
	if bA != 0 {
		goto c
	}
p:
	if aj == 0 {
		goto ai
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if dj != 0 {
		goto o
	}
ai:
	av = 0
	dk = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = *(*int32)(unsafe.Add(a, uint32(dk)+32))
	if bB == av {
		aw = av
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC == 0 {
		aw = av
		goto A
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aw = int32(uint32(dl) >> 31)
A:
	m.StepsLeft = b - 1
	dm = Fn3578(m, ap, h, aw, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		goto c
	}
	goto o
W:
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if cX&32 == 0 {
		goto aj
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, _consts[265]))
	if uint32(cY) <= uint32(int32(uint32(bi+-1)>>2)) {
		goto ak
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[266]))
	bj = *(*int32)(unsafe.Add(a, uint32(cZ+bi)))
	if bj != 0 {
		k = bj
		goto q
	}
ak:
	m.StepsLeft = b - 1
	bk = Fn4822(m, J, 0, 128)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bk != 0 {
		k = bk
		goto q
	}
	goto e
h:
	s = s + 8
	goto Y
Z:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cO&32 == 0 {
		goto al
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	cP = *(*int32)(unsafe.Add(a, _consts[265]))
	if uint32(cP) <= uint32(int32(uint32(a7+-1)>>2)) {
		goto am
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[266]))
	a8 = *(*int32)(unsafe.Add(a, uint32(cQ+a7)))
	if a8 != 0 {
		j = a8
		goto r
	}
am:
	m.StepsLeft = b - 1
	a9 = Fn4822(m, F, 0, 128)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if a9 != 0 {
		j = a9
		goto r
	}
	goto h
r:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	if G == j {
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cU&1 == 0 {
		goto an
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)+268))
	if bb != 0 {
		goto ao
	}
	bh = 0
ap:
	if bh != 0 {
		goto c
	}
	goto h
al:
	m.StepsLeft = b - 1
	ba = Fn4831(m, F, 388)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if ba == 0 {
		goto h
	}
	j = ba
	goto r
i:
	bh = I
	goto ap
an:
	bf = G
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bg = base.B2i32(H == j)
	if H == j {
		I = bg
		goto i
	}
	if H != 0 {
		bf = H
		goto aq
	}
	I = bg
	goto i
ao:
	bc = bb + 1
	al = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = bc + -1
	bd = 0
	be = base.B2i32(am != bd)
	if am == bd {
		I = be
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)+284))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+al)))
	if cW != j {
		bc = am
		al = al + 4
		goto ar
	}
	I = be
	goto i
q:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	if K == k {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if c3&1 == 0 {
		goto as
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)+268))
	if bm != 0 {
		goto at
	}
	bs = 0
au:
	if bs != 0 {
		goto c
	}
	goto e
aj:
	m.StepsLeft = b - 1
	bl = Fn4831(m, J, 388)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if bl == 0 {
		goto e
	}
	k = bl
	goto q
j:
	bs = N
	goto au
as:
	bq = K
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	br = base.B2i32(L == k)
	if L == k {
		N = br
		goto j
	}
	if L != 0 {
		bq = L
		goto av
	}
	N = br
	goto j
at:
	bn = bm + 1
	an = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = bn + -1
	bo = 0
	bp = base.B2i32(ao != bo)
	if ao == bo {
		N = bp
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+284))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+an)))
	if c5 != k {
		bn = ao
		an = an + 4
		goto aw
	}
	N = bp
	goto j
y:
	l = 0
	goto ae
ad:
	if aq != 0 {
		as = aq
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ar == 0 {
		goto ax
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dc != 1 {
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if dd != 0 {
		as = 0
		goto z
	}
ax:
	de = *(*int32)(unsafe.Add(a, uint32(t)+32))
	t = de
	goto ac
k:
	bA = Q
	goto ah
af:
	by = O
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = base.B2i32(P == l)
	if P == l {
		Q = bz
		goto k
	}
	if P != 0 {
		by = P
		goto ay
	}
	Q = bz
	goto k
ag:
	bv = bu + 1
	at = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = bv + -1
	bw = 0
	bx = base.B2i32(au != bw)
	if au == bw {
		Q = bx
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(O)+284))
	di = *(*int32)(unsafe.Add(a, uint32(dh+at)))
	if di != l {
		bv = au
		at = at + 4
		goto az
	}
	Q = bx
	goto k
s:
	m.StepsLeft = b - 1
	Fn3576(m, dK, u, bK, g)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto x
f:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return eS + 28
L:
	eB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eB != 0 {
		goto aA
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eC = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = eC + 1
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	goto f
Q:
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	m.StepsLeft = b - 1
	eu = Fn3592(m, aC, et)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		goto s
	}
	goto b
d:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aH&4096 == 0 {
		goto aB
	}
	cd = 0
	m.StepsLeft = b - 1
	ea = Fn3538(m, i, cd, cd)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		goto b
	}
aB:
	if aH&32768 == 0 {
		goto t
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ec != 8 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, _consts[2]))
	w = ed
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if ee != 8 {
		goto aD
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = ef
C:
	p = aK
aE:
	if p == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	if ab == p {
		goto b
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ek&1 == 0 {
		goto aF
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+268))
	if ce != 0 {
		goto aG
	}
	ck = 0
aH:
	if ck != 0 {
		goto b
	}
t:
	if aB == 0 {
		goto aI
	}
	en = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if en != 0 {
		goto s
	}
aI:
	aN = 0
	eo = *(*int32)(unsafe.Add(a, _consts[2]))
	cl = *(*int32)(unsafe.Add(a, uint32(eo)+32))
	if cl == aN {
		aO = aN
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if cm == 0 {
		aO = aN
		goto D
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aO = int32(uint32(ep) >> 31)
D:
	m.StepsLeft = b - 1
	eq = Fn3578(m, aH, i, aO, 0)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 0 {
		goto b
	}
	goto s
P:
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if d1&32 == 0 {
		goto aJ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	d2 = *(*int32)(unsafe.Add(a, _consts[265]))
	if uint32(d2) <= uint32(int32(uint32(b2+-1)>>2)) {
		goto aK
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[266]))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3+b2)))
	if b3 != 0 {
		o = b3
		goto u
	}
aK:
	m.StepsLeft = b - 1
	b4 = Fn4822(m, X, 0, 128)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if b4 != 0 {
		o = b4
		goto u
	}
	goto d
g:
	v = v + 8
	goto R
S:
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if dS&32 == 0 {
		goto aL
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	dT = *(*int32)(unsafe.Add(a, _consts[265]))
	if uint32(dT) <= uint32(int32(uint32(bR+-1)>>2)) {
		goto aM
	}
	dU = *(*int32)(unsafe.Add(a, _consts[266]))
	bS = *(*int32)(unsafe.Add(a, uint32(dU+bR)))
	if bS != 0 {
		n = bS
		goto v
	}
aM:
	m.StepsLeft = b - 1
	bT = Fn4822(m, T, 0, 128)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if bT != 0 {
		n = bT
		goto v
	}
	goto g
v:
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	if U == n {
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dY&1 == 0 {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)+268))
	if bV != 0 {
		goto aO
	}
	b1 = 0
aP:
	if b1 != 0 {
		goto b
	}
	goto g
aL:
	m.StepsLeft = b - 1
	bU = Fn4831(m, T, 388)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bU == 0 {
		goto g
	}
	n = bU
	goto v
l:
	b1 = W
	goto aP
aN:
	bZ = U
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	b0 = base.B2i32(V == n)
	if V == n {
		W = b0
		goto l
	}
	if V != 0 {
		bZ = V
		goto aQ
	}
	W = b0
	goto l
aO:
	bW = bV + 1
	aD = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = bW + -1
	bX = 0
	bY = base.B2i32(aE != bX)
	if aE == bX {
		W = bY
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+284))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+aD)))
	if d0 != n {
		bW = aE
		aD = aD + 4
		goto aR
	}
	W = bY
	goto l
u:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	if Y == o {
		goto b
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if d7&1 == 0 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)+268))
	if b6 != 0 {
		goto aT
	}
	cc = 0
aU:
	if cc != 0 {
		goto b
	}
	goto d
aJ:
	m.StepsLeft = b - 1
	b5 = Fn4831(m, X, 388)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if b5 == 0 {
		goto d
	}
	o = b5
	goto u
m:
	cc = aa
	goto aU
aS:
	ca = Y
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	cb = base.B2i32(Z == o)
	if Z == o {
		aa = cb
		goto m
	}
	if Z != 0 {
		ca = Z
		goto aV
	}
	aa = cb
	goto m
aT:
	b7 = b6 + 1
	aF = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = b7 + -1
	b8 = 0
	b9 = base.B2i32(aG != b8)
	if aG == b8 {
		aa = b9
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+284))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+aF)))
	if d9 != o {
		b7 = aG
		aF = aF + 4
		goto aW
	}
	aa = b9
	goto m
B:
	p = 0
	goto aE
aD:
	if aI != 0 {
		aK = aI
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aJ == 0 {
		goto aX
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eg != 1 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if eh != 0 {
		aK = 0
		goto C
	}
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(w)+32))
	w = ei
	goto aC
n:
	ck = ad
	goto aH
aF:
	ci = ab
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = base.B2i32(ac == p)
	if ac == p {
		ad = cj
		goto n
	}
	if ac != 0 {
		ci = ac
		goto aY
	}
	ad = cj
	goto n
aG:
	cf = ce + 1
	aL = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = cf + -1
	cg = 0
	ch = base.B2i32(aM != cg)
	if aM == cg {
		ad = ch
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(ab)+284))
	em = *(*int32)(unsafe.Add(a, uint32(el+aL)))
	if em != p {
		cf = aM
		aL = aL + 4
		goto aZ
	}
	ad = ch
	goto n
aA:
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eE) < 2 {
		goto E
	}
	m.StepsLeft = b - 1
	eF = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if eH&64 != 0 {
		goto E
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eI + -1
E:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eJ = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	q = eK
	aP = eJ * 24
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto f
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if eL == 0 {
		goto a1
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q+20)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	if eN == 0 {
		goto a2
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	eO = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eO + 1
a2:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	eQ = Fn5228(m, eP, eM, q)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
a1:
	q = q + 24
	aP = aP + -24
	goto a0
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ck, e, aG, cl, aH, aI, p, c, o, H, v, j, T, I, cm, w int32
	var aJ, U, cn, aK, co, cp, V, aL, cq, aM, cr, l, cs, J, aN, aO int32
	var aP, ct, K, W, aQ, cu, X, Y, cv, Z, aa, ab, aR, aS, aT, aU int32
	var aV, ac, L, ad, aW, cw, cx, k, cy, N, cz, O, cA, aX, P, cB int32
	var ae, q, aY, aZ, a0, a1, af, a2, a3, a4, ag, a5, a6, cC, x, Q int32
	var ah, ai, aj, a7, a8, a9, ba, bb, ak, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, y, cL, cM, bc, cN, cO, bd, be, bf, bg, bh, bi, cP, bj, cQ int32
	var bk, bl, cR, bm, bn, cS, cT, bo, bp, bq, br, n, bs, bt, cU, cV int32
	var cW, cX, r, bu, al, am, cY, s, t, u, f, d, h, an, ao, R int32
	var S, cZ, ap, c0, c1, bv, c2, c3, z, bw, c4, c5, c6, bx, by, c7 int32
	var bz, c8, c9, bA, bB, A, B, da, db, bC, bD, dc, dd, de, bE, bF int32
	var df, bG, bH, bI, aq, ar, bJ, dg, bK, bL, bM, dh, bN, di, dj, bO int32
	var dk, dl, bP, dm, dn, do, bQ, dp, dq, bR, dr, as, ds, at, dt, du int32
	var dv, au, dw, av, bS, dx, bT, dy, C, bU, bV, dz, dA, bW, dB, dC int32
	var dD, D, dE, dF, dG, dH, dI, dJ, dK, bX, bY, dL, bZ, dM, dN, dO int32
	var aw, dP, E, F, dQ, dR, b0, b1, dS, dT, dU, b2, b3, dV, b4, b5 int32
	var b6, dW, b7, dX, dY, b8, b9, ca, dZ, cb, d0, d1, i, g, cc, cd int32
	var G, d2, d3, d4, d5, d6, d7, ce, cf, ax, ay, az, aA, aB, aC, aD int32
	var aE, d8, aF, cg, d9, ea, ch, eb, ec, ci, cj, ed, ee int32
	_, _, _, _, _, _, _, _ = c4, da, dk, dm, dz, dM, dQ, ed
	ck = m.G0
	e = ck - 32
	m.G0 = e
	aG = *(*int32)(unsafe.Add(a, _consts[267]))
	cl = *(*int32)(unsafe.Add(a, uint32(aG)+60))
	aH = cl + -1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aI == 3 {
		goto F
	}
	p = 0
	c = l2
	o = p
	H = p
	v = p
	j = p
	T = p
	I = p
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(cm) <= uint32(H) {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1+12+H<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	aJ = H + 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if U != 258 {
		goto I
	}
	if T&1 != 0 {
		goto J
	}
	if c == 0 {
		goto K
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cn&64 == 0 {
		aK = o
		goto L
	}
K:
	aK = 1
L:
	co = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = b - 1
	Fn4960(m, e, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = b - 1
	aL = Fn4918(m, V, 165, e, V)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = j
	aM = 1
	ax = V
	ay = aK
	az = aM
	aA = j
	aB = 0
	aC = aM
	aD = aL
	aE = j<<4 + 32
o:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	c = ax
	o = ay
	H = aJ
	v = az
	j = aA
	T = aB
	I = aC
	goto G
p:
	m.G0 = e + 32
	m.StepsLeft = b
	return base.B2i32(aI == 3)
F:
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	aF = d8 + aH*28
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+24)))
	if cg == 61 {
		goto M
	}
	if cg != 68 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454529, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(ao+-768) < 3 {
		R = an
		goto k
	}
	if ao == 516 {
		R = an
		goto k
	}
	if ao == 551 {
		R = an
		goto k
	}
	R = 0
k:
	if R != 0 {
		goto N
	}
	S = 0
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if cZ != 256 {
		z = S
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if c0 != 64 {
		z = S
		goto i
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if c1 != 6 {
		z = S
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if c2 != 7 {
		z = S
		goto i
	}
	m.StepsLeft = b - 1
	c3 = Fn7207(m, bv+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	z = base.B2i32(c3 == 0)
i:
	if z == 0 {
		goto O
	}
N:
	bw = 0
	m.StepsLeft = b - 1
	c4 = Fn4975(m, e, f, bw, bw)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c6&3 == 0 {
		goto P
	}
	if c == 0 {
		goto l
	}
	bx = h + -1
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bx) < uint32(by) {
		bz = bx
		goto Q
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if c7&64 == 0 {
		goto m
	}
	bz = by
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+bz<<4)+8))
	if c9&33554432 != 0 {
		goto R
	}
	bA = 65
S:
	i = bA
	g = d
b:
	cc = base.B2i32(U == 549)
	cd = 0
	m.StepsLeft = b - 1
	G = Fn4918(m, cd, i, e, cd)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if g == 0 {
		goto T
	}
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+26)) = uint8(d3)
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if d4&64 != 0 {
		goto U
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d5 + 1
U:
	m.StepsLeft = b - 1
	d6 = Fn4957(m, e+28)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d6
	ce = *(*int32)(unsafe.Add(a, _consts[267]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	*(*int32)(unsafe.Add(a, uint32(ce)+52)) = cf + 8
	ax = c
	ay = s
	az = v
	aA = t
	aB = cc
	aC = u
	aD = G
	aE = cf
	goto o
j:
	bu = 1
	al = j + bu
	if (base.B2i32(r != al)|I)&bu != 0 {
		goto V
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = am
	s = o
	t = al
	u = am
	f = J
	d = am
	h = al
	goto d
r:
	r = K
	goto j
W:
	if v&1 != 0 {
		goto X
	}
	if T&1 != 0 {
		goto Y
	}
	s = o
	t = j + 1
	u = I
	f = w
	d = 0
	h = aJ
	goto d
H:
	if I&1 == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	cE = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 199
	*(*uint8)(unsafe.Add(a, uint32(cE)+24)) = uint8(cG)
Z:
	m.StepsLeft = b - 1
	Fn5038(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 28
	cJ = *(*int32)(unsafe.Add(a, _consts[267]))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	y = cK + aH*cI
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if cL != 61 {
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bc = j + cM + 3
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cN == 1 {
		bf = bc
		goto ab
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(bd) < uint32(j) {
		goto ac
	}
	be = j
ad:
	bf = cO + bc - be
ab:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bf << 4
aa:
	if l2 == 0 {
		goto s
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if bg == 68 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, _consts[268]))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cP != 1 {
		goto t
	}
	if bh&8 != 0 {
		goto t
	}
	bj = 60
	if bg != 61 {
		n = bj
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[269]))
	if cQ != 0 {
		n = bj
		goto c
	}
	if bi&536872960 != 0 {
		goto ae
	}
	bk = -127
af:
	n = bk
c:
	bs = 0
	m.StepsLeft = b - 1
	bt = Fn4918(m, l0, n&255, bs, bs)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if o&1 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = l3
	m.StepsLeft = b - 1
	Fn5039(m)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto p
J:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8413712, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if U != 549 {
		goto W
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = b - 1
	l = Fn4884(m, cr+8)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	J = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aN = 0
	if (base.B2i32(c == aN)|v)&1 == aN {
		goto ah
	}
	aO = 1
	s = aO
	t = j
	u = aO
	f = J
	d = l
	h = -1
	goto d
a:
	m.StepsLeft = b
	return 0
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ct != 2 {
		goto ai
	}
	K = 1
	W = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = -1
	if uint32(aP) <= uint32(K+aQ) {
		r = aQ
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = *(*int32)(unsafe.Add(a, uint32(cu+W)))
	if X == l {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y != cv {
		goto ak
	}
	Z = 0
	if Y == Z {
		ac = Z
		goto u
	}
	aa = X + 16
	ab = l + 16
	aR = Y
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aS != aT {
		goto am
	}
	aU = 1
	aV = aR + -1
	if aV != 0 {
		aa = aa + aU
		ab = ab + aU
		aR = aV
		goto al
	}
	ac = Z
u:
	if ac == 0 {
		goto r
	}
ak:
	K = K + 1
	W = W + 16
	goto aj
ai:
	L = 1
	ad = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = -1
	if uint32(aP) <= uint32(L+aW) {
		r = aW
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(cx+ad)))
	if k&3 == 0 {
		q = k
		goto e
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cy != 0 {
		goto ao
	}
	Q = k - k
ap:
	if cw != Q {
		goto v
	}
	ah = 0
	if Q == ah {
		ak = ah
		goto w
	}
	ai = l + 16
	aj = k
	a7 = Q
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a8 != a9 {
		goto ar
	}
	ba = 1
	bb = a7 + -1
	if bb != 0 {
		ai = ai + ba
		aj = aj + ba
		a7 = bb
		goto aq
	}
	ak = ah
w:
	if ak != 0 {
		goto v
	}
	r = L
	goto j
am:
	ac = aS - aT
	goto u
v:
	L = L + 1
	ad = ad + 16
	goto an
f:
	Q = x - k
	goto ap
e:
	aY = q + -5
	aZ = q + -4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 4
	a1 = aY + a0
	af = aZ + a0
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	a3 = -2139062144
	if (16843008-a2|a2)&a3 == a3 {
		aY = a1
		aZ = af
		goto as
	}
	a4 = a1
	ag = af
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 1
	a6 = a4 + a5
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cC != 0 {
		a4 = a6
		ag = ag + a5
		goto at
	}
	x = a6
	goto f
ao:
	N = k + 1
	if N&3 == 0 {
		q = N
		goto e
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cz == 0 {
		x = N
		goto f
	}
	O = k + 2
	if O&3 == 0 {
		q = O
		goto e
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cA == 0 {
		x = O
		goto f
	}
	aX = 3
	P = k + aX
	if P&aX == 0 {
		q = P
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cB == 0 {
		x = P
		goto f
	}
	ae = k + 4
	if ae&3 != 0 {
		x = ae
		goto f
	}
	q = ae
	goto e
ar:
	ak = a8 - a9
	goto w
ac:
	be = bd
	goto ad
s:
	bn = 60
	cS = *(*int32)(unsafe.Add(a, _consts[258]))
	if cS != 1426 {
		n = bn
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, _consts[269]))
	if cT != 0 {
		n = bn
		goto c
	}
	bo = -125
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if bp == 69 {
		goto au
	}
	bq = 60
av:
	if bp == 59 {
		goto aw
	}
	br = bq
ax:
	n = br
	goto c
t:
	bl = 60
	if bh&512 != 0 {
		n = bl
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, _consts[258]))
	if cR != 1426 {
		n = bl
		goto c
	}
	if bi&536872960 != 0 {
		goto ay
	}
	bm = -126
az:
	n = bm
	goto c
ae:
	bk = -125
	goto af
ay:
	bm = -125
	goto az
au:
	bq = bo
	goto av
aw:
	br = bo
	goto ax
Y:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8404057, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8473621, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if r != -1 {
		s = o
		t = j
		u = 1
		f = J
		d = l
		h = r
		goto d
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	s = int32(uint32(cY&64)>>6) | o
	t = j
	u = 1
	f = J
	d = l
	h = -1
	goto d
m:
	i = 65
	g = d
	goto b
g:
	i = 117
	g = d
	goto b
x:
	i = 106
	g = d
	goto b
n:
	i = 66
	g = d
	goto b
l:
	i = 116
	g = d
	goto b
O:
	bH = 1
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(bI+-512) < 4 {
		aq = bH
		goto y
	}
	if bI == 256 {
		aq = bH
		goto y
	}
	aq = 0
y:
	if aq == 0 {
		goto z
	}
	ar = f
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	switch bJ + -512 {
	case 0, 1, 3:
		goto A
	case 2:
		goto B
	default:
	}
	switch bJ + -768 {
	case 0, 2:
		goto A
	case 1:
		goto B
	default:
	}
	bK = 0
aB:
	if bK != 0 {
		goto z
	}
	if c == 0 {
		goto C
	}
	if h == -1 {
		goto C
	}
	bL = h + -1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bL) < uint32(bM) {
		bN = bL
		goto aC
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dh&64 == 0 {
		goto D
	}
	bN = bM
aC:
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+bN<<4)+11)))
	if dj&6 == 0 {
		goto D
	}
	bO = 1
	m.StepsLeft = b - 1
	dk = Fn4975(m, e, f, bO, bO)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	i = 67
	g = d
	goto b
P:
	bB = 50
	if c == 0 {
		i = bB
		g = d
		goto b
	}
	if h == -1 {
		i = bB
		g = d
		goto b
	}
	A = h + -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = base.B2i32(uint32(A) < uint32(B))
	if uint32(A) < uint32(B) {
		bC = A
		goto aD
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if db&64 == 0 {
		goto g
	}
	bC = B
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bC<<4)+11)))
	if dc&2 != 0 {
		goto x
	}
	if uint32(A) < uint32(B) {
		bE = A
		bF = bD
		goto aE
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dd&64 == 0 {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = B
	bF = de
aE:
	df = *(*int32)(unsafe.Add(a, uint32(bF+bE<<4)+8))
	if df&67108864 != 0 {
		goto aF
	}
	bG = 117
aG:
	i = bG
	g = d
	goto b
R:
	bA = 116
	goto S
aF:
	bG = 65
	goto aG
z:
	m.StepsLeft = b - 1
	Fn4960(m, e, f)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aw = base.B2i32(c != 0) & base.B2i32(h != -1)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch dP + -4 {
	case 0:
		goto aH
	default:
	case 4:
		goto aI
	}
	if aw == 0 {
		goto l
	}
	b9 = h + -1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b9) < uint32(ca) {
		cb = b9
		goto aJ
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dZ&64 == 0 {
		goto m
	}
	cb = ca
aJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+cb<<4)+11)))
	if d1&2 == 0 {
		goto m
	}
	goto l
B:
	bK = 1
	goto aB
A:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ar = dg
	goto aA
C:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if dp != 256 {
		goto E
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dq&65534 == 64 {
		goto aK
	}
	bR = 4
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(l1+bR)))
	*(*int32)(unsafe.Add(a, _consts[270])) = dr
	as = 0
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ds != 256 {
		C = as
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if dt != 64 {
		C = as
		goto h
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if du != 6 {
		C = as
		goto h
	}
	dv = 0
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dw = *(*int32)(unsafe.Add(a, _consts[198]))
	av = *(*int32)(unsafe.Add(a, uint32(dw)+84))
	if au != av {
		goto aM
	}
	bU = 1
aN:
	if bU == 0 {
		goto aO
	}
	bV = 0
	m.StepsLeft = b - 1
	dz = Fn4918(m, e, 184, bV, bV)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[267]))
	dB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dB | 131072
	goto n
D:
	bP = 0
	m.StepsLeft = b - 1
	dm = Fn4975(m, e, f, bP, bP)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if do == 2 {
		goto aP
	}
	bQ = 117
aQ:
	i = bQ
	g = d
	goto b
aP:
	bQ = 65
	goto aQ
E:
	m.StepsLeft = b - 1
	D = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = 100
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(dF)
	if d == 0 {
		goto aR
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+26)) = uint8(dG)
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dH&64 != 0 {
		goto aS
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dI + 1
aS:
	m.StepsLeft = b - 1
	dJ = Fn4957(m, e+28)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dJ
	bX = *(*int32)(unsafe.Add(a, _consts[267]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	*(*int32)(unsafe.Add(a, uint32(bX)+52)) = bY + 8
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bY
	dL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bZ = dL
aT:
	m.StepsLeft = b - 1
	dM = Fn4975(m, e, f, 4, 1)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	i = 185
	g = bZ
	goto b
aK:
	bR = 20
	goto aL
aO:
	m.StepsLeft = b - 1
	dC = Fn4962(m, e, f, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		goto n
	}
	goto E
h:
	bU = C
	goto aN
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bS != dx {
		C = dv
		goto h
	}
	bT = 16
	m.StepsLeft = b - 1
	dy = Fn7207(m, au+bT, av+bT, bS)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(dy == 0)
	goto h
aR:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	bZ = 0
	goto aT
aI:
	if aw == 0 {
		goto n
	}
	b5 = h + -1
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b5) < uint32(b6) {
		b7 = b5
		goto aU
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dW&64 == 0 {
		goto g
	}
	b7 = b6
aU:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+b7<<4)+8))
	if dY&100663296 != 0 {
		goto aV
	}
	b8 = 117
aW:
	i = b8
	g = d
	goto b
aH:
	if aw == 0 {
		i = 50
		g = d
		goto b
	}
	E = h + -1
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dQ = base.B2i32(uint32(E) < uint32(F))
	if uint32(E) < uint32(F) {
		b0 = E
		goto aX
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dR&64 == 0 {
		goto g
	}
	b0 = F
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b1+b0<<4)+11)))
	if dS&2 != 0 {
		goto x
	}
	if uint32(E) < uint32(F) {
		b2 = E
		b3 = b1
		goto aY
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dT&64 == 0 {
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = F
	b3 = dU
aY:
	dV = *(*int32)(unsafe.Add(a, uint32(b3+b2<<4)+8))
	if dV&67108864 != 0 {
		goto aZ
	}
	b4 = 117
a0:
	i = b4
	g = d
	goto b
aZ:
	b4 = 65
	goto a0
aV:
	b8 = 67
	goto aW
T:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	ax = c
	ay = s
	az = v
	aA = t
	aB = cc
	aC = u
	aD = G
	aE = h<<4 + 32
	goto o
q:
	cj = 0
	m.StepsLeft = b - 1
	ed = Fn4976(m, l0, 202, cj, cj)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto p
M:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	ch = ea + 3
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eb == 1 {
		ci = ch
		goto a1
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	ci = ec + ch
a1:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ci << 4
	goto q
}
func Fn5483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var q, r, F, ao, ap, G, H, I, x, J, K, L, N, aq, b, O int32
	var P, f, ar, as, s, at, au, Q, av, aw, y, R, ax, S, ay, T int32
	var U, az, k, l, V, g, aA, aB, t, aC, aD, W, aE, aF, z, X int32
	var aG, Y, aH, Z, aa, aI, c, n, ab, h, aJ, aK, u, aL, aM, ac int32
	var aN, aO, A, ad, aP, ae, aQ, af, d, aR, aS, e, aT, ag, aU, aV int32
	var aW, aX, aY, aZ, a0, B, a1, a2, a3, a4, ah, C, ai, a5, a6, a7 int32
	var aj, a8, v, a9, ak, al, o, D, ba, E, bb, am, an, bc, i, p int32
	var bd, be, w int32
	_ = aq
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = q & 1
	if 255 < uint32(l0) {
		goto j
	}
	F = q & 2
	if q&4 != 0 {
		goto m
	}
	if F == 0 {
		w = r
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>3))+1)))
	m.StepsLeft = j
	return int32(uint32(ao)>>(uint(l0&7)%32)) & 1
h:
	m.StepsLeft = j
	return w
j:
	G = base.B2i32(uint32(l0+-8298) < 4294967292)
	H = 6
	I = 10
	x = 1
	J = base.I32_div_s(l0, int32(128))
	if q&2 != 0 {
		goto n
	}
	K = x
o:
	L = l0 + -9
	N = l0 + -8232
	aq = base.B2i32(l0 == 6158)
	b = l1 + K
i:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch O {
	case 0:
		w = r
		goto h
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	d = base.B2i32(O == 3)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(x)%32))+uint32(_consts[271]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+(l0-J<<7)<<1+aR<<8))))
	e = aS * 12
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aT {
	case 0:
		goto a
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7, 8:
		goto x
	case 9:
		goto y
	default:
		w = 0
		goto h
	case 11:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	case 16:
		goto E
	case 17:
		goto F
	}
m:
	if F == 0 {
		goto j
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>3))+1)))
	if int32(uint32(ap)>>(uint(l0&7)%32))&1 == 0 {
		goto j
	}
	m.StepsLeft = j
	return r ^ 1
n:
	K = 33
	goto o
c:
	b = b + 3
	goto i
b:
	w = r ^ x
	goto h
a:
	if d == 0 {
		goto c
	}
	goto b
k:
	if 7 < uint32(N) {
		goto G
	}
	if int32(1)<<(uint(N)%32)&131 != 0 {
		goto a
	}
G:
	if l0 == 133 {
		goto a
	}
	if l0 == 160 {
		goto a
	}
	if l0 == 5760 {
		goto a
	}
	if l0 == 6158 {
		goto a
	}
	if l0 == 12288 {
		goto a
	}
	if base.B2i32(l0 != 8287) == 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	be = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[273])))
	if d^base.B2i32(be != 6) == 0 {
		goto c
	}
	goto b
H:
	if int32(1)<<(uint(L)%32)&8388639 != 0 {
		goto a
	}
	goto k
d:
	if uint32(l0) < uint32(n) {
		b = i
		goto i
	}
	if uint32(p) < uint32(l0) {
		b = i
		goto i
	}
	goto b
I:
	an = 6
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	i = c + an
	p = u<<24 | h<<30&1073741824 | af<<18 | ae<<12 | ad<<(uint(an)%32) | bc&63
	goto d
q:
	V = b + 2
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(g) < 192 {
		c = V
		n = g
		goto e
	}
	if g&32 != 0 {
		goto J
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	c = b + 3
	n = g<<6&1984 | aA&63
e:
	ab = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h) < 192 {
		i = ab
		p = h
		goto d
	}
	if h&32 != 0 {
		goto K
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = c + 2
	p = h<<6&1984 | aJ&63
	goto d
p:
	P = b + 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 192 <= uint32(f) {
		goto L
	}
	k = P
	l = f
f:
	if l0 != l {
		b = k
		goto i
	}
	goto b
L:
	if f&32 == 0 {
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		k = b + 3
		l = f<<6&1984 | ar&63
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	s = as & 63
	if f&16 == 0 {
		at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		k = b + 4
		l = s<<6 | f<<12&61440 | at&63
		goto f
	}
	if f&8 == 0 {
		au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		Q = 63
		av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		k = b + 5
		l = s<<12 | f<<18&1835008 | au&Q<<6 | av&Q
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	y = 63
	R = aw & y
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	S = ax & y
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = ay & y
	if f&4 == 0 {
		U = 6
		k = b + U
		l = s<<18 | f<<24&50331648 | T<<12 | S<<(uint(U)%32) | R
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	k = b + 7
	l = s<<24 | f<<30&1073741824 | T<<18 | S<<12 | R<<6 | az&63
	goto f
J:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	t = aB & 63
	if g&16 == 0 {
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		c = b + 4
		n = t<<6 | g<<12&61440 | aC&63
		goto e
	}
	if g&8 == 0 {
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		W = 63
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		c = b + 5
		n = t<<12 | g<<18&1835008 | aD&W<<6 | aE&W
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	z = 63
	X = aF & z
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Y = aG & z
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	Z = aH & z
	if g&4 == 0 {
		aa = 6
		c = b + aa
		n = t<<18 | g<<24&50331648 | Z<<12 | Y<<(uint(aa)%32) | X
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	c = b + 7
	n = t<<24 | g<<30&1073741824 | Z<<18 | Y<<12 | X<<6 | aI&63
	goto e
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	u = aK & 63
	if h&16 == 0 {
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		i = c + 3
		p = u<<6 | h<<12&61440 | aL&63
		goto d
	}
	if h&8 == 0 {
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		ac = 63
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		i = c + 4
		p = u<<12 | h<<18&1835008 | aM&ac<<6 | aN&ac
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	A = 63
	ad = aO & A
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ae = aP & A
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	af = aQ & A
	if h&4 != 0 {
		goto I
	}
	i = c + 5
	p = u<<18 | h<<24&50331648 | af<<12 | ae<<6 | ad
	goto d
M:
	if d^base.B2i32(ag != 8) != 0 {
		goto b
	}
	goto c
F:
	if base.B2i32(uint32(l0+-65313) < uint32(H))|(base.B2i32(uint32(l0+-65296) < uint32(I))|(base.B2i32(uint32(l0+-48) < uint32(I))|base.B2i32(uint32(l0&-33+-65) < uint32(H)))) != 0 {
		goto a
	}
	if base.B2i32(uint32(l0+-65351) < 4294967290)^d == 0 {
		goto c
	}
	goto b
E:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	am = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[273])))
	if base.B2i32(am != 4)&(base.B2i32(127 < uint32(l0))|base.B2i32(am != 5))^d == 0 {
		goto c
	}
	goto b
D:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	if uint32((D+-29)&255) <= 253 {
		goto N
	}
	E = 0
l:
	if E != d {
		goto c
	}
	goto b
C:
	v = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	ak = a9 & 255
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[273])))
	if al == 6 {
		o = v
		goto g
	}
	if al != 0 {
		goto O
	}
	if ak != 1 {
		o = v
		goto g
	}
	if l0 == 1564 {
		o = v
		goto g
	}
	if l0 == 6158 {
		o = v
		goto g
	}
	o = G
g:
	if o != d {
		goto c
	}
	goto b
B:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[274]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(10190208+a7&4095<<2+int32(uint32(aj)>>3)&28)))
	if (d^int32(uint32(a8)>>(uint(aj)%32)))&1 != 0 {
		goto c
	}
	goto b
A:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[275]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if d^base.B2i32(int32(uint32(a5)>>11) != a6) == 0 {
		goto c
	}
	goto b
z:
	if 159 < uint32(l0) {
		goto P
	}
	if l0 == 36 {
		goto a
	}
	if l0 == 64 {
		goto a
	}
	if base.B2i32(l0 != 96)^d == 0 {
		goto c
	}
	goto b
y:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	ai = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[273])))
	if ai == 1 {
		goto a
	}
	if C == 12 {
		goto a
	}
	if ai == 3 {
		goto a
	}
	if d^base.B2i32(C != 16) == 0 {
		goto c
	}
	goto b
x:
	if uint32(l0+-8192) < 11 {
		goto a
	}
	if base.B2i32(23 < uint32(L)) == 0 {
		goto H
	}
	goto k
w:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	ah = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[273])))
	if ah == 1 {
		goto a
	}
	if d^base.B2i32(ah != 3) == 0 {
		goto c
	}
	goto b
v:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[276]))))
	if B == a1 {
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[275]))))
	a3 = *(*int32)(unsafe.Add(a, uint32(10189440+a2&1023<<2+int32(uint32(B)>>3)&28)))
	if (d^int32(uint32(a3)>>(uint(B)%32)))&1 != 0 {
		goto c
	}
	goto b
u:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[276]))))
	if d^base.B2i32(aZ != a0) == 0 {
		goto c
	}
	goto b
t:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	if d^base.B2i32(aX != aY) == 0 {
		goto c
	}
	goto b
s:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[273])))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if d^base.B2i32(aV != aW) == 0 {
		goto c
	}
	goto b
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
	switch ag + -5 {
	case 0, 4:
		goto a
	default:
		goto M
	}
P:
	if base.B2i32(l0&-2048 == 55296)^d == 0 {
		goto c
	}
	goto b
O:
	o = 1
	goto g
N:
	ba = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[273])))
	if ba != 0 {
		E = 1
		goto l
	}
	E = base.B2i32(D == 1) & (base.B2i32(l0 != 1564) & G)
	goto l
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bf, c, n, av, bg, bh, G, bi, z, bj, bk, bl, f, aw, ax int32
	var Y, ay, az, bm, A, Z, aa, H, aA, r, aB, aC, aD, bn, s, h int32
	var bo, bp, bq, br, bs, aE, bt, g, I, aF, bu, ab, ac, bv, bw, d int32
	var k, l, bx, ad, by, bz, bA, J, bB, bC, bD, bE, aG, t, K, L int32
	var aH, bF, aI, i, o, ae, p, bG, bH, bI, aJ, bJ, af, N, ag, bK int32
	var bL, bM, bN, ah, ai, O, P, bO, aK, aL, u, B, bP, aM, aN, bQ int32
	var bR, bS, bT, Q, bU, aO, aj, bV, bW, bX, e, bY, bZ, ak, b0, R int32
	var b1, S, b2, aP, T, b3, al, v, aQ, aR, aS, aT, am, aU, aV, aW int32
	var an, aX, aY, b4, C, w, D, b5, aZ, a0, b6, b7, b8, ao, E, ap int32
	var b9, a1, a2, ca, cb, cc, cd, ce, cf, cg, ch, a3, a4, ci, cj, ck int32
	var cl, cm, j, x, cn, co, cp, U, cq, cr, aq, a5, cs, a6, a7, ct int32
	var cu, cv, cw, F, a8, a9, ba, V, cx, cy, cz, q, y, cA, cB, ar int32
	var as, cC, cD, cE, cF, W, at, au, cG, bb, cH, cI, cJ, bc, cK, cL int32
	var cM, cN, bd, cO, cP, cQ, cR, cS, cT, be int32
	_, _, _, _, _, _, _, _, _ = bW, b7, cc, cg, cl, cE, cI, cM, cQ
	X = 0
	bf = m.G0
	c = bf - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l3 == X {
		f = X
		goto l
	}
	m.StepsLeft = b - 1
	av = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bh == 10 {
		goto v
	}
	z = l3
w:
	m.StepsLeft = b - 1
	Fn5096(m, z)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	f = z
l:
	if l5 != 0 {
		goto x
	}
	ay = X
	az = 0
y:
	A = ay
	Z = az
	aa = l4
z:
	H = 0
	if uint32(n) < uint32(H-l6) {
		goto A
	}
	aA = n + l6
B:
	if l6 < 0 {
		goto C
	}
	r = l6
D:
	if uint32(r) <= uint32(n) {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[277])) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
F:
	m.StepsLeft = b - 1
	bk = Fn3551(m, G, av)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == -1 {
		goto b
	}
	f = G + 8
	goto l
v:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if bi != 0 {
		goto F
	}
	z = G + 8
	goto w
G:
	if l4&base.B2i32(2 < uint32(Y)) != 0 {
		goto H
	}
	if l4 != 0 {
		A = aw
		Z = ax
		aa = Y
		goto z
	}
H:
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8405210, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
x:
	aw = l5 & 512
	ax = l5 & 256
	Y = l5 & 255
	if Y != 0 {
		goto G
	}
	ay = aw
	az = ax
	goto y
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		s = H
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC == 0 {
		s = H
		goto h
	}
	m.StepsLeft = b - 1
	aD = Fn5543(m, aC, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if aD != 0 {
		s = aD
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
A:
	aA = H
	goto B
C:
	r = aA
	goto D
h:
	h = aB + 1
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[277])) = bo
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[278])))
	if bp != 0 {
		goto m
	}
	if 32 < uint32(h) {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, _consts[279]))
	g = bq
I:
	I = 0
	if l4 == I {
		d = I
		goto f
	}
	if f == 0 {
		d = I
		goto f
	}
	if aa != 1 {
		d = I
		goto f
	}
	m.StepsLeft = b - 1
	aF = Fn5419(m, h, 4, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ab = aF
	ac = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		d = aF
		goto f
	}
	m.StepsLeft = b - 1
	bv = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv
	ab = ab + 4
	ac = ac + -1
	goto J
m:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, _consts[280]))
	m.StepsLeft = b - 1
	aE = Fn5525(m, br, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aE != 0 {
		g = aE
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[277])) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
f:
	k = l1 + 16
	l = g + 56
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bx&8 == 0 {
		J = 1073741824
		goto i
	}
	ad = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if by&2 == ad {
		J = ad
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == bz {
		goto K
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(k+r))))
	if bA < -64 {
		J = ad
		goto i
	}
K:
	J = 1073741824
i:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, _consts[281]))
	m.StepsLeft = b - 1
	bD = Fn5531(m, bB, k, n, r, J, g, bC)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aG = 0
	t = bD
	K = aG
	L = aG
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < 0 {
		goto M
	}
	if t != 0 {
		aI = t
		goto N
	}
	aH = 0
	m.StepsLeft = b - 1
	Fn6840(m, aH, 8, 8421172, aH)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aI = h
N:
	i = aI
	o = K
	ae = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ae + 1
	if f == 0 {
		j = o
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bH) <= uint32(bG) {
		goto P
	}
	if d == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
Q:
	aJ = 0
	m.StepsLeft = b - 1
	Fn6840(m, aJ, 2, 8507079, aJ)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
c:
	cA = *(*int32)(unsafe.Add(a, _consts[279]))
	if g == cA {
		goto R
	}
	m.StepsLeft = b - 1
	Fn5526(m, g)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
R:
	if d == 0 {
		goto j
	}
	if s != 0 {
		goto S
	}
	ar = d
	as = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cE = Fn5241(m, cD, c)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ar = ar + 4
	as = as + -1
	goto T
U:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5545(m, cy, k, l, s, h, i, cx, l5)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	q = o
	y = p
	goto c
o:
	if F == -36 {
		goto V
	}
	if F != -47 {
		goto W
	}
	V = 2
k:
	*(*int32)(unsafe.Add(a, _consts[277])) = V
	q = a8
	y = a9
	goto c
M:
	if t == -1 {
		q = K
		y = L
		goto c
	}
	F = t
	a8 = K
	a9 = L
	goto o
p:
	if l4 == 0 {
		q = j
		y = p
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, _consts[281]))
	m.StepsLeft = b - 1
	cv = Fn5531(m, ct, k, n, a7, 1073741824, g, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	t = cv
	K = j
	L = p
	goto L
X:
	if U == -1 {
		goto Y
	}
	F = U
	a8 = j
	a9 = p
	goto o
g:
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != cn {
		a7 = x
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, _consts[281]))
	m.StepsLeft = b - 1
	U = Fn5531(m, co, k, n, x, -1073741816, g, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if U < 0 {
		goto X
	}
	if l4 != 0 {
		i = U
		o = j
		ae = p
		goto O
	}
	q = j
	y = p
	goto c
P:
	if l4 == 0 {
		goto U
	}
	if aa != 1 {
		goto Z
	}
	if Z == 0 {
		goto aa
	}
	af = i
	N = l
	ag = d
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ag)))
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	bM = *(*int32)(unsafe.Add(a, uint32(N+4)))
	m.StepsLeft = b - 1
	Fn5544(m, bK, k, bL, bM, 0, A)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	af = af + -1
	N = N + 8
	ag = ag + 4
	goto ab
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	a4 = Fn5201(m, i+base.B2i32(a3 != 0))
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4
	m.StepsLeft = b - 1
	Fn5545(m, a4, k, l, s, h, i, a3, l5)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cl = Fn5241(m, ck, c+16)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	j = o
	goto g
q:
	e = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if e == 0 {
		ao = o
		goto ac
	}
	if o != 0 {
		ak = o
		goto ad
	}
	m.StepsLeft = b - 1
	bY = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ak = bY
ad:
	if e&3 == 0 {
		v = e
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b0 != 0 {
		goto ae
	}
	w = e - e
af:
	m.StepsLeft = b - 1
	D = Fn5415(m, w&-8+24)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = w
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	a0 = D + 16
	if w == aZ {
		goto ag
	}
	base.MemoryCopy(m, a0, e, w)
ag:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+w))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	b7 = Fn5239(m, ak, ae, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ao = ak
ac:
	if uint32(h) <= uint32(i) {
		j = ao
		goto g
	}
	E = d + i<<2
	ap = aB + 1 - i
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 0 {
		j = ao
		goto g
	}
	if Z == 0 {
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = 0
	a2 = -1
	m.StepsLeft = b - 1
	Fn5544(m, b9, a1, a2, a2, a1, A)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
r:
	E = E + 4
	ap = ap + -1
	goto ah
aa:
	ah = i
	ai = d
	O = l
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != -1 {
		goto ak
	}
	if A != 0 {
		aj = 1
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	aj = 6
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	bW = Fn5241(m, bV, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ah = ah + -1
	ai = ai + 4
	O = O + 8
	goto aj
ak:
	aK = k + P
	aL = *(*int32)(unsafe.Add(a, uint32(O+4)))
	u = aL - P
	if uint32(u) < 2 {
		goto al
	}
	m.StepsLeft = b - 1
	B = Fn5415(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = u
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	aN = B + 16
	if u == aM {
		goto am
	}
	base.MemoryCopy(m, aN, aK, u)
am:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+u))) = uint8(bQ)
	Q = B
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if bU&64 != 0 {
		goto an
	}
	aO = 262
ao:
	aj = aO
	goto s
al:
	if aL == P {
		bR = *(*int32)(unsafe.Add(a, _consts[1]))
		Q = bR
		goto t
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[282])))
	Q = bT
	goto t
an:
	aO = 6
	goto ao
e:
	w = C - e
	goto af
d:
	aQ = v + -5
	aR = v + -4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 4
	aT = aQ + aS
	am = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = am
		goto ap
	}
	aW = aT
	an = am
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b4 != 0 {
		aW = aY
		an = an + aX
		goto aq
	}
	C = aY
	goto e
ae:
	R = e + 1
	if R&3 == 0 {
		v = R
		goto d
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if b1 == 0 {
		C = R
		goto e
	}
	S = e + 2
	if S&3 == 0 {
		v = S
		goto d
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b2 == 0 {
		C = S
		goto e
	}
	aP = 3
	T = e + aP
	if T&aP == 0 {
		v = T
		goto d
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b3 == 0 {
		C = T
		goto e
	}
	al = e + 4
	if al&3 != 0 {
		C = al
		goto e
	}
	v = al
	goto d
ai:
	if A == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	cc = Fn5241(m, cb, c)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto r
ar:
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 6
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	cg = Fn5241(m, cf, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto r
Y:
	if uint32(n) <= uint32(x) {
		q = j
		y = p
		goto c
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if cr&8 == 0 {
		a6 = 1
		goto as
	}
	aq = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = aq + 1
	cs = int32(*(*int8)(unsafe.Add(a, uint32(l1+17+x+aq))))
	if cs < -64 {
		aq = a5
		goto at
	}
	a6 = a5
as:
	a7 = a6 + x
	goto p
au:
	if uint32(F+23) < 21 {
		goto av
	}
	ba = 1
aw:
	V = ba
	goto k
V:
	V = 5
	goto k
W:
	if F != -53 {
		goto au
	}
	V = 3
	goto k
av:
	ba = 4
	goto aw
j:
	cS = *(*int32)(unsafe.Add(a, _consts[277]))
	if cS != 0 {
		goto ax
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if cT&8 == 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if be&64|r != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be | 512
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	goto b
n:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cQ = Fn5232(m, cP, 8528768, 4, c)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto j
S:
	W = d
	at = s
	au = h
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	bb = *(*int32)(unsafe.Add(a, uint32(at)))
	if bb == 0 {
		goto az
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cI = Fn5226(m, cH, bb, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	cK = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cK + 1
az:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cM = Fn5241(m, cL, c)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bd = 4
	W = W + bd
	at = at + bd
	au = au + -1
	goto ay
ax:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
}
func Fn5953(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aX, cE, c, cF, aY, cG, aZ, J, cH, cI, a0, cJ, cK, cL, i, r int32
	var cM, a1, cN, h, cO, a2, a3, cP, cQ, ak, al, cR, a4, am, a5, K int32
	var L, cS, a6, cT, cU, a7, an, a8, ao, ap, cV, N, a9, cW, ba, cX int32
	var cY, bb, cZ, c0, c1, c2, w, O, c3, c4, c5, bc, c6, bd, c7, be int32
	var bf, P, c8, c9, l, x, aq, da, db, dc, bg, dd, bh, de, bi, bj int32
	var Q, df, dg, s, dh, di, dj, dk, dl, dm, dn, y, do, dp, bk, dq int32
	var f, z, dr, ds, dt, du, dv, bl, dw, bm, dx, bn, dy, bo, dz, j int32
	var dA, A, dB, dC, bp, dD, g, d, dE, dF, bq, dG, dH, ar, dI, br int32
	var dJ, bs, bt, dK, dL, as, at, dM, bu, au, bv, R, S, dN, bw, dO int32
	var dP, bx, av, by, aw, ax, dQ, B, bz, dR, bA, dS, bB, dT, dU, dV int32
	var dW, bC, dX, bD, dY, bE, dZ, bF, d0, d1, T, bG, d2, bH, d3, bI int32
	var n, C, d4, bJ, bK, ay, az, bL, bM, d5, d6, bN, U, bO, V, bP int32
	var d7, bQ, bR, bS, d8, d9, bT, ea, p, bU, eb, ec, aA, aB, ed, bV int32
	var aC, bW, W, X, ee, bX, ef, eg, bY, aD, bZ, aE, aF, eh, ei, ej int32
	var ek, el, em, en, b0, b1, eo, b2, b3, b4, ep, eq, er, es, b5, Y int32
	var et, eu, e, q, o, b6, ev, aG, D, t, ew, b7, aH, E, Z, aI int32
	var ex, aJ, aK, aL, b8, b9, ca, cb, cc, aM, aN, aa, aO, aP, ab, aQ int32
	var aR, aS, ac, cd, ad, ae, ey, ez, eA, eB, ce, eC, eD, eE, eF, eG int32
	var eH, af, eI, eJ, cf, eK, cg, eL, eM, ch, ci, cj, eN, F, eO, aT int32
	var ck, eP, eQ, cl, eR, eS, eT, cm, G, cn, eU, eV, eW, eX, k, eY int32
	var ag, eZ, ah, e0, co, ai, e1, aU, u, cp, cq, cr, cs, aV, ct, cu int32
	var cv, aW, cw, cx, e2, H, v, I, e3, cy, cz, e4, e5, aj, e6, e7 int32
	var cA, cB, cC, cD, e8 int32
	var e9 int64
	_, _, _, _, _, _, _, _, _, _ = cP, c1, dj, du, dK, dV, eb, el, eA, eF
	aX = 0
	cE = m.G0
	c = cE - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aX
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cF == 2 {
		goto P
	}
	aY = 2
	m.StepsLeft = b - 1
	Fn3420(m, aY, aY)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aZ = 0
	cA = 1
	cB = aX
	cC = aZ
	cD = aZ
Q:
	m.StepsLeft = b - 1
	Fn3421(m, cA, cD, 0, cB, cC)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
P:
	J = l0 + 64
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cH + -4 {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
	a0 = 2
	m.StepsLeft = b - 1
	cJ = Fn3455(m, J, c+76, c+72, a0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto h
	}
	cA = 9
	cB = 28
	cC = J
	cD = a0
	goto Q
a:
	m.StepsLeft = b
	return
h:
	i = l0 + 48
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch cM + -6 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
	en = *(*int32)(unsafe.Add(a, _consts[283]))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b0 != 10 {
		b2 = i
		b3 = b0
		goto W
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+16)))
	b2 = b1 + 8
	b3 = eo
W:
	b4 = b3 & 255
	switch b4 {
	case 0:
		b5 = 8464064
		goto t
	default:
	case 2:
		goto X
	case 3:
		goto Y
	case 8:
		goto Z
	}
	m.StepsLeft = b - 1
	es = Fn3416(m, b4)
	a = m.M
	b = m.StepsLeft
	Y = es
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	m.StepsLeft = b - 1
	Fn3435(m, en, 1, 8457753, c)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
S:
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cL
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cI
	goto h
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = int32(uint32(b6)>>14)&1 + ev
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if t == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ew != 1 {
		goto ab
	}
	if b6&67108864 == 0 {
		goto ac
	}
ab:
	b7 = 0
	aH = D
	E = b7
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7-aG == E {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aH)))
	if Z == 0 {
		goto u
	}
	if t == Z {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aI != ex {
		goto u
	}
	aJ = 0
	if aI == aJ {
		aM = aJ
		goto w
	}
	aK = t + 16
	aL = Z + 16
	b8 = aI
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if b9 != ca {
		goto af
	}
	cb = 1
	cc = b8 + -1
	if cc != 0 {
		aK = aK + cb
		aL = aL + cb
		b8 = cc
		goto ae
	}
	aM = aJ
w:
	if aM == 0 {
		goto v
	}
u:
	aH = aH + 16
	E = E + -1
	goto ad
ag:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e = N
	q = eu
	o = 0
	goto c
V:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	n = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	C = *(*int32)(unsafe.Add(a, _consts[284]))
	if n == C {
		bQ = bI
		goto ah
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if d4&1 == 0 {
		goto ai
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if bJ != 0 {
		goto aj
	}
	bP = 0
ak:
	if bP == 0 {
		goto al
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = d7
ah:
	bR = 1
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = d8 + bR
	e = bQ + 48
	q = n
	o = bR
	goto c
U:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	O = 0
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if c3&4 == O {
		goto am
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(c4) <= uint32(O) {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bc = c5 + 0
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if c6 != 0 {
		l = bc
		goto y
	}
x:
	l = 0
y:
	if l == 0 {
		goto an
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if da&4 == 0 {
		goto ao
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(db) <= uint32(aq) {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bg = dc + 16
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if dd != 0 {
		s = bg
		goto A
	}
z:
	s = 0
A:
	if s != 0 {
		goto ap
	}
an:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[283]))
	m.StepsLeft = b - 1
	dj = Fn3385(m, di, 8560965, dh)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
T:
	a1 = 0
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	h = Fn5184(m, cN, a1)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[285]))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a3 != 0 {
		ak = a3
		goto aq
	}
	m.StepsLeft = b - 1
	cP = Fn5285(m, h)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = cQ
aq:
	al = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(al+(cR|ak)<<2)))
	if a4 == -1 {
		goto B
	}
	am = al + a4
	a5 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if a5 == h {
		ao = am
		goto C
	}
	K = am
	L = a5
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cS != ak {
		goto k
	}
	if L == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a6 != cT {
		goto k
	}
	m.StepsLeft = b - 1
	cU = Fn7207(m, L+16, h+16, a6)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		ao = K
		goto C
	}
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if a7 == -1 {
		goto B
	}
	an = al + a7
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if a8 != h {
		K = an
		L = a8
		goto ar
	}
	ao = an
C:
	ap = ao
as:
	if ap == 0 {
		N = a1
		goto at
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	N = cV
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a9&64 != 0 {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto l
	}
	if a9&128 == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
l:
	if N != 0 {
		goto ag
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cY + bb
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[283]))
	m.StepsLeft = b - 1
	c1 = Fn3405(m, c0, cZ, 8399480, c+bb)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
B:
	ap = 0
	goto as
au:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto l
ap:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch dl + -6 {
	case 0:
		goto av
	default:
	case 2:
		goto aw
	}
	m.StepsLeft = b - 1
	bk = Fn5118(m, l)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bk == 0 {
		goto b
	}
	f = bk
D:
	m.StepsLeft = b - 1
	z = Fn4823(m, f)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if z != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + 16
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[283]))
	m.StepsLeft = b - 1
	du = Fn3405(m, dt, ds, 8399538, c+32)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bl&64 != 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto b
	}
	if bl&128 == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
am:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	be = bd + (c7|O)<<2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == -1 {
		goto x
	}
	P = bd + bf
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c8 != O {
		goto aA
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if c9 == 0 {
		l = P
		goto y
	}
aA:
	be = P + 12
	goto az
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	de = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bi = bh + (de|aq)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == -1 {
		goto z
	}
	Q = bh + bj
	df = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if df != aq {
		goto aC
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if dg == 0 {
		s = Q
		goto A
	}
aC:
	bi = Q + 12
	goto aB
d:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dA != 6 {
		goto aD
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if dB&64 != 0 {
		g = A
		goto E
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dC + 1
	g = A
E:
	m.StepsLeft = b - 1
	d = Fn5184(m, g, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if dF != 8 {
		goto F
	}
	bq = 0
	dG = *(*int32)(unsafe.Add(a, _consts[284]))
	if j != dG {
		ar = bq
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dH != 8 {
		ar = bq
		goto G
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ar = base.B2i32(e9 == 7308057374787985247)
G:
	if ar == 0 {
		goto F
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	br = Fn3039(m, dI)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if br != 0 {
		B = br
		goto aE
	}
F:
	bs = j + 40
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt != 0 {
		as = bt
		goto aF
	}
	m.StepsLeft = b - 1
	dK = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = dL
aF:
	at = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(at+(dM|as)<<2)))
	if bu == -1 {
		goto H
	}
	au = at + bu
	bv = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bv == d {
		aw = au
		goto I
	}
	R = au
	S = bv
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dN != as {
		goto m
	}
	if S == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bw != dO {
		goto m
	}
	m.StepsLeft = b - 1
	dP = Fn7207(m, S+16, d+16, bw)
	a = m.M
	b = m.StepsLeft
	if dP == 0 {
		aw = R
		goto I
	}
m:
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bx == -1 {
		goto H
	}
	av = at + bx
	by = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if by != d {
		R = av
		S = by
		goto aG
	}
	aw = av
I:
	ax = aw
aH:
	if ax == 0 {
		goto aI
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = dQ
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bz&64 != 0 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto n
	}
	if bz&128 == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
n:
	T = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bG&64 != 0 {
		e = B
		q = j
		o = T
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		e = B
		q = j
		o = T
		goto c
	}
	if bG&128 == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	e = B
	q = j
	o = T
	goto c
av:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if do&64 != 0 {
		f = y
		goto D
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dp + 1
	f = y
	goto D
aw:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+16))
	j = dn
	goto d
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bn&64 != 0 {
		j = z
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = dy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		j = z
		goto d
	}
	if bn&128 == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	j = z
	goto d
ay:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
aL:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	j = z
	goto d
aD:
	m.StepsLeft = b - 1
	bp = Fn5118(m, s)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bp == 0 {
		goto b
	}
	g = bp
	goto E
aJ:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto n
aI:
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g + bB
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dS + bB
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[283]))
	m.StepsLeft = b - 1
	dV = Fn3405(m, dU, dT, 8399420, c+48)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bC&64 != 0 {
		goto o
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto o
	}
	if bC&128 == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
o:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bE&64 != 0 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto b
	}
	if bE&128 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
H:
	ax = 0
	goto aH
aM:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto o
aN:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
aK:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	e = B
	q = j
	o = T
	goto c
al:
	d9 = 0
	bT = n + 40
	ea = *(*int32)(unsafe.Add(a, _consts[198]))
	p = *(*int32)(unsafe.Add(a, uint32(ea)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bU != 0 {
		aA = bU
		goto aO
	}
	m.StepsLeft = b - 1
	eb = Fn5285(m, p)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aA = ec
aO:
	aB = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aB+(ed|aA)<<2)))
	if bV == -1 {
		goto J
	}
	aC = aB + bV
	bW = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bW == p {
		aE = aC
		goto K
	}
	W = aC
	X = bW
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ee != aA {
		goto p
	}
	if X == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bX != ef {
		goto p
	}
	m.StepsLeft = b - 1
	eg = Fn7207(m, X+16, p+16, bX)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		aE = W
		goto K
	}
p:
	bY = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bY == -1 {
		goto J
	}
	aD = aB + bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bZ != p {
		W = aD
		X = bZ
		goto aP
	}
	aE = aD
K:
	aF = aE
aQ:
	if aF == 0 {
		goto aR
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = eh
	q = n
	o = d9
	goto c
g:
	bP = V
	goto ak
ai:
	bN = n
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bO = base.B2i32(U == C)
	if U == C {
		V = bO
		goto g
	}
	if U != 0 {
		bN = U
		goto aS
	}
	V = bO
	goto g
aj:
	bK = bJ + 1
	ay = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = bK + -1
	bL = 0
	bM = base.B2i32(az != bL)
	if az == bL {
		V = bM
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+284))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+ay)))
	if d6 != C {
		bK = az
		ay = ay + 4
		goto aT
	}
	V = bM
	goto g
aR:
	ei = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8490361
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ei + 16
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[283]))
	m.StepsLeft = b - 1
	el = Fn3405(m, ek, ej, 8399420, c+64)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto b
J:
	aF = 0
	goto aQ
t:
	Y = b5
	goto i
Y:
	b5 = 8477836
	goto t
X:
	Y = 8481809
	goto i
Z:
	ep = *(*int32)(unsafe.Add(a, uint32(b2)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+16))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	Y = er + 16
	goto i
q:
	ch = r + -32
	ci = r + -16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn5955(m, cj)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
aU:
	m.StepsLeft = b - 1
	F = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D + aT<<(uint(ck)%32)
	eP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(base.B2i32(uint32(aT) < uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(r+-8))) = ck
	*(*int32)(unsafe.Add(a, uint32(ci))) = F
	*(*int32)(unsafe.Add(a, uint32(r+-12))) = q
	m.StepsLeft = b - 1
	Fn5095(m, ch)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cl = 0
	if o == cl {
		cm = cl
		goto aV
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(r+-28))) = eT
	*(*int32)(unsafe.Add(a, uint32(ch))) = eS
	cm = eR
aV:
	*(*int32)(unsafe.Add(a, uint32(r+-24))) = cm
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = G + 32
	m.StepsLeft = b - 1
	Fn5095(m, cn)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eV != 1 {
		goto L
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if eW&4 != 0 {
		goto L
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	k = *(*int32)(unsafe.Add(a, uint32(D+eX<<4)))
	if k&3 == 0 {
		u = k
		goto e
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eY != 0 {
		goto aW
	}
	v = k - k
aX:
	m.StepsLeft = b - 1
	I = Fn5415(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	cz = I + 16
	if v == cy {
		goto aY
	}
	base.MemoryCopy(m, cz, k, v)
aY:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(cz+v))) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = I
	goto b
r:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if eH&4 == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if eI&64 != 0 {
		goto N
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(af)))
	cf = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cf
	if cf != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn5416(m, af)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
N:
	if e != 11253396 {
		goto aZ
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[286])) = cg
	*(*int32)(unsafe.Add(a, _consts[287])) = cg
M:
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, i)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto b
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if -1 < ce {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto r
j:
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[283]))
	m.StepsLeft = b - 1
	eA = Fn3385(m, ez, 8497672, ey)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0 - E
	if E != 1 {
		goto q
	}
	goto j
ac:
	aN = D
	aa = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == aa {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto O
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ab == 0 {
		ad = aP
		ae = ab
		goto s
	}
	if ab != aP&255 {
		ad = aP
		ae = ab
		goto s
	}
	aQ = aO + 1
	aR = t + 17
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ac == 0 {
		ad = aS
		ae = ac
		goto s
	}
	cd = 1
	if ac == aS&255 {
		aQ = aQ + cd
		aR = aR + cd
		goto a2
	}
	ad = aS
	ae = ac
s:
	if ae-ad&255 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aa
	goto q
af:
	aM = b9 - ca
	goto w
O:
	aN = aN + 16
	aa = aa + 1
	goto a1
a0:
	if uint32(ce) < uint32(aG) {
		goto q
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[283]))
	m.StepsLeft = b - 1
	eF = Fn3385(m, eE, 8497070, eD)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto r
aZ:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto M
L:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(D+e5<<4)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aj
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if e6&64 == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 6
	goto b
f:
	v = H - k
	goto aX
e:
	cp = u + -5
	cq = u + -4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = 4
	cs = cp + cr
	aV = cq + cr
	ct = *(*int32)(unsafe.Add(a, uint32(aV)))
	cu = -2139062144
	if (16843008-ct|ct)&cu == cu {
		cp = cs
		cq = aV
		goto a4
	}
	cv = cs
	aW = aV
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 1
	cx = cv + cw
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if e2 != 0 {
		cv = cx
		aW = aW + cw
		goto a5
	}
	H = cx
	goto f
aW:
	ag = k + 1
	if ag&3 == 0 {
		u = ag
		goto e
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eZ == 0 {
		H = ag
		goto f
	}
	ah = k + 2
	if ah&3 == 0 {
		u = ah
		goto e
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if e0 == 0 {
		H = ah
		goto f
	}
	co = 3
	ai = k + co
	if ai&co == 0 {
		u = ai
		goto e
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if e1 == 0 {
		H = ai
		goto f
	}
	aU = k + 4
	if aU&3 != 0 {
		H = aU
		goto f
	}
	u = aU
	goto e
a3:
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 262
	goto b
}
func Fn7044(m *base.Module) {
	return
}
func Fn7066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, d, ay, az, aA, aB, aC, aD, z, aE, aF, A, bO, bP, T, bQ int32
	var U, V, bR, bS, aG, aH, bT, bU, bV, W, X, aI, bW, bX, i, aJ int32
	var B, aK, aL, C, bY, bZ, Y, b0, Z, aa, b1, b2, aM, aN, b3, b4 int32
	var b5, ab, ac, aO, b6, b7, j, aP, aQ, aR, aS, ad, b8, b9, ca, aT int32
	var cb, D, E, ae, aU, F, aV, aW, cc, cd, ce, aX, aY, cf, cg, aZ int32
	var ch, ci, cj, af, ck, cl, G, a0, a1, H, cm, cn, ag, co, ah, ai int32
	var cp, cq, a2, a3, cr, cs, ct, aj, ak, a4, cu, cv, k, a5, cw, cx int32
	var cy, a6, a7, a8, a9, cz, cA, cB, cC, cD, f, p, l, al, cE, cF int32
	var cG, cH, cI, cJ, q, cK, ba, v, bb, r, bc, bd, I, be, J, am int32
	var bf, cL, bg, bh, an, K, cM, cN, cO, n, ao, c, cP, L, cQ, N int32
	var cR, bi, O, cS, ap, t, bj, bk, bl, bm, aq, bn, bo, bp, ar, bq int32
	var br, cT, w, bs, u, cU, bt, x, bu, s, bv, bw, P, bx, Q, as int32
	var by, cV, bz, bA, at, R, cW, cX, cY, o, au, y, bB, cZ, bC, e int32
	var c0, c1, c2, av, aw, bD, bE, S, c3, bF, bG, c4, bH, bI, c5, c6 int64
	var c7, c8, c9, da, db, ax, dc, bJ, bK, bL, bM, dd, g, h int64
	bN = m.G0
	d = bN - 80
	m.G0 = d
	switch l2 + -37 {
	case 0:
		goto G
	default:
		e = 0
	case 28:
		goto H
	case 29:
		goto I
	case 30:
		goto J
	case 31:
		y = 8394556
		goto j
	case 33:
		goto K
	case 34, 66:
		goto L
	case 35:
		goto M
	case 36:
		goto N
	case 40:
		goto O
	case 45:
		goto P
	case 46:
		goto Q
	case 47:
		goto R
	case 48:
		goto S
	case 49:
		goto T
	case 50:
		goto U
	case 51:
		goto V
	case 52:
		goto W
	case 53:
		goto X
	case 60:
		goto Y
	case 61, 67:
		goto Z
	case 62:
		u = 131112
		goto o
	case 63:
		aC = 48
		goto v
	case 64:
		goto aa
	case 69:
		goto ab
	case 72:
		goto ac
	case 73:
		goto ad
	case 75:
		goto ae
	case 77:
		goto af
	case 78:
		goto ag
	case 79:
		goto ah
	case 80:
		goto ai
	case 82:
		goto aj
	case 83:
		goto ak
	case 84:
		goto al
	case 85:
		goto am
	}
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return e
j:
	m.StepsLeft = b - 1
	bB = Fn7068(m, l0, 100, y, l3, l4)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bB
	if bB != 0 {
		goto an
	}
	bC = 0
ao:
	e = bC
	goto a
o:
	if u != 14 {
		goto ap
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cU != 0 {
		goto aq
	}
	bt = 8529151
ar:
	au = bt
w:
	y = au
	goto j
af:
	u = 131115
	goto o
i:
	if c&3 == 0 {
		t = c
		goto l
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cP != 0 {
		goto as
	}
	bs = c - c
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bs
	e = c
	goto a
m:
	if q != 14 {
		goto au
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cK != 0 {
		goto av
	}
	ba = 8529151
aw:
	ao = ba
x:
	c = ao
	goto i
ax:
	q = ay | 131072
	goto m
c:
	if l5 != 0 {
		goto ay
	}
	al = p
az:
	if al == 95 {
		goto aA
	}
	if al != 45 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	cE = Fn7182(m, l0, 100, 8498667, d+16)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cE
	e = l0
	goto a
b:
	p = f
	l = 2
	h = g
	goto c
aC:
	dd = base.I64_rem_s(S, int64(100))
	f = aQ
	g = dd
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	e = 8564930
	goto a
X:
	cC = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if -1 < cC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = 8581403
	goto a
am:
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if -1 < cy {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = 8581403
	goto a
W:
	bL = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bM = bL + 1900
	if 8100 <= bL {
		goto aF
	}
	p = 48
	l = 4
	h = bM
	goto c
al:
	dc = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	bJ = base.I64_rem_s(dc+1900, int64(100))
	bK = bJ >> 63
	f = 48
	g = bJ ^ bK - bK
	goto b
V:
	u = 131114
	goto o
ak:
	u = 131113
	goto o
p:
	p = 48
	l = 1
	h = ax
	goto c
aj:
	db = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	ax = db
	goto p
T:
	G = 53
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	H = 7
	cm = base.I32_rem_u_s(a1+6, H)
	cn = base.I32_div_u_s(a0-cm+H, H)
	ag = a1 - a0
	co = base.I32_rem_u_s(ag+369, H)
	ah = cn + base.B2i32(uint32(co) < 3)
	if ah == G {
		goto aG
	}
	if ah != 0 {
		k = ah
		goto d
	}
	ai = 52
	cp = base.I32_rem_u_s(ag+6, int32(7))
	switch cp + -4 {
	case 0:
		goto q
	case 1:
		goto aH
	default:
		k = ai
	}
d:
	a5 = k
aI:
	f = 48
	g = base.I64_extend_i32_u(a5)
	goto b
U:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	af = 7
	ck = base.I32_rem_u_s(cj+6, af)
	cl = base.I32_div_u_s(ci-ck+af, af)
	f = 48
	g = base.I64_extend_i32_u(cl)
	goto b
S:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aZ = 7
	ch = base.I32_div_u_s(cf-cg+aZ, aZ)
	f = 48
	g = base.I64_extend_i32_u(ch)
	goto b
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if aX != 0 {
		goto aJ
	}
	aY = 7
aK:
	ax = base.I64_extend_i32_s(aY)
	goto p
R:
	y = 8523316
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	e = 8581387
	goto a
Q:
	da = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	f = 48
	g = da
	goto b
ag:
	cb = m.G0
	D = cb - 16
	m.G0 = D
	bH = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(E) < 12 {
		bI = bH
		aW = E
		goto aL
	}
	ae = 12
	aU = base.I32_div_s(E, ae)
	F = E - aU*ae
	if F < 0 {
		goto aM
	}
	aV = F
aN:
	bI = base.I64_extend_i32_s(aU+F>>31) + bH
	aW = aV
aL:
	m.StepsLeft = b - 1
	c5 = Fn7062(m, bI, D+12)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	cd = Fn7063(m, aW, cc)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c6 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	c7 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	c8 = int64(*(*int32)(unsafe.Add(a, uint32(l3))))
	m.G0 = D + 16
	c9 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+36)))
	ax = c8 + (c5 + base.I64_extend_i32_s(cd) + base.I64_extend_i32_s(ce+-1)*86400 + c6*3600 + c7*60) - c9
	goto p
P:
	y = 8527656
	goto j
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 11 < ca {
		goto aO
	}
	aT = 131110
aP:
	q = aT
	goto m
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	e = 8581385
	goto a
O:
	c4 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+4)))
	f = 48
	g = c4
	goto b
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = 48
	g = base.I64_extend_i32_s(b9 + 1)
	goto b
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	p = 48
	l = 3
	h = base.I64_extend_i32_s(b8 + 1)
	goto c
N:
	aR = 48
	aS = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto aQ
	}
	p = aR
	l = aS
	h = 12
	goto c
M:
	c3 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+8)))
	f = 48
	g = c3
	goto b
L:
	av = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	aw = av + 1900
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if 2 < aD {
		goto aR
	}
	z = 53
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	A = 7
	bO = base.I32_rem_u_s(aF+6, A)
	bP = base.I32_div_u_s(aE-bO+A, A)
	T = aF - aE
	bQ = base.I32_rem_u_s(T+369, A)
	U = bP + base.B2i32(uint32(bQ) < 3)
	if U == z {
		goto aS
	}
	if U != 0 {
		i = U
		goto e
	}
	V = 52
	bR = base.I32_rem_u_s(T+6, int32(7))
	switch bR + -4 {
	case 0:
		goto r
	case 1:
		goto aT
	default:
		i = V
	}
e:
	aJ = i
aU:
	if aJ == 1 {
		goto aV
	}
	bD = av + 1899
aW:
	S = bD
y:
	aQ = 48
	if l2 == 103 {
		goto aC
	}
	p = aQ
	l = 4
	h = S
	goto c
K:
	y = 8512757
	goto j
v:
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	f = aC
	g = c2
	goto b
aa:
	aC = 95
	goto v
J:
	c0 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	c1 = base.I64_div_s(c0+1900, int64(100))
	f = 48
	g = c1
	goto b
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(aB) <= 11 {
		goto aX
	}
	c = 8558088
	goto i
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(aA) <= 11 {
		goto aY
	}
	c = 8558088
	goto i
H:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(az) <= 6 {
		goto aZ
	}
	c = 8558088
	goto i
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(ay) <= 6 {
		goto ax
	}
	c = 8558088
	goto i
aZ:
	q = az + 131079
	goto m
aY:
	q = aA + 131086
	goto m
aX:
	q = aB + 131098
	goto m
aR:
	if uint32(aD) < 361 {
		S = aw
		goto y
	}
	B = 53
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	C = 7
	bY = base.I32_rem_u_s(aL+6, C)
	bZ = base.I32_div_u_s(aK-bY+C, C)
	Y = aL - aK
	b0 = base.I32_rem_u_s(Y+369, C)
	Z = bZ + base.B2i32(uint32(b0) < 3)
	if Z == B {
		goto a0
	}
	if Z != 0 {
		j = Z
		goto f
	}
	aa = 52
	b1 = base.I32_rem_u_s(Y+6, int32(7))
	switch b1 + -4 {
	case 0:
		goto s
	case 1:
		goto a1
	default:
		j = aa
	}
f:
	aP = j
a2:
	if aP == 1 {
		goto a3
	}
	bE = aw
a4:
	S = bE
	goto y
aS:
	bV = base.I32_rem_u_s(T+371, int32(7))
	switch bV + -3 {
	case 0:
		goto a5
	case 1:
		i = z
		goto e
	default:
	}
z:
	i = 1
	goto e
r:
	aJ = 53
	goto aU
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aG = base.I32_rem_s(bS, int32(400))
	if aG&3 != 1 {
		i = V
		goto e
	}
	aH = (aG + 1899) & 65535
	bT = base.I32_rem_u_s(aH, int32(400))
	bU = base.I32_rem_u_s(aH, int32(100))
	if bU != 0 {
		goto r
	}
	if bT != 0 {
		i = V
		goto e
	}
	goto r
a5:
	W = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < W {
		goto a6
	}
	X = W
a7:
	if X&3 != 0 {
		goto z
	}
	aI = X + 1900
	bW = base.I32_rem_s(aI, int32(400))
	bX = base.I32_rem_s(aI, int32(100))
	if bX != 0 {
		i = z
		goto e
	}
	if bW == 0 {
		i = z
		goto e
	}
	goto z
a6:
	X = W + -2000
	goto a7
aV:
	bD = aw
	goto aW
a0:
	b5 = base.I32_rem_u_s(Y+371, int32(7))
	switch b5 + -3 {
	case 0:
		goto a8
	case 1:
		j = B
		goto f
	default:
	}
A:
	j = 1
	goto f
s:
	aP = 53
	goto a2
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aM = base.I32_rem_s(b2, int32(400))
	if aM&3 != 1 {
		j = aa
		goto f
	}
	aN = (aM + 1899) & 65535
	b3 = base.I32_rem_u_s(aN, int32(400))
	b4 = base.I32_rem_u_s(aN, int32(100))
	if b4 != 0 {
		goto s
	}
	if b3 != 0 {
		j = aa
		goto f
	}
	goto s
a8:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < ab {
		goto a9
	}
	ac = ab
ba:
	if ac&3 != 0 {
		goto A
	}
	aO = ac + 1900
	b6 = base.I32_rem_s(aO, int32(400))
	b7 = base.I32_rem_s(aO, int32(100))
	if b7 != 0 {
		j = B
		goto f
	}
	if b6 == 0 {
		j = B
		goto f
	}
	goto A
a9:
	ac = ab + -2000
	goto ba
a3:
	bE = av + 1901
	goto a4
aQ:
	bF = base.I64_extend_i32_s(ad)
	if 12 < ad {
		goto bb
	}
	bG = bF
bc:
	p = aR
	l = aS
	h = bG
	goto c
bb:
	bG = bF + -12
	goto bc
aO:
	aT = 131111
	goto aP
aM:
	aV = F + ae
	goto aN
aJ:
	aY = aX
	goto aK
aG:
	ct = base.I32_rem_u_s(ag+371, int32(7))
	switch ct + -3 {
	case 0:
		goto bd
	case 1:
		k = G
		goto d
	default:
	}
B:
	k = 1
	goto d
q:
	a5 = 53
	goto aI
aH:
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	a2 = base.I32_rem_s(cq, int32(400))
	if a2&3 != 1 {
		k = ai
		goto d
	}
	a3 = (a2 + 1899) & 65535
	cr = base.I32_rem_u_s(a3, int32(400))
	cs = base.I32_rem_u_s(a3, int32(100))
	if cs != 0 {
		goto q
	}
	if cr != 0 {
		k = ai
		goto d
	}
	goto q
bd:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if 2147481747 < aj {
		goto be
	}
	ak = aj
bf:
	if ak&3 != 0 {
		goto B
	}
	a4 = ak + 1900
	cu = base.I32_rem_s(a4, int32(400))
	cv = base.I32_rem_s(a4, int32(100))
	if cv != 0 {
		k = G
		goto d
	}
	if cu == 0 {
		k = G
		goto d
	}
	goto B
be:
	ak = aj + -2000
	goto bf
aF:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bM
	m.StepsLeft = b - 1
	cw = Fn7182(m, l0, 100, 8498666, d+48)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = cw
		e = l0
		goto a
	}
k:
	m.StepsLeft = b
	return 0
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	a7 = 3600
	a8 = base.I32_div_s(a6, a7)
	a9 = 100
	cz = base.I32_div_s(base.I32_extend16_s(a6-a8*a7), int32(60))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a8*a9 + base.I32_extend16_s(cz)
	m.StepsLeft = b - 1
	cA = Fn7182(m, l0, a9, 8512438, d+64)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	e = l0
	goto a
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	c = cD
	goto i
aB:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	cI = Fn7182(m, l0, 100, 8498653, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cI
	e = l0
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	m.StepsLeft = b - 1
	cG = Fn7182(m, l0, 100, 8498660, d+32)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cG
	e = l0
	goto a
ay:
	al = l5
	goto az
au:
	v = q >> 16
	bb = 65535
	r = q & bb
	if r != bb {
		goto C
	}
	if 5 < v {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l4+v<<2)))
	if bc != 0 {
		goto bg
	}
	bd = 8533991
bh:
	ao = bd
	goto x
av:
	ba = 8551439
	goto aw
C:
	I = 8581403
	switch v + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
		n = I
	case 3:
		goto bk
	case 4:
		goto bl
	}
g:
	ao = n
	goto x
bg:
	bd = bc + 8
	goto bh
D:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cM == 0 {
		n = K
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l4+v<<2)))
	m.StepsLeft = b - 1
	cO = Fn7088(m, K, cN)
	a = m.M
	b = m.StepsLeft
	n = cO
	goto g
t:
	if r == 0 {
		an = J
		goto bm
	}
	am = J
	bf = r
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cL = Fn7221(m, am)
	a = m.M
	b = m.StepsLeft
	bg = am + cL + 1
	bh = bf + -1
	if bh != 0 {
		am = bg
		bf = bh
		goto bn
	}
	an = bg
bm:
	if v == 1 {
		n = an
		goto g
	}
	K = an
	goto D
bl:
	if 3 < uint32(r) {
		n = I
		goto g
	}
	J = 10416736
	goto t
bk:
	be = 8581403
	if r == 0 {
		K = be
		goto D
	}
	n = be
	goto g
bj:
	if 49 < uint32(r) {
		n = I
		goto g
	}
	J = 10416416
	goto t
bi:
	if 1 < uint32(r) {
		n = I
		goto g
	}
	J = 10416400
	goto t
n:
	bs = w - c
	goto at
l:
	bj = t + -5
	bk = t + -4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 4
	bm = bj + bl
	aq = bk + bl
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	bo = -2139062144
	if (16843008-bn|bn)&bo == bo {
		bj = bm
		bk = aq
		goto bo
	}
	bp = bm
	ar = aq
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 1
	br = bp + bq
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cT != 0 {
		bp = br
		ar = ar + bq
		goto bp
	}
	w = br
	goto n
as:
	L = c + 1
	if L&3 == 0 {
		t = L
		goto l
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cQ == 0 {
		w = L
		goto n
	}
	N = c + 2
	if N&3 == 0 {
		t = N
		goto l
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cR == 0 {
		w = N
		goto n
	}
	bi = 3
	O = c + bi
	if O&bi == 0 {
		t = O
		goto l
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cS == 0 {
		w = O
		goto n
	}
	ap = c + 4
	if ap&3 != 0 {
		w = ap
		goto n
	}
	t = ap
	goto l
ap:
	x = u >> 16
	bu = 65535
	s = u & bu
	if s != bu {
		goto E
	}
	if 5 < x {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l4+x<<2)))
	if bv != 0 {
		goto bq
	}
	bw = 8533991
br:
	au = bw
	goto w
aq:
	bt = 8551439
	goto ar
E:
	P = 8581403
	switch x + -1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		o = P
	case 3:
		goto bu
	case 4:
		goto bv
	}
h:
	au = o
	goto w
bq:
	bw = bv + 8
	goto br
F:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cW == 0 {
		o = R
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l4+x<<2)))
	m.StepsLeft = b - 1
	cY = Fn7088(m, R, cX)
	a = m.M
	b = m.StepsLeft
	o = cY
	goto h
u:
	if s == 0 {
		at = Q
		goto bw
	}
	as = Q
	by = s
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cV = Fn7221(m, as)
	a = m.M
	b = m.StepsLeft
	bz = as + cV + 1
	bA = by + -1
	if bA != 0 {
		as = bz
		by = bA
		goto bx
	}
	at = bz
bw:
	if x == 1 {
		o = at
		goto h
	}
	R = at
	goto F
bv:
	if 3 < uint32(s) {
		o = P
		goto h
	}
	Q = 10416736
	goto u
bu:
	bx = 8581403
	if s == 0 {
		R = bx
		goto F
	}
	o = bx
	goto h
bt:
	if 49 < uint32(s) {
		o = P
		goto h
	}
	Q = 10416416
	goto u
bs:
	if 1 < uint32(s) {
		o = P
		goto h
	}
	Q = 10416400
	goto u
an:
	bC = l0
	goto ao
}
func Fn7068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, J, h, d, v, K, L, n, ak, w, x, y, N, o, al int32
	var am, an, ao, z, g, O, A, P, i, ap, Q, R, j, aq, ar, S int32
	var as, at, au, T, B, C, D, E, F, U, V, k, e, G, W, av int32
	var p, aw, ax, X, Y, f, s, Z, aa, ab, H, l, t, q, ac, r int32
	var ad, u, I, ae, af, ag, ah, ay, ai int32
	aj = m.G0
	c = aj - 128
	m.G0 = c
	if l1 != 0 {
		goto g
	}
	ai = 0
h:
	m.G0 = c + 128
	m.StepsLeft = b
	return ai
g:
	J = l1 + -1
	h = l2
	d = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v == 37 {
		goto j
	}
	if v == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(v)
	ad = h
	u = d + 1
l:
	if uint32(u) < uint32(l1) {
		h = ad + 1
		d = u
		goto i
	}
	I = u
	ae = l1 + -1
m:
	if I == l1 {
		goto n
	}
	af = I
o:
	ag = 0
	ah = af
p:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+ah))) = uint8(ay)
	ai = ag
	goto h
k:
	ag = d
	ah = d
	goto p
j:
	K = 0
	L = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch n + -45 {
	case 0, 3:
		goto q
	case 1, 2:
		w = n
		x = K
		y = L
		goto c
	default:
	}
	if n != 95 {
		w = n
		x = K
		y = L
		goto c
	}
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	w = ak
	x = n
	y = 2
c:
	N = w & 255
	o = h + y + base.B2i32(N == 43)
	al = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 9 < uint32(al+-48) {
		goto r
	}
	m.StepsLeft = b - 1
	am = Fn7203(m, o, c+12, 10)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = am
	g = ao
s:
	O = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	P = A + -67
	if 22 < uint32(P) {
		i = O
		goto a
	}
	if int32(1)<<(uint(P)%32)&4194329 == 0 {
		i = O
		goto a
	}
	if z != 0 {
		i = z
		goto a
	}
	i = base.B2i32(g != o)
a:
	switch A + -69 {
	case 0, 10:
		goto t
	default:
		Q = g
		R = A
	}
u:
	m.StepsLeft = b - 1
	j = Fn7066(m, c+16, c+124, base.I32_extend8_s(R), l3, l4, x)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	if j == 0 {
		I = d
		ae = J
		goto m
	}
	if i != 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+124))
	l = d
	t = j
	q = ar
b:
	ac = l1 - l
	if uint32(q) < uint32(ac) {
		goto w
	}
	r = ac
x:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = r
	if r == 0 {
		goto y
	}
	base.MemoryCopy(m, l0+l, t, r)
y:
	ad = Q
	u = r + l
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	z = 0
	g = o
	goto s
d:
	m.StepsLeft = b
	return 0
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Q = g + 1
	R = ap
	goto u
v:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch S + -43 {
	case 0, 2:
		goto z
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+124))
	T = S
	B = j
	C = as
A:
	if T&255 != 48 {
		k = B
		e = C
		goto e
	}
	D = B
	E = C
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = D + 1
	U = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if uint32(U+-48) <= 9 {
		goto C
	}
	k = D
	e = E
e:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = e
	G = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = G + 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(k+G))))
	if uint32(av+-48) < 10 {
		G = W
		goto D
	}
	if uint32(e) < uint32(i) {
		goto E
	}
	p = e
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if -1900 <= aw {
		goto G
	}
	Y = 45
H:
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(Y)
	f = d + 1
	s = p + -1
f:
	if uint32(s) <= uint32(e) {
		l = f
		t = k
		q = e
		goto b
	}
	if uint32(l1) <= uint32(f) {
		l = f
		t = k
		q = e
		goto b
	}
	Z = s + (e ^ -1)
	aa = J - f
	if uint32(Z) < uint32(aa) {
		goto I
	}
	ab = aa
J:
	H = ab + 1
	if H == 0 {
		goto K
	}
	base.MemoryFill(m, l0+f, int32(48), H)
K:
	l = H + f
	t = k
	q = e
	goto b
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)+124))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	T = au
	B = j + 1
	C = at + -1
	goto A
L:
	k = F
	e = V
	goto e
C:
	V = E + -1
	if U == 48 {
		D = F
		E = V
		goto B
	}
	goto L
E:
	p = i
	goto F
G:
	if N != 43 {
		f = d
		s = p
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ax == 67 {
		goto M
	}
	X = 5
N:
	if uint32(e^-1+p+W) < uint32(X) {
		f = d
		s = p
		goto f
	}
	Y = 43
	goto H
M:
	X = 3
	goto N
I:
	ab = Z
	goto J
w:
	r = q
	goto x
n:
	af = ae
	goto o
}
func Fn7249(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var eV, b, bx, by, bz, bA, bB, bC, bD, eW, aC, T, aD, bE, eX, aE int32
	var U, aF, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, i, bY, bZ, O, b0, V, b1, b2, b3, b4, b5 int32
	var b6, j, k, n, b7, P, b8, o, b9, ca, cb, cc, cd, aG, aH, eY int64
	var eZ, aI, aJ, ce, cf, cg, aK, aL, e0, e1, p, c, aM, W, l, d int64
	var ch, q, r, ci, cj, X, ck, cl, cm, cn, co, aN, e2, aO, s, cp int64
	var cq, Y, cr, cs, ct, cu, cv, e3, e4, t, cw, u, cx, cy, Z, cz int64
	var cA, cB, cC, cD, aP, e5, aQ, v, cE, cF, aa, cG, cH, cI, cJ, cK int64
	var e6, e7, w, cL, x, cM, cN, ab, cO, cP, cQ, cR, cS, aR, e8, aS int64
	var y, cT, cU, ac, cV, cW, cX, cY, cZ, e9, fa, z, c0, A, c1, c2 int64
	var ad, c3, c4, c5, c6, c7, aT, fb, aU, B, c8, c9, ae, da, db, dc int64
	var dd, de, df, fc, fd, f, C, dg, dh, af, di, dj, dk, dl, dm, aV int64
	var dn, D, do, dp, ag, dq, dr, ds, dt, du, aW, fe, dv, ff, aX, aY int64
	var E, dw, dx, ah, dy, dz, dA, dB, dC, aZ, dD, F, dE, dF, ai, dG int64
	var dH, dI, dJ, dK, dL, G, dM, fg, aj, dN, a0, a1, e, ak, dO, dP int64
	var al, dQ, a2, am, fh, dR, dS, an, a3, a4, ao, dT, ap, a5, dU, a6 int64
	var a7, aq, dV, a8, ar, a9, ba, dW, bb, bc, bd, be, dX, bf, bg, bh int64
	var bi, dY, dZ, as, H, d0, at, d1, I, d2, d3, au, d4, d5, d6, d7 int64
	var d8, fi, d9, ea, eb, av, ec, J, ed, ee, aw, ef, eg, eh, ei, ej int64
	var fj, ek, el, bj, K, em, ax, bk, Q, en, eo, bl, bm, ep, bn, bo int64
	var ay, eq, L, er, es, az, et, eu, ev, ew, ex, fk, fl, ey, ez, eA int64
	var eB, eC, eD, eE, aA, bp, bq, R, eF, br, eG, eH, eI, eJ, bs, bt int64
	var S, eK, bu, eL, eM, eN, eO, eP, aB, N, bv, eQ, fm, eR, bw, eS int64
	var fn, eT, eU, g, h int64
	_, _ = eW, eX
	eV = m.G0
	b = eV - 336
	m.G0 = b
	b6 = 281474976710655
	j = l4 & b6
	k = l2 & b6
	n = (l4 ^ l2) & int64(-9223372036854775807-1)
	b7 = 48
	bx = 32767
	by = base.I32_wrap_i64(int64(uint64(l4)>>(uint(b7)%64))) & bx
	bz = base.I32_wrap_i64(int64(uint64(l2)>>(uint(b7)%64))) & bx
	if uint32(bz+-32767) < 4294934530 {
		goto g
	}
	bA = -32767
	if uint32(bA) < uint32(by+bA) {
		p = l1
		c = l3
		aM = j
		W = k
		aF = 0
		goto b
	}
g:
	P = l2 & 9223372036854775807
	b8 = 9223090561878065152
	if P == b8 {
		goto h
	}
	bB = base.B2i32(uint64(P) < uint64(b8))
i:
	if bB != 0 {
		goto j
	}
	g = l1
	h = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	m.G0 = b + 336
	return
b:
	bF = b + 288
	l = aM | 281474976710656
	d = int64(uint64(c)>>49) | l<<15
	ch = 0
	q = 8432131802713292800 - d
	r = 32
	ci = int64(uint64(q) >> (uint(r) % 64))
	cj = int64(uint64(d) >> (uint(r) % 64))
	X = 4294967295
	ck = q & X
	cl = d & X
	cm = ck * cl
	cn = int64(uint64(cm)>>(uint(r)%64)) + ck*cj
	co = cn&X + ci*cl
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = ch*d + ch*q + ci*cj + int64(uint64(cn)>>(uint(r)%64)) + int64(uint64(co)>>(uint(r)%64))
	*(*int64)(unsafe.Add(a, uint32(bF))) = co<<(uint(r)%64) | cm&X
	bG = b + 272
	aN = 0
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aO = aN - e2
	s = 32
	cp = int64(uint64(q) >> (uint(s) % 64))
	cq = int64(uint64(aO) >> (uint(s) % 64))
	Y = 4294967295
	cr = q & Y
	cs = aO & Y
	ct = cr * cs
	cu = int64(uint64(ct)>>(uint(s)%64)) + cr*cq
	cv = cu&Y + cp*cs
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = aN*aO + aN*q + cp*cq + int64(uint64(cu)>>(uint(s)%64)) + int64(uint64(cv)>>(uint(s)%64))
	*(*int64)(unsafe.Add(a, uint32(bG))) = cv<<(uint(s)%64) | ct&Y
	bH = b + 256
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	t = int64(uint64(e3)>>63) | e4<<1
	cw = 0
	u = 32
	cx = int64(uint64(d) >> (uint(u) % 64))
	cy = int64(uint64(t) >> (uint(u) % 64))
	Z = 4294967295
	cz = d & Z
	cA = t & Z
	cB = cz * cA
	cC = int64(uint64(cB)>>(uint(u)%64)) + cz*cy
	cD = cC&Z + cx*cA
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = cw*t + cw*d + cx*cy + int64(uint64(cC)>>(uint(u)%64)) + int64(uint64(cD)>>(uint(u)%64))
	*(*int64)(unsafe.Add(a, uint32(bH))) = cD<<(uint(u)%64) | cB&Z
	bI = b + 240
	aP = 0
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aQ = aP - e5
	v = 32
	cE = int64(uint64(aQ) >> (uint(v) % 64))
	cF = int64(uint64(t) >> (uint(v) % 64))
	aa = 4294967295
	cG = aQ & aa
	cH = t & aa
	cI = cG * cH
	cJ = int64(uint64(cI)>>(uint(v)%64)) + cG*cF
	cK = cJ&aa + cE*cH
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = aP*t + aP*aQ + cE*cF + int64(uint64(cJ)>>(uint(v)%64)) + int64(uint64(cK)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(bI))) = cK<<(uint(v)%64) | cI&aa
	bJ = b + 224
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	w = int64(uint64(e6)>>63) | e7<<1
	cL = 0
	x = 32
	cM = int64(uint64(d) >> (uint(x) % 64))
	cN = int64(uint64(w) >> (uint(x) % 64))
	ab = 4294967295
	cO = d & ab
	cP = w & ab
	cQ = cO * cP
	cR = int64(uint64(cQ)>>(uint(x)%64)) + cO*cN
	cS = cR&ab + cM*cP
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = cL*w + cL*d + cM*cN + int64(uint64(cR)>>(uint(x)%64)) + int64(uint64(cS)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = cS<<(uint(x)%64) | cQ&ab
	bK = b + 208
	aR = 0
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aS = aR - e8
	y = 32
	cT = int64(uint64(aS) >> (uint(y) % 64))
	cU = int64(uint64(w) >> (uint(y) % 64))
	ac = 4294967295
	cV = aS & ac
	cW = w & ac
	cX = cV * cW
	cY = int64(uint64(cX)>>(uint(y)%64)) + cV*cU
	cZ = cY&ac + cT*cW
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = aR*w + aR*aS + cT*cU + int64(uint64(cY)>>(uint(y)%64)) + int64(uint64(cZ)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bK))) = cZ<<(uint(y)%64) | cX&ac
	bL = b + 192
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	z = int64(uint64(e9)>>63) | fa<<1
	c0 = 0
	A = 32
	c1 = int64(uint64(d) >> (uint(A) % 64))
	c2 = int64(uint64(z) >> (uint(A) % 64))
	ad = 4294967295
	c3 = d & ad
	c4 = z & ad
	c5 = c3 * c4
	c6 = int64(uint64(c5)>>(uint(A)%64)) + c3*c2
	c7 = c6&ad + c1*c4
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = c0*z + c0*d + c1*c2 + int64(uint64(c6)>>(uint(A)%64)) + int64(uint64(c7)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(bL))) = c7<<(uint(A)%64) | c5&ad
	bM = b + 176
	aT = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aU = aT - fb
	B = 32
	c8 = int64(uint64(aU) >> (uint(B) % 64))
	c9 = int64(uint64(z) >> (uint(B) % 64))
	ae = 4294967295
	da = aU & ae
	db = z & ae
	dc = da * db
	dd = int64(uint64(dc)>>(uint(B)%64)) + da*c9
	de = dd&ae + c8*db
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = aT*z + aT*aU + c8*c9 + int64(uint64(dd)>>(uint(B)%64)) + int64(uint64(de)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bM))) = de<<(uint(B)%64) | dc&ae
	bN = b + 160
	df = 0
	fc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+184))
	f = int64(uint64(fc)>>63) | fd<<1 + -1
	C = 32
	dg = int64(uint64(f) >> (uint(C) % 64))
	dh = int64(uint64(d) >> (uint(C) % 64))
	af = 4294967295
	di = f & af
	dj = d & af
	dk = di * dj
	dl = int64(uint64(dk)>>(uint(C)%64)) + di*dh
	dm = dl&af + dg*dj
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = df*d + df*f + dg*dh + int64(uint64(dl)>>(uint(C)%64)) + int64(uint64(dm)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = dm<<(uint(C)%64) | dk&af
	bO = b + 144
	aV = c << 15
	dn = 0
	D = 32
	do = int64(uint64(f) >> (uint(D) % 64))
	dp = int64(uint64(aV) >> (uint(D) % 64))
	ag = 4294967295
	dq = f & ag
	dr = aV & ag
	ds = dq * dr
	dt = int64(uint64(ds)>>(uint(D)%64)) + dq*dp
	du = dt&ag + do*dr
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = dn*aV + dn*f + do*dp + int64(uint64(dt)>>(uint(D)%64)) + int64(uint64(du)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bO))) = du<<(uint(D)%64) | ds&ag
	bP = b + 112
	aW = 0
	fe = *(*int64)(unsafe.Add(a, uint32(b)+168))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+160))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aX = dv + ff
	aY = aW - (fe + base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(dv))) + base.I64_extend_i32_u(base.B2i32(1 < uint64(aX))))
	E = 32
	dw = int64(uint64(aY) >> (uint(E) % 64))
	dx = int64(uint64(f) >> (uint(E) % 64))
	ah = 4294967295
	dy = aY & ah
	dz = f & ah
	dA = dy * dz
	dB = int64(uint64(dA)>>(uint(E)%64)) + dy*dx
	dC = dB&ah + dw*dz
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = aW*f + aW*aY + dw*dx + int64(uint64(dB)>>(uint(E)%64)) + int64(uint64(dC)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dC<<(uint(E)%64) | dA&ah
	bQ = b + 128
	aZ = 1 - aX
	dD = 0
	F = 32
	dE = int64(uint64(f) >> (uint(F) % 64))
	dF = int64(uint64(aZ) >> (uint(F) % 64))
	ai = 4294967295
	dG = f & ai
	dH = aZ & ai
	dI = dG * dH
	dJ = int64(uint64(dI)>>(uint(F)%64)) + dG*dF
	dK = dJ&ai + dE*dH
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = dD*aZ + dD*f + dE*dF + int64(uint64(dJ)>>(uint(F)%64)) + int64(uint64(dK)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = dK<<(uint(F)%64) | dI&ai
	bR = aF + (bz - by)
	bS = bR + 16383
	dL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	G = 1
	dM = dL << (uint(G) % 64)
	fg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	aj = 63
	dN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	a0 = dM + (int64(uint64(fg)>>(uint(aj)%64)) | dN<<(uint(G)%64))
	a1 = a0 + -13927
	e = 32
	ak = int64(uint64(a1) >> (uint(e) % 64))
	dO = W | 281474976710656
	dP = dO << (uint(G) % 64)
	al = int64(uint64(dP) >> (uint(e) % 64))
	dQ = ak * al
	a2 = p << (uint(G) % 64)
	am = int64(uint64(a2) >> (uint(e) % 64))
	fh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	dR = -1
	dS = fh<<(uint(G)%64) | int64(uint64(dL)>>(uint(aj)%64)) + int64(uint64(dN)>>(uint(aj)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(a0) < uint64(dM))) + base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(a0))) + dR
	an = int64(uint64(dS) >> (uint(e) % 64))
	a3 = dQ + am*an
	a4 = 4294967295
	ao = dS & a4
	dT = int64(uint64(p) >> (uint(aj) % 64))
	ap = (dT | W<<(uint(G)%64)) & a4
	a5 = a3 + ao*ap
	dU = ao * al
	a6 = dU + ap*an
	a7 = a5 + a6<<(uint(e)%64)
	aq = a1 & a4
	dV = aq * ap
	a8 = dV + ak*am
	ar = a2 & 4294967294
	a9 = a8 + ao*ar
	ba = a7 + (base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(dV))) + base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(a8))))
	dW = aq * al
	bb = dW + ar*an
	bc = bb + ak*ap
	bd = bc + ao*am
	be = ba + (int64(uint64(bd)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(bb) < uint64(dW)))+base.I64_extend_i32_u(base.B2i32(uint64(bc) < uint64(bb)))+base.I64_extend_i32_u(base.B2i32(uint64(bd) < uint64(bc))))<<(uint(e)%64))
	dX = ak * ar
	bf = dX + aq*am
	bg = a9 + (int64(uint64(bf)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(bf) < uint64(dX)))<<(uint(e)%64))
	bh = bg + bd<<(uint(e)%64)
	bi = be + (base.I64_extend_i32_u(base.B2i32(uint64(bg) < uint64(a9))) + base.I64_extend_i32_u(base.B2i32(uint64(bh) < uint64(bg))))
	dY = bf << (uint(e) % 64)
	dZ = base.I64_extend_i32_u(base.B2i32(uint64(dY+aq*ar) < uint64(dY))) ^ dR
	if bh == dZ {
		goto k
	}
	bT = base.B2i32(uint64(dZ) < uint64(bh))
l:
	as = bi + base.I64_extend_i32_u(bT)
	H = base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(dQ))) + base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(a3))) + an*al + (base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(dU)))<<(uint(e)%64) | int64(uint64(a6)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a5))) + base.I64_extend_i32_u(base.B2i32(uint64(ba) < uint64(a7))) + base.I64_extend_i32_u(base.B2i32(uint64(be) < uint64(ba))) + base.I64_extend_i32_u(base.B2i32(uint64(bi) < uint64(be))) + base.I64_extend_i32_u(base.B2i32(uint64(as) < uint64(bi)))
	if 562949953421311 < uint64(H) {
		goto m
	}
	bU = b + 80
	bV = base.B2i32(uint64(H) < 281474976710656)
	d0 = base.I64_extend_i32_u(bV)
	at = as << (uint(d0) % 64)
	d1 = H<<(uint(d0)%64) | int64(uint64(int64(uint64(as)>>1))>>(uint(base.I64_extend_i32_u(bV^63))%64))
	I = 32
	d2 = int64(uint64(c) >> (uint(I) % 64))
	d3 = int64(uint64(at) >> (uint(I) % 64))
	au = 4294967295
	d4 = c & au
	d5 = at & au
	d6 = d4 * d5
	d7 = int64(uint64(d6)>>(uint(I)%64)) + d4*d3
	d8 = d7&au + d2*d5
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = l*at + d1*c + d2*d3 + int64(uint64(d7)>>(uint(I)%64)) + int64(uint64(d8)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(bU))) = d8<<(uint(I)%64) | d6&au
	if uint64(H) < 281474976710656 {
		goto n
	}
	bW = bS
o:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ea = 0
	bj = ea - d9
	K = d1
	em = p<<49 - fi - base.I64_extend_i32_u(base.B2i32(d9 != ea))
	ax = at
	i = bW + -1
	bk = dP | dT
	Q = a2
p:
	if i < 32767 {
		goto q
	}
	g = 0
	h = n | 9223090561878065152
	goto a
j:
	o = l4 & 9223372036854775807
	b9 = 9223090561878065152
	if o == b9 {
		goto r
	}
	bC = base.B2i32(uint64(o) < uint64(b9))
s:
	if bC != 0 {
		goto t
	}
	g = l3
	h = l4 | 140737488355328
	goto a
h:
	bB = base.B2i32(l1 == 0)
	goto i
t:
	if l1|(P^9223090561878065152) != 0 {
		goto u
	}
	if base.B2i32(l3|(o^9223090561878065152) == 0) == 0 {
		goto v
	}
	g = 0
	h = 9223231299366420480
	goto a
r:
	bC = base.B2i32(l3 == 0)
	goto s
u:
	if l3|(o^9223090561878065152) != 0 {
		goto w
	}
	g = 0
	h = n
	goto a
v:
	g = 0
	h = n | 9223090561878065152
	goto a
w:
	if l1|P != 0 {
		goto x
	}
	if l3|o == 0 {
		goto y
	}
	ca = n
z:
	g = 0
	h = ca
	goto a
x:
	if l3|o != 0 {
		goto A
	}
	g = 0
	h = n | 9223090561878065152
	goto a
y:
	ca = 9223231299366420480
	goto z
A:
	if 281474976710655 < uint64(P) {
		aI = l1
		aJ = k
		aD = 0
		goto B
	}
	bD = b + 320
	eW = base.B2i32(k == 0)
	if k == 0 {
		goto C
	}
	cb = k
D:
	if k == 0 {
		goto E
	}
	cc = 0
F:
	aC = base.I32_wrap_i64(base.I64_clz(cb) + cc)
	T = aC + -15
	if T&64 == 0 {
		goto G
	}
	aG = 0
	aH = l1 << (uint(base.I64_extend_i32_u(aC+-79)) % 64)
c:
	*(*int64)(unsafe.Add(a, uint32(bD))) = aG
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = aH
	eY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	aI = eZ
	aJ = eY
	aD = 16 - aC
B:
	if 281474976710655 < uint64(o) {
		p = aI
		c = l3
		aM = j
		W = aJ
		aF = aD
		goto b
	}
	bE = b + 304
	eX = base.B2i32(j == 0)
	if j == 0 {
		goto H
	}
	ce = j
I:
	if j == 0 {
		goto J
	}
	cf = 0
K:
	aE = base.I32_wrap_i64(base.I64_clz(ce) + cf)
	U = aE + -15
	if U&64 == 0 {
		goto L
	}
	aK = 0
	aL = l3 << (uint(base.I64_extend_i32_u(aE+-79)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(bE))) = aK
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = aL
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	p = aI
	c = e1
	aM = e0
	W = aJ
	aF = aE + aD + -16
	goto b
C:
	cb = l1
	goto D
E:
	cc = 64
	goto F
G:
	if T == 0 {
		aG = l1
		aH = k
		goto c
	}
	cd = base.I64_extend_i32_u(T)
	aG = l1 << (uint(cd) % 64)
	aH = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-T))%64)) | k<<(uint(cd)%64)
	goto c
H:
	ce = l3
	goto I
J:
	cf = 64
	goto K
L:
	if U == 0 {
		aK = l3
		aL = j
		goto d
	}
	cg = base.I64_extend_i32_u(U)
	aK = l3 << (uint(cg) % 64)
	aL = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-U))%64)) | j<<(uint(cg)%64)
	goto d
m:
	bX = b + 96
	eb = 1
	av = int64(uint64(as)>>(uint(eb)%64)) | H<<63
	ec = int64(uint64(H) >> (uint(eb) % 64))
	J = 32
	ed = int64(uint64(c) >> (uint(J) % 64))
	ee = int64(uint64(av) >> (uint(J) % 64))
	aw = 4294967295
	ef = c & aw
	eg = av & aw
	eh = ef * eg
	ei = int64(uint64(eh)>>(uint(J)%64)) + ef*ee
	ej = ei&aw + ed*eg
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = l*av + ec*c + ed*ee + int64(uint64(ei)>>(uint(J)%64)) + int64(uint64(ej)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bX))) = ej<<(uint(J)%64) | eh&aw
	fj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+96))
	el = 0
	bj = el - ek
	K = ec
	em = p<<48 - fj - base.I64_extend_i32_u(base.B2i32(ek != el))
	ax = av
	i = bS
	bk = dO
	Q = p
	goto p
k:
	bT = 0
	goto l
n:
	bW = bR + 16382
	goto o
q:
	if i < 1 {
		goto M
	}
	en = 1
	eC = em<<(uint(en)%64) | int64(uint64(bj)>>63)
	eD = bj << (uint(en) % 64)
	eE = base.I64_extend_i32_u(i)<<48 | K&281474976710655
	aA = ax
N:
	b2 = b + 16
	bp = 3
	bq = 0
	R = 32
	eF = int64(uint64(c) >> (uint(R) % 64))
	br = 4294967295
	eG = c & br
	eH = bp * eG
	eI = int64(uint64(eH)>>(uint(R)%64)) + bp*eF
	eJ = eI&br + bq*eG
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = bq*c + l*bp + bq*eF + int64(uint64(eI)>>(uint(R)%64)) + int64(uint64(eJ)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(b2))) = eJ<<(uint(R)%64) | eH&br
	bs = 5
	bt = 0
	S = 32
	eK = int64(uint64(c) >> (uint(S) % 64))
	bu = 4294967295
	eL = c & bu
	eM = bs * eL
	eN = int64(uint64(eM)>>(uint(S)%64)) + bs*eK
	eO = eN&bu + bt*eL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt*c + l*bs + bt*eK + int64(uint64(eN)>>(uint(S)%64)) + int64(uint64(eO)>>(uint(S)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eO<<(uint(S)%64) | eM&bu
	eP = aA & 1
	aB = eP + eD
	N = eC + base.I64_extend_i32_u(base.B2i32(uint64(aB) < uint64(eP)))
	if N == l {
		goto O
	}
	b3 = base.B2i32(uint64(l) < uint64(N))
P:
	bv = aA + base.I64_extend_i32_u(b3)
	eQ = eE + base.I64_extend_i32_u(base.B2i32(uint64(bv) < uint64(aA)))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if N == eR {
		goto Q
	}
	b4 = base.B2i32(uint64(eR) < uint64(N))
R:
	bw = bv + base.I64_extend_i32_u(base.B2i32(uint64(eQ) < 9223090561878065152)&b4)
	eS = eQ + base.I64_extend_i32_u(base.B2i32(uint64(bw) < uint64(bv)))
	fn = *(*int64)(unsafe.Add(a, uint32(b)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if N == eT {
		goto S
	}
	b5 = base.B2i32(uint64(eT) < uint64(N))
T:
	eU = bw + base.I64_extend_i32_u(base.B2i32(uint64(eS) < 9223090561878065152)&b5)
	g = eU
	h = eS + base.I64_extend_i32_u(base.B2i32(uint64(eU) < uint64(bw))) | n
	goto a
M:
	if !(-113 < i) {
		g = 0
		h = n
		goto a
	}
	bY = 64
	bZ = b + bY
	O = 1 - i
	if O&bY == 0 {
		goto U
	}
	bl = int64(uint64(K) >> (uint(base.I64_extend_i32_u(O+-64)) % 64))
	bm = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bZ))) = bl
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = bm
	b0 = b + 48
	V = i + 112
	if V&64 == 0 {
		goto V
	}
	bn = 0
	bo = Q << (uint(base.I64_extend_i32_u(i+48)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(b0))) = bn
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = bo
	b1 = b + 32
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	L = 32
	er = int64(uint64(ay) >> (uint(L) % 64))
	es = int64(uint64(c) >> (uint(L) % 64))
	az = 4294967295
	et = ay & az
	eu = c & az
	ev = et * eu
	ew = int64(uint64(ev)>>(uint(L)%64)) + et*es
	ex = ew&az + er*eu
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = eq*c + l*ay + er*es + int64(uint64(ew)>>(uint(L)%64)) + int64(uint64(ex)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(b1))) = ex<<(uint(L)%64) | ev&az
	fk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ey = 1
	ez = *(*int64)(unsafe.Add(a, uint32(b)+32))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	eB = ez << (uint(ey) % 64)
	eC = fk - (fl<<(uint(ey)%64) | int64(uint64(ez)>>63)) - base.I64_extend_i32_u(base.B2i32(uint64(eA) < uint64(eB)))
	eD = eA - eB
	eE = eq
	aA = ay
	goto N
U:
	if O == 0 {
		bl = ax
		bm = K
		goto e
	}
	eo = base.I64_extend_i32_u(O)
	bl = K<<(uint(base.I64_extend_i32_u(64-O))%64) | int64(uint64(ax)>>(uint(eo)%64))
	bm = int64(uint64(K) >> (uint(eo) % 64))
	goto e
V:
	if V == 0 {
		bn = Q
		bo = bk
		goto f
	}
	ep = base.I64_extend_i32_u(V)
	bn = Q << (uint(ep) % 64)
	bo = int64(uint64(Q)>>(uint(base.I64_extend_i32_u(64-V))%64)) | bk<<(uint(ep)%64)
	goto f
O:
	b3 = base.B2i32(uint64(c) < uint64(aB))
	goto P
Q:
	b4 = base.B2i32(uint64(fm) < uint64(aB))
	goto R
S:
	b5 = base.B2i32(uint64(fn) < uint64(aB))
	goto T
}
