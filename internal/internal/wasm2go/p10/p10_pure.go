package p10

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p9"
	"math"
	"unsafe"
)

func Fn161(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ft, e, U, cr, cs, fu, ct, cu, bv, cv, cw, fv, fw, fx, fy, cx int32
	var fz, fA, g, fB, bw, bx, fC, fD, V, cy, cz, cA, cB, by, cC, cD int32
	var E, cE, cF, az, aA, c, bz, cG, aB, W, fE, bA, bB, bC, u, bD int32
	var aC, cH, bE, cI, X, F, cJ, cK, Y, cL, cM, bF, bG, cN, bH, aD int32
	var A, v, N, h, fF, cO, cP, cQ, cR, aE, aF, bI, cS, bJ, aG, aH int32
	var bK, cT, aI, Z, cU, O, aJ, cV, cW, bL, aK, cX, cY, aa, bM, cZ int32
	var fG, ab, c0, bN, c1, fH, bO, aL, fI, aM, aN, c2, c3, aO, ac, bP int32
	var bQ, fJ, aP, c4, bR, aQ, P, c5, fK, c6, c7, c8, c9, da, bS, fL int32
	var fM, aR, aS, G, aT, H, bT, I, db, fN, fO, fP, dc, dd, fQ, fR int32
	var fS, aU, ad, ae, de, fT, fU, fV, af, df, ag, J, ah, fW, fX, fY int32
	var dg, dh, bU, di, dj, fZ, f0, ai, f1, f2, f, f3, dk, dl, aj, dm int32
	var dn, do, dp, dq, dr, ds, f4, f5, f6, dt, w, q, r, K, aV, f7 int32
	var f8, du, dv, ak, dw, dx, dy, dz, dA, dB, dC, al, i, bV, f9, dD int32
	var aW, dE, bW, dF, dG, dH, bX, bY, ga, dI, bZ, dJ, aX, b0, dK, dL int32
	var gb, aY, aZ, gc, a0, gd, a1, b1, dM, dN, dO, dP, ge, a2, b2, gf int32
	var a3, dQ, gg, gh, gi, gj, dR, dS, gk, dT, am, gl, dU, gm, gn, dV int32
	var dW, gp, gq, dX, dY, d, s, l, b3, t, gr, dZ, a4, d0, b4, d1 int32
	var d2, d3, b5, b6, gs, d4, b7, d5, a5, b8, d6, d7, gt, a6, a7, gu int32
	var a8, gv, a9, b9, d8, d9, ea, eb, gw, ba, ca, gx, B, gy, ec, ed int32
	var an, ee, ef, eg, eh, bb, C, gz, gA, gB, ei, ej, ao, ek, el, em int32
	var en, eo, ap, o, ep, eq, gC, gD, er, gE, gF, Q, gG, gH, es, et int32
	var aq, eu, ev, ew, ex, cb, R, S, cc, gI, gJ, gK, gL, ey, gM, gN int32
	var gO, gP, gQ, ez, eA, eB, bc, bd, eC, be, ar, gR, gS, eD, eE, as int32
	var eF, eG, eH, eI, cd, ce, eJ, gT, bf, bg, cf, bh, bi, cg, eK, gU int32
	var gV, ch, ci, cj, ck, gW, eL, eM, eN, eO, eP, eQ, eR, bj, bk, bl int32
	var x, y, n, j, z, k, eS, eT, gX, eU, eV, gY, eW, eX, gZ, D int32
	var p, L, eY, eZ, g0, e0, at int32
	var cl, cm, e1, e2, e3, e4, e5, e6, g1, g2, e7, e8, e9, fa, g3, g4 int64
	var fb, fc, fd, fe, g5, g6, ff, fg, fh, fi, g7, g8, fj int64
	var g9, bm, fk, ha, T, fl, hb, bn, hc, fm, hd, bo, he, fn, au, av float64
	var bp, fo, fp, bq, hf, aw, hg, fq, br, cn, bs, bt, fr, co, ax, fs float64
	var ay, hh, hi, cp, bu, cq float64
	_, _ = fE, gD
	ft = m.G0
	e = ft - 16
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if U == 0 {
		goto ad
	}
	cr = U + -4
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = int32(1) << (uint(cs) % 32)
	m.StepsLeft = b - 1
	Fn150(m, cr)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	if U != fu {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
ad:
	*(*float64)(unsafe.Add(a, uint32(e))) = l0
	cl = base.I64_reinterpret_f64(l0)
	ct = base.I32_wrap_i64(int64(uint64(cl) >> 32))
	if -1 < cl {
		bv = ct
		cv = 0
		goto af
	}
	cu = ct & 2147483647
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cu
	bv = cu
	cv = 1
af:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cv)
	cw = 2146435072
	if bv&cw != cw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9999
	if bv&1048575|base.I32_wrap_i64(cl) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	fv = Fn162(m, 8389858, l5, 8)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	at = fv
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return at
ag:
	g9 = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(g9, float64(0)) != 0 {
		goto ai
	}
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = cx
	m.StepsLeft = b - 1
	fz = Fn162(m, 8556007, l5, cx)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	at = fz
	goto e
ah:
	m.StepsLeft = b - 1
	fx = Fn162(m, 8526771, l5, 3)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy == 0 {
		at = fx
		goto e
	}
a:
	m.StepsLeft = b
	return 0
ai:
	m.StepsLeft = b - 1
	g = Fn146(m, e, e+8, e+12)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = int32(uint32(bw)>>20) & 2047
	if bx == 0 {
		goto aj
	}
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	by = bx + -1023
	e1 = cm&4503599627370495 | 4607182418800017408
	cC = base.I32_wrap_i64(int64(uint64(cm) >> 32))
	cD = base.I32_wrap_i64(cm)
ak:
	bm = base.F64_add(base.F64_mul(base.F64_convert_i32_s(by), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(e1), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	E = base.I32_trunc_sat_f64_s(bm) - base.F64_lt(bm, float64(0))&base.F64_ne(bm, base.F64_trunc(bm))
	if 22 < uint32(E) {
		az = cC
		aA = cD
		c = E
		goto y
	}
	fk = *(*float64)(unsafe.Add(a, uint32(e)))
	e2 = base.I64_reinterpret_f64(fk)
	cE = base.I32_wrap_i64(int64(uint64(e2) >> 32))
	cF = base.I32_wrap_i64(e2)
	ha = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[1])))
	if base.F64_lt(fk, ha) != 0 {
		goto al
	}
	az = cE
	aA = cF
	c = E
y:
	bz = 0
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = -1
	W = cG + (by ^ aB)
	fE = base.B2i32(aB < W)
	if aB < W {
		goto am
	}
	bA = bz - W
an:
	if aB < W {
		goto ao
	}
	bB = 0
ap:
	if c < 0 {
		goto aq
	}
	bC = c
	u = bA
	bD = bB + c
	aC = 0
ar:
	cH = 0
	bE = 1
	cI = -1
	if 9 < uint32(l1) {
		goto as
	}
	X = l1
at:
	if uint32(X) < 6 {
		goto au
	}
	F = X + -4
av:
	switch F {
	default:
		bH = 18
		aD = cH
		A = bE
		v = cI
		N = cI
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		cJ = bE
		goto z
	case 5:
		cL = bE
		goto A
	}
B:
	m.StepsLeft = b - 1
	h = Fn163(m, bH)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if 5 < uint32(X) {
		aM = az
		aN = aA
		goto l
	}
	if 14 < uint32(v) {
		aM = az
		aN = aA
		goto l
	}
	T = *(*float64)(unsafe.Add(a, uint32(e)))
	if c < 1 {
		goto ay
	}
	cO = int32(uint32(c) >> 4)
	cP = 3
	if c&256 != 0 {
		goto az
	}
	cQ = 2
	cR = cO
	fl = T
aA:
	hb = *(*float64)(unsafe.Add(a, uint32(c&15<<(uint(cP)%32))+uint32(_consts[1])))
	bn = hb
	aE = cQ
	aF = cR
	bI = 8581600
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 0 {
		goto aC
	}
	if aF&1 == 0 {
		fm = bn
		cS = aE
		goto aD
	}
	hc = *(*float64)(unsafe.Add(a, uint32(bI)))
	fm = base.F64_mul(bn, hc)
	cS = aE + 1
aD:
	bn = fm
	aE = cS
	aF = int32(uint32(aF) >> 1)
	bI = bI + 8
	goto aB
aj:
	fC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = fC + fD
	if V < -1041 {
		goto aE
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = int32(int64(int32(uint32(cy)>>(uint(V+1042)%32))) | int64(bw<<(uint(-1010-V)%32)))
	cB = cy
aF:
	by = V + -1
	e1 = base.I64_reinterpret_f64(base.F64_convert_i32_u(cA)) + -139611588448485376
	cC = bw
	cD = cB
	goto ak
aE:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = cz << (uint(-1042-V) % 32)
	cB = cz
	goto aF
al:
	az = cE
	aA = cF
	c = E + -1
	goto y
am:
	bA = bz
	goto an
ao:
	bB = W
	goto ap
aq:
	bC = bz
	u = bA - c
	bD = bB
	aC = 0 - c
	goto ar
A:
	cM = c + l2
	bF = 1
	bG = cM + bF
	if bF < bG {
		goto aG
	}
	cN = bF
aH:
	bH = cN
	aD = l2
	A = cL
	v = bG
	N = cM
	goto B
ax:
	cL = 0
	goto A
z:
	cK = 1
	if cK < l2 {
		goto aI
	}
	Y = cK
aJ:
	bH = Y
	aD = Y
	A = cJ
	v = Y
	N = Y
	goto B
aw:
	cJ = 0
	goto z
as:
	X = cH
	goto at
au:
	F = X
	goto av
aI:
	Y = l2
	goto aJ
aG:
	cN = bG
	goto aH
c:
	if p == 0 {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eY < 8 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn7238(m, p)
	a = m.M
	b = m.StepsLeft
aL:
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(e0)
	*(*int32)(unsafe.Add(a, uint32(l3))) = L + 1
	if l5 == e0 {
		at = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	at = h
	goto e
b:
	if n == 0 {
		goto D
	}
	eS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eS < 8 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn7238(m, n)
	a = m.M
	b = m.StepsLeft
aN:
	if j == 0 {
		D = x
		p = y
		L = z
		goto c
	}
	if k == 0 {
		goto m
	}
	if k == j {
		goto m
	}
	if k == 0 {
		goto E
	}
	eU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eU < 8 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn7238(m, k)
	a = m.M
	b = m.StepsLeft
m:
	if j == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eW < 8 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn7238(m, j)
	a = m.M
	b = m.StepsLeft
aQ:
	D = x
	p = y
	L = z
	goto c
f:
	x = h
	y = bj
	n = bk
	j = bl
	z = aD ^ -1
	k = 0
	goto b
G:
	bj = g
	bk = 0
	bl = eR
	goto f
H:
	x = eM
	y = eN
	n = eO
	j = eP
	z = eQ
	k = 0
	goto b
n:
	gW = 49
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gW)
	eL = 1
	eM = h + eL
	eN = ch
	eO = ci
	eP = cj
	eQ = ck + eL
	goto H
o:
	if 0 < K {
		goto aR
	}
	switch F + -3 {
	case 0, 2:
		goto aS
	default:
	}
aR:
	if A != 0 {
		goto aT
	}
	dB = 1
	if dB < K {
		goto aU
	}
	dC = dB
aV:
	al = h
	i = w
	bV = dC + -1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if f9 < dD {
		a3 = 0
		goto g
	}
	aW = dD + -1
	dE = aW << 2
	bW = 20
	dF = dE + bW
	dG = i + dF
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bX = f + bW
	bY = bX + dE
	ga = *(*int32)(unsafe.Add(a, uint32(bY)))
	dI = ga + 1
	bZ = base.I32_div_u_s(dH, dI)
	dJ = i + bW
	if uint32(dH) < uint32(dI) {
		a0 = aW
		goto p
	}
	e4 = 0
	aX = dJ
	b0 = bX
	e5 = e4
	e6 = e4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(b0))))
	e7 = g2*base.I64_extend_i32_u(bZ) + e6
	e8 = g1 - (e5 + e7&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(aX))) = uint32(e8)
	dK = 4
	e9 = 32
	dL = b0 + dK
	if uint32(dL) <= uint32(bY) {
		aX = aX + dK
		b0 = dL
		e5 = int64(uint64(e8)>>(uint(e9)%64)) & 1
		e6 = int64(uint64(e7) >> (uint(e9) % 64))
		goto aX
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dG)))
	if gb != 0 {
		a0 = aW
		goto p
	}
	aY = aW
	aZ = dF
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ < 25 {
		goto I
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i+aZ+-4)))
	if gc != 0 {
		goto I
	}
	aY = aY + -1
	aZ = aZ + -4
	goto aY
J:
	w = ai
	q = ad
	r = c
	K = v
	goto o
K:
	D = dt
	p = g
	L = aJ
	goto c
aZ:
	dt = aa + 1
	goto K
a0:
	D = ac + 1
	p = g
	L = c
	goto c
L:
	if A != 0 {
		goto a1
	}
	aR = 0
	aS = u
	G = bD
a2:
	if u < 1 {
		H = aS
		bT = u
		I = G
		goto M
	}
	if G < 1 {
		H = aS
		bT = u
		I = G
		goto M
	}
	if uint32(u) < uint32(G) {
		goto a3
	}
	aT = G
a4:
	H = aS - aT
	bT = u - aT
	I = G - aT
M:
	if aC != 0 {
		goto a5
	}
	aU = g
	ad = aR
N:
	ae = 1
	m.StepsLeft = b - 1
	de = Fn147(m, ae)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if bC < 1 {
		af = de
		goto a6
	}
	m.StepsLeft = b - 1
	fU = Fn148(m, de, bC)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	af = fU
a6:
	if base.B2i32(1 < F)&base.B2i32(A == 0) != 0 {
		ag = H
		J = I
		ah = ae
		goto h
	}
	if aN != 0 {
		ag = H
		J = I
		ah = ae
		goto h
	}
	if aM&1048575 != 0 {
		ag = H
		J = I
		ah = ae
		goto h
	}
	if aM&2145386496 == 0 {
		ag = H
		J = I
		ah = ae
		goto h
	}
	df = 1
	ag = H + df
	J = I + df
	ah = 0
h:
	fW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(af+16+fW<<2)))
	m.StepsLeft = b - 1
	fY = Fn159(m, fX)
	a = m.M
	b = m.StepsLeft
	dg = 0
	if dg < J {
		goto a7
	}
	dh = dg
a8:
	bU = (fY - dh + 28) & 31
	di = bU + J
	dj = bU + ag
	if dj < 1 {
		ai = aU
		goto a9
	}
	m.StepsLeft = b - 1
	fZ = Fn151(m, aU, dj)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ai = fZ
a9:
	if di < 1 {
		f = af
		goto ba
	}
	m.StepsLeft = b - 1
	f1 = Fn151(m, af, di)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f = f1
ba:
	if uint32(E) < 23 {
		goto J
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dl = f3 - dk
	if dl != 0 {
		dp = dl
		goto O
	}
	aj = dk<<2 + 16
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ai+aj)))
	dn = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	if dm == dn {
		goto bc
	}
	if uint32(dm) < uint32(dn) {
		goto bd
	}
	do = 1
be:
	dq = do
bf:
	if -1 < dq {
		goto J
	}
	dr = c + -1
	m.StepsLeft = b - 1
	ds = Fn145(m, ai, 10, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if A == 0 {
		w = ds
		q = ad
		r = dr
		K = N
		goto o
	}
	m.StepsLeft = b - 1
	f5 = Fn145(m, ad, 10, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	w = ds
	q = f5
	r = dr
	K = N
	goto o
q:
	P = bR + -1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c5 != 57 {
		goto bh
	}
	if P != h {
		P = P + -1
		goto bg
	}
	fK = 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fK)
	c7 = h + 1
	c8 = h
	c9 = 49
	da = aQ + 1
bi:
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c9)
	D = c7
	p = g
	L = da
	goto c
P:
	bR = c4
	aQ = aJ
	goto q
bj:
	*(*float64)(unsafe.Add(a, uint32(e))) = bt
	c4 = aa + 1
	goto P
l:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 14 < c {
		goto L
	}
	if c2 < 0 {
		goto L
	}
	ay = *(*float64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[1])))
	if -1 < aD {
		goto bk
	}
	if v < 1 {
		goto bl
	}
bk:
	hh = *(*float64)(unsafe.Add(a, uint32(e)))
	cp = hh
	ac = h
	bP = v + -1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = base.I32_trunc_sat_f64_s(base.F64_div(cp, ay))
	fJ = bQ + 48
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fJ)
	bu = base.F64_sub(cp, base.F64_mul(ay, base.F64_convert_i32_s(bQ)))
	if base.F64_eq(bu, float64(0)) != 0 {
		goto a0
	}
	if bP == 0 {
		goto bn
	}
	cp = base.F64_mul(bu, float64(10))
	ac = ac + 1
	bP = bP + -1
	goto bm
r:
	if uint32(E) < 23 {
		goto s
	}
	if base.F64_lt(au, float64(1)) == 0 {
		goto s
	}
	if v < 1 {
		goto s
	}
	if N < 1 {
		goto i
	}
	av = base.F64_mul(au, float64(10))
	cU = aI + 1
	O = N
	aJ = c + -1
bo:
	bp = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(av, base.F64_convert_i32_s(cU)), float64(7))) + -234187180623265792)
	if O != 0 {
		goto bp
	}
	cV = 0
	fo = base.F64_add(av, float64(-5))
	if base.F64_gt(fo, bp) == cV {
		goto bq
	}
	ch = g
	ci = 0
	cj = cV
	ck = aJ
	goto n
aC:
	au = base.F64_div(fl, bn)
	aI = aE
	Z = 0
	goto r
ay:
	if c != 0 {
		goto br
	}
	au = T
	aI = 2
	Z = 0
	goto r
az:
	cQ = cP
	cR = cO & 15
	fl = base.F64_div(T, float64(1e+256))
	goto aA
br:
	bJ = 0 - c
	hd = *(*float64)(unsafe.Add(a, uint32(bJ&15<<3)+uint32(_consts[1])))
	bo = base.F64_mul(T, hd)
	aG = 2
	aH = int32(uint32(bJ) >> 4)
	bK = 8581600
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		au = bo
		aI = aG
		Z = bJ
		goto r
	}
	if aH&1 == 0 {
		fn = bo
		cT = aG
		goto bt
	}
	he = *(*float64)(unsafe.Add(a, uint32(bK)))
	fn = base.F64_mul(he, bo)
	cT = aG + 1
bt:
	bo = fn
	aG = cT
	aH = int32(uint32(aH) >> 1)
	bK = bK + 8
	goto bs
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = T
	e3 = base.I64_reinterpret_f64(T)
	aM = base.I32_wrap_i64(int64(uint64(e3) >> 32))
	aN = base.I32_wrap_i64(e3)
	goto l
s:
	av = au
	cU = aI
	O = v
	aJ = c
	goto bo
bp:
	fp = *(*float64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[2])))
	if A != 0 {
		goto bu
	}
	co = av
	ab = 1
	c0 = O
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = h + ab
	c1 = base.I32_trunc_sat_f64_s(co)
	fH = c1 + 48
	*(*uint8)(unsafe.Add(a, uint32(bN+-1))) = uint8(fH)
	ax = base.F64_sub(co, base.F64_convert_i32_s(c1))
	if base.F64_ne(ax, float64(0)) != 0 {
		goto bw
	}
	bO = ab
bx:
	if ab == bO {
		goto by
	}
	co = base.F64_mul(ax, float64(10))
	ab = ab + 1
	c0 = bO
	goto bv
bq:
	cW = 0
	if base.F64_lt(fo, base.F64_neg(bp)) == cW {
		goto i
	}
	eR = cW
	goto G
bu:
	bq = base.F64_sub(base.F64_div(float64(0.5), fp), bp)
	if -1 < c {
		br = bq
		goto j
	}
	if Z < 307 {
		br = bq
		goto j
	}
	hf = *(*float64)(unsafe.Add(a, uint32(Z&15<<3)+uint32(_consts[1])))
	bL = 8581600
	aK = int32(uint32(Z+-256) >> 4)
	aw = base.F64_mul(hf, float64(2.495031511498295e-68))
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		goto bA
	}
	if aK&1 == 0 {
		fq = aw
		goto bB
	}
	hg = *(*float64)(unsafe.Add(a, uint32(bL)))
	fq = base.F64_mul(aw, hg)
bB:
	bL = bL + 8
	aK = int32(uint32(aK) >> 1)
	aw = fq
	goto bz
j:
	cX = 1
	if cX < O {
		goto bC
	}
	cY = cX
bD:
	cn = av
	aa = h
	bM = cY + -1
	bs = br
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = base.I32_trunc_sat_f64_s(cn)
	fG = cZ + 48
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(fG)
	bt = base.F64_sub(cn, base.F64_convert_i32_s(cZ))
	if base.F64_lt(base.F64_sub(float64(1), bt), bs) != 0 {
		goto bj
	}
	if base.F64_lt(bt, bs) != 0 {
		goto aZ
	}
	if bM == 0 {
		goto i
	}
	fr = float64(10)
	cn = base.F64_mul(bt, fr)
	aa = aa + 1
	bM = bM + -1
	bs = base.F64_mul(bs, fr)
	goto bE
bA:
	if base.F64_lt(bq, aw) == 0 {
		br = bq
		goto j
	}
	br = aw
	goto j
bC:
	cY = O
	goto bD
by:
	*(*float64)(unsafe.Add(a, uint32(e))) = ax
	fs = base.F64_mul(fp, bp)
	if base.F64_gt(ax, base.F64_add(fs, float64(0.5))) != 0 {
		c4 = bN
		goto P
	}
	if base.F64_lt(ax, base.F64_sub(float64(0.5), fs)) == 0 {
		goto i
	}
	aL = bN + -1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if fI == 48 {
		aL = aL + -1
		goto bF
	}
	dt = aL + 1
	goto K
bw:
	bO = c0
	goto bx
bl:
	c3 = 0
	if v < c3 {
		eR = c3
		goto G
	}
	aO = 0
	hi = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_le(hi, base.F64_mul(ay, float64(5))) != 0 {
		bj = g
		bk = aO
		bl = aO
		goto f
	}
	ch = g
	ci = aO
	cj = aO
	ck = c
	goto n
bn:
	cq = base.F64_add(bu, bu)
	*(*float64)(unsafe.Add(a, uint32(e))) = cq
	aP = ac + 1
	if base.F64_gt(cq, ay) != 0 {
		bR = aP
		aQ = c
		goto q
	}
	if bQ&1 == 0 {
		D = aP
		p = g
		L = c
		goto c
	}
	if base.F64_eq(cq, ay) != 0 {
		bR = aP
		aQ = c
		goto q
	}
	D = aP
	p = g
	L = c
	goto c
bh:
	c6 = 1
	c7 = P + c6
	c8 = P
	c9 = c5 + c6
	da = aQ
	goto bi
a1:
	if bx != 0 {
		goto bG
	}
	bS = c2 + 1075
bH:
	m.StepsLeft = b - 1
	fL = Fn147(m, 1)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	aR = fL
	aS = bS + u
	G = bS + bD
	goto a2
bG:
	bS = 54 - cG
	goto bH
a3:
	aT = u
	goto a4
a5:
	if A == 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	db = Fn148(m, aR, aC)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fO = Fn149(m, db, g)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if g == 0 {
		goto Q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dc < 8 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn7238(m, g)
	a = m.M
	b = m.StepsLeft
bK:
	aU = fO
	ad = db
	goto N
bI:
	m.StepsLeft = b - 1
	fR = Fn148(m, g, aC)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	aU = fR
	ad = aR
	goto N
Q:
	goto bK
bJ:
	dd = dc << 2
	fQ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(g))) = fQ
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3]))) = g
	goto Q
a7:
	dh = J
	goto a8
O:
	dq = dp
	goto bf
bL:
	dp = 0
	goto O
bc:
	if 24 < aj+4 {
		aj = aj + -4
		goto bb
	}
	goto bL
bd:
	do = -1
	goto be
aS:
	if K < 0 {
		bj = w
		bk = f
		bl = q
		goto f
	}
	m.StepsLeft = b - 1
	aV = Fn145(m, f, 5, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	du = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	dv = f8 - du
	if dv != 0 {
		dz = dv
		goto R
	}
	ak = du<<2 + 16
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w+ak)))
	dx = *(*int32)(unsafe.Add(a, uint32(aV+ak)))
	if dw == dx {
		goto bN
	}
	if uint32(dw) < uint32(dx) {
		goto bO
	}
	dy = 1
bP:
	dA = dy
bQ:
	if 0 < dA {
		ch = w
		ci = aV
		cj = q
		ck = r
		goto n
	}
	bj = w
	bk = aV
	bl = q
	goto f
R:
	dA = dz
	goto bQ
bR:
	dz = 0
	goto R
bN:
	if 24 < ak+4 {
		ak = ak + -4
		goto bM
	}
	goto bR
bO:
	dy = -1
	goto bP
t:
	bi = cf
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = bi + -1
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if eK != 57 {
		goto bT
	}
	if cg != h {
		bi = cg
		goto bS
	}
	gU = 49
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gU)
	x = h + 1
	y = bf
	n = f
	j = bg
	z = r + 1
	k = bh
	goto b
S:
	m.StepsLeft = b - 1
	ar = Fn151(m, eB, 1)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eE = gS - eD
	if eE != 0 {
		eI = eE
		goto T
	}
	as = eD<<2 + 16
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ar+as)))
	eG = *(*int32)(unsafe.Add(a, uint32(f+as)))
	if eF == eG {
		goto bV
	}
	if uint32(eF) < uint32(eG) {
		goto bW
	}
	eH = 1
bX:
	cd = eH
bY:
	if 0 < cd {
		bf = ar
		bg = bc
		cf = bd
		bh = be
		goto t
	}
	if cd != 0 {
		goto bZ
	}
	if eC&1 != 0 {
		bf = ar
		bg = bc
		cf = bd
		bh = be
		goto t
	}
bZ:
	ce = bd + 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = ce + -1
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ce+-2))))
	if gT == 48 {
		ce = eJ
		goto b0
	}
	x = eJ
	y = ar
	n = f
	j = bc
	z = r
	k = be
	goto b
aT:
	dR = bU + bT
	if 1 <= dR {
		goto b1
	}
	dT = q
	am = q
b2:
	if ah != 0 {
		dX = dT
		goto b3
	}
	gl = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	dU = Fn144(m, gl)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(am)+16))
	dV = gn<<2 + 8
	if dV == 0 {
		goto b4
	}
	dW = 12
	base.MemoryCopy(m, dU+dW, am+dW, dV)
b4:
	m.StepsLeft = b - 1
	gp = Fn151(m, dU, 1)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dX = gp
b3:
	dY = aN & 1
	d = w
	s = dX
	l = h
	b3 = K + -1
	t = am
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if gr < dZ {
		B = 0
		goto k
	}
	a4 = dZ + -1
	d0 = a4 << 2
	b4 = 20
	d1 = d0 + b4
	d2 = d + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	b5 = f + b4
	b6 = b5 + d0
	gs = *(*int32)(unsafe.Add(a, uint32(b6)))
	d4 = gs + 1
	b7 = base.I32_div_u_s(d3, d4)
	d5 = d + b4
	if uint32(d3) < uint32(d4) {
		a8 = a4
		goto u
	}
	fc = 0
	a5 = d5
	b8 = b5
	fd = fc
	fe = fc
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	g6 = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	ff = g6*base.I64_extend_i32_u(b7) + fe
	fg = g5 - (fd + ff&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(a5))) = uint32(fg)
	d6 = 4
	fh = 32
	d7 = b8 + d6
	if uint32(d7) <= uint32(b6) {
		a5 = a5 + d6
		b8 = d7
		fd = int64(uint64(fg)>>(uint(fh)%64)) & 1
		fe = int64(uint64(ff) >> (uint(fh) % 64))
		goto b6
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d2)))
	if gt != 0 {
		a8 = a4
		goto u
	}
	a6 = a4
	a7 = d1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 < 25 {
		goto U
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d+a7+-4)))
	if gu != 0 {
		goto U
	}
	a6 = a6 + -1
	a7 = a7 + -4
	goto b7
aU:
	dC = K
	goto aV
b8:
	eB = i
	bc = q
	bd = al + 1
	eC = dQ
	be = 0
	goto S
b9:
	dQ = a3 + 48
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(dQ)
	gg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if gg != 0 {
		goto V
	}
	gh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if 2 <= gh {
		goto V
	}
	eM = al + 1
	eN = i
	eO = f
	eP = q
	eQ = r
	goto H
g:
	goto b9
p:
	m.StepsLeft = b - 1
	gd = Fn153(m, i, f)
	a = m.M
	b = m.StepsLeft
	if gd < 0 {
		a3 = bZ
		goto g
	}
	a1 = dJ
	b1 = bX
	fa = 0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int64(*(*uint32)(unsafe.Add(a, uint32(a1))))
	g4 = int64(*(*uint32)(unsafe.Add(a, uint32(b1))))
	fb = g3 - (fa + g4)
	*(*uint32)(unsafe.Add(a, uint32(a1))) = uint32(fb)
	dM = 4
	dN = b1 + dM
	if uint32(dN) <= uint32(bY) {
		a1 = a1 + dM
		b1 = dN
		fa = int64(uint64(fb)>>32) & 1
		goto ca
	}
	dO = bZ + 1
	dP = a0<<2 + 20
	ge = *(*int32)(unsafe.Add(a, uint32(i+dP)))
	if ge != 0 {
		a3 = dO
		goto g
	}
	a2 = dP
	b2 = a0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 < 25 {
		goto W
	}
	gf = *(*int32)(unsafe.Add(a, uint32(i+a2+-4)))
	if gf != 0 {
		goto W
	}
	a2 = a2 + -4
	b2 = b2 + -1
	goto cb
I:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aY
	a0 = aY
	goto p
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b2
	a3 = dO
	goto g
V:
	if bV == 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	gi = Fn145(m, i, 10, 0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	al = al + 1
	i = gi
	bV = bV + -1
	goto aW
b1:
	m.StepsLeft = b - 1
	dS = Fn151(m, q, dR)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	dT = dS
	am = dS
	goto b2
cc:
	eB = d
	bc = s
	bd = l + 1
	eC = o
	be = t
	goto S
cd:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ed = gy - ec
	if ed != 0 {
		eh = ed
		goto X
	}
	an = ec<<2 + 16
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d+an)))
	ef = *(*int32)(unsafe.Add(a, uint32(t+an)))
	if ee == ef {
		goto cf
	}
	if uint32(ee) < uint32(ef) {
		goto cg
	}
	eg = 1
ch:
	bb = eg
ci:
	m.StepsLeft = b - 1
	C = Fn152(m, f, s)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if gA != 0 {
		ap = 1
		goto cj
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ej = gB - ei
	if ej != 0 {
		en = ej
		goto Y
	}
	ao = ei<<2 + 16
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+ao)))
	el = *(*int32)(unsafe.Add(a, uint32(C+ao)))
	if ek == el {
		goto cl
	}
	if uint32(ek) < uint32(el) {
		goto cm
	}
	em = 1
cn:
	eo = em
co:
	ap = eo
cj:
	o = B + 48
	if C == 0 {
		goto Z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ep < 8 {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn7238(m, C)
	a = m.M
	b = m.StepsLeft
cq:
	gD = base.B2i32(F == 1)
	if F == 1 {
		goto v
	}
	if ap != 0 {
		goto v
	}
	if dY != 0 {
		goto v
	}
	if o == 57 {
		cc = d
		goto w
	}
	if 0 < bb {
		goto cr
	}
	er = o
cs:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(er)
	x = l + 1
	y = d
	n = f
	j = s
	z = r
	k = t
	goto b
k:
	goto cd
u:
	m.StepsLeft = b - 1
	gv = Fn153(m, d, f)
	a = m.M
	b = m.StepsLeft
	if gv < 0 {
		B = b7
		goto k
	}
	a9 = d5
	b9 = b5
	fi = 0
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = int64(*(*uint32)(unsafe.Add(a, uint32(a9))))
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(b9))))
	fj = g7 - (fi + g8)
	*(*uint32)(unsafe.Add(a, uint32(a9))) = uint32(fj)
	d8 = 4
	d9 = b9 + d8
	if uint32(d9) <= uint32(b6) {
		a9 = a9 + d8
		b9 = d9
		fi = int64(uint64(fj)>>32) & 1
		goto ct
	}
	ea = b7 + 1
	eb = a8<<2 + 20
	gw = *(*int32)(unsafe.Add(a, uint32(d+eb)))
	if gw != 0 {
		B = ea
		goto k
	}
	ba = eb
	ca = a8
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba < 25 {
		goto aa
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d+ba+-4)))
	if gx != 0 {
		goto aa
	}
	ba = ba + -4
	ca = ca + -1
	goto cu
U:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	a8 = a6
	goto u
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ca
	B = ea
	goto k
X:
	bb = eh
	goto ci
cv:
	eh = 0
	goto X
cf:
	if 24 < an+4 {
		an = an + -4
		goto ce
	}
	goto cv
cg:
	eg = -1
	goto ch
Y:
	eo = en
	goto co
cw:
	en = 0
	goto Y
cl:
	if 24 < ao+4 {
		ao = ao + -4
		goto ck
	}
	goto cw
cm:
	em = -1
	goto cn
Z:
	goto cq
cp:
	eq = ep << 2
	gC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(C))) = gC
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[3]))) = C
	goto Z
cx:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(o)
	if b3 == 0 {
		goto cc
	}
	m.StepsLeft = b - 1
	gK = Fn145(m, d, 10, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if t != s {
		goto cy
	}
	m.StepsLeft = b - 1
	ey = Fn145(m, s, 10, 0)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	ez = ey
	eA = ey
cz:
	d = gK
	s = ez
	l = l + 1
	b3 = b3 + -1
	t = eA
	goto b5
cA:
	gJ = B + 49
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gJ)
	x = l + 1
	y = d
	n = f
	j = s
	z = r
	k = t
	goto b
w:
	gI = 57
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gI)
	bf = cc
	bg = s
	cf = l + 1
	bh = t
	goto t
v:
	if bb < 0 {
		goto cB
	}
	if F == 1 {
		goto x
	}
	if bb != 0 {
		goto x
	}
	if dY != 0 {
		goto x
	}
cB:
	gE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gE != 0 {
		goto cC
	}
	if ap < 1 {
		R = d
		S = o
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 1 < gF {
		goto ab
	}
	R = d
	S = o
d:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	x = l + 1
	y = R
	n = f
	j = s
	z = r
	k = t
	goto b
cr:
	er = B + 49
	goto cs
x:
	if ap < 1 {
		goto cx
	}
	if o != 57 {
		goto cA
	}
	cc = d
	goto w
ab:
	m.StepsLeft = b - 1
	Q = Fn151(m, d, 1)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	es = *(*int32)(unsafe.Add(a, uint32(f)+16))
	et = gH - es
	if et != 0 {
		ex = et
		goto ac
	}
	aq = es<<2 + 16
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q+aq)))
	ev = *(*int32)(unsafe.Add(a, uint32(f+aq)))
	if eu == ev {
		goto cE
	}
	if uint32(eu) < uint32(ev) {
		goto cF
	}
	ew = 1
cG:
	cb = ew
cH:
	if 0 < cb {
		goto cI
	}
	if cb != 0 {
		R = Q
		S = o
		goto d
	}
	if B&1 == 0 {
		R = Q
		S = o
		goto d
	}
cI:
	if o == 57 {
		cc = Q
		goto w
	}
	R = Q
	S = B + 49
	goto d
cC:
	if ap < 1 {
		R = d
		S = o
		goto d
	}
	goto ab
ac:
	cb = ex
	goto cH
cJ:
	ex = 0
	goto ac
cE:
	if 24 < aq+4 {
		aq = aq + -4
		goto cD
	}
	goto cJ
cF:
	ew = -1
	goto cG
cy:
	m.StepsLeft = b - 1
	gN = Fn145(m, t, 10, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gP = Fn145(m, s, 10, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ez = gP
	eA = gN
	goto cz
T:
	cd = eI
	goto bY
cK:
	eI = 0
	goto T
bV:
	if 24 < as+4 {
		as = as + -4
		goto bU
	}
	goto cK
bW:
	eH = -1
	goto bX
bT:
	gV = eK + 1
	*(*uint8)(unsafe.Add(a, uint32(bi+-1))) = uint8(gV)
	x = bi
	y = bf
	n = f
	j = bg
	z = r
	k = bh
	goto b
D:
	goto aN
aM:
	eT = eS << 2
	gX = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(n))) = gX
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[3]))) = n
	goto D
E:
	goto m
aO:
	eV = eU << 2
	gY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(k))) = gY
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[3]))) = k
	goto E
F:
	goto aQ
aP:
	eX = eW << 2
	gZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(j))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[3]))) = j
	goto F
C:
	goto aL
aK:
	eZ = eY << 2
	g0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(p))) = g0
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[3]))) = p
	goto C
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fx, aZ, cU, cV, cW, a0, R, by, cX, c, j, n, w, q, x, cY int32
	var cZ, f, fy, aF, W, a1, a2, bz, c0, c1, c2, bA, a3, bB, X, a4 int32
	var aG, y, z, A, B, bC, a5, a6, a7, a8, c3, c4, c5, c6, c7, fz int32
	var c8, bD, a9, c9, da, bE, db, dc, dd, fA, de, df, dg, dh, di, aH int32
	var Y, ae, bF, aI, aJ, bG, dj, ba, bH, dk, dl, dm, dn, do, dp, fB int32
	var fC, aK, h, d, r, e, Z, af, l, S, aa, ab, ag, s, bb, bI int32
	var fD, dq, dr, ds, bJ, fE, fF, dt, ac, ah, fG, g, ad, t, aL, bK int32
	var fH, fI, du, fJ, bL, dv, bM, dw, dx, dy, dz, dA, dB, bN, aM, T int32
	var dC, dD, dE, bO, bP, fK, bQ, bR, bS, bT, dF, dG, fL, aN, fM, fN int32
	var dH, dI, dJ, aO, dK, bU, bV, fO, bW, bX, bY, bZ, dL, dM, fP, bc int32
	var dN, fQ, dO, fR, fS, dP, dQ, aP, dR, dS, b0, b1, fT, b2, b3, b4 int32
	var b5, dT, dU, fU, bd, fV, dV, fW, fX, o, fY, be, fZ, bf, f0, dW int32
	var bg, f1, b6, ai, dX, dY, dZ, d0, b7, d1, d2, d3, b8, d4, d5, f2 int32
	var aQ, bh, d6, d7, b9, d8, aj, d9, f3, aR, ca, ea, eb, f4, f5, ec int32
	var ed, cb, f6, f7, ee, cc, ef, ak, eg, eh, ei, ej, ek, f8, aS, cd int32
	var aT, el, em, f9, ga, ce, en, eo, gb, ep, gc, k, gd, bi, ge, bj int32
	var gf, eq, bk, gg, cf, al, er, es, et, eu, cg, ev, ew, ex, ch, ey int32
	var ez, gh, aU, bl, eA, eB, bm, eC, eD, gi, eE, gj, gk, gl, eF, eG int32
	var gm, bn, eH, eI, eJ, ci, cj, gn, eK, eL, gp, gq, gr, gs, gt, bo int32
	var bp, bq, br, bs, ck, cl, cm, eM, eN, eO, eP, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, eQ, cx, cy, cz, cA, cB, eR, eS, gu, C, D int32
	var E, F, G, H, I, J, eT, eU, eV, eW, eX, eY, eZ, e0, e1, K int32
	var L, N, O, u, U, v, am, aV, e2, gv, gw, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, aW, fd, fe, ff, gx, cC, bt, fg, cD, cE, cF int32
	var an, cG, bu, cH, V, cI, gy, fh, cJ, fi, fj, aX, fk, fl, gz, cK int32
	var cL, fm, cM, ao, ap, aq, gA, gB, fn, gC, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC int32
	var i, gD, gE, gF, gG, gH, gI, gJ, cN, p, fo, fp, fq, bv, fr, gK int64
	var gL, gM, gN, bw, cO, fs, gO, gP, gQ, gR, bx, cP, ft, gS, gT, gU int64
	var gV, fu, cQ, fv, cR, cS, cT, P, fw, Q, aD int64
	var gW, gX, aY, gY, gZ, aE float64
	_ = fD
	fx = m.G0
	aZ = fx - 2080
	m.G0 = aZ
	if l1 != 0 {
		goto P
	}
	cU = -1
Q:
	cV = -1
	if l1 != 0 {
		goto R
	}
	cW = cV
S:
	a0 = 0
	R = l1
	by = l2
	cX = l3
	c = aZ
	j = cU
	n = cW
	w = aZ + 16 | 1
	q = aZ + 2064
	x = a0
	cY = a0
	cZ = a0
	i = 0
	f = a0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	aF = by
	W = cX
	a1 = cY
	a2 = cZ
	bz = fy
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = bz & 255
	if c0 == 37 {
		goto V
	}
	if c0 == 0 {
		goto W
	}
	if uint32(n) <= uint32(j) {
		c1 = j
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bz)
	c1 = j + 1
X:
	ar = R
	as = aF
	at = W
	au = c
	av = c1
	aw = n
	ax = w
	ay = q
	az = x + 1
	aA = a1
	aB = a2
	aD = i
	aC = f
e:
	R = ar
	by = as + 1
	cX = at
	c = au
	j = av
	n = aw
	w = ax
	q = ay
	x = az
	cY = aA
	cZ = aB
	i = aD
	f = aC
	goto T
P:
	cU = l0
	goto Q
R:
	cW = l0 + l1 + cV
	goto S
b:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	e2 = 1
	if ag&base.B2i32(af == e2) != e2 {
		cE = j
		cF = x
		an = r
		cG = u
		bu = aV
		goto v
	}
	if uint32(r) <= uint32(aV) {
		cE = j
		cF = x
		an = r
		cG = u
		bu = aV
		goto v
	}
	if am^1|base.B2i32(U&255 != 48) != 0 {
		e8 = j
		e9 = x
		fa = r
		fb = u
		fc = aV
		goto Y
	}
	if uint32(n) <= uint32(j) {
		e3 = j
		e4 = aV
		goto Z
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gv)
	gw = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	e3 = j + 1
	e4 = gw
Z:
	e5 = -1
	e6 = e4 + e5
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = e6
	e7 = 1
	e8 = e3
	e9 = x + e7
	fa = r + e5
	fb = u + e7
	fc = e6
Y:
	aW = e8
	fd = e9
	fe = fa
	ff = fc
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(aW) {
		cC = aW
		bt = ff
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(U)
	gx = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	cC = aW + 1
	bt = gx
ab:
	fg = fd + 1
	cD = fe + -1
	if uint32(bt) < uint32(cD) {
		aW = cC
		fd = fg
		fe = cD
		ff = bt
		goto aa
	}
	cE = cC
	cF = fg
	an = cD
	cG = fb
	bu = bt
v:
	cH = bu
	V = cE
	cI = cG
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 0 {
		goto ad
	}
	if uint32(n) <= uint32(V) {
		fh = V
		goto ae
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(gy)
	fh = V + 1
ae:
	cH = cH + -1
	V = fh
	cI = cI + 1
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = eT
	K = eU
	L = eV
	N = eW
	Q = fw
	O = eX
	u = eY
	U = eZ
	v = e0
	am = e1
	goto b
a:
	eT = C
	eU = D
	eV = E
	eW = F
	fw = P
	eX = G
	eY = H
	eZ = I
	e0 = 0
	e1 = J
	goto w
o:
	eR = cB + -1
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(cx)
	eS = 1
	gu = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	C = gu + eS
	D = g
	E = cy
	F = cz
	P = cT
	G = cA
	H = eR
	I = l
	J = eS
	goto a
af:
	eQ = 0
	K = g
	L = cr
	N = co
	Q = cR
	O = cp
	u = cq
	U = l
	v = eQ
	am = eQ
	goto b
p:
	cx = cs
	cy = cw
	cz = ct
	cT = cS
	cA = cu
	cB = cv
	goto o
x:
	if cn == 0 {
		goto af
	}
	cs = cn
	ct = co
	cS = cR
	cu = cp
	cv = cq
	cw = cr
	goto p
y:
	K = g
	L = aO
	N = e
	Q = i
	O = f
	u = bc
	U = l
	v = 0
	am = eP
	goto b
z:
	C = eM
	D = g
	E = d + 4
	F = e
	P = i
	G = f
	H = eN
	I = 32
	J = eO
	goto a
q:
	C = ck
	D = g
	E = cl
	F = e
	P = i
	G = f
	H = cm
	I = l
	J = 0
	goto a
m:
	cn = bo
	co = bq
	cR = i
	cp = br
	cq = bs
	cr = bp
	goto x
ag:
	cx = 43
	cy = aj
	cz = e
	cT = i
	cA = aR
	cB = cb
	goto o
r:
	gs = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(gs)
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(gt)
	C = 2
	D = g
	E = d
	F = e
	P = i
	G = f
	H = c + 14
	I = 32
	J = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	m.StepsLeft = b - 1
	Fn5342(m, 1, 8464487, c)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto d
	}
	goto r
s:
	eH = 4
	eI = d + eH
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	cQ = fu
	eJ = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = eJ + -1
	cj = ci + q
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cQ)&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(gn)
	fv = int64(uint64(cQ) >> (uint(base.I64_extend_i32_u(eH)) % 64))
	if fv != 0 {
		cQ = fv
		eJ = ci
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - ci
	if base.B2i32(fu == 0) == 0 {
		goto ai
	}
	eK = 0
	K = bn
	L = eI
	N = e
	Q = i
	O = f
	u = cj
	U = 32
	v = eK
	am = eK
	goto b
aj:
	switch aL + -88 {
	case 0, 32:
		goto ak
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 16, 18, 20, 21, 25, 26, 28, 30, 31:
		goto r
	case 2:
		goto al
	case 11:
		goto am
	case 12, 17:
		goto an
	case 13, 14:
		goto A
	case 15, 19:
		goto B
	case 22:
		goto ao
	case 23:
		goto ap
	case 24:
		bn = g
		goto s
	case 27:
		goto aq
	case 29:
		goto ar
	default:
	}
	switch aL + -69 {
	case 0, 1:
		goto A
	case 2, 3:
		goto B
	default:
	}
	if aL != 37 {
		goto r
	}
	gl = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(gl)
	eF = d
	eG = c + 14
as:
	C = 1
	D = g
	E = eF
	F = e
	P = i
	G = f
	H = eG
	I = 32
	J = 0
	goto a
f:
	bb = Z & 255
	switch bb + -104 {
	case 0:
		goto at
	case 1, 3, 5, 6, 7:
		g = h
		ad = Z
		t = bA
		goto C
	case 2:
		goto au
	case 4:
		goto av
	case 8:
		goto aw
	default:
	}
	if bb == 122 {
		goto ax
	}
	if bb == 116 {
		goto ay
	}
	if bb != 76 {
		g = h
		ad = Z
		t = bA
		goto C
	}
	ac = h + 1
	ah = 6
g:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	g = ac
	ad = fG
	t = ah
C:
	aL = ad & 255
	if aL == 0 {
		aF = g
		W = d
		a1 = r
		a2 = e
		bz = ad
		goto U
	}
	goto aj
D:
	aK = 0
	h = aF + c2
	d = W
	r = a1
	e = a2
	Z = a3
	af = c2
	l = 32
	S = aK
	aa = aK
	ab = aK
	ag = aK
	s = aK
	goto f
W:
	if R == 0 {
		goto E
	}
	if uint32(n) < uint32(j) {
		goto E
	}
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(fC)
E:
	m.G0 = c + 2080
	m.StepsLeft = b
	return x
V:
	c2 = 1
	bA = 0
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(aF)+1)))
	if a3 < bA {
		goto D
	}
	if uint32((a3+-97)&255) < 26 {
		goto D
	}
	bB = 0
	X = aF + 2
	a4 = a3
	aG = 1
	y = 32
	z = bB
	A = bB
	B = bB
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = a4 & 255
	switch bC + -43 {
	case 0:
		goto aA
	case 1, 3, 4:
		goto aB
	case 2:
		c3 = 0
		c4 = y
		c5 = z
		c6 = A
		c7 = B
		goto F
	case 5:
		goto aC
	default:
	}
	switch bC + -32 {
	case 0:
		goto aD
	default:
	case 3:
		goto aE
	}
aB:
	c8 = base.I32_extend8_s(a4) + -48
	if 9 < uint32(c8) {
		goto aF
	}
	bD = c8
	a9 = X
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	da = c9 + -48
	if 9 < uint32(da) {
		de = bD
		df = a9
		dg = W
		dh = c9
		di = aG
		goto G
	}
	bD = da + bD*10
	a9 = a9 + 1
	goto aG
F:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	X = X + 1
	a4 = fz
	aG = c3
	y = c4
	z = c5
	A = c6
	B = c7
	goto az
n:
	c3 = aG
	c4 = a5
	c5 = a6
	c6 = a7
	c7 = a8
	goto F
aC:
	a5 = 48
	a6 = z
	a7 = A
	a8 = B
	goto n
aD:
	a5 = y
	a6 = z
	a7 = A
	a8 = 1
	goto n
aE:
	a5 = y
	a6 = 1
	a7 = A
	a8 = B
	goto n
aA:
	a5 = y
	a6 = z
	a7 = 1
	a8 = B
	goto n
H:
	if bF&255 == 46 {
		goto aH
	}
	h = Y
	d = ae
	r = aH
	e = a2
	Z = bF
	af = aI
	l = y
	S = z
	aa = A
	ab = B
	ag = aJ
	s = 0
	goto f
G:
	aH = de
	Y = df
	ae = dg
	bF = dh
	aI = di
	aJ = 1
	goto H
aF:
	if bC != 42 {
		aH = a1
		Y = X + -1
		ae = W
		bF = a4
		aI = aG
		aJ = 0
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	db = bE >> 31
	dc = 0
	if bE < dc {
		goto aI
	}
	dd = aG
aJ:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	de = bE ^ db - db
	df = X
	dg = W + 4
	dh = fA
	di = dd
	goto G
aI:
	dd = dc
	goto aJ
aH:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(Y)+1)))
	dj = bG + -48
	if 9 < uint32(dj) {
		goto aK
	}
	ba = Y + 2
	bH = dj
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	dl = dk + -48
	if uint32(dl) <= 9 {
		goto aM
	}
	h = ba
	d = ae
	r = aH
	e = bH
	Z = dk
	af = aI
	l = y
	S = z
	aa = A
	ab = B
	ag = aJ
	s = 1
	goto f
aK:
	dm = 1
	if bG == 42 {
		goto aN
	}
	h = Y + 1
	d = ae
	r = aH
	e = 0
	Z = bG
	af = aI
	l = y
	S = z
	aa = A
	ab = B
	ag = aJ
	s = dm
	goto f
aM:
	ba = ba + 1
	bH = dl + bH*10
	goto aL
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	do = -1
	if do < dn {
		goto aO
	}
	dp = do
aP:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	h = Y + 2
	d = ae + 4
	r = aH
	e = dp
	Z = fB
	af = aI
	l = y
	S = z
	aa = A
	ab = B
	ag = aJ
	s = dm
	goto f
aO:
	dp = dn
	goto aP
at:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fF == 104 {
		goto aQ
	}
	dt = h + 1
aR:
	ac = dt
	ah = 0
	goto g
aw:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch bJ + -117 {
	case 0, 3:
		goto I
	case 1, 2:
		bn = h
		goto s
	default:
	}
	if bJ == 111 {
		goto I
	}
	if bJ != 100 {
		bn = h
		goto s
	}
I:
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8521362, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ac = h + 1
	ah = 2
	goto g
au:
	ds = 1
	ac = h + ds
	ah = ds
	goto g
ax:
	ac = h + 1
	ah = 4
	goto g
av:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	fD = base.B2i32(bI == 108)
	if bI == 108 {
		goto aS
	}
	dq = h + 1
aT:
	if bI == 108 {
		goto aU
	}
	dr = 5
aV:
	ac = dq
	ah = dr
	goto g
aS:
	dq = h + 2
	goto aT
aU:
	dr = 3
	goto aV
d:
	m.StepsLeft = b
	return 0
aQ:
	dt = h + 2
	goto aR
ao:
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = x
	ar = R
	as = g
	at = d + 4
	au = c
	av = j
	aw = n
	ax = w
	ay = q
	az = x
	aA = r
	aB = e
	aD = i
	aC = f
	goto e
am:
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(gk)
	eF = d + 4
	eG = c + 14
	goto as
B:
	if t == 0 {
		goto aW
	}
	if t != 6 {
		goto c
	}
	cc = (d + 15) & -16
	gU = *(*int64)(unsafe.Add(a, uint32(cc)))
	gV = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	m.StepsLeft = b - 1
	gY = Fn7258(m, gU, gV)
	a = m.M
	b = m.StepsLeft
	ak = cc + 16
	aE = gY
aX:
	if base.F64_eq(aE, aE) != 0 {
		goto aY
	}
	C = 3
	D = g
	E = ak
	F = e
	P = i
	G = f
	H = 8527406
	I = l
	J = 0
	goto a
A:
	if t == 0 {
		goto aZ
	}
	if t != 6 {
		goto c
	}
	b9 = (d + 15) & -16
	gS = *(*int64)(unsafe.Add(a, uint32(b9)))
	gT = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	m.StepsLeft = b - 1
	gW = Fn7258(m, gS, gT)
	a = m.M
	b = m.StepsLeft
	aj = b9 + 16
	aY = gW
a0:
	d9 = 3
	if base.F64_eq(aY, aY) != 0 {
		goto a1
	}
	ck = d9
	cl = aj
	cm = 8527406
	goto q
aq:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 0 {
		goto a2
	}
	eM = 6
	eN = 8560737
	eO = 0
	goto z
ak:
	switch t + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	case 5:
		goto c
	}
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aP = d + 4
	bx = gO
t:
	if base.I32_extend8_s(ad) == 88 {
		goto a6
	}
	dR = 8642528
a7:
	cP = bx
	dS = 0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = dS + -1
	b1 = b0 + q
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dR+base.I32_wrap_i64(cP)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(fT)
	ft = int64(uint64(cP) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if ft != 0 {
		cP = ft
		dS = b0
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - b0
	if s == 0 {
		bd = b1
		goto J
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(b2) < uint32(e) {
		goto a9
	}
	b3 = b2
ba:
	b4 = b3 - b2
	b5 = b1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 0 {
		goto bc
	}
	dT = -1
	dU = b5 + dT
	fU = 48
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(fU)
	b4 = b4 + dT
	b5 = dU
	goto bb
ap:
	switch t + -1 {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	default:
	case 5:
		goto c
	}
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aO = d + 4
	bw = gK
u:
	cO = bw
	dK = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = dK + -1
	bV = bU + q
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cO)&7)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(fO)
	fs = int64(uint64(cO) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if fs != 0 {
		cO = fs
		dK = bU
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - bU
	if s == 0 {
		bc = bV
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(bW) < uint32(e) {
		goto bh
	}
	bX = bW
bi:
	bY = bX - bW
	bZ = bV
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY == 0 {
		goto bk
	}
	dL = -1
	dM = bZ + dL
	fP = 48
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(fP)
	bY = bY + dL
	bZ = dM
	goto bj
h:
	dC = 0
	if aM == dC {
		goto bl
	}
	dD = 0
	fq = p
bm:
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(dD)
	dE = dC
	bv = fq
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = dE + -1
	bP = bO + q
	fr = base.I64_div_u_s(bv, int64(10))
	fK = base.I32_wrap_i64(fr*246+bv) + 48
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(fK)
	if 9 < uint64(bv) {
		dE = bO
		bv = fr
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - bO
	if s == 0 {
		aN = bP
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(bQ) < uint32(e) {
		goto bo
	}
	bR = bQ
bp:
	bS = bR - bQ
	bT = bP
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto br
	}
	dF = -1
	dG = bT + dF
	fL = 48
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(fL)
	bS = bS + dF
	bT = dG
	goto bq
an:
	switch t + -1 {
	case 0:
		goto bs
	default:
	case 2:
		goto bt
	case 5:
		goto c
	}
	gJ = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	cN = gJ
	bN = d + 4
M:
	aM = 0
	p = cN
	T = bN
	goto h
ar:
	switch t + -1 {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2:
		goto bw
	default:
	case 5:
		goto c
	}
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aM = 1
	p = gD
	T = d + 4
	goto h
al:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	if fH != 6 {
		goto bx
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = fI
	dv = 0
by:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if uint32(e) < uint32(bM) {
		goto bz
	}
	dw = bM
bA:
	if s != 0 {
		goto bB
	}
	dx = bM
bC:
	eT = dx
	eU = g
	eV = d + 4
	eW = e
	fw = i
	eX = f
	eY = bL + 16
	eZ = l
	e0 = dv
	e1 = 0
	goto w
bx:
	m.StepsLeft = b - 1
	du = Fn5123(m, bK)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto d
	}
	bL = du
	dv = du
	goto by
bz:
	dw = e
	goto bA
bB:
	dx = dw
	goto bC
bv:
	gG = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aM = 1
	p = gG
	T = d + 4
	goto h
bu:
	dz = (d + 7) & -8
	gF = *(*int64)(unsafe.Add(a, uint32(dz)))
	aM = 1
	p = gF
	T = dz + 8
	goto h
bw:
	dy = (d + 7) & -8
	gE = *(*int64)(unsafe.Add(a, uint32(dy)))
	aM = 1
	p = gE
	T = dy + 8
	goto h
bs:
	dB = (d + 7) & -8
	gI = *(*int64)(unsafe.Add(a, uint32(dB)))
	cN = gI
	bN = dB + 8
	goto M
bt:
	dA = (d + 7) & -8
	gH = *(*int64)(unsafe.Add(a, uint32(dA)))
	cN = gH
	bN = dA + 8
	goto M
bl:
	fo = 63
	fp = p >> (uint(fo) % 64)
	dD = base.I32_wrap_i64(int64(uint64(p) >> (uint(fo) % 64)))
	fq = p ^ fp - fp
	goto bm
L:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fM != 117 {
		goto bD
	}
	K = g
	L = T
	N = e
	Q = p
	O = f
	u = aN
	U = l
	v = 0
	am = 0
	goto b
bo:
	bR = e
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bR
	aN = bT
	goto L
bD:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if fN != 0 {
		cs = 45
		ct = e
		cS = p
		cu = f
		cv = aN
		cw = T
		goto p
	}
	if aa&1 != 0 {
		goto bE
	}
	if ab&1 != 0 {
		goto bF
	}
	dH = 0
bG:
	cn = dH
	co = e
	cR = p
	cp = f
	cq = aN
	cr = T
	goto x
bE:
	cs = 43
	ct = e
	cS = p
	cu = f
	cv = aN
	cw = T
	goto p
bF:
	dH = 32
	goto bG
be:
	gN = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aO = d + 4
	bw = gN
	goto u
bd:
	dJ = (d + 7) & -8
	gM = *(*int64)(unsafe.Add(a, uint32(dJ)))
	aO = dJ + 8
	bw = gM
	goto u
bf:
	dI = (d + 7) & -8
	gL = *(*int64)(unsafe.Add(a, uint32(dI)))
	aO = dI + 8
	bw = gL
	goto u
K:
	dN = 0
	if S&1 == dN {
		eP = dN
		goto y
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if fQ == 48 {
		eP = 0
		goto y
	}
	dO = bc + -1
	fR = 48
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	C = fS + 1
	D = g
	E = aO
	F = e
	P = i
	G = f
	H = dO
	I = l
	J = 0
	goto a
bh:
	bX = e
	goto bi
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bX
	bc = bZ
	goto K
a4:
	gR = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aP = d + 4
	bx = gR
	goto t
a3:
	dQ = (d + 7) & -8
	gQ = *(*int64)(unsafe.Add(a, uint32(dQ)))
	aP = dQ + 8
	bx = gQ
	goto t
a5:
	dP = (d + 7) & -8
	gP = *(*int64)(unsafe.Add(a, uint32(dP)))
	aP = dP + 8
	bx = gP
	goto t
a6:
	dR = 8642560
	goto a7
J:
	if S&base.B2i32(i != 0) == 1 {
		goto bH
	}
	K = g
	L = aP
	N = e
	Q = i
	O = f
	u = bd
	U = l
	v = 0
	am = 0
	goto b
a9:
	b3 = e
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = b3
	bd = b5
	goto J
bH:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dV = bd + -2
	fW = 48
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(fW)
	*(*uint8)(unsafe.Add(a, uint32(bd+-1))) = uint8(fV)
	fX = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	C = fX + 2
	D = g
	E = aP
	F = e
	P = i
	G = f
	H = dV
	I = l
	J = 0
	goto a
a2:
	if o&3 == 0 {
		ai = o
		goto i
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if fY != 0 {
		goto bI
	}
	bh = o - o
bJ:
	if uint32(e) < uint32(bh) {
		goto bK
	}
	d6 = bh
bL:
	if s != 0 {
		goto bM
	}
	d7 = bh
bN:
	eM = d7
	eN = o
	eO = 0
	goto z
j:
	bh = aQ - o
	goto bJ
i:
	dX = ai + -5
	dY = ai + -4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 4
	d0 = dX + dZ
	b7 = dY + dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	d2 = -2139062144
	if (16843008-d1|d1)&d2 == d2 {
		dX = d0
		dY = b7
		goto bO
	}
	d3 = d0
	b8 = b7
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 1
	d5 = d3 + d4
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if f2 != 0 {
		d3 = d5
		b8 = b8 + d4
		goto bP
	}
	aQ = d5
	goto j
bI:
	be = o + 1
	if be&3 == 0 {
		ai = be
		goto i
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if fZ == 0 {
		aQ = be
		goto j
	}
	bf = o + 2
	if bf&3 == 0 {
		ai = bf
		goto i
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if f0 == 0 {
		aQ = bf
		goto j
	}
	dW = 3
	bg = o + dW
	if bg&dW == 0 {
		ai = bg
		goto i
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if f1 == 0 {
		aQ = bg
		goto j
	}
	b6 = o + 4
	if b6&3 != 0 {
		aQ = b6
		goto j
	}
	ai = b6
	goto i
bK:
	d6 = e
	goto bL
bM:
	d7 = d6
	goto bN
aZ:
	d8 = (d + 7) & -8
	gX = *(*float64)(unsafe.Add(a, uint32(d8)))
	aj = d8 + 8
	aY = gX
	goto a0
a1:
	if base.F64_ne(base.F64_abs(aY), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		ck = d9
		cl = aj
		cm = 8530353
		goto q
	}
	if f != 0 {
		aR = f
		ca = ad
		goto bQ
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aR = 10416756
	ca = f3
bQ:
	ea = ca & 255
	if ea == 102 {
		goto bR
	}
	eb = ca
bS:
	if ea != 102 {
		ec = 46
		goto bT
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	ec = f5
bT:
	if s != 0 {
		goto bU
	}
	ed = 6
bV:
	m.StepsLeft = b - 1
	cb = Fn531(m, base.I32_extend8_s(eb), aY, S&1, ed, base.I32_extend8_s(ec), c+13, w, c+2076)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto d
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if f7 == 0 {
		goto bW
	}
	cx = 45
	cy = aj
	cz = e
	cT = i
	cA = aR
	cB = cb
	goto o
bR:
	eb = 70
	goto bS
bU:
	ed = e
	goto bV
bW:
	if aa&1 != 0 {
		goto ag
	}
	if ab&1 != 0 {
		goto bX
	}
	ee = 0
bY:
	bo = ee
	bp = aj
	bq = e
	br = aR
	bs = cb
	goto m
bX:
	ee = 32
	goto bY
aW:
	ef = (d + 7) & -8
	gZ = *(*float64)(unsafe.Add(a, uint32(ef)))
	ak = ef + 8
	aE = gZ
	goto aX
aY:
	if base.F64_ne(base.F64_abs(aE), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bZ
	}
	eg = base.F64_gt(aE, float64(0))
	if eg != 0 {
		goto b0
	}
	eh = 8530352
b1:
	if eg != 0 {
		goto b2
	}
	ei = 4
b3:
	ck = ei
	cl = ak
	cm = eh
	goto q
bZ:
	ej = 1
	if uint32(ej) < uint32(e) {
		goto b4
	}
	ek = ej
b5:
	if f != 0 {
		aS = f
		cd = ad
		goto b6
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aS = 10416756
	cd = f8
b6:
	if s != 0 {
		goto b7
	}
	aT = 6
b8:
	el = 46
	em = cd & 255
	if em == 72 {
		ce = el
		goto N
	}
	if em == 107 {
		ce = el
		goto N
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	ce = ga
N:
	if uint32((cd+-71)&255) < 2 {
		goto b9
	}
	en = 101
ca:
	m.StepsLeft = b - 1
	eo = Fn167(m, aE, aT, base.I32_extend8_s(ce), en, w)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto d
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	gc = base.B2i32(ep == 45)
	k = eo + gc
	if k&3 == 0 {
		al = k
		goto k
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gd != 0 {
		goto cb
	}
	bl = k - k
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bl
	if ab&1 != 0 {
		goto cd
	}
	eA = 0
ce:
	if aa&1 != 0 {
		goto cf
	}
	eB = eA
cg:
	if ep == 45 {
		goto ch
	}
	bm = eB
ci:
	if S&1 == 0 {
		bo = bm
		bp = ak
		bq = aT
		br = aS
		bs = k
		goto m
	}
	eC = 46
	m.StepsLeft = b - 1
	eD = Fn7212(m, k, eC)
	a = m.M
	b = m.StepsLeft
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if gi == eC {
		goto cj
	}
	eE = 0
ck:
	if eE != 0 {
		bo = bm
		bp = ak
		bq = aT
		br = aS
		bs = k
		goto m
	}
	gj = 46
	*(*uint8)(unsafe.Add(a, uint32(k+bl))) = uint8(gj)
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bl + 1
	bo = bm
	bp = ak
	bq = aT
	br = aS
	bs = k
	goto m
b0:
	eh = 8530353
	goto b1
b2:
	ei = 3
	goto b3
b4:
	ek = e
	goto b5
b7:
	aT = ek
	goto b8
b9:
	en = 69
	goto ca
l:
	bl = aU - k
	goto cc
k:
	er = al + -5
	es = al + -4
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = 4
	eu = er + et
	cg = es + et
	ev = *(*int32)(unsafe.Add(a, uint32(cg)))
	ew = -2139062144
	if (16843008-ev|ev)&ew == ew {
		er = eu
		es = cg
		goto cl
	}
	ex = eu
	ch = cg
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = 1
	ez = ex + ey
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if gh != 0 {
		ex = ez
		ch = ch + ey
		goto cm
	}
	aU = ez
	goto l
cb:
	bi = k + 1
	if bi&3 == 0 {
		al = bi
		goto k
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ge == 0 {
		aU = bi
		goto l
	}
	bj = k + 2
	if bj&3 == 0 {
		al = bj
		goto k
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if gf == 0 {
		aU = bj
		goto l
	}
	eq = 3
	bk = k + eq
	if bk&eq == 0 {
		al = bk
		goto k
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if gg == 0 {
		aU = bk
		goto l
	}
	cf = k + 4
	if cf&3 != 0 {
		aU = cf
		goto l
	}
	al = cf
	goto k
cd:
	eA = 32
	goto ce
cf:
	eB = 43
	goto cg
ch:
	bm = 45
	goto ci
cj:
	eE = eD
	goto ck
ai:
	eL = cj + -2
	gp = 30768
	*(*uint16)(unsafe.Add(a, uint32(eL))) = uint16(gp)
	gq = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	C = gq + 2
	D = bn
	E = eI
	F = e
	P = i
	G = f
	H = eL
	I = 32
	J = 0
	goto a
ad:
	cJ = cF + bu
	if ag&base.B2i32(af == 0) != 1 {
		ao = V
		ap = cJ
		aq = an
		goto O
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(an) <= uint32(fi) {
		ao = V
		ap = cJ
		aq = an
		goto O
	}
	fj = fi
	aX = V
	fk = cJ
	fl = an
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(aX) {
		cK = fj
		cL = aX
		goto co
	}
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(U)
	gz = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	cK = gz
	cL = aX + 1
co:
	fm = fk + 1
	cM = fl + -1
	if uint32(cK) < uint32(cM) {
		fj = cK
		aX = cL
		fk = fm
		fl = cM
		goto cn
	}
	ao = cL
	ap = fm
	aq = cM
O:
	if v == 0 {
		ar = R
		as = K
		at = L
		au = c
		av = ao
		aw = n
		ax = w
		ay = q
		az = ap
		aA = aq
		aB = N
		aD = Q
		aC = O
		goto e
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if gA&64 != 0 {
		ar = R
		as = K
		at = L
		au = c
		av = ao
		aw = n
		ax = w
		ay = q
		az = ap
		aA = aq
		aB = N
		aD = Q
		aC = O
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(v)))
	fn = gB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fn
	if fn != 0 {
		ar = R
		as = K
		at = L
		au = c
		av = ao
		aw = n
		ax = w
		ay = q
		az = ap
		aA = aq
		aB = N
		aD = Q
		aC = O
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto d
	}
	ar = R
	as = K
	at = L
	au = c
	av = ao
	aw = n
	ax = w
	ay = q
	az = ap
	aA = aq
	aB = N
	aD = Q
	aC = O
	goto e
}
func Fn728(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, d, f, i, j, e, k, l, n, o, p, q, r, s, t int32
	var u, g, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz int32
	_, _, _ = k, n, by
	h = m.G0
	b = h - 1584
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	f = l0 & 32
	if f == 0 {
		e = d
		goto b
	}
	if d != 0 {
		e = d
		goto b
	}
	m.StepsLeft = c - 1
	Fn758(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	e = j
b:
	if e != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	k = Fn2725(m, 8579853, 21)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	if l0&1 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1568)) = 8446818
	m.StepsLeft = c - 1
	Fn752(m, 1, b+1568)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = 8468313
	m.StepsLeft = c - 1
	Fn754(m, 1, b+1552)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	if l0&2 == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if u != 0 {
		goto h
	}
	g = 8402118
i:
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = g
	m.StepsLeft = c - 1
	Fn752(m, 1, b+1536)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 8442988
	m.StepsLeft = c - 1
	Fn754(m, 1, b+1520)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn767(m, 2, 8416640)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = 8416644
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = 8451151
	m.StepsLeft = c - 1
	Fn752(m, 2, b+1504)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1492)) = 8396361
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 8485349
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1488)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1476)) = 8468269
	*(*int32)(unsafe.Add(a, uint32(b)+1472)) = 8529100
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1472)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 8402248
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = 8453063
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1456)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = 8459753
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = 8401188
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1440)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = 8468603
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 8440589
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1424)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = 8450892
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = 8440563
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1408)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = 8392198
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 8440540
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1392)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = 8442236
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = 8442581
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1376)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = 8468543
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = 8401013
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1360)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	if l0&4 == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn767(m, 2, 8423644)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = 8416644
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = 8451151
	m.StepsLeft = c - 1
	Fn752(m, 2, b+1344)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = 8560902
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 8442596
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1328)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = 8396521
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = 8529171
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1312)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1300)) = 8467729
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 8529129
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1296)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1284)) = 8514621
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = 8509154
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1280)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = 8406903
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = 8443316
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1264)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = 8474385
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = 8508180
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1248)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = 8498383
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = 8474550
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1232)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	if l0&8 == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn767(m, 2, 8416625)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = 8416644
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = 8487849
	m.StepsLeft = c - 1
	Fn752(m, 2, b+1216)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1204)) = 8419966
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 8469656
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1200)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1188)) = 8424772
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = 8553559
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1184)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = 8470726
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 8445728
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1168)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = 8408152
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1152)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 8491413
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 8483045
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1136)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = 8424772
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = 8527716
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1120)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = 8419979
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 8401245
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1104)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = 8388938
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = 8560871
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1088)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 8442956
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 8534165
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1072)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = 8490508
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = 8527510
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1056)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 8392162
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 8405349
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1040)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = 8443047
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 8530387
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1024)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 8396565
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 8529185
	m.StepsLeft = c - 1
	Fn754(m, 2, b+1008)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = 8468460
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 8449073
	m.StepsLeft = c - 1
	Fn754(m, 2, b+992)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = 8464942
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = 8526632
	m.StepsLeft = c - 1
	Fn754(m, 2, b+976)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = 8468574
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 8525646
	m.StepsLeft = c - 1
	Fn754(m, 2, b+960)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = 8464227
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = 8473961
	m.StepsLeft = c - 1
	Fn754(m, 2, b+944)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 8467387
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = 8398212
	m.StepsLeft = c - 1
	Fn754(m, 2, b+928)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = 8396777
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = 8401098
	m.StepsLeft = c - 1
	Fn754(m, 2, b+912)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = 8468142
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 8396600
	m.StepsLeft = c - 1
	Fn754(m, 2, b+896)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = 8392130
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = 8441151
	m.StepsLeft = c - 1
	Fn754(m, 2, b+880)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 8445414
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = 8453152
	m.StepsLeft = c - 1
	Fn754(m, 2, b+864)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = 8445813
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 8526922
	m.StepsLeft = c - 1
	Fn754(m, 2, b+848)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 8426380
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 8526392
	m.StepsLeft = c - 1
	Fn754(m, 2, b+832)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 8449337
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 8527883
	m.StepsLeft = c - 1
	Fn754(m, 2, b+816)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 8515924
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = 8419170
	m.StepsLeft = c - 1
	Fn754(m, 2, b+800)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 8441229
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = 8526656
	m.StepsLeft = c - 1
	Fn754(m, 2, b+784)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = 8465105
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 8468865
	m.StepsLeft = c - 1
	Fn754(m, 2, b+768)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = 8440781
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 8498571
	m.StepsLeft = c - 1
	Fn754(m, 2, b+752)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 8526703
	m.StepsLeft = c - 1
	Fn754(m, 2, b+736)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 8391993
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 8533935
	m.StepsLeft = c - 1
	Fn754(m, 2, b+720)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = 8467654
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 8490608
	m.StepsLeft = c - 1
	Fn754(m, 2, b+704)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 8445659
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = 8527701
	m.StepsLeft = c - 1
	Fn754(m, 2, b+688)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = 8514280
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 8463077
	m.StepsLeft = c - 1
	Fn754(m, 2, b+672)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 8468444
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 8418477
	m.StepsLeft = c - 1
	Fn754(m, 2, b+656)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 8442925
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 8477681
	m.StepsLeft = c - 1
	Fn754(m, 2, b+640)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = 8392198
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8415036
	m.StepsLeft = c - 1
	Fn754(m, 2, b+624)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = 8445737
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8470027
	m.StepsLeft = c - 1
	Fn754(m, 2, b+608)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = 8447051
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 8394705
	m.StepsLeft = c - 1
	Fn754(m, 2, b+592)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 8392282
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 8526677
	m.StepsLeft = c - 1
	Fn754(m, 2, b+576)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 8485129
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 8527850
	m.StepsLeft = c - 1
	Fn754(m, 2, b+560)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 8416272
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 8461446
	m.StepsLeft = c - 1
	Fn754(m, 2, b+544)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 8456844
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8485252
	m.StepsLeft = c - 1
	Fn754(m, 2, b+528)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 8441300
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 8452967
	m.StepsLeft = c - 1
	Fn754(m, 2, b+512)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 8468236
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8419774
	m.StepsLeft = c - 1
	Fn754(m, 2, b+496)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 8392063
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 8419400
	m.StepsLeft = c - 1
	Fn754(m, 2, b+480)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 8425274
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8527873
	m.StepsLeft = c - 1
	Fn754(m, 2, b+464)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 8456186
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 8525650
	m.StepsLeft = c - 1
	Fn754(m, 2, b+448)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 8396475
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 8526387
	m.StepsLeft = c - 1
	Fn754(m, 2, b+432)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 8485517
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 8414801
	m.StepsLeft = c - 1
	Fn754(m, 2, b+416)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 8420626
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 8461181
	m.StepsLeft = c - 1
	Fn754(m, 2, b+400)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 8415132
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 8527861
	m.StepsLeft = c - 1
	Fn754(m, 2, b+384)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 8526606
	m.StepsLeft = c - 1
	Fn754(m, 2, b+368)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8445077
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 8553143
	m.StepsLeft = c - 1
	Fn754(m, 2, b+352)
	a = m.M
	c = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 8533619
	m.StepsLeft = c - 1
	Fn754(m, 2, b+336)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8394467
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 8423054
	m.StepsLeft = c - 1
	Fn754(m, 2, b+320)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8411679
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8391044
	m.StepsLeft = c - 1
	Fn754(m, 2, b+304)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 8392096
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8392988
	m.StepsLeft = c - 1
	Fn754(m, 2, b+288)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 8441350
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8440437
	m.StepsLeft = c - 1
	Fn754(m, 2, b+272)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8426099
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 8467930
	m.StepsLeft = c - 1
	Fn754(m, 2, b+256)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8424741
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8527886
	m.StepsLeft = c - 1
	Fn754(m, 2, b+240)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 8425307
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8444160
	m.StepsLeft = c - 1
	Fn754(m, 2, b+224)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8476758
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8441187
	m.StepsLeft = c - 1
	Fn754(m, 2, b+208)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8425242
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8527697
	m.StepsLeft = c - 1
	Fn754(m, 2, b+192)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8407562
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8447473
	m.StepsLeft = c - 1
	Fn754(m, 2, b+176)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 8442300
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8515722
	m.StepsLeft = c - 1
	Fn754(m, 2, b+160)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
k:
	if l0&16 == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn767(m, 2, 8453784)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8392380
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8416644
	m.StepsLeft = c - 1
	Fn754(m, 2, b+144)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8450241
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8436336
	m.StepsLeft = c - 1
	Fn754(m, 2, b+128)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8518088
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8417325
	m.StepsLeft = c - 1
	Fn754(m, 2, b+112)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8556825
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8416253
	m.StepsLeft = c - 1
	Fn754(m, 2, b+96)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
l:
	if l0&64 == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8462800
	m.StepsLeft = c - 1
	Fn752(m, 1, b+80)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8425677
	m.StepsLeft = c - 1
	Fn754(m, 1, b+64)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
m:
	if l0&128 == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn751(m)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn767(m, 2, 8462119)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8450517
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8462782
	m.StepsLeft = c - 1
	Fn754(m, 2, b+48)
	a = m.M
	c = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8449645
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8417307
	m.StepsLeft = c - 1
	Fn754(m, 2, b+32)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8449659
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8482400
	m.StepsLeft = c - 1
	Fn754(m, 2, b+16)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8442667
	*(*int32)(unsafe.Add(a, uint32(b))) = 8482377
	m.StepsLeft = c - 1
	Fn754(m, 2, b)
	a = m.M
	c = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn753(m)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
n:
	if f == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	if bx != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	by = Fn2725(m, 8573449, 21)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	m.G0 = b + 1584
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	n = Fn2725(m, 8572650, 12)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
h:
	g = 8402148
	goto i
}
func Fn732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, i, O, n, P, o, p, Q, c, R, j, S, k, T, x, l int32
	var U, q, e, y, z, A, B, r, C, D, E, s, F, G, V, g int32
	var d, f, W, H, t, u, v, X, Y, I, J, K, w, L, Z, aa int32
	var h int32
	N = m.G0
	i = N - 16
	m.G0 = i
	if l0 == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if O != 0 {
		c = l0
		goto d
	}
f:
	n = *(*int32)(unsafe.Add(b, _consts[6]))
	if n == 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if P != 0 {
		c = n
		goto d
	}
g:
	o = 0
	p = *(*int32)(unsafe.Add(b, _consts[7]))
	if p == o {
		h = o
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Q == 0 {
		h = o
		goto a
	}
	c = p
d:
	if c&3 == 0 {
		e = c
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if R != 0 {
		goto h
	}
	d = c - c
i:
	f = -396
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[8])))
	if d != W {
		goto l
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[9])))
	if c != H {
		goto m
	}
	w = 0
e:
	if w == 0 {
		goto n
	}
l:
	f = f + 12
	goto j
a:
	m.G0 = i + 16
	m.StepsLeft = a
	return h
c:
	d = g - c
	goto i
b:
	y = e + -5
	z = e + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(b, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto o
	}
	E = B
	s = r
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 1
	G = E + F
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if V != 0 {
		E = G
		s = s + F
		goto p
	}
	g = G
	goto c
h:
	j = c + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if S == 0 {
		g = j
		goto c
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if T == 0 {
		g = k
		goto c
	}
	x = 3
	l = c + x
	if l&x == 0 {
		e = l
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		g = l
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		g = q
		goto c
	}
	e = q
	goto b
n:
	aa = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[10])))
	h = aa
	goto a
k:
	if l1 != 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = c
	L = 0
	m.StepsLeft = a - 1
	Fn6840(m, L, 2, 8551399, i)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
	h = L
	goto a
m:
	t = c
	u = H
	v = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 0 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	I = 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[11]))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[11]))))
	if J == K {
		t = t + I
		u = u + I
		v = v + -1
		goto r
	}
	w = J - K
	goto e
s:
	w = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
q:
	m.StepsLeft = a
	return 0
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var dv, k, O, F, dw, bP, dx, bQ, bR, a5, a6, dy, a7, a8, a9, aC int32
	var ba, X, dz, bb, aD, bS, bT, aj, bU, bc, aE, dA, Y, bV, bW, bX int32
	var aF, x, P, t, f, h, b, u, y, Z, aG, ak, bY, bd, bZ, aH int32
	var b0, b1, be, dB, aI, b2, bf, b3, al, b4, b5, b6, dC, am, b7, b8 int32
	var b9, bg, ca, bh, bi, bj, cb, bk, an, ao, cc, bl, aJ, cd, ce, cf int32
	var aa, cg, bm, aK, bn, ch, Q, ab, aL, ci, cj, aM, ck, cl, cm, aN int32
	var cn, dD, bo, co, cp, dE, p, q, d, dF, dG, ap, dH, cq, dI, aq int32
	var dJ, aO, cr, cs, ct, cu, dK, dL, n, w, dM, dN, dO, ar, ac, ad int32
	var dP, cv, R, dQ, dR, as, dS, dT, dU, g, i, c, v, z, ae, aP int32
	var at, cw, bp, cx, aQ, cy, cz, bq, dV, aR, cA, br, cB, au, cC, cD int32
	var cE, dW, av, cF, cG, cH, bs, cI, bt, bu, bv, cJ, bw, aw, ax, cK int32
	var bx, aS, cL, cM, cN, af, cO, by, aT, bz, cP, S, ag, aU, cQ, cR int32
	var aV, cS, cT, cU, aW, cV, dX, bA, cW, cX, dY, r, s, j, dZ, bB int32
	var d0, aX, bC, d1, d2, d3, cY, d4, d5, C, bD, d6, d7, l, cZ, G int32
	var c0, c1, A, bE, d8, D, aY, d9, c2, E, bF, ay, H, c3, K, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ah, ei, c4, bG, ej, c5, bH, ek, c6 int32
	var bI, el, c7, bJ, em, c8, bK, en, c9, da, eo, db, ep, eq, er, es int32
	var ai, dc, et, eu, ev, ew, dd, ex, ey, ez, L, aZ, eA, eB, az, eC int32
	var de, eD, aA, eE, a0, df, dg, dh, di, eF, eG, a1, bL, bM, eH, dj int32
	var eI, dk, eJ, eK, dl, eL, dm, dn, eM, eN, do, eO, eP, eQ, aB, a2 int32
	var a3, bN, eR, dp, bO, dq, eS, N, eT, eU, o, I, dr, ds, B, a4 int32
	var dt, du, T, J, eV, U, V, W, eW, eX int32
	_ = eO
	dv = m.G0
	k = dv - 32
	m.G0 = k
	O = l3 & 48
	m.StepsLeft = e - 1
	F = Fn732(m, l4, l6)
	a = m.M
	e = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto h
	}
	if l2 == 0 {
		goto o
	}
	if l6 != 0 {
		goto A
	}
	if uint32(F) < 9 {
		goto A
	}
	bP = 0
	m.StepsLeft = e - 1
	Fn6840(m, bP, 8, 8418305, bP)
	a = m.M
	e = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto h
	}
o:
	if O != 0 {
		goto aq
	}
	bQ = 9160832
ar:
	bR = 0
	a8 = bQ
	a9 = base.B2i32(uint32(F) < 2)
	aC = 1
	ba = bR
	X = bR
B:
	if l5 != 0 {
		bb = 0
		goto as
	}
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l3&48)>>2))+uint32(_consts[12])))
	bb = dz
as:
	if uint32(l1) < 64 {
		aD = 128
		goto at
	}
	if l1 <= -1 {
		goto au
	}
	aD = l1 << 1
at:
	if F != 0 {
		goto av
	}
	bS = 3
aw:
	bT = l3 & 136
	if bT != 0 {
		goto ax
	}
	aj = 0
ay:
	if F != 0 {
		goto az
	}
	bU = 8388622
aA:
	if bT != 0 {
		goto aB
	}
	bc = 0
aC:
	m.StepsLeft = e - 1
	aE = Fn5415(m, aD&-8+24)
	a = m.M
	e = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aD
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(aE))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Y
	bV = 1
	bW = 4
	bX = l3 & 128
	aF = Y
	x = aE
	P = aD
	t = Y
aD:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(l1) <= uint32(aF) {
		goto aE
	}
	f = k + 24
	h = k + 20
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if l1 != b {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
a:
	if uint32(t) <= uint32(P+-40) {
		n = x
		w = P
		goto C
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dF&64 != 0 {
		goto D
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if dG != 1 {
		goto D
	}
	m.StepsLeft = e - 1
	ap = Fn5421(m, x, P, 1, 152)
	a = m.M
	e = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	cq = P + 128
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cq
	dI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dI & -513
	n = ap
	w = cq
C:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dM != -1 {
		goto aG
	}
	if l3&bW != 0 {
		U = n
		V = w
		W = t
		goto i
	}
	if l3&8 == 0 {
		goto aH
	}
	if aj == 0 {
		goto aI
	}
	base.MemoryCopy(m, n+t+16, bc, aj)
aI:
	U = n
	V = w
	W = t + aj
i:
	eW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aF = eW
	x = U
	P = V
	t = W
	goto aD
h:
	m.StepsLeft = e
	return 0
aJ:
	if O == 48 {
		goto aK
	}
	a5 = 9098752
aL:
	if 2 <= uint32(F) {
		goto aM
	}
	a6 = 0
	a8 = a6
	a9 = 1
	aC = a6
	ba = a5
	X = a6
	goto B
A:
	if O == 16 {
		goto o
	}
	if uint32(F) < 9 {
		goto aJ
	}
	goto o
aq:
	bQ = 9095584
	goto ar
aK:
	a5 = 9098624
	goto aL
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[13])))
	a7 = 0
	a8 = a7
	a9 = a7
	aC = a7
	ba = a5
	X = dy
	goto B
au:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(k))) = 8424523
	m.StepsLeft = e - 1
	Fn5345(m, 1, 8558695, k)
	a = m.M
	e = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bS = 8
	goto aw
ax:
	aj = bS
	goto ay
az:
	bU = 8550219
	goto aA
aB:
	bc = bU
	goto aC
j:
	if uint32(J) < 2 {
		goto aN
	}
	if J == 0 {
		goto aO
	}
	base.MemoryCopy(m, n+t+16, T, J)
aO:
	U = n
	V = w
	W = J + t
	goto i
p:
	if bX == 0 {
		T = ad
		J = ac
		goto j
	}
	if a9 != 0 {
		o = N
		goto q
	}
	if X == 0 {
		goto aP
	}
	if aC == 0 {
		o = N
		goto q
	}
	eT = *(*int32)(unsafe.Add(a, uint32(X+int32(uint32(N)>>4)&12)))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(eT+N&63<<1))))
	o = eU
q:
	I = 1
	switch base.I32_rotl(O, int32(28)) {
	case 0:
		goto aQ
	case 1, 2:
		goto aR
	case 3:
		goto aS
	default:
		B = I
	}
f:
	a4 = B
E:
	if a4 != 0 {
		goto aT
	}
	dt = aj
aU:
	if a4 != 0 {
		goto aV
	}
	du = bc
aW:
	T = du
	J = dt
	goto j
l:
	if aB == 0 {
		N = a2
		goto p
	}
	bN = n + 16
	eR = 38
	*(*uint8)(unsafe.Add(a, uint32(bN+t))) = uint8(eR)
	dp = t + 1
	bO = a3 & 65535
	if bO == 0 {
		goto aX
	}
	base.MemoryCopy(m, bN+dp, aB, bO)
aX:
	dq = dp + bO
	eS = 59
	*(*uint8)(unsafe.Add(a, uint32(bN+dq))) = uint8(eS)
	U = n
	V = w
	W = dq + 1
	goto i
e:
	do = n + t
	eO = 0
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(do)+20)) = uint8(eP)
	eQ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(do)+16)) = eQ
	U = n
	V = w
	W = t + 5
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ar
	dn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(dn)))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(dn)+8)))
	aB = eM
	a2 = R
	a3 = eN
	goto l
F:
	m.G0 = k + 32
	m.StepsLeft = e
	return dm
aE:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(x+t)+16)) = uint8(eL)
	dm = x
	goto F
aF:
	u = l1 - b
	switch F {
	case 0:
		goto aY
	default:
	case 9:
		goto aZ
	case 10:
		goto a0
	case 11:
		goto a1
	case 12:
		goto a2
	case 13:
		goto a3
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	p = b + 1
	q = dE
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	d = q
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
H:
	if aJ == 255 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
J:
	if ao != 255 {
		p = ce
		q = ao
		goto c
	}
	goto I
a3:
	Q = l0 + b
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 93 < uint32((ab+95)&255) {
		goto a4
	}
	if 1 < uint32(u) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
a2:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if uint32((aa+127)&255) < 31 {
		goto a6
	}
	if 28 < uint32((aa+32)&255) {
		goto a7
	}
a6:
	cg = 1
	bm = b + cg
	if uint32(cg) < uint32(u) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
a0:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if 93 < uint32((ao+95)&255) {
		goto a9
	}
	cc = 1
	bl = b + cc
	if uint32(cc) < uint32(u) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
a1:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if 125 < uint32((bj+127)&255) {
		goto bb
	}
	cb = 1
	bk = b + cb
	if uint32(cb) < uint32(u) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
aZ:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if 125 < uint32((bg+127)&255) {
		goto bd
	}
	ca = 1
	bh = b + ca
	if uint32(ca) < uint32(u) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
aY:
	y = l0 + b
	Z = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	aG = Z & 255
	if !(Z < 0) {
		p = b + 1
		q = aG
		goto c
	}
	if !(4294967233 < uint32(Z)) {
		*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
		*(*int32)(unsafe.Add(a, uint32(h))) = -1
		d = 0
		goto a
	}
	if 4294967263 < uint32(Z) {
		goto bf
	}
	if 1 < uint32(u) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bf:
	if 4294967279 < uint32(Z) {
		goto bh
	}
	if uint32(u) < 3 {
		goto bi
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(y+1))))
	if -65 < aH {
		aI = aH
		goto s
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	if -64 <= b0 {
		aI = aH
		goto s
	}
	b1 = aG << 12 & 61440
	be = aH&63<<6 | b1
	if 2047 < uint32(be) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bg:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(y+1))))
	if ak < -64 {
		goto bk
	}
	if ak <= -1 {
		goto bl
	}
	bd = 1
K:
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + b
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bk:
	bZ = aG << 6 & 1984
	if 127 < uint32(bZ) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bl:
	if !(4294967234 <= uint32(ak)) {
		bd = 2
		goto K
	}
	if uint32(ak) < 4294967285 {
		goto bn
	}
	bY = 2
bo:
	bd = bY
	goto K
bn:
	bY = 1
	goto bo
bm:
	p = b + 2
	q = bZ | ak&63
	goto c
bh:
	if 4294967284 < uint32(Z) {
		goto bp
	}
	if uint32(u) < 4 {
		goto bq
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(y+1))))
	if -65 < al {
		am = al
		goto m
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	if -65 < b4 {
		am = al
		goto m
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(y+3))))
	if -64 <= b5 {
		am = al
		goto m
	}
	b6 = al&63<<12 | aG<<18&1835008
	if 4293918719 < uint32(b6+-1114112) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bj:
	bf = b + 3
	b3 = be | b0&63
	if uint32(be) < 55296 {
		p = bf
		q = b3
		goto c
	}
	if 57343 < uint32(b1) {
		p = bf
		q = b3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bs:
	if uint32(u) < 3 {
		goto L
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	if -1 < b2 {
		goto L
	}
	if 50 < uint32((b2+62)&255) {
		goto bt
	}
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
s:
	if -1 < base.I32_extend8_s(aI) {
		goto t
	}
	if 50 < uint32((aI+62)&255) {
		goto bs
	}
	goto t
bi:
	if u != 2 {
		goto t
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	aI = dB
	goto s
bt:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
br:
	b9 = 63
	p = b + 4
	q = b4&b9<<6 | b5&b9 | b6
	goto c
bu:
	if u == 2 {
		goto M
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	if -1 < b7 {
		goto M
	}
	if 50 < uint32((b7+62)&255) {
		goto bv
	}
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
m:
	if -1 < base.I32_extend8_s(am) {
		goto u
	}
	if 50 < uint32((am+62)&255) {
		goto bu
	}
	goto u
bq:
	if uint32(u) < 2 {
		goto u
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	am = dC
	goto m
bv:
	if uint32(u) < 4 {
		goto N
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(y+3))))
	if -1 < b8 {
		goto N
	}
	if 50 < uint32((b8+62)&255) {
		goto bw
	}
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bd:
	p = b + 1
	q = bg
	goto c
be:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bh))))
	if uint32((bi+-64)&255) < 63 {
		goto bx
	}
	if 93 < uint32((bi+95)&255) {
		goto by
	}
bx:
	p = b + 2
	q = bg<<8 | bi
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bb:
	p = b + 1
	q = bj
	goto c
bc:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bk))))
	if uint32((an+-64)&255) < 63 {
		goto bz
	}
	if 93 < uint32((an+95)&255) {
		goto bA
	}
bz:
	p = b + 2
	q = bj<<8 | an
	goto c
bA:
	if an == 128 {
		goto bB
	}
	if an != 255 {
		*(*int32)(unsafe.Add(a, uint32(f))) = bk
		*(*int32)(unsafe.Add(a, uint32(h))) = -1
		d = 0
		goto a
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
a9:
	ce = b + 1
	cf = ao + -142
	if 18 < uint32(cf) {
		goto J
	}
	if int32(1)<<(uint(cf)%32)&262147 == 0 {
		goto J
	}
	goto I
ba:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bl))))
	if !(93 < uint32((aJ+95)&255)) {
		p = b + 2
		q = ao<<8 | aJ
		goto c
	}
	cd = aJ + -142
	if 18 < uint32(cd) {
		goto H
	}
	if int32(1)<<(uint(cd)%32)&262147 == 0 {
		goto H
	}
	goto G
a7:
	bn = b + 1
	ch = base.I32_extend8_s(aa)
	if -1 < ch {
		p = bn
		q = aa
		goto c
	}
	if uint32((ch+95)&255) < 63 {
		p = bn
		q = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
a8:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bm))))
	if aK == 127 {
		goto bC
	}
	if !(188 < uint32((aK+-64)&255)) {
		p = b + 2
		q = aa<<8 | aK
		goto c
	}
bC:
	if !(252 < uint32(aK)) {
		*(*int32)(unsafe.Add(a, uint32(f))) = bm
		*(*int32)(unsafe.Add(a, uint32(h))) = -1
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
a4:
	switch ab + -142 {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
	if ab == 160 {
		goto O
	}
	if ab == 255 {
		goto O
	}
	p = b + 1
	q = ab
	goto c
a5:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if uint32((aL+95)&255) < 94 {
		goto bF
	}
	if aL != 255 {
		goto bG
	}
	ci = 2
bH:
	if aL != 160 {
		goto bI
	}
	cj = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + b
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bF:
	p = b + 2
	q = ab<<8 | aL
	goto c
bG:
	ci = 1
	goto bH
bI:
	cj = ci
	goto bJ
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bE:
	if uint32(u) < 3 {
		goto bK
	}
	cm = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cm))))
	if uint32((aN+cm)&255) < 162 {
		bo = aN
		goto v
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if uint32((cn+1)&255) < 162 {
		bo = aN
		goto v
	}
	p = b + 3
	q = aN<<8 | cn | 9371648
	goto c
bD:
	if !(1 < uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
		*(*int32)(unsafe.Add(a, uint32(h))) = -1
		d = 0
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if uint32((aM+95)&255) < 63 {
		goto bL
	}
	if aM != 255 {
		goto bM
	}
	ck = 2
bN:
	if aM != 160 {
		goto bO
	}
	cl = 2
bP:
	*(*int32)(unsafe.Add(a, uint32(f))) = cl + b
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
bL:
	p = b + 2
	q = aM | 36352
	goto c
bM:
	ck = 1
	goto bN
bO:
	cl = ck
	goto bP
P:
	if uint32(u) < 3 {
		goto bQ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if cp == 160 {
		goto Q
	}
	if cp == 255 {
		goto Q
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
v:
	co = bo & 255
	if co == 160 {
		goto P
	}
	if co == 255 {
		goto P
	}
	goto R
bK:
	if u != 2 {
		goto R
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	bo = dD
	goto v
Q:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	d = 0
	goto a
D:
	m.StepsLeft = e - 1
	aq = Fn5419(m, P, 1, 152)
	a = m.M
	e = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto h
	}
	aO = P + 128
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	cr = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(aO) < uint32(cr) {
		goto bR
	}
	cs = cr
bS:
	ct = cs + 1
	if ct == 0 {
		goto bT
	}
	cu = 16
	base.MemoryCopy(m, aq+cu, x+cu, ct)
bT:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dK&64 != 0 {
		goto bU
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dL + -1
bU:
	n = aq
	w = aO
	goto C
bR:
	cs = aO
	goto bS
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if d == 38 {
		goto bV
	}
	ac = ar - aF
	ad = l0 + aF
	if base.B2i32(l3&bV == Y)&base.B2i32(d == 39) != 0 {
		T = ad
		J = ac
		goto j
	}
	if base.B2i32(l3&2 == Y)&base.B2i32(d == 34) != 0 {
		T = ad
		J = ac
		goto j
	}
	if aC != 0 {
		goto bW
	}
	if X == 0 {
		goto bX
	}
	dP = *(*int32)(unsafe.Add(a, uint32(X+int32(uint32(d)>>4)&12)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(dP+d&63<<1))))
	if cv != 65535 {
		R = cv
		goto S
	}
	T = ad
	J = ac
	goto j
aH:
	m.StepsLeft = e - 1
	Fn5416(m, n)
	a = m.M
	e = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, _consts[16]))
	dm = dO
	goto F
bV:
	if l5 != 0 {
		goto e
	}
	C = l0 + ar
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bD != 35 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C + 1
	m.StepsLeft = e - 1
	d6 = Fn734(m, k+16, k+28)
	a = m.M
	e = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto h
	}
	if d6 == -1 {
		goto e
	}
	if bX == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+28))
	switch int32(uint32(O) >> (uint(bW) % 32)) {
	default:
	case 1, 2:
		goto bZ
	case 3:
		goto b0
	}
	if 1114112 <= uint32(l) {
		goto e
	}
k:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	L = d8 - C
T:
	if uint32(L+2) <= uint32(w-t) {
		a1 = n
		bL = w
		goto U
	}
	aZ = L + 128
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if eA&64 != 0 {
		goto V
	}
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if eB != 1 {
		goto V
	}
	m.StepsLeft = e - 1
	az = Fn5421(m, n, w, 1, aZ&-8+24)
	a = m.M
	e = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	de = aZ + w
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = de
	eD = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = eD & -513
	a1 = az
	bL = de
U:
	bM = a1 + 16
	eH = 38
	*(*uint8)(unsafe.Add(a, uint32(bM+t))) = uint8(eH)
	dj = t + 1
	if L == 0 {
		goto b1
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	base.MemoryCopy(m, bM+dj, l0+eI, L)
b1:
	dk = L + dj
	eJ = 59
	*(*uint8)(unsafe.Add(a, uint32(bM+dk))) = uint8(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = L + eK + dl
	U = a1
	V = bL
	W = dk + dl
	goto i
bW:
	if 63 < uint32(d) {
		N = d
		goto p
	}
	cY = a8 + d*12
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(cY)+8)))
	d5 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aB = d5
	a2 = d
	a3 = d4
	goto l
S:
	dQ = *(*int32)(unsafe.Add(a, uint32(ba+int32(uint32(R)>>10)&16380)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+int32(uint32(R)>>4)&252)))
	as = dR + R&63*12
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dS != 0 {
		goto b2
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(as)+8)))
	dU = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aB = dU
	a2 = R
	a3 = dT
	goto l
bX:
	if 122879 < uint32(d) {
		N = d
		goto p
	}
	R = d
	goto S
b2:
	if uint32(l1) <= uint32(ar) {
		goto r
	}
	g = k + 24
	i = k + 28
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if l1 != c {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
b:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if dZ == -1 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aX = bB
b4:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bC = aX + 12
	if uint32(bB+d0*12) < uint32(bC) {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	if d1 != j {
		aX = bC
		goto b4
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aX+20))))
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	aB = d3
	a2 = R
	a3 = d2
	goto l
b3:
	v = l1 - c
	switch F {
	case 0:
		goto b5
	default:
	case 9:
		goto b6
	case 10:
		goto b7
	case 11:
		goto b8
	case 12:
		goto b9
	case 13:
		goto ca
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	r = c + 1
	s = dY
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	j = s
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
X:
	if aS == 255 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
Z:
	if ax != 255 {
		r = cM
		s = ax
		goto d
	}
	goto Y
ca:
	S = l0 + c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 93 < uint32((ag+95)&255) {
		goto cb
	}
	if 1 < uint32(v) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
b9:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((af+127)&255) < 31 {
		goto cd
	}
	if 28 < uint32((af+32)&255) {
		goto ce
	}
cd:
	cO = 1
	by = c + cO
	if uint32(cO) < uint32(v) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
b7:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if 93 < uint32((ax+95)&255) {
		goto cg
	}
	cK = 1
	bx = c + cK
	if uint32(cK) < uint32(v) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
b8:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if 125 < uint32((bv+127)&255) {
		goto ci
	}
	cJ = 1
	bw = c + cJ
	if uint32(cJ) < uint32(v) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
b6:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if 125 < uint32((bs+127)&255) {
		goto ck
	}
	cI = 1
	bt = c + cI
	if uint32(cI) < uint32(v) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
b5:
	z = l0 + c
	ae = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aP = ae & 255
	if !(ae < 0) {
		r = c + 1
		s = aP
		goto d
	}
	if !(4294967233 < uint32(ae)) {
		*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
		*(*int32)(unsafe.Add(a, uint32(i))) = -1
		j = 0
		goto b
	}
	if 4294967263 < uint32(ae) {
		goto cm
	}
	if 1 < uint32(v) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cm:
	if 4294967279 < uint32(ae) {
		goto co
	}
	if uint32(v) < 3 {
		goto cp
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if -65 < aQ {
		aR = aQ
		goto w
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if -64 <= cy {
		aR = aQ
		goto w
	}
	cz = aP << 12 & 61440
	bq = aQ&63<<6 | cz
	if 2047 < uint32(bq) {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cn:
	at = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if at < -64 {
		goto cr
	}
	if at <= -1 {
		goto cs
	}
	bp = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + c
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cr:
	cx = aP << 6 & 1984
	if 127 < uint32(cx) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cs:
	if !(4294967234 <= uint32(at)) {
		bp = 2
		goto aa
	}
	if uint32(at) < 4294967285 {
		goto cu
	}
	cw = 2
cv:
	bp = cw
	goto aa
cu:
	cw = 1
	goto cv
ct:
	r = c + 2
	s = cx | at&63
	goto d
co:
	if 4294967284 < uint32(ae) {
		goto cw
	}
	if uint32(v) < 4 {
		goto cx
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if -65 < au {
		av = au
		goto n
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if -65 < cC {
		av = au
		goto n
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	if -64 <= cD {
		av = au
		goto n
	}
	cE = au&63<<12 | aP<<18&1835008
	if 4293918719 < uint32(cE+-1114112) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cq:
	br = c + 3
	cB = bq | cy&63
	if uint32(bq) < 55296 {
		r = br
		s = cB
		goto d
	}
	if 57343 < uint32(cz) {
		r = br
		s = cB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cz:
	if uint32(v) < 3 {
		goto ab
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if -1 < cA {
		goto ab
	}
	if 50 < uint32((cA+62)&255) {
		goto cA
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
w:
	if -1 < base.I32_extend8_s(aR) {
		goto x
	}
	if 50 < uint32((aR+62)&255) {
		goto cz
	}
	goto x
cp:
	if v != 2 {
		goto x
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	aR = dV
	goto w
cA:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cy:
	cH = 63
	r = c + 4
	s = cC&cH<<6 | cD&cH | cE
	goto d
cB:
	if v == 2 {
		goto ac
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if -1 < cF {
		goto ac
	}
	if 50 < uint32((cF+62)&255) {
		goto cC
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
n:
	if -1 < base.I32_extend8_s(av) {
		goto y
	}
	if 50 < uint32((av+62)&255) {
		goto cB
	}
	goto y
cx:
	if uint32(v) < 2 {
		goto y
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	av = dW
	goto n
cC:
	if uint32(v) < 4 {
		goto ad
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	if -1 < cG {
		goto ad
	}
	if 50 < uint32((cG+62)&255) {
		goto cD
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cD:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
ck:
	r = c + 1
	s = bs
	goto d
cl:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bt))))
	if uint32((bu+-64)&255) < 63 {
		goto cE
	}
	if 93 < uint32((bu+95)&255) {
		goto cF
	}
cE:
	r = c + 2
	s = bs<<8 | bu
	goto d
cF:
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
ci:
	r = c + 1
	s = bv
	goto d
cj:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bw))))
	if uint32((aw+-64)&255) < 63 {
		goto cG
	}
	if 93 < uint32((aw+95)&255) {
		goto cH
	}
cG:
	r = c + 2
	s = bv<<8 | aw
	goto d
cH:
	if aw == 128 {
		goto cI
	}
	if aw != 255 {
		*(*int32)(unsafe.Add(a, uint32(g))) = bw
		*(*int32)(unsafe.Add(a, uint32(i))) = -1
		j = 0
		goto b
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cg:
	cM = c + 1
	cN = ax + -142
	if 18 < uint32(cN) {
		goto Z
	}
	if int32(1)<<(uint(cN)%32)&262147 == 0 {
		goto Z
	}
	goto Y
ch:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bx))))
	if !(93 < uint32((aS+95)&255)) {
		r = c + 2
		s = ax<<8 | aS
		goto d
	}
	cL = aS + -142
	if 18 < uint32(cL) {
		goto X
	}
	if int32(1)<<(uint(cL)%32)&262147 == 0 {
		goto X
	}
	goto W
ce:
	bz = c + 1
	cP = base.I32_extend8_s(af)
	if -1 < cP {
		r = bz
		s = af
		goto d
	}
	if uint32((cP+95)&255) < 63 {
		r = bz
		s = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cf:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+by))))
	if aT == 127 {
		goto cJ
	}
	if !(188 < uint32((aT+-64)&255)) {
		r = c + 2
		s = af<<8 | aT
		goto d
	}
cJ:
	if !(252 < uint32(aT)) {
		*(*int32)(unsafe.Add(a, uint32(g))) = by
		*(*int32)(unsafe.Add(a, uint32(i))) = -1
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cb:
	switch ag + -142 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
	if ag == 160 {
		goto ae
	}
	if ag == 255 {
		goto ae
	}
	r = c + 1
	s = ag
	goto d
cc:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if uint32((aU+95)&255) < 94 {
		goto cM
	}
	if aU != 255 {
		goto cN
	}
	cQ = 2
cO:
	if aU != 160 {
		goto cP
	}
	cR = 2
cQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = cR + c
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cM:
	r = c + 2
	s = ag<<8 | aU
	goto d
cN:
	cQ = 1
	goto cO
cP:
	cR = cQ
	goto cQ
ae:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cL:
	if uint32(v) < 3 {
		goto cR
	}
	cU = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S+cU))))
	if uint32((aW+cU)&255) < 162 {
		bA = aW
		goto z
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if uint32((cV+1)&255) < 162 {
		bA = aW
		goto z
	}
	r = c + 3
	s = aW<<8 | cV | 9371648
	goto d
cK:
	if !(1 < uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
		*(*int32)(unsafe.Add(a, uint32(i))) = -1
		j = 0
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if uint32((aV+95)&255) < 63 {
		goto cS
	}
	if aV != 255 {
		goto cT
	}
	cS = 2
cU:
	if aV != 160 {
		goto cV
	}
	cT = 2
cW:
	*(*int32)(unsafe.Add(a, uint32(g))) = cT + c
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
cS:
	r = c + 2
	s = aV | 36352
	goto d
cT:
	cS = 1
	goto cU
cV:
	cT = cS
	goto cW
af:
	if uint32(v) < 3 {
		goto cX
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if cX == 160 {
		goto ag
	}
	if cX == 255 {
		goto ag
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
z:
	cW = bA & 255
	if cW == 160 {
		goto af
	}
	if cW == 255 {
		goto af
	}
	goto ah
cR:
	if v != 2 {
		goto ah
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	bA = dX
	goto z
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	j = 0
	goto b
bY:
	D = 0
	aY = bD
cY:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32((aY+-48)&255) < 10 {
		goto cZ
	}
	if 25 < uint32((aY&-33+-65)&255) {
		goto c0
	}
cZ:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bV+ar+D))))
	D = D + 1
	aY = d9
	goto cY
bZ:
	G = 1
	switch base.I32_rotl(O, int32(28)) {
	case 0:
		goto c1
	case 1, 2:
		goto c2
	case 3:
		goto c3
	default:
		A = G
	}
g:
	bE = A
ai:
	if bE == 0 {
		goto e
	}
	goto k
b0:
	if uint32(l+-32) < 95 {
		goto k
	}
	if l == 11 {
		goto c4
	}
	if uint32(l+-9) < 4 {
		goto k
	}
c4:
	if uint32(l+-1114112) < 4293853344 {
		goto e
	}
	cZ = 65534
	if l&cZ == cZ {
		goto e
	}
	if uint32(l+-64976) < 32 {
		goto e
	}
	goto k
c2:
	if uint32(l+-32) < 55264 {
		A = G
		goto g
	}
	if 13 < uint32(l) {
		goto c5
	}
	if int32(1)<<(uint(l)%32)&9728 != 0 {
		A = G
		goto g
	}
c5:
	A = base.B2i32(uint32(l+-65536) < 4294967294) & base.B2i32(uint32(l+-57344) < 1056768)
	goto g
c3:
	if uint32(l+-32) < 95 {
		A = G
		goto g
	}
	if uint32(l+-160) < 55136 {
		A = G
		goto g
	}
	if base.B2i32(l != 11)&base.B2i32(uint32(l+-9) < 5) != 0 {
		A = G
		goto g
	}
	c0 = 0
	if uint32(l+-1114112) < 4293910528 {
		A = c0
		goto g
	}
	c1 = 65534
	if l&c1 == c1 {
		A = c0
		goto g
	}
	bE = base.B2i32(uint32(l+-65008) < 4294967264)
	goto ai
c1:
	if uint32(l+-32) < 95 {
		A = G
		goto g
	}
	if 13 < uint32(l) {
		goto c6
	}
	if int32(1)<<(uint(l)%32)&9728 != 0 {
		A = G
		goto g
	}
c6:
	if uint32(l+-160) < 55136 {
		A = G
		goto g
	}
	bE = base.B2i32(uint32(l+-57344) < 1056768)
	goto ai
c0:
	if aY&255 != 59 {
		goto e
	}
	if D == 0 {
		goto e
	}
	c2 = 0
	E = 5381
	bF = c2
	ay = c2
c7:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	H = C + bF
	c3 = D + ay
	if uint32(c3) < 8 {
		goto c8
	}
	K = 33
	ea = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	eb = int32(*(*int8)(unsafe.Add(a, uint32(H+1))))
	ec = int32(*(*int8)(unsafe.Add(a, uint32(H+2))))
	ed = int32(*(*int8)(unsafe.Add(a, uint32(H+3))))
	ee = int32(*(*int8)(unsafe.Add(a, uint32(H+4))))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(H+5))))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(H+6))))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(H+7))))
	E = (((((((E*K+ea)*K+eb)*K+ec)*K+ed)*K+ee)*K+ef)*K+eg)*K + eh
	bF = bF + 8
	ay = ay + -8
	goto c7
aj:
	if dd != -1 {
		L = D
		goto T
	}
	if bD != 97 {
		goto e
	}
	if O != 32 {
		goto e
	}
	if D != 4 {
		goto e
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ex != 112 {
		goto e
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if ey != 111 {
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	if ez != 115 {
		goto e
	}
	L = D
	goto T
c8:
	ah = C - ay
	switch c3 {
	default:
		db = E
	case 1:
		goto c9
	case 2:
		c8 = E
		bK = ah
		goto ak
	case 3:
		goto da
	case 4:
		c6 = E
		bI = ah
		goto al
	case 5:
		goto db
	case 6:
		c4 = E
		bG = ah
		goto am
	case 7:
		goto dc
	}
dd:
	ep = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(bb)))
	er = base.I32_rem_u_s(db|-2147483648, eq)
	es = *(*int32)(unsafe.Add(a, uint32(ep+er<<2)))
	ai = es
de:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dc != 0 {
		goto df
	}
	dd = -1
	goto aj
an:
	eo = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	db = c9*33 + eo
	goto dd
ak:
	en = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	c9 = c8*33 + en
	da = bK + 1
	goto an
ao:
	em = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	c8 = c7*33 + em
	bK = bJ + 1
	goto ak
al:
	el = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	c7 = c6*33 + el
	bJ = bI + 1
	goto ao
ap:
	ek = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	c6 = c5*33 + ek
	bI = bH + 1
	goto al
am:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	c5 = c4*33 + ej
	bH = bG + 1
	goto ap
dc:
	ei = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	c4 = E*33 + ei
	bG = C - ay + 1
	goto am
c9:
	c9 = E
	da = ah
	goto an
da:
	c7 = E
	bJ = ah
	goto ao
db:
	c5 = E
	bH = ah
	goto ap
df:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(ai+4))))
	if D != et {
		goto dg
	}
	m.StepsLeft = e - 1
	eu = Fn7207(m, C, dc, D)
	a = m.M
	e = m.StepsLeft
	if eu == 0 {
		ev = *(*int32)(unsafe.Add(a, uint32(ai+8)))
		*(*int32)(unsafe.Add(a, uint32(k+28))) = ev
		ew = *(*int32)(unsafe.Add(a, uint32(ai+12)))
		*(*int32)(unsafe.Add(a, uint32(k+16))) = ew
		dd = 0
		goto aj
	}
dg:
	ai = ai + 16
	goto de
V:
	m.StepsLeft = e - 1
	aA = Fn5419(m, w, 1, aZ&-8+24)
	a = m.M
	e = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto h
	}
	a0 = aZ + w
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 94489280513
	df = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(a0) < uint32(df) {
		goto dh
	}
	dg = df
di:
	dh = dg + 1
	if dh == 0 {
		goto dj
	}
	di = 16
	base.MemoryCopy(m, aA+di, n+di, dh)
dj:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if eF&64 != 0 {
		goto dk
	}
	eG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = eG + -1
dk:
	a1 = aA
	bL = a0
	goto U
dh:
	dg = a0
	goto di
aP:
	if 125 < uint32(N) {
		T = ad
		J = ac
		goto j
	}
	o = N
	goto q
aR:
	if uint32(o+-32) < 55264 {
		B = I
		goto f
	}
	if 13 < uint32(o) {
		goto dl
	}
	if int32(1)<<(uint(o)%32)&9728 != 0 {
		B = I
		goto f
	}
dl:
	B = base.B2i32(uint32(o+-65536) < 4294967294) & base.B2i32(uint32(o+-57344) < 1056768)
	goto f
aS:
	if uint32(o+-32) < 95 {
		B = I
		goto f
	}
	if uint32(o+-160) < 55136 {
		B = I
		goto f
	}
	if base.B2i32(o != 11)&base.B2i32(uint32(o+-9) < 5) != 0 {
		B = I
		goto f
	}
	dr = 0
	if uint32(o+-1114112) < 4293910528 {
		B = dr
		goto f
	}
	ds = 65534
	if o&ds == ds {
		B = dr
		goto f
	}
	a4 = base.B2i32(uint32(o+-65008) < 4294967264)
	goto E
aQ:
	if uint32(o+-32) < 95 {
		B = I
		goto f
	}
	if 13 < uint32(o) {
		goto dm
	}
	if int32(1)<<(uint(o)%32)&9728 != 0 {
		B = I
		goto f
	}
dm:
	if uint32(o+-160) < 55136 {
		B = I
		goto f
	}
	a4 = base.B2i32(uint32(o+-57344) < 1056768)
	goto E
aT:
	dt = ac
	goto aU
aV:
	du = ad
	goto aW
aN:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(n+t)+16)) = uint8(eV)
	U = n
	V = w
	W = t + 1
	goto i
}
func Fn759(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ca, c, cb, cc, cd, ce, d, C, cf, cg, ch, ci, cj, w, ck, U int32
	var aQ, cl, cm, D, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, aR, cE, cF, cG, aS, aT, cH, aU, aV, cI, aW int32
	var aX, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, aY, c4, c5, c6, V, c7, c8, c9, da, aZ int32
	var db, a0, dc, dd, de, df, dg, dh, a1, a2, di, dj, a3, a4, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, a5, a6, a7, du, dv, dw, E, dx int32
	var F, dy, a8, G, dz, W, r, a9, ba, bb, bc, X, bd, be, bf, Y int32
	var bg, bh, dA, x, Z, dB, dC, dD, dE, dF, bi, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, aa, H, d2, ab, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, ac, I, eg, ad, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, J, bj, ae, ev, bk, bl, ew, K, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, af, ag, bm, i, e, y, bn int32
	var n, eK, eL, eM, eN, eO, eP, eQ, eR, s, eS, bo, ah, eT, bp, ai int32
	var eU, bq, aj, eV, br, ak, eW, bs, al, eX, bt, bu, eY, am, bv, eZ int32
	var bw, bx, L, e0, an, e1, e2, N, e3, e4, e5, ao, ap, by, j, f int32
	var z, bz, o, e6, e7, e8, e9, fa, fb, fc, fd, t, fe, bA, aq, ff int32
	var bB, ar, fg, bC, as, fh, bD, at, fi, bE, au, fj, bF, bG, fk, av int32
	var bH, fl, bI, bJ, O, fm, aw, fn, fo, P, fp, fq, fr, fs, ax, ay int32
	var bK, k, g, A, bL, p, ft, fu, fv, fw, fx, fy, fz, fA, u, fB int32
	var bM, az, fC, bN, aA, fD, bO, aB, fE, bP, aC, fF, bQ, aD, fG, bR int32
	var bS, fH, aE, bT, fI, bU, bV, Q, fJ, aF, fK, fL, R, fM, fN, bW int32
	var fO, aG, aH, bX, l, h, B, bY, q, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, v, fX, bZ, aI, fY, b0, aJ, fZ, b1, aK, f0, b2, aL, f1, b3 int32
	var aM, f2, b4, b5, f3, aN, b6, f4, b7, b8, S, f5, aO, f6, f7, T int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh int32
	var b9, hi, hj, aP, hk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cd, ck, cn, cr, ct, cK, cN, cQ, cV, c8, do, dq, ds, du, dC, dK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dQ, d7, en, eC, eJ, fs, gm, gq, gs, gu, gw, gy, gA, gC, gE, gG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gI, gK, gM, gO, gQ, gT, gV, gX, gZ, g1, g3, g5, g7, g9, hb, hd
	_ = hg
	ca = m.G0
	c = ca - 768
	m.G0 = c
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	if cb != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn758(m)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
V:
	if l0&1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	C = Fn757(m, 97)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	if cg != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn760(m, 1)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	if ci != 0 {
		goto e
	}
	cj = m.G0
	w = cj - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	b9 = 1000000000
	m.StepsLeft = b - 1
	ck = Fn6949(m, 0, b9, w+8)
	a = m.M
	b = m.StepsLeft
	hi = *(*int64)(unsafe.Add(a, uint32(w)+8))
	hj = base.I64_div_u_s(hi, b9)
	m.G0 = w + 16
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = hj
	U = c + 712
	aP = *(*int64)(unsafe.Add(a, uint32(c+760)))
	if uint64(aP+-67908586878892801) < 18310926899920143615 {
		goto W
	}
	aQ = 0
	m.StepsLeft = b - 1
	Fn7058(m, aP, aQ, c+744, c+748, aQ, c+752)
	a = m.M
	b = m.StepsLeft
	hk = int64(*(*int32)(unsafe.Add(a, uint32(U)+36)))
	m.StepsLeft = b - 1
	cl = Fn7057(m, aP+hk, U)
	a = m.M
	b = m.StepsLeft
	if -1 < cl {
		D = U
		goto X
	}
W:
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = 61
	D = cm
X:
	m.StepsLeft = b - 1
	cn = Fn2725(m, 8566311, 41)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cp != 3 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cq != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	cr = Fn2725(m, 8540692, 9009)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
Y:
	cv = *(*int32)(unsafe.Add(a, _consts[5]))
	if cv != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 8555299
	m.StepsLeft = b - 1
	Fn750(m, 8579875, c+688)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
Z:
	m.StepsLeft = b - 1
	Fn761(m)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 8461880
	m.StepsLeft = b - 1
	Fn754(m, 2, c+672)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = 10409168
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 8481452
	m.StepsLeft = b - 1
	Fn754(m, 2, c+656)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = 8553842
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 8461874
	m.StepsLeft = b - 1
	Fn754(m, 2, c+640)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = 8564282
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 8498429
	m.StepsLeft = b - 1
	Fn754(m, 2, c+608)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	if aR == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 8529089
	m.StepsLeft = b - 1
	Fn754(m, 2, c+592)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = 8507547
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 8401138
	m.StepsLeft = b - 1
	Fn754(m, 2, c+576)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = 8515727
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 8469622
	m.StepsLeft = b - 1
	Fn754(m, 2, c+560)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 8488382
	aS = *(*int32)(unsafe.Add(a, _consts[20]))
	if aS != 0 {
		goto ab
	}
	aT = 8560895
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = aT
	m.StepsLeft = b - 1
	Fn754(m, 2, c+544)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 8423779
	aU = *(*int32)(unsafe.Add(a, _consts[21]))
	if aU != 0 {
		goto ad
	}
	aV = 8560895
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = aV
	m.StepsLeft = b - 1
	Fn754(m, 2, c+528)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 8504644
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	if aW != 0 {
		goto af
	}
	aX = 8560895
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = aX
	m.StepsLeft = b - 1
	Fn754(m, 2, c+512)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 20250925
	m.StepsLeft = b - 1
	cK = Fn536(m, c+712, 10, 8513758, c+496)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 8529121
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = c + 712
	m.StepsLeft = b - 1
	Fn754(m, 2, c+480)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 20250925
	m.StepsLeft = b - 1
	cN = Fn536(m, c+712, 10, 8513758, c+464)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 8455655
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = c + 712
	m.StepsLeft = b - 1
	Fn754(m, 2, c+448)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 420250925
	m.StepsLeft = b - 1
	cQ = Fn536(m, c+712, 10, 8513758, c+432)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 8455640
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = c + 712
	m.StepsLeft = b - 1
	Fn754(m, 2, c+416)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 8522308
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 8498711
	m.StepsLeft = b - 1
	Fn754(m, 2, c+400)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 8522292
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 8498732
	m.StepsLeft = b - 1
	Fn754(m, 2, c+384)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 32
	m.StepsLeft = b - 1
	cV = Fn536(m, c+712, 10, 8414571, c+368)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 8476741
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = c + 712
	m.StepsLeft = b - 1
	Fn754(m, 2, c+352)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 8448630
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 8498752
	m.StepsLeft = b - 1
	Fn754(m, 2, c+336)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 8507547
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 8390653
	m.StepsLeft = b - 1
	Fn754(m, 2, c+320)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 8507547
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 8473430
	m.StepsLeft = b - 1
	Fn754(m, 2, c+304)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[23]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 8443296
	if c3 == c1 {
		goto ah
	}
	aY = 8507547
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = aY
	m.StepsLeft = b - 1
	Fn754(m, 2, c+288)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if c6 != 0 {
		goto aj
	}
	V = c5
ak:
	if V == 0 {
		goto al
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c7
	m.StepsLeft = b - 1
	c8 = Fn5312(m, c+760, 0, 8428928, c+272)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+760))
	a0 = da
am:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8401222
	m.StepsLeft = b - 1
	Fn754(m, 2, c+256)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+760))
	m.StepsLeft = b - 1
	Fn5416(m, dd)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 8417347
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 8507547
	m.StepsLeft = b - 1
	Fn754(m, 2, c+240)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 8507718
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8401295
	m.StepsLeft = b - 1
	Fn754(m, 2, c+224)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 8507547
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8401263
	m.StepsLeft = b - 1
	Fn754(m, 2, c+208)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a1 != 0 {
		goto an
	}
	a2 = 11249224
ao:
	m.StepsLeft = b - 1
	Fn762(m, 8420206, a2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn762(m, 8413051, 11164880)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a3 != 0 {
		goto ap
	}
	a4 = 11164924
aq:
	m.StepsLeft = b - 1
	Fn762(m, 8416692, a4)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn760(m, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, _consts[5]))
	if dn != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	do = Fn2725(m, 8566353, 42)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dq = Fn2725(m, 8573557, 6107)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
ar:
	m.StepsLeft = b - 1
	ds = Fn2725(m, 8550410, 61)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a5 != 0 {
		goto as
	}
	a6 = 8549705
at:
	if a5 != 0 {
		goto au
	}
	a7 = 6
av:
	m.StepsLeft = b - 1
	du = Fn2725(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if d&3 == 0 {
		r = d
		goto b
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dw != 0 {
		goto aw
	}
	Z = d - d
ax:
	dB = *(*int32)(unsafe.Add(a, _consts[5]))
	if dB == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	dC = Fn2725(m, d, Z)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
az:
	m.StepsLeft = b - 1
	Fn761(m)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bi&64 != 0 {
		goto d
	}
	if bi&128 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn7239(m, C)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn174(m)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if l0&4 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn763(m)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if dJ != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	dK = Fn2725(m, 8579910, 23)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
aD:
	if l0&8 != 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, _consts[5]))
	if dP != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	dQ = Fn2725(m, 8579779, 18)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
aF:
	m.StepsLeft = b - 1
	Fn682(m, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
r:
	if l0&16 == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, _consts[5]))
	if em != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	en = Fn2725(m, 8579682, 21)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
aH:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8479650
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8490071
	m.StepsLeft = b - 1
	Fn752(m, 2, c+112)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, _consts[27]))
	J = eu
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if bj == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ae = Fn5425(m, bj)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bk = 61
	m.StepsLeft = b - 1
	bl = Fn7212(m, ae, bk)
	a = m.M
	b = m.StepsLeft
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if ew == bk {
		goto aJ
	}
	K = 0
aK:
	if K == 0 {
		goto aL
	}
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ae
	m.StepsLeft = b - 1
	Fn754(m, 2, c+96)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
aL:
	m.StepsLeft = b - 1
	Fn5416(m, ae)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	J = J + 4
	goto aI
U:
	m.StepsLeft = b - 1
	cd = Fn2725(m, 8580593, 10)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce == 0 {
		goto V
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+708)) = 8555299
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 8455532
	m.StepsLeft = b - 1
	Fn754(m, 2, c+704)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto Z
f:
	m.StepsLeft = b - 1
	ct = Fn2725(m, 8535230, 5461)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto Y
ab:
	aT = aS
	goto ac
ad:
	aV = aU
	goto ae
af:
	aX = aW
	goto ag
ah:
	aY = 8507718
	goto ai
al:
	m.StepsLeft = b - 1
	aZ = Fn5425(m, 8507547)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = aZ
	a0 = aZ
	goto am
aj:
	V = 10433196
	goto ak
an:
	a2 = a1
	goto ao
ap:
	a4 = a3
	goto aq
as:
	a6 = 8581385
	goto at
au:
	a7 = 1
	goto av
c:
	Z = x - d
	goto ax
b:
	a9 = r + -5
	ba = r + -4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 4
	bc = a9 + bb
	X = ba + bb
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = X
		goto aM
	}
	bf = bc
	Y = X
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dA != 0 {
		bf = bh
		Y = Y + bg
		goto aN
	}
	x = bh
	goto c
aw:
	E = d + 1
	if E&3 == 0 {
		r = E
		goto b
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if dx == 0 {
		x = E
		goto c
	}
	F = d + 2
	if F&3 == 0 {
		r = F
		goto b
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dy == 0 {
		x = F
		goto c
	}
	a8 = 3
	G = d + a8
	if G&a8 == 0 {
		r = G
		goto b
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dz == 0 {
		x = G
		goto c
	}
	W = d + 4
	if W&3 != 0 {
		x = W
		goto c
	}
	r = W
	goto b
ay:
	m.StepsLeft = b - 1
	Fn476(m, d, Z)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5416(m, C)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto d
q:
	dW = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Fn5199(m, c+712, dW, 0, 1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5260(m, c+712, 11250896, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5277(m, c+712, 5, 141, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+732))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+728))
	aa = d0 * 24
	H = d1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto aP
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if d2 == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	if d3 != 0 {
		goto aQ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if d4 == 0 {
		goto u
	}
aQ:
	m.StepsLeft = b - 1
	Fn749(m, ab)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
u:
	aa = aa + -24
	H = H + 24
	goto aO
aB:
	if l0&8 == 0 {
		goto r
	}
	goto q
aC:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8453974
	m.StepsLeft = b - 1
	Fn752(m, 1, c+192)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8482688
	m.StepsLeft = b - 1
	Fn752(m, 1, c+176)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aF
aP:
	d6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if d6 != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	d7 = Fn2725(m, 8579704, 28)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
aS:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8487792
	m.StepsLeft = b - 1
	Fn752(m, 1, c+144)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+732))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+728))
	ac = ee * 24
	I = ef
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto aU
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if eg == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	if eh != 0 {
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if ei != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn749(m, ad)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
g:
	ac = ac + -24
	I = I + 24
	goto aT
aR:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8423625
	m.StepsLeft = b - 1
	Fn752(m, 1, c+160)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto aS
aU:
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5251(m, c+712)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto r
s:
	if l0&32 == 0 {
		goto v
	}
	eB = *(*int32)(unsafe.Add(a, _consts[5]))
	if eB != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	eC = Fn2725(m, 8579733, 23)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
aW:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8479650
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8490071
	m.StepsLeft = b - 1
	Fn752(m, 2, c+64)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = 11252608
	af = 8530373
	ag = 8
	bm = 0
	i = 5381
	e = bm
	y = bm
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = ag + y
	if uint32(bn) < 8 {
		goto aY
	}
	n = 33
	eK = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	eL = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	eM = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	eN = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	eO = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	eP = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	eR = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	i = (((((((i*n+eK)*n+eL)*n+eM)*n+eN)*n+eO)*n+eP)*n+eQ)*n + eR
	e = e + 8
	y = y + -8
	goto aX
aG:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8404154
	m.StepsLeft = b - 1
	Fn752(m, 1, c+128)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aH
t:
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto s
aJ:
	K = bl
	goto aK
v:
	if l0&2 == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn763(m)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn728(m, -33)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
aZ:
	if l0&64 == 0 {
		goto h
	}
	gl = *(*int32)(unsafe.Add(a, _consts[5]))
	if gl != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	gm = Fn2725(m, 8579757, 21)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn760(m, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gq = Fn2725(m, 8573438, 4)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gs = Fn2725(m, 8569153, 69)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gu = Fn2725(m, 8569419, 68)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gw = Fn2725(m, 8573305, 55)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gy = Fn2725(m, 8573443, 5)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gA = Fn2725(m, 8534701, 3)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gC = Fn2725(m, 8570391, 64)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gE = Fn2725(m, 8569590, 63)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gG = Fn2725(m, 8580249, 53)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gI = Fn2725(m, 8573443, 5)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gK = Fn2725(m, 8534701, 3)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gM = Fn2725(m, 8569231, 78)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gO = Fn2725(m, 8580152, 47)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gQ = Fn2725(m, 8573443, 5)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn761(m)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
h:
	hf = *(*int32)(unsafe.Add(a, _consts[5]))
	if hf != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	hg = Fn2725(m, 8534765, 20)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
a1:
	m.G0 = c + 768
	m.StepsLeft = b
	return
aV:
	m.StepsLeft = b - 1
	Fn751(m)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8424075
	m.StepsLeft = b - 1
	Fn752(m, 1, c+80)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aW
i:
	ao = 8531456
	ap = 13
	by = 0
	j = 5381
	f = by
	z = by
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = ap + z
	if uint32(bz) < 8 {
		goto a3
	}
	o = 33
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))))
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	fa = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	fb = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	fc = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	fd = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	j = (((((((j*o+e6)*o+e7)*o+e8)*o+e9)*o+fa)*o+fb)*o+fc)*o + fd
	f = f + 8
	z = z + -8
	goto a2
a4:
	if N == 0 {
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if e3 != 6 {
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8530373
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e4 + 16
	m.StepsLeft = b - 1
	Fn754(m, 2, c+48)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto i
aY:
	s = af - y
	switch bn {
	default:
		am = i
	case 1:
		goto a5
	case 2:
		bs = i
		al = s
		goto w
	case 3:
		goto a6
	case 4:
		bq = i
		aj = s
		goto x
	case 5:
		goto a7
	case 6:
		bo = i
		ah = s
		goto y
	case 7:
		goto a8
	}
a9:
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	eZ = *(*int32)(unsafe.Add(a, _consts[46]))
	bw = bv + (eZ|am)<<2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != -1 {
		goto bb
	}
	N = 0
bc:
	goto a4
z:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	am = bt*33 + eY
	goto a9
w:
	eX = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bt = bs*33 + eX
	bu = al + 1
	goto z
A:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bs = br*33 + eW
	al = ak + 1
	goto w
x:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	br = bq*33 + eV
	ak = aj + 1
	goto A
B:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bq = bp*33 + eU
	aj = ai + 1
	goto x
y:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bp = bo*33 + eT
	ai = ah + 1
	goto B
a8:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	bo = i*33 + eS
	ah = af - y + 1
	goto y
a5:
	bt = i
	bu = s
	goto z
a6:
	br = i
	ak = s
	goto A
a7:
	bp = i
	ai = s
	goto B
bb:
	L = bv + bx
	e0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if e0 != am|-2147483648 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if an == 0 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if e1 != ag {
		goto j
	}
	m.StepsLeft = b - 1
	e2 = Fn7207(m, an+16, af, ag)
	a = m.M
	b = m.StepsLeft
	if e2 == 0 {
		N = L
		goto bc
	}
j:
	bw = L + 12
	goto ba
k:
	fs = 11252608
	ax = 8525103
	ay = 13
	bK = 0
	k = 5381
	g = bK
	A = bK
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = ay + A
	if uint32(bL) < 8 {
		goto be
	}
	p = 33
	ft = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	fu = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	fv = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))))
	fw = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
	fx = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	fy = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))))
	fz = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))))
	fA = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	k = (((((((k*p+ft)*p+fu)*p+fv)*p+fw)*p+fx)*p+fy)*p+fz)*p + fA
	g = g + 8
	A = A + -8
	goto bd
bf:
	if P == 0 {
		goto k
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if fp != 6 {
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8531456
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fq + 16
	m.StepsLeft = b - 1
	Fn754(m, 2, c+32)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto k
a3:
	t = ao - z
	switch bz {
	default:
		av = j
	case 1:
		goto bg
	case 2:
		bE = j
		au = t
		goto C
	case 3:
		goto bh
	case 4:
		bC = j
		as = t
		goto D
	case 5:
		goto bi
	case 6:
		bA = j
		aq = t
		goto E
	case 7:
		goto bj
	}
bk:
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	fl = *(*int32)(unsafe.Add(a, _consts[46]))
	bI = bH + (fl|av)<<2
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ != -1 {
		goto bm
	}
	P = 0
bn:
	goto bf
F:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	av = bF*33 + fk
	goto bk
C:
	fj = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bF = bE*33 + fj
	bG = au + 1
	goto F
G:
	fi = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bE = bD*33 + fi
	au = at + 1
	goto C
D:
	fh = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bD = bC*33 + fh
	at = as + 1
	goto G
H:
	fg = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bC = bB*33 + fg
	as = ar + 1
	goto D
E:
	ff = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bB = bA*33 + ff
	ar = aq + 1
	goto H
bj:
	fe = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	bA = j*33 + fe
	aq = ao - z + 1
	goto E
bg:
	bF = j
	bG = t
	goto F
bh:
	bD = j
	at = t
	goto G
bi:
	bB = j
	ar = t
	goto H
bm:
	O = bH + bJ
	fm = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if fm != av|-2147483648 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aw == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if fn != ap {
		goto l
	}
	m.StepsLeft = b - 1
	fo = Fn7207(m, aw+16, ao, ap)
	a = m.M
	b = m.StepsLeft
	if fo == 0 {
		P = O
		goto bn
	}
l:
	bI = O + 12
	goto bl
m:
	aG = 8519978
	aH = 11
	bX = 0
	l = 5381
	h = bX
	B = bX
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = aH + B
	if uint32(bY) < 8 {
		goto bp
	}
	q = 33
	fP = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))))
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))))
	fR = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))))
	fS = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))))
	fT = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[59]))))
	fU = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[60]))))
	fV = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))))
	fW = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))))
	l = (((((((l*q+fP)*q+fQ)*q+fR)*q+fS)*q+fT)*q+fU)*q+fV)*q + fW
	h = h + 8
	B = B + -8
	goto bo
bq:
	if R == 0 {
		goto m
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if fM != 6 {
		goto m
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8525103
	bW = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fN + bW
	m.StepsLeft = b - 1
	Fn754(m, 2, c+bW)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto m
be:
	u = ax - A
	switch bL {
	default:
		aE = k
	case 1:
		goto br
	case 2:
		bQ = k
		aD = u
		goto I
	case 3:
		goto bs
	case 4:
		bO = k
		aB = u
		goto J
	case 5:
		goto bt
	case 6:
		bM = k
		az = u
		goto K
	case 7:
		goto bu
	}
bv:
	bT = *(*int32)(unsafe.Add(a, _consts[45]))
	fI = *(*int32)(unsafe.Add(a, _consts[46]))
	bU = bT + (fI|aE)<<2
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV != -1 {
		goto bx
	}
	R = 0
by:
	goto bq
L:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	aE = bR*33 + fH
	goto bv
I:
	fG = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bR = bQ*33 + fG
	bS = aD + 1
	goto L
M:
	fF = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bQ = bP*33 + fF
	aD = aC + 1
	goto I
J:
	fE = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bP = bO*33 + fE
	aC = aB + 1
	goto M
N:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bO = bN*33 + fD
	aB = aA + 1
	goto J
K:
	fC = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	bN = bM*33 + fC
	aA = az + 1
	goto N
bu:
	fB = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	bM = k*33 + fB
	az = ax - A + 1
	goto K
br:
	bR = k
	bS = u
	goto L
bs:
	bP = k
	aC = u
	goto M
bt:
	bN = k
	aA = u
	goto N
bx:
	Q = bT + bV
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fJ != aE|-2147483648 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aF == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if fK != ay {
		goto n
	}
	m.StepsLeft = b - 1
	fL = Fn7207(m, aF+16, ax, ay)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		R = Q
		goto by
	}
n:
	bU = Q + 12
	goto bw
o:
	m.StepsLeft = b - 1
	Fn765(m, 8520413, 8)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn765(m, 8521746, 4)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn765(m, 8520318, 5)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn765(m, 8522910, 6)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn765(m, 8532216, 7)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn765(m, 8525040, 7)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn765(m, 8520081, 4)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto v
bz:
	if T == 0 {
		goto o
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if f8 != 6 {
		goto o
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8519978
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f9 + 16
	m.StepsLeft = b - 1
	Fn754(m, 2, c)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto o
bp:
	v = aG - B
	switch bY {
	default:
		aN = l
	case 1:
		goto bA
	case 2:
		b3 = l
		aM = v
		goto O
	case 3:
		goto bB
	case 4:
		b1 = l
		aK = v
		goto P
	case 5:
		goto bC
	case 6:
		bZ = l
		aI = v
		goto Q
	case 7:
		goto bD
	}
bE:
	b6 = *(*int32)(unsafe.Add(a, _consts[45]))
	f4 = *(*int32)(unsafe.Add(a, _consts[46]))
	b7 = b6 + (f4|aN)<<2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != -1 {
		goto bG
	}
	T = 0
bH:
	goto bz
R:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	aN = b4*33 + f3
	goto bE
O:
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	b4 = b3*33 + f2
	b5 = aM + 1
	goto R
S:
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	b3 = b2*33 + f1
	aM = aL + 1
	goto O
P:
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	b2 = b1*33 + f0
	aL = aK + 1
	goto S
T:
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	b1 = b0*33 + fZ
	aK = aJ + 1
	goto P
Q:
	fY = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	b0 = bZ*33 + fY
	aJ = aI + 1
	goto T
bD:
	fX = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))))
	bZ = l*33 + fX
	aI = aG - B + 1
	goto Q
bA:
	b4 = l
	b5 = v
	goto R
bB:
	b2 = l
	aL = v
	goto S
bC:
	b0 = l
	aJ = v
	goto T
bG:
	S = b6 + b8
	f5 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if f5 != aN|-2147483648 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aO == 0 {
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if f6 != aH {
		goto p
	}
	m.StepsLeft = b - 1
	f7 = Fn7207(m, aO+16, aG, aH)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		T = S
		goto bH
	}
p:
	b7 = S + 12
	goto bF
a0:
	m.StepsLeft = b - 1
	gT = Fn2725(m, 8573106, 13)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gV = Fn2725(m, 8572573, 69)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gX = Fn2725(m, 8572859, 68)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gZ = Fn2725(m, 8573305, 55)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g1 = Fn2725(m, 8581385, 1)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g3 = Fn2725(m, 8580303, 64)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g5 = Fn2725(m, 8573009, 63)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g7 = Fn2725(m, 8580249, 53)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g9 = Fn2725(m, 8581385, 1)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hb = Fn2725(m, 8572510, 62)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hd = Fn2725(m, 8580136, 63)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cl, b, G, cm, p, cn, co, cp, cq, cr, cs, ct, q, cu, cv, ay int32
	var cw, H, az, aA, I, aB, aC, cx, aD, aE, cy, cz, cA, cB, cC, cD int32
	var cE, i, aF, aG, d, f, aH, cF, cG, cH, aI, cI, cJ, cK, cL, cM int32
	var aJ, cN, cO, aK, cP, J, cQ, cR, cS, cT, cU, cV, aL, K, cW, cX int32
	var L, r, aM, s, N, aN, aO, O, l, aP, P, cY, cZ, c0, Q, t int32
	var aQ, u, R, aR, aS, S, n, aT, T, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, aU, U, dg, dh, V, di, dj, W int32
	var dk, dl, dm, dn, aV, do, dp, aW, aX, dq, dr, aY, ds, dt, aZ, du int32
	var dv, a0, dw, dx, dy, a1, a2, dz, dA, dB, dC, a3, dD, a4, dE, dF int32
	var dG, dH, a5, dI, a6, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, a7, dV, a8, dW, dX, o, X, v, Y, Z, aa, w, a9, x, y int32
	var dY, dZ, ab, z, ac, ad, ae, A, ba, B, C, d0, d1, bb, bc, af int32
	var bd, ag, be, bf, d2, bg, bh, bi, bj, bk, bl, d3, d4, d5, bm, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ah, bn, bo, ai, bp int32
	var bq, ei, br, bs, ej, ek, bt, el, bu, em, en, eo, ep, eq, er, es int32
	var et, bv, aj, bw, ak, bx, by, eu, bz, bA, bB, bC, bD, bE, ev, ew int32
	var ex, bF, ey, ez, eA, eB, eC, eD, eE, bG, al, bH, am, bI, bJ, eF int32
	var bK, bL, bM, bN, bO, bP, eG, eH, eI, eJ, bQ, eK, bR, bS, eL, e int32
	var g, h, an, bT, ao, eM, ap, eN, bU, eO, bV, bW, bX, eP, aq, eQ int32
	var eR, bY, eS, ar, eT int32
	var eU, eV, eW, eX, eY, bZ, eZ, e0, e1, e2, b0, b1, e3, b2, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, as, fc, fd, fe, ff, fg, fh, j, at, b3 int64
	var fi, fj, D, fk, fl, fm, b4, b5, b6, fn, b7, b8, fo, k, au, b9 int64
	var fp, fq, E, fr, fs, ft, ca, cb, cc, fu, cd, ce, fv, fw, fx, av int64
	var fy, fz, fA, fB, fC, fD, aw, cf, F, cg, ax, ch, fE, fF, ci, fG int64
	var fH, cj, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, ck, fS int64
	_ = cy
	cl = m.G0
	b = cl - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 0
	if l1 != 0 {
		goto x
	}
	ar = 11253836
g:
	eT = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.G0 = b + 896
	m.StepsLeft = c
	return eT
x:
	G = 0
	if l3 == G {
		i = G
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+216))
	switch cm + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = c - 1
	cD = Fn651(m)
	a = m.M
	c = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	i = cD
c:
	aF = 0
	aG = G
	d = aF
	f = aF
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(d) {
		goto C
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	switch aH + -65 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bR = d
		bS = aH
	case 3:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	case 13:
		goto M
	case 14:
		bb = 8581403
		goto h
	case 15:
		goto i
	case 18:
		goto N
	case 19:
		goto O
	case 20:
		goto P
	case 22:
		goto Q
	case 23:
		goto R
	case 24:
		goto S
	case 25:
		goto T
	case 27:
		goto U
	case 32:
		goto V
	case 34:
		goto W
	case 35:
		goto X
	case 36:
		goto Y
	case 38:
		goto Z
	case 39:
		goto aa
	case 40:
		goto ab
	case 41:
		goto ac
	case 43:
		goto ad
	case 44:
		goto ae
	case 45:
		goto af
	case 46:
		goto ag
	case 47:
		goto ah
	case 49:
		goto ai
	case 50:
		goto aj
	case 51:
		goto ak
	case 52:
		goto al
	case 53:
		goto am
	case 54:
		goto an
	case 55:
		goto ao
	case 56:
		goto ap
	case 57:
		goto aq
	}
ar:
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+785)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(b)+784)) = uint8(bS)
	e = 1
	g = bR
	h = f
b:
	an = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if an == 0 {
		ap = e
		goto as
	}
	bT = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = bT + e
	eM = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if uint32(ao) < uint32(eM) {
		bV = ao
		bW = an
		bX = bT
		goto at
	}
	ap = ao
as:
	m.StepsLeft = c - 1
	Fn5447(m, b+888, ap)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+888))
	eO = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = ap
	bW = bU
	bX = eO
at:
	if e == 0 {
		goto au
	}
	base.MemoryCopy(m, bW+bX+16, b+784, e)
au:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+888))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = bV
	aG = e
	d = g + 1
	f = h
	goto B
A:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+176))
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	m.StepsLeft = c - 1
	cB = Fn634(m, eU, cA)
	a = m.M
	c = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	i = cB
	goto c
y:
	m.StepsLeft = c - 1
	q = Fn651(m)
	a = m.M
	c = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	m.StepsLeft = c - 1
	ay = Fn5389(m)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H < 0 {
		goto av
	}
	az = 43
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = az
	aA = 3600
	I = base.I32_div_s(H, aA)
	aB = 31
	aC = I >> (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = I ^ aC - aC
	cx = base.I32_div_s(base.I32_extend16_s(H-I*aA), int32(60))
	aD = base.I32_extend16_s(cx)
	aE = aD >> (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = aD ^ aE - aE
	m.StepsLeft = c - 1
	cy = Fn536(m, ay, 9, 8512465, b+752)
	a = m.M
	c = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	i = q
	goto c
z:
	m.StepsLeft = c - 1
	p = Fn651(m)
	a = m.M
	c = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = co + cp*3600
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	m.StepsLeft = c - 1
	cs = Fn5425(m, cr)
	a = m.M
	c = m.StepsLeft
	ct = m.ExcPending
	if ct == 0 {
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = cs
		i = p
		goto c
	}
a:
	m.StepsLeft = c
	return 0
av:
	az = 45
	goto aw
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aq == 0 {
		goto ax
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+eQ)+16)) = uint8(eR)
ax:
	bY = b + 888
	if l3 == 0 {
		ar = bY
		goto g
	}
	m.StepsLeft = c - 1
	Fn652(m, i)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ar = bY
	goto g
U:
	bQ = d + 1
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bQ))))
	bR = bQ
	bS = eK
	goto ar
P:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fS
	m.StepsLeft = c - 1
	eI = Fn534(m, b+784, 97, 8498667, b+736)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	e = eI
	g = d
	h = f
	goto b
ai:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	ck = Fn595(m, fP, fQ, fR)
	a = m.M
	c = m.StepsLeft
	if 0 <= ck {
		goto ay
	}
	bF = 8449684
az:
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(ey<<2)+uint32(_consts[63])))
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(l2)))
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l3 != 0 {
		goto aA
	}
	bG = 0
	bN = 43
	bO = bG
	bP = bG
aB:
	*(*int32)(unsafe.Add(a, uint32(b+724))) = bP
	*(*int32)(unsafe.Add(a, uint32(b+720))) = bO
	*(*int32)(unsafe.Add(a, uint32(b+716))) = bN
	*(*int32)(unsafe.Add(a, uint32(b+712))) = eA
	*(*int32)(unsafe.Add(a, uint32(b+708))) = eB
	*(*int32)(unsafe.Add(a, uint32(b+704))) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bF
	m.StepsLeft = c - 1
	eG = Fn534(m, b+784, 97, 8512479, b+688)
	a = m.M
	c = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	e = eG
	g = d
	h = f
	goto b
W:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	es = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 != 0 {
		goto aC
	}
	bv = 0
	bC = 43
	bD = bv
	bE = bv
aD:
	*(*int32)(unsafe.Add(a, uint32(b+672))) = bE
	*(*int32)(unsafe.Add(a, uint32(b+668))) = bD
	*(*int32)(unsafe.Add(a, uint32(b+664))) = bC
	*(*int32)(unsafe.Add(a, uint32(b+660))) = eo
	*(*int32)(unsafe.Add(a, uint32(b+656))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = et
	m.StepsLeft = c - 1
	ev = Fn534(m, b+784, 97, 8512524, b+640)
	a = m.M
	c = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	e = ev
	g = d
	h = f
	goto b
T:
	bt = 0
	if l3 == bt {
		bu = bt
		goto aE
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = el
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = bu
	m.StepsLeft = c - 1
	em = Fn534(m, b+784, 97, 8513758, b+624)
	a = m.M
	c = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	e = em
	g = d
	h = f
	goto b
Y:
	if l3 != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8533576
	m.StepsLeft = c - 1
	d8 = Fn534(m, b+784, 97, 8435481, b+608)
	a = m.M
	c = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	e = d8
	g = d
	h = f
	goto b
O:
	if l3 == 0 {
		bm = 8521336
		goto aG
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = d5
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bm
	m.StepsLeft = c - 1
	d6 = Fn534(m, b+784, 97, 8435481, b+544)
	a = m.M
	c = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	e = d6
	g = d
	h = f
	goto b
h:
	if l3 != 0 {
		goto aH
	}
	bc = 0
	bj = 43
	bk = bc
	bl = bc
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bj
	m.StepsLeft = c - 1
	d3 = Fn534(m, b+784, 97, 8512452, b+528)
	a = m.M
	c = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	e = d3
	g = d
	h = f
	goto b
i:
	bb = 8550484
	goto h
ah:
	if l3 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if v == 0 {
		x = X
		y = v
		goto e
	}
	if v != X&255 {
		x = X
		y = v
		goto e
	}
	Y = o + 1
	Z = 8533577
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if w == 0 {
		x = aa
		y = w
		goto e
	}
	a9 = 1
	if w == aa&255 {
		Y = Y + a9
		Z = Z + a9
		goto aJ
	}
	x = aa
	y = w
e:
	if y-x&255 == 0 {
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dY != 90 {
		goto aK
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dZ == 0 {
		goto d
	}
aK:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if z == 0 {
		B = ab
		C = z
		goto f
	}
	if z != ab&255 {
		B = ab
		C = z
		goto f
	}
	ac = o + 1
	ad = 8555188
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if A == 0 {
		B = ae
		C = A
		goto f
	}
	ba = 1
	if A == ae&255 {
		ac = ac + ba
		ad = ad + ba
		goto aL
	}
	B = ae
	C = A
f:
	if C-B&255 != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 8519250
	m.StepsLeft = c - 1
	d0 = Fn534(m, b+784, 97, 8435481, b+512)
	a = m.M
	c = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	e = d0
	g = d
	h = f
	goto b
J:
	a7 = 0
	if l3 == a7 {
		a8 = a7
		goto aM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = dV
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = a8
	m.StepsLeft = c - 1
	dW = Fn534(m, b+784, 97, 8513758, b+496)
	a = m.M
	c = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	e = dW
	g = d
	h = f
	goto b
am:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	fO = base.I64_div_s(fN, int64(1000))
	*(*uint32)(unsafe.Add(a, uint32(b)+480)) = uint32(fO)
	m.StepsLeft = c - 1
	dT = Fn534(m, b+784, 97, 8512447, b+480)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	e = dT
	g = d
	h = f
	goto b
al:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+464)) = uint32(fM)
	m.StepsLeft = c - 1
	dR = Fn534(m, b+784, 97, 8512433, b+464)
	a = m.M
	c = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	e = dR
	g = d
	h = f
	goto b
aj:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+448)) = uint32(fL)
	m.StepsLeft = c - 1
	dP = Fn534(m, b+784, 97, 8512577, b+448)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	e = dP
	g = d
	h = f
	goto b
ab:
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+432)) = uint32(fK)
	m.StepsLeft = c - 1
	dN = Fn534(m, b+784, 97, 8512577, b+432)
	a = m.M
	c = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	e = dN
	g = d
	h = f
	goto b
I:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+416)) = uint32(fJ)
	m.StepsLeft = c - 1
	dL = Fn534(m, b+784, 97, 8512577, b+416)
	a = m.M
	c = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	e = dL
	g = d
	h = f
	goto b
aa:
	a5 = 12
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dI = base.I32_rem_s(base.I32_wrap_i64(cj), a5)
	fI = base.I64_rem_s(cj, int64(12))
	if fI == 0 {
		goto aN
	}
	a6 = dI
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a6
	m.StepsLeft = c - 1
	dJ = Fn534(m, b+784, 97, 8512577, b+400)
	a = m.M
	c = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	e = dJ
	g = d
	h = f
	goto b
H:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+384)) = uint32(fH)
	m.StepsLeft = c - 1
	dG = Fn534(m, b+784, 97, 8513758, b+384)
	a = m.M
	c = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	e = dG
	g = d
	h = f
	goto b
Z:
	a3 = 12
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dD = base.I32_rem_s(base.I32_wrap_i64(ci), a3)
	fG = base.I64_rem_s(ci, int64(12))
	if fG == 0 {
		goto aP
	}
	a4 = dD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a4
	m.StepsLeft = c - 1
	dE = Fn534(m, b+784, 97, 8513758, b+368)
	a = m.M
	c = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	e = dE
	g = d
	h = f
	goto b
E:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	a1 = base.I32_rem_s(dy, int32(86400))
	if a1 < -3600 {
		goto aR
	}
	a2 = 36000
aS:
	dz = base.I32_div_u_s(a2+a1*10, int32(864))
	dA = base.I32_rem_u_s(dz, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dA
	m.StepsLeft = c - 1
	dB = Fn534(m, b+784, 97, 8512447, b+352)
	a = m.M
	c = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	e = dB
	g = d
	h = f
	goto b
D:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if 11 < fF {
		goto aT
	}
	a0 = 8527645
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = a0
	m.StepsLeft = c - 1
	dw = Fn534(m, b+784, 97, 8435481, b+336)
	a = m.M
	c = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	e = dw
	g = d
	h = f
	goto b
V:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if 11 < fE {
		goto aV
	}
	aZ = 8462862
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aZ
	m.StepsLeft = c - 1
	du = Fn534(m, b+784, 97, 8435481, b+320)
	a = m.M
	c = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	e = du
	g = d
	h = f
	goto b
R:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ax < 0 {
		goto aX
	}
	aY = 8558109
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aY
	ch = ax >> 63
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax ^ ch - ch
	m.StepsLeft = c - 1
	ds = Fn534(m, b+784, 97, 8498644, b+304)
	a = m.M
	c = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	e = ds
	g = d
	h = f
	goto b
ao:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	cg = F >> 63
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F ^ cg - cg
	if 9999 < F {
		goto aZ
	}
	aW = 8581403
a0:
	if F < 0 {
		goto a1
	}
	aX = aW
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aX
	m.StepsLeft = c - 1
	dq = Fn534(m, b+784, 97, 8498644, b+288)
	a = m.M
	c = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e = dq
	g = d
	h = f
	goto b
S:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aw < 0 {
		goto a3
	}
	aV = 8581403
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aV
	cf = aw >> 63
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw ^ cf - cf
	m.StepsLeft = c - 1
	do = Fn534(m, b+784, 97, 8498644, b+272)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	e = do
	g = d
	h = f
	goto b
ap:
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	fD = base.I64_rem_s(fC, int64(100))
	*(*uint32)(unsafe.Add(a, uint32(b)+256)) = uint32(fD)
	m.StepsLeft = c - 1
	dm = Fn534(m, b+784, 97, 8512577, b+256)
	a = m.M
	c = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e = dm
	g = d
	h = f
	goto b
K:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V&3 == 0 {
		goto a5
	}
	W = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	m.StepsLeft = c - 1
	dk = Fn534(m, b+784, 97, 8513758, b+240)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	e = dk
	g = d
	h = f
	goto b
ak:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av&3 != 0 {
		goto a6
	}
	fz = base.I64_rem_s(av, int64(400))
	aU = 8643552
	fA = base.I64_rem_s(av, int64(100))
	if fA != 0 {
		U = aU
		goto k
	}
	if fz == 0 {
		U = aU
		goto k
	}
a6:
	U = 8643616
k:
	fB = int64(*(*int32)(unsafe.Add(a, uint32(U+base.I32_wrap_i64(fy)<<2))))
	*(*uint32)(unsafe.Add(a, uint32(b)+224)) = uint32(fB)
	m.StepsLeft = c - 1
	dg = Fn534(m, b+784, 97, 8513758, b+224)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e = dg
	g = d
	h = f
	goto b
af:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(fx)
	m.StepsLeft = c - 1
	de = Fn534(m, b+784, 97, 8513758, b+208)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	e = de
	g = d
	h = f
	goto b
L:
	da = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int32)(unsafe.Add(a, uint32(da<<2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = db
	m.StepsLeft = c - 1
	dc = Fn534(m, b+784, 97, 8435481, b+192)
	a = m.M
	c = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e = dc
	g = d
	h = f
	goto b
ae:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(fw)
	m.StepsLeft = c - 1
	c8 = Fn534(m, b+784, 97, 8512577, b+176)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e = c8
	g = d
	h = f
	goto b
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4<<2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	m.StepsLeft = c - 1
	c6 = Fn534(m, b+784, 97, 8435481, b+160)
	a = m.M
	c = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e = c6
	g = d
	h = f
	goto b
ag:
	if f != 0 {
		goto l
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	Q = b + 776
	t = b + 768
	aQ = 0
	if k&3 != 0 {
		u = aQ
		goto m
	}
	fp = base.I64_rem_s(k, int64(100))
	if fp != 0 {
		u = 1
		goto m
	}
	fq = base.I64_rem_s(k, int64(400))
	u = base.B2i32(fq == 0)
m:
	E = k + -1
	if E&3 != 0 {
		R = aQ
		goto n
	}
	fr = base.I64_rem_s(E, int64(100))
	if fr != 0 {
		R = 1
		goto n
	}
	fs = base.I64_rem_s(E, int64(400))
	R = base.B2i32(fs == 0)
n:
	m.StepsLeft = c - 1
	ft = Fn598(m, k, au, b9)
	a = m.M
	c = m.StepsLeft
	ca = 1
	m.StepsLeft = c - 1
	cb = Fn595(m, k, ca, ca)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	cc = Fn595(m, k, au, b9)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto a7
	}
	aR = 1
a8:
	if 2 < au {
		goto a9
	}
	aS = 1
ba:
	S = aS + base.I32_wrap_i64(ft)
	if cb == 0 {
		goto bb
	}
	n = base.I32_wrap_i64(cb)
bc:
	if n < 5 {
		goto o
	}
	if 8-n < S {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = E
	if n == 5 {
		goto bd
	}
	if R&base.B2i32(n == 6) == 0 {
		goto be
	}
bd:
	*(*int64)(unsafe.Add(a, uint32(Q))) = 53
p:
	fu = *(*int64)(unsafe.Add(a, uint32(t)))
	if fu != k {
		goto l
	}
	if u != 0 {
		goto bf
	}
	aT = 365
bg:
	if cc == 0 {
		goto bh
	}
	T = base.I32_wrap_i64(cc)
bi:
	if 4-T <= aT-S {
		goto bj
	}
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(t))) = k + cd
	ce = cd
bk:
	*(*int64)(unsafe.Add(a, uint32(Q))) = ce
l:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(fv)
	m.StepsLeft = c - 1
	c2 = Fn534(m, b+784, 97, 8513758, b+144)
	a = m.M
	c = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e = c2
	g = d
	h = 1
	goto b
Q:
	if f != 0 {
		goto q
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	L = b + 776
	r = b + 768
	aM = 0
	if j&3 != 0 {
		s = aM
		goto r
	}
	fi = base.I64_rem_s(j, int64(100))
	if fi != 0 {
		s = 1
		goto r
	}
	fj = base.I64_rem_s(j, int64(400))
	s = base.B2i32(fj == 0)
r:
	D = j + -1
	if D&3 != 0 {
		N = aM
		goto s
	}
	fk = base.I64_rem_s(D, int64(100))
	if fk != 0 {
		N = 1
		goto s
	}
	fl = base.I64_rem_s(D, int64(400))
	N = base.B2i32(fl == 0)
s:
	m.StepsLeft = c - 1
	fm = Fn598(m, j, at, b3)
	a = m.M
	c = m.StepsLeft
	b4 = 1
	m.StepsLeft = c - 1
	b5 = Fn595(m, j, b4, b4)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	b6 = Fn595(m, j, at, b3)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto bl
	}
	aN = 1
bm:
	if 2 < at {
		goto bn
	}
	aO = 1
bo:
	O = aO + base.I32_wrap_i64(fm)
	if b5 == 0 {
		goto bp
	}
	l = base.I32_wrap_i64(b5)
bq:
	if l < 5 {
		goto t
	}
	if 8-l < O {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = D
	if l == 5 {
		goto br
	}
	if N&base.B2i32(l == 6) == 0 {
		goto bs
	}
br:
	*(*int64)(unsafe.Add(a, uint32(L))) = 53
u:
	fn = *(*int64)(unsafe.Add(a, uint32(r)))
	if fn != j {
		goto q
	}
	if s != 0 {
		goto bt
	}
	aP = 365
bu:
	if b6 == 0 {
		goto bv
	}
	P = base.I32_wrap_i64(b6)
bw:
	if 4-P <= aP-O {
		goto bx
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(r))) = j + b7
	b8 = b7
by:
	*(*int64)(unsafe.Add(a, uint32(L))) = b8
q:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(fo)
	m.StepsLeft = c - 1
	cZ = Fn534(m, b+784, 97, 8512577, b+128)
	a = m.M
	c = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e = cZ
	g = d
	h = 1
	goto b
aq:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if as&3 != 0 {
		goto bz
	}
	fe = base.I64_rem_s(as, int64(400))
	aL = 8643424
	ff = base.I64_rem_s(as, int64(100))
	if ff != 0 {
		K = aL
		goto v
	}
	if fe == 0 {
		K = aL
		goto v
	}
bz:
	K = 8643488
v:
	fg = int64(*(*int32)(unsafe.Add(a, uint32(K+base.I32_wrap_i64(fc)<<2))))
	fh = fd + fg + -1
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(fh)
	m.StepsLeft = c - 1
	cW = Fn534(m, b+784, 97, 8513758, b+112)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e = cW
	g = d
	h = f
	goto b
M:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	fb = Fn596(m, e8, e9, fa, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(fb)
	m.StepsLeft = c - 1
	cU = Fn534(m, b+784, 97, 8513758, b+96)
	a = m.M
	c = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	e = cU
	g = d
	h = f
	goto b
an:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	e7 = Fn596(m, e4, e5, e6, 0)
	a = m.M
	c = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(e7)
	m.StepsLeft = c - 1
	cS = Fn534(m, b+784, 97, 8513758, b+80)
	a = m.M
	c = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e = cS
	g = d
	h = f
	goto b
N:
	aK = 8469661
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if uint64(b1+-10) < 10 {
		J = aK
		goto w
	}
	e3 = base.I64_rem_s(b1, int64(10))
	b2 = e3 + -1
	if 2 < uint64(b2) {
		J = aK
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2)<<2)+uint32(_consts[67])))
	J = cP
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	m.StepsLeft = c - 1
	cQ = Fn534(m, b+784, 97, 8435481, b+64)
	a = m.M
	c = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	e = cQ
	g = d
	h = f
	goto b
ad:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	b0 = Fn595(m, e0, e1, e2)
	a = m.M
	c = m.StepsLeft
	if 0 <= b0 {
		goto bA
	}
	aJ = 8449684
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	m.StepsLeft = c - 1
	cN = Fn534(m, b+784, 97, 8435481, b+48)
	a = m.M
	c = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e = cN
	g = d
	h = f
	goto b
ac:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(eZ)
	m.StepsLeft = c - 1
	cK = Fn534(m, b+784, 97, 8513758, b+32)
	a = m.M
	c = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = cK
	g = d
	h = f
	goto b
F:
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	bZ = Fn595(m, eW, eX, eY)
	a = m.M
	c = m.StepsLeft
	if 0 <= bZ {
		goto bC
	}
	aI = 8449684
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	m.StepsLeft = c - 1
	cI = Fn534(m, b+784, 97, 8435481, b+16)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e = cI
	g = d
	h = f
	goto b
X:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(eV)
	m.StepsLeft = c - 1
	cF = Fn534(m, b+784, 97, 8512577, b)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e = cF
	g = d
	h = f
	goto b
bC:
	cH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bZ)<<2)+uint32(_consts[68])))
	aI = cH
	goto bD
bA:
	cM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b0)<<2)+uint32(_consts[69])))
	aJ = cM
	goto bB
bl:
	aN = 2
	goto bm
bn:
	aO = aN
	goto bo
t:
	*(*int64)(unsafe.Add(a, uint32(r))) = j
	goto u
bp:
	l = 7
	goto bq
bs:
	*(*int64)(unsafe.Add(a, uint32(L))) = 52
	goto u
bx:
	cY = base.I32_div_s(O+l-P+6, int32(7))
	b8 = base.I64_extend_i32_s(cY) - base.I64_extend_i32_u(base.B2i32(4 < l))
	goto by
bt:
	aP = 367
	goto bu
bv:
	P = 7
	goto bw
a7:
	aR = 2
	goto a8
a9:
	aS = aR
	goto ba
o:
	*(*int64)(unsafe.Add(a, uint32(t))) = k
	goto p
bb:
	n = 7
	goto bc
be:
	*(*int64)(unsafe.Add(a, uint32(Q))) = 52
	goto p
bj:
	c1 = base.I32_div_s(S+n-T+6, int32(7))
	ce = base.I64_extend_i32_s(c1) - base.I64_extend_i32_u(base.B2i32(4 < n))
	goto bk
bf:
	aT = 367
	goto bg
bh:
	T = 7
	goto bi
a5:
	di = base.I32_rem_s(V, int32(100))
	if di != 0 {
		W = 1
		goto j
	}
	dj = base.I32_rem_s(V, int32(400))
	W = base.B2i32(dj == 0)
	goto j
a3:
	aV = 8558088
	goto a4
aZ:
	aW = 8558109
	goto a0
a1:
	aX = 8558088
	goto a2
aX:
	aY = 8558088
	goto aY
aV:
	aZ = 8461360
	goto aW
aT:
	a0 = 8527484
	goto aU
aR:
	a2 = 900000
	goto aS
aP:
	a4 = a3
	goto aQ
aN:
	a6 = a5
	goto aO
aH:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = 3600
	ag = base.I32_div_s(af, bd)
	be = 31
	bf = ag >> (uint(be) % 32)
	d2 = base.I32_div_s(base.I32_extend16_s(af-ag*bd), int32(60))
	bg = base.I32_extend16_s(d2)
	bh = bg >> (uint(be) % 32)
	if af < 0 {
		goto bE
	}
	bi = 43
bF:
	bj = bi
	bk = ag ^ bf - bf
	bl = bg ^ bh - bh
	goto aI
bE:
	bi = 45
	goto bF
aF:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+216))
	switch ea + -1 {
	case 0:
	case 1:
		goto bG
	case 2:
		goto bH
	default:
		e = aG
		g = d
		h = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah < 0 {
		goto bI
	}
	bn = 43
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = 3600
	ai = base.I32_div_s(ah, bo)
	bp = 31
	bq = ai >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ai ^ bq - bq
	ei = base.I32_div_s(base.I32_extend16_s(ah-ai*bo), int32(60))
	br = base.I32_extend16_s(ei)
	bs = br >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = br ^ bs - bs
	m.StepsLeft = c - 1
	ej = Fn534(m, b+784, 97, 8512553, b+592)
	a = m.M
	c = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	e = ej
	g = d
	h = f
	goto b
bG:
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ef
	m.StepsLeft = c - 1
	eg = Fn534(m, b+784, 97, 8435481, b+576)
	a = m.M
	c = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	e = eg
	g = d
	h = f
	goto b
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ec
	m.StepsLeft = c - 1
	ed = Fn534(m, b+784, 97, 8435481, b+560)
	a = m.M
	c = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	e = ed
	g = d
	h = f
	goto b
bI:
	bn = 45
	goto bJ
aC:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = 3600
	ak = base.I32_div_s(aj, bw)
	bx = 31
	by = ak >> (uint(bx) % 32)
	eu = base.I32_div_s(base.I32_extend16_s(aj-ak*bw), int32(60))
	bz = base.I32_extend16_s(eu)
	bA = bz >> (uint(bx) % 32)
	if aj < 0 {
		goto bK
	}
	bB = 43
bL:
	bC = bB
	bD = ak ^ by - by
	bE = bz ^ bA - bA
	goto aD
bK:
	bB = 45
	goto bL
ay:
	ex = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ck)<<2)+uint32(_consts[68])))
	bF = ex
	goto az
aA:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = 3600
	am = base.I32_div_s(al, bH)
	bI = 31
	bJ = am >> (uint(bI) % 32)
	eF = base.I32_div_s(base.I32_extend16_s(al-am*bH), int32(60))
	bK = base.I32_extend16_s(eF)
	bL = bK >> (uint(bI) % 32)
	if al < 0 {
		goto bM
	}
	bM = 43
bN:
	bN = bM
	bO = am ^ bJ - bJ
	bP = bK ^ bL - bL
	goto aB
bM:
	bM = 45
	goto bN
}
func Fn981(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, a9, c, ba, bb, bc, T, bd, be, bf, e, bg, bh, bi, bj, bk int32
	var bl, U, bm, bn, bo, bp, bq, br, bs, w, bt, bu, bv, bw, bx, by int32
	var bz, bA, V, bB, d, r, bC, x, j, bD, bE, bF, bG, bH, bI, bJ int32
	var W, X, bK, bL, bM, bN, Y, bO, bP, bQ, bR, bS, y, bT, bU, bV int32
	var Z, bW, s, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, aa, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, ab, cH, ac, ad, ae, af, cI, cJ, cK, cL, cM, cN, f, ag int32
	var k, l, ah, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, ai int32
	var c0, c1, c2, c3, c4, aj, c5, c6, c7, c8, c9, z, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, A, dq, dr, ds int32
	var dt, du, dv, B, dw, dx, dy, dz, dA, dB, t, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, n, C, ak, dM, dN, dO, D, E, al, g, o int32
	var am, an, ao, F, u, ap, aq, ar, dP, dQ, as, dR, at, au, av, dS int32
	var aw, dT, ax, h, G, dU, H, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ay, ec, ed, ee, ef, eg, eh, ei int32
	var ej int32
	var ek, az, aA, v, el, em, aB, en, eo, I, J, ep, eq, er, es, et int64
	var K, aC, aD, aE, L, aF, aG, p, eu, ev, aH, ew, N, aI, ex, ey int64
	var aJ, aK, aL, aM, aN, aO, ez, aP, aQ, eA, aR, aS, aT, aU, O, aV int64
	var aW, q, eB, eC, aX, eD, P, aY, eE, eF, aZ, a0, a1, a2, a3, a4 int64
	var eG, a5, a6, eH, eI, i, eJ, a7, eK, eL, eM, Q, eN, eO, eP, R int64
	var eQ, eR, eS, eT, S, eU, eV, eW int64
	_, _, _, _, _, _ = cc, cz, cM, dh, dK, ei
	a8 = 0
	a9 = m.G0
	c = a9 - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 2147483647
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	bc = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 164
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 160
	if bb == 8 {
		goto f
	}
	T = a8
g:
	m.StepsLeft = b - 1
	bd = Fn3463(m, ba, T, 8463612, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == -1 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+188))
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+-24))))
	if bg != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn908(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
f:
	T = l0 + 16
	goto g
a:
	m.StepsLeft = b
	return
h:
	bj = *(*int32)(unsafe.Add(a, uint32(e+-20)))
	if bj != 3 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	m.StepsLeft = b - 1
	bk = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	U = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if U != -2147483648 {
		goto i
	}
	m.StepsLeft = b - 1
	bm = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8415125, 2, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ek = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	bq = Fn879(m, 8525545, 13, ek, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3480(m, c+168, 8486158, 4, bq)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	w = e + -16
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(bz != 0))
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	bB = *(*int32)(unsafe.Add(a, uint32(V)+88))
	ac = V + 92
	ad = bB
j:
	ae = ac
	af = ad
	I = 0
k:
	cI = *(*int32)(unsafe.Add(a, uint32(ae)))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.StepsLeft = b - 1
	Fn3481(m, c+168, 8445052, 4, cI+cJ)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cM = Fn5240(m, cL, c+168)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f = e + -16
	ag = base.I32_wrap_i64(I)
	k = ag << 3
	l = ag
	J = I
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ep = *(*int64)(unsafe.Add(a, uint32(ah)+56))
	if uint64(ep) <= uint64(J) {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+80))
	eq = *(*int64)(unsafe.Add(a, uint32(cO+k)))
	er = int64(*(*int32)(unsafe.Add(a, uint32(c)+160)))
	if er <= eq {
		goto b
	}
	m.StepsLeft = b - 1
	cP = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cP
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+k)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8415125, 2, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+80))
	es = *(*int64)(unsafe.Add(a, uint32(cW+k)))
	m.StepsLeft = b - 1
	cX = Fn879(m, 8525545, 13, es, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3480(m, c+168, 8486158, 4, cX)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+l))))
	c3 = *(*int32)(unsafe.Add(a, uint32(c0+c2*20)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, c3)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+l))))
	c8 = *(*int32)(unsafe.Add(a, uint32(c5+c7*20)+4))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(c8 != 0))
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(z)+92))
	db = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dc = *(*int32)(unsafe.Add(a, uint32(z)+84))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc+l))))
	de = *(*int32)(unsafe.Add(a, uint32(db+dd*20)+8))
	m.StepsLeft = b - 1
	Fn3481(m, c+168, 8445052, 4, da+de)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dh = Fn5240(m, dg, c+168)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	k = k + 8
	l = l + 1
	J = J + 1
	goto l
c:
	n = e + -16
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+140))
	if ak == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if dM == 0 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(C)+80))
	dO = *(*int32)(unsafe.Add(a, uint32(C)+56))
	K = *(*int64)(unsafe.Add(a, uint32(dN+dO<<3+-8)))
	D = c + 152
	aC = 86400
	aD = base.I64_div_s(K, aC)
	aE = aD + (K-aD*aC)>>63
	L = aE + 719468
	if L < 0 {
		goto m
	}
	aF = L
n:
	aG = base.I64_div_s(aF, int64(146097))
	p = aG*-146097 + L
	eu = base.I64_div_u_s(p, int64(36524))
	ev = base.I64_div_u_s(p, int64(146096))
	aH = 1460
	ew = base.I64_div_u_s(p, aH)
	N = eu + p - (ev + ew)
	aI = base.I64_div_u_s(N, int64(365))
	*(*int64)(unsafe.Add(a, uint32(D))) = aI + aG*400
	ex = base.I64_div_u_s(N, aH)
	ey = base.I64_div_u_s(N, int64(36500))
	aJ = p - ex + ey + aI*-365
	aK = 5
	aL = 2
	aM = aJ*aK + aL
	aN = 153
	aO = base.I64_div_u_s(aM, aN)
	ez = base.I64_div_u_s(aO*aN+aL, aK)
	*(*int64)(unsafe.Add(a, uint32(c+128))) = aJ - ez + 1
	if uint64(aM) < 1530 {
		goto o
	}
	aP = -9
p:
	aQ = aP + aO
	*(*int64)(unsafe.Add(a, uint32(c+136))) = aQ
	eA = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = eA + base.I64_extend_i32_u(base.B2i32(aQ < 3))
	aR = int64(*(*int32)(unsafe.Add(a, uint32(c)+160)))
	E = c + 144
	aS = 86400
	aT = base.I64_div_s(aR, aS)
	aU = aT + (aR-aT*aS)>>63
	O = aU + 719468
	if O < 0 {
		goto q
	}
	aV = O
r:
	aW = base.I64_div_s(aV, int64(146097))
	q = aW*-146097 + O
	eB = base.I64_div_u_s(q, int64(36524))
	eC = base.I64_div_u_s(q, int64(146096))
	aX = 1460
	eD = base.I64_div_u_s(q, aX)
	P = eB + q - (eC + eD)
	aY = base.I64_div_u_s(P, int64(365))
	*(*int64)(unsafe.Add(a, uint32(E))) = aY + aW*400
	eE = base.I64_div_u_s(P, aX)
	eF = base.I64_div_u_s(P, int64(36500))
	aZ = q - eE + eF + aY*-365
	a0 = 5
	a1 = 2
	a2 = aZ*a0 + a1
	a3 = 153
	a4 = base.I64_div_u_s(a2, a3)
	eG = base.I64_div_u_s(a4*a3+a1, a0)
	*(*int64)(unsafe.Add(a, uint32(c+128))) = aZ - eG + 1
	if uint64(a2) < 1530 {
		goto s
	}
	a5 = -9
t:
	a6 = a5 + a4
	*(*int64)(unsafe.Add(a, uint32(c+136))) = a6
	eH = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = eH + base.I64_extend_i32_u(base.B2i32(a6 < 3))
	eI = *(*int64)(unsafe.Add(a, uint32(c)+152))
	i = eI
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+144))
	if eJ < i {
		goto b
	}
	al = 0
	g = c + 24
	base.MemoryFill(m, g, al, int32(104))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	am = c + 32
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = an << 3
	F = am + ao
	m.StepsLeft = b - 1
	a7 = Fn619(m, i)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(o)+140))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+32))
	m.StepsLeft = b - 1
	eK = Fn621(m, ap, i)
	a = m.M
	b = m.StepsLeft
	eL = int64(*(*int32)(unsafe.Add(a, uint32(ap)+16)))
	eM = *(*int64)(unsafe.Add(a, uint32(u)+8))
	Q = a7 + eK + eL - eM
	aq = *(*int32)(unsafe.Add(a, uint32(u)+36))
	m.StepsLeft = b - 1
	eN = Fn621(m, aq, i)
	a = m.M
	b = m.StepsLeft
	eO = int64(*(*int32)(unsafe.Add(a, uint32(aq)+16)))
	eP = *(*int64)(unsafe.Add(a, uint32(u)+24))
	R = a7 + eN + eO - eP
	if R <= Q {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = Q
	*(*int64)(unsafe.Add(a, uint32(F+8))) = R
	ar = g + ao
	dP = *(*int32)(unsafe.Add(a, uint32(o)+140))
	eQ = int64(*(*int32)(unsafe.Add(a, uint32(dP)+44)))
	*(*int64)(unsafe.Add(a, uint32(ar)+56)) = eQ
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+140))
	eR = int64(*(*int32)(unsafe.Add(a, uint32(dQ)+40)))
	*(*int64)(unsafe.Add(a, uint32(ar+64))) = eR
	ax = an
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 2
	h = c + 80
	G = al
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(dU) <= uint32(G) {
		goto y
	}
	H = h + -48
	S = *(*int64)(unsafe.Add(a, uint32(H)))
	if S <= K {
		goto d
	}
	eU = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	if S < eU {
		goto d
	}
	eV = int64(*(*int32)(unsafe.Add(a, uint32(c)+160)))
	if eV < S {
		goto b
	}
	m.StepsLeft = b - 1
	dV = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = dV
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8415125, 2, dX)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	dZ = Fn879(m, 8525545, 13, eW, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3480(m, c+168, 8486158, 4, dZ)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+88))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d3+d4*20)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, d5)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+88))
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ea = *(*int32)(unsafe.Add(a, uint32(d8+d9*20)+4))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(ea != 0))
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	ec = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	ed = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	ef = *(*int32)(unsafe.Add(a, uint32(ed+ee*20)+8))
	m.StepsLeft = b - 1
	Fn3481(m, c+168, 8445052, 4, ec+ef)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ei = Fn5240(m, eh, c+168)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
d:
	h = h + 8
	G = G + 1
	goto x
e:
	m.StepsLeft = b - 1
	dj = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = dj
	dl = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8415125, 2, dl)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	et = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	dn = Fn879(m, 8525545, 13, et, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3480(m, c+168, 8486158, 4, dn)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+88))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+84))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+56))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(dr+ds+-1))))
	du = *(*int32)(unsafe.Add(a, uint32(dq+dt*20)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, du)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+88))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+84))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+56))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dx+dy+-1))))
	dA = *(*int32)(unsafe.Add(a, uint32(dw+dz*20)+4))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(dA != 0))
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+92))
	dD = *(*int32)(unsafe.Add(a, uint32(t)+88))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+84))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+56))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dE+dF+-1))))
	dH = *(*int32)(unsafe.Add(a, uint32(dD+dG*20)+8))
	m.StepsLeft = b - 1
	Fn3481(m, c+168, 8445052, 4, dC+dH)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dK = Fn5240(m, dJ, c+168)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto c
i:
	d = e + -16
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int64)(unsafe.Add(a, uint32(r)+56))
	if az == 0 {
		goto z
	}
	aA = base.I64_extend_i32_s(U)
	bC = *(*int32)(unsafe.Add(a, uint32(r)+80))
	x = bC
	j = -1
	v = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int64)(unsafe.Add(a, uint32(x)))
	if el <= aA {
		goto B
	}
	m.StepsLeft = b - 1
	bD = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bD
	bF = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8415125, 2, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	em = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	bH = Fn879(m, 8525545, 13, em, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3480(m, c+168, 8486158, 4, bH)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+88))
	if v == 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(W)+84))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+j))))
	bM = *(*int32)(unsafe.Add(a, uint32(X+bL*20)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+j))))
	bR = *(*int32)(unsafe.Add(a, uint32(bO+bQ*20)+4))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(bR != 0))
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+88))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+84))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+j))))
	ae = y + 92
	af = bT + bV*20
	I = v
	goto k
C:
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(cF != 0))
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	ac = ab + 92
	ad = cH
	goto j
z:
	m.StepsLeft = b - 1
	cf = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cf
	ch = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8415125, 2, ch)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eo = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	cj = Fn879(m, 8525545, 13, eo, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3480(m, c+168, 8486158, 4, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(cs != 0))
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	m.StepsLeft = b - 1
	Fn3481(m, c+168, 8445052, 4, cu+cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cz = Fn5240(m, cy, c+168)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto c
D:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if Z == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	if bW == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn634(m, aA, r)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bY = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bY
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8415125, 2, b0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	en = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	b2 = Fn879(m, 8525545, 13, en, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3480(m, c+168, 8486158, 4, b2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn3476(m, c+168, 8407282, 6, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	Fn3478(m, c+168, 8400741, 5, base.B2i32(b7 != 0))
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn3481(m, c+168, 8445052, 4, b9)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cc = Fn5240(m, cb, c+168)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn652(m, s)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
B:
	aB = v + 1
	if az != aB {
		x = x + 8
		j = j + 1
		v = aB
		goto A
	}
	goto D
m:
	aF = aE + 573372
	goto n
o:
	aP = 3
	goto p
q:
	aV = aU + 573372
	goto r
s:
	a5 = 3
	goto t
v:
	as = 8
	*(*int64)(unsafe.Add(a, uint32(F+as))) = Q
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	at = 3
	au = dR << (uint(at) % 32)
	*(*int64)(unsafe.Add(a, uint32(am+au))) = R
	av = c + 80
	dS = *(*int32)(unsafe.Add(a, uint32(o)+140))
	eS = int64(*(*int32)(unsafe.Add(a, uint32(dS)+44)))
	*(*int64)(unsafe.Add(a, uint32(av+au+as))) = eS
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	dT = *(*int32)(unsafe.Add(a, uint32(o)+140))
	eT = int64(*(*int32)(unsafe.Add(a, uint32(dT)+40)))
	*(*int64)(unsafe.Add(a, uint32(av+aw<<(uint(at)%32)))) = eT
	ax = aw
	goto w
y:
	i = i + 1
	goto u
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var df, c, bQ, bR, aA, h, bS, aB, dg, dh, di, dj, dk, dl, bT, bU int32
	var bV, bW, bX, dm, dn, do, dp, bY, bZ, aC, T, w, ac, x, y, H int32
	var U, ad, aX, aD, aY, aZ, aE, b0, b1, dq, dr, a0, ds, b2, d, a1 int32
	var aF, u, b3, dt, du, b4, b5, dv, aG, v, ae, b6, b7, dw, aH, V int32
	var a2, dx, af, dy, dz, dA, dB, dC, b8, b9, ca, cb, q, f, j, g int32
	var t, cc, cd, a3, a4, ce, cf, dD, e, a5, a6, a7, a8, a9, ba, cg int32
	var ch, K, dE, ag, dF, dG, dH, dI, ah, ai, dJ, ci, cj, dK, dL, bb int32
	var dM, aI, L, bc, ck, aJ, dN, bd, cl, be, bf, bg, bh, cm, bi, aj int32
	var bj, cn, co, ak, dO, dP, dQ, al, aK, cp, cq, cr, cs, ct, F, N int32
	var O, bk, P, aL, aM, cu, dR, bl, dS, cv, cw, cx, bm, bn, aN, bo int32
	var cy, cz, cA, cB, am, cC, aO, bp, bq, aP, br, dT, cD, dU, cE, dV int32
	var cF, cG, cH, cI, cJ, Q, dW, dX, dY, an, dZ, d0, d1, d2, ao, ap int32
	var d3, cK, cL, d4, d5, cM, cN, cO, W, bs, bt, z, aQ, bu, bv, aq int32
	var ar, cP, cQ, d6, X, R, Y, bw, d7, cR, cS, bx, as, cT, d8, d9 int32
	var at, ea, eb, ec, ed, ee, cU, cV, S, i, r, G, C, by, cW, cX int32
	var aR, bz, cY, bA, I, J, bB, bC, ef, D, A, s, B, bD, eg, cZ int32
	var E, c0, au, eh, ei, ej, ek, bE, av, el, em, en, eo, Z, ep, aS int32
	var eq, aT, er, aU, es, bF, aa, c1, c2, c3, c4, bG, c5, c6, c7, bH int32
	var c8, c9, et, aw, ab, ax, eu, da, db, ev, ew, ex, bI, ay, ey, ez int32
	var eA, eB, eC, dc, eD, aV, eE, k, l, n, o, p, dd, bJ, bK, bL int32
	var bM, bN, bO, eF, aW, eG, de, eH, az int32
	var bP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dj, dx, dz, dE, dG, dN, dY, d0, d9, eb, ei, ek, em, ex, ez
	df = m.G0
	c = df - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	bQ = 256
	if l4 < 0 {
		goto J
	}
	bR = l4
K:
	if l2 < l4 {
		goto L
	}
	aA = bR
M:
	h = l2 - aA
	bS = 0
	if bS < h {
		goto N
	}
	aB = bS
O:
	m.StepsLeft = b - 1
	dg = Fn1117(m, l1, aB, c+88)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1119(m, aB, l5)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	az = -2
i:
	m.G0 = c + 96
	m.StepsLeft = b
	return az
P:
	dj = base.B2i32(h < 1)
	if h < 1 {
		goto Q
	}
	bY = aA + -1
R:
	if h < 1 {
		goto S
	}
	bZ = aA
T:
	aC = 0
	T = l1
	w = l0
	ac = bZ
	x = aC
	y = aC
	H = aC
	U = aC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ad == 0 {
		goto e
	}
	aX = T + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aX
	if ad == 32 {
		goto V
	}
	if uint32(base.I32_extend8_s(ad)+-14) < 4294967291 {
		goto W
	}
V:
	aD = w
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aY == 32 {
		goto Y
	}
	if uint32(base.I32_extend8_s(aY)+-14) < 4294967291 {
		bJ = aD
		bK = ac
		bL = x
		bM = y
		bN = H
		bO = U
		goto l
	}
Y:
	if aY == 0 {
		goto e
	}
	aD = aD + 1
	goto X
J:
	bR = bQ
	goto K
L:
	aA = bQ
	goto M
N:
	aB = h
	goto O
a:
	m.StepsLeft = b
	return 0
Q:
	m.StepsLeft = b - 1
	dk = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l5))) = dk
	bT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bU = 0
	if bU < bT {
		goto Z
	}
	bV = bU
aa:
	bW = bV + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = bW + -1
	if bX == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	dm = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	dn = Fn5240(m, dm, c+16)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		bW = bX
		goto ab
	}
	m.StepsLeft = b - 1
	Fn5111(m, l5)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	az = -1
	goto i
Z:
	bV = bT
	goto aa
ac:
	bY = -1
	goto R
S:
	bZ = 0
	goto T
e:
	de = 0
	if h < 1 {
		az = de
		goto i
	}
	m.StepsLeft = b - 1
	Fn5095(m, l5)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = U
	az = de
	goto i
ad:
	if aW == 0 {
		goto e
	}
	if U != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1119(m, aB, l5)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	az = -1
	goto i
j:
	goto ad
l:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	T = eF
	w = bJ
	ac = bK
	x = bL
	y = bM
	H = bN
	U = bO
	goto U
W:
	if ad != 37 {
		goto q
	}
	aZ = T + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aZ
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if aE == 37 {
		goto q
	}
	if aE != 42 {
		goto ae
	}
	b0 = T + 3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b0
	d = ac
	a1 = aZ
	aF = b0
	u = 2
r:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if 9 < uint32((b3+-48)&255) {
		aG = b3
		v = 0
		ae = aF
		goto af
	}
	m.StepsLeft = b - 1
	dt = Fn7203(m, aF+-1, c+92, 10)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b5
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	aG = dv
	v = dt
	ae = b5
af:
	b6 = aG & 255
	switch b6 + -104 {
	case 0, 4:
		goto ag
	case 1, 2, 3:
		aH = aG
		V = ae
		goto s
	default:
	}
	if b6 != 76 {
		aH = aG
		V = ae
		goto s
	}
ag:
	b7 = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b7
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aH = dw
	V = b7
s:
	a2 = aH & 255
	switch a2 + -91 {
	case 0:
		goto ah
	case 1, 2, 3, 4, 5, 6, 7, 13, 15, 16, 17, 18, 21, 22, 23, 25, 27, 28:
		q = v
		f = x
		j = y
		g = H
		t = u
		goto c
	case 8:
		goto ai
	case 9:
		goto t
	case 10, 11, 12:
		goto u
	case 14:
		goto aj
	case 19:
		goto ak
	case 20:
		goto al
	case 24:
		b8 = x
		b9 = y
		goto v
	case 26:
		goto am
	case 29:
		goto an
	default:
	}
	switch a2 + -68 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if a2 != 88 {
		q = v
		f = x
		j = y
		g = H
		t = u
		goto c
	}
an:
	q = v
	f = 307
	j = 16
	g = 105
	t = u
c:
	cc = 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cd == 0 {
		aW = cc
		goto j
	}
	if t&1 != 0 {
		e = w
		goto w
	}
	a3 = cd
	a4 = w
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = a3 & 255
	if ce == 0 {
		aW = cc
		goto j
	}
	if ce == 32 {
		goto ap
	}
	if uint32(base.I32_extend8_s(a3)+-14) < 4294967291 {
		e = a4
		goto w
	}
ap:
	cf = a4 + 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	a3 = dD
	a4 = cf
	goto ao
q:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dd != 0 {
		goto aq
	}
	aW = 1
	goto j
ae:
	b1 = 0
	if 9 < uint32((aE+-48)&255) {
		goto ar
	}
	m.StepsLeft = b - 1
	dq = Fn7203(m, aX, c+84, 10)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ds == 36 {
		b2 = a0 + 2
		*(*int32)(unsafe.Add(a, uint32(c)+92)) = b2
		d = bY + dq
		a1 = a0 + 1
		aF = b2
		u = b1
		goto r
	}
ar:
	d = ac
	a1 = aX
	aF = aZ
	u = b1
	goto r
b:
	bJ = k
	bK = l
	bL = n
	bM = o
	bN = p
	bO = U + 1
	goto l
ah:
	q = v
	f = x
	j = y
	g = 91
	t = u | 1
	goto c
ai:
	ca = 1
	if uint32(ca) < uint32(v) {
		goto as
	}
	cb = ca
at:
	q = cb
	f = x
	j = y
	g = 115
	t = u | 1
	goto c
v:
	q = v
	f = b8
	j = b9
	g = aH
	t = u
	goto c
aj:
	b8 = 307
	b9 = 0
	goto v
u:
	q = v
	f = x
	j = y
	g = 102
	t = u
	goto c
am:
	q = v
	f = 308
	j = 10
	g = 105
	t = u | 4
	goto c
al:
	q = v
	f = 307
	j = 8
	g = 105
	t = u
	goto c
t:
	q = v
	f = 307
	j = 10
	g = 105
	t = u
	goto c
ak:
	if aE == 42 {
		k = w
		l = d
		n = x
		o = y
		p = H
		goto b
	}
	dx = base.B2i32(h < 1)
	if h < 1 {
		goto au
	}
	if l2 <= d {
		q = v
		f = x
		j = y
		g = H
		t = u
		goto c
	}
au:
	if h < 1 {
		goto av
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if dy == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	dz = Fn3545(m, af, w-l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
x:
	k = w
	l = d + 1
	n = x
	o = y
	p = H
	goto b
av:
	m.StepsLeft = b - 1
	Fn3485(m, l5, d, w-l0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto x
aw:
	m.StepsLeft = b - 1
	Fn5096(m, af+8)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = w - l0
	goto x
as:
	cb = v
	goto at
w:
	a5 = g & 255
	switch a5 + -99 {
	case 0:
		goto ax
	case 1, 2, 4, 5:
		k = e
		l = d
		n = f
		o = j
		p = g
		goto b
	case 3:
		goto ay
	case 6:
		goto az
	default:
	}
	if a5 == 91 {
		goto aA
	}
	if a5 != 115 {
		k = e
		l = d
		n = f
		o = j
		p = g
		goto b
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	if q != 0 {
		goto aB
	}
	a6 = -1
aC:
	a7 = 0
	a8 = e
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = e + a7
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ba != 0 {
		goto aE
	}
	K = a8
m:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = K
	if t&2 != 0 {
		aV = d
		goto n
	}
	dE = base.B2i32(h < 1)
	if h < 1 {
		goto aF
	}
	if l2 <= d {
		k = e
		l = d
		n = f
		o = j
		p = g
		goto b
	}
aF:
	if h < 1 {
		goto aG
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if dF == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	dG = Fn3550(m, ag, e, K-e)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
y:
	aV = d + 1
n:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	k = eE
	l = aV
	n = f
	o = j
	p = g
	goto b
z:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	aW = base.B2i32(eD == 0)
	goto j
az:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cU)
	if uint32(q+-64) < 4294967233 {
		goto aI
	}
	cV = q
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 16
	S = cU
	i = j
	r = t | 112
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = e + S
	C = c + 16 + S
	if cV == S {
		D = C
		A = G
		s = i
		B = r
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch by + -43 {
	case 0, 2:
		goto aL
	case 1, 3, 4, 15, 16, 17, 18, 19, 20, 21, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		D = C
		A = G
		s = i
		B = r
		goto d
	case 5:
		goto aM
	case 6, 7, 8, 9, 10, 11, 12:
		goto aN
	case 13, 14:
		goto aO
	case 22, 23, 24, 25, 26, 27, 54, 55, 56, 57, 58, 59:
		goto aP
	case 45:
		goto aQ
	default:
	}
	if by != 120 {
		D = C
		A = G
		s = i
		B = r
		goto d
	}
aQ:
	if r&128 == 0 {
		D = C
		A = G
		s = i
		B = r
		goto d
	}
	if S != 1 {
		D = C
		A = G
		s = i
		B = r
		goto d
	}
	I = 16
	J = r & -129
f:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(by)
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = C + bB
	bC = S + bB
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(e+S+bB))))
	if ef != 0 {
		S = bC
		i = I
		r = J
		goto aK
	}
	D = c + 16 + bC
	A = e + bC
	s = I
	B = J
d:
	if B&32 != 0 {
		dc = A
		goto z
	}
	bD = D + -1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if eg|32 == 120 {
		goto aR
	}
	cZ = D
	E = A
aS:
	if B&2 != 0 {
		k = E
		l = d
		n = f
		o = s
		p = g
		goto b
	}
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(c0)
	m.StepsLeft = b - 1
	au = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c+16, c0, s)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if B&4 == 0 {
		goto A
	}
	if -1 < au {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	m.StepsLeft = b - 1
	ei = Fn536(m, c+16, 64, 8397432, c)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = base.B2i32(h < 1)
	if h < 1 {
		goto aT
	}
	if l2 <= d {
		k = E
		l = d
		n = f
		o = s
		p = g
		goto b
	}
aT:
	bE = d + 1
	if h < 1 {
		goto aU
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	el = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if el == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	em = Fn3549(m, av, c+16)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	k = E
	l = bE
	n = f
	o = s
	p = g
	goto b
ay:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cM)
	if uint32(q+-64) < 4294967233 {
		goto aW
	}
	cN = q
aX:
	cO = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cO
	W = cM
	bs = e
	bt = cO
	z = t | 816
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == W {
		goto k
	}
	aQ = c + 16 + W
	bu = e + W
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	switch bv + -43 {
	case 0, 2:
		goto aZ
	case 1, 4, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		X = aQ
		R = bu
		Y = z
		goto o
	case 3:
		goto a0
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto a1
	case 26:
		goto a2
	default:
	}
	if bv != 101 {
		X = aQ
		R = bu
		Y = z
		goto o
	}
a2:
	if z&544 != 512 {
		goto k
	}
	aq = z&-817 | 48
p:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(bv)
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aQ + ar
	cP = W + ar
	cQ = bs + ar
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+W+ar))))
	if d6 != 0 {
		W = cP
		bs = cQ
		bt = bt + ar
		z = aq
		goto aY
	}
	X = c + 16 + cP
	R = cQ
	Y = aq
o:
	if Y&32 != 0 {
		goto a3
	}
	bx = X
	as = R
B:
	if Y&2 != 0 {
		k = as
		l = d
		n = f
		o = j
		p = g
		goto b
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(cT)
	m.StepsLeft = b - 1
	bP = Fn143(m, c+16, cT)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = base.B2i32(h < 1)
	if h < 1 {
		goto a4
	}
	if l2 <= d {
		k = as
		l = d
		n = f
		o = j
		p = g
		goto b
	}
a4:
	if h < 1 {
		goto a5
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if ea == 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	eb = Fn3546(m, at, bP)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
C:
	k = as
	l = d + 1
	n = f
	o = j
	p = g
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bb == 94 {
		goto a7
	}
	aI = bb
	L = V
a8:
	if q != 0 {
		goto a9
	}
	bc = -1
ba:
	ck = L + 2
	aJ = L + 1
	dN = base.B2i32(aI&255 == 93)
	if aI&255 == 93 {
		goto bb
	}
	bd = aJ
bc:
	if aI&255 == 93 {
		goto bd
	}
	cl = L
be:
	bf = bd
	bh = L ^ -1 + bd
	bi = cl
	bj = 0
	be = bf
	bg = bh
	cm = bi
	aj = bj
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if cn == 45 {
		goto bg
	}
	if cn != 93 {
		cp = aj
		goto D
	}
	co = 0
	m.StepsLeft = b - 1
	ak = Fn5419(m, 1, bg, co)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if aj < 1 {
		al = 0
		goto bh
	}
	m.StepsLeft = b - 1
	dP = Fn5419(m, 2, aj, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	al = dP
bh:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aK == 93 {
		goto E
	}
	if aK == 45 {
		goto E
	}
	cr = co
	cs = aJ
	ct = L
bi:
	F = cr
	N = cs
	O = aK
	bk = ct
	P = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if aL == 93 {
		goto bk
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if aM != 45 {
		goto bl
	}
	bm = F
	bn = aL
	aN = N
	bo = P
F:
	F = bm
	N = aN + 1
	O = bn
	bk = aN
	P = bo
	goto bj
aB:
	a6 = q
	goto aC
bm:
	K = e + a6
	goto m
aE:
	if ba == 32 {
		K = a9
		goto m
	}
	if 4294967290 < uint32(base.I32_extend8_s(ba)+-14) {
		K = a9
		goto m
	}
	cg = 1
	ch = a7 + cg
	if a6 != ch {
		a7 = ch
		a8 = a8 + cg
		goto aD
	}
	goto bm
aG:
	m.StepsLeft = b - 1
	Fn3489(m, l5, d, e, K-e)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto y
aH:
	m.StepsLeft = b - 1
	Fn5096(m, ag+8)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ah = K - e
	m.StepsLeft = b - 1
	ai = Fn5415(m, ah&-8+24)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ah
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(ai))) = 94489280513
	cj = ai + 16
	if ah == ci {
		goto bn
	}
	base.MemoryCopy(m, cj, e, ah)
bn:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(cj+ah))) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ai
	goto y
a7:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	aI = dM
	L = V + 1
	goto a8
a9:
	bc = q
	goto ba
bb:
	bd = ck
	goto bc
bd:
	cl = aJ
	goto be
E:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aK)
	cr = 1
	cs = ck
	ct = aJ
	goto bi
D:
	cq = 1
	bf = be + cq
	bh = bg + cq
	bi = be
	bj = cp
	be = bf
	bg = bh
	cm = bi
	aj = bj
	goto bf
bg:
	cp = aj + 1
	goto D
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = N
	cy = 0
	if cy < P {
		goto bo
	}
	cz = cy
bp:
	cA = 0
	if cA < F {
		goto bq
	}
	cB = cA
br:
	am = e
	cC = bc
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if aO == 0 {
		Q = am
		goto G
	}
	bp = cB
	bq = ak
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp != 0 {
		goto bu
	}
	aP = al
	br = cz
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != 0 {
		goto bw
	}
	cG = 1
	cH = 0
bx:
	if bb == 94 {
		goto by
	}
	cI = cH
bz:
	if cI == 0 {
		Q = am
		goto G
	}
	cJ = cC + -1
	if cJ != 0 {
		am = am + 1
		cC = cJ
		goto bs
	}
	Q = e + bc
G:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	m.StepsLeft = b - 1
	Fn5416(m, ak)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if al == 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn5416(m, al)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
bA:
	if e == Q {
		goto e
	}
	if t&2 != 0 {
		aV = d
		goto n
	}
	dY = base.B2i32(h < 1)
	if h < 1 {
		goto bB
	}
	if l2 <= d {
		k = e
		l = d
		n = f
		o = j
		p = g
		goto b
	}
bB:
	if h < 1 {
		goto bC
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if dZ == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	d0 = Fn3550(m, an, e, Q-e)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
H:
	aV = d + 1
	goto n
bl:
	if aL != 45 {
		goto bE
	}
	if aM != 93 {
		goto bF
	}
	cu = ak + F
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(O)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(cu+1))) = uint8(dR)
	cx = F + 2
bG:
	bm = cx
	bn = O
	aN = N
	bo = P
	goto F
bE:
	*(*uint8)(unsafe.Add(a, uint32(ak+F))) = uint8(aL)
	cx = F + 1
	goto bG
bF:
	bl = al + P<<1
	if aM <= base.I32_extend8_s(O) {
		goto bH
	}
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(O)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cv = dS
bI:
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+1)) = uint8(cv)
	bm = F
	bn = O
	aN = N + cw
	bo = P + cw
	goto F
bH:
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(aM)
	cv = O
	goto bI
bo:
	cz = P
	goto bp
bq:
	cB = F
	goto br
I:
	cG = 0
	cH = cF
	goto bx
bJ:
	cF = cE
	goto I
bu:
	cE = 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dV != aO&255 {
		bp = bp + -1
		bq = bq + cE
		goto bt
	}
	goto bJ
bw:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if aO < dT {
		goto bK
	}
	cD = 1
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aP+cD))))
	if aO <= dU {
		cF = cD
		goto I
	}
bK:
	aP = aP + 2
	br = br + -1
	goto bv
by:
	cI = cG
	goto bz
bC:
	m.StepsLeft = b - 1
	Fn3489(m, l5, d, e, Q-e)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto H
bD:
	m.StepsLeft = b - 1
	Fn5096(m, an+8)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ao = Q - e
	m.StepsLeft = b - 1
	ap = Fn5415(m, ao&-8+24)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ao
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(ap))) = 94489280513
	cL = ap + 16
	if ao == cK {
		goto bL
	}
	base.MemoryCopy(m, cL, e, ao)
bL:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(cL+ao))) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ap
	goto H
aW:
	cN = 63
	goto aX
k:
	X = bt
	R = bs
	Y = z
	goto o
a0:
	if z&256 == 0 {
		goto k
	}
	aq = z & -273
	goto p
aZ:
	if z&16 == 0 {
		goto k
	}
	aq = z & -17
	goto p
a1:
	aq = z & -49
	goto p
a3:
	if Y&512 != 0 {
		dc = R
		goto z
	}
	bw = X + -1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bw
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if d7|32 == 101 {
		bx = bw
		as = R + -1
		goto B
	}
	cR = -2
	cS = X + cR
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cS
	bx = cS
	as = R + cR
	goto B
a5:
	m.StepsLeft = b - 1
	Fn3486(m, l5, d, bP)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto C
a6:
	m.StepsLeft = b - 1
	Fn5096(m, at+8)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(at)+8)) = bP
	goto C
aI:
	cV = 63
	goto aJ
aL:
	if r&16 == 0 {
		D = C
		A = G
		s = i
		B = r
		goto d
	}
	I = i
	J = r & -17
	goto f
aP:
	if i < 11 {
		D = C
		A = G
		s = i
		B = r
		goto d
	}
	I = i
	J = r & -177
	goto f
aO:
	if i != 0 {
		goto bM
	}
	bA = 10
bN:
	if bA < 9 {
		D = C
		A = G
		s = i
		B = r
		goto d
	}
	I = bA
	J = r & -177
	goto f
aN:
	if i != 0 {
		goto bO
	}
	cY = 10
bP:
	I = cY
	J = r & -177
	goto f
aM:
	cW = r | 128
	if i == 16 {
		goto bQ
	}
	cX = r
bR:
	if i != 0 {
		goto bS
	}
	aR = cW
bT:
	if i != 0 {
		goto bU
	}
	bz = 8
bV:
	if aR&64 == 0 {
		goto bW
	}
	I = bz
	J = aR & -113
	goto f
bQ:
	cX = cW
	goto bR
bS:
	aR = cX
	goto bT
bU:
	bz = i
	goto bV
bW:
	I = bz
	J = aR & -241
	goto f
bO:
	cY = i
	goto bP
bM:
	bA = i
	goto bN
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bD
	cZ = bD
	E = A + -1
	goto aS
A:
	ex = base.B2i32(h < 1)
	if h < 1 {
		goto bX
	}
	if l2 <= d {
		k = E
		l = d
		n = f
		o = s
		p = g
		goto b
	}
bX:
	bI = d + 1
	if h < 1 {
		goto bY
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	ey = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if ey == 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	ez = Fn3545(m, ay, au)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	k = E
	l = bI
	n = f
	o = s
	p = g
	goto b
aU:
	m.StepsLeft = b - 1
	Fn3488(m, l5, d, c+16)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	k = E
	l = bE
	n = f
	o = s
	p = g
	goto b
aV:
	m.StepsLeft = b - 1
	Fn5096(m, av+8)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Z = c + 16
	if Z&3 == 0 {
		aa = Z
		goto g
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ep != 0 {
		goto b0
	}
	ab = Z - Z
b1:
	m.StepsLeft = b - 1
	ax = Fn5415(m, ab&-8+24)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ab
	da = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(ax))) = 94489280513
	db = ax + 16
	if ab == da {
		goto b2
	}
	base.MemoryCopy(m, db, c+16, ab)
b2:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(db+ab))) = uint8(ev)
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ax
	k = E
	l = bE
	n = f
	o = s
	p = g
	goto b
h:
	ab = aw - Z
	goto b1
g:
	c1 = aa + -5
	c2 = aa + -4
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 4
	c4 = c1 + c3
	bG = c2 + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	c6 = -2139062144
	if (16843008-c5|c5)&c6 == c6 {
		c1 = c4
		c2 = bG
		goto b3
	}
	c7 = c4
	bH = bG
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 1
	c9 = c7 + c8
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if et != 0 {
		c7 = c9
		bH = bH + c8
		goto b4
	}
	aw = c9
	goto h
b0:
	aS = c + 17
	if aS&3 == 0 {
		aa = aS
		goto g
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if eq == 0 {
		aw = aS
		goto h
	}
	aT = c + 18
	if aT&3 == 0 {
		aa = aT
		goto g
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if er == 0 {
		aw = aT
		goto h
	}
	aU = c + 19
	if aU&3 == 0 {
		aa = aU
		goto g
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if es == 0 {
		aw = aU
		goto h
	}
	bF = c + 20
	if bF&3 != 0 {
		aw = bF
		goto h
	}
	aa = bF
	goto g
bY:
	m.StepsLeft = b - 1
	Fn3485(m, l5, d, au)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	k = E
	l = bI
	n = f
	o = s
	p = g
	goto b
bZ:
	m.StepsLeft = b - 1
	Fn5096(m, ay+8)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = au
	k = E
	l = bI
	n = f
	o = s
	p = g
	goto b
aq:
	if ad != dd {
		goto e
	}
	bJ = w + 1
	bK = ac
	bL = x
	bM = y
	bN = H
	bO = U
	goto l
}
func Fn1141(m *base.Module, l0 int32, l1 int32) {
	ao := m.StepsLeft
	d := m.M
	var du, e, dk, ap, j, by, aq, k, dl, dm, ar, bz, l, bA, bB, as int32
	var bC, dn, n, c, o, p, q, bD, at, do, au, r, s, t, u, av int32
	var bE, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, aw, am, an, ax, ay int32
	var az, aA, aB, bF, bG, bH, bI, bJ, dp, dq, dr, a, f, bK, b, aC int32
	var aD, bL, aE, bM, bN, aF, aG, bO, bP, aH, aI, bQ, aJ, bR, bS, aK int32
	var aL, bT, bU, aM, aN, bV, aO, bW, bX, aP, aQ, bY, bZ, aR, aS, aT int32
	var b0, b1, b2, b3, b4, b5, g, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aU, aV, cG, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, cH, bx, cI, cJ, i, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ds, di, dj, dt int32
	du = m.G0
	e = du - 64
	m.G0 = e
	dk = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(d, uint32(l0)))
	k = 0
	for {
		ao--
		if ao < 0 {
			ao = base.StepsOut(m, ao)
		}
		if k == 64 {
			break
		}
		dl = *(*int32)(unsafe.Add(d, uint32(l1+k)))
		dm = 16711935
		*(*int32)(unsafe.Add(d, uint32(e+k))) = base.I32_rotr(dl&dm, int32(8)) | base.I32_rotr(dl, int32(24))&dm
		k = k + 4
		continue
		break
	}
	ar = *(*int32)(unsafe.Add(d, uint32(e)+32))
	bz = *(*int32)(unsafe.Add(d, uint32(e)+24))
	l = *(*int32)(unsafe.Add(d, uint32(e)+56))
	bA = *(*int32)(unsafe.Add(d, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(d, uint32(e)+12))
	as = *(*int32)(unsafe.Add(d, uint32(e)+44))
	bC = *(*int32)(unsafe.Add(d, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(d, uint32(e)))
	n = *(*int32)(unsafe.Add(d, uint32(e)+52))
	c = 1
	o = base.I32_rotl(bC^dn^ar^n, c)
	p = base.I32_rotl(bA^bB^as^o, c)
	q = base.I32_rotl(ar^bz^l^p, c)
	bD = *(*int32)(unsafe.Add(d, uint32(e)+16))
	at = *(*int32)(unsafe.Add(d, uint32(e)+48))
	do = *(*int32)(unsafe.Add(d, uint32(e)+4))
	au = *(*int32)(unsafe.Add(d, uint32(e)+36))
	r = base.I32_rotl(bB^do^au^l, c)
	s = base.I32_rotl(bz^bD^at^r, c)
	t = base.I32_rotl(as^au^r^q, c)
	u = base.I32_rotl(l^at^s^t, c)
	av = *(*int32)(unsafe.Add(d, uint32(e)+40))
	bE = *(*int32)(unsafe.Add(d, uint32(e)+28))
	v = *(*int32)(unsafe.Add(d, uint32(e)+60))
	w = base.I32_rotl(bD^bC^av^v, c)
	x = base.I32_rotl(bE^bA^n^w, c)
	y = base.I32_rotl(av^ar^o^x, c)
	z = base.I32_rotl(n^as^p^y, c)
	A = base.I32_rotl(o^l^q^z, c)
	B = base.I32_rotl(p^r^t^A, c)
	C = base.I32_rotl(q^s^u^B, c)
	D = base.I32_rotl(au^bE^v^s, c)
	E = base.I32_rotl(at^av^w^D, c)
	F = base.I32_rotl(r^v^D^u, c)
	G = base.I32_rotl(s^w^E^F, c)
	H = base.I32_rotl(t^D^F^C, c)
	I = base.I32_rotl(u^E^G^H, c)
	J = base.I32_rotl(v^n^x^E, c)
	K = base.I32_rotl(w^o^y^J, c)
	L = base.I32_rotl(x^p^z^K, c)
	N = base.I32_rotl(y^q^A^L, c)
	O = base.I32_rotl(z^t^B^N, c)
	P = base.I32_rotl(A^u^C^O, c)
	Q = base.I32_rotl(B^F^H^P, c)
	R = base.I32_rotl(C^G^I^Q, c)
	S = base.I32_rotl(D^x^J^G, c)
	T = base.I32_rotl(E^y^K^S, c)
	U = base.I32_rotl(F^J^S^I, c)
	V = base.I32_rotl(G^K^T^U, c)
	W = base.I32_rotl(H^S^U^R, c)
	X = base.I32_rotl(I^T^V^W, c)
	Y = base.I32_rotl(J^z^L^T, c)
	Z = base.I32_rotl(K^A^N^Y, c)
	aa = base.I32_rotl(L^B^O^Z, c)
	ab = base.I32_rotl(N^C^P^aa, c)
	ac = base.I32_rotl(O^H^Q^ab, c)
	ad = base.I32_rotl(P^I^R^ac, c)
	ae = base.I32_rotl(Q^U^W^ad, c)
	af = base.I32_rotl(R^V^X^ae, c)
	*(*int32)(unsafe.Add(d, uint32(e))) = af
	ag = base.I32_rotl(S^L^Y^V, c)
	ah = base.I32_rotl(T^N^Z^ag, c)
	ai = base.I32_rotl(Y^O^aa^ah, c)
	aj = base.I32_rotl(U^Y^ag^X, c)
	ak = base.I32_rotl(V^Z^ah^aj, c)
	al = base.I32_rotl(ag^aa^ai^ak, c)
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = al
	aw = base.I32_rotl(W^ag^aj^af, c)
	*(*int32)(unsafe.Add(d, uint32(e)+12)) = aw
	am = base.I32_rotl(Z^P^ab^ai, c)
	an = base.I32_rotl(aa^Q^ac^am, c)
	ax = base.I32_rotl(ab^R^ad^an, c)
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = ax
	ay = base.I32_rotl(ah^ab^am^al, c)
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = ay
	az = base.I32_rotl(ac^W^ae^ax, c)
	*(*int32)(unsafe.Add(d, uint32(e)+20)) = az
	aA = base.I32_rotl(ai^ac^an^ay, c)
	*(*int32)(unsafe.Add(d, uint32(e)+28)) = aA
	aB = base.I32_rotl(X^ah^ak^aw, c)
	*(*int32)(unsafe.Add(d, uint32(e)+24)) = aB
	bF = base.I32_rotl(ad^X^af^az, c)
	*(*int32)(unsafe.Add(d, uint32(e)+32)) = bF
	bG = base.I32_rotl(aj^ai^al^aB, c)
	*(*int32)(unsafe.Add(d, uint32(e)+36)) = bG
	bH = base.I32_rotl(ae^aj^aw^bF, c)
	*(*int32)(unsafe.Add(d, uint32(e)+44)) = bH
	bI = base.I32_rotl(am^ad^ax^aA, c)
	*(*int32)(unsafe.Add(d, uint32(e)+40)) = bI
	bJ = base.I32_rotl(ak^am^ay^bG, c)
	*(*int32)(unsafe.Add(d, uint32(e)+48)) = bJ
	dp = base.I32_rotl(al^an^aA^bJ, c)
	*(*int32)(unsafe.Add(d, uint32(e)+60)) = dp
	dq = base.I32_rotl(af^ak^aB^bH, c)
	*(*int32)(unsafe.Add(d, uint32(e)+56)) = dq
	dr = base.I32_rotl(an^ae^az^bI, c)
	*(*int32)(unsafe.Add(d, uint32(e)+52)) = dr
	a = 5
	f = 1518500249
	bK = dn + (base.I32_rotl(aq, a) + dk + ((ap^j)&by ^ ap)) + f
	b = 30
	aC = base.I32_rotl(bK, b)
	aD = base.I32_rotl(by, b)
	bL = do + (ap + ((aD^j)&aq ^ j)) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(aq, b)
	bM = j + bC + (bK&(aD^aE) ^ aD) + base.I32_rotl(bL, a) + f
	bN = bB + aD + (bL&(aC^aE) ^ aE) + base.I32_rotl(bM, a) + f
	aF = base.I32_rotl(bM, b)
	aG = base.I32_rotl(bL, b)
	bO = aE + bD + (bM&(aG^aC) ^ aC) + base.I32_rotl(bN, a) + f
	bP = bA + aC + (bN&(aF^aG) ^ aG) + base.I32_rotl(bO, a) + f
	aH = base.I32_rotl(bP, b)
	aI = base.I32_rotl(bN, b)
	bQ = bz + aG + (bO&(aI^aF) ^ aF) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bO, b)
	bR = bE + aF + (bP&(aJ^aI) ^ aI) + base.I32_rotl(bQ, a) + f
	bS = ar + aI + (bQ&(aH^aJ) ^ aJ) + base.I32_rotl(bR, a) + f
	aK = base.I32_rotl(bR, b)
	aL = base.I32_rotl(bQ, b)
	bT = au + aJ + (bR&(aL^aH) ^ aH) + base.I32_rotl(bS, a) + f
	bU = av + aH + (bS&(aK^aL) ^ aL) + base.I32_rotl(bT, a) + f
	aM = base.I32_rotl(bU, b)
	aN = base.I32_rotl(bS, b)
	bV = as + aL + (bT&(aN^aK) ^ aK) + base.I32_rotl(bU, a) + f
	aO = base.I32_rotl(bT, b)
	bW = at + aK + (bU&(aO^aN) ^ aN) + base.I32_rotl(bV, a) + f
	bX = n + aN + (bV&(aM^aO) ^ aO) + base.I32_rotl(bW, a) + f
	aP = base.I32_rotl(bW, b)
	aQ = base.I32_rotl(bV, b)
	bY = l + aO + (bW&(aQ^aM) ^ aM) + base.I32_rotl(bX, a) + f
	bZ = v + aM + (bX&(aP^aQ) ^ aQ) + base.I32_rotl(bY, a) + f
	aR = base.I32_rotl(bZ, b)
	aS = base.I32_rotl(bY, b)
	aT = base.I32_rotl(bX, b)
	b0 = o + aQ + (bY&(aT^aP) ^ aP) + base.I32_rotl(bZ, a) + f
	b1 = r + aP + (bZ&(aS^aT) ^ aT) + base.I32_rotl(b0, a) + f
	b2 = base.I32_rotl(b1, b)
	b3 = base.I32_rotl(b0, b)
	b4 = w + aT + (b0&(aR^aS) ^ aS) + base.I32_rotl(b1, a) + f
	b5 = p + aS + (b1&(b3^aR) ^ aR) + base.I32_rotl(b4, a) + f
	g = 1859775393
	b6 = s + aR + (b2 ^ b3 ^ b4) + base.I32_rotl(b5, a) + g
	b7 = base.I32_rotl(b6, b)
	b8 = base.I32_rotl(b5, b)
	b9 = base.I32_rotl(b4, b)
	ca = x + b3 + (b9 ^ b2 ^ b5) + base.I32_rotl(b6, a) + g
	cb = q + b2 + (b8 ^ b9 ^ b6) + base.I32_rotl(ca, a) + g
	cc = base.I32_rotl(cb, b)
	cd = base.I32_rotl(ca, b)
	ce = D + b9 + (b7 ^ b8 ^ ca) + base.I32_rotl(cb, a) + g
	cf = y + b8 + (cd ^ b7 ^ cb) + base.I32_rotl(ce, a) + g
	cg = t + b7 + (cc ^ cd ^ ce) + base.I32_rotl(cf, a) + g
	ch = base.I32_rotl(cg, b)
	ci = base.I32_rotl(cf, b)
	cj = base.I32_rotl(ce, b)
	ck = E + cd + (cj ^ cc ^ cf) + base.I32_rotl(cg, a) + g
	cl = z + cc + (ci ^ cj ^ cg) + base.I32_rotl(ck, a) + g
	cm = base.I32_rotl(cl, b)
	cn = base.I32_rotl(ck, b)
	co = u + cj + (ch ^ ci ^ ck) + base.I32_rotl(cl, a) + g
	cp = J + ci + (cn ^ ch ^ cl) + base.I32_rotl(co, a) + g
	cq = A + ch + (cm ^ cn ^ co) + base.I32_rotl(cp, a) + g
	cr = base.I32_rotl(cq, b)
	cs = base.I32_rotl(cp, b)
	ct = base.I32_rotl(co, b)
	cu = F + cn + (ct ^ cm ^ cp) + base.I32_rotl(cq, a) + g
	cv = K + cm + (cs ^ ct ^ cq) + base.I32_rotl(cu, a) + g
	cw = base.I32_rotl(cv, b)
	cx = base.I32_rotl(cu, b)
	cy = B + ct + (cr ^ cs ^ cu) + base.I32_rotl(cv, a) + g
	cz = G + cs + (cx ^ cr ^ cv) + base.I32_rotl(cy, a) + g
	cA = L + cr + (cw ^ cx ^ cy) + base.I32_rotl(cz, a) + g
	cB = base.I32_rotl(cA, b)
	cC = base.I32_rotl(cy, b)
	cD = base.I32_rotl(cz, b)
	cE = C + cx + (cC ^ cw ^ cz) + base.I32_rotl(cA, a) + g
	cF = S + cw + (cD ^ cC ^ cA) + base.I32_rotl(cE, a) + g
	aU = N + cC + (cB ^ cD ^ cE) + base.I32_rotl(cF, a) + g
	aV = base.I32_rotl(cF, b)
	cG = base.I32_rotl(cE, b)
	aW = H + cD + (cG ^ cB ^ cF) + base.I32_rotl(aU, a) + g
	h = -1894007588
	aX = T + cB + ((aU|aV)&cG | aU&aV) + base.I32_rotl(aW, a) + h
	aY = base.I32_rotl(aX, b)
	aZ = base.I32_rotl(aU, b)
	a0 = O + cG + ((aW|aZ)&aV | aW&aZ) + base.I32_rotl(aX, a) + h
	a1 = base.I32_rotl(aW, b)
	a2 = I + aV + ((aX|a1)&aZ | aX&a1) + base.I32_rotl(a0, a) + h
	a3 = Y + aZ + ((a0|aY)&a1 | a0&aY) + base.I32_rotl(a2, a) + h
	a4 = base.I32_rotl(a2, b)
	a5 = base.I32_rotl(a0, b)
	a6 = P + a1 + ((a2|a5)&aY | a2&a5) + base.I32_rotl(a3, a) + h
	a7 = U + aY + ((a3|a4)&a5 | a3&a4) + base.I32_rotl(a6, a) + h
	a8 = base.I32_rotl(a7, b)
	a9 = base.I32_rotl(a3, b)
	ba = Z + a5 + ((a6|a9)&a4 | a6&a9) + base.I32_rotl(a7, a) + h
	bb = base.I32_rotl(a6, b)
	bc = Q + a4 + ((a7|bb)&a9 | a7&bb) + base.I32_rotl(ba, a) + h
	bd = V + a9 + ((ba|a8)&bb | ba&a8) + base.I32_rotl(bc, a) + h
	be = base.I32_rotl(bc, b)
	bf = base.I32_rotl(ba, b)
	bg = aa + bb + ((bc|bf)&a8 | bc&bf) + base.I32_rotl(bd, a) + h
	bh = R + a8 + ((bd|be)&bf | bd&be) + base.I32_rotl(bg, a) + h
	bi = base.I32_rotl(bh, b)
	bj = base.I32_rotl(bd, b)
	bk = ag + bf + ((bg|bj)&be | bg&bj) + base.I32_rotl(bh, a) + h
	bl = base.I32_rotl(bg, b)
	bm = ab + be + ((bh|bl)&bj | bh&bl) + base.I32_rotl(bk, a) + h
	bn = W + bj + ((bk|bi)&bl | bk&bi) + base.I32_rotl(bm, a) + h
	bo = base.I32_rotl(bm, b)
	bp = base.I32_rotl(bk, b)
	bq = ah + bl + ((bm|bp)&bi | bm&bp) + base.I32_rotl(bn, a) + h
	br = ac + bi + ((bn|bo)&bp | bn&bo) + base.I32_rotl(bq, a) + h
	bs = base.I32_rotl(br, b)
	bt = base.I32_rotl(bq, b)
	bu = base.I32_rotl(bn, b)
	bv = X + bp + ((bq|bu)&bo | bq&bu) + base.I32_rotl(br, a) + h
	bw = ai + bo + ((br|bt)&bu | br&bt) + base.I32_rotl(bv, a) + h
	cH = base.I32_rotl(bw, b)
	bx = base.I32_rotl(bv, b)
	cI = ad + bu + ((bv|bs)&bt | bv&bs) + base.I32_rotl(bw, a) + h
	cJ = aj + bt + ((bw|bx)&bs | bw&bx) + base.I32_rotl(cI, a) + h
	i = -899497514
	cK = am + bs + (cH ^ bx ^ cI) + base.I32_rotl(cJ, a) + i
	cL = base.I32_rotl(cK, b)
	cM = base.I32_rotl(cJ, b)
	cN = base.I32_rotl(cI, b)
	cO = ae + bx + (cN ^ cH ^ cJ) + base.I32_rotl(cK, a) + i
	cP = ak + cH + (cM ^ cN ^ cK) + base.I32_rotl(cO, a) + i
	cQ = base.I32_rotl(cP, b)
	cR = base.I32_rotl(cO, b)
	cS = an + cN + (cL ^ cM ^ cO) + base.I32_rotl(cP, a) + i
	cT = af + cM + (cR ^ cL ^ cP) + base.I32_rotl(cS, a) + i
	cU = al + cL + (cQ ^ cR ^ cS) + base.I32_rotl(cT, a) + i
	cV = base.I32_rotl(cU, b)
	cW = base.I32_rotl(cT, b)
	cX = base.I32_rotl(cS, b)
	cY = ax + cR + (cX ^ cQ ^ cT) + base.I32_rotl(cU, a) + i
	cZ = aw + cQ + (cW ^ cX ^ cU) + base.I32_rotl(cY, a) + i
	c0 = base.I32_rotl(cZ, b)
	c1 = base.I32_rotl(cY, b)
	c2 = ay + cX + (cV ^ cW ^ cY) + base.I32_rotl(cZ, a) + i
	c3 = az + cW + (c1 ^ cV ^ cZ) + base.I32_rotl(c2, a) + i
	c4 = aB + cV + (c0 ^ c1 ^ c2) + base.I32_rotl(c3, a) + i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	c7 = base.I32_rotl(c2, b)
	c8 = aA + c1 + (c7 ^ c0 ^ c3) + base.I32_rotl(c4, a) + i
	c9 = bF + c0 + (c6 ^ c7 ^ c4) + base.I32_rotl(c8, a) + i
	da = base.I32_rotl(c9, b)
	db = base.I32_rotl(c8, b)
	dc = bG + c7 + (c5 ^ c6 ^ c8) + base.I32_rotl(c9, a) + i
	dd = bI + c6 + (db ^ c5 ^ c9) + base.I32_rotl(dc, a) + i
	de = bH + c5 + (da ^ db ^ dc) + base.I32_rotl(dd, a) + i
	df = base.I32_rotl(de, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+16)) = df + dk
	dg = base.I32_rotl(dc, b)
	dh = bJ + db + (dg ^ da ^ dd) + base.I32_rotl(de, a) + i
	ds = base.I32_rotl(dh, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+12)) = ds + ap
	di = base.I32_rotl(dd, b)
	dj = dr + da + (di ^ dg ^ de) + base.I32_rotl(dh, a) + i
	*(*int32)(unsafe.Add(d, uint32(l0)+8)) = base.I32_rotl(dj, b) + j
	dt = dq + dg + (df ^ di ^ dh) + base.I32_rotl(dj, a) + i
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = dt + by
	*(*int32)(unsafe.Add(d, uint32(l0))) = aq + dp + di + (ds ^ df ^ dj) + base.I32_rotl(dt, a) + i
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e + 64
	m.StepsLeft = ao
	return
}
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, ci, c, aO, aP, ak, j, cj, S, ck, T, cl, U, cm, al, r int32
	var aQ, aR, aS, aT, am, aU, aV, aW, an, aX, aY, cn, I, aZ, a0, a1 int32
	var co, a2, cp, cq, cr, cs, s, V, ao, W, a3, ct, cu, cv, cw, cx int32
	var a4, J, ap, g, a5, cy, X, Y, a6, Z, aq, cz, a7, ar, as, at int32
	var a8, a9, ba, bb, bc, au, aa, av, cA, bd, aw, ax, ay, be, bf, bg int32
	var bh, bi, az, bj, k, cB, ab, cC, ac, cD, ad, cE, aA, t, bk, bl int32
	var bm, bn, aB, bo, bp, bq, aC, br, bs, cF, K, bt, bu, cG, aD, cH int32
	var cI, cJ, cK, u, cL, bv, cM, cN, cO, bw, bx, by, cP, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, v, bL, cQ, bM, cR, cS, cT int32
	var bN, cU, w, bO, cV, bP, cW, cX, cY, bQ, h, x, i, y, z, A int32
	var l, n, o, p, B, C, d, q, bR, cZ, c0, aE, ae, af, bS, aF int32
	var bT, c1, c2, aG, bU, bV, c3, c4, c5, bW, bX, aH, aI, aJ, c6, c7 int32
	var c8, c9, aK, L, da, db, N, dc, dd, O, de, df, D, dg, dh, di int32
	var dj, E, dk, dl, dm, dn, do, bY, dp, bZ, F, dq, dr, ds, dt, du int32
	var G, dv, dw, dx, dy, dz, b0, dA, b1, dB, b2, dC, b3, dD, b4, dE int32
	var b5, dF, dG, e, dH, dI, dJ, dK, ag, P, f, dL, dM, ah, dN, ai int32
	var dO, b6, aj, dP, aL, H, b7, b8, b9, ca, aM, cb, cc, cd, aN, ce int32
	var cf, dQ, Q, cg, dR, dS, dT, dU, dV, dW, dX, ch, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	_, _ = dS, dW
	R = 0
	ci = m.G0
	c = ci - 4496
	m.G0 = c
	base.MemoryFill(m, c+4352, R, int32(144))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = R
	aO = l1 + -9
	if 15 < uint32(l1) {
		g = R
		goto k
	}
	aP = 0
	if int32(1)<<(uint(l1)%32)&36352 == aP {
		g = aP
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == 0 {
		goto z
	}
	j = l0 + 16
	if j&3 == 0 {
		r = j
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cj != 0 {
		goto A
	}
	aZ = j - j
B:
	if ak == aZ {
		goto C
	}
z:
	if uint32(aO) < 5 {
		goto o
	}
	a0 = 14
	if l1&a0 == a0 {
		goto o
	}
	if ak == 0 {
		goto o
	}
	a1 = 0
	m.StepsLeft = b - 1
	Fn6840(m, a1, 2, 8479758, a1)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
a:
	m.G0 = c + 4496
	m.StepsLeft = b
	return
p:
	switch l1 {
	case 0, 18:
		goto D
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
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 12:
		goto P
	case 13:
		goto Q
	case 14:
		goto R
	case 15:
		goto S
	case 16, 17:
		goto T
	default:
	}
	ch = 0
	m.StepsLeft = b - 1
	Fn6840(m, ch, 2, 8464407, ch)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
U:
	bT = 2
	c1 = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(bT)%32))+uint32(_consts[72])))
	c2 = m.G0
	aG = c2 - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bU = Fn7001(m, J, aG+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	bV = -1
	if bU != bV {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 44
	bW = bV
W:
	m.G0 = aG + 16
	if bW != 0 {
		goto X
	}
	bX = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bX
	goto a
k:
	a5 = base.I32_rotl(l1+-8, int32(31))
	if 5 < uint32(a5) {
		X = R
		goto Z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[73])))
	X = cy
Z:
	if 18 < uint32(l1) {
		Y = X
		goto s
	}
	if int32(1)<<(uint(l1)%32)&327168 == 0 {
		Y = X
		goto s
	}
	Y = X | 2
s:
	a6 = Y & 1
	if a6 == 0 {
		goto aa
	}
	Z = *(*int32)(unsafe.Add(a, _consts[74]))
	if l0 != Z {
		goto ab
	}
	h = 11247980
	x = g
	i = 11247984
	y = 11247952
	z = 11248016
	A = 11248008
	l = 11248056
	n = 11248040
	o = 11248024
	p = 11248000
	B = 11247992
	C = 11247968
	d = 11247976
	q = 11247960
e:
	bR = 2
	if uint32(aO) <= uint32(bR) {
		goto ac
	}
	aH = 4
	aI = 1
	aJ = bR
	goto p
C:
	m.StepsLeft = b - 1
	a2 = Fn2961(m, j, c+4348, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if a2 != 11157616 {
		g = a2
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	cr = Fn2813(m, cq)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if cr == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
f:
	aZ = I - j
	goto B
d:
	aQ = r + -5
	aR = r + -4
ae:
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
		goto ae
	}
	aW = aT
	an = am
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cn != 0 {
		aW = aY
		an = an + aX
		goto af
	}
	I = aY
	goto f
A:
	S = l0 + 17
	if S&3 == 0 {
		r = S
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ck == 0 {
		I = S
		goto f
	}
	T = l0 + 18
	if T&3 == 0 {
		r = T
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cl == 0 {
		I = T
		goto f
	}
	U = l0 + 19
	if U&3 == 0 {
		r = U
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cm == 0 {
		I = U
		goto f
	}
	al = l0 + 20
	if al&3 != 0 {
		I = al
		goto f
	}
	r = al
	goto d
b:
	m.StepsLeft = b
	return
ad:
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	V = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = s + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if uint32((W+-48)&255) < 10 {
		goto t
	}
	if uint32((W&223+-65)&255) < 26 {
		goto t
	}
	a3 = W + -43
	if 3 < uint32(a3) {
		goto u
	}
	if a3 == 1 {
		goto u
	}
t:
	V = V + 1
	goto ag
u:
	if V == 0 {
		J = s
		goto l
	}
	if W != 58 {
		J = s
		goto l
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if ct != 47 {
		J = s
		goto l
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ao+2))))
	if cu != 47 {
		J = s
		goto l
	}
	m.StepsLeft = b - 1
	cv = Fn2809(m, s, c+240)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if cv != 0 {
		goto ah
	}
	a4 = cx
ai:
	J = a4
l:
	ap = l1 + -9
	if 6 < uint32(ap) {
		goto aj
	}
	if int32(base.Ui32(int32(71))>>(uint(ap&255)%32))&1 != 0 {
		goto U
	}
aj:
	g = 11157616
	goto k
ah:
	a4 = c + 240
	goto ai
c:
	if g != 0 {
		u = g
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bj == 0 {
		goto v
	}
	k = l0 + 16
	if k&3 == 0 {
		t = k
		goto g
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cB != 0 {
		goto ak
	}
	bt = k - k
al:
	if bj == bt {
		goto am
	}
	if 18 < uint32(l1) {
		goto an
	}
	if int32(1)<<(uint(l1)%32)&327168 != 0 {
		goto v
	}
an:
	bu = 0
	m.StepsLeft = b - 1
	Fn6840(m, bu, 2, 8479758, bu)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
aa:
	aa = *(*int32)(unsafe.Add(a, _consts[75]))
	if l0 != aa {
		goto ao
	}
	h = 11247836
	x = g
	i = 11247840
	y = 11247808
	z = 11247872
	A = 11247864
	l = 11247912
	n = 11247896
	o = 11247880
	p = 11247856
	B = 11247848
	C = 11247824
	d = 11247832
	q = 11247816
	goto e
ab:
	if Z == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aq != cz {
		goto c
	}
	a7 = 16
	ar = 0
	if aq == ar {
		au = ar
		goto w
	}
	as = l0 + a7
	at = Z + a7
	a8 = aq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if a9 != ba {
		goto aq
	}
	bb = 1
	bc = a8 + -1
	if bc != 0 {
		as = as + bb
		at = at + bb
		a8 = bc
		goto ap
	}
	au = ar
w:
	if au != 0 {
		goto c
	}
	h = 11247980
	x = g
	i = 11247984
	y = 11247952
	z = 11248016
	A = 11248008
	l = 11248056
	n = 11248040
	o = 11248024
	p = 11248000
	B = 11247992
	C = 11247968
	d = 11247976
	q = 11247960
	goto e
aq:
	au = a9 - ba
	goto w
ao:
	if aa == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if av != cA {
		goto c
	}
	bd = 16
	aw = 0
	if av == aw {
		az = aw
		goto x
	}
	ax = l0 + bd
	ay = aa + bd
	be = av
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bf != bg {
		goto as
	}
	bh = 1
	bi = be + -1
	if bi != 0 {
		ax = ax + bh
		ay = ay + bh
		be = bi
		goto ar
	}
	az = aw
x:
	if az != 0 {
		goto c
	}
	h = 11247836
	x = g
	i = 11247840
	y = 11247808
	z = 11247872
	A = 11247864
	l = 11247912
	n = 11247896
	o = 11247880
	p = 11247856
	B = 11247848
	C = 11247824
	d = 11247832
	q = 11247816
	goto e
as:
	az = bf - bg
	goto x
at:
	bz = c + 4416
	bA = c + 4408
	bB = c + 4456
	bC = c + 4440
	bD = c + 4424
	bE = c + 4400
	bF = c + 4392
	bG = c + 4368
	bH = c + 4376
	bI = c + 4360
	bJ = c + 4384
	bK = c + 4380
	if a6 == 0 {
		goto au
	}
	v = *(*int32)(unsafe.Add(a, _consts[74]))
	if v == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bL&64 != 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto m
	}
	if bL&128 == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
m:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cS&64 != 0 {
		goto aw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cT + 1
aw:
	*(*int32)(unsafe.Add(a, _consts[74])) = l0
	bN = c + 4352
	base.MemoryCopy(m, int32(11247952), bN, int32(144))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if cU&61440 == 40960 {
		h = bK
		x = u
		i = bJ
		y = bN
		z = bz
		A = bA
		l = bB
		n = bC
		o = bD
		p = bE
		B = bF
		C = bG
		d = bH
		q = bI
		goto e
	}
au:
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	if w == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bO&64 != 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	bP = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto n
	}
	if bO&128 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn7239(m, w)
	a = m.M
	b = m.StepsLeft
n:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cX&64 != 0 {
		goto ay
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY + 1
ay:
	*(*int32)(unsafe.Add(a, _consts[75])) = l0
	bQ = c + 4352
	base.MemoryCopy(m, int32(11247808), bQ, int32(144))
	h = bK
	x = u
	i = bJ
	y = bQ
	z = bz
	A = bA
	l = bB
	n = bC
	o = bD
	p = bE
	B = bF
	C = bG
	d = bH
	q = bI
	goto e
r:
	if 18 < uint32(l1) {
		goto az
	}
	bw = int32(1) << (uint(l1) % 32)
	if bw&327168 != 0 {
		goto aA
	}
	if bw&65792 != 0 {
		bx = 8528713
		goto aB
	}
az:
	bx = 8581403
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx
	by = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + by
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8430309, c+by)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
q:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if bv == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	cN = m.T0[bv].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, cM, Y|4, c+4352, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if cN == 0 {
		goto at
	}
	goto r
am:
	m.StepsLeft = b - 1
	aD = Fn2961(m, k, c+4348, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	if aD != 11157616 {
		goto aC
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	cJ = Fn2813(m, cI)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	if cJ == 0 {
		u = 11157616
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
h:
	bt = K - k
	goto al
g:
	bk = t + -5
	bl = t + -4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 4
	bn = bk + bm
	aB = bl + bm
	bo = *(*int32)(unsafe.Add(a, uint32(aB)))
	bp = -2139062144
	if (16843008-bo|bo)&bp == bp {
		bk = bn
		bl = aB
		goto aD
	}
	bq = bn
	aC = aB
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = bq + br
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cF != 0 {
		bq = bs
		aC = aC + br
		goto aE
	}
	K = bs
	goto h
ak:
	ab = l0 + 17
	if ab&3 == 0 {
		t = ab
		goto g
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cC == 0 {
		K = ab
		goto h
	}
	ac = l0 + 18
	if ac&3 == 0 {
		t = ac
		goto g
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cD == 0 {
		K = ac
		goto h
	}
	ad = l0 + 19
	if ad&3 == 0 {
		t = ad
		goto g
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cE == 0 {
		K = ad
		goto h
	}
	aA = l0 + 20
	if aA&3 != 0 {
		K = aA
		goto h
	}
	t = aA
	goto g
aC:
	if aD == 0 {
		goto r
	}
	u = aD
	goto q
av:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	goto m
ax:
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	goto n
ac:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cZ != 65534 {
		goto aF
	}
	aE = 64
	ae = 256
	af = 128
y:
	bS = base.B2i32(x != 11157616) | 1
	if bS != 0 {
		goto aG
	}
	aF = 73
aH:
	if l1 == 11 {
		aH = ae
		aI = aF
		aJ = af
		goto p
	}
	if bS != 0 {
		aH = ae
		aI = aF
		aJ = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto a
aF:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c0 == 65534 {
		aE = 8
		ae = 32
		af = 16
		goto y
	}
	aE = 1
	ae = 4
	af = 2
	goto y
aG:
	aF = aE
	goto aH
V:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	c5 = Fn6991(m, bU, c4, c1, c3)
	a = m.M
	b = m.StepsLeft
	bW = c5
	goto W
X:
	bX = bT
	goto Y
T:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c + 64
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = c + 176
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = c + 208
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = c + 224
	m.StepsLeft = b - 1
	dF = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = dF
	e = 4
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	d4 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*uint32)(unsafe.Add(a, uint32(c)+224)) = uint32(d4)
	d5 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*uint32)(unsafe.Add(a, uint32(c)+208)) = uint32(d5)
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = dH
	d6 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*uint32)(unsafe.Add(a, uint32(c)+176)) = uint32(d6)
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dJ
	d7 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = e
	*(*uint32)(unsafe.Add(a, uint32(c)+128)) = uint32(d7)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	d8 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*uint32)(unsafe.Add(a, uint32(c)+112)) = uint32(d8)
	d9 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*uint32)(unsafe.Add(a, uint32(c)+96)) = uint32(d9)
	ea = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(ea)
	eb = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*uint32)(unsafe.Add(a, uint32(c)+64)) = uint32(eb)
	dK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dK
	ec = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(ec)
	ag = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 52 {
		goto aJ
	}
	P = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 52 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	dL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f&3 == 0 {
		H = f
		goto i
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dM != 0 {
		goto aL
	}
	cg = f - f
aM:
	dR = *(*int32)(unsafe.Add(a, uint32(c+240+P)))
	m.StepsLeft = b - 1
	dS = Fn5234(m, dL, f, cg, dR)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	P = P + 4
	goto aK
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto a
R:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if dE&61440 == 40960 {
		goto aN
	}
	b5 = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b5
	goto a
Q:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if dD&61440 == 16384 {
		goto aP
	}
	b4 = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b4
	goto a
P:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if dC&61440 == 32768 {
		goto aR
	}
	b3 = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b3
	goto a
O:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if dB&aI != 0 {
		goto aT
	}
	b2 = 2
aU:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b2
	goto a
N:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if dA&aH != 0 {
		goto aV
	}
	b1 = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b1
	goto a
M:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz&aJ != 0 {
		goto aX
	}
	b0 = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b0
	goto a
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = c9 & 61440
	if aK != 40960 {
		goto aZ
	}
	m.StepsLeft = b - 1
	L = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+20)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 1802398060
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	goto a
K:
	d3 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(d3)
	goto a
J:
	d2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(d2)
	goto a
I:
	d1 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(d1)
	goto a
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = c8
	goto a
G:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = c7
	goto a
F:
	d0 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(d0)
	goto a
E:
	dZ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(dZ)
	goto a
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6
	goto a
aZ:
	switch int32(uint32(aK+-4096) >> 12) {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	case 3:
		goto a2
	case 5:
		goto a3
	case 7:
		goto a4
	case 11:
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8, 8561698, c)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+23)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	dx = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dx
	dy = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(G)+19)) = dy
	goto a
a5:
	m.StepsLeft = b - 1
	F = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+22)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	ds = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ds
	dt = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(F)+20)) = uint16(dt)
	goto a
a4:
	do = *(*int32)(unsafe.Add(a, _consts[83]))
	bY = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bY
	dp = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if dp&64 != 0 {
		goto a6
	}
	bZ = 262
a7:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bZ
	goto a
a3:
	m.StepsLeft = b - 1
	E = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+21)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	dm = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = dm
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint8)(unsafe.Add(a, uint32(E)+20)) = uint8(dn)
	goto a
a2:
	m.StepsLeft = b - 1
	D = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+19)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	di = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(di)
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(D)+18)) = uint8(dj)
	goto a
a1:
	m.StepsLeft = b - 1
	O = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+20)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 1918986339
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	goto a
a0:
	m.StepsLeft = b - 1
	N = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+20)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1868982630
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(N))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	goto a
a6:
	bZ = 6
	goto a7
aX:
	b0 = 3
	goto aY
aV:
	b1 = 3
	goto aW
aT:
	b2 = 3
	goto aU
aR:
	b3 = 3
	goto aS
aP:
	b4 = 3
	goto aQ
aN:
	b5 = 3
	goto aO
aJ:
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	dV = *(*int32)(unsafe.Add(a, uint32(c+240+ag)))
	m.StepsLeft = b - 1
	dW = Fn5240(m, dU, dV)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	ag = ag + 4
	goto aI
j:
	cg = Q - f
	goto aM
i:
	b7 = H + -5
	b8 = H + -4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = 4
	ca = b7 + b9
	aM = b8 + b9
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	cc = -2139062144
	if (16843008-cb|cb)&cc == cc {
		b7 = ca
		b8 = aM
		goto a8
	}
	cd = ca
	aN = aM
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 1
	cf = cd + ce
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if dQ != 0 {
		cd = cf
		aN = aN + ce
		goto a9
	}
	Q = cf
	goto j
aL:
	ah = f + 1
	if ah&3 == 0 {
		H = ah
		goto i
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dN == 0 {
		Q = ah
		goto j
	}
	ai = f + 2
	if ai&3 == 0 {
		H = ai
		goto i
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dO == 0 {
		Q = ai
		goto j
	}
	b6 = 3
	aj = f + b6
	if aj&b6 == 0 {
		H = aj
		goto i
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dP == 0 {
		Q = aj
		goto j
	}
	aL = f + 4
	if aL&3 != 0 {
		Q = aL
		goto j
	}
	H = aL
	goto i
}
func Fn2571(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cm, d, ap, a5, cn, aq, Q, co, a6, a7, cp, cq, a8, u, a9, cr int32
	var ba, ar, as, at, au, cs, o, av, bb, C, l, ct, n, cu, aw, w int32
	var x, q, v, ax, R, bc, bd, D, S, ay, be, bf, cv, bg, bh, bi int32
	var bj, az, bk, bl, bm, bn, cw, bo, aA, aB, aC, T, cx, E, r, cy int32
	var cz, cA, cB, aD, cC, cD, cE, cF, cG, cH, cI, bp, cJ, cK, cL, U int32
	var bq, cM, cN, cO, cP, cQ, cR, cS, aE, j, V, F, aF, g, s, br int32
	var aG, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, bs, bt, de, p, bu, y, df, W, k, f int32
	var e, G, bv, c, H, bw, bx, aH, aI, dg, dh, by, di, aJ, z, bz int32
	var bA, bB, bC, bD, aK, X, Y, dj, dk, bE, dl, aL, dm, dn, bF, do int32
	var Z, A, bG, dp, dq, dr, bH, bI, bJ, aa, aM, aN, I, aO, bK, B int32
	var bL, bM, ds, ab, dt, aP, bN, aQ, bO, bP, du, ac, dv, dw, bQ, dx int32
	var bR, ad, aR, aS, dy, bS, bT, ae, aT, aU, dz, bU, af, aV, aW, dA int32
	var bV, bW, ag, aX, aY, dB, bX, ah, J, aZ, dC, dD, bY, ai, K, a0 int32
	var dE, dF, bZ, aj, L, a1, dG, dH, b0, b1, b2, ak, N, a2, dI, dJ int32
	var b3, al, O, a3, dK, dL, b4, am, P, a4, dM, dN, b5, b6, b7, b8 int32
	var h, i, dO, dP, dQ, an, ao int32
	var dR, dS, b9, dT, dU, ca, dV, dW, cb, dX, dY, cc, dZ, d0, cd, d1 float64
	var d2, ce float64
	var t, cf, cg, ch, ci, cj, ck, cl int64
	cm = m.G0
	d = cm - 240
	m.G0 = d
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ap != 0 {
		goto r
	}
	a5 = 1
	m.StepsLeft = a - 1
	Fn3420(m, a5, -1)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aq = 0
	ar = a5
	as = aq
	at = aq
	au = aq
h:
	m.StepsLeft = a - 1
	Fn3421(m, ar, au, 0, as, at)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
c:
	m.G0 = d + 240
	m.StepsLeft = a
	return
s:
	if u != 0 {
		goto t
	}
	o = 0
u:
	av = *(*int32)(unsafe.Add(b, uint32(a8)))
	bb = av + 16
	C = *(*int32)(unsafe.Add(b, uint32(av)+12))
	m.StepsLeft = a - 1
	l = Fn5419(m, C, 1, 0)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5419(m, C, 4, 0)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aw = 0
	w = aw
	x = aw
	q = aw
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C) <= uint32(w) {
		goto w
	}
	v = int32(*(*int8)(unsafe.Add(b, uint32(bb+w))))
	ax = 1
	R = w + ax
	if uint32(C) <= uint32(R) {
		E = R
		r = ax
		goto e
	}
	bc = bb + R
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if bd != 42 {
		goto x
	}
	E = w + 2
	r = -1
e:
	switch v&255 + -64 {
	case 0, 24, 56:
		goto y
	case 1, 8, 26, 33, 40:
		goto z
	default:
	case 3, 5, 7, 9, 12, 14, 19, 22, 35, 36, 37, 38, 39, 41, 44, 46, 51, 54:
		goto A
	case 10, 16, 17, 49:
		goto B
	}
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = v
	m.StepsLeft = a - 1
	Fn5355(m, 8492530, d)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto c
r:
	Q = l0 + 48
	co = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if co == 6 {
		a8 = Q
		goto i
	}
	a6 = d + 236
	a7 = 1
	m.StepsLeft = a - 1
	cp = Fn3453(m, Q, a6, a7)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		a8 = a6
		goto i
	}
	ar = 9
	as = 4
	at = Q
	au = a7
	goto h
a:
	m.StepsLeft = a
	return
i:
	u = ap + -1
	a9 = 0
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if cr&8 == a9 {
		goto s
	}
	if u != 0 {
		goto C
	}
	ba = 1
D:
	ar = 11
	as = a9
	at = Q
	au = ba
	goto h
C:
	ba = ap
	goto D
t:
	o = l0 + 64
	goto u
f:
	*(*uint8)(unsafe.Add(b, uint32(l+x))) = uint8(v)
	*(*int32)(unsafe.Add(b, uint32(n+x<<2))) = an
	w = E
	x = x + 1
	q = ao
	goto v
w:
	if u <= q {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(d)+224)) = u - q
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8504507, d+224)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
E:
	aE = 0
	j = aE
	V = aE
	F = aE
	aF = n
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == V {
		goto G
	}
	g = *(*int32)(unsafe.Add(b, uint32(aF)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l+V))))
	switch s + -64 {
	case 0:
		goto H
	case 1, 3, 26, 33, 35, 56:
		goto I
	default:
		p = j
	case 5, 36, 37:
		goto J
	case 7, 38, 39:
		goto K
	case 8, 40:
		goto L
	case 9, 41:
		goto M
	case 12, 14, 22, 44:
		goto N
	case 19, 46, 51, 54:
		goto O
	case 24:
		goto P
	}
d:
	if p < F {
		goto Q
	}
	bu = p
R:
	j = p
	V = V + 1
	F = bu
	aF = aF + 4
	goto F
x:
	if 9 < uint32((bd+-48)&255) {
		E = R
		r = ax
		goto e
	}
	D = bc
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = D + 1
	ay = int32(*(*int8)(unsafe.Add(b, uint32(D))))
	be = ay & 255
	if be == 32 {
		D = S
		goto j
	}
	if 4294967290 < uint32(ay+-14) {
		D = S
		goto j
	}
	switch be + -43 {
	case 0:
		bf = 1
		goto k
	default:
	case 2:
		goto S
	}
	bg = D + 0
	bh = ay
	bi = 1
T:
	bj = bh + -48
	if 9 < uint32(bj) {
		aA = 0
		goto U
	}
	az = bg + 1
	bk = bj
	bl = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = 10
	bn = bl*bm - bk
	cw = int32(*(*int8)(unsafe.Add(b, uint32(az))))
	bo = cw + -48
	if uint32(bo) < uint32(bm) {
		az = az + 1
		bk = bo
		bl = bn
		goto V
	}
	aA = bn
U:
	if bi != 0 {
		goto W
	}
	aB = aA
X:
	aC = w
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = aC + 1
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(av+17+aC))))
	if 9 < uint32((cx+-48)&255) {
		E = T
		r = aB
		goto e
	}
	if uint32(T) < uint32(C) {
		aC = T
		goto Y
	}
	E = T
	r = aB
	goto e
k:
	cv = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	bg = S
	bh = cv
	bi = bf
	goto T
S:
	bf = 0
	goto k
W:
	aB = 0 - aA
	goto X
A:
	if r < 0 {
		goto Z
	}
	U = r
aa:
	if U^2147483647 < q {
		goto ab
	}
	bq = U + q
	if bq <= u {
		an = U
		ao = bq
		goto f
	}
ab:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = v
	m.StepsLeft = a - 1
	Fn5355(m, 8413316, d+48)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5355(m, 8525901, 0)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto c
z:
	if q < u {
		goto ac
	}
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = v
	m.StepsLeft = a - 1
	Fn5355(m, 8413644, d+32)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto c
y:
	if -1 < r {
		an = r
		ao = q
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = v
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8505775, d+16)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	an = 1
	ao = q
	goto f
ac:
	if -1 < r {
		bp = r
		goto l
	}
	aD = o + q<<4
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+8)))
	if cC == 6 {
		goto m
	}
	m.StepsLeft = a - 1
	cD = Fn5117(m, aD)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto c
l:
	an = bp
	ao = q + 1
	goto f
m:
	cH = *(*int32)(unsafe.Add(b, uint32(aD)))
	cI = *(*int32)(unsafe.Add(b, uint32(cH)+12))
	bp = cI + base.B2i32(v == 90)
	goto l
Z:
	U = u - q
	goto aa
G:
	m.StepsLeft = a - 1
	y = Fn5415(m, F&-8+24)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = F
	W = 0
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = W
	*(*int64)(unsafe.Add(b, uint32(y))) = 94489280513
	k = y + 16
	f = W
	e = W
	G = W
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == x {
		goto ae
	}
	bv = 1
	c = *(*int32)(unsafe.Add(b, uint32(n+G<<2)))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l+G))))
	switch H + -64 {
	case 0:
		goto af
	case 1, 33:
		aH = c
		goto n
	default:
		h = f
		i = e
	case 3, 35:
		goto ag
	case 5:
		goto ah
	case 7:
		goto ai
	case 8, 40:
		goto aj
	case 9, 41:
		goto ak
	case 12, 22, 44:
		goto al
	case 14:
		bV = bv
		goto o
	case 19, 51, 54:
		goto am
	case 24:
		goto an
	case 26:
		goto ao
	case 36:
		goto ap
	case 37:
		goto aq
	case 38:
		goto ar
	case 39:
		goto as
	case 46:
		bS = bv
		goto p
	case 56:
		goto at
	}
b:
	f = h
	e = i
	G = G + 1
	goto ad
H:
	p = g
	goto d
P:
	bs = j - g
	if -1 < bs {
		p = bs
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+208)) = 88
	bt = 0
	m.StepsLeft = a - 1
	Fn6840(m, bt, 2, 8472160, d+208)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	p = bt
	goto d
J:
	if g < 0 {
		goto au
	}
	if uint32(g) <= uint32(int32(uint32(j^2147483640)>>3)) {
		goto av
	}
au:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+192)) = s
	m.StepsLeft = a - 1
	Fn5355(m, 8471955, d+192)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
K:
	if g < 0 {
		goto aw
	}
	if uint32(g) <= uint32(int32(uint32(j^2147483644)>>2)) {
		goto ax
	}
aw:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+176)) = s
	m.StepsLeft = a - 1
	Fn5355(m, 8471955, d+176)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
N:
	if g < 0 {
		goto ay
	}
	if uint32(g) <= uint32(int32(uint32(j^2147483644)>>2)) {
		goto az
	}
ay:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+160)) = s
	m.StepsLeft = a - 1
	Fn5355(m, 8471955, d+160)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
M:
	if g < 0 {
		goto aA
	}
	if uint32(g) <= uint32(int32(uint32(j^2147483644)>>2)) {
		goto aB
	}
aA:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+144)) = s
	m.StepsLeft = a - 1
	Fn5355(m, 8471955, d+144)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
O:
	if g < 0 {
		goto aC
	}
	if uint32(g) <= uint32(int32(uint32(j^2147483646)>>1)) {
		goto aD
	}
aC:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+128)) = s
	m.StepsLeft = a - 1
	Fn5355(m, 8471955, d+128)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto c
I:
	if g < 0 {
		goto aE
	}
	if g <= j^2147483647 {
		goto aF
	}
aE:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = s
	m.StepsLeft = a - 1
	Fn5355(m, 8471955, d+112)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto c
L:
	br = base.I32_div_s(g, int32(2))
	aG = br + (g - br<<1)
	if aG < 0 {
		goto aG
	}
	if aG <= j^2147483647 {
		goto aH
	}
aG:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = s
	m.StepsLeft = a - 1
	Fn5355(m, 8471955, d+96)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
aH:
	p = aG + j
	goto d
aF:
	p = g + j
	goto d
aD:
	p = g<<1 + j
	goto d
aB:
	p = g<<2 + j
	goto d
az:
	p = g<<2 + j
	goto d
ax:
	p = g<<2 + j
	goto d
av:
	p = g<<3 + j
	goto d
Q:
	bu = F
	goto R
ae:
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = 0
	*(*uint8)(unsafe.Add(b, uint32(k+f))) = uint8(dQ)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = f
	goto c
af:
	if c <= f {
		goto q
	}
	b8 = c - f
	if b8 == 0 {
		goto q
	}
	base.MemoryFill(m, k+f, int32(0), b8)
q:
	h = c
	i = e
	goto b
an:
	b5 = f - c
	b6 = 0
	if b6 < b5 {
		goto aI
	}
	b7 = b6
aJ:
	h = b7
	i = e
	goto b
at:
	if c == 0 {
		goto aK
	}
	base.MemoryFill(m, k+f, int32(0), c)
aK:
	h = c + f
	i = e
	goto b
ah:
	b4 = c >> 31 & c
	am = f
	P = o + e<<4
	a4 = c - b4
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a4 != 0 {
		goto aM
	}
	h = am
	i = e + c - b4
	goto b
aq:
	b3 = c >> 31 & c
	al = f
	O = o + e<<4
	a3 = c - b3
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a3 != 0 {
		goto aO
	}
	h = al
	i = e + c - b3
	goto b
ap:
	b2 = c >> 31 & c
	ak = f
	N = o + e<<4
	a2 = c - b2
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a2 != 0 {
		goto aQ
	}
	h = ak
	i = e + c - b2
	goto b
ai:
	bZ = c >> 31 & c
	aj = f
	L = o + e<<4
	a1 = c - bZ
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a1 != 0 {
		goto aS
	}
	h = aj
	i = e + c - bZ
	goto b
as:
	bY = c >> 31 & c
	ai = f
	K = o + e<<4
	a0 = c - bY
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a0 != 0 {
		goto aU
	}
	h = ai
	i = e + c - bY
	goto b
ar:
	bX = c >> 31 & c
	ah = f
	J = o + e<<4
	aZ = c - bX
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aZ != 0 {
		goto aW
	}
	h = ah
	i = e + c - bX
	goto b
o:
	bW = c >> 31 & c
	ag = f
	aX = o + e<<4
	aY = c - bW
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY != 0 {
		goto aY
	}
	h = ag
	i = e + c - bW
	goto b
al:
	bV = 0
	goto o
ak:
	bU = c >> 31 & c
	af = f
	aV = o + e<<4
	aW = c - bU
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aW != 0 {
		goto a0
	}
	h = af
	i = e + c - bU
	goto b
p:
	bT = c >> 31 & c
	ae = f
	aT = o + e<<4
	aU = c - bT
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aU != 0 {
		goto a2
	}
	h = ae
	i = e + c - bT
	goto b
am:
	bS = 0
	goto p
ag:
	bR = c >> 31 & c
	ad = f
	aR = o + e<<4
	aS = c - bR
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aS != 0 {
		goto a4
	}
	h = ad
	i = e + c - bR
	goto b
aj:
	aL = o + e<<4
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(aL)+8)))
	if dm != 6 {
		goto a5
	}
	dn = *(*int32)(unsafe.Add(b, uint32(aL)))
	Z = dn
	A = 0
a6:
	bG = base.I32_extend8_s(H)
	dp = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	if uint32(c) <= uint32(dp) {
		bH = c
		goto a7
	}
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = bG
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8472079, d+80)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	bH = dr
a7:
	if H == 104 {
		goto a8
	}
	bI = 4
a9:
	bJ = 1
	aa = e + bJ
	aM = Z + 16
	aN = bI
	I = f + -1
	aO = bH
	bK = bJ
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aO < 1 {
		goto bb
	}
	B = int32(*(*int8)(unsafe.Add(b, uint32(aM))))
	bL = B + -48
	if uint32(bL&255) < 10 {
		ab = bL
		goto g
	}
	if 5 < uint32((B+-65)&255) {
		goto bc
	}
	ab = B + -55
g:
	if bK != 0 {
		goto bd
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(k+I))))
	aQ = I
	bO = 1
	bP = dt
be:
	du = int32(int64(bP) | int64(ab<<(uint(aN)%32)))
	*(*uint8)(unsafe.Add(b, uint32(k+aQ))) = uint8(du)
	aM = aM + 1
	aN = aN ^ 4
	I = aQ
	aO = aO + -1
	bK = bO
	goto ba
n:
	aI = o + e<<4
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(aI)+8)))
	if dg != 6 {
		goto bf
	}
	dh = *(*int32)(unsafe.Add(b, uint32(aI)))
	aJ = dh
	z = 0
bg:
	bz = k + f
	if c == 0 {
		goto bh
	}
	bA = 0
	if H == 90 {
		goto bi
	}
	bB = 32
bj:
	if H == 97 {
		goto bk
	}
	bC = bB
bl:
	base.MemoryFill(m, bz, bC, c)
bh:
	bD = *(*int32)(unsafe.Add(b, uint32(aJ)+12))
	if uint32(bD) < uint32(aH) {
		goto bm
	}
	aK = aH
bn:
	if aK == 0 {
		goto bo
	}
	base.MemoryCopy(m, bz, aJ+16, aK)
bo:
	X = e + 1
	Y = c + f
	if z == 0 {
		h = Y
		i = X
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(z)+4)))
	if dj&64 != 0 {
		h = Y
		i = X
		goto b
	}
	dk = *(*int32)(unsafe.Add(b, uint32(z)))
	bE = dk + -1
	*(*int32)(unsafe.Add(b, uint32(z))) = bE
	if bE != 0 {
		h = Y
		i = X
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, z)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	h = Y
	i = X
	goto b
ao:
	bw = 1
	if bw < c {
		goto bp
	}
	bx = bw
bq:
	aH = bx + -1
	goto n
bp:
	bx = c
	goto bq
bf:
	m.StepsLeft = a - 1
	by = Fn5123(m, aI)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aJ = by
	z = by
	goto bg
bi:
	bB = bA
	goto bj
bk:
	bC = bA
	goto bl
bm:
	aK = bD
	goto bn
a5:
	m.StepsLeft = a - 1
	bF = Fn5123(m, aL)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Z = bF
	A = bF
	goto a6
a8:
	bI = 0
	goto a9
bb:
	ac = I + 1
	if A == 0 {
		h = ac
		i = aa
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(A)+4)))
	if dv&64 != 0 {
		h = ac
		i = aa
		goto b
	}
	dw = *(*int32)(unsafe.Add(b, uint32(A)))
	bQ = dw + -1
	*(*int32)(unsafe.Add(b, uint32(A))) = bQ
	if bQ != 0 {
		h = ac
		i = aa
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, A)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	h = ac
	i = aa
	goto b
bc:
	if !(5 < uint32((B+-97)&255)) {
		ab = B + -87
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d)+68)) = B
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = bG
	bM = 0
	m.StepsLeft = a - 1
	Fn6840(m, bM, 2, 8515469, d+64)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ab = bM
	goto g
bd:
	aP = 0
	bN = I + 1
	*(*uint8)(unsafe.Add(b, uint32(k+bN))) = uint8(aP)
	aQ = bN
	bO = aP
	bP = aP
	goto be
a4:
	m.StepsLeft = a - 1
	Fn2572(m, aR, 1, 0, k+ad)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ad = ad + 1
	aR = aR + 16
	aS = aS + -1
	goto a3
a2:
	m.StepsLeft = a - 1
	Fn2572(m, aT, 2, bS, k+ae)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ae = ae + 2
	aT = aT + 16
	aU = aU + -1
	goto a1
a0:
	m.StepsLeft = a - 1
	Fn2572(m, aV, 4, 0, k+af)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	af = af + 4
	aV = aV + 16
	aW = aW + -1
	goto aZ
aY:
	m.StepsLeft = a - 1
	Fn2572(m, aX, 4, bV, k+ag)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ag = ag + 4
	aX = aX + 16
	aY = aY + -1
	goto aX
aW:
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(J+8))))
	if dC != 5 {
		goto br
	}
	dR = *(*float64)(unsafe.Add(b, uint32(J)))
	b9 = dR
bs:
	*(*float32)(unsafe.Add(b, uint32(k+ah))) = base.F32_demote_f64(b9)
	ah = ah + 4
	J = J + 16
	aZ = aZ + -1
	goto aV
br:
	m.StepsLeft = a - 1
	dS = Fn5122(m, J)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	b9 = dS
	goto bs
aU:
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(K+8))))
	if dE != 5 {
		goto bt
	}
	dT = *(*float64)(unsafe.Add(b, uint32(K)))
	ca = dT
bu:
	*(*float32)(unsafe.Add(b, uint32(k+ai))) = base.F32_demote_f64(ca)
	ai = ai + 4
	K = K + 16
	a0 = a0 + -1
	goto aT
bt:
	m.StepsLeft = a - 1
	dU = Fn5122(m, K)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ca = dU
	goto bu
aS:
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(L+8))))
	if dG != 5 {
		goto bv
	}
	dV = *(*float64)(unsafe.Add(b, uint32(L)))
	cb = dV
bw:
	b0 = base.I32_reinterpret_f32(base.F32_demote_f64(cb))
	b1 = 16711935
	*(*int32)(unsafe.Add(b, uint32(k+aj))) = base.I32_rotr(b0&b1, int32(8)) | base.I32_rotr(b0, int32(24))&b1
	aj = aj + 4
	L = L + 16
	a1 = a1 + -1
	goto aR
bv:
	m.StepsLeft = a - 1
	dW = Fn5122(m, L)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cb = dW
	goto bw
aQ:
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(N+8))))
	if dI != 5 {
		goto bx
	}
	dX = *(*float64)(unsafe.Add(b, uint32(N)))
	cc = dX
by:
	*(*float64)(unsafe.Add(b, uint32(k+ak))) = cc
	ak = ak + 8
	N = N + 16
	a2 = a2 + -1
	goto aP
bx:
	m.StepsLeft = a - 1
	dY = Fn5122(m, N)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	cc = dY
	goto by
aO:
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(O+8))))
	if dK != 5 {
		goto bz
	}
	dZ = *(*float64)(unsafe.Add(b, uint32(O)))
	cd = dZ
bA:
	*(*float64)(unsafe.Add(b, uint32(k+al))) = cd
	al = al + 8
	O = O + 16
	a3 = a3 + -1
	goto aN
bz:
	m.StepsLeft = a - 1
	d0 = Fn5122(m, O)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cd = d0
	goto bA
aM:
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(P+8))))
	if dM != 5 {
		goto bB
	}
	d1 = *(*float64)(unsafe.Add(b, uint32(P)))
	ce = d1
bC:
	t = base.I64_reinterpret_f64(ce)
	cf = 56
	cg = 65280
	ch = 40
	ci = 16711680
	cj = 24
	ck = 4278190080
	cl = 8
	*(*int64)(unsafe.Add(b, uint32(k+am))) = t<<(uint(cf)%64) | t&cg<<(uint(ch)%64) | (t&ci<<(uint(cj)%64) | t&ck<<(uint(cl)%64)) | (int64(uint64(t)>>(uint(cl)%64))&ck | int64(uint64(t)>>(uint(cj)%64))&ci | (int64(uint64(t)>>(uint(ch)%64))&cg | int64(uint64(t)>>(uint(cf)%64))))
	am = am + 8
	P = P + 16
	a4 = a4 + -1
	goto aL
bB:
	m.StepsLeft = a - 1
	d2 = Fn5122(m, P)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ce = d2
	goto bC
aI:
	b7 = b5
	goto aJ
}
func Fn3014(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, s, c, I, bG, bH, bI, J, ag, bJ, K, bK, bL, aB, bM, aC int32
	var bN, bO, ah, bP, t, bQ, aD, bR, aE, bS, bT, aF, bU, v, bV, bW int32
	var aG, bX, L, bY, bZ, aH, b0, N, b1, b2, aI, b3, w, b4, b5, aJ int32
	var b6, d, b7, b8, aK, b9, ca, cb, aL, cc, aM, O, ai, aN, aO, P int32
	var cd, ce, aP, cf, cg, Q, ch, ci, aQ, cj, ck, cl, aR, aS, R, aj int32
	var aT, aU, S, cm, cn, aV, co, cp, T, cq, cr, aW, cs, ct, cu, aX int32
	var u, ak, aY, x, cv, cw, aZ, cx, cy, cz, y, cA, cB, a0, cC, cD int32
	var cE, z, cF, cG, a1, cH, cI, cJ, cK, cL, cM, a2, al, am, an, a3 int32
	var U, cN, cO, a4, cP, cQ, cR, V, cS, cT, a5, cU, ao, ap, cV, aq int32
	var cW, W, cX, cY, a6, cZ, c0, c1, c2, a7, c3, X, ar, c4, n, c5 int32
	var a8, c6, a9, c7, ba, c8, bb, bc, c9, da, db, bd, dc, Y, as, dd int32
	var o, de, be, df, bf, dg, bg, dh, bh, bi, di, dj, dk, bj, dl, A int32
	var dm, p, dn, Z, do, dp, bk, dq, B, dr, ds, bl, dt, e, du, dv int32
	var bm, dw, dx, dy, dz, dA, aa, dB, bn, dC, dD, dE, dF, dG, dH, ab int32
	var at, dI, q, dJ, dK, dL, bo, dM, bp, dN, dO, C, dP, dQ, bq, dR int32
	var f, dS, dT, br, dU, dV, dW, dX, dY, dZ, d0, d1, g, d2, d3, bs int32
	var d4, d5, d6, D, d7, d8, bt, h, d9, ea, bu, eb, ec, ed, bv, ee int32
	var au, av, ef, eg, bw, eh, aw, ax, ei, ej, ek, el, ac, ay, em, E int32
	var en, F, bx, eo, by, ep, eq, i, er, es, bz, et, eu, ev, ew, ad int32
	var ex, ey, bA, ez, eA, ae, az, eB, G, eC, eD, eE, j, eF, eG, bB int32
	var eH, eI, eJ, eK, eL, eM, eN, af, aA, eO, r, eP, eQ, eR, eS, H int32
	var eT, eU, bC, k, eV, eW, bD, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var l, e6, e7, bE, e8, e9, fa int32
	var fb, fc int64
	bF = m.G0
	s = bF - 16
	m.G0 = s
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I&128 != 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bG == 14 {
		goto b
	}
	if I&134217728 == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+144))
	J = bI
	ag = bH * 24
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto Y
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	if bJ == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if bK != c {
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bL == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn5094(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
f:
	J = J + 24
	ag = ag + -24
	goto X
b:
	m.G0 = s + 16
	m.StepsLeft = b
	return
W:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF + -1
	if 1 < uint32(aF) {
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bU + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		goto b
	}
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ah == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = ah
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ah+bP<<4) <= uint32(t) {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t+9))))
	if bQ == 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
z:
	t = t + 16
	goto ab
a:
	m.StepsLeft = b
	return
Z:
	D = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if D == 0 {
		goto A
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if d7&64 != 0 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	bt = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, D)
		a = m.M
		b = m.StepsLeft
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if h == 0 {
		goto g
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if d9&64 != 0 {
		goto g
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = ea + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5251(m, h)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ec&128 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
g:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bv == 0 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = ee << 4
	av = bv
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn5097(m, av)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	au = au + -16
	av = av + 16
	goto ad
aa:
	if I&4194304 != 0 {
		goto h
	}
	if I&131072 != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto i
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bV&64 != 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if bY&64 != 0 {
		goto C
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	aH = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aH
	if aH != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn5416(m, L)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
C:
	N = *(*int32)(unsafe.Add(a, uint32(c)+316))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if b1&64 != 0 {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	aI = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn5416(m, N)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if w == 0 {
		goto p
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if b4&64 != 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if d == 0 {
		goto j
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b7&64 != 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5251(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ca&128 == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
j:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if aL == 0 {
		goto q
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if cc&4 != 0 {
		goto q
	}
	aM = 0
	O = aM
	ai = aM
	aN = aL
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if uint32(aN) <= uint32(ai) {
		goto ah
	}
	P = *(*int32)(unsafe.Add(a, uint32(aO+O)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if cd&64 != 0 {
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	aP = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn5416(m, P)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
E:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+284))
	Q = *(*int32)(unsafe.Add(a, uint32(cg+O+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if ch&64 != 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ
	if aQ != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
F:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+268))
	O = O + 8
	ai = ai + 1
	aN = ck
	goto ag
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a7 == 0 {
		goto G
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = a7
	ar = c3 << 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto aj
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(X+9))))
	if c4 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn5094(m, n)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
k:
	X = X + 16
	ar = ar + -16
	goto ai
af:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto j
q:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if aR == 0 {
		goto h
	}
	aS = 0
	R = aS
	aj = aS
	aT = aR
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if uint32(aT) <= uint32(aj) {
		goto am
	}
	S = *(*int32)(unsafe.Add(a, uint32(aU+R)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if cm&64 != 0 {
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	aV = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aV
	if aV != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
H:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+288))
	T = *(*int32)(unsafe.Add(a, uint32(cp+R+4)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if cq&64 != 0 {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	aW = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aW
	if aW != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
I:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+272))
	R = R + 8
	aj = aj + 1
	aT = ct
	goto al
ah:
	m.StepsLeft = b - 1
	Fn5416(m, aO)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto q
am:
	m.StepsLeft = b - 1
	Fn5416(m, aU)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if aX == 0 {
		goto J
	}
	u = 0
	ak = aX
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak+u)))
	if aY == 0 {
		goto ao
	}
	x = *(*int32)(unsafe.Add(a, uint32(aY)))
	if x == 0 {
		goto r
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cv&64 != 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = cw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
r:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+292))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+u)))
	y = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if y == 0 {
		goto s
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cA&64 != 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
s:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+292))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+u)))
	z = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if z == 0 {
		goto t
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cF&64 != 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	a1 = cG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
t:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+292))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+u)))
	m.StepsLeft = b - 1
	Fn5416(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+292))
	u = u + 4
	ak = cL
	goto an
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if a2 == 0 {
		goto h
	}
	al = a2
	am = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(al+an)))
	if a3 == 0 {
		goto aq
	}
	U = *(*int32)(unsafe.Add(a, uint32(a3)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if cN&64 != 0 {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	a4 = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a4
	if a4 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn5416(m, U)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
K:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+296))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+an)))
	V = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if cS&64 != 0 {
		goto L
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	a5 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a5
	if a5 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn5416(m, V)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
L:
	ao = 0
	ap = 12
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+296))
	aq = *(*int32)(unsafe.Add(a, uint32(cV+an)))
	cW = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(cW) <= uint32(ao) {
		goto as
	}
	W = *(*int32)(unsafe.Add(a, uint32(aq+ap)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if cX&64 != 0 {
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	a6 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a6
	if a6 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn5416(m, W)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
M:
	ao = ao + 1
	ap = ap + 4
	goto ar
ao:
	m.StepsLeft = b - 1
	Fn5416(m, ak)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto J
aq:
	m.StepsLeft = b - 1
	Fn5416(m, al)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto h
as:
	m.StepsLeft = b - 1
	Fn5416(m, aq)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	al = c1
	am = am + 1
	goto ap
G:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bd == 0 {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = bd
	as = dc << 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 0 {
		goto au
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(Y+9))))
	if dd == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	be = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5094(m, o)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
l:
	Y = Y + 16
	as = as + -16
	goto at
aj:
	da = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn5416(m, da)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto G
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a9 != 26 {
		bb = n
		bc = a9
		goto aw
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if c7&2 == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = ba
	bc = c8
aw:
	if bc&-1008 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5072(m, bb)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto k
N:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+104))
	A = bj
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == bj+dl*24 {
		goto ay
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if dm == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	dn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if dn != c {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if do&64 != 0 {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Z)))
	bk = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk
	if bk != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn5416(m, Z)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
O:
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if B == 0 {
		goto u
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dr&64 != 0 {
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(B)))
	bl = ds + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5416(m, B)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if e == 0 {
		goto n
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if du&64 != 0 {
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5251(m, e)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dx&128 == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
n:
	fb = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(s))) = fb
	m.StepsLeft = b - 1
	Fn3010(m, s, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dA == 0 {
		goto m
	}
	aa = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 8 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(dB+aa)))
	if bn == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn3008(m, bn)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
aB:
	aa = aa + 4
	goto aA
au:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5416(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto N
av:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bf != 26 {
		bh = o
		bi = bf
		goto aC
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if dg&2 == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = bg
	bi = dh
aC:
	if bi&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5072(m, bh)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto l
ay:
	m.StepsLeft = b - 1
	Fn5251(m, c+84)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5251(m, c+40)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if dF == 0 {
		goto P
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ab = dH
	at = dG * 24
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		goto P
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	if dI == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if dJ == c {
		goto aE
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if dK&8 == 0 {
		goto c
	}
aE:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if dL == 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	dM = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto Q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, dN)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
Q:
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C == 0 {
		goto v
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if dP&64 != 0 {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5416(m, C)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
v:
	f = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if f == 0 {
		goto c
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dS&64 != 0 {
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	br = dT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5251(m, f)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dV&128 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
c:
	ab = ab + 24
	at = at + -24
	goto aD
m:
	A = A + 24
	goto ax
az:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto n
P:
	m.StepsLeft = b - 1
	Fn5251(m, c+128)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if dY == 0 {
		goto R
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if dZ&4 == 0 {
		goto R
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	Fn5416(m, d0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
R:
	g = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if g == 0 {
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if d2&64 != 0 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5251(m, g)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if d5&128 == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
aF:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto c
aG:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
ac:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto g
B:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bw == 0 {
		goto S
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = eh << 4
	ax = bw
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn5097(m, ax)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	aw = aw + -16
	ax = ax + 16
	goto aH
ae:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn7239(m, eg)
	a = m.M
	b = m.StepsLeft
	goto B
S:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+104))
	el = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ac = el
	ay = ek * 24
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 0 {
		goto aK
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ac+8))))
	if em == 0 {
		goto T
	}
	E = *(*int32)(unsafe.Add(a, uint32(ac)))
	en = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if en != c {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bx&64 != 0 {
		goto w
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	by = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto w
	}
	if bx&128 == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn7239(m, F)
	a = m.M
	b = m.StepsLeft
w:
	fc = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fc
	m.StepsLeft = b - 1
	Fn3010(m, s+8, 1)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if i == 0 {
		goto o
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if er&64 != 0 {
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5251(m, i)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if eu&128 == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	Fn7239(m, E)
	a = m.M
	b = m.StepsLeft
T:
	ac = ac + 24
	ay = ay + -24
	goto aJ
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn7239(m, ej)
	a = m.M
	b = m.StepsLeft
	goto S
aK:
	m.StepsLeft = b - 1
	Fn5251(m, c+84)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ex&64 != 0 {
		goto aN
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	bA = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bA
	if bA == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, ad)
		a = m.M
		b = m.StepsLeft
	}
aN:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ae = eA
	az = ez * 24
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto aP
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ae+8))))
	if eB == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eC != c {
		goto x
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if eD&33 == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn3009(m, G)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
aQ:
	j = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if j == 0 {
		goto x
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if eF&64 != 0 {
		goto y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5251(m, j)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if eI&128 == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = 0
x:
	ae = ae + 24
	az = az + -24
	goto aO
aL:
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto w
aM:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto o
aP:
	m.StepsLeft = b - 1
	Fn5251(m, c+40)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if eL == 0 {
		goto U
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	af = eN
	aA = eM * 24
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto aT
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(af+8))))
	if eO == 0 {
		goto aU
	}
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	eP = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if eP != c {
		goto d
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if eQ != 11 {
		goto aV
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn7239(m, eR)
	a = m.M
	b = m.StepsLeft
aW:
	H = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if H == 0 {
		goto V
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if eT&64 != 0 {
		goto V
	}
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	bC = eU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, H)
		a = m.M
		b = m.StepsLeft
	}
V:
	k = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if k == 0 {
		goto d
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if eV&64 != 0 {
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = eW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5251(m, k)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if eY&128 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn7239(m, r)
	a = m.M
	b = m.StepsLeft
aU:
	af = af + 24
	aA = aA + -24
	goto aS
aR:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto y
U:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	m.StepsLeft = b - 1
	Fn7239(m, e1)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn7239(m, e2)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if e3 != 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(c)+284))
		m.StepsLeft = b - 1
		Fn7239(m, e4)
		a = m.M
		b = m.StepsLeft
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	m.StepsLeft = b - 1
	Fn7239(m, e5)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if l == 0 {
		goto e
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if e6&64 != 0 {
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5251(m, l)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if e9&128 == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
aT:
	m.StepsLeft = b - 1
	Fn5251(m, c+128)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto U
aV:
	m.StepsLeft = b - 1
	Fn5097(m, r)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto d
aY:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b8, i, c, b9, E, aC, F, ca, G, cb, aD, cc, aE, aF, aG, aH int32
	var cd, ce, cf, cg, H, I, J, aI, K, ch, L, ci, aJ, cj, aK, aL int32
	var aM, aN, ck, cl, cm, cn, aO, co, aP, aQ, d, aR, aS, cp, cq, f int32
	var cr, cs, ct, g, cu, h, cv, t, cw, u, cx, v, cy, N, j, aT int32
	var aU, aV, aW, O, aX, aY, aZ, P, a0, a1, cz, p, q, Q, a2, R int32
	var cA, S, cB, a3, cC, a4, a5, a6, cD, cE, cF, a7, cG, k, cH, cI int32
	var a8, T, cJ, U, cK, a9, cL, ba, bb, bc, bd, V, cM, W, cN, be int32
	var cO, bf, bg, bh, bi, cP, cQ, cR, cS, cT, cU, X, cV, Y, cW, Z int32
	var cX, cY, aa, bj, cZ, c0, c1, c2, e, c3, w, c4, x, c5, bk, y int32
	var c6, ab, l, bl, bm, bn, bo, ac, bp, bq, br, ad, bs, bt, c7, r int32
	var s, ae, bu, af, c8, ag, c9, bv, da, bw, bx, by, db, ah, dc, ai int32
	var dd, aj, de, df, bz, ak, dg, bA, dh, di, dj, al, bB, am, dk, an int32
	var dl, bC, dm, bD, bE, bF, bG, dn, do, dp, bH, ao, bI, z, ap, bJ int32
	var bK, dq, aq, dr, ds, A, bL, ar, bM, bN, dt, as, B, at, bO, au int32
	var du, av, dv, bP, dw, bQ, bR, bS, dx, dy, bT, C, aw, bU, ax, dz int32
	var ay, dA, bV, dB, bW, bX, bY, bZ, dC, n, dD, D, az, b0, aA, dE int32
	var aB, dF, b1, dG, b2, b3, b4, b5, dH, dI, dJ, b6, dK, o, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, b7, dU int32
	var dV, dW int64
	_, _, _ = cd, ck, dn
	b8 = m.G0
	i = b8 - 32
	m.G0 = i
	c = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch b9 + -4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 6:
		goto p
	}
	m.StepsLeft = b - 1
	n = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az == 0 {
		aB = D
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = b0 + D
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aA) < uint32(dE) {
		b2 = aA
		b3 = az
		b4 = b0
		goto r
	}
	aB = aA
q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aB)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = aB
	b3 = b1
	b4 = dG
r:
	if D == 0 {
		goto s
	}
	b5 = 16
	base.MemoryCopy(m, b3+b4+b5, n+b5, D)
s:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = b2
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dI&64 != 0 {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	b6 = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
b:
	m.G0 = i + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	o = Fn3173(m, c, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if o != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5318(m, l0, 10170688, l2, 1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto b
m:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aw == 0 {
		ay = C
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = bU + C
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ax) < uint32(dz) {
		bW = ax
		bX = aw
		bY = bU
		goto v
	}
	ay = ax
u:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = ay
	bX = bV
	bY = dB
v:
	if C == 0 {
		goto w
	}
	bZ = 16
	base.MemoryCopy(m, bX+bY+bZ, bT+bZ, C)
w:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = bW
	goto b
p:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	c = dy + 8
	goto k
l:
	bH = i + 31
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ao {
		goto x
	}
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+31)) = uint8(bI)
	z = bI - ao
	ap = i + 30
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 10
	bK = base.I32_div_u_s(z, bJ)
	dq = z - bK*bJ | 48
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(dq)
	aq = ap + -1
	if 9 < uint32(z) {
		z = bK
		ap = aq
		goto y
	}
	dr = 45
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dr)
	as = aq
z:
	B = bH - as
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at == 0 {
		av = B
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bO + B
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au) < uint32(du) {
		bQ = au
		bR = at
		bS = bO
		goto B
	}
	av = au
A:
	m.StepsLeft = b - 1
	Fn5447(m, l0, av)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = av
	bR = bP
	bS = dw
B:
	if B == 0 {
		goto C
	}
	base.MemoryCopy(m, bR+bS+16, as, B)
C:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = bQ
	goto b
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+19)))
	if cp&64 == aR {
		f = aR
		goto D
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	f = d + cq<<4 + 44
D:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+68))
	m.StepsLeft = b - 1
	g = m.T0[ct].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	h = g + 16
	if h&3 == 0 {
		j = h
		goto c
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cv != 0 {
		goto E
	}
	q = h - h
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		S = q
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = a2 + q
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(cA) {
		a4 = R
		a5 = Q
		a6 = a2
		goto H
	}
	S = R
G:
	m.StepsLeft = b - 1
	Fn5447(m, l0, S)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = S
	a5 = a3
	a6 = cC
H:
	if q == 0 {
		goto I
	}
	base.MemoryCopy(m, a5+a6+16, h, q)
I:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = a4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cE&64 != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+19)))
	if cI&16 != 0 {
		goto J
	}
	if k != 0 {
		goto K
	}
	U = 8
L:
	m.StepsLeft = b - 1
	Fn5447(m, l0, U)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = a9
	bb = U
	bc = cL
M:
	*(*int64)(unsafe.Add(a, uint32(ba+bc)+16)) = 753336324905389856
	bA = bb
N:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = bA
	if f == 0 {
		goto O
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if di&32 != 0 {
		goto i
	}
	goto g
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto P
	}
	G = 6
Q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, G)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = aD
	aF = G
	aG = cc
R:
	aH = aE + aG
	cd = 0
	ce = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
	*(*uint16)(unsafe.Add(a, uint32(aH)+20)) = uint16(ce)
	cf = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aF
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I&64 != 0 {
		aO = H
		goto j
	}
	if I&32 == 0 {
		goto S
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto T
	}
	L = 12
U:
	m.StepsLeft = b - 1
	Fn5447(m, l0, L)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = L
	aM = cj
V:
	aN = aK + aM
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = cl
	dV = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = dV
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = aL
	goto b
P:
	aC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aC + 6
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(ca) {
		aE = E
		aF = F
		aG = aC
		goto R
	}
	G = F
	goto Q
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5318(m, l0, aO, l2, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ&64 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aQ & -97
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I | 32
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = cn
	goto j
T:
	aI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aI + 12
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(ch) {
		aK = J
		aL = K
		aM = aI
		goto V
	}
	L = K
	goto U
d:
	q = p - h
	goto F
c:
	aT = j + -5
	aU = j + -4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 4
	aW = aT + aV
	O = aU + aV
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = O
		goto W
	}
	aZ = aW
	P = O
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	a1 = aZ + a0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cz != 0 {
		aZ = a1
		P = P + a0
		goto X
	}
	p = a1
	goto d
E:
	t = g + 17
	if t&3 == 0 {
		j = t
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cw == 0 {
		p = t
		goto d
	}
	u = g + 18
	if u&3 == 0 {
		j = u
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cx == 0 {
		p = u
		goto d
	}
	v = g + 19
	if v&3 == 0 {
		j = v
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cy == 0 {
		p = v
		goto d
	}
	N = g + 20
	if N&3 != 0 {
		p = N
		goto d
	}
	j = N
	goto c
J:
	if k != 0 {
		goto Y
	}
	W = 5
Z:
	m.StepsLeft = b - 1
	Fn5447(m, l0, W)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = be
	bg = W
	bh = cO
aa:
	bi = bf + bh
	cP = 0
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(bi)+20)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = bg
	cT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+304))
	if cU == cP {
		goto ab
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		goto ac
	}
	Z = 1
ad:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = Z
	bj = cY
ae:
	cZ = 58
	*(*uint8)(unsafe.Add(a, uint32(bj+aa+15))) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = aa
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+304))
	e = *(*int32)(unsafe.Add(a, uint32(c2<<2)+uint32(_consts[94])))
	if e&3 == 0 {
		l = e
		goto e
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c3 != 0 {
		goto af
	}
	s = e - e
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
		ag = s
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = bu + s
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(af) < uint32(c8) {
		bw = af
		bx = ae
		by = bu
		goto ai
	}
	ag = af
ah:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ag)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = ag
	bx = bv
	by = da
ai:
	if s == 0 {
		goto aj
	}
	base.MemoryCopy(m, bx+by+16, e, s)
aj:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = bw
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah != 0 {
		goto ak
	}
	aj = 1
al:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = df
	ak = aj
am:
	dg = 10
	*(*uint8)(unsafe.Add(a, uint32(bz+ak+15))) = uint8(dg)
	bA = ak
	goto N
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = a8 + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) < uint32(cJ) {
		ba = k
		bb = T
		bc = a8
		goto M
	}
	U = T
	goto L
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = bd + 5
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(cM) {
		bf = k
		bg = V
		bh = bd
		goto aa
	}
	W = V
	goto Z
ac:
	cV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = cV + 1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(cW) {
		aa = Y
		bj = X
		goto ae
	}
	Z = Y
	goto ad
f:
	s = r - e
	goto ag
e:
	bl = l + -5
	bm = l + -4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 4
	bo = bl + bn
	ac = bm + bn
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = -2139062144
	if (16843008-bp|bp)&bq == bq {
		bl = bo
		bm = ac
		goto an
	}
	br = bo
	ad = ac
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	bt = br + bs
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c7 != 0 {
		br = bt
		ad = ad + bs
		goto ao
	}
	r = bt
	goto f
af:
	w = e + 1
	if w&3 == 0 {
		l = w
		goto e
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if c4 == 0 {
		r = w
		goto f
	}
	x = e + 2
	if x&3 == 0 {
		l = x
		goto e
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if c5 == 0 {
		r = x
		goto f
	}
	bk = 3
	y = e + bk
	if y&bk == 0 {
		l = y
		goto e
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if c6 == 0 {
		r = y
		goto f
	}
	ab = e + 4
	if ab&3 != 0 {
		r = ab
		goto f
	}
	l = ab
	goto e
ak:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = dc + 1
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(dd) {
		bz = ah
		ak = ai
		goto am
	}
	aj = ai
	goto al
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto ap
	}
	an = 12
aq:
	m.StepsLeft = b - 1
	Fn5447(m, l0, an)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = bC
	bE = an
	bF = dm
ar:
	bG = bD + bF
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = do
	dW = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = dW
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = bE
	goto b
O:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dj&32 == 0 {
		goto g
	}
	goto i
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bB + 12
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(dk) {
		bD = al
		bE = am
		bF = bB
		goto ar
	}
	an = am
	goto aq
x:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+31)) = uint8(ds)
	A = ao
	bL = bH
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = bL + -1
	bM = 10
	bN = base.I32_div_u_s(A, bM)
	dt = A - bN*bM | 48
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(dt)
	if 9 < uint32(A) {
		A = bN
		bL = ar
		goto as
	}
	as = ar
	goto z
t:
	if f == 0 {
		goto at
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN | 32
au:
	m.StepsLeft = b - 1
	Fn5318(m, l0, o, l2, 1)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if f == 0 {
		goto av
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ & -33
aw:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dS&64 != 0 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, o)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto b
at:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dO | 32
	goto au
av:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dR & -33
	goto aw
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, b3, c, y, z, f, b4, A, b5, B, b6, b7, aC, C, b8, b9 int32
	var aD, D, ca, E, cb, aE, cc, aF, aG, aH, cd, ce, aI, aJ, aK, aL int32
	var cf, cg, aM, o, F, e, aN, G, g, ch, H, ci, I, cj, ck, J int32
	var aO, cl, cm, aP, K, cn, L, co, aQ, cp, aR, aS, aT, cq, cr, cs int32
	var ct, cu, cv, cw, aU, p, N, h, aV, aW, cx, O, i, cy, P, cz int32
	var Q, cA, cB, aX, R, cC, cD, cE, S, cF, T, cG, cH, U, aY, cI int32
	var cJ, cK, cL, cM, q, V, aZ, W, cN, X, cO, a0, cP, a1, a2, a3 int32
	var cQ, a4, j, cR, a5, Y, cS, Z, cT, a6, cU, a7, a8, a9, ba, cV int32
	var cW, bb, aa, cX, ab, cY, bc, cZ, bd, be, bf, c0, c1, d, c2, r int32
	var c3, s, c4, bg, t, c5, ac, k, bh, bi, bj, bk, ad, bl, bm, bn int32
	var ae, bo, bp, c6, l, n, af, bq, ag, c7, ah, c8, br, c9, bs, bt int32
	var bu, da, ai, bv, aj, db, ak, dc, bw, dd, bx, by, bz, bA, de, u int32
	var al, bB, am, df, an, dg, bC, dh, bD, bE, bF, bG, di, bH, v, ao int32
	var bI, bJ, dj, ap, dk, dl, w, bK, aq, bL, bM, dm, ar, x, as, bN int32
	var at, dn, au, do, bO, dp, bP, bQ, bR, dq, av, bS, aw, dr, ax, ds int32
	var bT, dt, bU, bV, bW, bX, du, dv, dw, dx, dy, ay, bY, az, dz, aA int32
	var dA, bZ, dB, b0, b1, b2, dC, dD int32
	var dE int64
	_, _ = cV, du
	aB = 0
	b3 = m.G0
	c = b3 - 48
	m.G0 = c
	if aB < l2 {
		goto f
	}
	y = aB
g:
	z = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto i
	}
	if f != 0 {
		goto j
	}
	B = 1
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, B)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = b7
	C = B
l:
	b8 = 32
	*(*uint8)(unsafe.Add(a, uint32(aC+C+15))) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = C
	z = z + -1
	goto h
f:
	y = l2
	goto g
i:
	if f != 0 {
		goto m
	}
	E = 2
n:
	m.StepsLeft = b - 1
	Fn5447(m, l0, E)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = E
	aG = aE
	aH = cc
o:
	cd = 2600
	*(*uint16)(unsafe.Add(a, uint32(aG+aH)+16)) = uint16(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aF
	aI = l2 + 4
	aJ = 0
	if aJ < aI {
		goto p
	}
	aK = aJ
q:
	aL = c + 47
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = 0
	o = aM
	F = cf
	e = cg
	aN = aM
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto s
	}
	G = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto u
	}
	if g != 0 {
		goto v
	}
	I = 1
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, I)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = I
	aO = ck
x:
	cl = 32
	*(*uint8)(unsafe.Add(a, uint32(aO+J+15))) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = J
	G = G + -1
	goto t
j:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = b4 + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(b5) {
		aC = f
		C = A
		goto l
	}
	B = A
	goto k
a:
	m.StepsLeft = b
	return
m:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = aD + 2
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(ca) {
		aF = D
		aG = f
		aH = aD
		goto o
	}
	E = D
	goto n
p:
	aK = aI
	goto q
s:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cs&4 == 0 {
		goto y
	}
	p = o
	N = e
	h = aN
	aV = o + 1
	aW = e + 16
z:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if cx == 0 {
		goto e
	}
	O = aK
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto B
	}
	if i != 0 {
		goto C
	}
	Q = 1
D:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = cB
	R = Q
E:
	cC = 32
	*(*uint8)(unsafe.Add(a, uint32(aX+R+15))) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = R
	O = O + -1
	goto A
u:
	if g != 0 {
		goto F
	}
	L = 2
G:
	m.StepsLeft = b - 1
	Fn5447(m, l0, L)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = L
	aS = aQ
	aT = cp
H:
	cq = 2601
	*(*uint16)(unsafe.Add(a, uint32(aS+aT)+16)) = uint16(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = aR
	m.G0 = c + 48
	m.StepsLeft = b
	return
v:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = ch + 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(ci) {
		J = H
		aO = g
		goto x
	}
	I = H
	goto w
F:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = aP + 2
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(cn) {
		aR = K
		aS = g
		aT = aP
		goto H
	}
	L = K
	goto G
y:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cv != 12 {
		aU = e
		goto I
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = cw
I:
	p = cu
	N = aU
	h = ct
	aV = o
	aW = e + 24
	goto z
e:
	o = aV
	F = F + -1
	e = aW
	aN = h
	goto r
B:
	if i != 0 {
		goto J
	}
	T = 1
K:
	m.StepsLeft = b - 1
	Fn5447(m, l0, T)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	aY = cH
L:
	cI = 91
	*(*uint8)(unsafe.Add(a, uint32(aY+U+15))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = U
	if h == 0 {
		goto M
	}
	if l3 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cK = Fn4906(m, h, c+12, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 0 {
		X = q
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = aZ + q
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) < uint32(cN) {
		a1 = W
		a2 = V
		a3 = aZ
		goto P
	}
	X = W
O:
	m.StepsLeft = b - 1
	Fn5447(m, l0, X)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = X
	a2 = a0
	a3 = cP
P:
	if q == 0 {
		goto Q
	}
	base.MemoryCopy(m, a2+a3+16, cM, q)
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = a1
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 == 0 {
		goto d
	}
	if cK != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cR != 42 {
		goto R
	}
	if j != 0 {
		goto S
	}
	Z = 10
T:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = Z
	a8 = a6
	a9 = cU
U:
	ba = a8 + a9
	cV = 0
	cW = int32(*(*uint16)(unsafe.Add(a, _consts[95])))
	*(*uint16)(unsafe.Add(a, uint32(ba)+24)) = uint16(cW)
	dE = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = dE
	bA = a7
V:
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = bA
d:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 0 {
		goto W
	}
	ax = 5
X:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ax)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = ax
	bV = bT
	bW = dt
Y:
	bX = bV + bW
	du = 0
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(bX)+20)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = bU
	m.StepsLeft = b - 1
	Fn5317(m, l0, N, l2+8)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay != 0 {
		goto Z
	}
	aA = 1
aa:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = aA
	b1 = bZ
	b2 = dB
ab:
	dC = 10
	*(*uint8)(unsafe.Add(a, uint32(b1+b2)+16)) = uint8(dC)
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = b0
	goto e
C:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = cy + 1
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(P) < uint32(cz) {
		aX = i
		R = P
		goto E
	}
	Q = P
	goto D
J:
	cE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = cE + 1
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(cF) {
		U = S
		aY = i
		goto L
	}
	T = S
	goto K
M:
	if -1 < p {
		goto ac
	}
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bH)
	v = bH - p
	ao = c + 46
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 10
	bJ = base.I32_div_u_s(v, bI)
	dj = v - bJ*bI | 48
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(dj)
	ap = ao + -1
	if 9 < uint32(v) {
		v = bJ
		ao = ap
		goto ad
	}
	dk = 45
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(dk)
	ar = ap
ae:
	x = aL - ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as == 0 {
		au = x
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = bN + x
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(dn) {
		bP = as
		bQ = at
		bR = bN
		goto ag
	}
	au = at
af:
	m.StepsLeft = b - 1
	Fn5447(m, l0, au)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = bO
	bQ = au
	bR = dp
ag:
	if x == 0 {
		goto ah
	}
	base.MemoryCopy(m, bP+bR+16, ar, x)
ah:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = bQ
	goto d
N:
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == 0 {
		an = u
		goto ai
	}
	bB = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bB + u
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(df) {
		bD = bB
		bE = am
		bF = al
		goto aj
	}
	an = am
ai:
	m.StepsLeft = b - 1
	Fn5447(m, l0, an)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = dh
	bE = an
	bF = bC
aj:
	if u == 0 {
		goto ak
	}
	bG = 16
	base.MemoryCopy(m, bF+bD+bG, h+bG, u)
ak:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = bE
	goto d
R:
	if j != 0 {
		goto al
	}
	ab = 1
am:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = ab
	be = bc
	bf = cZ
an:
	c0 = 58
	*(*uint8)(unsafe.Add(a, uint32(be+bf)+16)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = bd
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d&3 == 0 {
		k = d
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c2 != 0 {
		goto ao
	}
	n = d - d
ap:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		ah = n
		goto aq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = bq + n
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(c7) {
		bs = bq
		bt = ag
		bu = af
		goto ar
	}
	ah = ag
aq:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = c9
	bt = ah
	bu = br
ar:
	if n == 0 {
		goto as
	}
	base.MemoryCopy(m, bu+bs+16, d, n)
as:
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = bt
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto at
	}
	ak = 8
au:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = ak
	by = bw
	bz = dd
av:
	*(*int64)(unsafe.Add(a, uint32(by+bz)+16)) = 7310575256332300346
	bA = bx
	goto V
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = a5 + 10
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(cS) {
		a7 = Y
		a8 = j
		a9 = a5
		goto U
	}
	Z = Y
	goto T
al:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = bb + 1
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(cX) {
		bd = aa
		be = j
		bf = bb
		goto an
	}
	ab = aa
	goto am
c:
	n = l - d
	goto ap
b:
	bh = k + -5
	bi = k + -4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	ad = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = ad
		goto aw
	}
	bn = bk
	ae = ad
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c6 != 0 {
		bn = bp
		ae = ae + bo
		goto ax
	}
	l = bp
	goto c
ao:
	r = d + 1
	if r&3 == 0 {
		k = r
		goto b
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if c3 == 0 {
		l = r
		goto c
	}
	s = d + 2
	if s&3 == 0 {
		k = s
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if c4 == 0 {
		l = s
		goto c
	}
	bg = 3
	t = d + bg
	if t&bg == 0 {
		k = t
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if c5 == 0 {
		l = t
		goto c
	}
	ac = d + 4
	if ac&3 != 0 {
		l = ac
		goto c
	}
	k = ac
	goto b
at:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = bv + 8
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(db) {
		bx = aj
		by = ai
		bz = bv
		goto av
	}
	ak = aj
	goto au
ac:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(dl)
	w = p
	bK = aL
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bK + -1
	bL = 10
	bM = base.I32_div_u_s(w, bL)
	dm = w - bM*bL | 48
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dm)
	if 9 < uint32(w) {
		w = bM
		bK = aq
		goto ay
	}
	ar = aq
	goto ae
W:
	bS = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = bS + 5
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(dr) {
		bU = aw
		bV = av
		bW = bS
		goto Y
	}
	ax = aw
	goto X
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = bY + 1
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(az) < uint32(dz) {
		b0 = az
		b1 = ay
		b2 = bY
		goto ab
	}
	aA = az
	goto aa
}
func Fn5862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dY, c, B, bs, C, dZ, D, d0, bt, d1, bu, bv, bw, d2, d3, d4 int32
	var E, d5, d6, bx, F, by, v, G, bz, bA, d7, H, d8, d9, w, bB int32
	var I, bC, bD, ea, J, x, K, bE, L, eb, N, ec, bF, ed, bG, bH int32
	var bI, ee, ef, O, P, bJ, eg, bK, Q, eh, bL, R, S, ei, T, ej int32
	var U, bM, ek, el, bN, V, bO, em, en, bP, bQ, bR, h, s, e, d int32
	var bS, eo, bT, y, W, X, bU, Y, ep, Z, eq, bV, er, bW, bX, bY int32
	var es, z, aa, bZ, ab, et, ac, eu, b0, ev, b1, b2, b3, ew, ex, i int32
	var b4, j, ey, f, b5, ad, ez, ae, eA, b6, eB, b7, b8, b9, ca, eC int32
	var eD, eE, eF, cb, af, eG, ag, eH, cc, eI, cd, ce, cf, cg, eJ, eK int32
	var eL, eM, ah, ch, ai, eN, aj, eO, ci, eP, cj, ck, cl, eQ, A, ak int32
	var cm, al, eR, am, eS, cn, eT, co, cp, cq, eU, cr, cs, ct, an, cu int32
	var ao, eV, ap, eW, cv, eX, aq, cw, cx, t, eY, ar, eZ, e0, e1, e2 int32
	var k, as, cy, at, e3, au, e4, cz, e5, cA, av, cB, u, e6, aw, e7 int32
	var e8, e9, fa, cC, g, ax, l, cD, ay, fb, az, fc, cE, fd, cF, cG int32
	var cH, cI, fe, ff, fg, fh, cJ, aA, fi, aB, fj, cK, fk, cL, cM, cN int32
	var fl, fm, cO, aC, fn, aD, fo, cP, fp, cQ, cR, cS, fq, fr, n, fs int32
	var aE, ft, aF, fu, fv, cT, aG, fw, fx, cU, aH, fy, aI, fz, cV, fA int32
	var cW, cX, cY, fB, fC, aJ, cZ, aK, fD, aL, fE, c0, fF, c1, c2, c3 int32
	var fG, fH, aM, c4, aN, fI, aO, fJ, c5, fK, c6, c7, c8, fL, fM, aP int32
	var c9, aQ, fN, aR, fO, da, fP, db, dc, dd, fQ, fR, aS, de, aT, fS int32
	var aU, fT, df, fU, dg, dh, di, fV, fW, aV, dj, aW, fX, aX, fY, dk int32
	var fZ, dl, dm, dn, f0, f1, o, do, aY, f2, aZ, f3, dp, f4, dq, dr int32
	var ds, dt, f5, f6, f7, f8, f9, a0, ga, a1, gb, gc, du, a2, gd, ge int32
	var p, dv, a3, gf, a4, gg, dw, gh, dx, dy, dz, dA, gi, gj, gk, gl int32
	var gm, a5, gn, a6, gp, gq, dB, a7, gr, gs, q, dC, a8, gt, a9, gu int32
	var dD, gv, dE, dF, dG, dH, gw, gx, gy, gz, gA, ba, gB, bb, gC, gD int32
	var dI, bc, gE, gF, r, dJ, bd, gG, be, gH, dK, gI, dL, dM, dN, dO int32
	var gJ, gK, gL, gM, gN, bf, gO, bg, gP, gQ, dP, bh, gR, gS, bi, dQ int32
	var bj, gT, bk, gU, dR, gV, dS, bl, dT, bm, gW, gX, dU, bn, gY, bo int32
	var gZ, bp, g0, bq, g1, g2, br, dV, g3, g4, dW int32
	var dX float64
	_, _, _, _, _, _, _ = eC, eJ, fe, f5, gi, gw, gJ
	dY = m.G0
	c = dY - 48
	m.G0 = c
	if l2 != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto j
	}
	D = 2
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, D)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = d1
	bv = bt
	bw = D
l:
	d2 = 8738
	*(*uint16)(unsafe.Add(a, uint32(bv+bu)+16)) = uint16(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = bw
e:
	dW = 0
m:
	m.G0 = c + 48
	m.StepsLeft = b
	return dW
i:
	if l3&32 == 0 {
		goto f
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < d4 {
		goto f
	}
	E = 0
	m.StepsLeft = b - 1
	d5 = Fn5102(m, l1, l2, c+4, c+8, E, E, E)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	switch d5 + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto p
	}
	bK = l2 + 2
	Q = 0
q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bL != 0 {
		R = bL
		S = Q
		goto h
	}
	U = 1
	bM = Q
r:
	m.StepsLeft = b - 1
	Fn5447(m, l0, U)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = el
	V = U
	bO = bM
s:
	em = 34
	*(*uint8)(unsafe.Add(a, uint32(bN+V+15))) = uint8(em)
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = V
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bP
	bQ = l3 & 256
	bR = l3 & 1
	h = l1
	s = l2
	e = bP
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+d))))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bS)>>3)&28)+uint32(_consts[99])))
	if int32(uint32(eo)>>(uint(bS)%32))&1 != 0 {
		goto v
	}
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + d + bT
	y = d + bT
	if s != y {
		d = y
		goto u
	}
	W = e + y
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		Z = W
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bU + e + y
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(ep) {
		bW = X
		bX = bU
		bY = Y
		goto x
	}
	Z = Y
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	er = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = bV
	bX = er
	bY = Z
x:
	if W == 0 {
		goto y
	}
	base.MemoryCopy(m, bW+bX+16, h, W)
y:
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = bY
z:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo != 0 {
		goto A
	}
	bq = 1
B:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bq)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = bq
	dV = g2
C:
	g3 = 34
	*(*uint8)(unsafe.Add(a, uint32(dV+br+15))) = uint8(g3)
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g4)+12)) = br
	goto e
j:
	bs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bs + 2
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(dZ) {
		bu = bs
		bv = B
		bw = C
		goto l
	}
	D = C
	goto k
a:
	m.StepsLeft = b
	return 0
o:
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if 9218868437227405311 < base.I64_reinterpret_f64(dX)&9223372036854775807 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5863(m, l0, dX, l3)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto e
n:
	bx = c + 47
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 < F {
		goto D
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(by)
	v = by - F
	G = c + 46
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 10
	bA = base.I32_div_u_s(v, bz)
	d7 = v - bA*bz | 48
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d7)
	H = G + -1
	if 9 < uint32(v) {
		v = bA
		G = H
		goto E
	}
	d8 = 45
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(d8)
	J = H
F:
	x = bx - J
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		N = x
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bE + x
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(eb) {
		bG = L
		bH = bE
		bI = K
		goto H
	}
	N = L
G:
	m.StepsLeft = b - 1
	Fn5447(m, l0, N)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = N
	bH = ed
	bI = bF
H:
	if x == 0 {
		goto I
	}
	base.MemoryCopy(m, bI+bH+16, J, x)
I:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = bG
	goto e
D:
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(d9)
	w = F
	bB = bx
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = bB + -1
	bC = 10
	bD = base.I32_div_u_s(w, bC)
	ea = w - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ea)
	if 9 < uint32(w) {
		w = bD
		bB = I
		goto J
	}
	J = I
	goto F
h:
	ei = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = ei + 1
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) < uint32(ej) {
		bN = R
		V = T
		bO = S
		goto s
	}
	U = T
	bM = S
	goto r
p:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bJ = l2 + P + 2
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bJ) < uint32(eg) {
		R = O
		S = P
		goto h
	}
	bK = bJ
	Q = P
	goto q
v:
	z = e + d
	if z == 0 {
		i = h
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa == 0 {
		ac = z
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = e + bZ + d
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(et) {
		b1 = ab
		b2 = aa
		b3 = bZ
		goto M
	}
	ac = ab
L:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ac)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ev = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = ac
	b2 = b0
	b3 = ev
M:
	if z == 0 {
		goto N
	}
	base.MemoryCopy(m, b2+b3+16, h, z)
N:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = b1
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = h + ex
K:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -1 < b4 {
		goto O
	}
	m.StepsLeft = b - 1
	j = Fn730(m, 0, i, s-d, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ey == 0 {
		goto P
	}
	if l3&1048576 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2097152 == 0 {
		goto Q
	}
	if bQ == 0 {
		goto R
	}
	if f != 0 {
		goto S
	}
	ae = 3
T:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b7 = b6
	b8 = eB
	b9 = ae
U:
	ca = b7 + b8
	eC = 0
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(ca)+18)) = uint8(eD)
	eE = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(ca)+16)) = uint16(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = b9
c:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dU = i + cC
	bn = s - cC - d
V:
	if bn == 0 {
		goto z
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = dU
	s = bn
	e = gY
	goto t
O:
	g = b4 & 255
	switch g + -8 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto d
	case 4:
		goto Z
	case 5:
		goto aa
	default:
	}
	switch g + -34 {
	case 0:
		goto ab
	case 1, 2, 3:
		goto d
	case 4:
		goto ac
	case 5:
		goto ad
	default:
	}
	switch g + -60 {
	case 0:
		goto ae
	case 1:
		goto d
	case 2:
		goto af
	default:
	}
	if g == 47 {
		goto ag
	}
	if g != 92 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		goto ah
	}
	aD = 2
ai:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	fp = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = cP
	cR = fp
	cS = aD
aj:
	fq = 23644
	*(*uint16)(unsafe.Add(a, uint32(cQ+cR)+16)) = uint16(fq)
	fr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = cS
b:
	dU = i + 1
	bn = d ^ -1 + s
	goto V
P:
	if bQ == 0 {
		goto ak
	}
	if l3&2048 != 0 {
		goto al
	}
	if 4294967293 < uint32(j+-8234) {
		k = j
		goto g
	}
al:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		am = A
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = cm + A
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(eR) {
		co = ak
		cp = al
		cq = cm
		goto an
	}
	am = al
am:
	m.StepsLeft = b - 1
	Fn5447(m, l0, am)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	eT = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	co = cn
	cp = am
	cq = eT
an:
	if A == 0 {
		goto ao
	}
	base.MemoryCopy(m, co+cq+16, i, A)
ao:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = cp
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	if l3&512 == 0 {
		goto ap
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah != 0 {
		goto aq
	}
	aj = 4
ar:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	eP = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = eP
	ck = ci
	cl = aj
as:
	*(*int32)(unsafe.Add(a, uint32(ck+cj)+16)) = 1819047278
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = cl
ap:
	dW = -1
	goto m
R:
	if f != 0 {
		goto at
	}
	ag = 6
au:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ag)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	eI = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = cc
	ce = eI
	cf = ag
av:
	cg = cd + ce
	eJ = 0
	eK = int32(*(*uint16)(unsafe.Add(a, _consts[102])))
	*(*uint16)(unsafe.Add(a, uint32(cg)+20)) = uint16(eK)
	eL = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = cf
	goto c
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = b5 + 3
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(ez) {
		b7 = f
		b8 = b5
		b9 = ad
		goto U
	}
	ae = ad
	goto T
at:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = cb + 6
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(af) < uint32(eG) {
		cd = f
		ce = cb
		cf = af
		goto av
	}
	ag = af
	goto au
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ch + 4
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(eN) {
		cj = ch
		ck = ah
		cl = ai
		goto as
	}
	aj = ai
	goto ar
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != 0 {
		goto aw
	}
	au = 6
ax:
	m.StepsLeft = b - 1
	Fn5447(m, l0, au)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = au
	av = cz
	cB = e5
ay:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cA
	u = av + cB
	e6 = 30044
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(e6)
	aw = 15
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(k&aw)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12))+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(e8)
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&aw)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(e9)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>8)&aw)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+19)) = uint8(fa)
	goto c
ak:
	if uint32(j) < 65536 {
		k = j
		goto g
	}
	cr = j + 16711680
	cs = int32(uint32(cr) >> 10)
	ct = cs&10239 | 55296
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 0 {
		goto az
	}
	ap = 6
aA:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	eX = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aq = cv
	cw = ap
	cx = eX
aB:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cw
	t = aq + cx
	eY = 30044
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(eY)
	ar = 15
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cs&ar)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ct)>>12))+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cr)>>14)&ar)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(e1)
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ct)>>8)&ar)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(e2)
	k = j&1023 | 56320
	goto g
az:
	cu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = cu + 6
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ao) < uint32(eV) {
		aq = an
		cw = ao
		cx = cu
		goto aB
	}
	ap = ao
	goto aA
aw:
	cy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = cy + 6
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(e3) {
		cA = at
		av = as
		cB = cy
		goto ay
	}
	au = at
	goto ax
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi != 0 {
		goto aC
	}
	bk = 6
aD:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bk)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = bk
	bl = dR
	dT = gV
aE:
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dS
	bm = bl + dT
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 808482140
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(bm)+21)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(bm)+20)) = uint8(gX)
	goto b
ad:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&4 == 0 {
		goto aF
	}
	if r != 0 {
		goto aG
	}
	be = 6
aH:
	m.StepsLeft = b - 1
	Fn5447(m, l0, be)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	gI = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dL = dK
	dM = gI
	dN = be
aI:
	dO = dL + dM
	gJ = 0
	gK = int32(*(*uint16)(unsafe.Add(a, _consts[105])))
	*(*uint16)(unsafe.Add(a, uint32(dO)+20)) = uint16(gK)
	gL = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = dN
	goto b
ac:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2 == 0 {
		goto aJ
	}
	if q != 0 {
		goto aK
	}
	a9 = 6
aL:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	gv = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = dD
	dF = gv
	dG = a9
aM:
	dH = dE + dF
	gw = 0
	gx = int32(*(*uint16)(unsafe.Add(a, _consts[107])))
	*(*uint16)(unsafe.Add(a, uint32(dH)+20)) = uint16(gx)
	gy = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(dH)+16)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gz)+12)) = dG
	goto b
af:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bR == 0 {
		goto aN
	}
	if p != 0 {
		goto aO
	}
	a4 = 6
aP:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	gh = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dx = dw
	dy = gh
	dz = a4
aQ:
	dA = dx + dy
	gi = 0
	gj = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(dA)+20)) = uint16(gj)
	gk = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(dA)+16)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = dz
	goto b
ae:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bR == 0 {
		goto aR
	}
	if o != 0 {
		goto aS
	}
	aZ = 6
aT:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	f4 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = dp
	dr = f4
	ds = aZ
aU:
	dt = dq + dr
	f5 = 0
	f6 = int32(*(*uint16)(unsafe.Add(a, _consts[111])))
	*(*uint16)(unsafe.Add(a, uint32(dt)+20)) = uint16(f6)
	f7 = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = ds
	goto b
X:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV != 0 {
		goto aV
	}
	aX = 2
aW:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	fZ = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = fZ
	dn = aX
aX:
	f0 = 29788
	*(*uint16)(unsafe.Add(a, uint32(dl+dm)+16)) = uint16(f0)
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = dn
	goto b
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS != 0 {
		goto aY
	}
	aU = 2
aZ:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = df
	dh = fU
	di = aU
a0:
	fV = 29276
	*(*uint16)(unsafe.Add(a, uint32(dg+dh)+16)) = uint16(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = di
	goto b
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aP != 0 {
		goto a1
	}
	aR = 2
a2:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aR)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	fP = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = da
	dc = fP
	dd = aR
a3:
	fQ = 28252
	*(*uint16)(unsafe.Add(a, uint32(db+dc)+16)) = uint16(fQ)
	fR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fR)+12)) = dd
	goto b
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM != 0 {
		goto a4
	}
	aO = 2
a5:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aO)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = c5
	c7 = fK
	c8 = aO
a6:
	fL = 26204
	*(*uint16)(unsafe.Add(a, uint32(c6+c7)+16)) = uint16(fL)
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = c8
	goto b
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ != 0 {
		goto a7
	}
	aL = 2
a8:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fF = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = c0
	c2 = fF
	c3 = aL
a9:
	fG = 25180
	*(*uint16)(unsafe.Add(a, uint32(c1+c2)+16)) = uint16(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = c3
	goto b
ag:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&64 == 0 {
		goto ba
	}
	if n != 0 {
		goto bb
	}
	aF = 1
bc:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = fv
	aG = aF
bd:
	fw = 47
	*(*uint8)(unsafe.Add(a, uint32(cT+aG+15))) = uint8(fw)
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = aG
	goto b
ah:
	cO = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aC = cO + 2
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aC) < uint32(fn) {
		cQ = ax
		cR = cO
		cS = aC
		goto aj
	}
	aD = aC
	goto ai
ab:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&8 == 0 {
		goto be
	}
	if l != 0 {
		goto bf
	}
	az = 6
bg:
	m.StepsLeft = b - 1
	Fn5447(m, l0, az)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	fd = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = cE
	cG = fd
	cH = az
bh:
	cI = cF + cG
	fe = 0
	ff = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(cI)+20)) = uint16(ff)
	fg = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fh)+12)) = cH
	goto b
be:
	if l != 0 {
		goto bi
	}
	aB = 2
bj:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aB)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = cK
	cM = fk
	cN = aB
bk:
	fl = 8796
	*(*uint16)(unsafe.Add(a, uint32(cL+cM)+16)) = uint16(fl)
	fm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fm)+12)) = cN
	goto b
bf:
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = cD + 6
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) < uint32(fb) {
		cF = l
		cG = cD
		cH = ay
		goto bh
	}
	az = ay
	goto bg
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aA = cJ + 2
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aA) < uint32(fi) {
		cL = l
		cM = cJ
		cN = aA
		goto bk
	}
	aB = aA
	goto bj
ba:
	if n != 0 {
		goto bl
	}
	aI = 2
bm:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	fA = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	cW = cV
	cX = fA
	cY = aI
bn:
	fB = 12124
	*(*uint16)(unsafe.Add(a, uint32(cW+cX)+16)) = uint16(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = cY
	goto b
bb:
	fs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = fs + 1
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aE) < uint32(ft) {
		cT = n
		aG = aE
		goto bd
	}
	aF = aE
	goto bc
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = cU + 2
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(fy) {
		cW = n
		cX = cU
		cY = aH
		goto bn
	}
	aI = aH
	goto bm
a7:
	cZ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = cZ + 2
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(fD) {
		c1 = aJ
		c2 = cZ
		c3 = aK
		goto a9
	}
	aL = aK
	goto a8
a4:
	c4 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = c4 + 2
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) < uint32(fI) {
		c6 = aM
		c7 = c4
		c8 = aN
		goto a6
	}
	aO = aN
	goto a5
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = c9 + 2
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aQ) < uint32(fN) {
		db = aP
		dc = c9
		dd = aQ
		goto a3
	}
	aR = aQ
	goto a2
aY:
	de = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = de + 2
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aT) < uint32(fS) {
		dg = aS
		dh = de
		di = aT
		goto a0
	}
	aU = aT
	goto aZ
aV:
	dj = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = dj + 2
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(fX) {
		dl = aV
		dm = dj
		dn = aW
		goto aX
	}
	aX = aW
	goto aW
aR:
	if o != 0 {
		goto bo
	}
	a1 = 1
bp:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a1)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	du = gc
	a2 = a1
bq:
	gd = 60
	*(*uint8)(unsafe.Add(a, uint32(du+a2+15))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = a2
	goto b
aS:
	do = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = do + 6
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aY) < uint32(f2) {
		dq = o
		dr = do
		ds = aY
		goto aU
	}
	aZ = aY
	goto aT
bo:
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = f9 + 1
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a0) < uint32(ga) {
		du = o
		a2 = a0
		goto bq
	}
	a1 = a0
	goto bp
aN:
	if p != 0 {
		goto br
	}
	a6 = 1
bs:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a6)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = gq
	a7 = a6
bt:
	gr = 62
	*(*uint8)(unsafe.Add(a, uint32(dB+a7+15))) = uint8(gr)
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = a7
	goto b
aO:
	dv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = dv + 6
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(gf) {
		dx = p
		dy = dv
		dz = a3
		goto aQ
	}
	a4 = a3
	goto aP
br:
	gm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = gm + 1
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a5) < uint32(gn) {
		dB = p
		a7 = a5
		goto bt
	}
	a6 = a5
	goto bs
aJ:
	if q != 0 {
		goto bu
	}
	bb = 1
bv:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bb)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = gD
	bc = bb
bw:
	gE = 38
	*(*uint8)(unsafe.Add(a, uint32(dI+bc+15))) = uint8(gE)
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = bc
	goto b
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a8 = dC + 6
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < uint32(gt) {
		dE = q
		dF = dC
		dG = a8
		goto aM
	}
	a9 = a8
	goto aL
bu:
	gA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ba = gA + 1
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ba) < uint32(gB) {
		dI = q
		bc = ba
		goto bw
	}
	bb = ba
	goto bv
aF:
	if r != 0 {
		goto bx
	}
	bg = 1
by:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = gQ
	bh = bg
bz:
	gR = 39
	*(*uint8)(unsafe.Add(a, uint32(dP+bh+15))) = uint8(gR)
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = bh
	goto b
aG:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bd = dJ + 6
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bd) < uint32(gG) {
		dL = r
		dM = dJ
		dN = bd
		goto aI
	}
	be = bd
	goto aH
bx:
	gN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = gN + 1
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bf) < uint32(gO) {
		dP = r
		bh = bf
		goto bz
	}
	bg = bf
	goto by
aC:
	dQ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = dQ + 6
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bj) < uint32(gT) {
		dS = bj
		bl = bi
		dT = dQ
		goto aE
	}
	bk = bj
	goto aD
A:
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = gZ + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bp) < uint32(g0) {
		br = bp
		dV = bo
		goto C
	}
	bq = bp
	goto B
}
func Fn6565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, bd, c, be, bf, bg, bh, i, bi, bj, R, F, G, S, f, e int32
	var B, T, h, bk, bl, bm, bn, bo, bp, bq, br, j, bs, U, H, bt int32
	var V, I, bu, W, J, bv, X, K, bw, Y, L, bx, Z, aa, by, N int32
	var ab, bz, ac, ad, D, bA, O, bB, bC, ae, af, ag, bD, bE, bF, P int32
	var bG, ah, ai, bH, aj, bI, bJ, ak, bK, bL, bM, bN, C, bO, bP, bQ int32
	var bR, bS, bT, d, bU, bV, k, bW, bX, bY, al, bZ, am, b0, b1, l int32
	var b2, b3, b4, an, b5, ao, b6, b7, b8, n, b9, ca, cb, ap, cc, aq int32
	var cd, ce, o, cf, cg, ch, ar, ci, as, cj, ck, p, cl, cm, cn, at int32
	var co, au, cp, cq, cr, q, cs, ct, cu, av, cv, aw, cw, cx, r, cy int32
	var cz, cA, ax, cB, ay, cC, cD, s, cE, cF, cG, az, cH, aA, cI, cJ int32
	var t, cK, cL, cM, aB, cN, aC, cO, cP, u, cQ, cR, cS, aD, cT, aE int32
	var cU, cV, v, cW, cX, cY, aF, cZ, aG, c0, c1, w, c2, c3, c4, aH int32
	var c5, aI, c6, c7, c8, c9, da, db, Q, dc, dd, aJ, de, df, dg, dh int32
	var di, E, dj, dk, dl, dm, dn, do, dp, dq, dr, g, ds, dt, aK, du int32
	var x, dv, dw, dx, aL, dy, aM, dz, dA, y, dB, dC, dD, aN, dE, aO int32
	var dF, aP, dG, z, dH, dI, dJ, aQ, dK, aR, dL, aS, dM, A, dN, dO int32
	var dP, aT, dQ, aU, dR, dS, dT, dU, dV, dW, aV, dX int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bX, b3, ca, cg, cm, ct, cz, cF, cL, cR, cX, c3, dw, dC, dI, dO
	bc = 0
	bd = m.G0
	c = bd - 816
	m.G0 = c
	be = *(*int32)(unsafe.Add(a, _consts[115]))
	base.MemoryFill(m, c+488, bc, int32(328))
	bf = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, 8449325, 11, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10396896
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bg
	m.StepsLeft = b - 1
	i = Fn3526(m, c+488, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = be
	m.StepsLeft = b - 1
	Fn3528(m, i, 1, c+192)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = i + 40
	F = 8394905
	G = 13
	S = 0
	f = 5381
	e = S
	B = S
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = G + B
	if uint32(T) < 8 {
		goto z
	}
	h = 33
	bk = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))))
	f = (((((((f*h+bk)*h+bl)*h+bm)*h+bn)*h+bo)*h+bp)*h+bq)*h + br
	e = e + 8
	B = B + -8
	goto y
a:
	m.StepsLeft = b
	return 0
A:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = 0
	bD = *(*int32)(unsafe.Add(a, _consts[83]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+312))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	m.StepsLeft = b - 1
	P = Fn222(m, af+32, bE, 1, base.B2i32(bF != 2), ag, ag)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+336))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = ai
	bH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bH&64 != 0 {
		goto B
	}
	aj = 262
C:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = aj
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+316))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = bI
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = 3439
	ak = 11256116
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = ak
	base.MemoryCopy(m, ak, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[126])) = 3440
	*(*int32)(unsafe.Add(a, _consts[127])) = 4168
	*(*int32)(unsafe.Add(a, _consts[128])) = 3441
	*(*int32)(unsafe.Add(a, _consts[129])) = 3442
	bK = *(*int32)(unsafe.Add(a, _consts[130]))
	base.MemoryFill(m, c+488, bJ, int32(328))
	bL = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, 8437633, 17, 1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10398160
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bM
	m.StepsLeft = b - 1
	C = Fn3526(m, c+488, i, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bK
	m.StepsLeft = b - 1
	Fn3528(m, C, 1, c+176)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = C
	*(*int32)(unsafe.Add(a, uint32(C)+252)) = 3443
	*(*int32)(unsafe.Add(a, uint32(C)+248)) = 3439
	base.MemoryFill(m, c+488, bQ, int32(328))
	bR = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, 8437897, 18, 1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10398656
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bS
	m.StepsLeft = b - 1
	d = Fn3526(m, c+488, C, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 240
	bV = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	k = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, 8528729, 17, 1)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = aW
	m.StepsLeft = b - 1
	bX = Fn3553(m, d, k, c+472, 1, 0, c+168)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if al&64 != 0 {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	am = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto c
	}
	if al&128 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 32
	b1 = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	l = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, 8531871, 19, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = aX
	m.StepsLeft = b - 1
	b3 = Fn3553(m, d, l, c+456, 1, 0, c+160)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if an&64 != 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto d
	}
	if an&128 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 4
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = b7
	b8 = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	n = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, 8526555, 19, 1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = aY
	m.StepsLeft = b - 1
	ca = Fn3553(m, d, n, c+440, 1, 0, c+152)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ap&64 != 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto e
	}
	if ap&128 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn7239(m, n)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = 16
	ce = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	o = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, 8530357, 15, 1)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = aZ
	m.StepsLeft = b - 1
	cg = Fn3553(m, d, o, c+424, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ar&64 != 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	as = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto f
	}
	if ar&128 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 3840
	ck = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	p = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, 8528715, 13, 1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = a0
	m.StepsLeft = b - 1
	cm = Fn3553(m, d, p, c+376, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if at&64 != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	au = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto g
	}
	if at&128 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, p)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 4
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = cq
	cr = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	q = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, 8531855, 15, 1)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = a1
	m.StepsLeft = b - 1
	ct = Fn3553(m, d, q, c+352, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if av&64 != 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	if av&128 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn7239(m, q)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 16384
	cx = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	r = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, 8522619, 15, 1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = a2
	m.StepsLeft = b - 1
	cz = Fn3553(m, d, r, c+328, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ax&64 != 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto i
	}
	if ax&128 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7239(m, r)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 256
	cD = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	s = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, 8531909, 15, 1)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = a3
	m.StepsLeft = b - 1
	cF = Fn3553(m, d, s, c+304, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if az&64 != 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto j
	}
	if az&128 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn7239(m, s)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 256
	cJ = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	t = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, 8519723, 19, 1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = a4
	m.StepsLeft = b - 1
	cL = Fn3553(m, d, t, c+280, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aB&64 != 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto k
	}
	if aB&128 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn7239(m, t)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 28672
	cP = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	u = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, 8528747, 15, 1)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = a5
	m.StepsLeft = b - 1
	cR = Fn3553(m, d, u, c+256, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aD&64 != 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = cT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto l
	}
	if aD&128 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn7239(m, u)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4096
	cV = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	v = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, 8522269, 9, 1)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a6
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = a6
	m.StepsLeft = b - 1
	cX = Fn3553(m, d, v, c+232, 1, 0, c+88)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aF&64 != 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto m
	}
	if aF&128 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8192
	c1 = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	w = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, 8522715, 10, 1)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a7
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = a7
	m.StepsLeft = b - 1
	c3 = Fn3553(m, d, w, c+208, 1, 0, c+80)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aH&64 != 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto n
	}
	if aH&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7239(m, w)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 3444
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 3439
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = d
	c8 = *(*int32)(unsafe.Add(a, _consts[133]))
	base.MemoryFill(m, c+488, c7, int32(328))
	c9 = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, 8437624, 26, 1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10399008
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = da
	m.StepsLeft = b - 1
	Q = Fn3526(m, c+488, d, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c8
	m.StepsLeft = b - 1
	Fn3528(m, Q, 1, c+64)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+248)) = 3439
	base.MemoryCopy(m, int32(11256232), int32(11256116), int32(104))
	*(*int32)(unsafe.Add(a, _consts[135])) = 3445
	*(*int32)(unsafe.Add(a, _consts[136])) = aJ
	de = *(*int32)(unsafe.Add(a, _consts[137]))
	df = *(*int32)(unsafe.Add(a, _consts[132]))
	base.MemoryFill(m, c+488, aJ, int32(328))
	dg = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, 8438220, 12, 1)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10399280
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = dh
	m.StepsLeft = b - 1
	E = Fn3526(m, c+488, df, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = de
	m.StepsLeft = b - 1
	Fn3528(m, E, 1, c+48)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = E
	*(*int32)(unsafe.Add(a, uint32(E)+248)) = 3439
	*(*int32)(unsafe.Add(a, uint32(E)+236)) = 11256232
	dm = *(*int32)(unsafe.Add(a, _consts[133]))
	dn = *(*int32)(unsafe.Add(a, _consts[130]))
	do = *(*int32)(unsafe.Add(a, _consts[125]))
	base.MemoryFill(m, c+488, dl, int32(328))
	dp = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	dq = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, 8409834, 13, 1)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10399424
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = dq
	m.StepsLeft = b - 1
	g = Fn3526(m, c+488, do, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dm
	m.StepsLeft = b - 1
	Fn3528(m, g, 2, c+32)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 4
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = aK
	du = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	x = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, 8531601, 13, aK)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = a8
	m.StepsLeft = b - 1
	dw = Fn3553(m, g, x, c+472, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aL&64 != 0 {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto o
	}
	if aL&128 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn7239(m, x)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 2
	dA = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	y = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, 8533457, 10, 1)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = a9
	m.StepsLeft = b - 1
	dC = Fn3553(m, g, y, c+456, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aN&64 != 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto p
	}
	if aN&128 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn7239(m, y)
	a = m.M
	b = m.StepsLeft
p:
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = aP
	dG = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	z = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, 8519287, 10, 1)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ba = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = ba
	m.StepsLeft = b - 1
	dI = Fn3553(m, g, z, c+440, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aQ&64 != 0 {
		goto q
	}
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto q
	}
	if aQ&128 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn7239(m, z)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 4
	aS = 8
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = aS
	dM = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	A = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, 8520072, aS, 1)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = bb
	m.StepsLeft = b - 1
	dO = Fn3553(m, g, A, c+424, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aT&64 != 0 {
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	aU = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto b
	}
	if aT&128 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7239(m, A)
	a = m.M
	b = m.StepsLeft
b:
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[139])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 3439
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = 11256232
	base.MemoryFill(m, c+488, dS, int32(328))
	dT = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, 8409816, 17, 1)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10401024
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = dU
	dW = 0
	m.StepsLeft = b - 1
	aV = Fn3526(m, c+488, g, dW)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+248)) = 3439
	m.G0 = c + 816
	m.StepsLeft = b
	return 0
z:
	j = F - B
	switch T {
	default:
		N = f
	case 1:
		goto T
	case 2:
		Y = f
		L = j
		goto s
	case 3:
		goto U
	case 4:
		W = f
		J = j
		goto t
	case 5:
		goto V
	case 6:
		U = f
		H = j
		goto u
	case 7:
		goto W
	}
X:
	ab = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ac = ab + (bz|N)<<2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		goto Z
	}
	ae = 0
aa:
	goto A
v:
	by = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	N = Z*33 + by
	goto X
s:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	Z = Y*33 + bx
	aa = L + 1
	goto v
w:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	Y = X*33 + bw
	L = K + 1
	goto s
t:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	X = W*33 + bv
	K = J + 1
	goto w
x:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	W = V*33 + bu
	J = I + 1
	goto t
u:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	V = U*33 + bt
	I = H + 1
	goto x
W:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))))
	U = f*33 + bs
	H = F - B + 1
	goto u
T:
	Z = f
	aa = j
	goto v
U:
	X = f
	K = j
	goto w
V:
	V = f
	I = j
	goto x
Z:
	D = ab + ad
	bA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bA != N|-2147483648 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if O == 0 {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bB != G {
		goto r
	}
	m.StepsLeft = b - 1
	bC = Fn7207(m, O+16, F, G)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		ae = D
		goto aa
	}
r:
	ac = D + 12
	goto Y
B:
	aj = 6
	goto C
D:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto c
E:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto d
F:
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
G:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
H:
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto g
I:
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto h
J:
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto i
K:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto j
L:
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto k
M:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto l
N:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto m
O:
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto n
P:
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto o
Q:
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto p
R:
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto q
S:
	m.StepsLeft = b - 1
	Fn5416(m, A)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, h, eG, eH, eI, eJ, eK, eL, eM, i, g, eN, eO int32
	var e, eP, j, eQ, eR, eS, k, eT, l, eU, f, eV, n, eW, eX, o int32
	var eY, p, eZ, q, e0, e1, e2, e3, d, e4, r, e5, e6, e7, e8, s int32
	var e9, t, fa, fb int32
	var u, v, w, x int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = z, B, D, F, H, J, L, O, Q, S, U, W, Y, aa, ac, ae
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, ak, am, ao, aq, as, au, aw, ay, aA, aC, aE, aG, aI, aK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aO, aQ, aS, aU, aW, aY, a0, a2, a4, a6, a8, ba, bc, be, bg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bi, bk, bm, bo, bq, bs, bu, bw, by, bA, bC, bE, bG, bI, bK, bM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bO, bQ, bS, bU, bW, bY, b0, b2, b4, b6, b8, ca, cc, ce, cg, ci
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ck, cm, co, cq, cs, cu, cw, cy, cA, cC, cE, cG, cI, cK, cM, cO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cQ, cS, cU, cW, cY, c0, c2, c4, c6, c8, da, dc, de, dg, di, dk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dm, do, dq, ds, du, dw, dy, dA, dC, dE, dG, dI, dK, dM, dO, dQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dS, dU, dW, dY, d0, d2, d4, d6, d8, ea, ec, ee, eg, ei, ek, em
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = eo, eq, es, eu, ew, ey, eA, eC, eE, eG, eR, eW, e2, e7
	y = m.G0
	c = y - 464
	m.G0 = c
	m.StepsLeft = a - 1
	z = Fn238(m, 8525446, 9, 260, 1, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn238(m, 8525456, 9, 261, 1, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn238(m, 8529871, 8, 262, 1, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn238(m, 8533321, 22, 263, 1, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn238(m, 8530841, 15, 264, 1, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn238(m, 8533344, 16, 265, 1, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn238(m, 8532154, 10, 266, 1, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn238(m, 8527890, 13, 267, 1, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn238(m, 8532410, 25, 268, 1, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn238(m, 8529951, 26, 269, 1, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn238(m, 8531827, 16, 270, 1, l1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn238(m, 8529902, 12, 271, 1, l1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn238(m, 8532272, 9, 272, 1, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aa = Fn238(m, 8532337, 14, 273, 1, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn238(m, 8528235, 6, 274, 1, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ae = Fn238(m, 8531423, 9, 275, 1, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn238(m, 8532322, 14, 276, 1, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn238(m, 8523953, 12, 277, 1, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn238(m, 8523966, 13, 278, 1, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn238(m, 8532841, 13, 279, 1, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn238(m, 8520761, 7, 280, 1, l1)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn238(m, 8532905, 7, 281, 1, l1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn238(m, 8527497, 12, 282, 1, l1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	au = Fn238(m, 8530265, 12, 283, 1, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn238(m, 8520019, 5, 284, 1, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ay = Fn238(m, 8531593, 7, 285, 1, l1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aA = Fn238(m, 8521487, 6, 286, 1, l1)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aC = Fn238(m, 8530382, 4, 287, 1, l1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aE = Fn238(m, 8530421, 8, 288, 1, l1)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aG = Fn238(m, 8531245, 6, 289, 1, l1)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aI = Fn238(m, 8530445, 7, 290, 1, l1)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aK = Fn238(m, 8526432, 6, 291, 1, l1)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn238(m, 8526601, 4, 292, 1, l1)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aO = Fn238(m, 8531943, 7, 293, 1, l1)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aQ = Fn238(m, 8531951, 10, 294, 1, l1)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aS = Fn238(m, 8524450, 5, 295, 1, l1)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aU = Fn238(m, 8524456, 8, 296, 1, l1)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aW = Fn238(m, 8529619, 9, 297, 1, l1)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aY = Fn238(m, 8529629, 12, 298, 1, l1)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a0 = Fn238(m, 8531433, 9, 299, 1, l1)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a2 = Fn238(m, 8531443, 12, 300, 1, l1)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a4 = Fn238(m, 8523114, 4, 301, 1, l1)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a6 = Fn238(m, 8529511, 8, 302, 1, l1)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a8 = Fn238(m, 8529520, 11, 303, 1, l1)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ba = Fn238(m, 8531272, 6, 304, 1, l1)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bc = Fn238(m, 8521460, 9, 305, 1, l1)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	be = Fn238(m, 8529547, 7, 306, 1, l1)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bg = Fn238(m, 8528905, 7, 307, 1, l1)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bi = Fn238(m, 8530937, 10, 308, 1, l1)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bk = Fn238(m, 8526416, 6, 309, 1, l1)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bm = Fn238(m, 8527022, 10, 310, 1, l1)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bo = Fn238(m, 8527293, 4, 311, 1, l1)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bq = Fn238(m, 8520376, 7, 312, 1, l1)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bs = Fn238(m, 8526857, 8, 313, 1, l1)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bu = Fn238(m, 8519332, 5, 314, 1, l1)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bw = Fn238(m, 8529611, 7, 315, 1, l1)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	by = Fn238(m, 8519627, 9, 316, 1, l1)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn238(m, 8520005, 7, 317, 1, l1)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bC = Fn238(m, 8531184, 5, 318, 1, l1)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bE = Fn238(m, 8530340, 11, 319, 1, l1)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bG = Fn238(m, 8528706, 8, 320, 1, l1)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bI = Fn238(m, 8533770, 8, 321, 1, l1)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bK = Fn238(m, 8521983, 10, 322, 1, l1)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bM = Fn238(m, 8528544, 7, 323, 1, l1)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bO = Fn238(m, 8531101, 9, 324, 1, l1)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bQ = Fn238(m, 8533050, 11, 325, 1, l1)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bS = Fn238(m, 8533881, 8, 326, 1, l1)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bU = Fn238(m, 8521596, 13, 327, 1, l1)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bW = Fn238(m, 8521625, 15, 328, 1, l1)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bY = Fn238(m, 8521658, 12, 329, 1, l1)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b0 = Fn238(m, 8519604, 10, 330, 1, l1)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b2 = Fn238(m, 8525472, 5, 331, 1, l1)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b4 = Fn238(m, 8521679, 7, 332, 1, l1)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b6 = Fn238(m, 8521671, 7, 333, 1, l1)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b8 = Fn238(m, 8519279, 7, 334, 1, l1)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ca = Fn238(m, 8525333, 15, 335, 1, l1)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cc = Fn238(m, 8522432, 7, 336, 1, l1)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ce = Fn238(m, 8521520, 7, 337, 1, l1)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cg = Fn238(m, 8532594, 11, 338, 1, l1)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ci = Fn238(m, 8527442, 6, 339, 1, l1)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ck = Fn238(m, 8523074, 9, 340, 1, l1)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cm = Fn238(m, 8522279, 12, 341, 1, l1)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	co = Fn238(m, 8532450, 11, 342, 1, l1)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cq = Fn238(m, 8520388, 6, 343, 1, l1)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cs = Fn238(m, 8519743, 7, 344, 1, l1)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cu = Fn238(m, 8532143, 10, 345, 1, l1)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cw = Fn238(m, 8531615, 6, 346, 1, l1)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cy = Fn238(m, 8531962, 6, 347, 1, l1)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cA = Fn238(m, 8524472, 5, 348, 1, l1)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cC = Fn238(m, 8533535, 9, 349, 1, l1)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cE = Fn238(m, 8533525, 9, 350, 1, l1)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cG = Fn238(m, 8533552, 10, 351, 1, l1)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cI = Fn238(m, 8533563, 8, 352, 1, l1)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cK = Fn238(m, 8533512, 12, 353, 1, l1)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cM = Fn238(m, 8533545, 6, 354, 1, l1)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cO = Fn238(m, 8530992, 11, 355, 1, l1)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cQ = Fn238(m, 8528321, 12, 356, 1, l1)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cS = Fn238(m, 8528307, 13, 357, 1, l1)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cU = Fn238(m, 8528423, 11, 358, 1, l1)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cW = Fn238(m, 8528265, 11, 359, 1, l1)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cY = Fn238(m, 8528292, 14, 360, 1, l1)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c0 = Fn238(m, 8528463, 11, 361, 1, l1)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c2 = Fn238(m, 8528475, 11, 362, 1, l1)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c4 = Fn238(m, 8528356, 10, 363, 1, l1)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c6 = Fn238(m, 8528411, 11, 364, 1, l1)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c8 = Fn238(m, 8528435, 10, 365, 1, l1)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	da = Fn238(m, 8528345, 10, 366, 1, l1)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dc = Fn238(m, 8528446, 16, 367, 1, l1)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	de = Fn238(m, 8523940, 12, 368, 1, l1)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dg = Fn238(m, 8532827, 13, 369, 1, l1)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	di = Fn238(m, 8528334, 10, 370, 1, l1)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dk = Fn238(m, 8528277, 14, 371, 1, l1)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dm = Fn238(m, 8528691, 14, 372, 1, l1)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	do = Fn238(m, 8528672, 18, 373, 1, l1)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dq = Fn238(m, 8528389, 21, 374, 1, l1)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ds = Fn238(m, 8528367, 21, 375, 1, l1)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	du = Fn238(m, 8525798, 11, 376, 1, l1)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dw = Fn238(m, 8527692, 4, 377, 1, l1)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dy = Fn238(m, 8523861, 4, 378, 1, l1)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dA = Fn238(m, 8533728, 5, 379, 1, l1)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dC = Fn238(m, 8533911, 5, 380, 1, l1)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dE = Fn238(m, 8520489, 10, 381, 1, l1)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dG = Fn238(m, 8520553, 13, 382, 1, l1)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dI = Fn238(m, 8520539, 13, 383, 1, l1)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dK = Fn238(m, 8520476, 12, 384, 1, l1)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dM = Fn238(m, 8520513, 13, 385, 1, l1)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dO = Fn238(m, 8520527, 11, 386, 1, l1)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dQ = Fn238(m, 8520500, 12, 387, 1, l1)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dS = Fn238(m, 8520567, 11, 388, 1, l1)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dU = Fn238(m, 8524034, 17, 389, 1, l1)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dW = Fn238(m, 8524052, 26, 390, 1, l1)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dY = Fn238(m, 8519990, 14, 391, 1, l1)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d0 = Fn238(m, 8520847, 9, 392, 1, l1)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d2 = Fn238(m, 8520857, 13, 393, 1, l1)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d4 = Fn238(m, 8530228, 10, 394, 1, l1)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d6 = Fn238(m, 8526439, 20, 395, 1, l1)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d8 = Fn238(m, 8530239, 11, 396, 1, l1)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ea = Fn238(m, 8532397, 12, 397, 1, l1)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ec = Fn238(m, 8533698, 15, 398, 1, l1)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ee = Fn238(m, 8533714, 13, 399, 1, l1)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eg = Fn238(m, 8523047, 26, 400, 1, l1)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ei = Fn238(m, 8527360, 12, 401, 1, l1)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ek = Fn238(m, 8527532, 22, 402, 1, l1)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	em = Fn238(m, 8524099, 14, 403, 1, l1)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eo = Fn238(m, 8522689, 10, 404, 1, l1)
	b = m.M
	a = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eq = Fn238(m, 8532311, 10, 405, 1, l1)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	es = Fn238(m, 8520013, 5, 406, 1, l1)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eu = Fn238(m, 8528253, 11, 407, 1, l1)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ew = Fn238(m, 8531519, 6, 408, 1, l1)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ey = Fn238(m, 8529785, 37, 409, 1, l1)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eA = Fn238(m, 8529743, 41, 410, 1, l1)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eC = Fn238(m, 8525065, 15, 411, 1, l1)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eE = Fn238(m, 8526947, 14, 402, 1, l1)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	eG = Fn238(m, 8531190, 11, h, h, l1)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(b, _consts[115]))
	base.MemoryFill(m, c+136, eI, int32(328))
	eK = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	eL = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, 8460420, 8, 1)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+452)) = 10408720
	*(*int32)(unsafe.Add(b, uint32(c)+372)) = 10147600
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = eL
	i = 0
	m.StepsLeft = a - 1
	g = Fn3526(m, c+136, i, i)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = eJ
	m.StepsLeft = a - 1
	Fn3528(m, g, 1, c+32)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 0
	m.StepsLeft = a - 1
	e = Fn5420(m, 24)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(e)+18)) = uint8(j)
	eQ = 25705
	*(*uint16)(unsafe.Add(b, uint32(e)+16)) = uint16(eQ)
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 8589934592
	*(*int64)(unsafe.Add(b, uint32(e))) = 644245094401
	u = 68719476736
	*(*int64)(unsafe.Add(b, uint32(c)+112)) = u
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = u
	m.StepsLeft = a - 1
	eR = Fn3541(m, g, e, c+120, 1, j, c+24)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if k&64 != 0 {
		goto c
	}
	eT = *(*int32)(unsafe.Add(b, uint32(e)))
	l = eT + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = l
	if l != 0 {
		goto c
	}
	if k&128 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
c:
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = 0
	m.StepsLeft = a - 1
	f = Fn5420(m, 24)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+20)) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 1954047348
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 17179869184
	*(*int64)(unsafe.Add(b, uint32(f))) = 644245094401
	v = 274877906944
	*(*int64)(unsafe.Add(b, uint32(c)+88)) = v
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = v
	m.StepsLeft = a - 1
	eW = Fn3541(m, g, f, c+96, 1, n, c+16)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if o&64 != 0 {
		goto d
	}
	eY = *(*int32)(unsafe.Add(b, uint32(f)))
	p = eY + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = p
	if p != 0 {
		goto d
	}
	if o&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
d:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = q
	w = 68719476736
	*(*int64)(unsafe.Add(b, uint32(c)+64)) = w
	e0 = *(*int32)(unsafe.Add(b, _consts[83]))
	e1 = *(*int32)(unsafe.Add(b, uint32(e0)+4))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = w
	m.StepsLeft = a - 1
	e2 = Fn3541(m, g, e1, c+72, 1, q, c+8)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 0
	m.StepsLeft = a - 1
	d = Fn5420(m, 24)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 12884901888
	*(*int64)(unsafe.Add(b, uint32(d))) = 644245094401
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(r)
	e5 = int32(*(*uint8)(unsafe.Add(b, _consts[141])))
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(e5)
	e6 = int32(*(*uint16)(unsafe.Add(b, _consts[142])))
	*(*uint16)(unsafe.Add(b, uint32(d)+16)) = uint16(e6)
	x = 68719476736
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(b, uint32(c))) = x
	m.StepsLeft = a - 1
	e7 = Fn3541(m, g, d, c+48, 1, r, c)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if s&64 != 0 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(d)))
	t = e9 + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = t
	if t != 0 {
		goto b
	}
	if s&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
b:
	fb = 0
	*(*int32)(unsafe.Add(b, _consts[143])) = g
	m.G0 = c + 464
	m.StepsLeft = a
	return fb
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto d
g:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, bc, c, h, bd, be, bf, af, bg, ag, bh, bi, ah, f, bj, bk int32
	var bl, bm, B, ai, bn, C, bo, aj, ak, al, bp, am, D, E, an, bq int32
	var F, br, ao, ap, aq, bs, G, s, bt, k, H, ar, bu, as, bv, at int32
	var I, au, bw, av, J, bx, K, aw, L, by, bz, bA, ax, d, bB, t int32
	var bC, u, bD, ay, v, bE, N, i, az, aA, aB, aC, O, aD, aE, aF int32
	var P, aG, aH, bF, l, Q, bG, bH, aI, R, aJ, aK, bI, bJ, aL, bK int32
	var bL, bM, n, bN, aM, aN, bO, aO, S, aP, w, bP, bQ, bR, bS, bT int32
	var bU, bV, aQ, T, aR, aS, bW, U, bX, o, bY, bZ, b0, g, p, b1 int32
	var V, b2, aT, aU, W, j, X, q, aV, aW, aX, aY, x, y, aZ, a0 int32
	var b3, r, b4, a1, b5, a2, b6, Y, Z, b7, b8, z, A, aa, b9, ca int32
	var cb, cc, a3, cd, ab, a4, a5, a6, ce, cf, cg, ch, ci, cj, ac, ad int32
	var ck, cl, cm, cn, e, a7, co, cp, cq, a8, cr, a9, cs, ct, ba, cu int32
	var bb, cv int32
	_ = ca
	ae = 0
	bc = m.G0
	c = bc - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8581403
	m.StepsLeft = b - 1
	h = Fn5313(m, ae, l3, l4)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if be != 1 {
		f = h
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	af = Fn6839(m, h+16, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ag&64 != 0 {
		goto j
	}
	if ag&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
j:
	bi = *(*int32)(unsafe.Add(a, _consts[16]))
	if af != 0 {
		goto y
	}
	ah = bi
z:
	f = ah
w:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if bj != 0 {
		goto A
	}
	d = 8446717
b:
	if d&3 == 0 {
		i = d
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB != 0 {
		goto B
	}
	Q = d - d
C:
	m.StepsLeft = b - 1
	bG = Fn5426(m, d, Q)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bG
	aI = d
	R = 0
	aJ = 8581403
	aK = Q
D:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if bI != 1 {
		n = 0
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	aL = Fn6839(m, bJ, aK)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn5416(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aL + 16
	n = aL
E:
	if l0 != 0 {
		goto F
	}
	S = 8581403
G:
	if R != 0 {
		goto H
	}
	g = 0
	p = S
k:
	if R^1|base.B2i32(g == 0) != 0 {
		goto g
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if b1&1 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[146]))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b2 == 0 {
		goto g
	}
	aT = 8556274
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aU != 0 {
		goto I
	}
	aZ = aT
	a0 = 0
J:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0-b3 != 0 {
		goto K
	}
	ab = g
	a4 = 8581403
	a5 = 0
	a6 = p
L:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+36))) = f
	ce = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	m.StepsLeft = b - 1
	cf = Fn5315(m, 0, 8523657, c+16)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ac = cf
	ad = a5
M:
	if ad == 0 {
		e = ac
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, ad)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e = ac
l:
	if n == 0 {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a7&64 != 0 {
		goto h
	}
	if a7&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7239(m, n)
	a = m.M
	b = m.StepsLeft
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if a8 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn5416(m, a8)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a9&64 != 0 {
		goto m
	}
	if a9&128 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	Fn5347(m, l2, e)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ba&64 != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto f
	}
	if ba&128 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto j
y:
	ah = af
	goto z
A:
	bk = 0
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if bl != bk {
		d = 8449836
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if bm != 0 {
		d = 8446697
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	if B == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ai == 0 {
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bn == 1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if bo != 73 {
		goto d
	}
	aj = 8449684
	ak = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.I32_popcnt(ak) != 1 {
		d = aj
		goto b
	}
	al = base.I32_ctz(ak)
	if 5 <= uint32(al) {
		d = aj
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[150])))
	am = 8581403
	K = bp
	aw = am
	L = am
S:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = L
	m.StepsLeft = b - 1
	by = Fn5312(m, c+148, 0, 8559821, c+128)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aI = K
	R = 1
	aJ = L
	aK = by
	goto D
n:
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if bA&1 != 0 {
		goto T
	}
	ax = 8449684
U:
	d = ax
	goto b
d:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[149]))
	if E == D {
		G = D
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bq == 1 {
		aq = an
		goto p
	}
	m.StepsLeft = b - 1
	F = Fn4802(m, E)
	a = m.M
	b = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch br + -1 {
	case 0:
		aq = F
		goto p
	case 1:
		goto V
	default:
		G = D
	}
o:
	s = G
W:
	if s == 0 {
		goto n
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bt == 0 {
		goto n
	}
	k = c + 152
	H = *(*int32)(unsafe.Add(a, _consts[149]))
	if H != 0 {
		goto X
	}
	if k != 0 {
		goto q
	}
r:
	J = 8581403
s:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+152))
	K = s
	aw = bx
	L = J
	goto S
p:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	G = bs + 16
	goto o
V:
	ao = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ao != 0 {
		goto Y
	}
	ap = 8456567
Z:
	s = ap
	goto W
Y:
	ap = ao + 16
	goto Z
q:
	av = 8581403
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	J = av
	goto s
X:
	ar = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bu == 1 {
		at = ar
		goto aa
	}
	m.StepsLeft = b - 1
	as = Fn4802(m, H)
	a = m.M
	b = m.StepsLeft
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 1 < uint32((bv+-1)&255) {
		goto ab
	}
	at = as
aa:
	I = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if k == 0 {
		goto ac
	}
	if I != 0 {
		goto ad
	}
	au = 8581403
ae:
	*(*int32)(unsafe.Add(a, uint32(k))) = au
ac:
	if I == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = bw + 16
	goto s
ab:
	if k == 0 {
		goto r
	}
	goto q
ad:
	au = 8550478
	goto ae
T:
	ax = 8449815
	goto U
e:
	Q = l - d
	goto C
c:
	az = i + -5
	aA = i + -4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 4
	aC = az + aB
	O = aA + aB
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	aE = -2139062144
	if (16843008-aD|aD)&aE == aE {
		az = aC
		aA = O
		goto af
	}
	aF = aC
	P = O
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 1
	aH = aF + aG
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bF != 0 {
		aF = aH
		P = P + aG
		goto ag
	}
	l = aH
	goto e
B:
	t = d + 1
	if t&3 == 0 {
		i = t
		goto c
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bC == 0 {
		l = t
		goto e
	}
	u = d + 2
	if u&3 == 0 {
		i = u
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bD == 0 {
		l = u
		goto e
	}
	ay = 3
	v = d + ay
	if v&ay == 0 {
		i = v
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bE == 0 {
		l = v
		goto e
	}
	N = d + 4
	if N&3 != 0 {
		l = N
		goto e
	}
	i = N
	goto c
F:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bN != 35 {
		g = l0
		p = 8581403
		goto k
	}
	aM = 35
	m.StepsLeft = b - 1
	aN = Fn7212(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bO == aM {
		goto ah
	}
	aO = 0
ai:
	S = aO
	goto G
ah:
	aO = aN
	goto ai
H:
	aP = aI + -1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aP + 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bP == 95 {
		aP = w
		goto aj
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if bR != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = w
	m.StepsLeft = b - 1
	bS = Fn5312(m, c+156, 0, 8427428, c+96)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aQ = bS
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aR = 95
	m.StepsLeft = b - 1
	aS = Fn7212(m, T, aR)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bW == aR {
		goto al
	}
	U = 0
am:
	if U == 0 {
		goto an
	}
	bX = 45
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bX)
	goto t
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aJ
	m.StepsLeft = b - 1
	bU = Fn5312(m, c+156, 0, 8427422, c+112)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aQ = bU
	goto t
an:
	o = T
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T+aQ) <= uint32(o) {
		goto ap
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bZ)
	o = o + 1
	goto ao
al:
	U = aS
	goto am
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	g = b0
	p = S
	goto k
g:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b - 1
	cm = Fn5315(m, 0, 8523634, c)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	e = cm
	goto l
aq:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = f
	ch = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	m.StepsLeft = b - 1
	ci = Fn5315(m, 0, 8523641, c+48)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ac = ci
	ad = z
	goto M
K:
	m.StepsLeft = b - 1
	r = Fn5425(m, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if a1 == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn5416(m, a1)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = r
	a2 = 0
	m.StepsLeft = b - 1
	b6 = Fn7221(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn7208(m, r, 35, b6+1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		z = a2
		A = p
		goto u
	}
	m.StepsLeft = b - 1
	Z = Fn5425(m, Y)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if Z == 0 {
		z = a2
		A = p
		goto u
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(b8)
	z = Z
	A = Z
u:
	aa = *(*int32)(unsafe.Add(a, _consts[152]))
	if aa == 0 {
		goto v
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if b9 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r
	m.StepsLeft = b - 1
	ca = Fn5312(m, c+156, 0, 8426928, c+80)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if cd != 1 {
		goto aq
	}
	ab = a3
	a4 = V
	a5 = z
	a6 = A
	goto L
I:
	W = g + 1
	j = aT
	X = 6
	q = aU
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q&255 != aV {
		x = j
		y = q
		goto i
	}
	if aV == 0 {
		x = j
		y = q
		goto i
	}
	if X == 0 {
		x = j
		y = q
		goto i
	}
	aW = 1
	aX = j + aW
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aY != 0 {
		W = W + aW
		j = aX
		X = X + -1
		q = aY
		goto as
	}
	x = aX
	y = 0
i:
	aZ = x
	a0 = y & 255
	goto J
N:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn5416(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto h
O:
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto h
Q:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto m
R:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, i, j, f, g, k, l, h int32
	d = 0
	e = 1
	m.StepsLeft = a - 1
	b = Fn740(m, l0, l1, d, 2, d, e, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if j != 0 {
		h = b
		goto c
	}
b:
	f = 0
	g = 1
	m.StepsLeft = a - 1
	k = Fn740(m, l0, l1, f, 10, f, g, g)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = k
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
}
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	Fn6838(m, l0, 8581403, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn7005(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, f, g, k, d, e, l, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	j = Fn6948(m, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto c
	}
	h = 28034720
d:
	*(*int32)(unsafe.Add(b, _consts[27])) = h
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn7002(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = f + 1
	if g == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	d = Fn7235(m, k)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn7240(m, g, 4)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn7238(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn7002(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = a - 1
	l = Fn6947(m, e, d)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		h = e
		goto d
	}
	m.StepsLeft = a - 1
	Fn7238(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7238(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var al, eo, c, bg, t, j, h, u, bh, am, bi, bj, N, an, O, bk int32
	var ep, eq, bl, P, bm, ao, er, f, ap, bn, v, aq, ar, Q, R, bo int32
	var bp, as, at, bq, br, bs, bt, e, bu, S, T, bv, bw, U, bx, by int32
	var bz, bA, bB, bC, w, x, es, bD, bE, bF, bG, et, au, V, bH, av int32
	var bI, bJ, bK, y, bL, bM, bN, bO, bP, bQ, bR, bS, bT, aw, ax, bU int32
	var bV, bW, bX, bY, W, bZ, b0, eu, ay, b1, b2, b3, b4, b5, z, A int32
	var k, b6, b7, o, b8, b9, ca, ev, ew, ex, ey, az, cb, cc, cd, ce int32
	var cf, aA, cg, ch, ez, ci, cj, ck, aB, cl, cm, cn, co, eA, aC, cp int32
	var aD, eB, aE, aF, cq, cr, X, eC, aG, Y, Z, cs, ct, aH, aI, cu int32
	var i, cv, cw, cx, cy, B, cz, cA, aJ, cB, d, g, cC, cD, cE, cF int32
	var C, eD, aa, ab, ac, cG, eE, eF, cH, ad, ae, aK, af, cI, cJ, cK int32
	var aL, n, cL, ag, aM, cM, ah, cN, cO, aN, cP, aO, p, cQ, cR, cS int32
	var cT, D, cU, cV, cW, aP, cX, cY, cZ, c0, aQ, c1, c2, c3, c4, c5 int32
	var aR, q, c6, c7, c8, c9, aS, da, db, dc, dd, de, aT, r, df, dg int32
	var dh, di, dj, s, aU, dk, dl, aV, dm, dn int32
	var do, dp, dq, dr, ds, dt, eG, eH, eI, eJ, aW, du, eK, eL, aX, aY float64
	var aZ, dv, dw, dx, eM, dy, dz, eN, a0, a1, dA, eO, E, dB, dC, F float64
	var dD, dE, G, dF, a2, dG, dH, H, l, dI, dJ, eP, eQ, eR, eS, a3 float64
	var dK, eT, eU, a4, dL, dM, I, ai, a5, dN, dO, J, a6, dP, a7, dQ float64
	var dR, dS, eV, eW, eX, eY, eZ, e0, e1, e2, a8, dT, dU, e3, e4, dV float64
	var a9, ba, dW, dX, dY, dZ, d0, d1, bb, d2, d3, d4, d5, d6, e5, d7 float64
	var K, d8, e6, d9, e7, ea, bc, eb, e8, e9, fa, fb, ec, aj, ed, ee float64
	var fc, ef, bd, eg, fd, fe, ff, fg, eh, L, ei, fh, be, ej, fi, fj float64
	var fk, fl, bf, ek, el, fm, em, ak, en, fn float64
	_ = es
	al = 0
	eo = m.G0
	c = eo - 560
	m.G0 = c
	bg = base.I32_div_s(l2+-3, int32(24))
	if al < bg {
		goto t
	}
	t = al
u:
	j = t*-24 + l2
	h = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[153])))
	u = l3 + -1
	bh = h + u
	if bh < 0 {
		goto i
	}
	am = t - u
	if bh == 0 {
		bm = al
		ao = am
		goto v
	}
	bi = h + l3
	bj = 2
	N = c + 320
	an = 0
	O = t<<(uint(bj)%32) - l3<<(uint(bj)%32) + 10417080
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = float64(0)
	bk = am + an
	if bk < 0 {
		dp = do
		goto x
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	dp = base.F64_convert_i32_s(ep)
x:
	*(*float64)(unsafe.Add(a, uint32(N))) = dp
	if bk < -1 {
		dq = do
		goto y
	}
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	dq = base.F64_convert_i32_s(eq)
y:
	bl = 8
	*(*float64)(unsafe.Add(a, uint32(N+bl))) = dq
	P = an + 2
	if bi&-2 != P {
		N = N + 16
		an = P
		O = O + bl
		goto w
	}
	if bi&1 == 0 {
		goto i
	}
	bm = P
	ao = am + P
v:
	if 0 <= ao {
		goto z
	}
	dr = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(c+320+bm<<3))) = dr
i:
	f = j + -24
	ap = 0
	if ap < h {
		goto B
	}
	bn = ap
C:
	v = ap
	aq = l3<<3 + (c + 320) + -16
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1 <= l3 {
		goto E
	}
	aX = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(c+v<<3))) = aX
	if v != bn {
		v = v + 1
		aq = aq + 8
		goto D
	}
	br = 48 - j
	bs = c + 476
	bt = 2
	e = h
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = e << 3
	aY = *(*float64)(unsafe.Add(a, uint32(c+bu)))
	if e < 1 {
		E = aY
		goto k
	}
	if e != 1 {
		goto G
	}
	bx = e
	by = 0
	a1 = aY
H:
	dA = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a1, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+by<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, float64(-1.6777216e+07)), a1))
	eO = *(*float64)(unsafe.Add(a, uint32(c+bx<<3+-8)))
	E = base.F64_add(eO, dA)
k:
	if f < 1024 {
		goto I
	}
	dB = base.F64_mul(E, float64(8.98846567431158e+307))
	if 2047 <= uint32(f) {
		goto J
	}
	F = dB
	w = j + -1047
a:
	dD = base.F64_mul(F, base.F64_reinterpret_i64(base.I64_extend_i32_u(w+1023)<<52))
	dE = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(dD, float64(0.125))), float64(-8)), dD)
	x = base.I32_trunc_sat_f64_s(dE)
	G = base.F64_sub(dE, base.F64_convert_i32_s(x))
	es = base.B2i32(f < 1)
	if f < 1 {
		goto K
	}
	bD = c + 480 + e<<2 + -4
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = bE >> (uint(br) % 32)
	bG = bE - bF<<(uint(br)%32)
	*(*int32)(unsafe.Add(a, uint32(bD))) = bG
	au = bF + x
	V = bG >> (uint(47-j) % 32)
L:
	if V < 1 {
		l = G
		A = au
		k = V
		goto b
	}
	bH = au
	av = V
M:
	bI = 1
	if e < bI {
		W = bI
		goto g
	}
	bJ = 0
	if e == 1 {
		bU = bJ
		bV = bJ
		goto N
	}
	bK = 0
	y = c + 480
	bL = bK
	bM = bK
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if bM == 0 {
		goto P
	}
	bO = 16777215
Q:
	*(*int32)(unsafe.Add(a, uint32(y))) = bO - bN
	bP = 0
R:
	bQ = y + 4
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bP != 0 {
		goto S
	}
	bS = 16777215
T:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - bR
	bT = 0
	aw = 1
U:
	ax = bL + 2
	if e&2147483646 != ax {
		y = y + 8
		bL = ax
		bM = aw
		goto O
	}
	if e&1 == 0 {
		W = bT
		goto g
	}
	bU = ax
	bV = aw
N:
	bW = c + 480 + bU<<2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == 0 {
		goto V
	}
	bY = 16777215
W:
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - bX
	W = 0
g:
	if f < 1 {
		goto l
	}
	switch j + -25 {
	case 0:
		bZ = 8388607
		goto m
	case 1:
		goto X
	default:
	}
l:
	ay = bH + 1
	if av != 2 {
		l = G
		A = ay
		k = av
		goto b
	}
	dF = base.F64_sub(float64(1), G)
	b1 = 2
	if W != 0 {
		l = dF
		A = ay
		k = b1
		goto b
	}
	a2 = float64(1)
	if f < 1024 {
		goto Y
	}
	dG = base.F64_mul(a2, float64(8.98846567431158e+307))
	if 2047 <= uint32(f) {
		goto Z
	}
	H = dG
	z = j + -1047
c:
	l = base.F64_sub(dF, base.F64_mul(H, base.F64_reinterpret_i64(base.I64_extend_i32_u(z+1023)<<52)))
	A = ay
	k = b1
b:
	if base.F64_ne(l, float64(0)) != 0 {
		goto aa
	}
	if e <= h {
		goto n
	}
	b6 = e - h
	b7 = b6 & 3
	if 4294967292 < uint32(h-e) {
		ce = 0
		cf = e
		goto ab
	}
	o = c + 464 + e<<2
	b8 = 0
	b9 = b6 & -4
	ca = e
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	ew = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(o+12)))
	az = ev | (ew | (ex | (ey | b8)))
	cb = -4
	cc = ca + cb
	cd = b9 + cb
	if cd != 0 {
		o = o + -16
		b8 = az
		b9 = cd
		ca = cc
		goto ac
	}
	if b7 == 0 {
		ck = az
		goto ad
	}
	ce = az
	cf = cc
ab:
	aA = bs + cf<<2
	cg = ce
	ch = b7
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	ci = ez | cg
	cj = ch + -1
	if cj != 0 {
		aA = aA + -4
		cg = ci
		ch = cj
		goto ae
	}
	ck = ci
ad:
	if ck == 0 {
		goto n
	}
	aB = c + 480 + e<<2 + -4
	cl = e
	cm = f
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = cl + -1
	co = cm + -24
	eA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eA == 0 {
		aB = aB + -4
		cl = cn
		cm = co
		goto af
	}
	d = cn
	g = co
ag:
	if d < 0 {
		goto ah
	}
	a5 = float64(1)
	if g < 1024 {
		goto ai
	}
	dN = base.F64_mul(a5, float64(8.98846567431158e+307))
	if 2047 <= uint32(g) {
		goto aj
	}
	J = dN
	C = g + -1023
d:
	a6 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(C+1023)<<52))
	if d&1 == 0 {
		goto ak
	}
	aa = d
	dP = a6
al:
	if d == 0 {
		goto am
	}
	ab = aa<<2 + (c + 480) + -4
	ac = aa<<3 + c + -8
	cG = aa + 1
	a7 = dP
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = float64(5.960464477539063e-08)
	dR = base.F64_mul(a7, dQ)
	eE = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_mul(dR, base.F64_convert_i32_s(eE))
	eF = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	*(*float64)(unsafe.Add(a, uint32(ac+8))) = base.F64_mul(a7, base.F64_convert_i32_s(eF))
	cH = cG + -2
	if cH != 0 {
		ab = ab + -8
		ac = ac + -16
		cG = cH
		a7 = base.F64_mul(dR, dQ)
		goto an
	}
am:
	ad = d
	ae = c + d<<3
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = d - ad
	if h < aK {
		goto ap
	}
	af = aK
aq:
	if 0 <= af {
		goto ar
	}
	a9 = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(c+160+aK<<3))) = a9
	if 0 < ad {
		ad = ad + -1
		ae = ae + -8
		goto ao
	}
ah:
	switch l4 {
	case 0:
		goto as
	case 1, 2:
		goto at
	case 3:
		goto au
	default:
	}
e:
	m.G0 = c + 560
	m.StepsLeft = b
	return A & 7
t:
	t = bg
	goto u
z:
	er = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[154])))
	dr = base.F64_convert_i32_s(er)
	goto A
B:
	bn = h
	goto C
E:
	ar = 0
	ds = float64(0)
	if u == ar {
		at = ar
		du = ds
		goto av
	}
	Q = aq
	R = l0
	bo = ar
	dt = ds
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 8
	eG = *(*float64)(unsafe.Add(a, uint32(R+bp)))
	eH = *(*float64)(unsafe.Add(a, uint32(Q)))
	eI = *(*float64)(unsafe.Add(a, uint32(R)))
	eJ = *(*float64)(unsafe.Add(a, uint32(Q+bp)))
	aW = base.F64_add(base.F64_mul(eG, eH), base.F64_add(base.F64_mul(eI, eJ), dt))
	as = bo + 2
	if l3&2147483646 != as {
		Q = Q + -16
		R = R + 16
		bo = as
		dt = aW
		goto aw
	}
	if l3&1 == 0 {
		aX = aW
		goto j
	}
	at = as
	du = aW
av:
	bq = 3
	eK = *(*float64)(unsafe.Add(a, uint32(l0+at<<(uint(bq)%32))))
	eL = *(*float64)(unsafe.Add(a, uint32(c+320+(v+u-at)<<(uint(bq)%32))))
	aX = base.F64_add(base.F64_mul(eK, eL), du)
	goto j
aa:
	i = 24 - j
	if i < 1024 {
		goto ax
	}
	dL = base.F64_mul(l, float64(8.98846567431158e+307))
	if 2047 <= uint32(i) {
		goto ay
	}
	I = dL
	B = i + -1023
f:
	ai = base.F64_mul(I, base.F64_reinterpret_i64(base.I64_extend_i32_u(B+1023)<<52))
	if base.F64_ge(ai, float64(1.6777216e+07)) == 0 {
		goto az
	}
	cz = base.I32_trunc_sat_f64_s(base.F64_mul(ai, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+e<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cz), float64(-1.6777216e+07)), ai))
	cA = cz
	aJ = e + 1
	cB = j
aA:
	*(*int32)(unsafe.Add(a, uint32(c+480+aJ<<2))) = cA
	d = aJ
	g = cB
	goto ag
G:
	S = c + -16 + bu
	T = c + 480
	bv = 0
	aZ = aY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = float64(5.960464477539063e-08)
	dw = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aZ, dv)))
	dx = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dw, dx), aZ))
	bw = 8
	eM = *(*float64)(unsafe.Add(a, uint32(S+bw)))
	dy = base.F64_add(eM, dw)
	dz = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dy, dv)))
	*(*int32)(unsafe.Add(a, uint32(T+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dz, dx), dy))
	eN = *(*float64)(unsafe.Add(a, uint32(S)))
	a0 = base.F64_add(eN, dz)
	U = bv + 2
	if e&2147483646 != U {
		S = S + -16
		T = T + bw
		bv = U
		aZ = a0
		goto aB
	}
	if e&1 == 0 {
		E = a0
		goto k
	}
	bx = e - U
	by = U
	a1 = a0
	goto H
I:
	if -1023 < f {
		F = E
		w = f
		goto a
	}
	dC = base.F64_mul(E, float64(2.004168360008973e-292))
	if uint32(f) <= 4294965304 {
		goto aC
	}
	F = dC
	w = j + 945
	goto a
J:
	bz = 3069
	if uint32(f) < uint32(bz) {
		goto aD
	}
	bA = bz
aE:
	F = base.F64_mul(dB, float64(8.98846567431158e+307))
	w = bA + -2046
	goto a
aD:
	bA = f
	goto aE
aC:
	bB = -2960
	if uint32(bB) < uint32(f) {
		goto aF
	}
	bC = bB
aG:
	F = base.F64_mul(dC, float64(2.004168360008973e-292))
	w = bC + 1938
	goto a
aF:
	bC = f
	goto aG
aH:
	if base.F64_ge(G, float64(0.5)) != 0 {
		bH = x
		av = 2
		goto M
	}
	l = G
	A = x
	k = 0
	goto b
K:
	if f != 0 {
		goto aH
	}
	et = *(*int32)(unsafe.Add(a, uint32(c+480+e<<2+-4)))
	au = x
	V = et >> 23
	goto L
aI:
	bP = 1
	goto R
P:
	if bN == 0 {
		goto aI
	}
	bO = 16777216
	goto Q
aJ:
	bT = 1
	aw = 0
	goto U
S:
	if bR == 0 {
		goto aJ
	}
	bS = 16777216
	goto T
V:
	if bX == 0 {
		W = 1
		goto g
	}
	bY = 16777216
	goto W
m:
	b0 = c + 480 + e<<2 + -4
	eu = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = eu & bZ
	goto l
X:
	bZ = 4194303
	goto m
Y:
	if -1023 < f {
		H = a2
		z = f
		goto c
	}
	dH = base.F64_mul(a2, float64(2.004168360008973e-292))
	if uint32(f) <= 4294965304 {
		goto aK
	}
	H = dH
	z = j + 945
	goto c
Z:
	b2 = 3069
	if uint32(f) < uint32(b2) {
		goto aL
	}
	b3 = b2
aM:
	H = base.F64_mul(dG, float64(8.98846567431158e+307))
	z = b3 + -2046
	goto c
aL:
	b3 = f
	goto aM
aK:
	b4 = -2960
	if uint32(b4) < uint32(f) {
		goto aN
	}
	b5 = b4
aO:
	H = base.F64_mul(dH, float64(2.004168360008973e-292))
	z = b5 + 1938
	goto c
aN:
	b5 = f
	goto aO
n:
	aC = bs + h<<(uint(bt)%32)
	cp = e
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = cp + 1
	eB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if eB == 0 {
		aC = aC + -4
		cp = aD
		goto aP
	}
	aE = e
	aF = c + 312 + (l3+e)<<3
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = aE + l3
	cr = 1
	X = aE + cr
	eC = *(*int32)(unsafe.Add(a, uint32(t<<(uint(bt)%32)+10417072+X<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cq<<3))) = base.F64_convert_i32_s(eC)
	if cr <= l3 {
		goto aR
	}
	a4 = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(c+X<<3))) = a4
	if X < aD {
		aE = X
		aF = aF + 8
		goto aQ
	}
	e = aD
	goto F
aR:
	aG = 0
	dI = float64(0)
	if u == aG {
		aI = aG
		dK = dI
		goto aS
	}
	Y = aF
	Z = l0
	cs = aG
	dJ = dI
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 8
	eP = *(*float64)(unsafe.Add(a, uint32(Z+ct)))
	eQ = *(*float64)(unsafe.Add(a, uint32(Y)))
	eR = *(*float64)(unsafe.Add(a, uint32(Z)))
	eS = *(*float64)(unsafe.Add(a, uint32(Y+ct)))
	a3 = base.F64_add(base.F64_mul(eP, eQ), base.F64_add(base.F64_mul(eR, eS), dJ))
	aH = cs + 2
	if l3&2147483646 != aH {
		Y = Y + -16
		Z = Z + 16
		cs = aH
		dJ = a3
		goto aT
	}
	if l3&1 == 0 {
		a4 = a3
		goto p
	}
	aI = aH
	dK = a3
aS:
	cu = 3
	eT = *(*float64)(unsafe.Add(a, uint32(l0+aI<<(uint(cu)%32))))
	eU = *(*float64)(unsafe.Add(a, uint32(c+320+(cq-aI)<<(uint(cu)%32))))
	a4 = base.F64_add(base.F64_mul(eT, eU), dK)
	goto p
az:
	cA = base.I32_trunc_sat_f64_s(ai)
	aJ = e
	cB = f
	goto aA
ax:
	if -1023 < i {
		I = l
		B = i
		goto f
	}
	dM = base.F64_mul(l, float64(2.004168360008973e-292))
	if uint32(i) <= 4294965304 {
		goto aU
	}
	I = dM
	B = i + 969
	goto f
ay:
	cv = 3069
	if uint32(i) < uint32(cv) {
		goto aV
	}
	cw = cv
aW:
	I = base.F64_mul(dL, float64(8.98846567431158e+307))
	B = cw + -2046
	goto f
aV:
	cw = i
	goto aW
aU:
	cx = -2960
	if uint32(cx) < uint32(i) {
		goto aX
	}
	cy = cx
aY:
	I = base.F64_mul(dM, float64(2.004168360008973e-292))
	B = cy + 1938
	goto f
aX:
	cy = i
	goto aY
ai:
	if -1023 < g {
		J = a5
		C = g
		goto d
	}
	dO = base.F64_mul(a5, float64(2.004168360008973e-292))
	if uint32(g) <= 4294965304 {
		goto aZ
	}
	J = dO
	C = g + 969
	goto d
aj:
	cC = 3069
	if uint32(g) < uint32(cC) {
		goto a0
	}
	cD = cC
a1:
	J = base.F64_mul(dN, float64(8.98846567431158e+307))
	C = cD + -2046
	goto d
a0:
	cD = g
	goto a1
aZ:
	cE = -2960
	if uint32(cE) < uint32(g) {
		goto a2
	}
	cF = cE
a3:
	J = base.F64_mul(dO, float64(2.004168360008973e-292))
	C = cF + 1938
	goto d
a2:
	cF = g
	goto a3
ak:
	eD = *(*int32)(unsafe.Add(a, uint32(c+480+d<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+d<<3))) = base.F64_mul(a6, base.F64_convert_i32_s(eD))
	aa = d + -1
	dP = base.F64_mul(a6, float64(5.960464477539063e-08))
	goto al
ar:
	cI = af + 1
	cJ = 3
	cK = cI & cJ
	if uint32(cJ) <= uint32(af) {
		goto a4
	}
	cM = 0
	dT = float64(0)
a5:
	ah = cM << 3
	cN = cK
	dU = dT
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[155])))
	e4 = *(*float64)(unsafe.Add(a, uint32(ae+ah)))
	dV = base.F64_add(base.F64_mul(e3, e4), dU)
	cO = cN + -1
	if cO != 0 {
		ah = ah + 8
		cN = cO
		dU = dV
		goto a6
	}
	a9 = dV
	goto o
ap:
	af = h
	goto aq
a4:
	aL = 0
	n = aL
	cL = aL
	dS = float64(0)
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	ag = ae + n
	eW = *(*float64)(unsafe.Add(a, uint32(ag+24)))
	eX = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	eY = *(*float64)(unsafe.Add(a, uint32(ag+16)))
	eZ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	e0 = *(*float64)(unsafe.Add(a, uint32(ag+8)))
	e1 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	e2 = *(*float64)(unsafe.Add(a, uint32(ag)))
	a8 = base.F64_add(base.F64_mul(eV, eW), base.F64_add(base.F64_mul(eX, eY), base.F64_add(base.F64_mul(eZ, e0), base.F64_add(base.F64_mul(e1, e2), dS))))
	aM = cL + -4
	if aL-cI&-4 != aM {
		n = n + 32
		cL = aM
		dS = a8
		goto a7
	}
	if cK == 0 {
		a9 = a8
		goto o
	}
	cM = 0 - aM
	dT = a8
	goto a5
a8:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(d8)
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(K)
	fn = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fn)
	goto e
at:
	if 0 <= d {
		goto a9
	}
	L = float64(0)
q:
	if k != 0 {
		goto ba
	}
	ei = L
bb:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ei
	fh = *(*float64)(unsafe.Add(a, uint32(c)+160))
	be = base.F64_sub(fh, L)
	dh = 1
	if d < dh {
		ak = be
		goto r
	}
	di = 3
	dj = d & di
	if uint32(d+-1) < uint32(di) {
		dl = dh
		ek = be
		goto bc
	}
	s = c + 192
	aU = 0
	ej = be
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*float64)(unsafe.Add(a, uint32(s+-24)))
	fj = *(*float64)(unsafe.Add(a, uint32(s+-16)))
	fk = *(*float64)(unsafe.Add(a, uint32(s+-8)))
	fl = *(*float64)(unsafe.Add(a, uint32(s)))
	bf = base.F64_add(base.F64_add(base.F64_add(base.F64_add(ej, fi), fj), fk), fl)
	dk = aU + 4
	if d&2147483644 != dk {
		s = s + 32
		aU = dk
		ej = bf
		goto bd
	}
	if dj == 0 {
		ak = bf
		goto r
	}
	dl = aU + 5
	ek = bf
bc:
	aV = c + 160 + dl<<3
	dm = dj
	el = ek
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(aV)))
	em = base.F64_add(el, fm)
	dn = dm + -1
	if dn != 0 {
		aV = aV + 8
		dm = dn
		el = em
		goto be
	}
	ak = em
r:
	if k != 0 {
		goto bf
	}
	en = ak
bg:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = en
	goto e
as:
	if 0 <= d {
		goto bh
	}
	aj = float64(0)
s:
	if k != 0 {
		goto bi
	}
	ed = aj
bj:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ed
	goto e
au:
	ba = float64(0)
	if d < 1 {
		K = ba
		goto h
	}
	if d&1 == 0 {
		aO = d
		goto bk
	}
	aN = c + 160 + d<<3
	cP = aN + -8
	dW = *(*float64)(unsafe.Add(a, uint32(cP)))
	dX = *(*float64)(unsafe.Add(a, uint32(aN)))
	dY = base.F64_add(dW, dX)
	*(*float64)(unsafe.Add(a, uint32(cP))) = dY
	*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(dX, base.F64_sub(dW, dY))
	aO = d + -1
bk:
	if d == 1 {
		K = ba
		goto h
	}
	p = aO<<3 + (c + 160) + -16
	cQ = aO + 2
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(p)))
	cR = p + 8
	d0 = *(*float64)(unsafe.Add(a, uint32(cR)))
	cS = p + 16
	d1 = *(*float64)(unsafe.Add(a, uint32(cS)))
	bb = base.F64_add(d0, d1)
	d2 = base.F64_add(dZ, bb)
	*(*float64)(unsafe.Add(a, uint32(p))) = d2
	*(*float64)(unsafe.Add(a, uint32(cS))) = base.F64_add(d1, base.F64_sub(d0, bb))
	*(*float64)(unsafe.Add(a, uint32(cR))) = base.F64_add(bb, base.F64_sub(dZ, d2))
	cT = cQ + -2
	if 2 < cT {
		p = p + -16
		cQ = cT
		goto bl
	}
	if d == 1 {
		K = ba
		goto h
	}
	D = d<<3 + (c + 160) + -8
	cU = d + 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(D)))
	cV = D + 8
	d4 = *(*float64)(unsafe.Add(a, uint32(cV)))
	d5 = base.F64_add(d3, d4)
	*(*float64)(unsafe.Add(a, uint32(D))) = d5
	*(*float64)(unsafe.Add(a, uint32(cV))) = base.F64_add(d4, base.F64_sub(d3, d5))
	cW = cU + -1
	if 2 < uint32(cW) {
		D = D + -8
		cU = cW
		goto bm
	}
	aP = c + 160 + d<<3
	cX = d + 1
	d6 = float64(0)
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(aP)))
	d7 = base.F64_add(d6, e5)
	cY = cX + -1
	if 2 < uint32(cY) {
		aP = aP + -8
		cX = cY
		d6 = d7
		goto bn
	}
	K = d7
h:
	d8 = *(*float64)(unsafe.Add(a, uint32(c)+160))
	if k != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = d8
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = K
	e6 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = e6
	goto e
bh:
	cZ = 3
	if d&cZ != cZ {
		goto bo
	}
	aR = d
	bc = float64(0)
bp:
	if uint32(d) < 3 {
		aj = bc
		goto s
	}
	q = aR<<3 + (c + 160) + -24
	c6 = aR + 1
	eb = bc
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(q+24)))
	e9 = *(*float64)(unsafe.Add(a, uint32(q+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(q+8)))
	fb = *(*float64)(unsafe.Add(a, uint32(q)))
	ec = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eb, e8), e9), fa), fb)
	c7 = c6 + -4
	if c7 != 0 {
		q = q + -32
		c6 = c7
		eb = ec
		goto bq
	}
	aj = ec
	goto s
bo:
	c0 = 3
	aQ = c + 160 + d<<(uint(c0)%32)
	c1 = d
	c2 = (d + 1) & c0
	d9 = float64(0)
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = -1
	c4 = c1 + c3
	e7 = *(*float64)(unsafe.Add(a, uint32(aQ)))
	ea = base.F64_add(d9, e7)
	c5 = c2 + c3
	if c5 != 0 {
		aQ = aQ + -8
		c1 = c4
		c2 = c5
		d9 = ea
		goto br
	}
	aR = c4
	bc = ea
	goto bp
bi:
	ed = base.F64_neg(aj)
	goto bj
a9:
	c8 = 3
	if d&c8 != c8 {
		goto bs
	}
	aT = d
	bd = float64(0)
bt:
	if uint32(d) < 3 {
		L = bd
		goto q
	}
	r = aT<<3 + (c + 160) + -24
	df = aT + 1
	eg = bd
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*float64)(unsafe.Add(a, uint32(r+24)))
	fe = *(*float64)(unsafe.Add(a, uint32(r+16)))
	ff = *(*float64)(unsafe.Add(a, uint32(r+8)))
	fg = *(*float64)(unsafe.Add(a, uint32(r)))
	eh = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eg, fd), fe), ff), fg)
	dg = df + -4
	if dg != 0 {
		r = r + -32
		df = dg
		eg = eh
		goto bu
	}
	L = eh
	goto q
bs:
	c9 = 3
	aS = c + 160 + d<<(uint(c9)%32)
	da = d
	db = (d + 1) & c9
	ee = float64(0)
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = -1
	dd = da + dc
	fc = *(*float64)(unsafe.Add(a, uint32(aS)))
	ef = base.F64_add(ee, fc)
	de = db + dc
	if de != 0 {
		aS = aS + -8
		da = dd
		db = de
		ee = ef
		goto bv
	}
	aT = dd
	bd = ef
	goto bt
ba:
	ei = base.F64_neg(L)
	goto bb
bf:
	en = base.F64_neg(ak)
	goto bg
}
