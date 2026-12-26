package p11

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p5"
	"unsafe"
)

func Fn288(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, jO, c, W, ar, ej, ek, el, B, a2, as, em, a3, ch, en, C int32
	var f, a4, N, O, ci, cj, ck, eo, jP, ep, a5, eq, jQ, cl, a6, a7 int32
	var er, es, et, eu, at, X, au, ev, jR, cm, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, cn, av, a8, co, a9, cp, cq, cr, cs, ct int32
	var ba, cu, aw, cv, Y, cw, ax, cx, cy, cz, eI, cA, eJ, cB, Z, cC int32
	var P, aa, jS, eK, eL, eM, eN, cD, eO, cE, cF, cG, eP, eQ, eR, eS int32
	var eT, eU, jT, eV, eW, cH, cI, u, ay, Q, l, D, bb, bc, az, aA int32
	var bd, cJ, eX, eY, jU, eZ, cK, e0, aB, be, jV, bf, bg, e1, e2, cL int32
	var e3, cM, e4, R, aC, aD, e5, e6, e7, q, e8, cN, e9, fa, G, H int32
	var fb, fc, fd, aE, bh, fe, ff, aF, fg, fh, fi, fj, bi, bj, bk, ab int32
	var fk, cO, o, I, E, cP, fl, fm, aG, J, fn, fo, fp, jW, K, fq int32
	var aH, jX, fr, fs, cQ, cR, cS, ft, jY, cT, cU, cV, fu, jZ, S, aI int32
	var F, cW, j0, cX, cY, fv, bl, j1, fw, fx, cZ, fy, j2, fz, j3, fA int32
	var fB, fC, fD, fE, fF, fG, c0, p, c1, aJ, j4, bm, fH, bn, j5, c2 int32
	var j6, j7, fI, c3, T, j8, fJ, j9, ac, ad, ka, fK, fL, fM, fN, bo int32
	var aK, fO, c4, aL, aM, bp, c5, c6, c7, c8, fP, bq, fQ, fR, kb, kc int32
	var kd, fS, fT, ke, c9, da, kf, kg, h, kh, ki, db, fU, kj, kk, i int32
	var fV, kl, km, e, d, kn, n, ko, fW, fX, aN, fY, fZ, f0, f1, f2 int32
	var br, kp, f3, bs, kq, dc, dd, kr, ks, bt, kt, ku, f4, f5, aO, f6 int32
	var f7, f8, f9, ga, gb, ae, gc, gd, ge, gf, de, df, kv, gg, af, gh int32
	var dg, gi, gj, kw, gk, kx, gl, dh, gm, di, dj, aP, ag, ky, gn, gp int32
	var gq, kz, bu, dk, dl, gr, kA, gs, dm, dn, do, gt, dp, dq, aQ, ah int32
	var kB, gu, gv, gw, kC, bv, dr, ds, gx, kD, gy, dt, du, kE, kF, kG int32
	var kH, dv, gz, gA, gB, ai, gC, gD, gE, gF, gG, gH, dw, gI, gJ, v int32
	var gK, gL, kI, gM, gN, kJ, gO, gP, kK, gQ, gR, kL, kM, kN, kO, gS int32
	var gT, gU, gV, bw, bx, r, j, s, gW, gX, kP, gY, gZ, kQ, g0, g1 int32
	var kR, g2, g3, kS, g4, g5, kT, aR, g6, kU, kV, kW, kX, kY, g7, kZ int32
	var g8, g9, dx, dy, k0, k1, by, ha, bz, hb, hc, aS, dz, k2, k3, k4 int32
	var k5, k6, bA, aj, aT, k7, bB, k8, k9, la, hd, he, hf, hg, hh, lb int32
	var lc, t, hi, ld, le, k, hj, lf, hk, bC, hl, dA, hm, hn, ho, dB int32
	var dC, lg, hp, dD, hq, bD, dE, hr, hs, lh, bE, bF, li, bG, lj, bH int32
	var dF, ht, hu, hv, hw, lk, bI, dG, ll, aU, w, lm, hx, ln, hy, bJ int32
	var hz, dH, hA, hB, hC, dI, dJ, lo, hD, dK, hE, bK, dL, hF, hG, lp int32
	var bL, bM, lq, bN, lr, bO, dM, hH, hI, hJ, hK, ls, bP, dN, lt, bQ int32
	var hL, hM, hN, dO, dP, U, aV, lu, hO, lv, lw, x, lx, hP, ly, hQ int32
	var bR, hR, dQ, hS, hT, hU, dR, dS, lz, hV, dT, hW, bS, dU, hX, hY int32
	var lA, bT, bU, lB, bV, lC, bW, dV, hZ, h0, h1, h2, lD, bX, dW, lE int32
	var bY, bZ, dX, y, dY, lF, h3, lG, lH, h4, z, lI, h5, lJ, h6, b0 int32
	var h7, dZ, h8, h9, ia, d0, d1, lK, ib, d2, ic, b1, d3, id, ie, lL int32
	var b2, b3, lM, b4, lN, b5, d4, ig, ih, ii, ij, lO, b6, d5, lP, b7 int32
	var lQ, lR, L, A, ik, il, lS, im, in, lT, io, b8, lU, ip, lV, iq int32
	var lW, ir, is, lX, it, iu, lY, iv, iw, b9, ca, cb, cc, cd, aW, aX int32
	var aY, aZ, a0, ak, V, al, am, an, ix, iy, lZ, iz, iA, l2, iB, iC int32
	var l3, iD, iE, l4, iF, iG, l5, ce, cf int32
	var d6, l6, d7, ao, l7, l8, l9, ma, ap, mb, iH, iI, a1, mc, iJ, md float64
	var me, iK, mf, iL, iM, aq, mg, iN, mh, iO, d8, cg, iP, iQ, iR, iS float64
	var iT, iU, iV, mi, mj, d9, mk, ea, iW, ml, mm, iX, mn, mo, eb, iY float64
	var mp, mq, iZ, mr, ms, i0, i1, ec, mt, i2, i3, ed, ee, mu, mv, ef float64
	var eg, eh, mw, mx, i4, i5 float64
	var i6, i7, i8, i9, ja, jb, jc, my, jd, je, ei, jf, jg, jh, ji, jj int64
	var jk, mz, mA, jl, jm, jn, jo, mB, mC, jp, jq, jr, js, mD, mE, jt int64
	var ju, jv, jw, mF, mG, jx, jy, jz, jA, mH, mI, jB, jC, jD, jE, mJ int64
	var mK, jF, jG, jH, jI, mL, mM, jJ, jK, jL, jM, mN, mO, jN int64
	_, _, _, _, _ = jS, jX, j4, ka, k7
	g = 0
	jO = m.G0
	c = jO - 96
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	W = l0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch ar {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8:
		B = ar
		a2 = W
		as = g
		goto E
	case 9, 10, 11, 12, 13:
		goto F
	default:
	}
	if ar == 32 {
		goto F
	}
	switch ar - 43 {
	case 0:
		goto aG
	default:
		B = ar
		a2 = W
		as = g
	case 2:
		goto aH
	}
E:
	if B != 48 {
		goto aI
	}
	em = a2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = em + 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ch == 48 {
		em = a3
		goto aJ
	}
	if ch != 0 {
		en = ch
		C = a3
		goto G
	}
	ce = a3
	cf = as
o:
	if l1 != 0 {
		goto aK
	}
aL:
	i4 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	m.G0 = c + 96
	if cf != 0 {
		goto aM
	}
	i5 = i4
aN:
	m.StepsLeft = b
	return i5
n:
	ce = l0
	cf = 0
	goto o
F:
	W = W + 1
	goto aF
H:
	ek = W + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if el != 0 {
		B = el
		a2 = ek
		as = ej
		goto E
	}
	goto n
aH:
	ej = 1
	goto H
aG:
	ej = 0
	goto H
G:
	f = g
	a4 = en
	N = g
	O = g
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = base.I32_extend8_s(a4)
	if uint32((a4-48)&255) <= 9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	ep = f + C
	a5 = g
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = ep + a5
	if uint32(eq) <= uint32(C) {
		goto I
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(eq-1))))
	if jQ != 48 {
		goto I
	}
	a5 = a5 - 1
	goto aQ
aI:
	en = B
	C = a2
	goto G
aP:
	if uint32(f) <= 8 {
		goto aR
	}
	if 16 < uint32(f) {
		cj = N
		ck = O
		goto J
	}
	cj = N*10 + ci - 48
	ck = O
J:
	eo = 1
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(f+C+eo))))
	f = f + eo
	a4 = jP
	N = cj
	O = ck
	goto aO
aR:
	cj = N
	ck = O*10 + ci - 48
	goto J
aS:
	cl = 0 - a5
	if a4&255 != 46 {
		goto aT
	}
	a6 = 1
	a7 = f + a6
	er = a7 + C
	es = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7
	if f != 0 {
		goto aU
	}
	eu = f + C
	at = es
	X = g
	au = f ^ -1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 48 {
		goto aW
	}
	cm = eu + X + 1
	if 8 < uint32(at-49) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	ew = 1
	ex = au + ew
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ex
	ey = 0
	ez = ew
	eA = at
	eB = cm
	eC = ey
	eD = X
	eE = cm
	eF = au
	eG = ex
	eH = ey
aY:
	av = ez
	co = eA
	cp = N
	cr = eB
	ct = er
	cu = O
	cv = eC
	cw = eH
	cx = eD
	cz = cl
	cn = av
	a8 = co
	a9 = cp
	cq = cr
	cs = ct
	ba = cu
	aw = cv
	Y = cw
	ax = cx
	cy = cz
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto aZ
	}
	eI = aw + 1
	cA = a8 - 48
	if cA == 0 {
		goto a0
	}
	eJ = 0
	if eJ < aw {
		goto a1
	}
	cB = eJ
a2:
	Z = Y
	cC = cB
	P = a9
	aa = ba
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cC != 0 {
		goto a4
	}
	cD = cB + Y
	if cD <= 8 {
		goto a5
	}
	eO = 0
	if 16 < uint32(cD) {
		cE = P
		cF = aa
		cG = eO
		goto L
	}
	cE = P*10 + cA
	cF = aa
	cG = eO
L:
	eP = cE
	eQ = cF
	eR = cG
	eS = cD + 1
	eT = eI + ax
	eU = 0
a6:
	jT = int32(*(*int8)(unsafe.Add(a, uint32(cq)+1)))
	av = 0
	co = jT
	cp = eP
	ct = cq + 1
	cu = eQ
	cv = eR
	cw = eS
	cx = eT
	cz = eU
	cn = av
	a8 = co
	a9 = cp
	cs = ct
	ba = cu
	aw = cv
	Y = cw
	ax = cx
	cy = cz
	goto K
I:
	goto aS
p:
	if cH&-33 != 69 {
		goto a7
	}
	if base.B2i32(B == 48)|l|Q == 0 {
		goto n
	}
	cJ = 1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch eX - 43 {
	case 0:
		eY = cJ
		goto M
	default:
		eZ = u + cJ
		cK = eX
		e0 = cJ
	case 2:
		goto a8
	}
a9:
	if 9 < uint32((cK-48)&255) {
		goto ba
	}
	aB = eZ
	be = cK
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be&255 == 48 {
		goto bc
	}
	if 8 < uint32((be-49)&255) {
		goto bd
	}
	bf = 1
	bg = (be - 48) & 255
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = aB + bf
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if uint32((e2-48)&255) <= 9 {
		goto bf
	}
	cL = 19999
	if cL <= bg {
		goto bg
	}
	e3 = bg
bh:
	if 8 < bf {
		goto bi
	}
	cM = e3
bj:
	if e0 != 0 {
		goto bk
	}
	e4 = 0 - cM
bl:
	R = u
	aC = e1
	aD = e4
q:
	if l == 0 {
		goto bm
	}
	d6 = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d6
	q = aD - bc
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	e8 = 17
	if e8 <= l {
		goto bn
	}
	cN = l
bo:
	if 10 <= l {
		goto bp
	}
	ao = d6
bq:
	if q == 0 {
		goto c
	}
	if 0 < q {
		goto br
	}
	if uint32(q) < 4294967274 {
		ap = ao
		goto r
	}
	ma = *(*float64)(unsafe.Add(a, uint32(8766208-q<<3)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_div(ao, ma)
c:
	ce = aC
	cf = as
	goto o
aT:
	cH = ci
	cI = N
	u = ep
	ay = O
	Q = 0
	l = f
	D = C
	bb = f
	bc = g
	az = f
	aA = g
	bd = cl
	goto p
aU:
	et = 0
	ez = et
	eA = es
	eB = g
	eC = et
	eD = g
	eE = C
	eF = f
	eG = a7
	eH = f
	goto aY
aW:
	ev = 1
	jR = int32(*(*int8)(unsafe.Add(a, uint32(eu+X+2))))
	at = jR
	X = X + ev
	au = au - ev
	goto aV
aX:
	cH = at
	cI = N
	u = cm
	ay = O
	Q = X
	l = g
	D = C
	bb = f
	bc = g
	az = a7
	aA = a6
	bd = cl
	goto p
bs:
	av = 1
	cr = cs
	cn = av
	cq = cr
	goto K
bt:
	if ax < 0 {
		goto bu
	}
	eV = ax
bv:
	if Y < 0 {
		goto bw
	}
	eW = Y
bx:
	cH = a8
	cI = a9
	u = cs
	ay = ba
	Q = aw
	l = eW
	D = eE
	bb = eF
	bc = eV
	az = eG
	aA = a6
	bd = cy
	goto p
aZ:
	if 9 < uint32(a8-48) {
		goto bt
	}
	goto bs
a0:
	eP = a9
	eQ = ba
	eR = eI
	eS = Y
	eT = ax
	eU = cy
	goto a6
a1:
	cB = aw
	goto a2
a4:
	jS = base.B2i32(Z < 9)
	if Z < 9 {
		goto by
	}
	eK = aa
bz:
	if Z < 17 {
		goto bA
	}
	eL = P
bB:
	if Z < 9 {
		goto bC
	}
	eM = eL
bD:
	eN = 1
	Z = Z + eN
	cC = cC - eN
	P = eM
	aa = eK
	goto a3
by:
	eK = aa * 10
	goto bz
bA:
	eL = P * 10
	goto bB
bC:
	eM = P
	goto bD
a5:
	cE = P
	cF = aa*10 + cA
	cG = 0
	goto L
bu:
	eV = 17
	goto bv
bw:
	eW = 17
	goto bx
a7:
	R = l0
	aC = u
	aD = g
	goto q
M:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	eZ = u + 2
	cK = jU
	e0 = eY
	goto a9
a8:
	eY = 0
	goto M
ba:
	R = u
	aC = u
	aD = g
	goto q
bc:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	aB = aB + 1
	be = jV
	goto bb
bd:
	R = u
	aC = aB
	aD = g
	goto q
bf:
	bf = bf + 1
	bg = bg*10 + e2 - 48
	goto be
bg:
	e3 = cL
	goto bh
bi:
	cM = cL
	goto bj
bk:
	e4 = cM
	goto bl
bm:
	e5 = base.B2i32(B == 48) | base.B2i32(Q != 0)
	if e5 != 0 {
		goto bE
	}
	e6 = R
bF:
	if e5 != 0 {
		goto bG
	}
	e7 = 0
bH:
	ce = e6
	cf = e7
	goto o
bE:
	e6 = aC
	goto bF
bG:
	e7 = as
	goto bH
bn:
	cN = e8
	goto bo
r:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	H = q + (l - cN)
	if G < H {
		goto bI
	}
	if 0 <= H {
		o = G
		goto d
	}
	aF = 0 - H
	fg = aF & 15
	if fg != 0 {
		goto bJ
	}
	iM = ap
bK:
	fh = int32(uint32(aF) >> 4)
	if fh == 0 {
		o = G
		goto d
	}
	if 511 < uint32(aF) {
		cO = H
		goto N
	}
	if 256 <= uint32(aF) {
		goto bL
	}
	fj = G
bM:
	bi = 8766448
	bj = fh
	aq = iM
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj != 0 {
		goto bO
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aq
	if 256 <= uint32(aF) {
		goto bP
	}
	fk = bi
	iO = aq
bQ:
	if base.F64_ne(iO, float64(0)) != 0 {
		o = fj
		goto d
	}
	cO = fk
N:
	b9 = cO
	ca = 0
	cb = R
	cc = Q
	cd = B
s:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	ak = b9
	V = ca
	al = cb
	am = cc
	an = cd
bR:
	if V == 0 {
		goto c
	}
	if al != 0 {
		goto bS
	}
O:
	if an != 0 {
		goto bT
	}
P:
	if ak != 0 {
		goto bU
	}
Q:
	if V != 0 {
		goto bV
	}
R:
	if am != 0 {
		goto bW
	}
S:
	goto c
bp:
	l6 = *(*float64)(unsafe.Add(a, uint32(cN<<3)+uint32(_consts[0])))
	d7 = base.F64_add(base.F64_mul(l6, d6), base.F64_convert_i32_u(cI))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d7
	if 15 < uint32(l) {
		ap = d7
		goto r
	}
	ao = d7
	goto bq
br:
	if uint32(q) <= 22 {
		goto bX
	}
	if 37-l < q {
		ap = ao
		goto r
	}
	e9 = 15 - l
	fa = 3
	l8 = *(*float64)(unsafe.Add(a, uint32(e9<<(uint(fa)%32))+uint32(_consts[1])))
	l9 = *(*float64)(unsafe.Add(a, uint32((q-e9)<<(uint(fa)%32))+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(base.F64_mul(l8, ao), l9)
	goto c
bX:
	l7 = *(*float64)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(l7, ao)
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405312
	ak = aW
	V = aX
	al = aY
	am = aZ
	an = a0
	goto bR
d:
	if f != 0 {
		goto bY
	}
	I = l
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	E = l - bd
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	if l < 41 {
		goto b0
	}
	cP = 18
	if cP <= I {
		goto b1
	}
	fl = aA | cP
b2:
	fm = 19
	aG = fl
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = fm - 1
	if aG < bb {
		goto b4
	}
	fn = bb
b5:
	if az < aG {
		goto b6
	}
	fo = fn
b7:
	fp = fo - 1
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(D+fp))))
	if jW == 48 {
		fm = J
		aG = fp
		goto b3
	}
	if I < J {
		goto b8
	}
	K = J
b9:
	fq = l + aD - bc - J
	if 8 < J {
		S = fq
		aI = K
		F = J
		cW = ay
		goto t
	}
	aH = 0
	jX = base.B2i32(aH < K)
	if aH < K {
		goto ca
	}
	fr = aH
cb:
	if aH < K {
		goto cc
	}
	fs = 0
cd:
	cQ = fr
	cR = aH
	cS = D
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ != 0 {
		goto cf
	}
	cT = D + az
	cU = cR
	cV = fs
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J <= cV {
		S = fq
		aI = K
		F = J
		cW = cU
		goto t
	}
	fu = 1
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	cT = cT + fu
	cU = jZ + cU*10 - 48
	cV = cV + fu
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fe + 55574528
	o = G
	goto d
bI:
	fb = H & 15
	if fb != 0 {
		goto ci
	}
	iI = ap
cj:
	fc = H & 2147483632
	if fc == 0 {
		o = G
		goto d
	}
	fd = 0
	if 309 <= uint32(fc) {
		aW = H
		aX = fd
		aY = R
		aZ = Q
		a0 = B
		goto g
	}
	aE = int32(uint32(H) >> 4)
	bh = 8766400
	a1 = iI
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(aE) {
		goto cl
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = a1
	i6 = 32
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a1))>>(uint(i6)%64))) - 55574528
	md = *(*float64)(unsafe.Add(a, uint32(bh)))
	me = *(*float64)(unsafe.Add(a, uint32(c)+56))
	iK = base.F64_mul(md, me)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iK
	fe = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(iK)) >> (uint(i6) % 64)))
	ff = fe & 2146435072
	if 2090860544 < uint32(ff) {
		aW = aE
		aX = fd
		aY = R
		aZ = Q
		a0 = B
		goto g
	}
	if uint32(ff) < 2089811969 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405311
	o = G
	goto d
ci:
	mb = *(*float64)(unsafe.Add(a, uint32(fb<<3)+uint32(_consts[1])))
	iH = base.F64_mul(mb, ap)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iH
	iI = iH
	goto cj
cl:
	if aE&1 != 0 {
		goto cm
	}
	iJ = a1
cn:
	aE = int32(uint32(aE) >> 1)
	bh = bh + 8
	a1 = iJ
	goto ck
cm:
	mc = *(*float64)(unsafe.Add(a, uint32(bh)))
	iJ = base.F64_mul(mc, a1)
	goto cn
bJ:
	mf = *(*float64)(unsafe.Add(a, uint32(fg<<3)+uint32(_consts[1])))
	iL = base.F64_div(ap, mf)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iL
	iM = iL
	goto bK
bL:
	fi = 106
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fi
	fj = fi
	goto bM
bO:
	if bj&1 != 0 {
		goto co
	}
	iN = aq
cp:
	bi = bi + 8
	bj = int32(uint32(bj) >> 1)
	aq = iN
	goto bN
co:
	mg = *(*float64)(unsafe.Add(a, uint32(bi)))
	iN = base.F64_mul(mg, aq)
	goto cp
bP:
	i7 = base.I64_reinterpret_f64(aq)
	bk = base.I32_wrap_i64(int64(uint64(i7) >> 32))
	ab = int32(uint32(bk)>>20) & 2047
	if 106 < uint32(ab) {
		goto u
	}
	if uint32(ab) <= 75 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = base.I32_wrap_i64(i7) & (int32(-1) << (uint(107-ab) % 32))
u:
	mh = *(*float64)(unsafe.Add(a, uint32(c)+56))
	fk = bk
	iO = mh
	goto bQ
cq:
	if uint32(ab) < 53 {
		cO = bk
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	if !(uint32(ab) <= 54) {
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = int32(-1) << (uint(75-ab) % 32) & bk
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 57671680
	goto u
bY:
	I = f
	goto bZ
t:
	j0 = base.I32_div_s(F+8, int32(9))
	cX = 1
	cY = 0
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX < j0 {
		goto cs
	}
	m.StepsLeft = b - 1
	bl = Fn289(m, cY)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = cW
	if 10 <= aI {
		goto ct
	}
	fD = 9
	fE = fD
	fF = bl
	fG = D + aA + fD
cu:
	c0 = fE
	p = fF
	c1 = fG
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= c0 {
		goto cw
	}
	kM = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	m.StepsLeft = b - 1
	kN = Fn290(m, p, 10, kM-48)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	c0 = c0 + 1
	p = kN
	c1 = c1 + 1
	goto cv
b0:
	S = q
	aI = I
	F = l
	cW = ay
	goto t
b1:
	fl = cP
	goto b2
b4:
	fn = aG
	goto b5
b6:
	fo = aG
	goto b7
b8:
	K = I
	goto b9
ca:
	fr = K
	goto cb
cc:
	fs = K
	goto cd
cf:
	ft = 1
	jY = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	cQ = cQ - ft
	cR = jY + cR*10 - 48
	cS = cS + ft
	goto ce
cs:
	fv = 1
	cX = cX << (uint(fv) % 32)
	cY = cY + fv
	goto cr
a:
	m.StepsLeft = b
	return float64(0)
ct:
	fw = 9
	fx = bl
	cZ = D + fw
	fy = aI - fw
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	m.StepsLeft = b - 1
	fz = Fn290(m, fx, 10, j2-48)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	fA = 1
	fB = cZ + fA
	fC = fy - fA
	if fC != 0 {
		fx = fz
		cZ = fB
		fy = fC
		goto cx
	}
	fE = aI
	fF = fz
	fG = fB + aA
	goto cu
b:
	if h != 0 {
		goto cy
	}
T:
	if i != 0 {
		goto cz
	}
U:
	if e != 0 {
		goto cA
	}
V:
	if p != 0 {
		goto cB
	}
W:
	if j != 0 {
		goto cC
	}
X:
	if s != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q + bd
	aR = q + l
	i2 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	kW = Fn291(m, c+56, c+88, c+92)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	g7 = 53 - kY
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g8 = kZ - o
	g9 = g8 + 1074
	if g7 < g9 {
		goto cE
	}
	dx = g9
cF:
	m.StepsLeft = b - 1
	dy = Fn296(m, kW, dx+1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = k1 | 1
	by = dy
	ha = g8
	bz = base.B2i32(r == 0)
	hb = dx ^ -1
cG:
	hc = 1
	aS = hb + (ha - aR) + hc
	m.StepsLeft = b - 1
	dz = Fn292(m, hc)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if 2 <= aR {
		goto cH
	}
	if aR == 1 {
		bA = by
		aj = dz
		goto Y
	}
	m.StepsLeft = b - 1
	k5 = Fn293(m, by, 1-aR)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	bA = k5
	aj = dz
Y:
	aT = 0
	k7 = base.B2i32(aT < aS)
	if aT < aS {
		goto cI
	}
	bB = aT - aS
cJ:
	k8 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(aj+16+k8<<2)))
	m.StepsLeft = b - 1
	la = Fn304(m, k9)
	a = m.M
	b = m.StepsLeft
	hd = 0
	if hd < bB {
		goto cK
	}
	he = hd
cL:
	hf = (la - he + 28) & 31
	if aT < aS {
		goto cM
	}
	hg = 0
cN:
	hh = hf + hg
	if hh != 0 {
		goto cO
	}
	t = bA
cP:
	hi = hf + bB
	if hi != 0 {
		goto cQ
	}
	k = aj
cR:
	ji = 0
	hj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if lf < hj {
		aU = 0
		goto i
	}
	hk = 1
	bC = hj - hk
	hl = bC << 2
	dA = 20
	hm = hl + dA
	hn = t + hm
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dB = k + dA
	dC = dB + hl
	lg = *(*int32)(unsafe.Add(a, uint32(dC)))
	hp = lg + hk
	dD = base.I32_div_u_s(ho, hp)
	hq = t + dA
	if uint32(ho) < uint32(hp) {
		bG = bC
		goto w
	}
	bD = hq
	dE = dB
	jj = ji
	jk = ji
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = int64(*(*uint32)(unsafe.Add(a, uint32(bD))))
	mA = int64(*(*uint32)(unsafe.Add(a, uint32(dE))))
	jl = mA*base.I64_extend_i32_u(dD) + jk
	jm = mz - (jj + jl&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bD))) = uint32(jm)
	hr = 4
	jn = 32
	hs = dE + hr
	if uint32(hs) <= uint32(dC) {
		bD = bD + hr
		dE = hs
		jj = int64(uint64(jm)>>(uint(jn)%64)) & 1
		jk = int64(uint64(jl) >> (uint(jn) % 64))
		goto cS
	}
	lh = *(*int32)(unsafe.Add(a, uint32(hn)))
	if lh != 0 {
		bG = bC
		goto w
	}
	bE = bC
	bF = hm
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF < 25 {
		goto Z
	}
	li = *(*int32)(unsafe.Add(a, uint32(t+bF-4)))
	if li != 0 {
		goto Z
	}
	bE = bE - 1
	bF = bF - 4
	goto cT
aa:
	r = n
	j = d
	s = 0
	goto b
j:
	r = bw
	j = bx
	s = 1
	goto b
ab:
	r = 0
	j = gV
	s = 1
	goto b
ac:
	gT = 1
	gU = gT - n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gU
	r = gU
	j = d
	s = gT
	goto b
cU:
	if E <= F {
		b9 = e
		ca = p
		cb = h
		cc = d
		cd = i
		goto s
	}
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gS
	r = 0
	j = d
	s = gS
	goto b
ad:
	goto cU
cw:
	aJ = 0
	j4 = base.B2i32(aJ <= S)
	if aJ <= S {
		goto cV
	}
	bm = aJ - S
cW:
	fH = 0
	if aJ <= S {
		goto cX
	}
	bn = fH
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	c2 = Fn289(m, j5)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fI = j7<<2 + 8
	if fI != 0 {
		goto cY
	}
cZ:
	c3 = 1
	m.StepsLeft = b - 1
	T = Fn291(m, c+56, c+84, c+80)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fJ = Fn292(m, 1)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ka = base.B2i32(ac <= ad)
	if ac <= ad {
		goto c0
	}
	fK = ad
c1:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fM = 54 - fL
	if ac <= ad {
		goto c2
	}
	fN = 0
c3:
	bo = fN + bm
	aK = ad - o + fL
	if -1022 < aK {
		aL = fM
		aM = ac
		bp = c3
		goto x
	}
	fO = -1021 - aK
	c4 = fM - fO
	if 4294966244 <= uint32(aK) {
		goto c4
	}
	if uint32(aK) < 4294966224 {
		aL = c4
		aM = 2146435072
		bp = c3
		goto x
	}
	aL = c4
	aM = int32(1) << (uint(-1053-aK) % 32)
	bp = c3
x:
	c5 = aL + bo
	c6 = bn + o - fK + aL
	if c5 < c6 {
		goto c5
	}
	c7 = c6
c6:
	if c7 < bo {
		goto c7
	}
	c8 = bo
c8:
	fP = 0
	if fP < c8 {
		goto c9
	}
	bq = fP
da:
	fQ = c5 - bq
	if bm == 0 {
		goto db
	}
	m.StepsLeft = b - 1
	fR = Fn293(m, fJ, bm)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kc = Fn294(m, fR, T)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if T != 0 {
		goto dc
	}
af:
	c9 = fR
	da = kc
dd:
	if 0 < fQ {
		goto de
	}
	h = da
df:
	if 0 < bn {
		goto dg
	}
	db = c2
dh:
	fU = c6 - bq
	if 0 < fU {
		goto di
	}
	i = db
dj:
	fV = bo - bq
	if 0 < fV {
		goto dk
	}
	e = c9
dl:
	m.StepsLeft = b - 1
	d = Fn297(m, h, i)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	ko = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fX = ko - fW
	if fX != 0 {
		goto dm
	}
	aN = fW<<2 + 16
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d+aN)))
	fZ = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	if fY != fZ {
		goto do
	}
	f1 = 4
	if 24 < aN+f1 {
		aN = aN - f1
		goto dn
	}
	f2 = 0
dp:
	br = f2
dq:
	kp = base.B2i32(E <= F)
	f3 = 0
	if kp|base.B2i32(f3 < br) == f3 {
		goto dr
	}
	if 0 <= br {
		goto ds
	}
dt:
	bs = 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if n|kq != 0 {
		r = n
		j = d
		s = bs
		goto b
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dd&1048575|base.B2i32(uint32(dd&2146435072) < 112197633) != 0 {
		r = dc
		j = d
		s = bs
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if kr == 0 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	bt = Fn296(m, d, 1)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f5 = ku - f4
	if f5 != 0 {
		goto dw
	}
	aO = f4<<2 + 16
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bt+aO)))
	f7 = *(*int32)(unsafe.Add(a, uint32(e+aO)))
	if f6 != f7 {
		goto dy
	}
	f9 = 4
	if 24 < aO+f9 {
		aO = aO - f9
		goto dx
	}
	ga = 0
dz:
	gb = ga
dA:
	if 0 < gb {
		gg = dd
		af = bt
		goto ag
	}
	r = dc
	j = bt
	s = bs
	goto b
cV:
	bm = aJ
	goto cW
cX:
	bn = S
	goto ae
cY:
	base.MemoryCopy(m, c2+12, p+12, fI)
	goto cZ
c0:
	fK = ac
	goto c1
c2:
	fN = ad
	goto c3
c4:
	aL = c4
	aM = ac
	bp = int32(1) << (uint(fO) % 32)
	goto x
c5:
	c7 = c5
	goto c6
c7:
	c8 = c7
	goto c8
c9:
	bq = c8
	goto da
db:
	c9 = fJ
	da = T
	goto dd
dc:
	fS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if !(8 <= fS) {
		fT = fS << 2
		ke = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(T))) = ke
		*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[2]))) = T
		goto af
	}
	m.StepsLeft = b - 1
	Fn10608(m, T)
	a = m.M
	b = m.StepsLeft
	goto af
de:
	m.StepsLeft = b - 1
	kf = Fn296(m, da, fQ)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	h = kf
	goto df
dg:
	m.StepsLeft = b - 1
	kh = Fn293(m, c2, bn)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	db = kh
	goto dh
di:
	m.StepsLeft = b - 1
	kj = Fn296(m, db, fU)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	i = kj
	goto dj
dk:
	m.StepsLeft = b - 1
	kl = Fn296(m, c9, fV)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	e = kl
	goto dl
dm:
	f2 = fX
	goto dp
do:
	if uint32(fY) < uint32(fZ) {
		goto dB
	}
	f0 = 1
dC:
	br = f0
	goto dq
dB:
	f0 = -1
	goto dC
e:
	if h != 0 {
		goto dD
	}
ah:
	if i != 0 {
		goto dE
	}
ai:
	if e != 0 {
		goto dF
	}
aj:
	if v != 0 {
		goto dG
	}
ak:
	goto ae
dH:
	dh = d + 20
	gm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	di = dh + gm<<2
	dj = di - 4
	aP = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.StepsLeft = b - 1
	ag = Fn304(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+92))) = 32 - ag
	if uint32(ag) <= 10 {
		goto dI
	}
	if 2 <= gm {
		goto dJ
	}
	bu = 0
	dk = dj
dK:
	dl = ag - 11
	if dl == 0 {
		goto dL
	}
	gr = 43 - ag
	if uint32(dh) < uint32(dk) {
		goto dM
	}
	gs = 0
dN:
	dm = int32(int64(bu<<(uint(dl)%32)) | int64(int32(uint32(gs)>>(uint(gr)%32))))
	dn = int32(int64(aP<<(uint(dl)%32)) | int64(int32(uint32(bu)>>(uint(gr)%32))))
al:
	iR = base.F64_reinterpret_i64(base.I64_extend_i32_u(dm) | base.I64_extend_i32_u(dn|1072693248)<<32)
	do = e + 20
	gt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = do + gt<<2
	dq = dp - 4
	aQ = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.StepsLeft = b - 1
	ah = Fn304(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+88))) = 32 - ah
	if uint32(ah) <= 10 {
		goto dO
	}
	if 2 <= gt {
		goto dP
	}
	bv = 0
	dr = dq
dQ:
	ds = ah - 11
	if ds == 0 {
		goto dR
	}
	gx = 43 - ah
	if uint32(do) < uint32(dr) {
		goto dS
	}
	gy = 0
dT:
	dt = int32(int64(bv<<(uint(ds)%32)) | int64(int32(uint32(gy)>>(uint(gx)%32))))
	du = int32(int64(aQ<<(uint(ds)%32)) | int64(int32(uint32(bv)>>(uint(gx)%32))))
am:
	iS = base.F64_reinterpret_i64(base.I64_extend_i32_u(dt) | base.I64_extend_i32_u(du|1072693248)<<32)
	kE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dv = kE - kF + (kG-kH)<<5
	if 0 < dv {
		goto dU
	}
	ja = base.I64_reinterpret_f64(iS)
	jb = 32
	iT = iR
	iU = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ja)>>(uint(jb)%64)))-dv<<20)<<(uint(jb)%64) | ja&4294967295)
dV:
	iV = base.F64_div(iT, iU)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = iV
	if base.F64_le(iV, float64(2)) != 0 {
		goto dW
	}
	mk = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ea = base.F64_mul(mk, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ea
	if n != 0 {
		goto dX
	}
	iW = base.F64_neg(ea)
dY:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = iW
y:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = gB & 2146435072
	if ai == 2145386496 {
		goto dZ
	}
	gE = 0
	if base.B2i32(o == gE)|base.B2i32(111149056 < uint32(ai)) == gE {
		goto d0
	}
	mr = *(*float64)(unsafe.Add(a, uint32(c)+56))
	ms = *(*float64)(unsafe.Add(a, uint32(c)+64))
	jf = 32
	i0 = base.F64_add(mr, base.F64_mul(ms, base.F64_reinterpret_i64(base.I64_extend_i32_u(ai-54525952)<<(uint(jf)%64))))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = i0
	jg = base.I64_reinterpret_f64(i0)
	dw = base.I32_wrap_i64(int64(uint64(jg) >> (uint(jf) % 64)))
	jh = jg
d1:
	if base.B2i32(o != fH)|base.B2i32(F != E)|base.B2i32(ai != dw&2146435072) != 0 {
		v = d
		goto e
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ec = base.F64_sub(i1, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(i1)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ec
	gI = 0
	if base.B2i32(dw&1048575|n == gI)&base.B2i32(jh&4294967295 == 0) == gI {
		goto d2
	}
	if base.F64_lt(ec, float64(0.24999995)) != 0 {
		gV = d
		goto ab
	}
	v = d
	goto e
z:
	if aM != 0 {
		goto d3
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kw&bp == 0 {
		bw = n
		bx = d
		goto j
	}
d4:
	gk = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	d8 = base.F64_reinterpret_i64(base.I64_extend_i32_u(gk&2146435072-54525952) << 32)
	kx = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if kx == 0 {
		cg = d8
		goto an
	}
	gl = int32(uint32(gk)>>20) & 2047
	if 106 < uint32(gl) {
		cg = d8
		goto an
	}
	cg = base.F64_mul(d8, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-gl<<20)<<32))
an:
	iP = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if n != 0 {
		goto d5
	}
	iQ = base.F64_sub(iP, cg)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iQ
	if base.F64_ne(iQ, float64(0)) != 0 {
		goto ac
	}
	goto ad
ag:
	gh = 0
	dg = gg & 2146435072
	if base.B2i32(o == gh)|base.B2i32(112197632 < uint32(dg)) == gh {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dg - 1
	if F < E {
		v = af
		goto e
	}
	gV = af
	goto ab
ds:
	if br != 0 {
		goto dH
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gc = ae & 1048575
	if n != 0 {
		goto d7
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gc|kv != 0 {
		goto z
	}
	gg = ae
	af = d
	goto ag
dr:
	if n == 0 {
		goto dt
	}
	goto aa
du:
	ks = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ks < 2 {
		r = dc
		j = d
		s = bs
		goto b
	}
	goto dv
dw:
	ga = f5
	goto dz
dy:
	if uint32(f6) < uint32(f7) {
		goto d8
	}
	f8 = 1
d9:
	gb = f8
	goto dA
d8:
	f8 = -1
	goto d9
d7:
	if gc != 1048575 {
		goto z
	}
	gd = -1
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if o == 0 {
		de = gd
		goto ao
	}
	gf = ae & 2146435072
	if 111149056 < uint32(gf) {
		de = gd
		goto ao
	}
	de = int32(-1) << (uint(107-int32(uint32(gf)>>20)) % 32)
ao:
	if de != ge {
		goto z
	}
	if base.B2i32(ae == 2146435071)&base.B2i32(ge == -1) != 0 {
		aW = e
		aX = p
		aY = h
		aZ = d
		a0 = i
		goto g
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae&2146435072 - -1048576
	bw = df
	bx = d
	goto j
d6:
	gi = 0
	if 57671680 < uint32(dg) {
		bw = gi
		bx = af
		goto j
	}
	if E <= F {
		b9 = e
		ca = p
		cb = h
		cc = af
		cd = i
		goto s
	}
	gj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gj
	r = gi
	j = af
	s = gj
	goto b
d3:
	if ae&aM == 0 {
		bw = n
		bx = d
		goto j
	}
	goto d4
d5:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(cg, iP)
	goto ac
dI:
	if uint32(dh) < uint32(dj) {
		goto ea
	}
	gn = 0
eb:
	gp = 11 - ag
	dm = int32(int64(aP<<(uint(ag+21)%32)) | int64(int32(uint32(gn)>>(uint(gp)%32))))
	dn = int32(uint32(aP) >> (uint(gp) % 32))
	goto al
ea:
	ky = *(*int32)(unsafe.Add(a, uint32(di-8)))
	gn = ky
	goto eb
dJ:
	gq = di - 8
	kz = *(*int32)(unsafe.Add(a, uint32(gq)))
	bu = kz
	dk = gq
	goto dK
dL:
	dm = bu
	dn = aP
	goto al
dM:
	kA = *(*int32)(unsafe.Add(a, uint32(dk-4)))
	gs = kA
	goto dN
dO:
	if uint32(do) < uint32(dq) {
		goto ec
	}
	gu = 0
ed:
	gv = 11 - ah
	dt = int32(int64(aQ<<(uint(ah+21)%32)) | int64(int32(uint32(gu)>>(uint(gv)%32))))
	du = int32(uint32(aQ) >> (uint(gv) % 32))
	goto am
ec:
	kB = *(*int32)(unsafe.Add(a, uint32(dp-8)))
	gu = kB
	goto ed
dP:
	gw = dp - 8
	kC = *(*int32)(unsafe.Add(a, uint32(gw)))
	bv = kC
	dr = gw
	goto dQ
dR:
	dt = bv
	du = aQ
	goto am
dS:
	kD = *(*int32)(unsafe.Add(a, uint32(dr-4)))
	gy = kD
	goto dT
dU:
	i8 = base.I64_reinterpret_f64(iR)
	i9 = 32
	iT = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(i8)>>(uint(i9)%64)))+dv<<20)<<(uint(i9)%64) | i8&4294967295)
	iU = iS
	goto dV
A:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -4616189618054758400
	goto y
dW:
	if n != 0 {
		goto ee
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gA == 0 {
		goto ef
	}
	if gA != 1 {
		goto A
	}
	if gz == 0 {
		goto ad
	}
	goto A
ee:
	jc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jc
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jc
	goto y
eg:
	mi = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_lt(mi, float64(1)) != 0 {
		goto eh
	}
	mj = *(*float64)(unsafe.Add(a, uint32(c)+72))
	d9 = base.F64_mul(mj, float64(0.5))
ei:
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = d9
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_neg(d9)
	goto y
ef:
	if gz&1048575 == 0 {
		goto eg
	}
	goto A
eh:
	d9 = float64(0.5)
	goto ei
dX:
	iW = ea
	goto dY
dZ:
	my = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gB - 55574528
	ml = *(*float64)(unsafe.Add(a, uint32(c)+56))
	mm = *(*float64)(unsafe.Add(a, uint32(c)+64))
	iX = base.F64_add(ml, base.F64_mul(mm, float64(2.2158278651204453e+276)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iX
	jd = base.I64_reinterpret_f64(iX)
	gC = base.I32_wrap_i64(int64(uint64(jd) >> 32))
	if !(2090860544 <= uint32(gC&2145386496)) {
		gD = gC + 55574528
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = gD
		dw = gD
		jh = jd
		goto d1
	}
	if my == 9218868437227405311 {
		aW = e
		aX = p
		aY = h
		aZ = d
		a0 = i
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405311
	v = d
	goto e
d0:
	mn = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_le(mn, float64(2.147483647e+09)) != 0 {
		goto ej
	}
ek:
	je = *(*int64)(unsafe.Add(a, uint32(c)+64))
	ei = 32
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(je)>>(uint(ei)%64)))-ai+112197632)<<(uint(ei)%64) | je&4294967295
	mp = *(*float64)(unsafe.Add(a, uint32(c)+56))
	mq = *(*float64)(unsafe.Add(a, uint32(c)+64))
	iZ = base.F64_add(mp, base.F64_mul(mq, base.F64_reinterpret_i64(base.I64_extend_i32_u(ai-54525952)<<(uint(ei)%64))))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iZ
	if base.F64_eq(iZ, float64(0)) != 0 {
		goto aa
	}
	v = d
	goto e
ej:
	gF = 1
	mo = *(*float64)(unsafe.Add(a, uint32(c)+72))
	gG = base.I32_trunc_sat_f64_u(mo)
	if uint32(gG) <= uint32(gF) {
		goto el
	}
	gH = gG
em:
	eb = base.F64_convert_i32_u(gH)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = eb
	if n != 0 {
		goto en
	}
	iY = base.F64_neg(eb)
eo:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = iY
	goto ek
el:
	gH = gF
	goto em
en:
	iY = eb
	goto eo
d2:
	gJ = 1
	if base.F64_lt(ec, float64(0.4999999)) != 0 {
		r = n
		j = d
		s = gJ
		goto b
	}
	mt = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_gt(mt, float64(0.5000001)) == 0 {
		v = d
		goto e
	}
	r = n
	j = d
	s = gJ
	goto b
dD:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(8 <= gK) {
		gL = gK << 2
		kI = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(h))) = kI
		*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[2]))) = h
		goto ah
	}
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto ah
dE:
	gM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(8 <= gM) {
		gN = gM << 2
		kJ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(i))) = kJ
		*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[2]))) = i
		goto ai
	}
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto ai
dF:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(8 <= gO) {
		gP = gO << 2
		kK = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(e))) = kK
		*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[2]))) = e
		goto aj
	}
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
dG:
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if !(8 <= gQ) {
		gR = gQ << 2
		kL = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(v))) = kL
		*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[2]))) = v
		goto ak
	}
	m.StepsLeft = b - 1
	Fn10608(m, v)
	a = m.M
	b = m.StepsLeft
	goto ak
cy:
	gW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(8 <= gW) {
		gX = gW << 2
		kP = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(h))) = kP
		*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2]))) = h
		goto T
	}
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto T
cz:
	gY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(8 <= gY) {
		gZ = gY << 2
		kQ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(i))) = kQ
		*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2]))) = i
		goto U
	}
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto U
cA:
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(8 <= g0) {
		g1 = g0 << 2
		kR = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(e))) = kR
		*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[2]))) = e
		goto V
	}
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto V
cB:
	g2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(8 <= g2) {
		g3 = g2 << 2
		kS = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(p))) = kS
		*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[2]))) = p
		goto W
	}
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	goto W
cC:
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(8 <= g4) {
		g5 = g4 << 2
		kT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(j))) = kT
		*(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[2]))) = j
		goto X
	}
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto X
v:
	if o == 0 {
		goto c
	}
	mx = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(mx, float64(1.232595164407831e-32))
	goto c
cD:
	g6 = 1
	m.StepsLeft = b - 1
	kU = Fn292(m, g6)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 57671680
	by = kU
	ha = -1075
	bz = g6
	hb = 0
	goto cG
cE:
	dx = g7
	goto cF
cH:
	m.StepsLeft = b - 1
	k3 = Fn293(m, dz, aR-1)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	bA = by
	aj = k3
	goto Y
cI:
	bB = aT
	goto cJ
cK:
	he = bB
	goto cL
cM:
	hg = aS
	goto cN
cO:
	m.StepsLeft = b - 1
	lb = Fn296(m, bA, hh)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	t = lb
	goto cP
cQ:
	m.StepsLeft = b - 1
	ld = Fn296(m, aj, hi)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	k = ld
	goto cR
ep:
	if aU == 0 {
		goto eq
	}
	hL = aU
	hM = t
er:
	hN = 0
	if hN < I {
		goto es
	}
	dO = hN
et:
	dP = hL
	U = hM
	aV = 0
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO == aV {
		goto ev
	}
	lu = int32(*(*int8)(unsafe.Add(a, uint32(aV+D))))
	hO = lu - dP - 48
	if hO != 0 {
		L = hO
		A = U
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if lv != 0 {
		goto ap
	}
	lw = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if lw != 1 {
		goto ap
	}
	L = base.B2i32(aV+1 < E)
	A = U
h:
	if A != 0 {
		goto ew
	}
aq:
	if k != 0 {
		goto ex
	}
ar:
	i3 = float64(0)
	if base.F64_eq(i2, i3) != 0 {
		goto ey
	}
	if L < 0 {
		goto ez
	}
	if L != 0 {
		goto eA
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b8 = int32(uint32(io)>>20)&2047 - o
	if b8 <= 0 {
		goto eB
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if lV&1 == 0 {
		goto f
	}
as:
	if bz != 0 {
		goto at
	}
eC:
	iq = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	ed = base.F64_reinterpret_i64(base.I64_extend_i32_u(iq&2146435072-54525952) << 32)
	lW = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if lW == 0 {
		ee = ed
		goto au
	}
	ir = int32(uint32(iq)>>20) & 2047
	if 106 < uint32(ir) {
		ee = ed
		goto au
	}
	ee = base.F64_mul(ed, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-ir<<20)<<32))
au:
	mu = *(*float64)(unsafe.Add(a, uint32(c)+56))
	eh = base.F64_add(ee, mu)
av:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eh
f:
	iu = 0
	lY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iv = 2146435072
	iw = lY & iv
	if iw == iv {
		aW = e
		aX = iu
		aY = h
		aZ = j
		a0 = i
		goto g
	}
	if iw != 0 {
		goto v
	}
	mw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(mw, float64(0)) != 0 {
		b9 = e
		ca = iu
		cb = h
		cc = j
		cd = i
		goto s
	}
	goto v
i:
	goto ep
w:
	m.StepsLeft = b - 1
	lj = Fn298(m, t, k)
	a = m.M
	b = m.StepsLeft
	if lj < 0 {
		aU = dD
		goto i
	}
	bH = hq
	dF = dB
	jo = 0
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = int64(*(*uint32)(unsafe.Add(a, uint32(bH))))
	mC = int64(*(*uint32)(unsafe.Add(a, uint32(dF))))
	jp = mB - (jo + mC)
	*(*uint32)(unsafe.Add(a, uint32(bH))) = uint32(jp)
	ht = 4
	hu = dF + ht
	if uint32(hu) <= uint32(dC) {
		bH = bH + ht
		dF = hu
		jo = int64(uint64(jp)>>32) & 1
		goto eD
	}
	hv = dD + 1
	hw = bG<<2 + 20
	lk = *(*int32)(unsafe.Add(a, uint32(t+hw)))
	if lk != 0 {
		aU = hv
		goto i
	}
	bI = hw
	dG = bG
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI < 25 {
		goto aw
	}
	ll = *(*int32)(unsafe.Add(a, uint32(t+bI-4)))
	if ll != 0 {
		goto aw
	}
	bI = bI - 4
	dG = dG - 1
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bE
	bG = bE
	goto w
Z:
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dG
	aU = hv
	goto i
aw:
	goto eG
eq:
	m.StepsLeft = b - 1
	w = Fn290(m, t, 10, 0)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	jq = 0
	hx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ln < hx {
		bQ = 0
		goto k
	}
	hy = 1
	bJ = hx - hy
	hz = bJ << 2
	dH = 20
	hA = hz + dH
	hB = w + hA
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	dI = k + dH
	dJ = dI + hz
	lo = *(*int32)(unsafe.Add(a, uint32(dJ)))
	hD = lo + hy
	dK = base.I32_div_u_s(hC, hD)
	hE = w + dH
	if uint32(hC) < uint32(hD) {
		bN = bJ
		goto B
	}
	bK = hE
	dL = dI
	jr = jq
	js = jq
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(dL))))
	jt = mE*base.I64_extend_i32_u(dK) + js
	ju = mD - (jr + jt&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bK))) = uint32(ju)
	hF = 4
	jv = 32
	hG = dL + hF
	if uint32(hG) <= uint32(dJ) {
		bK = bK + hF
		dL = hG
		jr = int64(uint64(ju)>>(uint(jv)%64)) & 1
		js = int64(uint64(jt) >> (uint(jv) % 64))
		goto eH
	}
	lp = *(*int32)(unsafe.Add(a, uint32(hB)))
	if lp != 0 {
		bN = bJ
		goto B
	}
	bL = bJ
	bM = hA
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM < 25 {
		goto ax
	}
	lq = *(*int32)(unsafe.Add(a, uint32(w+bM-4)))
	if lq != 0 {
		goto ax
	}
	bL = bL - 1
	bM = bM - 4
	goto eI
eJ:
	hL = bQ
	hM = w
	goto er
k:
	goto eJ
B:
	m.StepsLeft = b - 1
	lr = Fn298(m, w, k)
	a = m.M
	b = m.StepsLeft
	if lr < 0 {
		bQ = dK
		goto k
	}
	bO = hE
	dM = dI
	jw = 0
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(bO))))
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(dM))))
	jx = mF - (jw + mG)
	*(*uint32)(unsafe.Add(a, uint32(bO))) = uint32(jx)
	hH = 4
	hI = dM + hH
	if uint32(hI) <= uint32(dJ) {
		bO = bO + hH
		dM = hI
		jw = int64(uint64(jx)>>32) & 1
		goto eK
	}
	hJ = dK + 1
	hK = bN<<2 + 20
	ls = *(*int32)(unsafe.Add(a, uint32(w+hK)))
	if ls != 0 {
		bQ = hJ
		goto k
	}
	bP = hK
	dN = bN
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP < 25 {
		goto ay
	}
	lt = *(*int32)(unsafe.Add(a, uint32(w+bP-4)))
	if lt != 0 {
		goto ay
	}
	bP = bP - 4
	dN = dN - 1
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bL
	bN = bL
	goto B
ax:
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = dN
	bQ = hJ
	goto k
ay:
	goto eN
es:
	dO = I
	goto et
ev:
	bZ = dO
	dX = dP
	y = U
	dY = D + az
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= bZ {
		goto eP
	}
	lF = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	h3 = lF - dX - 48
	if h3 != 0 {
		L = h3
		A = y
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if lG == 0 {
		goto eQ
	}
eR:
	h4 = 1
	m.StepsLeft = b - 1
	z = Fn290(m, y, 10, 0)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	jG = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	lJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if lJ < h5 {
		b7 = 0
		goto l
	}
	h6 = 1
	b0 = h5 - h6
	h7 = b0 << 2
	dZ = 20
	h8 = h7 + dZ
	h9 = z + h8
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	d0 = k + dZ
	d1 = d0 + h7
	lK = *(*int32)(unsafe.Add(a, uint32(d1)))
	ib = lK + h6
	d2 = base.I32_div_u_s(ia, ib)
	ic = z + dZ
	if uint32(ia) < uint32(ib) {
		b4 = b0
		goto C
	}
	b1 = ic
	d3 = d0
	jH = jG
	jI = jG
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = int64(*(*uint32)(unsafe.Add(a, uint32(b1))))
	mM = int64(*(*uint32)(unsafe.Add(a, uint32(d3))))
	jJ = mM*base.I64_extend_i32_u(d2) + jI
	jK = mL - (jH + jJ&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(b1))) = uint32(jK)
	id = 4
	jL = 32
	ie = d3 + id
	if uint32(ie) <= uint32(d1) {
		b1 = b1 + id
		d3 = ie
		jH = int64(uint64(jK)>>(uint(jL)%64)) & 1
		jI = int64(uint64(jJ) >> (uint(jL) % 64))
		goto eS
	}
	lL = *(*int32)(unsafe.Add(a, uint32(h9)))
	if lL != 0 {
		b4 = b0
		goto C
	}
	b2 = b0
	b3 = h8
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 < 25 {
		goto az
	}
	lM = *(*int32)(unsafe.Add(a, uint32(z+b3-4)))
	if lM != 0 {
		goto az
	}
	b2 = b2 - 1
	b3 = b3 - 4
	goto eT
ap:
	m.StepsLeft = b - 1
	x = Fn290(m, U, 10, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	jy = 0
	hP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ly = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ly < hP {
		bY = 0
		goto m
	}
	hQ = 1
	bR = hP - hQ
	hR = bR << 2
	dQ = 20
	hS = hR + dQ
	hT = x + hS
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dR = k + dQ
	dS = dR + hR
	lz = *(*int32)(unsafe.Add(a, uint32(dS)))
	hV = lz + hQ
	dT = base.I32_div_u_s(hU, hV)
	hW = x + dQ
	if uint32(hU) < uint32(hV) {
		bV = bR
		goto D
	}
	bS = hW
	dU = dR
	jz = jy
	jA = jy
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(dU))))
	jB = mI*base.I64_extend_i32_u(dT) + jA
	jC = mH - (jz + jB&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bS))) = uint32(jC)
	hX = 4
	jD = 32
	hY = dU + hX
	if uint32(hY) <= uint32(dS) {
		bS = bS + hX
		dU = hY
		jz = int64(uint64(jC)>>(uint(jD)%64)) & 1
		jA = int64(uint64(jB) >> (uint(jD) % 64))
		goto eU
	}
	lA = *(*int32)(unsafe.Add(a, uint32(hT)))
	if lA != 0 {
		bV = bR
		goto D
	}
	bT = bR
	bU = hS
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU < 25 {
		goto aA
	}
	lB = *(*int32)(unsafe.Add(a, uint32(x+bU-4)))
	if lB != 0 {
		goto aA
	}
	bT = bT - 1
	bU = bU - 4
	goto eV
eW:
	dP = bY
	U = x
	aV = aV + 1
	goto eu
m:
	goto eW
D:
	m.StepsLeft = b - 1
	lC = Fn298(m, x, k)
	a = m.M
	b = m.StepsLeft
	if lC < 0 {
		bY = dT
		goto m
	}
	bW = hW
	dV = dR
	jE = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	mK = int64(*(*uint32)(unsafe.Add(a, uint32(dV))))
	jF = mJ - (jE + mK)
	*(*uint32)(unsafe.Add(a, uint32(bW))) = uint32(jF)
	hZ = 4
	h0 = dV + hZ
	if uint32(h0) <= uint32(dS) {
		bW = bW + hZ
		dV = h0
		jE = int64(uint64(jF)>>32) & 1
		goto eX
	}
	h1 = dT + 1
	h2 = bV<<2 + 20
	lD = *(*int32)(unsafe.Add(a, uint32(x+h2)))
	if lD != 0 {
		bY = h1
		goto m
	}
	bX = h2
	dW = bV
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX < 25 {
		goto aB
	}
	lE = *(*int32)(unsafe.Add(a, uint32(x+bX-4)))
	if lE != 0 {
		goto aB
	}
	bX = bX - 4
	dW = dW - 1
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bT
	bV = bT
	goto D
aA:
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dW
	bY = h1
	goto m
aB:
	goto e0
eP:
	if 0 < dX {
		goto aC
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if lQ != 0 {
		goto aC
	}
	lR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if lR < 2 {
		L = 0
		A = y
		goto h
	}
aC:
	L = -1
	A = y
	goto h
e1:
	L = base.B2i32(bZ+1 < E)
	A = y
	goto h
eQ:
	lH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if lH == 1 {
		goto e1
	}
	goto eR
e2:
	bZ = bZ + h4
	dX = b7
	y = z
	dY = dY + h4
	goto eO
l:
	goto e2
C:
	m.StepsLeft = b - 1
	lN = Fn298(m, z, k)
	a = m.M
	b = m.StepsLeft
	if lN < 0 {
		b7 = d2
		goto l
	}
	b5 = ic
	d4 = d0
	jM = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	mO = int64(*(*uint32)(unsafe.Add(a, uint32(d4))))
	jN = mN - (jM + mO)
	*(*uint32)(unsafe.Add(a, uint32(b5))) = uint32(jN)
	ig = 4
	ih = d4 + ig
	if uint32(ih) <= uint32(d1) {
		b5 = b5 + ig
		d4 = ih
		jM = int64(uint64(jN)>>32) & 1
		goto e3
	}
	ii = d2 + 1
	ij = b4<<2 + 20
	lO = *(*int32)(unsafe.Add(a, uint32(z+ij)))
	if lO != 0 {
		b7 = ii
		goto l
	}
	b6 = ij
	d5 = b4
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 < 25 {
		goto aD
	}
	lP = *(*int32)(unsafe.Add(a, uint32(z+b6-4)))
	if lP != 0 {
		goto aD
	}
	b6 = b6 - 4
	d5 = d5 - 1
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = b2
	b4 = b2
	goto C
az:
	goto e5
e6:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d5
	b7 = ii
	goto l
aD:
	goto e6
ew:
	ik = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if !(8 <= ik) {
		il = ik << 2
		lS = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(A))) = lS
		*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[2]))) = A
		goto aq
	}
	m.StepsLeft = b - 1
	Fn10608(m, A)
	a = m.M
	b = m.StepsLeft
	goto aq
ex:
	im = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(8 <= im) {
		in = im << 2
		lT = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(k))) = lT
		*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[2]))) = k
		goto ar
	}
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto ar
ey:
	if 0 < L {
		goto f
	}
	eh = i3
	goto av
at:
	mv = *(*float64)(unsafe.Add(a, uint32(c)+56))
	is = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	ef = base.F64_reinterpret_i64(base.I64_extend_i32_u(is&2146435072-54525952) << 32)
	lX = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if lX == 0 {
		eg = ef
		goto aE
	}
	it = int32(uint32(is)>>20) & 2047
	if 106 < uint32(it) {
		eg = ef
		goto aE
	}
	eg = base.F64_mul(ef, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-it<<20)<<32))
aE:
	eh = base.F64_sub(mv, eg)
	goto av
ez:
	if bz == 0 {
		goto f
	}
	goto at
eA:
	if bz != 0 {
		goto f
	}
	goto eC
eB:
	if -30 <= b8 {
		goto e7
	}
	if int32(uint32(io)>>(uint(-31-b8)%32))&1 != 0 {
		goto as
	}
	goto f
e7:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ip = 1
	if int32(uint32(lU)>>(uint(ip-b8)%32))&ip == 0 {
		goto f
	}
	goto as
bS:
	ix = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if !(8 <= ix) {
		iy = ix << 2
		lZ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(al))) = lZ
		*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[2]))) = al
		goto O
	}
	m.StepsLeft = b - 1
	Fn10608(m, al)
	a = m.M
	b = m.StepsLeft
	goto O
bT:
	iz = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if !(8 <= iz) {
		iA = iz << 2
		l2 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(an))) = l2
		*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[2]))) = an
		goto P
	}
	m.StepsLeft = b - 1
	Fn10608(m, an)
	a = m.M
	b = m.StepsLeft
	goto P
bU:
	iB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if !(8 <= iB) {
		iC = iB << 2
		l3 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(ak))) = l3
		*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[2]))) = ak
		goto Q
	}
	m.StepsLeft = b - 1
	Fn10608(m, ak)
	a = m.M
	b = m.StepsLeft
	goto Q
bV:
	iD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if !(8 <= iD) {
		iE = iD << 2
		l4 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(V))) = l4
		*(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[2]))) = V
		goto R
	}
	m.StepsLeft = b - 1
	Fn10608(m, V)
	a = m.M
	b = m.StepsLeft
	goto R
bW:
	iF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if !(8 <= iF) {
		iG = iF << 2
		l5 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(am))) = l5
		*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[2]))) = am
		goto S
	}
	m.StepsLeft = b - 1
	Fn10608(m, am)
	a = m.M
	b = m.StepsLeft
	goto S
aK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ce
	goto aL
aM:
	i5 = base.F64_neg(i4)
	goto aN
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, he, hf, hg, hh, hi, hj, b9, hk, ca, cb, hl, c, hm, s, cc int32
	var hn, cd, ho, aj, hp, hq, hr, hs, ce, cf, ht, hu, Z, z, hv, hw int32
	var hx, p, hy, a7, hz, cg, ch, ci, cj, hA, ck, hB, hC, cl, a8, hD int32
	var S, T, cm, hE, a9, cn, co, hF, cp, hG, cq, cr, ak, al, cs, ba int32
	var ct, hH, hI, hJ, cu, cv, hK, bb, hL, hM, cw, hN, cx, hO, hP, am int32
	var hQ, cy, hR, hS, hT, hU, hV, hW, cz, hX, cA, hY, hZ, bc, cB, f int32
	var h0, h1, h2, cC, h3, cD, h4, h5, h6, cE, h7, cF, h8, h9, ia, cG int32
	var an, ib, cH, ic, id, ie, ig, ih, ii, cI, ij, cJ, ik, il, cK, cL int32
	var im, in, io, ip, iq, ir, cM, is, cN, it, iu, iv, cO, iw, cP, ix int32
	var iy, iz, cQ, cR, iA, iB, iC, cS, cT, cU, bd, iD, iE, cV, iF, cW int32
	var iG, iH, be, iI, cX, iJ, iK, iL, ao, iM, ap, iN, cY, cZ, c0, iO int32
	var iP, aq, iQ, iR, iS, c1, iT, iU, ar, iV, iW, c2, c3, iX, as, iY int32
	var iZ, at, c4, i0, c5, i1, i2, i3, i4, i5, i6, i7, i8, c6, i9, c7 int32
	var ja, jb, jc, jd, c8, je, c9, jf, da, jg, jh, au, ji, db, jj, dc int32
	var jk, jl, dd, jm, jn, jo, de, bf, jp, jq, jr, js, df, jt, ju, dg int32
	var jv, aa, jw, jx, jy, dh, jz, jA, jB, jC, jD, bg, I, jE, di, jF int32
	var jG, jH, jI, bh, jJ, jK, jL, jM, dj, jN, jO, jP, jQ, jR, jS, bi int32
	var jT, jU, jV, jW, dk, jX, jY, dl, jZ, j0, j1, j2, dm, j3, j4, dn int32
	var j5, j6, j7, do, av, dp, j8, j9, ka, kb, kc, kd, ke, kf, kg, dq int32
	var kh, dr, ki, kj, kk, kl, ds, km, dt, kn, du, ko, kp, aw, kq, dv int32
	var kr, dw, ks, kt, dx, ku, kv, kw, kx, ky, dy, kz, kA, kB, dz, kC int32
	var dA, kD, kE, dB, kF, kG, kH, kI, dC, kJ, dD, kK, kL, dE, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, dF, kU, dG, kV, kW, dH, dI, kX, kY, kZ int32
	var bj, k0, k1, dJ, k2, dK, k3, k4, dL, k5, k6, k7, bk, k8, k9, dM int32
	var la, dN, lb, lc, ld, le, lf, ax, lg, ay, lh, li, lj, lk, ll, dO int32
	var dP, lm, dQ, ln, lo, lp, bl, lq, lr, x, bm, dR, ls, lt, az, dS int32
	var lu, dT, lv, lw, lx, ly, lz, dU, lA, dV, lB, dW, lC, dX, lD, lE int32
	var lF, dY, dZ, lG, d0, lH, lI, lJ, lK, lL, lM, d1, lN, d2, lO, lP int32
	var lQ, d3, d4, lR, d5, lS, lT, d6, lU, lV, lW, d7, lX, lY, lZ, l5 int32
	var d8, l6, d9, l7, l8, l9, ea, ma, eb, ec, mb, mc, ed, md, q, me int32
	var mf, mg, mh, ee, mi, mj, ef, mk, ml, mm, mn, eg, mo, eh, mp, mq int32
	var mr, ms, mt, mu, ei, mv, ej, mw, mx, my, ek, mz, el, mA, mB, mC int32
	var mD, mE, em, mF, en, mG, mH, mI, eo, mJ, ep, mK, mL, eq, mM, mN int32
	var er, mO, mP, es, mQ, et, mR, mS, mT, eu, mU, ev, mV, mW, mX, aA int32
	var mY, mZ, m0, ew, m1, ex, m2, m3, m4, ey, m5, ez, m6, m7, bn, m8 int32
	var eA, m9, na, eB, nb, eC, nc, nd, aB, ne, eD, nf, eE, ng, nh, ni int32
	var nj, nk, v, nl, nm, eF, w, aC, bo, bp, nn, no, bq, np, aD, eG int32
	var nq, nr, ns, eH, eI, br, eJ, eK, nt, aE, eL, nu, aF, eM, nv, nw int32
	var nx, r, ny, bs, nz, nA, bt, nB, aG, eN, nC, nD, y, nE, eO, nF int32
	var eP, eQ, eR, aH, ab, eS, nG, eT, nH, nI, eU, nJ, nK, nL, eV, nM int32
	var nN, l, eW, nO, nP, eX, nQ, nR, nS, nT, nU, nV, nW, nX, eY, nY int32
	var bu, eZ, g, A, aI, nZ, n0, e0, n1, n2, n3, e1, n4, n5, e2, e3 int32
	var e4, bv, n6, bw, n7, n8, U, e5, aJ, V, bx, j, n9, aK, e6, oa int32
	var e7, e8, ob, e9, oc, fa, od, by, aL, fb, aM, fc, oe, of, og, aN int32
	var oh, oi, oj, ok, ol, fd, om, fe, ff, fg, on, fh, oo, op, oq, or int32
	var os, bz, bA, aO, fi, ot, ou, fj, ov, fk, fl, ow, B, bB, ox, oy int32
	var oz, fm, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN int32
	var C, oO, oP, J, oQ, oR, fn, oS, oT, oU, oV, oW, fo, oX, oY, oZ int32
	var fp, o0, o1, o2, D, bC, o3, o4, o5, fq, o6, o7, o8, o9, pa, pb int32
	var pc, pd, pe, pf, pg, ph, pi, fr, ac, ad, bD, pj, fs, pk, pl, pm int32
	var pn, E, ft, po, ae, pp, bE, bF, pq, bG, aP, pr, ps, pt, pu, aQ int32
	var fu, pv, pw, px, py, pz, pA, pB, pC, pD, fv, pE, pF, fw, pG, fx int32
	var pH, aR, pI, pJ, af, pK, pL, fy, K, bH, aS, bI, pM, pN, pO, pP int32
	var bJ, bK, pQ, pR, fz, pS, pT, fA, pU, fB, pV, bL, pW, pX, bM, bN int32
	var pY, pZ, p0, p1, fC, p2, p3, p4, p5, p6, L, p7, p8, p9, fD, qa int32
	var qb, fE, qc, fF, qd, qe, qf, qg, qh, qi, qj, qk, ql, fG, qm, fH int32
	var fI, qn, aT, qo, fJ, qp, fK, qq, fL, qr, qs, aU, qt, fM, fN, fO int32
	var qu, qv, aV, qw, fP, qx, fQ, qy, qz, qA, ag, qB, qC, qD, qE, fR int32
	var qF, qG, fS, qH, fT, qI, qJ, fU, qK, qL, qM, qN, qO, fV, qP, fW int32
	var qQ, qR, bO, qS, t, F, h, aW, fX, fY, fZ, f0, bP, aX, e, u int32
	var qT, qU, bQ, qV, qW, f1, qX, qY, qZ, q0, q1, q2, q3, q4, q5, f2 int32
	var q6, q7, q8, q9, ra, rb, rc, rd, f3, re, rf, rg, rh, ri, rj, f4 int32
	var rk, rl, rm, rn, ro, rp, W, G, f5, f6, f7, f8, rq, f9, rr, ga int32
	var rs, gb, N, rt, ru, rv, O, rw, gc, gd, ge, rx, bR, gf, ry, aY int32
	var rz, rA, ah, gg, rB, rC, bS, bT, rD, gh, rE, rF, gi, rG, rH, aZ int32
	var gj, gk, rI, gl, bU, rJ, rK, rL, rM, gm, a0, rN, rO, gn, k, P int32
	var rP, rQ, H, bV, bW, rR, a1, gp, ai, rS, bX, bY, gq, gr, X, a2 int32
	var rT, rU, gs, Y, rV, rW, rX, rY, rZ, gt, r0, gu, r1, n, gv, r2 int32
	var r3, bZ, b0, r4, gw, b1, gx, a3, a4, r5, gy, r6, r7, gz, b2, gA int32
	var b3, b4, gB, r8, r9, sa, sb, sc, sd, gC, Q, se, sf, b5, sg, gD int32
	var sh, gE, gF, a5, si, sj, b6, gG, sk, sl, sm, sn, gH, so, sp, sq int32
	var sr, ss, st, i, gI, gJ, gK, su, b7, gL, sv, a6, sw, sx, gM, sy int32
	var gN, sz, sA, sB, gO, sC, gP, sD, sE, sF, gQ, sG, sH, gR, sI, gS int32
	var sJ, sK, sL, gT, sM, gU, sN, sO, sP, gV, gW, sQ, gX, sR, sS, gY int32
	var gZ, sT, sU, g0, sV, g1, sW, sX, sY, g2, g3, sZ, g4, s0, s1, g5 int32
	var s2, g6, s3, s4, g7, s5, s6, g8, s7, g9, s8, s9, ta, d int32
	var tb, tc, td, te, tf, tg, th, ti, tj, tk int64
	var tl, ha, hb, R, hc, b8, hd float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = he, hh, h0, in, ip, lv, oi, ow, oB, oD, oH, oJ, o2, o7, o9, pd
	_, _, _, _, _ = pf, pC, qg, qj, r2
	o = 0
	if l2 != 0 {
		goto aN
	}
	ca = o
	cb = o
aO:
	hl = m.G0
	c = hl - 80
	m.G0 = c
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(hm)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch s - 512 {
	case 0:
		goto aP
	case 1, 2:
		goto aQ
	case 3, 6, 7, 8, 14, 16, 17:
		goto I
	case 4:
		goto J
	case 5:
		goto aR
	case 9:
		goto aS
	case 10, 11:
		goto aT
	case 12:
		goto aU
	case 13:
		goto aV
	case 15:
		goto aW
	case 18:
		goto aX
	default:
	}
	switch s + -64 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	switch s - 259 {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
	}
	switch s - 770 {
	case 0:
		goto J
	case 1:
		goto a4
	default:
	}
	if s == 2 {
		goto a5
	}
	if s == 129 {
		goto a6
	}
	if s == 269 {
		goto a7
	}
	if s == 275 {
		goto a8
	}
	if s != 1028 {
		goto I
	}
	cc = -1
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if hn != 0 {
		d = cc
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ce
	if cd != 0 {
		goto a9
	}
	Z = ce
ba:
	m.StepsLeft = b - 1
	z = Fn3210(m, hs)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	p = Fn4978(m, (hw-int32(uint32(hx^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a7 = p + 8
	m.StepsLeft = b - 1
	Fn4356(m, a7, z)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if ch == cg {
		goto K
	}
	ci = p + 40
	cj = ch << 4
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+19)))
	if hA&2 == 0 {
		goto L
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)+176))
	if ck == 0 {
		goto L
	}
	hB = *(*int32)(unsafe.Add(a, _consts[4]))
	hC = *(*int32)(unsafe.Add(a, uint32(hB+ck)))
	cl = hC
bb:
	a8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if hD != 1 {
		goto bc
	}
	ak = a8
	al = ci
	cs = cj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(al))) = tc
	ba = 16
	ct = cs - ba
	if ct != 0 {
		ak = ak + ba
		al = al + ba
		cs = ct
		goto bd
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	*(*int32)(unsafe.Add(a, uint32(p))) = hq
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = aj
	hH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = hH | 16
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if hI&64 == 0 {
		goto be
	}
	cu = 6
bf:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = cu
	if Z != 0 {
		goto bg
	}
bh:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if hM == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hN = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = hN - 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if cx != 0 {
		goto d
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, hO)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
d:
	d = 0
b:
	m.G0 = c + 80
	if l2 != 0 {
		goto bi
	}
bj:
	m.StepsLeft = b
	return d
aN:
	he = 12717156
	hf = *(*int32)(unsafe.Add(a, _consts[5]))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[5])) = hg
	hh = 12717160
	hi = *(*int32)(unsafe.Add(a, _consts[6]))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if hj&65534 == 64 {
		goto bk
	}
	b9 = 4
bl:
	hk = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	*(*int32)(unsafe.Add(a, _consts[6])) = hk
	ca = hf
	cb = hi
	goto aO
bk:
	b9 = 20
	goto bl
f:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if s6 == 0 {
		goto M
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s7 = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = s7 - 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	if g9 != 0 {
		goto M
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, s8)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
M:
	ta = *(*int32)(unsafe.Add(a, _consts[7]))
	if ta != 0 {
		d = dd
		goto b
	}
	goto d
k:
	m.StepsLeft = b - 1
	g5 = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g5
	m.StepsLeft = b - 1
	g6 = Fn4550(m, g5, 0, c+56)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+9)))
	if s4 == 0 {
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	s5 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = s5 + 1
	goto f
c:
	d = -1
	goto b
N:
	gZ = 0
	m.StepsLeft = b - 1
	Fn4470(m, gZ, gY, gZ)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if sU == 0 {
		goto O
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sV = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = sV - 1
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	if g1 != 0 {
		goto O
	}
	sW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, sW)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
O:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if sY == 0 {
		goto c
	}
	g2 = -1
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	sZ = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(g3))) = g4
	if g4 != 0 {
		d = g2
		goto b
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4646(m, s0)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	d = g2
	goto b
P:
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if sH == 0 {
		goto Q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sI = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = sI - 1
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	if gS != 0 {
		goto Q
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, sJ)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
Q:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if sL == 0 {
		goto R
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sM = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = sM - 1
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if gU != 0 {
		goto R
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, sN)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
R:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if sP == 0 {
		goto c
	}
	gV = -1
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	sQ = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = sQ - 1
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	if gX != 0 {
		d = gV
		goto b
	}
	sR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4646(m, sR)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	d = gV
	goto b
aP:
	qA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if qA != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8529462, 0)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	p5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+8))
	L = -1
	p7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	p8 = Fn597(m, c+40, p7, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if p8 != 0 {
		d = L
		goto b
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if fD != 6 {
		goto bn
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l2 != 0 {
		goto bo
	}
	fH = l4
	fI = s
bp:
	qn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	aT = Fn412(m, p6, qf, l2, qn)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if l2 != 0 {
		goto bq
	}
br:
	if aT == 0 {
		goto bs
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	qt = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qt
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	if fM&65280 == 0 {
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if fN&15 != 8 {
		goto bt
	}
	fO = 0
bu:
	if fO == 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn4651(m, l0)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
S:
	aV = 0
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if qw == aV {
		d = aV
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qx = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = qx - 1
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	if fQ != 0 {
		d = aV
		goto b
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, qy)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	d = aV
	goto b
aW:
	bD = -1
	pj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fs = Fn599(m, pj, l2)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if fs == 0 {
		d = bD
		goto b
	}
	m.StepsLeft = b - 1
	pl = Fn718(m, l0, fs)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	if pl != 0 {
		d = bD
		goto b
	}
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(pn)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(E)+8))
	po = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	if po != 0 {
		goto bw
	}
	af = ft << 4
	if 32769 <= uint32(af) {
		goto bx
	}
	fy = c - (af+15)&-16
	m.G0 = fy
	K = fy
by:
	bH = E + 12
	aS = 0
	bI = K
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(aS) < uint32(pM) {
		goto bA
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	pS = *(*int32)(unsafe.Add(a, uint32(fz)+20))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+64))
	m.StepsLeft = b - 1
	fA = m.T0[pT].(func(*base.Module, int32) int32)(m, fz)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if fA != 0 {
		goto bB
	}
bC:
	bM = K
	bN = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(pY) <= uint32(bN) {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn4647(m, bM)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	bM = bM + 16
	bN = bN + 1
	goto bD
J:
	v = -1
	nl = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if nl != 0 {
		d = v
		goto b
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nm != 516 {
		goto bF
	}
	eF = 12
bG:
	w = *(*int32)(unsafe.Add(a, uint32(eF+l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if s == 516 {
		goto bH
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	r = Fn599(m, nx, l2)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if r == 0 {
		d = v
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bs&1 != 0 {
		goto bI
	}
	bt = bs
bJ:
	if bt != 0 {
		g = bt
		A = r
		goto i
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(nB)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(r)+260))
	if eN != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	y = Fn4502(m, r+44, aG)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if y != 0 {
		goto bL
	}
	nL = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if nL != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn3257(m, r, aG)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	d = v
	goto b
a0:
	ni = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if ni != 0 {
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn193(m, l0, nj, l2, l2, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	d = o
	goto b
aQ:
	q = -1
	me = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	mf = Fn597(m, c+56, me, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf != 0 {
		d = q
		goto b
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if mh == 1 {
		goto bN
	}
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mi != 514 {
		goto T
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if mj != 1 {
		goto T
	}
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ef
	goto d
I:
	ed = 0
	m.StepsLeft = b - 1
	Fn4470(m, ed, 8493273, ed)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto c
a6:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ld == 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	le = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = le
	ax = o
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(lg) <= uint32(ax) {
		d = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1+12+ax<<2)))
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if lh == 258 {
		goto bQ
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if dX != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
bS:
	lJ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lK = Fn597(m, c+40, lJ, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK != 0 {
		goto bT
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if lU == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	lY = Fn737(m, d6, c+56, c+40)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if lY == -1 {
		goto P
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if l5 == 0 {
		goto U
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l6 = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = l6 - 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	if d9 != 0 {
		goto U
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, l7)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
U:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if l9 == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ma = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = ma - 1
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	if eb != 0 {
		goto l
	}
	ec = c + 40
bV:
	mb = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.StepsLeft = b - 1
	Fn4646(m, mb)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
l:
	ax = ax + 1
	goto bP
a2:
	dL = c + 40
	k5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	k6 = Fn597(m, dL, k5, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	m.StepsLeft = b - 1
	bk = Fn4677(m, l0, c+56, dL)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if k9 == 0 {
		d = bk
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	la = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = la - 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		d = bk
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, lb)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	d = bk
	goto b
a1:
	dI = c + 40
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	kY = Fn597(m, dI, kX, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if kY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	m.StepsLeft = b - 1
	bj = Fn4672(m, l0, c+56, dI)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if k1 == 0 {
		d = bj
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k2 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = k2 - 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		d = bj
		goto b
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, k3)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	d = bj
	goto b
aX:
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	kN = Fn597(m, c+56, kM, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		goto c
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if 2 <= uint32(kP) {
		goto bW
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	kR = Fn597(m, l0, kQ, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kT == 0 {
		goto V
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kU = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = kU - 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if dG != 0 {
		goto V
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, kV)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
V:
	if kR != 0 {
		goto bX
	}
	dH = 0
bY:
	d = dH
	goto b
a4:
	dx = c + 56
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	kv = Fn597(m, dx, ku, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	kx = Fn4685(m, dx)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if kx != 0 {
		goto bZ
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	kG = Fn597(m, l0, kF, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kI == 0 {
		goto W
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = kJ - 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	if dD != 0 {
		goto W
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, kK)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
W:
	if kG != 0 {
		goto b0
	}
	dE = 0
b1:
	d = dE
	goto b
aV:
	av = -1
	dp = c + 56
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j9 = Fn597(m, dp, j8, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if j9 != 0 {
		d = av
		goto b
	}
	m.StepsLeft = b - 1
	kb = Fn4685(m, dp)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb != 0 {
		goto b2
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ke = Fn597(m, c+40, kd, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	kk = Fn4685(m, c+40)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk != 0 {
		goto b4
	}
	ds = 2
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ds
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if km == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kn = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = kn - 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	if du != 0 {
		goto s
	}
	ko = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, ko)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
s:
	aw = 0
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kq == aw {
		d = aw
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = kr - 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	if dw != 0 {
		d = aw
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, ks)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	d = aw
	goto b
a3:
	dd = -1
	jm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	jn = Fn597(m, c+56, jm, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn != 0 {
		d = dd
		goto b
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if de == bf {
		goto b6
	}
	switch de - 5 {
	case 0:
		goto b7
	case 1:
		goto b8
	case 2:
		goto b9
	case 3:
		goto ca
	case 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto cb
	case 13:
		goto cc
	default:
	}
	m.StepsLeft = b - 1
	jq = Fn4660(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = jq
	goto f
aU:
	at = -1
	c4 = c + 56
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = c + 76
	m.StepsLeft = b - 1
	i1 = Fn597(m, c4, i0, l2, c5, l4)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 != 0 {
		d = at
		goto b
	}
	m.StepsLeft = b - 1
	i3 = Fn4685(m, c4)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
t:
	au = 0
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if ji == au {
		d = au
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jj = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = jj - 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	if dc != 0 {
		d = au
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, jk)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	d = au
	goto b
a8:
	if l2 == 0 {
		goto ce
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if iU == 1 {
		goto cf
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 0 {
		goto cg
	}
	as = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if iY&64 != 0 {
		goto ch
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto d
a5:
	if l2 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	iS = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = iS
	d = o
	goto b
aZ:
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	ao = Fn413(m, iK, l2, iL)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if ao != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto c
aY:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iI
	*(*int32)(unsafe.Add(a, uint32(l0))) = be
	if cX&65280 == 0 {
		d = o
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = iJ + 1
	d = o
	goto b
a7:
	cR = c + 56
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	iB = Fn597(m, cR, iA, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB != 0 {
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if cS == 14 {
		goto ck
	}
	cT = 0
cl:
	if cS == 13 {
		goto cm
	}
	cU = cT
cn:
	m.StepsLeft = b - 1
	bd = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, l0, cR)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if iE == 0 {
		d = bd
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iF = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = iF - 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cW != 0 {
		d = bd
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, iG)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	d = bd
	goto b
aT:
	an = -1
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cH = c + 76
	m.StepsLeft = b - 1
	ic = Fn597(m, c+56, ib, l2, cH, l4)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic != 0 {
		d = an
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ig = Fn597(m, c+40, ie, l2, cH, l4)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig != 0 {
		goto co
	}
	cK = c + 40
	cL = c + 56
	im = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if im == 522 {
		goto cp
	}
	m.StepsLeft = b - 1
	ip = Fn4715(m, l0, cK, cL)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
cq:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if ir == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	is = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = is - 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	if cN != 0 {
		goto X
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, it)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
X:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if iv == 0 {
		goto Y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iw = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = iw - 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cP != 0 {
		goto Y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, ix)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
Y:
	iz = *(*int32)(unsafe.Add(a, _consts[7]))
	if iz != 0 {
		goto cr
	}
	cQ = 0
cs:
	d = cQ
	goto b
aS:
	am = -1
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = c + 76
	m.StepsLeft = b - 1
	hR = Fn597(m, c+56, hQ, l2, cy, l4)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR != 0 {
		d = am
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	hU = Fn597(m, c+40, hT, l2, cy, l4)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if hU != 0 {
		goto ct
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch bc - 1 {
	case 0:
		cB = 51
		goto Z
	case 1:
		goto cu
	case 2:
		goto cv
	case 3:
		goto cw
	case 4:
		goto cx
	case 5:
		goto cy
	case 6:
		goto cz
	case 7:
		goto aa
	case 8:
		goto cA
	case 9:
		goto cB
	case 10:
		goto cC
	case 11:
		goto cD
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto cE
	case 14:
		goto cF
	case 15:
		goto cG
	case 16:
		goto cH
	case 17, 47:
		goto cI
	case 18:
		goto cJ
	case 19:
		goto cK
	case 20:
		goto cL
	default:
	}
	if bc == 53 {
		goto aa
	}
	if bc == 170 {
		goto cM
	}
cG:
	f = 52
e:
	m.StepsLeft = b - 1
	h0 = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+56, c+40)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if h2 == 0 {
		goto ab
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = h3 - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto ab
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, h4)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
ab:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if h6 == 0 {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = h7 - 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		goto ac
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, h8)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
ac:
	ia = *(*int32)(unsafe.Add(a, _consts[7]))
	if ia != 0 {
		goto cN
	}
	cG = 0
cO:
	d = cG
	goto b
a9:
	cf = c + 56
	m.StepsLeft = b - 1
	ht = Fn597(m, cf, cd, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht != 0 {
		d = cc
		goto b
	}
	Z = cf
	goto ba
a:
	m.StepsLeft = b
	return 0
L:
	cl = z + 32
	goto bb
bc:
	S = a8
	T = ci
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = 4
	hE = *(*int32)(unsafe.Add(a, uint32(S+cm)))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	cn = 8
	co = *(*int32)(unsafe.Add(a, uint32(S+cn)))
	*(*int32)(unsafe.Add(a, uint32(T+cn))) = co
	*(*int32)(unsafe.Add(a, uint32(T+cm))) = hE
	*(*int32)(unsafe.Add(a, uint32(T))) = a9
	if co&65280 != 0 {
		goto cQ
	}
cR:
	cp = 12
	hG = *(*int32)(unsafe.Add(a, uint32(S+cp)))
	*(*int32)(unsafe.Add(a, uint32(T+cp))) = hG
	cq = 16
	cr = S + cq
	if cr != a8+cj {
		S = cr
		T = T + cq
		goto cP
	}
	goto K
cQ:
	hF = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = hF + 1
	goto cR
be:
	hJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = hJ + 1
	cu = 262
	goto bf
bg:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = cv
	hK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = hK
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = bb
	if cv&65280 != 0 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = 0
	goto bh
cS:
	hL = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = hL + 1
	goto cT
ct:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if hW == 0 {
		d = am
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hX = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = hX - 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA != 0 {
		d = am
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, hY)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	d = am
	goto b
Z:
	f = cB
	goto e
cu:
	cB = 70
	goto Z
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	f = 69
	goto e
cC:
	f = 68
	goto e
cB:
	f = 67
	goto e
cA:
	f = 66
	goto e
cM:
	f = 65
	goto e
cL:
	f = 64
	goto e
cK:
	f = 63
	goto e
cJ:
	f = 62
	goto e
cI:
	f = 61
	goto e
cH:
	f = 60
	goto e
aa:
	f = 59
	goto e
cz:
	f = 58
	goto e
cy:
	f = 57
	goto e
cx:
	f = 56
	goto e
cw:
	f = 55
	goto e
cD:
	f = 54
	goto e
cv:
	f = 53
	goto e
cN:
	cG = -1
	goto cO
co:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if ii == 0 {
		d = an
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ij = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = ij - 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	if cJ != 0 {
		d = an
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, ik)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	d = an
	goto b
cp:
	m.StepsLeft = b - 1
	in = Fn4714(m, l0, cK, cL)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto cq
cr:
	cQ = -1
	goto cs
ck:
	cT = 50
	goto cl
cm:
	cU = 49
	goto cn
cj:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	iN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	if cY&65280 == 0 {
		d = o
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if cZ&15 != 8 {
		goto cU
	}
	c0 = 0
cV:
	if c0 == 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	Fn4651(m, l0)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	d = o
	goto b
cU:
	c0 = cZ & 128
	goto cV
cW:
	iO = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = iO + 1
	d = o
	goto b
ci:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if iQ&64 == 0 {
		iR = *(*int32)(unsafe.Add(a, uint32(aq)))
		*(*int32)(unsafe.Add(a, uint32(aq))) = iR + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto d
ce:
	c1 = 0
	m.StepsLeft = b - 1
	Fn4470(m, c1, 8533693, c1)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto c
cf:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if iV&64 == 0 {
		iW = *(*int32)(unsafe.Add(a, uint32(ar)))
		*(*int32)(unsafe.Add(a, uint32(ar))) = iW + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto d
cg:
	c3 = 0
	m.StepsLeft = b - 1
	Fn4470(m, c3, 8414602, c3)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto c
ch:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto d
cd:
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	i6 = Fn597(m, c+40, i5, l2, c5, l4)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i6 != 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	jc = Fn4685(m, c+40)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if jc != 0 {
		goto cY
	}
	c8 = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c8
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if je == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jf = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = jf - 1
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	if da != 0 {
		goto t
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, jg)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto t
cX:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if i8 == 0 {
		d = at
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = i9 - 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	if c7 != 0 {
		d = at
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, ja)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	d = at
	goto b
cY:
	c8 = 3
	goto cZ
b6:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jp
	td = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = td
	goto d
cc:
	m.StepsLeft = b - 1
	j6 = Fn4685(m, c+56)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 0 {
		goto c0
	}
	do = 2
c1:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = do
	goto f
cb:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	jO = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	jP = Fn4362(m, jO)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = jP
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	switch jR - 1 {
	case 0:
		goto f
	default:
	case 4:
		goto c2
	case 6:
		goto c3
	}
ad:
	m.StepsLeft = b - 1
	dl = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j0)+24)) = dl
	j1 = *(*int32)(unsafe.Add(a, _consts[10]))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	m.StepsLeft = b - 1
	dm = Fn4539(m, dl, j2, c+56)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+9)))
	if j4 == 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	j5 = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = j5 + 1
	goto f
b9:
	switch bf - 5 {
	case 0:
		goto c4
	case 1, 2:
		goto k
	case 3:
		goto c5
	default:
	}
	if bf != 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10397548
	goto f
b8:
	m.StepsLeft = b - 1
	df = Fn4671(m, c+56)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = df
	ju = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if ju&64 != 0 {
		goto c6
	}
	dg = 262
c7:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dg
	goto f
b7:
	m.StepsLeft = b - 1
	tl = Fn4670(m, c+56)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = tl
	goto f
c6:
	dg = 6
	goto c7
c5:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jw = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	jx = *(*int32)(unsafe.Add(a, _consts[11]))
	if jw == jx {
		goto k
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if jy != 0 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(dh)+100))
	if jz != 0 {
		goto q
	}
	jA = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if jA != 253 {
		goto q
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if jB&-1073741824 == 1073741824 {
		goto q
	}
	m.StepsLeft = b - 1
	jC = Fn4384(m, aa)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = jC
	goto f
c4:
	ha = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(ha, ha) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4663(m, 7)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto k
q:
	bg = 1
	m.StepsLeft = b - 1
	I = Fn4440(m, c+56, bg)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 10397548
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jF = *(*int32)(unsafe.Add(a, uint32(di)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+24))
	if jG != 0 {
		bh = bg
		goto ae
	}
	jH = *(*int32)(unsafe.Add(a, uint32(di)+20))
	if jH != 10388308 {
		bh = bg
		goto ae
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bh = int32(uint32(jI&32) >> 5)
ae:
	m.StepsLeft = b - 1
	jJ = Fn4594(m, I, bh)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if jL&64 != 0 {
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(I)))
	dj = jM - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = dj
	if dj != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4565(m, I)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto f
c2:
	hb = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(hb, hb) != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4663(m, 8)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto ad
c3:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bi = Fn4593(m, jS)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+4)))
	if jU&64 != 0 {
		goto c8
	}
	dk = bi
c9:
	jX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jX)+24)) = dk
	goto f
c8:
	m.StepsLeft = b - 1
	jV = Fn4533(m, bi)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	dk = jV
	goto c9
c0:
	do = 3
	goto c1
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto s
b3:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kg == 0 {
		d = av
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = kh - 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	if dr != 0 {
		d = av
		goto b
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, ki)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	d = av
	goto b
b4:
	ds = 3
	goto b5
bZ:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dy == 0 {
		goto da
	}
	m.StepsLeft = b - 1
	kz = Fn597(m, l0, dy, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if kB == 0 {
		goto af
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kC = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = kC - 1
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if dA != 0 {
		goto af
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, kD)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
af:
	if kz != 0 {
		goto db
	}
	dB = 0
dc:
	d = dB
	goto b
da:
	te = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = tf
	goto d
db:
	dB = -1
	goto dc
b0:
	dE = -1
	goto b1
bW:
	tg = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = th
	goto d
bX:
	dH = -1
	goto bY
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10397548
	goto d
bQ:
	li = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lj = Fn597(m, c+56, li, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj != 0 {
		goto dd
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if lp != 7 {
		goto de
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lq = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	lr = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	x = lr
	bm = lq
	dR = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm != 0 {
		goto dg
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if lz == 0 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lA = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = lA - 1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	if dV != 0 {
		goto l
	}
	ec = c + 56
	goto bV
dd:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ll == 0 {
		goto c
	}
	dO = -1
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	lm = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = lm - 1
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if dQ != 0 {
		d = dO
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4646(m, ln)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d = dO
	goto b
de:
	gY = 8493222
	goto N
u:
	x = dS
	bm = bm - 1
	dR = az
	goto df
ag:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if lB == 0 {
		goto u
	}
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	lC = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = lC + 1
	goto u
dg:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if ls&4 != 0 {
		goto dh
	}
	lt = *(*int32)(unsafe.Add(a, uint32(x)+20))
	az = lt
	dS = x + 24
di:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if lu == 0 {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	lx = Fn4551(m, dT, x)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto ag
	}
	gY = 8594365
	goto N
dh:
	az = dR
	dS = x + 16
	goto di
dj:
	m.StepsLeft = b - 1
	lv = Fn4537(m, dT, az, x)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto ag
bR:
	m.StepsLeft = b - 1
	lD = Fn597(m, c+56, dX, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD == 0 {
		goto bS
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if lF == 0 {
		goto c
	}
	dY = -1
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	lG = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = lG - 1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	if d0 != 0 {
		d = dY
		goto b
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4646(m, lH)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	d = dY
	goto b
bT:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if lM == 0 {
		goto ah
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lN = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = lN - 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d2 != 0 {
		goto ah
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, lO)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
ah:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if lQ == 0 {
		goto c
	}
	d3 = -1
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lR = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = lR - 1
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if d5 != 0 {
		d = d3
		goto b
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4646(m, lS)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	d = d3
	goto b
bU:
	m.StepsLeft = b - 1
	lV = Fn4551(m, d6, c+40)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 0 {
		goto l
	}
	d7 = 0
	m.StepsLeft = b - 1
	Fn4470(m, d7, 8594365, d7)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto P
bN:
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ee
	goto d
T:
	mk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ml = Fn597(m, c+40, mk, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml != 0 {
		goto dk
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if mr == 6 {
		goto ai
	}
	m.StepsLeft = b - 1
	ms = Fn4667(m, c+40)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if ms != 0 {
		goto ai
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mu == 0 {
		goto aj
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mv = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = mv - 1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	if ej != 0 {
		goto aj
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, mw)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
aj:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if my == 0 {
		d = q
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mz = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = mz - 1
	*(*int32)(unsafe.Add(a, uint32(ek))) = el
	if el != 0 {
		d = q
		goto b
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, mA)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	d = q
	goto b
dk:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mn == 0 {
		d = q
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mo = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = mo - 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	if eh != 0 {
		d = q
		goto b
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, mp)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	d = q
	goto b
ai:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if mC != 8 {
		goto dl
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mM = *(*int32)(unsafe.Add(a, uint32(eq)+16))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+19)))
	if mN&16 == 0 {
		goto dm
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	aA = Fn793(m, l2, eq, mX, 0, l0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[7]))
	if mZ != 0 {
		goto dn
	}
	if aA == l0 {
		goto ak
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aA)))
	m8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = m8
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	if eA&65280 == 0 {
		goto ak
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = m9 + 1
ak:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if na == 0 {
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	nb = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = nb - 1
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	if eC != 0 {
		goto al
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, nc)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
al:
	aB = 0
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if ne == aB {
		d = aB
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nf = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = nf - 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	if eE != 0 {
		d = aB
		goto b
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, ng)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	d = aB
	goto b
dl:
	m.StepsLeft = b - 1
	Fn665(m, c+56, c+40)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mE == 0 {
		goto am
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mF = *(*int32)(unsafe.Add(a, uint32(em)))
	en = mF - 1
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	if en != 0 {
		goto am
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, mG)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
am:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if mI == 0 {
		goto an
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = mJ - 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	if ep != 0 {
		goto an
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, mK)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
dm:
	er = 0
	m.StepsLeft = b - 1
	Fn4470(m, er, 8577392, er)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if mP == 0 {
		goto ao
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mQ = *(*int32)(unsafe.Add(a, uint32(es)))
	et = mQ - 1
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	if et != 0 {
		goto ao
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, mR)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
ao:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if mT == 0 {
		d = q
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mU = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = mU - 1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	if ev != 0 {
		d = q
		goto b
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, mV)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	d = q
	goto b
dn:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if m0 == 0 {
		goto ap
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = m1 - 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	if ex != 0 {
		goto ap
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, m2)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
ap:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if m4 == 0 {
		d = q
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m5 = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ez != 0 {
		d = q
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, m6)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	d = q
	goto b
bF:
	eF = 16
	goto bG
i:
	aI = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aI != 1 {
		goto aq
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(nZ)+2)))
	if n0 != 1 {
		goto aq
	}
	e0 = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn180(m, l0, g, n1, A, e0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	d = e0
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bu
	g = bu
	A = eZ
	goto i
bH:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bp&1 != 0 {
		goto do
	}
	bq = bp
dp:
	if bq != 0 {
		g = bq
		A = bo
		goto i
	}
	np = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(np)+8))
	m.StepsLeft = b - 1
	eG = Fn3280(m, aD)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if eG == 0 {
		goto dq
	}
	aF = eG
dr:
	eM = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if eM&1 == 0 {
		bu = aF
		eZ = bo
		goto ar
	}
	nv = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(nv+eM))) = aF
	g = aF
	A = bo
	goto i
do:
	nn = *(*int32)(unsafe.Add(a, _consts[4]))
	no = *(*int32)(unsafe.Add(a, uint32(nn+bp)))
	bq = no
	goto dp
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8701685, c+16)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	d = v
	goto b
dq:
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(nr)+2)))
	if ns == 0 {
		goto v
	}
	eH = aD + 16
	eI = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	br = eI
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 0 {
		goto dt
	}
	eJ = br - 1
	eK = eJ + eH
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if nt != 92 {
		br = eJ
		goto ds
	}
	aE = eK
du:
	if aE == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	eL = Fn3281(m, aE+1, eH+eI+(aE^-1))
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if eL == 0 {
		goto v
	}
	aF = eL
	goto dr
dt:
	aE = 0
	goto du
bI:
	nz = *(*int32)(unsafe.Add(a, _consts[4]))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+bs)))
	bt = nA
	goto bJ
r:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eW&16 == 0 {
		goto dv
	}
	if eW&64 != 0 {
		goto dw
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+16)))
	if nQ&2 != 0 {
		goto dx
	}
dy:
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(nV)+2)))
	if 3 < uint32(nW) {
		g = l
		A = r
		goto i
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if nX&1 == 0 {
		g = l
		A = r
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if eY&1 == 0 {
		bu = l
		eZ = r
		goto ar
	}
	nY = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(nY+eY))) = l
	g = l
	A = r
	goto i
bK:
	m.StepsLeft = b - 1
	nC = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, r, aG)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	l = nC
	goto r
bL:
	eO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eO&1 != 0 {
		l = y
		goto r
	}
	nF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if nF == l2 {
		l = y
		goto r
	}
	if eO&4 == 0 {
		goto dz
	}
dA:
	nI = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if nI != 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	Fn4426(m, y, aG, l2)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	d = v
	goto b
dz:
	eP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if eP != 0 {
		goto dC
	}
	eQ = y
dD:
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	aH = eR
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		goto dF
	}
	if l2 != aH {
		goto dG
	}
	eT = 1
dH:
	if eT != 0 {
		l = y
		goto r
	}
	goto dA
dC:
	eQ = eP
	goto dD
dG:
	nH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = nH
	goto dE
dF:
	ab = l2
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 0
	if base.B2i32(ab == eS)|base.B2i32(eR == ab) != 0 {
		eT = base.B2i32(ab != eS)
		goto dH
	}
	nG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ab = nG
	goto dI
dB:
	eU = 0
	m.StepsLeft = b - 1
	Fn4470(m, eU, 8442612, eU)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	d = v
	goto b
bM:
	eV = 0
	m.StepsLeft = b - 1
	Fn4470(m, eV, 8442612, eV)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	d = v
	goto b
dv:
	m.StepsLeft = b - 1
	Fn3258(m, l)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	d = v
	goto b
dw:
	m.StepsLeft = b - 1
	Fn4427(m, l)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	d = v
	goto b
dx:
	nR = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = nS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nR
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8420774, c+32)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, _consts[7]))
	if nU != 0 {
		d = v
		goto b
	}
	goto dy
aq:
	n3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e1 = aI + n3 + 3
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n4 != 1 {
		goto dJ
	}
	e4 = e1
dK:
	bv = e4 << 4
	n6 = *(*int32)(unsafe.Add(a, _consts[12]))
	bw = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(n6-bw) < uint32(bv) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bw + bv
	U = bw
	e5 = 0
dM:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = e5
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	aJ = 1
	V = o
	bx = aC + 12
	j = o
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(aJ-1) < uint32(n9) {
		goto dO
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if C == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+27)))
	if oO&8 != 0 {
		goto dP
	}
	J = 0
dQ:
	oQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fn = 0
	oS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	m.StepsLeft = b - 1
	Fn559(m, l0, l2, C+16, g, oQ, C+48, J, j, oR, w+4, fn, c+56, oS, oT&2|V, fn)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if j == 0 {
		goto w
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if oV&64 != 0 {
		goto w
	}
	oW = *(*int32)(unsafe.Add(a, uint32(j)))
	fo = oW - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4565(m, j)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
w:
	if J == 0 {
		goto x
	}
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if oY&64 != 0 {
		goto x
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(J)))
	fp = oZ - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = fp
	if fp != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4565(m, J)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
x:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+26)))
	if o1&4 != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = C
y:
	pi = *(*int32)(unsafe.Add(a, _consts[7]))
	if pi != 0 {
		goto dS
	}
	fr = 0
dT:
	d = fr
	goto b
dJ:
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(e2) < uint32(aI) {
		goto dU
	}
	e3 = aI
dV:
	e4 = n5 + e1 - e3
	goto dK
dU:
	e3 = e2
	goto dV
dL:
	m.StepsLeft = b - 1
	n7 = Fn3225(m, bv)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	U = n7
	e5 = 262144
	goto dM
m:
	aJ = aJ + 1
	V = ac
	bx = bx + 4
	j = ad
	goto dN
dO:
	aK = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aJ
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if e6 == 549 {
		goto dW
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	od = *(*int32)(unsafe.Add(a, uint32(fa)+28))
	by = aK
	aL = 0
	fb = e6
	aM = fa + od<<4 + 48
dX:
	fc = fb & 65535
	if fc == 4 {
		goto dY
	}
	m.StepsLeft = b - 1
	ok = Fn597(m, aM, by, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if ok == -1 {
		goto dZ
	}
	if aL != 0 {
		goto d0
	}
d1:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	om = *(*int32)(unsafe.Add(a, uint32(fd)+28))
	*(*int32)(unsafe.Add(a, uint32(fd)+28)) = om + 1
	if fc == 4 {
		ac = V
		ad = j
		goto m
	}
d0:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ff = fe - 1
	fg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(fg) <= uint32(ff) {
		goto d2
	}
	fh = ff
d3:
	oo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo+fh*20)+11)))
	if op&2 == 0 {
		ac = V
		ad = j
		goto m
	}
	m.StepsLeft = b - 1
	Fn3226(m, g, fe)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
as:
	or = *(*int32)(unsafe.Add(a, uint32(c)+40))
	os = *(*int32)(unsafe.Add(a, uint32(or)+28))
	bz = 48
	bA = os
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bA == 0 {
		goto d5
	}
	m.StepsLeft = b - 1
	Fn4647(m, bz+aO)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	bz = bz + 16
	bA = bA - 1
	goto d4
dW:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(oa)+8))
	m.StepsLeft = b - 1
	e8 = Fn3289(m, c+40, e7, c+76, c+56)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if e8 == 0 {
		goto as
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	by = e9
	aL = e7
	fb = oc
	aM = e8
	goto dX
dY:
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(by)+2)))
	if oe == 1 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 20
	if aL == 0 {
		goto d1
	}
	if j == 0 {
		goto d7
	}
	aN = j
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 4
	oh = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oh
	m.StepsLeft = b - 1
	oi = Fn4536(m, aN, aL, c+56)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ac = V
	ad = aN
	goto m
d6:
	ac = 1
	ad = j
	goto m
d7:
	m.StepsLeft = b - 1
	of = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	aN = of
	goto d8
dZ:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	goto as
d2:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if on&64 == 0 {
		ac = V
		ad = j
		goto m
	}
	fh = fg
	goto d3
d5:
	fi = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if fi&134217728 != 0 {
		goto d9
	}
	fk = aO
	fl = fi
ea:
	if fl&262144 != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = fk
z:
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, j)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto c
d9:
	ot = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	m.StepsLeft = b - 1
	Fn4565(m, ot)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ov = *(*int32)(unsafe.Add(a, uint32(fj)+24))
	fk = fj
	fl = ov
	goto ea
eb:
	ow = 12716200
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, _consts[13])) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, _consts[12])) = oy
	*(*int32)(unsafe.Add(a, _consts[14])) = bB
	oz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fm = oz - B
	if fm == 16384 {
		goto ec
	}
	oF = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(oF) {
		goto at
	}
	oG = *(*int32)(unsafe.Add(a, _consts[16]))
	if fm == oG {
		oH = 12717308
		oI = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = oI
		*(*int32)(unsafe.Add(a, _consts[17])) = B
		oJ = 12717312
		oK = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, _consts[15])) = oK + 1
		goto z
	}
at:
	m.StepsLeft = b - 1
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto z
ec:
	oA = *(*int32)(unsafe.Add(a, _consts[18]))
	if 31 < uint32(oA) {
		goto at
	}
	oB = 12717316
	oC = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oC
	*(*int32)(unsafe.Add(a, _consts[19])) = B
	oD = 12717320
	oE = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = oE + 1
	goto z
dP:
	oP = *(*int32)(unsafe.Add(a, uint32(C)+44))
	J = oP
	goto dQ
dR:
	o2 = 12716200
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, _consts[13])) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, _consts[12])) = o4
	*(*int32)(unsafe.Add(a, _consts[14])) = bC
	o5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fq = o5 - D
	if fq == 16384 {
		goto ed
	}
	pb = *(*int32)(unsafe.Add(a, _consts[15]))
	if 31 < uint32(pb) {
		goto au
	}
	pc = *(*int32)(unsafe.Add(a, _consts[16]))
	if fq == pc {
		pd = 12717308
		pe = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = pe
		*(*int32)(unsafe.Add(a, _consts[17])) = D
		pf = 12717312
		pg = *(*int32)(unsafe.Add(a, _consts[15]))
		*(*int32)(unsafe.Add(a, _consts[15])) = pg + 1
		goto y
	}
au:
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto y
ed:
	o6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if 31 < uint32(o6) {
		goto au
	}
	o7 = 12717316
	o8 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o8
	*(*int32)(unsafe.Add(a, _consts[19])) = D
	o9 = 12717320
	pa = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = pa + 1
	goto y
dS:
	fr = -1
	goto dT
A:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto c
B:
	p1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if p1 == 0 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = p2 | 256
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	d = bD
	goto b
bw:
	m.StepsLeft = b - 1
	ae = Fn4508(m, ft)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	bE = 0
	bF = E + 12
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bE) < uint32(pq) {
		goto ef
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	pE = *(*int32)(unsafe.Add(a, uint32(fv)+20))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+64))
	m.StepsLeft = b - 1
	fw = m.T0[pF].(func(*base.Module, int32) int32)(m, fv)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if fw != 0 {
		goto eg
	}
eh:
	m.StepsLeft = b - 1
	Fn4565(m, ae)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	goto B
ef:
	bG = c + 56
	aP = *(*int32)(unsafe.Add(a, uint32(bF)))
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if pr != 549 {
		goto ei
	}
	ps = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = pt
	fu = pu
ej:
	m.StepsLeft = b - 1
	pv = Fn597(m, bG, fu, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	if pv != -1 {
		goto ek
	}
el:
	m.StepsLeft = b - 1
	Fn4565(m, ae)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto A
av:
	bE = bE + 1
	bF = bF + 4
	goto ee
em:
	m.StepsLeft = b - 1
	pC = Fn4551(m, ae, c+56)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto av
ei:
	aQ = 0
	fu = aP
	goto ej
ek:
	if aQ == 0 {
		goto em
	}
	m.StepsLeft = b - 1
	px = Fn4536(m, ae, aQ, bG)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if px != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8414924, c)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, bG)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	goto el
eg:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	pH = *(*int32)(unsafe.Add(a, uint32(fx)+16))
	aR = 0
	m.StepsLeft = b - 1
	Fn3205(m, fw, fx, pH, aR, aR, aR, ae, aR)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto eh
bx:
	m.StepsLeft = b - 1
	pK = Fn4978(m, af)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	K = pK
	goto by
en:
	bH = bH + 4
	aS = aS + 1
	bI = bI + 16
	goto bz
bA:
	pN = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = b - 1
	pO = Fn597(m, bI, pN, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if pO != -1 {
		goto en
	}
	bJ = K
	bK = aS
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == 0 {
		goto ep
	}
	m.StepsLeft = b - 1
	Fn4647(m, bJ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	bJ = bJ + 16
	bK = bK - 1
	goto eo
ep:
	if uint32(af) <= 32768 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4930(m, K)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto A
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	pV = *(*int32)(unsafe.Add(a, uint32(fB)+16))
	bL = 0
	pW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	Fn3205(m, fA, fB, pV, bL, pW, K, bL, bL)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	goto bC
bE:
	if uint32(af) <= 32768 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4930(m, K)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto B
bn:
	m.StepsLeft = b - 1
	Fn3235(m, fD)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if qb == 0 {
		d = L
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qc = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = qc - 1
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	if fF != 0 {
		d = L
		goto b
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	d = L
	goto b
bo:
	qg = 12717156
	qh = *(*int32)(unsafe.Add(a, _consts[5]))
	qi = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[5])) = qi
	qj = 12717160
	qk = *(*int32)(unsafe.Add(a, _consts[6]))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ql&65534 == 64 {
		goto eq
	}
	fG = 4
er:
	qm = *(*int32)(unsafe.Add(a, uint32(l1+fG)))
	*(*int32)(unsafe.Add(a, _consts[6])) = qm
	fH = qk
	fI = qh
	goto bp
eq:
	fG = 20
	goto er
bq:
	*(*int32)(unsafe.Add(a, _consts[6])) = fH
	*(*int32)(unsafe.Add(a, _consts[5])) = fI
	goto br
bs:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fJ
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if qp == fJ {
		d = L
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	qq = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = qq - 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	if fL != 0 {
		d = L
		goto b
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, qr)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	d = L
	goto b
bt:
	fO = fN & 128
	goto bu
bv:
	qu = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = qu + 1
	goto S
bm:
	ag = -1
	qB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	qC = Fn597(m, c+56, qB, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if qC != 0 {
		d = ag
		goto b
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if qE == 1 {
		goto es
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if qF == 8 {
		goto et
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	qM = Fn597(m, c+40, qL, l2, c+76, l4)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if qM != 0 {
		goto eu
	}
	bO = c + 40
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	t = (0 - qS&1) & 3
	F = m.G0
	h = F + -64
	m.G0 = h
	aW = c + 56
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	switch fX - 7 {
	case 0:
		gn = aW
		goto aw
	default:
		bP = fX
		aX = aW
	case 3:
		goto ev
	}
ew:
	switch bP - 6 {
	case 0:
		goto ex
	default:
	case 2:
		goto ey
	}
	if t != 3 {
		goto ez
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
h:
	m.G0 = h - -64
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if sx == 0 {
		goto ax
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sy = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = sy - 1
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	if gN != 0 {
		goto ax
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, sz)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
ax:
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if sB == 0 {
		goto ay
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sC = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = sC - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto ay
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4646(m, sD)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
ay:
	sF = *(*int32)(unsafe.Add(a, _consts[7]))
	if sF != 0 {
		goto eB
	}
	gQ = 0
eC:
	d = gQ
	goto b
es:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(fR)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fR
	goto d
et:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if qG == 0 {
		goto az
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qH = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = qH - 1
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	if fT != 0 {
		goto az
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, qI)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
az:
	fU = 0
	m.StepsLeft = b - 1
	Fn4470(m, fU, 8492912, fU)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	d = ag
	goto b
eu:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if qO == 0 {
		d = ag
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qP = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = qP - 1
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	if fW != 0 {
		d = ag
		goto b
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, qQ)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	d = ag
	goto b
aw:
	k = *(*int32)(unsafe.Add(a, uint32(gn)))
	P = bO
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	switch rP - 4 {
	case 0:
		goto eE
	default:
	case 2:
		goto eF
	case 6:
		goto eG
	}
	if uint32(t-3) <= 4294967293 {
		goto eH
	}
	m.StepsLeft = b - 1
	rY = Fn3266(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	gt = rY
eI:
	switch gt - 4 {
	case 0:
		goto eJ
	default:
	case 2:
		goto eK
	}
	if 2 <= uint32(t-1) {
		goto eL
	}
	gu = 0
eM:
	i = gu
g:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gI&65280 == 0 {
		a6 = i
		goto aA
	}
	if gI&255 == 10 {
		goto eN
	}
	b7 = i
eO:
	gL = *(*int32)(unsafe.Add(a, uint32(b7)))
	sv = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = sv + 1
	a6 = b7
aA:
	tk = *(*int64)(unsafe.Add(a, uint32(a6)))
	sw = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = sw
	*(*int64)(unsafe.Add(a, uint32(l0))) = tk
	goto h
ev:
	fY = *(*int32)(unsafe.Add(a, uint32(aW)))
	fZ = fY + 8
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+16)))
	if f0 == 7 {
		gn = fZ
		goto aw
	}
	bP = f0
	aX = fZ
	goto ew
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
eP:
	m.StepsLeft = b - 1
	Fn3262(m, u, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
ey:
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	rt = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = rt + 1
	ru = *(*int32)(unsafe.Add(a, uint32(N)+20))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+28))
	m.StepsLeft = b - 1
	O = m.T0[rv].(func(*base.Module, int32, int32, int32, int32) int32)(m, N, bO, t, l0)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if O != 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
n:
	rF = *(*int32)(unsafe.Add(a, uint32(N)))
	gi = rF - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = gi
	if gi != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4369(m, N)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	goto h
ex:
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = bO
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch qT {
	case 0:
		goto eS
	case 1, 2, 3, 5:
		goto D
	case 4:
		goto eT
	case 6:
		goto eU
	default:
		goto eP
	case 10:
		goto eV
	}
aB:
	f5 = 1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f7 = 0
	if G < f7 {
		goto eW
	}
	f8 = G + f5
eX:
	if uint32(f6) < uint32(f8) {
		goto eY
	}
	if G < 0 {
		goto eZ
	}
	f9 = G
e0:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(e+f9+16))))
	ga = rr<<2 + 12714112
e1:
	rs = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = rs
	gb = 6
e2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gb
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = W
	G = W
	goto aB
eT:
	rp = *(*int32)(unsafe.Add(a, uint32(u)))
	W = rp
	goto o
e3:
	m.StepsLeft = b - 1
	rn = Fn4660(m, u, 0)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	W = rn
	goto o
eV:
	rm = *(*int32)(unsafe.Add(a, uint32(u)))
	u = rm + 8
	goto eR
D:
	if t == 3 {
		goto E
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if rf&64 == 0 {
		goto e4
	}
e5:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8588507, 0)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ri&64 != 0 {
		goto E
	}
	rj = *(*int32)(unsafe.Add(a, uint32(e)))
	f4 = rj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f4
	if f4 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
eS:
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q9&64 == 0 {
		goto e6
	}
e7:
	m.StepsLeft = b - 1
	Fn3263(m, 0)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if rc&64 != 0 {
		goto D
	}
	rd = *(*int32)(unsafe.Add(a, uint32(e)))
	f3 = rd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f3
	if f3 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto h
eU:
	qU = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(qU)
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	qV = int32(*(*int8)(unsafe.Add(a, uint32(bQ)+16)))
	if 57 < qV {
		goto aC
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	f1 = 0
	m.StepsLeft = b - 1
	qX = Fn4653(m, bQ+16, qW, F+-16, f1, 1, f1, F+-4)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if qX != 4 {
		goto aC
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	if qZ != 1 {
		goto F
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q0&64 == 0 {
		goto e8
	}
e9:
	q2 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q2
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715382, F+-32)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q4&64 != 0 {
		goto F
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(e)))
	f2 = q5 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	if f2 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	goto C
F:
	q8 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	G = q8
	goto aB
aC:
	if t == 3 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3262(m, u, 0)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	goto C
e8:
	q1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q1 + 1
	goto e9
e6:
	ra = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ra + 1
	goto e7
E:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if rl != 5 {
		goto e3
	}
	R = *(*float64)(unsafe.Add(a, uint32(u)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(R)&9223372036854775807) {
		W = 0
		goto o
	}
	if base.F64_lt(R, float64(-2.147483648e+09))|base.F64_gt(R, float64(2.147483647e+09)) != 0 {
		goto fa
	}
	W = base.I32_trunc_sat_f64_s(R)
	goto o
e4:
	rg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = rg + 1
	goto e5
fa:
	hc = float64(4.294967296e+09)
	b8 = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), hc)), R)
	if base.F64_lt(b8, float64(0)) != 0 {
		goto fb
	}
	hd = b8
fc:
	W = base.I32_trunc_sat_f64_u(hd)
	goto o
fb:
	hd = base.F64_add(base.F64_ceil(b8), hc)
	goto fc
eW:
	f8 = f7 - G
	goto eX
eY:
	if t == 3 {
		gb = f5
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8603445, F+-48)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	ga = 12714048
	goto e1
eZ:
	f9 = f6 + G
	goto e0
eQ:
	if O != l0 {
		goto fd
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if rA != 10 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	gg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gg == 1 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gg - 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	rD = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = rD
	*(*int32)(unsafe.Add(a, uint32(l0))) = bT
	if gh&65280 == 0 {
		goto n
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = rE + 1
	goto n
fd:
	gc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if gc&65280 == 0 {
		aY = O
		goto aD
	}
	if gc&255 == 10 {
		goto ff
	}
	bR = O
fg:
	gf = *(*int32)(unsafe.Add(a, uint32(bR)))
	ry = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ry + 1
	aY = bR
aD:
	ti = *(*int64)(unsafe.Add(a, uint32(aY)))
	rz = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rz
	*(*int64)(unsafe.Add(a, uint32(l0))) = ti
	goto n
ff:
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	ge = gd + 8
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+17)))
	if rx == 0 {
		aY = ge
		goto aD
	}
	bR = ge
	goto fg
fe:
	tj = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	rB = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = rB
	*(*int64)(unsafe.Add(a, uint32(l0))) = tj
	m.StepsLeft = b - 1
	Fn4974(m, ah)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto n
ez:
	if bP != 0 {
		goto fh
	}
	m.StepsLeft = b - 1
	Fn3264(m, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	aZ = 12715888
fi:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if gj == 10 {
		goto fj
	}
	gl = aZ
	bU = gj
fk:
	switch bU {
	case 0:
		gm = 8510066
		goto aE
	default:
	case 2:
		goto fl
	case 3:
		goto fm
	case 8:
		goto fn
	}
	m.StepsLeft = b - 1
	rM = Fn667(m, bU)
	a = m.M
	b = m.StepsLeft
	a0 = rM
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456950, h)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	goto eA
fh:
	aZ = aX
	goto fi
fj:
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+16)))
	gl = gk + 8
	bU = rI
	goto fk
aE:
	a0 = gm
	goto G
fm:
	gm = 8535465
	goto aE
fl:
	a0 = 8542427
	goto G
fn:
	rJ = *(*int32)(unsafe.Add(a, uint32(gl)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+16))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	a0 = rL + 16
	goto G
H:
	sd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gC = sd & 4
	Q = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if t != 1 {
		goto fo
	}
	if gC == 0 {
		goto aF
	}
	sm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(sm) <= uint32(Q) {
		goto aF
	}
	sn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gH = sn + Q<<4
	so = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+8)))
	if so != 0 {
		i = gH
		goto g
	}
aF:
	m.StepsLeft = b - 1
	sp = Fn4555(m, k, Q)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	i = sp
	goto g
p:
	if t != 1 {
		goto fp
	}
	m.StepsLeft = b - 1
	sb = Fn4542(m, k, n)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	i = sb
	goto g
eG:
	rV = *(*int32)(unsafe.Add(a, uint32(P)))
	P = rV + 8
	goto eD
eF:
	H = *(*int32)(unsafe.Add(a, uint32(P)))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(H)+16)))
	if 57 < bV {
		n = H
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bV <= 47 {
		goto fq
	}
fr:
	a1 = H + 16
	gp = F + -4
	ai = 0
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	bX = base.B2i32(rS == 45)
	bY = int32(*(*int8)(unsafe.Add(a, uint32(a1+bX))))
	if base.B2i32(bY == 48)&base.B2i32(2 <= uint32(bW)) != 0 {
		Y = ai
		goto j
	}
	gq = bW - bX
	gr = 10
	if base.B2i32(gr < gq)|base.B2i32(gq == gr)&base.B2i32(51 <= bY) != 0 {
		Y = ai
		goto j
	}
	X = bY - 48
	a2 = bX + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = X
	if bW == a2 {
		goto ft
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2))))
	gs = (rU - 48) & 255
	if 9 < uint32(gs) {
		Y = ai
		goto j
	}
	X = X*10 + gs
	a2 = a2 + 1
	goto fs
eE:
	rQ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = rQ
	goto H
fq:
	if bV != 45 {
		n = H
		goto p
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if uint32((rR-58)&255) < 246 {
		n = H
		goto p
	}
	goto fr
fu:
	if Y != 0 {
		goto H
	}
	n = H
	goto p
j:
	goto fu
ft:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if rT == 45 {
		goto fv
	}
	if X < 0 {
		Y = ai
		goto j
	}
fw:
	Y = 1
	goto j
fv:
	if X-1 < 0 {
		Y = ai
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0 - X
	goto fw
eJ:
	r1 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = r1
	goto H
eK:
	r0 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	n = r0
	goto p
eH:
	m.StepsLeft = b - 1
	rW = Fn3265(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	gt = rW
	goto eI
eL:
	gu = 12715888
	goto eM
fx:
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	gv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gv == 0 {
		goto fy
	}
	bZ = gv
fz:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(b0+(r4|bZ)<<2)))
	if gw == -1 {
		goto aG
	}
	b1 = gw + b0
	gx = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if gx == n {
		b3 = b1
		goto aH
	}
	a3 = b1
	a4 = gx
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if base.B2i32(a4 == 0)|base.B2i32(r5 != bZ) != 0 {
		goto aI
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if gy != r6 {
		goto aI
	}
	m.StepsLeft = b - 1
	r7 = Fn10583(m, a4+16, n+16, gy)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		b3 = a3
		goto aH
	}
aI:
	gz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if gz == -1 {
		goto aG
	}
	b2 = gz + b0
	gA = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if gA != n {
		a3 = b2
		a4 = gA
		goto fA
	}
	b3 = b2
aH:
	b4 = b3
fB:
	if b4 != 0 {
		i = b4
		goto g
	}
	gB = 12715888
	switch t - 1 {
	case 0, 3:
		goto fx
	case 1:
		goto fC
	case 2, 4:
		i = gB
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn3256(m, n)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	i = gB
	goto g
fy:
	m.StepsLeft = b - 1
	r2 = Fn4485(m, n)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = r3
	goto fz
aG:
	b4 = 0
	goto fB
fC:
	m.StepsLeft = b - 1
	r9 = Fn3255(m, k, n)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	i = r9
	goto g
fD:
	sr = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	ss = Fn3253(m, k, sr)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	i = ss
	goto g
fo:
	if gC != 0 {
		goto fE
	}
	gD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	sh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gE = gD + (sh|Q)<<2
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF == -1 {
		goto fG
	}
	a5 = gF + gD
	si = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if Q == si {
		goto fH
	}
fI:
	gE = a5 + 12
	goto fF
aJ:
	switch t {
	case 0:
		goto fJ
	default:
		i = gG
		goto g
	case 2:
		goto fD
	case 3, 5:
		goto aK
	}
aL:
	gG = 0
	goto aJ
fE:
	se = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(se) <= uint32(Q) {
		goto aL
	}
	sf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = sf + Q<<4
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	if sg == 0 {
		gG = b5
		goto aJ
	}
	i = b5
	goto g
fK:
	if b6 != 0 {
		i = b6
		goto g
	}
	goto aL
aM:
	goto fK
fG:
	b6 = 0
	goto aM
fH:
	sj = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if sj == 0 {
		b6 = a5
		goto aM
	}
	goto fI
aK:
	i = 12715888
	goto g
fJ:
	sk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	Fn3254(m, sk)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	goto aK
eN:
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	gK = gJ + 8
	su = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+17)))
	if su == 0 {
		a6 = gK
		goto aA
	}
	b7 = gK
	goto eO
eB:
	gQ = -1
	goto eC
bi:
	*(*int32)(unsafe.Add(a, _consts[6])) = cb
	*(*int32)(unsafe.Add(a, _consts[5])) = ca
	goto bj
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j0, c, j1, r, j2, aL, d1, aM, j3, aN, j4, j5, d2, j6, d3, d4 int32
	var d5, j7, j8, j9, aO, d6, aP, ka, aQ, kb, kc, d7, kd, d8, d9, ea int32
	var ke, kf, eb, ec, aR, K, ed, ee, kg, aS, kh, ki, ef, L, aT, eg int32
	var eh, kj, aU, N, aV, ei, aW, kk, aX, kl, km, ej, kn, ek, el, em int32
	var ko, aY, kp, aZ, kq, a0, kr, ks, kt, a1, en, ku, kv, a2, eo, a3 int32
	var kw, a4, kx, ky, ep, kz, eq, er, es, kA, kB, et, eu, a5, O, ev int32
	var ew, kC, a6, kD, kE, ex, P, a7, ey, ez, kF, a8, Q, a9, eA, ba int32
	var kG, bb, kH, kI, eB, kJ, eC, eD, eE, kK, bc, kL, bd, kM, be, kN int32
	var kO, kP, bf, eF, kQ, kR, e, kS, kT, bg, eG, bh, kU, bi, kV, kW int32
	var eH, kX, eI, eJ, eK, kY, bj, eL, bk, kZ, bl, k0, k1, eM, k2, eN int32
	var eO, eP, k3, k4, f, k5, eQ, k6, k7, eR, bm, k8, k9, la, eS, bn int32
	var lb, eT, lc, eU, ld, le, eV, s, lf, lg, bo, R, lh, li, S, eW int32
	var bp, lj, y, lk, ll, g, bq, eX, br, lm, bs, ln, lo, eY, lp, eZ int32
	var e0, e1, lq, lr, ls, e2, T, bt, e3, e4, lt, U, e5, bu, bv, e6 int32
	var bw, lu, bx, lv, lw, e7, lx, e8, e9, fa, ly, by, fb, bz, lz, bA int32
	var lA, lB, fc, lC, fd, fe, ff, lD, lE, V, bB, fg, bC, lF, bD, lG int32
	var lH, fh, lI, fi, fj, fk, fl, lJ, bE, fm, bF, lK, bG, lL, lM, fn int32
	var lN, fo, fp, fq, lO, lP, lQ, lR, fr, W, bH, fs, ft, lS, X, fu int32
	var bI, bJ, fv, bK, lT, bL, lU, lV, fw, lW, fx, fy, fz, lX, bM, fA int32
	var bN, lY, bO, lZ, l5, fB, l6, fC, fD, fE, l7, l8, fF, Y, bP, fG int32
	var bQ, l9, bR, ma, mb, fH, mc, fI, fJ, fK, fL, md, bS, me, bT, mf int32
	var bU, mg, mh, mi, bV, fM, mj, mk, ml, mm, fN, Z, mn, mo, aa, fO int32
	var bW, mp, z, mq, mr, h, bX, fP, bY, ms, bZ, mt, mu, fQ, mv, fR int32
	var fS, fT, mw, mx, my, mz, mA, fU, ab, b0, fV, fW, mB, ac, fX, b1 int32
	var b2, fY, b3, mC, b4, mD, mE, fZ, mF, f0, f1, f2, mG, b5, f3, b6 int32
	var mH, b7, mI, mJ, f4, mK, f5, f6, f7, mL, mM, ad, b8, f8, b9, mN int32
	var ca, mO, mP, f9, mQ, ga, gb, gc, gd, mR, cb, mS, cc, mT, cd, mU int32
	var mV, mW, ce, ge, mX, mY, gf, ae, cf, gg, cg, mZ, ch, m0, m1, gh int32
	var m2, gi, gj, gk, gl, m3, ci, gm, cj, m4, ck, m5, m6, gn, m7, gp int32
	var gq, gr, m8, m9, na, nb, gs, gt, nc, gu, nd, gv, ne, nf, af, gw int32
	var ng, ag, gx, cl, nh, A, ni, nj, v, t, nk, nl, B, nm, nn, l int32
	var cm, gy, cn, no, co, np, nq, gz, nr, gA, gB, gC, ns, nt, nu, nv int32
	var nw, gD, ah, cp, gE, gF, nx, ai, gG, cq, cr, gH, cs, ny, ct, nz int32
	var nA, gI, nB, gJ, gK, gL, nC, cu, gM, cv, nD, cw, nE, nF, gN, nG int32
	var gO, gP, gQ, nH, nI, aj, cx, gR, cy, nJ, cz, nK, nL, gS, nM, gT int32
	var gU, gV, gW, nN, cA, nO, cB, nP, cC, nQ, nR, nS, cD, gX, nT, nU int32
	var gY, ak, cE, gZ, cF, nV, cG, nW, nX, g0, nY, g1, g2, g3, g4, nZ int32
	var cH, g5, cI, n0, cJ, n1, n2, g6, n3, g7, g8, g9, n4, n5, n6, n7 int32
	var ha, n8, n9, C, oa, hb, ob, oc, hc, od, hd, al, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on, oo, he, op, cK, hf, cL, oq, cM, or, os int32
	var hg, ot, hh, hi, hj, ou, ov, ow, ox, oy, oz, hk, am, cN, hl, hm int32
	var oA, an, hn, cO, cP, ho, cQ, oB, cR, oC, oD, hp, oE, hq, hr, hs int32
	var oF, cS, ht, cT, oG, cU, oH, oI, hu, oJ, hv, hw, hx, oK, oL, cV int32
	var oM, oN, hy, n, ao, hz, cW, oO, oP, oQ, hA, D, hB, hC, oR, oS int32
	var oT, oU, oV, hD, oW, hE, hF, oX, oY, oZ, cX, o0, cY, o1, cZ, o2 int32
	var o3, o4, c0, hG, o5, o6, o7, c1, o8, hH, o9, pa, hI, pb, pc, pd int32
	var ap, hJ, c2, aq, hK, hL, pe, c3, pf, pg, hM, ar, c4, hN, hO, ph int32
	var c5, as, hP, at, hQ, c6, au, hR, hS, pi, c7, pj, pk, hT, av, c8 int32
	var hU, hV, pl, c9, aw, hW, da, hX, db, pm, dc, pn, po, hY, pp, hZ int32
	var dd, h0, h1, pq, h2, h3, pr, h4, ps, pt, h5, de, h6, pu, h7, h8 int32
	var pv, h9, ia, pw, px, py, ax, pz, pA, pB, ib, pC, ic, pD, id, ie int32
	var ay, pE, pF, E, df, ig, dg, pG, dh, pH, pI, ih, pJ, ii, ij, ik int32
	var pK, pL, il, pM, pN, im, pO, F, di, in, pP, io, dj, ip, az, aA int32
	var pQ, iq, pR, pS, ir, dk, is, dl, dm, w, pT, it, pU, pV, pW, pX int32
	var aB, pY, pZ, p0, iu, p1, p2, p3, p4, p5, p6, p7, o, p8, aC, q int32
	var p9, qa, qb, qc, qd, aD, u, qe, iv, qf, qg, G, dn, do, iw, qh int32
	var aE, ix, qi, qj, qk, ql, iy, qm, d, p, qn, qo, qp, qq, iz, qr int32
	var qs, qt, iA, iB, iC, qu, iD, qv, qw, j, qx, qy, qz, qA, qB, iE int32
	var qC, iF, qD, iG, qE, iH, qF, iI, qG, qH, qI, qJ, iJ, iK, qK, qL int32
	var k, qM, qN, qO, qP, qQ, iL, qR, iM, qS, iN, qT, iO, qU, iP, qV int32
	var qW, qX, qY, iQ, qZ, q0, q1, iR, q2, iS, q3, x, q4, iT, q5, q6 int32
	var q7, aF, dp, iU, iV, aG, dq, dr, q8, iW, q9, ra, iX, iY, iZ, aH int32
	var ds, i0, i1, rb, aI, i2, dt, du, i3, dv, rc, dw, rd, re, i4, rf int32
	var i5, i6, i7, rg, dx, i8, dy, rh, dz, ri, rj, i9, rk, ja, jb, jc int32
	var rl, rm, jd, dA, dB, rn, ro, dC, rp, H, rq, je, rr, rs, rt, jf int32
	var ru, jg, jh, ji, rv, dD, rw, dE, rx, dF, ry, rz, rA, dG, jj, rB int32
	var rC, dH, jk, dI, rD, dJ, rE, rF, jl, rG, jm, jn, jo, rH, i, rI int32
	var jp, dK, rJ, rK, rL, jq, aJ, rM, rN, rO, rP, jr, rQ, rR, rS, rT int32
	var js, rU, jt, rV, rW, rX, rY, rZ, r0, r1, r2, ju, r3, I, r4, jv int32
	var r5, r6, r7, dL, jw, dM, r8, dN, r9, sa, jx, sb, jy, jz, jA, sc int32
	var sd, J, se, jB, sf, sg, sh, jC, si, sj, sk, jD, sl, sm, aK, jE int32
	var dO, jF, dP, sn, dQ, so, sp, jG, sq, dR, jH, jI, jJ, sr, jK, ss int32
	var st, su, dS, jL, dT, sv, dU, sw, sx, jM, sy, jN, jO, jP, sz, sA int32
	var dV, jQ, dW, sB, dX, sC, sD, jR, sE, jS, jT, jU, sF, dY, jV, dZ int32
	var sG, d0, sH, sI, jW, sJ, jX, jY, jZ, sK int32
	var sL, sM, sN int64
	var sO float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j4, kb, kl, kr, kx, kH, kN, kV, k0, ln, lv, lA, lG, lL, lU, lZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ma, mg, mt, mD, mI, mO, mU, m0, m5, ne, np, nz, nE, nK, nQ, nW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n1, ob, of, or, ow, oC, oH, o2, pn, pH, pV, pZ, rd, ri, ry, rE
	_, _, _, _, _, _, _ = rV, r9, sl, so, sw, sC, sH
	j0 = m.G0
	c = j0 - 1232
	m.G0 = c
	j1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j1 != 0 {
		goto b
	}
	if l2 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	r = Fn1911(m, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	switch r + 1 {
	case 0:
		goto G
	case 1:
		goto s
	default:
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch j9 - 8 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
s:
	e = l1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch kS - 1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	case 7:
		goto R
	default:
	case 9:
		goto S
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		goto T
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = eG + 4
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bh) < uint32(kU) {
		eI = bg
		eJ = eG
		eK = bh
		goto U
	}
	bi = bh
V:
	m.StepsLeft = b - 1
	kV = Fn5011(m, l0, bi, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	kX = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eI = eH
	eJ = kX
	eK = bi
U:
	*(*int32)(unsafe.Add(a, uint32(eI+eJ)+16)) = 993016425
	kY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kY)+12)) = eK
b:
	m.G0 = c + 1232
	m.StepsLeft = b
	return
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL == 0 {
		goto W
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = d1 + 2
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aM) < uint32(j3) {
		d3 = aL
		d4 = d1
		d5 = aM
		goto X
	}
	aN = aM
Y:
	m.StepsLeft = b - 1
	j4 = Fn5011(m, l0, aN, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	j6 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = d2
	d4 = j6
	d5 = aN
X:
	j7 = 15182
	*(*uint16)(unsafe.Add(a, uint32(d3+d4)+16)) = uint16(j7)
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j8)+12)) = d5
	goto b
a:
	m.StepsLeft = b
	return
W:
	aN = 2
	goto Y
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a2 == 0 {
		goto Z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = eo + 2
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(kw) {
		eq = a2
		er = a3
		es = eo
		goto aa
	}
	a4 = a3
ab:
	m.StepsLeft = b - 1
	kx = Fn5011(m, l0, a4, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	kz = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = ep
	er = a4
	es = kz
aa:
	kA = 14962
	*(*uint16)(unsafe.Add(a, uint32(eq+es)+16)) = uint16(kA)
	kB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kB)+12)) = er
	et = c + 175
	if r < 0 {
		goto ac
	}
	kE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(kE)
	ex = et
	P = r
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ex - 1
	ey = 10
	ez = base.I32_div_u_s(P, ey)
	kF = P - ez*ey | 48
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(kF)
	if 9 < uint32(P) {
		ex = a7
		P = ez
		goto ad
	}
	a8 = a7
ae:
	Q = et - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 != 0 {
		goto af
	}
	bb = Q
ag:
	m.StepsLeft = b - 1
	kH = Fn5011(m, l0, bb, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	eC = bb
	eD = eB
	eE = kJ
ah:
	if Q != 0 {
		goto ai
	}
aj:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kK)+12)) = eC
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bc == 0 {
		goto ak
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = kL + 1
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bd) < uint32(kM) {
		bf = bd
		eF = bc
		goto al
	}
	be = bd
am:
	m.StepsLeft = b - 1
	kN = Fn5011(m, l0, be, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = be
	eF = kP
al:
	kQ = 59
	*(*uint8)(unsafe.Add(a, uint32(bf+eF+15))) = uint8(kQ)
	kR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kR)+12)) = bf
	goto b
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == 0 {
		goto an
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = d6 + 2
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(ka) {
		d8 = aO
		d9 = aP
		ea = d6
		goto ao
	}
	aQ = aP
ap:
	m.StepsLeft = b - 1
	kb = Fn5011(m, l0, aQ, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	kd = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = d7
	d9 = aQ
	ea = kd
ao:
	ke = 14930
	*(*uint16)(unsafe.Add(a, uint32(d8+ea)+16)) = uint16(ke)
	kf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kf)+12)) = d9
	eb = c + 175
	if r < 0 {
		goto aq
	}
	ki = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(ki)
	ef = eb
	L = r
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = ef - 1
	eg = 10
	eh = base.I32_div_u_s(L, eg)
	kj = L - eh*eg | 48
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(kj)
	if 9 < uint32(L) {
		ef = aT
		L = eh
		goto ar
	}
	aU = aT
as:
	N = eb - aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV != 0 {
		goto at
	}
	aX = N
au:
	m.StepsLeft = b - 1
	kl = Fn5011(m, l0, aX, 0)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	kn = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = aX
	el = ej
	em = kn
av:
	if N != 0 {
		goto aw
	}
ax:
	ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = ek
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		goto ay
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = kp + 1
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(kq) {
		a1 = aZ
		en = aY
		goto az
	}
	a0 = aZ
aA:
	m.StepsLeft = b - 1
	kr = Fn5011(m, l0, a0, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = a0
	en = kt
az:
	ku = 59
	*(*uint8)(unsafe.Add(a, uint32(a1+en+15))) = uint8(ku)
	kv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kv)+12)) = a1
	goto b
an:
	aQ = 2
	goto ap
aq:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(ec)
	aR = c + 174
	K = ec - r
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 10
	ee = base.I32_div_u_s(K, ed)
	kg = K - ee*ed | 48
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(kg)
	aS = aR - 1
	if 9 < uint32(K) {
		aR = aS
		K = ee
		goto aB
	}
	kh = 45
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(kh)
	aU = aS
	goto as
at:
	ei = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = ei + N
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(kk) {
		ek = aW
		el = aV
		em = ei
		goto av
	}
	aX = aW
	goto au
aw:
	base.MemoryCopy(m, el+em+16, aU, N)
	goto ax
ay:
	a0 = 1
	goto aA
Z:
	a4 = 2
	goto ab
ac:
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(eu)
	a5 = c + 174
	O = eu - r
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 10
	ew = base.I32_div_u_s(O, ev)
	kC = O - ew*ev | 48
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(kC)
	a6 = a5 - 1
	if 9 < uint32(O) {
		a5 = a6
		O = ew
		goto aC
	}
	kD = 45
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(kD)
	a8 = a6
	goto ae
af:
	eA = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = eA + Q
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ba) < uint32(kG) {
		eC = ba
		eD = a9
		eE = eA
		goto ah
	}
	bb = ba
	goto ag
ai:
	base.MemoryCopy(m, eD+eE+16, a8, Q)
	goto aj
ak:
	be = 1
	goto am
L:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dY == 0 {
		goto aD
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	dZ = jV + 4
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dZ) < uint32(sG) {
		jX = dY
		jY = jV
		jZ = dZ
		goto aE
	}
	d0 = dZ
aF:
	m.StepsLeft = b - 1
	sH = Fn5011(m, l0, d0, 0)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0)))
	sJ = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	jX = jW
	jY = sJ
	jZ = d0
aE:
	*(*int32)(unsafe.Add(a, uint32(jX+jY)+16)) = 993016418
	sK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sK)+12)) = jZ
	goto b
M:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dV == 0 {
		goto aG
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = jQ + 4
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dW) < uint32(sB) {
		jS = dV
		jT = jQ
		jU = dW
		goto aH
	}
	dX = dW
aI:
	m.StepsLeft = b - 1
	sC = Fn5011(m, l0, dX, 0)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)))
	sE = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	jS = jR
	jT = sE
	jU = dX
aH:
	*(*int32)(unsafe.Add(a, uint32(jS+jT)+16)) = 993081954
	sF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sF)+12)) = jU
	goto b
K:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dS == 0 {
		goto aJ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = jL + 2
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dT) < uint32(sv) {
		jN = dS
		jO = jL
		jP = dT
		goto aK
	}
	dU = dT
aL:
	m.StepsLeft = b - 1
	sw = Fn5011(m, l0, dU, 0)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	sy = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	jN = jM
	jO = sy
	jP = dU
aK:
	sz = 15182
	*(*uint16)(unsafe.Add(a, uint32(jN+jO)+16)) = uint16(sz)
	sA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sA)+12)) = jP
	goto b
N:
	st = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1914(m, l0, st)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto b
O:
	sO = *(*float64)(unsafe.Add(a, uint32(e)))
	sk = *(*int32)(unsafe.Add(a, _consts[20]))
	jD = c + 144
	m.StepsLeft = b - 1
	sl = Fn310(m, sO, sk, 46, 69, jD)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn10596(m, jD)
	a = m.M
	b = m.StepsLeft
	jE = aK + 3
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dO != 0 {
		goto aM
	}
	dQ = jE
aN:
	m.StepsLeft = b - 1
	so = Fn5011(m, l0, dQ, 0)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)))
	sq = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	dR = jG
	jH = sq
	jI = dQ
aO:
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = jI
	jJ = dR + jH
	sr = 14948
	*(*uint16)(unsafe.Add(a, uint32(jJ)+16)) = uint16(sr)
	jK = jJ + 18
	if aK != 0 {
		goto aP
	}
aQ:
	ss = 59
	*(*uint8)(unsafe.Add(a, uint32(jK+aK))) = uint8(ss)
	goto b
P:
	jC = *(*int32)(unsafe.Add(a, uint32(e)))
	si = *(*int32)(unsafe.Add(a, uint32(jC)+12))
	m.StepsLeft = b - 1
	Fn1915(m, l0, jC+16, si)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	goto b
R:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(eV)+16))
	lf = *(*int32)(unsafe.Add(a, _consts[21]))
	if s != lf {
		goto e
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if lg != 1 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(eV)+24))
	if bo == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn4501(m, bo, 8577052, 33)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto t
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if lh != 6 {
		goto t
	}
	li = *(*int32)(unsafe.Add(a, uint32(e)))
	S = 0
	eW = *(*int32)(unsafe.Add(a, uint32(li)+24))
	if eW == S {
		g = S
		goto f
	}
	m.StepsLeft = b - 1
	bp = Fn4501(m, eW, 8554194, 27)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		g = S
		goto f
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if lj != 6 {
		g = S
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if lk&64 != 0 {
		g = y
		goto f
	}
	ll = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ll + 1
	g = y
f:
	if g == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq == 0 {
		goto aR
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = eX + 2
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(br) < uint32(lm) {
		eZ = bq
		e0 = eX
		e1 = br
		goto aS
	}
	bs = br
aT:
	m.StepsLeft = b - 1
	ln = Fn5011(m, l0, bs, 0)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	lp = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	eZ = eY
	e0 = lp
	e1 = bs
aS:
	lq = 14915
	*(*uint16)(unsafe.Add(a, uint32(eZ+e0)+16)) = uint16(lq)
	lr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lr)+12)) = e1
	ls = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(e2)
	T = ls
	bt = e2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 10
	e4 = base.I32_div_u_s(T, e3)
	lt = T - e4*e3 | 48
	*(*uint8)(unsafe.Add(a, uint32(bt+c+174))) = uint8(lt)
	U = bt - 1
	if 9 < uint32(T) {
		T = e4
		bt = U
		goto aU
	}
	e5 = 0
	bu = e5 - U
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == e5 {
		goto aV
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = e6 - U
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bw) < uint32(lu) {
		e8 = bv
		e9 = bw
		fa = e6
		goto aW
	}
	bx = bw
aX:
	m.StepsLeft = b - 1
	lv = Fn5011(m, l0, bx, 0)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lx = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	e8 = e7
	e9 = bx
	fa = lx
aW:
	if bu != 0 {
		goto aY
	}
aZ:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ly)+12)) = e9
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if by == 0 {
		goto a0
	}
	fb = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = fb + 2
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bz) < uint32(lz) {
		fd = by
		fe = fb
		ff = bz
		goto a1
	}
	bA = bz
a2:
	m.StepsLeft = b - 1
	lA = Fn5011(m, l0, bA, 0)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	lC = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = fc
	fe = lC
	ff = bA
a1:
	lD = 8762
	*(*uint16)(unsafe.Add(a, uint32(fd+fe)+16)) = uint16(lD)
	lE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lE)+12)) = ff
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bB != 0 {
		goto a3
	}
	bD = V
a4:
	m.StepsLeft = b - 1
	lG = Fn5011(m, l0, bD, 0)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	lI = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fi = fh
	fj = lI
	fk = bD
a5:
	if V != 0 {
		goto a6
	}
a7:
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lJ)+12)) = fk
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bE == 0 {
		goto a8
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = fm + 2
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bF) < uint32(lK) {
		fo = bE
		fp = fm
		fq = bF
		goto a9
	}
	bG = bF
ba:
	m.StepsLeft = b - 1
	lL = Fn5011(m, l0, bG, 0)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	lN = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fo = fn
	fp = lN
	fq = bG
a9:
	lO = 14882
	*(*uint16)(unsafe.Add(a, uint32(fo+fp)+16)) = uint16(lO)
	lP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lP)+12)) = fq
	lQ = *(*int32)(unsafe.Add(a, uint32(R)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(fr)
	W = lR
	bH = fr
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = 10
	ft = base.I32_div_u_s(W, fs)
	lS = W - ft*fs | 48
	*(*uint8)(unsafe.Add(a, uint32(bH+c+174))) = uint8(lS)
	X = bH - 1
	if 9 < uint32(W) {
		W = ft
		bH = X
		goto bb
	}
	fu = 0
	bI = fu - X
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bJ == fu {
		goto bc
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = fv - X
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bK) < uint32(lT) {
		fx = bJ
		fy = bK
		fz = fv
		goto bd
	}
	bL = bK
be:
	m.StepsLeft = b - 1
	lU = Fn5011(m, l0, bL, 0)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = fw
	fy = bL
	fz = lW
bd:
	if bI != 0 {
		goto bf
	}
bg:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lX)+12)) = fy
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bM == 0 {
		goto bh
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = fA + 2
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bN) < uint32(lY) {
		fC = bM
		fD = fA
		fE = bN
		goto bi
	}
	bO = bN
bj:
	m.StepsLeft = b - 1
	lZ = Fn5011(m, l0, bO, 0)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	l6 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	fC = fB
	fD = l6
	fE = bO
bi:
	l7 = 31546
	*(*uint16)(unsafe.Add(a, uint32(fC+fD)+16)) = uint16(l7)
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	Y = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP != 0 {
		goto bk
	}
	bR = Y
bl:
	m.StepsLeft = b - 1
	ma = Fn5011(m, l0, bR, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	mc = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	fI = fH
	fJ = mc
	fK = bR
bm:
	if Y != 0 {
		goto bn
	}
bo:
	md = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(md)+12)) = fK
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS == 0 {
		goto bp
	}
	me = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = me + 1
	mf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bT) < uint32(mf) {
		bV = bT
		fM = bS
		goto bq
	}
	bU = bT
br:
	m.StepsLeft = b - 1
	mg = Fn5011(m, l0, bU, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = bU
	fM = mi
bq:
	mj = 125
	*(*uint8)(unsafe.Add(a, uint32(bV+fM+15))) = uint8(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mk)+12)) = bV
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ml&64 != 0 {
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(g)))
	fN = mm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN == 0 {
		gt = g
		goto u
	}
	goto b
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj == 0 {
		goto bs
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = eL + 2
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bk) < uint32(kZ) {
		eN = bj
		eO = bk
		eP = eL
		goto bt
	}
	bl = bk
bu:
	m.StepsLeft = b - 1
	k0 = Fn5011(m, l0, bl, 0)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = eM
	eO = bl
	eP = k2
bt:
	k3 = 14945
	*(*uint16)(unsafe.Add(a, uint32(eN+eP)+16)) = uint16(k3)
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k4)+12)) = eO
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3|l4 == 0 {
		goto bv
	}
	eQ = l4 ^ 1
bw:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k6&64 == 0 {
		goto bx
	}
by:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eR&32 != 0 {
		goto bz
	}
	if f == 12716056 {
		goto bA
	}
	la = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eS = la
bB:
	bn = eS
v:
	m.StepsLeft = b - 1
	Fn1912(m, l0, e, f, bn, 0, l2, eQ)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eT&64 != 0 {
		goto b
	}
	lc = *(*int32)(unsafe.Add(a, uint32(f)))
	eU = lc - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU == 0 {
		goto bC
	}
	if eT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto b
S:
	kT = *(*int32)(unsafe.Add(a, uint32(e)))
	e = kT + 8
	goto J
T:
	bi = 4
	goto V
bs:
	bl = 2
	goto bu
bv:
	k5 = *(*int32)(unsafe.Add(a, uint32(f)))
	eQ = base.B2i32(1 < uint32(k5))
	goto bw
bx:
	k7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k7 + 1
	goto by
bz:
	m.StepsLeft = b - 1
	bm = Fn4527(m, f)
	a = m.M
	b = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bm != k8 {
		eS = bm
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eR & -33
	bn = bm
	goto v
bA:
	m.StepsLeft = b - 1
	k9 = Fn4527(m, 12716056)
	a = m.M
	b = m.StepsLeft
	bn = k9
	goto v
bC:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b
e:
	gu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if gu&536870912 != 0 {
		goto bD
	}
	if gu&268435456 != 0 {
		goto bE
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(s)+232))
	if n9 != 0 {
		goto bF
	}
	hH = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if hH != 0 {
		goto bG
	}
	pN = *(*int32)(unsafe.Add(a, _consts[21]))
	if s == pN {
		goto w
	}
	im = s + 44
	pO = *(*int32)(unsafe.Add(a, _consts[10]))
	F = *(*int32)(unsafe.Add(a, uint32(pO)+268))
	di = *(*int32)(unsafe.Add(a, uint32(im)+16))
	in = *(*int32)(unsafe.Add(a, uint32(F)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(im)+12))
	io = *(*int32)(unsafe.Add(a, uint32(di+(in|pP)<<2)))
	if io == -1 {
		goto x
	}
	dj = io + di
	ip = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if ip == F {
		dl = dj
		goto y
	}
	az = dj
	aA = ip
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if base.B2i32(aA == 0)|base.B2i32(pQ != in) != 0 {
		goto z
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iq != pR {
		goto z
	}
	m.StepsLeft = b - 1
	pS = Fn10583(m, aA+16, F+16, iq)
	a = m.M
	b = m.StepsLeft
	if pS == 0 {
		dl = az
		goto y
	}
z:
	ir = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if ir == -1 {
		goto x
	}
	dk = ir + di
	is = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if is != F {
		az = dk
		aA = is
		goto bH
	}
	dl = dk
y:
	dm = dl
bI:
	if dm == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	pT = *(*int32)(unsafe.Add(a, uint32(w)))
	it = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pT + it
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	pU = *(*int32)(unsafe.Add(a, uint32(dm)))
	pV = 12711956
	pW = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = pW + it
	pX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aB = 0
	m.StepsLeft = b - 1
	Fn3205(m, pU, w, pX, c+144, aB, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	pZ = 12711956
	p0 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = p0 - 1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if iu != 0 {
		goto bJ
	}
bK:
	m.StepsLeft = b - 1
	Fn4647(m, c+144)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
bL:
	p7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if p7 != 0 {
		goto bM
	}
bN:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dL == 0 {
		goto bO
	}
	jw = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	dM = jw + 2
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dM) < uint32(r8) {
		jy = dL
		jz = jw
		jA = dM
		goto bP
	}
	dN = dM
bQ:
	m.StepsLeft = b - 1
	r9 = Fn5011(m, l0, dN, 0)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)))
	sb = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	jy = jx
	jz = sb
	jA = dN
bP:
	sc = 15182
	*(*uint16)(unsafe.Add(a, uint32(jy+jz)+16)) = uint16(sc)
	sd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sd)+12)) = jA
bM:
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	se = *(*int32)(unsafe.Add(a, uint32(J)))
	jB = se - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = jB
	if jB == 0 {
		goto bR
	}
	sg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if sg&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, J)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn4930(m, gt)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Z = Fn4501(m, bo, 8543109, 26)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto e
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if mn != 6 {
		goto e
	}
	mo = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = 0
	fO = *(*int32)(unsafe.Add(a, uint32(mo)+24))
	if fO == aa {
		h = aa
		goto g
	}
	m.StepsLeft = b - 1
	bW = Fn4501(m, fO, 8554194, 27)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		h = aa
		goto g
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	if mp != 6 {
		h = aa
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(bW)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if mq&64 != 0 {
		h = z
		goto g
	}
	mr = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = mr + 1
	h = z
g:
	if h == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX == 0 {
		goto bS
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = fP + 2
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bY) < uint32(ms) {
		fR = bX
		fS = fP
		fT = bY
		goto bT
	}
	bZ = bY
bU:
	m.StepsLeft = b - 1
	mt = Fn5011(m, l0, bZ, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	mv = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fR = fQ
	fS = mv
	fT = bZ
bT:
	mw = 14917
	*(*uint16)(unsafe.Add(a, uint32(fR+fS)+16)) = uint16(mw)
	mx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mx)+12)) = fT
	my = *(*int32)(unsafe.Add(a, uint32(h)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(Z)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+12))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(fU)
	ab = my + mA + 1
	b0 = fU
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 10
	fW = base.I32_div_u_s(ab, fV)
	mB = ab - fW*fV | 48
	*(*uint8)(unsafe.Add(a, uint32(b0+c+174))) = uint8(mB)
	ac = b0 - 1
	if 9 < uint32(ab) {
		ab = fW
		b0 = ac
		goto bV
	}
	fX = 0
	b1 = fX - ac
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b2 == fX {
		goto bW
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = fY - ac
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b3) < uint32(mC) {
		f0 = b2
		f1 = b3
		f2 = fY
		goto bX
	}
	b4 = b3
bY:
	m.StepsLeft = b - 1
	mD = Fn5011(m, l0, b4, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	mF = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	f0 = fZ
	f1 = b4
	f2 = mF
bX:
	if b1 != 0 {
		goto bZ
	}
b0:
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mG)+12)) = f1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b5 == 0 {
		goto b1
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = f3 + 2
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b6) < uint32(mH) {
		f5 = b5
		f6 = f3
		f7 = b6
		goto b2
	}
	b7 = b6
b3:
	m.StepsLeft = b - 1
	mI = Fn5011(m, l0, b7, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mK = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = f4
	f6 = mK
	f7 = b7
b2:
	mL = 8762
	*(*uint16)(unsafe.Add(a, uint32(f5+f6)+16)) = uint16(mL)
	mM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mM)+12)) = f7
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b8 != 0 {
		goto b4
	}
	ca = ad
b5:
	m.StepsLeft = b - 1
	mO = Fn5011(m, l0, ca, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mQ = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	ga = f9
	gb = mQ
	gc = ca
b6:
	if ad != 0 {
		goto b7
	}
b8:
	mR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mR)+12)) = gc
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb == 0 {
		goto b9
	}
	mS = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = mS + 1
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cc) < uint32(mT) {
		ce = cc
		ge = cb
		goto ca
	}
	cd = cc
cb:
	m.StepsLeft = b - 1
	mU = Fn5011(m, l0, cd, 0)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ce = cd
	ge = mW
ca:
	mX = 58
	*(*uint8)(unsafe.Add(a, uint32(ce+ge+15))) = uint8(mX)
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mY)+12)) = ce
	gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	ae = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cf != 0 {
		goto cc
	}
	ch = ae
cd:
	m.StepsLeft = b - 1
	m0 = Fn5011(m, l0, ch, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	gi = gh
	gj = m2
	gk = ch
ce:
	if ae != 0 {
		goto cf
	}
cg:
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(m3)+12)) = gk
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ci == 0 {
		goto ch
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = gm + 2
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cj) < uint32(m4) {
		gp = ci
		gq = gm
		gr = cj
		goto ci
	}
	ck = cj
cj:
	m.StepsLeft = b - 1
	m5 = Fn5011(m, l0, ck, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m7 = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	gp = gn
	gq = m7
	gr = ck
ci:
	m8 = 15138
	*(*uint16)(unsafe.Add(a, uint32(gp+gq)+16)) = uint16(m8)
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(m9)+12)) = gr
	na = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if na&64 != 0 {
		goto b
	}
	nb = *(*int32)(unsafe.Add(a, uint32(h)))
	gs = nb - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = gs
	if gs != 0 {
		goto b
	}
	gt = h
	goto u
aR:
	bs = 2
	goto aT
aV:
	bx = bu
	goto aX
aY:
	base.MemoryCopy(m, e8+fa+16, U+c+175, bu)
	goto aZ
a0:
	bA = 2
	goto a2
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = fg + V
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bC) < uint32(lF) {
		fi = bB
		fj = fg
		fk = bC
		goto a5
	}
	bD = bC
	goto a4
a6:
	fl = 16
	base.MemoryCopy(m, fi+fj+fl, g+fl, V)
	goto a7
a8:
	bG = 2
	goto ba
bc:
	bL = bI
	goto be
bf:
	base.MemoryCopy(m, fx+fz+16, X+c+175, bI)
	goto bg
bh:
	bO = 2
	goto bj
bk:
	fG = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = fG + Y
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bQ) < uint32(l9) {
		fI = bP
		fJ = fG
		fK = bQ
		goto bm
	}
	bR = bQ
	goto bl
bn:
	fL = 16
	base.MemoryCopy(m, fI+fJ+fL, fF+fL, Y)
	goto bo
bp:
	bU = 1
	goto br
bS:
	bZ = 2
	goto bU
bW:
	b4 = b1
	goto bY
bZ:
	base.MemoryCopy(m, f0+f2+16, ac+c+175, b1)
	goto b0
b1:
	b7 = 2
	goto b3
b4:
	f8 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = f8 + ad
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b9) < uint32(mN) {
		ga = b8
		gb = f8
		gc = b9
		goto b6
	}
	ca = b9
	goto b5
b7:
	gd = 16
	base.MemoryCopy(m, ga+gb+gd, h+gd, ad)
	goto b8
b9:
	cd = 1
	goto cb
cc:
	gg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = gg + ae
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cg) < uint32(mZ) {
		gi = cf
		gj = gg
		gk = cg
		goto ce
	}
	ch = cg
	goto cd
cf:
	gl = 16
	base.MemoryCopy(m, gi+gj+gl, gf+gl, ae)
	goto cg
ch:
	ck = 2
	goto cj
bD:
	nd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nd
	gv = 0
	m.StepsLeft = b - 1
	ne = Fn527(m, gv, gv, 8577654, c - -64)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto b
bE:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	gw = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ng = *(*int32)(unsafe.Add(a, _consts[21]))
	if gw == ng {
		goto ck
	}
	B = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if nm&64 != 0 {
		l = B
		goto j
	}
	nn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = nn + 1
	l = B
j:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cm == 0 {
		goto cl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = gy + 2
	no = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cn) < uint32(no) {
		gA = cm
		gB = gy
		gC = cn
		goto cm
	}
	co = cn
cn:
	m.StepsLeft = b - 1
	np = Fn5011(m, l0, co, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	nr = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	gA = gz
	gB = nr
	gC = co
cm:
	ns = 14917
	*(*uint16)(unsafe.Add(a, uint32(gA+gB)+16)) = uint16(ns)
	nt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nt)+12)) = gC
	nu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nv = *(*int32)(unsafe.Add(a, uint32(af)+32))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+12))
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(gD)
	ah = nu + nw + 1
	cp = gD
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = 10
	gF = base.I32_div_u_s(ah, gE)
	nx = ah - gF*gE | 48
	*(*uint8)(unsafe.Add(a, uint32(cp+c+174))) = uint8(nx)
	ai = cp - 1
	if 9 < uint32(ah) {
		ah = gF
		cp = ai
		goto co
	}
	gG = 0
	cq = gG - ai
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cr == gG {
		goto cp
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = gH - ai
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cs) < uint32(ny) {
		gJ = cr
		gK = cs
		gL = gH
		goto cq
	}
	ct = cs
cr:
	m.StepsLeft = b - 1
	nz = Fn5011(m, l0, ct, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	nB = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = gI
	gK = ct
	gL = nB
cq:
	if cq != 0 {
		goto cs
	}
ct:
	nC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nC)+12)) = gK
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cu == 0 {
		goto cu
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = gM + 2
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cv) < uint32(nD) {
		gO = cu
		gP = gM
		gQ = cv
		goto cv
	}
	cw = cv
cw:
	m.StepsLeft = b - 1
	nE = Fn5011(m, l0, cw, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	nG = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	gO = gN
	gP = nG
	gQ = cw
cv:
	nH = 8762
	*(*uint16)(unsafe.Add(a, uint32(gO+gP)+16)) = uint16(nH)
	nI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nI)+12)) = gQ
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cx != 0 {
		goto cx
	}
	cz = aj
cy:
	m.StepsLeft = b - 1
	nK = Fn5011(m, l0, cz, 0)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	nM = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	gT = gS
	gU = nM
	gV = cz
cz:
	if aj != 0 {
		goto cA
	}
cB:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nN)+12)) = gV
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cA == 0 {
		goto cC
	}
	nO = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = nO + 1
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cB) < uint32(nP) {
		cD = cB
		gX = cA
		goto cD
	}
	cC = cB
cE:
	m.StepsLeft = b - 1
	nQ = Fn5011(m, l0, cC, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = cC
	gX = nS
cD:
	nT = 58
	*(*uint8)(unsafe.Add(a, uint32(cD+gX+15))) = uint8(nT)
	nU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nU)+12)) = cD
	gY = *(*int32)(unsafe.Add(a, uint32(af)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cE != 0 {
		goto cF
	}
	cG = ak
cG:
	m.StepsLeft = b - 1
	nW = Fn5011(m, l0, cG, 0)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nY = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	g1 = g0
	g2 = nY
	g3 = cG
cH:
	if ak != 0 {
		goto cI
	}
cJ:
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nZ)+12)) = g3
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cH == 0 {
		goto cK
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = g5 + 2
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cI) < uint32(n0) {
		g7 = cH
		g8 = g5
		g9 = cI
		goto cL
	}
	cJ = cI
cM:
	m.StepsLeft = b - 1
	n1 = Fn5011(m, l0, cJ, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n3 = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	g7 = g6
	g8 = n3
	g9 = cJ
cL:
	n4 = 15138
	*(*uint16)(unsafe.Add(a, uint32(g7+g8)+16)) = uint16(n4)
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n5)+12)) = g9
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if n6&64 != 0 {
		goto b
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l)))
	ha = n7 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ha
	if ha != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	goto b
ck:
	ag = 0
	gx = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if gx == ag {
		v = ag
		goto h
	}
	m.StepsLeft = b - 1
	cl = Fn4501(m, gx, 8554194, 27)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		v = ag
		goto h
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if nh != 6 {
		v = ag
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(cl)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ni&64 != 0 {
		v = A
		goto h
	}
	nj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = nj + 1
	v = A
h:
	if v != 0 {
		l = v
		goto j
	}
	m.StepsLeft = b - 1
	t = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	nl = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+38)) = uint8(nl)
	sL = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(t)+30)) = sN
	l = t
	goto j
cl:
	co = 2
	goto cn
cp:
	ct = cq
	goto cr
cs:
	base.MemoryCopy(m, gJ+gL+16, ai+c+175, cq)
	goto ct
cu:
	cw = 2
	goto cw
cx:
	gR = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = gR + aj
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cy) < uint32(nJ) {
		gT = cx
		gU = gR
		gV = cy
		goto cz
	}
	cz = cy
	goto cy
cA:
	gW = 16
	base.MemoryCopy(m, gT+gU+gW, l+gW, aj)
	goto cB
cC:
	cC = 1
	goto cE
cF:
	gZ = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = gZ + ak
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cF) < uint32(nV) {
		g1 = cE
		g2 = gZ
		g3 = cF
		goto cH
	}
	cG = cF
	goto cG
cI:
	g4 = 16
	base.MemoryCopy(m, g1+g2+g4, gY+g4, ak)
	goto cJ
cK:
	cJ = 2
	goto cM
bF:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	oa = *(*int32)(unsafe.Add(a, uint32(C)))
	hb = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = oa + hb
	ob = 12711956
	oc = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = oc + hb
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = C
	hc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	od = *(*int32)(unsafe.Add(a, uint32(hc)+232))
	hd = c + 80
	al = 0
	m.StepsLeft = b - 1
	Fn3205(m, od, C, hc, hd, al, al, al, al)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	of = 12711956
	og = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = og - 1
	oh = *(*int32)(unsafe.Add(a, _consts[7]))
	if oh != 0 {
		goto cN
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if oj == 7 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(c)+128))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+16))
	on = *(*int32)(unsafe.Add(a, uint32(om)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = on
	m.StepsLeft = b - 1
	Fn4472(m, 8397929, c+48)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
cP:
	he = c + 128
	op = *(*int32)(unsafe.Add(a, _consts[7]))
	if op != 0 {
		c1 = he
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cK == 0 {
		goto cQ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = hf + 2
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cL) < uint32(oq) {
		hh = cL
		hi = hf
		hj = cK
		goto cR
	}
	cM = cL
cS:
	m.StepsLeft = b - 1
	or = Fn5011(m, l0, cM, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ot = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	hh = cM
	hi = ot
	hj = hg
cR:
	ou = 15182
	*(*uint16)(unsafe.Add(a, uint32(hi+hj)+16)) = uint16(ou)
	ov = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ov)+12)) = hh
	c1 = he
A:
	m.StepsLeft = b - 1
	Fn4647(m, c1)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto b
cO:
	m.StepsLeft = b - 1
	ow = Fn1913(m, l0, c+128)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+24))
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hk)
	am = oz
	cN = hk
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = 10
	hm = base.I32_div_u_s(am, hl)
	oA = am - hm*hl | 48
	*(*uint8)(unsafe.Add(a, uint32(cN+c+174))) = uint8(oA)
	an = cN - 1
	if 9 < uint32(am) {
		am = hm
		cN = an
		goto cT
	}
	hn = 0
	cO = hn - an
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cP == hn {
		goto cU
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = ho - an
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cQ) < uint32(oB) {
		hq = cP
		hr = cQ
		hs = ho
		goto cV
	}
	cR = cQ
cW:
	m.StepsLeft = b - 1
	oC = Fn5011(m, l0, cR, 0)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	oE = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	hq = hp
	hr = cR
	hs = oE
cV:
	if cO != 0 {
		goto cX
	}
cY:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oF)+12)) = hr
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS == 0 {
		goto cZ
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = ht + 2
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cT) < uint32(oG) {
		hv = cS
		hw = ht
		hx = cT
		goto c0
	}
	cU = cT
c1:
	m.StepsLeft = b - 1
	oH = Fn5011(m, l0, cU, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)))
	oJ = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	hv = hu
	hw = oJ
	hx = cU
c0:
	oK = 31546
	*(*uint16)(unsafe.Add(a, uint32(hv+hw)+16)) = uint16(oK)
	oL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oL)+12)) = hx
	cV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	oN = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	hy = 0
	n = oN
	ao = hy
	hz = hy
	cW = oM
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cW != 0 {
		goto c3
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cX == 0 {
		goto c4
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = o0 + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cY) < uint32(o1) {
		c0 = cY
		hG = cX
		goto c5
	}
	cZ = cY
c6:
	m.StepsLeft = b - 1
	o2 = Fn5011(m, l0, cZ, 0)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = cZ
	hG = o4
c5:
	o5 = 125
	*(*uint8)(unsafe.Add(a, uint32(c0+hG+15))) = uint8(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o6)+12)) = c0
	m.StepsLeft = b - 1
	Fn4647(m, c+128)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	c1 = c + 80
	goto A
cN:
	m.StepsLeft = b - 1
	Fn4647(m, hd)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	goto cP
cQ:
	cM = 2
	goto cS
cU:
	cR = cO
	goto cW
cX:
	base.MemoryCopy(m, hq+hs+16, an+c+175, cO)
	goto cY
cZ:
	cU = 2
	goto c1
c3:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+8)))
	if oO&4 != 0 {
		goto c7
	}
	oP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	hA = oQ
	D = oP
	hB = ao
	hC = n + 24
c8:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if oR != 0 {
		goto c9
	}
da:
	n = hC
	ao = hB
	hz = D
	cW = cW - 1
	goto c2
c7:
	hA = ao
	D = hz
	hB = ao + 1
	hC = n + 16
	goto c8
c9:
	if D == 0 {
		goto db
	}
	oT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	Fn1915(m, l0, D+16, oT)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
dc:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if oV == 10 {
		goto dd
	}
	hF = n
de:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	m.StepsLeft = b - 1
	Fn1910(m, l0, hF, l2, base.B2i32(1 < uint32(oY)), 0)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto da
db:
	m.StepsLeft = b - 1
	Fn1914(m, l0, hA)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	goto dc
dd:
	hD = *(*int32)(unsafe.Add(a, uint32(n)))
	oW = *(*int32)(unsafe.Add(a, uint32(hD)))
	if oW == 1 {
		goto df
	}
	hE = n
dg:
	hF = hE
	goto de
df:
	hE = hD + 8
	goto dg
c4:
	cZ = 1
	goto c6
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	m.StepsLeft = b - 1
	o9 = m.T0[hH].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c+128, c+124, l2)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 == 0 {
		goto dh
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if pz&4 != 0 {
		goto di
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	id = ic + (pD|ax)<<2
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie == -1 {
		goto k
	}
	ay = ie + ic
	pE = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if ax == pE {
		goto dk
	}
dl:
	id = ay + 12
	goto dj
B:
	il = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if il == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, il)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto b
dh:
	hI = c + 175
	pb = *(*int32)(unsafe.Add(a, uint32(e)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+16))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(pd)+12))
	if ap < 0 {
		goto dm
	}
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(pg)
	hM = hI
	ar = ap
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = hM - 1
	hN = 10
	hO = base.I32_div_u_s(ar, hN)
	ph = ar - hO*hN | 48
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(ph)
	if 9 < uint32(ar) {
		hM = c4
		ar = hO
		goto dn
	}
	c5 = c4
do:
	as = hI - c5
	hP = c + 111
	at = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if at < 0 {
		goto dp
	}
	pk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(pk)
	hT = hP
	av = at
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = hT - 1
	hU = 10
	hV = base.I32_div_u_s(av, hU)
	pl = av - hV*hU | 48
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(pl)
	if 9 < uint32(av) {
		hT = c8
		av = hV
		goto dq
	}
	c9 = c8
dr:
	aw = hP - c9
	hW = aw + (at + as) + ap + 9
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	if da != 0 {
		goto ds
	}
	dc = hW
dt:
	m.StepsLeft = b - 1
	pn = Fn5011(m, l0, dc, 0)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)))
	pp = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	hZ = dc
	dd = hY
	h0 = pp
du:
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = hZ
	h1 = dd + h0
	pq = 14915
	*(*uint16)(unsafe.Add(a, uint32(h1)+16)) = uint16(pq)
	h2 = h1 + 18
	if as != 0 {
		goto dv
	}
dw:
	h3 = h2 + as
	pr = 8762
	*(*uint16)(unsafe.Add(a, uint32(h3))) = uint16(pr)
	h4 = h3 + 2
	ps = *(*int32)(unsafe.Add(a, uint32(e)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if de != 0 {
		goto dx
	}
dy:
	h6 = h4 + de
	pu = 14882
	*(*uint16)(unsafe.Add(a, uint32(h6))) = uint16(pu)
	h7 = h6 + 2
	if aw != 0 {
		goto dz
	}
dA:
	h8 = h7 + aw
	pv = 31546
	*(*uint16)(unsafe.Add(a, uint32(h8))) = uint16(pv)
	h9 = h8 + 2
	ia = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ia != 0 {
		goto dB
	}
dC:
	px = *(*int32)(unsafe.Add(a, uint32(c)+124))
	py = 125
	*(*uint8)(unsafe.Add(a, uint32(h9+px))) = uint8(py)
	goto B
dm:
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hJ)
	c2 = c + 174
	aq = hJ - ap
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = 10
	hL = base.I32_div_u_s(aq, hK)
	pe = aq - hL*hK | 48
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(pe)
	c3 = c2 - 1
	if 9 < uint32(aq) {
		c2 = c3
		aq = hL
		goto dD
	}
	pf = 45
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(pf)
	c5 = c3
	goto do
dp:
	hQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(hQ)
	c6 = c + 110
	au = hQ - at
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = 10
	hS = base.I32_div_u_s(au, hR)
	pi = au - hS*hR | 48
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(pi)
	c7 = c6 - 1
	if 9 < uint32(au) {
		c6 = c7
		au = hS
		goto dE
	}
	pj = 45
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(pj)
	c9 = c7
	goto dr
ds:
	hX = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = hX + hW
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(db) < uint32(pm) {
		hZ = db
		dd = da
		h0 = hX
		goto du
	}
	dc = db
	goto dt
dv:
	base.MemoryCopy(m, h2, c5, as)
	goto dw
dx:
	base.MemoryCopy(m, h4, h5+16, de)
	goto dy
dz:
	base.MemoryCopy(m, h7, c9, aw)
	goto dA
dB:
	pw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	base.MemoryCopy(m, h9, pw, ia)
	goto dC
dF:
	if E != 0 {
		goto dG
	}
dH:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	if df == 0 {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = ig + 2
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dg) < uint32(pG) {
		ii = df
		ij = ig
		ik = dg
		goto dJ
	}
	dh = dg
dK:
	m.StepsLeft = b - 1
	pH = Fn5011(m, l0, dh, 0)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	pJ = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	ii = ih
	ij = pJ
	ik = dh
dJ:
	pK = 15182
	*(*uint16)(unsafe.Add(a, uint32(ii+ij)+16)) = uint16(pK)
	pL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pL)+12)) = ik
	goto B
l:
	goto dF
k:
	E = 0
	goto l
di:
	pA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(pA) <= uint32(ax) {
		goto k
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ib = pB + ax<<4
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+8)))
	if pC != 0 {
		E = ib
		goto l
	}
	goto k
dk:
	pF = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if pF == 0 {
		E = ay
		goto l
	}
	goto dl
dG:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(E))) = -1
	goto dH
dI:
	dh = 2
	goto dK
d:
	if q == 0 {
		goto m
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if rS&64 != 0 {
		goto m
	}
	rT = *(*int32)(unsafe.Add(a, uint32(q)))
	js = rT - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = js
	if js != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4565(m, q)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
m:
	if aD == 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	Fn4563(m, c+144)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if r1&64 != 0 {
		goto C
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(o)))
	ju = r2 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ju
	if ju != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4565(m, o)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
C:
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	r4 = *(*int32)(unsafe.Add(a, uint32(I)))
	jv = r4 - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = jv
	if jv == 0 {
		goto dN
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if r6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, I)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto d
w:
	m.StepsLeft = b - 1
	iS = Fn1913(m, l0, e)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	q4 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if q4 != 0 {
		goto i
	}
	iT = *(*int32)(unsafe.Add(a, uint32(x)+20))
	q5 = *(*int32)(unsafe.Add(a, uint32(iT)+100))
	if q5 != 0 {
		goto i
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(iT)+56))
	if q6 != 253 {
		goto i
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 1073741823 < uint32(q7) {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	iU = 0
	if iU < dp {
		goto dO
	}
	iV = iU
dP:
	aG = dp
	dq = 0
	dr = iV
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr != 0 {
		goto dR
	}
	if aG != 0 {
		goto dS
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dH == 0 {
		goto dT
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dI = jk + 4
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dI) < uint32(rD) {
		jm = dH
		jn = jk
		jo = dI
		goto dU
	}
	dJ = dI
dV:
	m.StepsLeft = b - 1
	rE = Fn5011(m, l0, dJ, 0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)))
	rG = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	jm = jl
	jn = rG
	jo = dJ
dU:
	*(*int32)(unsafe.Add(a, uint32(jm+jn)+16)) = 2105227824
	rH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rH)+12)) = jo
	goto b
x:
	dm = 0
	goto bI
dW:
	o = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if o == 0 {
		goto bN
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(p8)+16))
	m.StepsLeft = b - 1
	q = Fn4440(m, c+80, 2)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	qa = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	Fn4504(m, c+144, qa, 131, 0)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	qc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	qd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aD = qc
	u = qd
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		goto d
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if qe&4 != 0 {
		goto dY
	}
	iv = u + 24
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if qf != 12 {
		G = u
		dn = iv
		goto D
	}
	qg = *(*int32)(unsafe.Add(a, uint32(u)))
	G = qg
	dn = iv
D:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if do == 0 {
		goto c
	}
	if do == 10 {
		goto dZ
	}
	aE = G
	ix = do
d0:
	if ix&255 != 6 {
		goto d1
	}
d2:
	ql = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = 0
	p = ql
d3:
	m.StepsLeft = b - 1
	qn = Fn1916(m, c+144, q, p, p, c+80)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if qn == 0 {
		goto d4
	}
	qr = *(*int32)(unsafe.Add(a, _consts[7]))
	if qr != 0 {
		goto d5
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	iC = 16
	qu = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	iD = p + iC
	qv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	j = Fn4766(m, iB+iC, qu, iD, qv, base.B2i32(qw == 1))
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qy = Fn1916(m, c+144, q, j, p, c+80)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if qy == 0 {
		goto d6
	}
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if iH&64 != 0 {
		goto o
	}
	qF = *(*int32)(unsafe.Add(a, uint32(j)))
	iI = qF - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = iI
	if iI != 0 {
		goto o
	}
	if iH&128 != 0 {
		goto d7
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
o:
	qH = *(*int32)(unsafe.Add(a, _consts[7]))
	if qH != 0 {
		goto d8
	}
	iK = 1
	qK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	k = Fn4766(m, 8686645, iK, iD, qK, base.B2i32(qL == iK))
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qN = Fn1916(m, c+144, q, k, p, c+80)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	if qN == 0 {
		goto d9
	}
	iO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if iO&64 != 0 {
		goto p
	}
	qU = *(*int32)(unsafe.Add(a, uint32(k)))
	iP = qU - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = iP
	if iP != 0 {
		goto p
	}
	if iO&128 != 0 {
		goto ea
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
p:
	qW = *(*int32)(unsafe.Add(a, _consts[7]))
	if qW != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8405414, c)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q0&64 != 0 {
		goto c
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(d)))
	iR = q1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iR
	if iR != 0 {
		goto c
	}
ec:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
c:
	aD = aD - 1
	u = dn
	goto dX
ed:
	if iu == 7 {
		goto dW
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+144)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p5
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8532521, c+32)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	goto bL
bJ:
	p1 = *(*int32)(unsafe.Add(a, _consts[7]))
	if p1 == 0 {
		goto ed
	}
	goto bK
dY:
	G = u
	dn = u + 16
	goto D
ee:
	m.StepsLeft = b - 1
	iy = Fn4671(m, aE)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	d = iy
	p = iy
	goto d3
dZ:
	iw = *(*int32)(unsafe.Add(a, uint32(G)))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+16)))
	aE = iw + 8
	ix = qh
	goto d0
d1:
	qi = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = qi
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8532521, c+16)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if qk != 6 {
		goto ee
	}
	goto d2
d4:
	if d == 0 {
		goto c
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qp&64 != 0 {
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, uint32(d)))
	iz = qq - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iz
	if iz == 0 {
		goto ec
	}
	goto c
d5:
	if d == 0 {
		goto d
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qs&64 != 0 {
		goto d
	}
	qt = *(*int32)(unsafe.Add(a, uint32(d)))
	iA = qt - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iA
	if iA != 0 {
		goto d
	}
	goto n
d6:
	if d == 0 {
		goto q
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qA&64 != 0 {
		goto q
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d)))
	iE = qB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iE
	if iE != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
q:
	iF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if iF&64 != 0 {
		goto c
	}
	qD = *(*int32)(unsafe.Add(a, uint32(j)))
	iG = qD - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = iG
	if iG != 0 {
		goto c
	}
	if iF&128 != 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	goto c
ef:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
d7:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto o
d8:
	if d == 0 {
		goto d
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qI&64 != 0 {
		goto d
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(d)))
	iJ = qJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ
	if iJ == 0 {
		goto n
	}
	goto d
d9:
	if d == 0 {
		goto r
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qP&64 != 0 {
		goto r
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(d)))
	iL = qQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iL
	if iL != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
r:
	iM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if iM&64 != 0 {
		goto c
	}
	qS = *(*int32)(unsafe.Add(a, uint32(k)))
	iN = qS - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = iN
	if iN != 0 {
		goto c
	}
	if iM&128 != 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	goto c
eg:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
ea:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto p
eb:
	if d == 0 {
		goto d
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qX&64 != 0 {
		goto d
	}
	qY = *(*int32)(unsafe.Add(a, uint32(d)))
	iQ = qY - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iQ
	if iQ == 0 {
		goto n
	}
	goto d
i:
	m.StepsLeft = b - 1
	i = Fn4440(m, e, 2)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jp&32 != 0 {
		goto eh
	}
	if i == 12716056 {
		goto ei
	}
	rL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	jq = rL
ej:
	aJ = jq
E:
	rM = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1912(m, l0, e, i, aJ-iS&base.B2i32(aJ != 0), iS, l2, base.B2i32(1 < uint32(rM)))
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if rO&64 != 0 {
		goto b
	}
	rP = *(*int32)(unsafe.Add(a, uint32(i)))
	jr = rP - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = jr
	if jr != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	goto b
dO:
	iV = dp
	goto dP
dR:
	q8 = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	iW = *(*int32)(unsafe.Add(a, uint32(q8+dq)))
	if iW != 0 {
		goto ek
	}
	iY = -1
el:
	aG = aG + iY
	dq = dq + 4
	dr = dr - 1
	goto dQ
ek:
	q9 = *(*int32)(unsafe.Add(a, uint32(iW)))
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(x+q9)+8)))
	if ra != 0 {
		goto em
	}
	iX = -1
en:
	iY = iX
	goto el
em:
	iX = 0
	goto en
dS:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(iZ)
	aH = aG
	ds = iZ
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = 10
	i1 = base.I32_div_u_s(aH, i0)
	rb = aH - i1*i0 | 48
	*(*uint8)(unsafe.Add(a, uint32(ds+c+174))) = uint8(rb)
	aI = ds - 1
	if 9 < uint32(aH) {
		aH = i1
		ds = aI
		goto eo
	}
	i2 = 0
	dt = i2 - aI
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	if du == i2 {
		goto ep
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = i3 - aI
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dv) < uint32(rc) {
		i5 = du
		i6 = i3
		i7 = dv
		goto eq
	}
	dw = dv
er:
	m.StepsLeft = b - 1
	rd = Fn5011(m, l0, dw, 0)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rf = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	i5 = i4
	i6 = rf
	i7 = dw
eq:
	if dt != 0 {
		goto es
	}
et:
	rg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rg)+12)) = i7
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dx == 0 {
		goto eu
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = i8 + 2
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dy) < uint32(rh) {
		ja = dx
		jb = i8
		jc = dy
		goto ev
	}
	dz = dy
ew:
	m.StepsLeft = b - 1
	ri = Fn5011(m, l0, dz, 0)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rk = *(*int32)(unsafe.Add(a, uint32(i9)+12))
	ja = i9
	jb = rk
	jc = dz
ev:
	rl = 31546
	*(*uint16)(unsafe.Add(a, uint32(ja+jb)+16)) = uint16(rl)
	rm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rm)+12)) = jc
	jd = 0
	dA = jd
	dB = jd
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if dA < rn {
		goto ey
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dD == 0 {
		goto ez
	}
	rw = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = rw + 1
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dE) < uint32(rx) {
		dG = dE
		jj = dD
		goto eA
	}
	dF = dE
eB:
	m.StepsLeft = b - 1
	ry = Fn5011(m, l0, dF, 0)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = dF
	jj = rA
eA:
	rB = 125
	*(*uint8)(unsafe.Add(a, uint32(dG+jj+15))) = uint8(rB)
	rC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rC)+12)) = dG
	goto b
ep:
	dw = dt
	goto er
es:
	base.MemoryCopy(m, i5+i6+16, aI+c+175, dt)
	goto et
eu:
	dz = 2
	goto ew
ey:
	ro = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	dC = *(*int32)(unsafe.Add(a, uint32(ro+dB)))
	if dC == 0 {
		goto F
	}
	rp = *(*int32)(unsafe.Add(a, uint32(dC)))
	H = x + rp
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if rq == 0 {
		goto F
	}
	je = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(je)+12))
	m.StepsLeft = b - 1
	Fn1915(m, l0, je+16, rr)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if rt == 10 {
		goto eC
	}
	jh = H
eD:
	ji = 0
	m.StepsLeft = b - 1
	Fn1910(m, l0, jh, l2, ji, ji)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
F:
	dA = dA + 1
	dB = dB + 4
	goto ex
eC:
	jf = *(*int32)(unsafe.Add(a, uint32(H)))
	ru = *(*int32)(unsafe.Add(a, uint32(jf)))
	if ru == 1 {
		goto eE
	}
	jg = H
eF:
	jh = jg
	goto eD
eE:
	jg = jf + 8
	goto eF
ez:
	dF = 1
	goto eB
dT:
	dJ = 4
	goto dV
eh:
	m.StepsLeft = b - 1
	dK = Fn4527(m, i)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dK != rJ {
		jq = dK
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jp & -33
	aJ = dK
	goto E
ei:
	m.StepsLeft = b - 1
	rK = Fn4527(m, 12716056)
	a = m.M
	b = m.StepsLeft
	aJ = rK
	goto E
dL:
	jt = c + 80
	m.StepsLeft = b - 1
	rV = Fn1913(m, l0, jt)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = *(*int32)(unsafe.Add(a, uint32(c)+168))
	rY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn1912(m, l0, jt, c+144, rX, 0, l2, base.B2i32(1 < uint32(rY)))
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn4369(m, I)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	goto b
bO:
	dN = 2
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4369(m, J)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto b
aM:
	jF = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = jF + jE
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dP) < uint32(sn) {
		dR = dO
		jH = jF
		jI = dP
		goto aO
	}
	dQ = dP
	goto aN
aP:
	base.MemoryCopy(m, jK, c+144, aK)
	goto aQ
aJ:
	dU = 2
	goto aL
aG:
	dX = 4
	goto aI
aD:
	d0 = 4
	goto aF
}
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, av, f, i, l, N, O, aw, j, P, n, o, Q, p, ax, q int32
	var ay, az, R, aA, S, T, U, aB, r, V, s, aC, t, aD, aE, W int32
	var aF, X, Y, Z, aG, aH, aI, aJ, aa, c, g, u, ab, h, aK, ac int32
	var ad, ae, aL, aM, v, e, w, d, x, aN, af, ag, y, z, ah, ai int32
	var aj, A, ak, al, aO, B, aP, aQ, am, an, aR, C, aS, D, ao, aT int32
	var aU, aV, aW, aX, E, ap, F, aY, G, aZ, a0, aq, a1, ar, as, at int32
	var a2, a3, a4, k, H, a5, I, a6, J, a7, a8, a9, K, au, ba, bb int32
	_, _, _, _, _ = ay, aD, aW, aZ, a7
	L = 0
	av = m.G0
	f = av - 32
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(L)
	i = l3
	l = L
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 10
	O = base.I32_div_u_s(i, N)
	aw = i - O*N | 48
	*(*uint8)(unsafe.Add(a, uint32(l+f+30))) = uint8(aw)
	j = l - 1
	if 9 < uint32(i) {
		i = O
		l = j
		goto g
	}
	P = 0
	n = P - j
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Q - j
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ax) {
		S = p
		T = o
		U = Q
		goto i
	}
	q = p
j:
	m.StepsLeft = b - 1
	ay = Fn5011(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = q
	T = R
	U = aA
i:
	if n != 0 {
		goto k
	}
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = S
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = V + 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aC) {
		X = r
		Y = s
		Z = V
		goto n
	}
	t = s
o:
	m.StepsLeft = b - 1
	aD = Fn5011(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = W
	Y = t
	Z = aF
n:
	aG = 31546
	*(*uint16)(unsafe.Add(a, uint32(X+Z)+16)) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Y
	if l3 == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aa = 0
	c = aJ
	g = l4
	u = aI
	ab = aa
	h = aa
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aK&4 != 0 {
		goto q
	}
	ac = c + 24
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aL != 12 {
		v = ac
		e = c
		w = ae
		d = ad
		x = h
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ac
	e = aM
	w = ae
	d = ad
	x = h
e:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aN == 0 {
		k = g
		goto b
	}
	if g&1 != 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = aO
f:
	m.StepsLeft = b - 1
	Fn1915(m, l0, d+16, B)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if am == 10 {
		goto u
	}
	D = e
	ao = am
v:
	if ao&255 != 7 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aT != 7 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aU != aV {
		goto c
	}
	m.StepsLeft = b - 1
	aW = Fn1911(m, l5, l1, l6)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ap + 2
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(aY) {
		ar = E
		as = F
		at = ap
		goto x
	}
	G = F
y:
	m.StepsLeft = b - 1
	aZ = Fn5011(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = G
	at = a1
x:
	a2 = 15182
	*(*uint16)(unsafe.Add(a, uint32(ar+at)+16)) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = as
	k = g
b:
	c = v
	g = k
	u = u - 1
	ab = d
	h = x
	goto p
h:
	q = n
	goto j
a:
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, T+U+16, j+f+31, n)
	goto l
m:
	t = 2
	goto o
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = a5 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(a6) {
		K = I
		au = H
		goto A
	}
	J = I
B:
	m.StepsLeft = b - 1
	a7 = Fn5011(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	au = a9
A:
	ba = 125
	*(*uint8)(unsafe.Add(a, uint32(K+au+15))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = K
	m.G0 = f + 32
	m.StepsLeft = b
	return
q:
	v = c + 16
	e = c
	w = h
	d = ab
	x = h + 1
	goto e
s:
	m.StepsLeft = b - 1
	Fn1914(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != 27 {
		B = af
		goto f
	}
	ag = 27
	y = d + 16
	z = 8554194
	ah = ag
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai == aj {
		goto D
	}
	al = ai - aj
E:
	if al != 0 {
		B = ag
		goto f
	}
	k = 0
	goto b
D:
	A = 1
	ak = ah - A
	if ak != 0 {
		y = y + A
		z = z + A
		ah = ak
		goto C
	}
	al = 0
	goto E
c:
	m.StepsLeft = b - 1
	Fn1910(m, l0, D, l5, l6, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	k = g
	goto b
u:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if aR == 1 {
		goto F
	}
	C = e
G:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	D = C
	ao = aS
	goto v
F:
	C = an + 8
	goto G
w:
	G = 2
	goto y
z:
	J = 1
	goto B
}
func Fn4392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var e, f, b, g, h, c, i, d int32
	if l1 == 0 {
		m.StepsLeft = a
		return 0
	}
	e = 1
	if l0 == l1 {
		d = e
	} else {
		f = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = *(*int32)(unsafe.Add(j, uint32(f)+8))
			if l1 != b {
				g = b
			} else {
				g = 0
			}
			if g != 0 {
				f = b
				continue
			}
			break
			break
		}
		if b != 0 {
			d = e
		} else {
			h = l1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = *(*int32)(unsafe.Add(j, uint32(h)+8))
				if c != 0 {
					i = base.B2i32(l0 != c)
				} else {
					i = 0
				}
				if i != 0 {
					h = c
					continue
				}
				break
				break
			}
			d = base.B2i32(c != 0)
		}
	}
	m.StepsLeft = a
	return d
}
func Fn7414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mR, p, mS, mT, mU, aM, mV, do, mW, mX, f7, aN, mY, dp, mZ, m0 int32
	var m1, m2, m3, dq, f8, m4, f9, ga, aO, m5, dr, m6, m7, m8, m9, na int32
	var gb, d, gc, nb, bC, gd, nc, ge, nd, gf, gg, ne, nf, ng, gh, nh int32
	var ds, gi, dt, du, dv, ni, gj, gk, dw, gl, gm, nj, nk, gn, gp, nl int32
	var nm, nn, dx, gq, no, aj, I, bD, gr, bE, np, gs, nq, nr, gt, dy int32
	var gu, dz, gv, dA, gw, dB, gx, dC, gy, dD, gz, ns, gA, nt, gB, nu int32
	var gC, dE, nv, bF, gD, nw, gE, nx, gF, gG, ny, nz, nA, nB, nC, gH int32
	var nD, gI, nE, gJ, dF, nF, bG, gK, nG, gL, nH, gM, gN, nI, nJ, nK int32
	var nL, nM, nN, aP, nO, nP, nQ, nR, nS, nT, aQ, gO, nU, dG, nV, nW int32
	var nX, nY, nZ, n0, J, c, K, Q, w, n1, n2, n3, dH, n4, L, ak int32
	var gP, gQ, dI, gR, n5, n6, n7, dJ, gS, dK, dL, gT, n8, gU, bH, n9 int32
	var oa, gV, ob, gW, oc, od, gX, gY, gZ, oe, g0, dM, of, bI, g1, og int32
	var g2, oh, g3, g4, oi, oj, ok, ol, om, on, e, oo, aR, g5, dN, g6 int32
	var ae, ad, aq, g7, g8, g9, op, oq, ha, or, os, ot, ou, ov, ow, hb int32
	var ox, oy, oz, aS, hc, dO, hd, dP, bJ, dQ, oA, dR, bK, dS, he, hf int32
	var hg, hh, hi, hj, oB, hk, hl, hm, hn, dT, ho, oC, oD, hp, hq, oE int32
	var oF, oG, hr, dU, dV, hs, oH, ht, bL, hu, dW, dX, hv, oI, hw, bM int32
	var hx, dY, dZ, hy, oJ, hz, bN, oK, hA, d0, hB, hC, oL, d1, d2, d3 int32
	var hD, oM, hE, aT, oN, aU, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, hF, pa, R, hG int32
	var bO, hH, hI, pb, d4, d5, d6, hJ, pc, hK, aV, d7, d8, d9, hL, pd int32
	var hM, aW, hN, hO, pe, pf, hP, hQ, pg, hR, ph, bP, bQ, pi, pj, pk int32
	var pl, pm, bR, hS, pn, hT, hU, hV, po, pp, pq, bS, hW, hX, hY, pr int32
	var hZ, ea, eb, ec, h0, ps, h1, aX, pt, S, pu, pv, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, h2 int32
	var pP, T, bT, ed, ee, h3, pQ, h4, aY, h5, h6, pR, bU, ef, eg, h7 int32
	var pS, h8, aZ, h9, pT, bV, bW, pU, pV, pW, pX, pY, bX, ia, pZ, ib int32
	var ic, id, p0, p1, bY, ie, ig, ih, p2, ii, bZ, p3, ij, p4, ik, p5 int32
	var il, eh, p6, b0, im, p7, in, p8, io, ip, p9, qa, qb, qc, qd, a0 int32
	var qe, g, U, qf, qg, qh, iq, qi, qj, ir, is, it, iu, iv, qk, ql int32
	var qm, qn, qo, qp, qq, qr, o, qs, qt, qu, qv, iw, ei, ej, ix, qw int32
	var iy, b1, b2, qx, qy, iz, ek, qz, iA, iB, el, em, iC, qA, iD, b3 int32
	var b4, qB, iE, qC, a1, iF, en, eo, iG, qD, iH, b5, qE, ep, iI, iJ int32
	var qF, eq, iK, er, es, iL, qG, iM, b6, b7, qH, qI, iN, et, iO, qJ int32
	var b8, qK, b9, iP, iQ, N, ca, s, iR, iS, a2, V, qL, iT, qM, qN int32
	var qO, qP, qQ, iU, qR, qS, iV, iW, iX, iY, cb, qT, cc, qU, qV, qW int32
	var eu, qX, ev, qY, ew, iZ, qZ, q0, i0, ex, i1, i2, cd, i3, q1, q2 int32
	var q3, q4, i4, q5, a3, a4, ce, q6, cf, i5, i6, W, i7, q7, q8, q9 int32
	var i8, ra, ey, rb, ez, i9, eA, a5, eB, eC, ja, rc, eD, rd, jb, eE int32
	var jc, cg, jd, eF, ch, re, je, jf, rf, rg, rh, ri, rj, jg, jh, rk int32
	var eG, ji, af, rl, rm, eH, jj, eI, eJ, eK, ci, jk, eL, eM, jl, jm int32
	var cj, a6, aa, ck, ar, jn, eN, eO, rn, ro, jo, rp, jp, jq, jr, js int32
	var jt, eP, eQ, rq, rr, ju, rs, jv, jw, jx, jy, jz, eR, eS, rt, ru int32
	var jA, rv, jB, jC, jD, jE, jF, rw, rx, jG, eT, eU, ry, rz, jH, rA int32
	var jI, jJ, jK, jL, jM, cl, cm, jN, cn, jO, jP, rB, jQ, rC, jR, rD int32
	var rE, al, rF, rG, rH, jS, rI, rJ, jT, jU, rK, rL, rM, rN, rO, rP int32
	var co, rQ, rR, rS, rT, rU, cp, jV, jW, jX, rV, jY, rW, jZ, eV, j0 int32
	var rX, rY, rZ, am, an, eW, j1, j2, r0, r1, j3, cq, r2, j4, a7, r3 int32
	var j5, eX, r4, r5, eY, r6, r7, r8, j6, j7, j8, cr, j9, r9, sa, ab int32
	var cs, sb, ka, sc, kb, kc, sd, kd, se, ct, sf, sg, sh, si, cu, ke int32
	var sj, kf, sk, kg, kh, sl, sm, cv, ki, kj, kk, sn, kl, km, so, eZ int32
	var sp, sq, kn, sr, cw, cx, ss, st, su, sv, sw, cy, ko, sx, kp, sy int32
	var kq, kr, sz, sA, cz, ks, kt, ku, sB, kv, sC, sD, sE, e0, kw, e1 int32
	var e2, kx, sF, ky, cA, sG, sH, kz, sI, kA, sJ, sK, cB, sL, kB, sM int32
	var sN, cC, kC, sO, cD, sP, sQ, sR, a8, x, e3, e4, t, y, a9, e5 int32
	var e6, e7, ba, kD, bb, sS, e8, sT, e9, bc, bd, cE, be, f, k, l int32
	var bf, q, cF, j, sU, sV, fa, kE, sW, kF, fb, fc, fd, fe, as, bg int32
	var O, P, h, i, cG, bh, sX, ff, kG, kH, kI, r, kJ, fg, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, sY, sZ, kS, fh, ao, s0, cH, kT, kU, kV int32
	var kW, kX, kY, kZ, k0, k1, fi, k2, s1, s2, fj, s3, s4, s5, s6, s7 int32
	var s8, s9, ta, k3, tb, k4, k5, fk, k6, fl, cI, bi, k7, k8, k9, la int32
	var lb, cJ, fm, bj, bk, bl, lc, cK, cL, fn, ld, at, le, tc, td, lf int32
	var lg, lh, li, te, cM, lj, cN, lk, fo, fp, ll, lm, ln, lo, lp, lq int32
	var lr, fq, cO, ls, tf, lt, tg, cP, cQ, fr, cR, cS, au, cT, th, cU int32
	var fs, ti, lu, ft, bm, cV, lv, tj, tk, lw, tl, fu, tm, fv, fw, bn int32
	var lx, ly, lz, ac, lA, lB, z, A, v, B, C, D, E, F, G, H int32
	var cW, fx, fy, cX, cY, cZ, c0, c1, c2, c3, tn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var c4, c5, ag, c6, fz, fA, by, aG, ah, X, ai, aH, c7, c8, fB, fC int32
	var c9, da, to, aI, bz, tp, lC, lD, fD, lE, bA, tq, fE, fF, lF, tr int32
	var lG, ts, lH, fG, fH, tt, lI, lJ, lK, fI, lL, lM, lN, lO, tu, tv int32
	var tw, lP, lQ, lR, tx, db, ty, lS, tz, tA, aJ, fJ, tB, tC, dc, tD int32
	var fK, lT, lU, lV, lW, tE, fL, dd, fM, fN, fO, fP, fQ, fR, lX, fS int32
	var lY, tF, lZ, l3, l4, l5, l6, fT, l7, l8, l9, ma, mb, mc, md, me int32
	var mf, de, mg, fU, mh, fV, mi, fW, mj, fX, mk, fY, ml, fZ, mm, tG int32
	var tH, mn, tI, tJ, mo, tK, mp, tL, mq, f0, tM, df, mr, tN, ms, tO int32
	var mt, mu, tP, tQ, tR, tS, tT, Y, u, Z, ap, dg, mv, tU, tV, aK int32
	var f1, tW, tX, dh, tY, f2, mw, mx, my, mz, tZ, mA, t0, bB, di, t1 int32
	var t2, t3, t4, t5, f3, n, f4, mB, t6, t7, t8, mC, mD, mE, t9, dj int32
	var dk, ua, ub, uc, ud, ue, dl, mF, uf, mG, mH, mI, ug, uh, ui, dm int32
	var mJ, mK, mL, uj, mM, mN, mO, uk, mP, mQ, ul, um, f5, dn, f6, un int32
	var uo, up, aL int32
	var uq, ur, us int64
	_, _, _, _, _, _, _, _, _ = nR, nY, ou, qp, qO, re, sU, tp, t3
	mR = m.G0
	p = mR - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 28
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 24
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 20
	m.StepsLeft = b - 1
	mT = Fn709(m, mS, 8508345, p)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT == -1 {
		aL = p
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aM == 0 {
		goto a6
	}
	if l2 != 0 {
		goto a7
	}
	if aM < 0 {
		goto a8
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ga = 0
	if base.B2i32(f9 == ga)|base.B2i32(aM <= ga) != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aO = Fn5230(m)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if aO == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	dr = Fn6037(m, aO, f9, aM, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if dr != 0 {
		goto a9
	}
ba:
	m.StepsLeft = b - 1
	Fn6044(m, aO)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
af:
	gb = 0
bb:
	d = gb
bc:
	if d == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 3644
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 3645
	gc = *(*int32)(unsafe.Add(a, uint32(d)))
	if gc != 0 {
		goto be
	}
bf:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bC != 0 {
		goto bg
	}
bh:
	if d == 0 {
		f5 = l1
		dn = d
		f6 = p
		goto ag
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if nd == 0 {
		f5 = l1
		dn = d
		f6 = p
		goto ag
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if gf == 0 {
		goto ah
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+44))
	if gg == 0 {
		goto ah
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int32, int32))(m, ne, 10465624)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
ah:
	m.StepsLeft = b - 1
	Fn6030(m, d)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+52)))
	if nh&1 != 0 {
		goto ai
	}
	ds = *(*int32)(unsafe.Add(a, uint32(gh)+16))
	gi = 8503333
	if base.B2i32(ds == gi)|0 != 0 {
		goto aj
	}
	if ds == 0 {
		goto bi
	}
	dt = ds
	du = gi
	dv = 3
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	gk = ni - gj
	if gk != 0 {
		gl = gk
		goto bk
	}
	if dv == 0 {
		goto aj
	}
	dw = 1
	if gj != 0 {
		dt = dt + dw
		du = du + dw
		dv = dv - dw
		goto bj
	}
aj:
	gl = 0
bk:
	gm = gl
bl:
	if gm != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn6026(m, d, 1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
ai:
	m.StepsLeft = b - 1
	Fn5223(m, d)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if gn == 0 {
		goto A
	}
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+48))
	if gp == 0 {
		goto A
	}
	nl = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if nl != 0 {
		goto A
	}
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gp].(func(*base.Module, int32))(m, nm)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 1
	dx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gq = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if no != 60 {
		goto ak
	}
	aj = dx
	I = gq
	bD = dx + 16
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if gr != 63 {
		goto bn
	}
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gH
	nD = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nD + gH
	gI = 0
	nE = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if nE&524288 != 0 {
		goto bo
	}
	gJ = 10000000
bp:
	m.StepsLeft = b - 1
	dF = Fn5226(m, d, 10451252, gI, gI, gJ)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if nG == 62 {
		goto bq
	}
br:
	if dF == 0 {
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if gM == 0 {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+80))
	if gN == 0 {
		goto B
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if nI != 0 {
		goto B
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gN].(func(*base.Module, int32, int32))(m, nJ, dF)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
B:
	nL = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int32))(m, dF)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn5223(m, d)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+52)))
	if nO&64 != 0 {
		aQ = aP
		goto al
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if 249 < nP-nQ {
		aQ = aP
		goto al
	}
	m.StepsLeft = b - 1
	nR = Fn6020(m, d)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = nT
al:
	gO = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if nU == 60 {
		aj = aQ
		I = gO
		bD = aQ + 16
		goto bm
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 7
	dG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+52)))
	if nV&64 != 0 {
		goto am
	}
	nW = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	if 249 < nW-nX {
		goto am
	}
	m.StepsLeft = b - 1
	nY = Fn6020(m, d)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
am:
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if 1 < n0 {
		f3 = l1
		n = d
		f4 = p
		goto an
	}
	J = l1
	c = d
	K = p
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	n1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if uint32(n1) <= uint32(w) {
		f3 = J
		n = c
		f4 = K
		goto an
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if n2 != 0 {
		goto ao
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if n3 != 60 {
		goto ao
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	switch dH - 47 {
	case 0:
		goto bt
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bu
	case 16:
		goto bv
	default:
	}
	if dH == 33 {
		goto bw
	}
bu:
	if uint32((dH|32-97)&255) <= 25 {
		goto bx
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if sD&67117056 != 0 {
		goto ap
	}
	sE = *(*int32)(unsafe.Add(a, _consts[27]))
	if sE == 0 {
		goto ap
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	kw = 8602613
	if e0 == kw {
		goto by
	}
	if e0 == 0 {
		goto bz
	}
	e1 = e0
	e2 = kw
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if kx != sF {
		goto bB
	}
	ky = 1
	if kx != 0 {
		e1 = e1 + ky
		e2 = e2 + ky
		goto bA
	}
	cA = 1
C:
	if cA != 0 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	Fn5222(m, c, 8480821)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	if kz == 0 {
		goto D
	}
	sI = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if sI != 0 {
		goto D
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	if kA == 0 {
		goto D
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kA].(func(*base.Module, int32, int32, int32))(m, sJ, 8664608, 1)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
D:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sL = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = sL + kB
	sM = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	*(*int32)(unsafe.Add(a, uint32(cB)+32)) = sM + kB
	Y = J
	u = c
	Z = K
f:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if dg&64 != 0 {
		bB = ap
		di = dg
		goto E
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if mv-tU < 501 {
		bB = ap
		di = dg
		goto E
	}
	tV = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if 499 < tV-mv {
		bB = ap
		di = dg
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if f1 == 0 {
		goto aq
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	tX = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dh = tW - tX
	if uint32(dh) < 81 {
		goto aq
	}
	tY = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.StepsLeft = b - 1
	f2 = Fn5127(m, tY, dh-80)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto bE
	}
	mz = dh
bF:
	tZ = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.StepsLeft = b - 1
	Fn5139(m, tZ, aK, mz)
	a = m.M
	b = m.StepsLeft
aq:
	mA = *(*int32)(unsafe.Add(a, uint32(u)+36))
	t0 = *(*int32)(unsafe.Add(a, uint32(mA)+52))
	bB = mA
	di = t0
E:
	if di&64 != 0 {
		goto ar
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if 249 < t1-t2 {
		goto ar
	}
	m.StepsLeft = b - 1
	t3 = Fn6020(m, u)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
ar:
	t5 = *(*int32)(unsafe.Add(a, uint32(u)+212))
	if t5 < 2 {
		J = Y
		c = u
		K = Z
		goto bs
	}
	f3 = Y
	n = u
	f4 = Z
an:
	mB = *(*int32)(unsafe.Add(a, uint32(n)+36))
	t6 = *(*int32)(unsafe.Add(a, uint32(mB)+16))
	t7 = *(*int32)(unsafe.Add(a, uint32(mB)+20))
	if uint32(t7) <= uint32(t6) {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn6021(m, n, 1)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(n)))
	if mP == 0 {
		goto as
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+52))
	if mQ == 0 {
		goto as
	}
	ul = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[mQ].(func(*base.Module, int32))(m, ul)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
as:
	f5 = f3
	dn = n
	f6 = f4
ag:
	un = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	m.StepsLeft = b - 1
	Fn6044(m, dn)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7394(m, l0+16, f5, un)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	aL = f6
l:
	m.G0 = aL + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
a6:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	aL = p
	goto l
a7:
	do = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	mW = Fn10596(m, do)
	a = m.M
	b = m.StepsLeft
	if mW != aM {
		goto bI
	}
	f7 = 0
	if do == f7 {
		dq = f7
		goto at
	}
	m.StepsLeft = b - 1
	aN = Fn5230(m)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if aN != 0 {
		goto bJ
	}
bK:
	dq = 0
at:
	d = dq
	goto bc
bI:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8447528, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	aL = p
	goto l
bJ:
	m.StepsLeft = b - 1
	dp = Fn6033(m, aN, do)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if dp != 0 {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	Fn6044(m, aN)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	m0 = Fn6055(m, aN, dp)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if 0 <= m0 {
		dq = aN
		goto at
	}
	m.StepsLeft = b - 1
	Fn6032(m, dp)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto bM
a8:
	f8 = 0
	m.StepsLeft = b - 1
	Fn10345(m, f8, 2, 8522985, f8)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aL = p
	goto l
a9:
	m.StepsLeft = b - 1
	m7 = Fn6055(m, aO, dr)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if 0 <= m7 {
		gb = aO
		goto bb
	}
	m.StepsLeft = b - 1
	Fn6032(m, dr)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto ba
bd:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aL = p
	goto l
be:
	*(*int32)(unsafe.Add(a, uint32(gc)+88)) = 3645
	nb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nb)+84)) = 3644
	goto bf
bg:
	if d == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = bC & 74000869
	gd = bC & 256
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = base.B2i32(int32(uint32(gd)>>8) == 0)
	if gd != 0 {
		goto bO
	}
bP:
	if bC&524288 == 0 {
		goto au
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if ge == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn5503(m, ge, 0)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 0
bN:
	goto bh
bO:
	nc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nc)+72)) = 2855
	goto bP
bi:
	gm = -1
	goto bl
bn:
	if gr != 33 {
		goto ak
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if bE != 45 {
		goto av
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if np != 45 {
		goto av
	}
	gs = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gs
	nq = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nq + gs
	m.StepsLeft = b - 1
	Fn5228(m, d)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto m
av:
	if uint32(bE-97) < 26 {
		goto bQ
	}
	gt = bE
bR:
	if gt != 68 {
		goto j
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if uint32(dy-97) < 26 {
		goto bS
	}
	gu = dy
bT:
	if gu != 79 {
		goto j
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if uint32(dz-97) < 26 {
		goto bU
	}
	gv = dz
bV:
	if gv != 67 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if uint32(dA-97) < 26 {
		goto bW
	}
	gw = dA
bX:
	if gw != 84 {
		goto j
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	if uint32(dB-97) < 26 {
		goto bY
	}
	gx = dB
bZ:
	if gx != 89 {
		goto j
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	if uint32(dC-97) < 26 {
		goto b0
	}
	gy = dC
b1:
	if gy != 80 {
		goto j
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if uint32(dD-97) < 26 {
		goto b2
	}
	gz = dD
b3:
	if gz != 69 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5227(m, d)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 4
	goto m
j:
	gA = 2
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gA
	nt = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nt + gA
	gB = 0
	nu = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if nu&524288 != 0 {
		goto b4
	}
	gC = 10000000
b5:
	m.StepsLeft = b - 1
	dE = Fn5226(m, d, 10451252, gB, gB, gC)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gD = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	if nw == 62 {
		goto b6
	}
b7:
	if dE == 0 {
		goto m
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if gF == 0 {
		goto F
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+80))
	if gG == 0 {
		goto F
	}
	ny = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if ny != 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gG].(func(*base.Module, int32, int32))(m, nz, dE)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
F:
	nB = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, dE)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto m
bQ:
	gt = bE & 95
	goto bR
bS:
	gu = dy & 95
	goto bT
bU:
	gv = dz & 95
	goto bV
bW:
	gw = dA & 95
	goto bX
bY:
	gx = dB & 95
	goto bZ
b0:
	gy = dC & 95
	goto b1
b2:
	gz = dD & 95
	goto b3
b4:
	gC = 1000000000
	goto b5
b6:
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = gD + gE
	nx = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = nx + gE
	goto b7
bo:
	gJ = 1000000000
	goto bp
bq:
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = gK + gL
	nH = *(*int32)(unsafe.Add(a, uint32(bG)+32))
	*(*int32)(unsafe.Add(a, uint32(bG)+32)) = nH + gL
	goto br
bw:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if uint32(de-97) < 26 {
		goto b8
	}
	mg = de
b9:
	if mg != 68 {
		goto k
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if uint32(fU-97) < 26 {
		goto ca
	}
	mh = fU
cb:
	if mh != 79 {
		goto k
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if uint32(fV-97) < 26 {
		goto cc
	}
	mi = fV
cd:
	if mi != 67 {
		goto k
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if uint32(fW-97) < 26 {
		goto ce
	}
	mj = fW
cf:
	if mj != 84 {
		goto k
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if uint32(fX-97) < 26 {
		goto cg
	}
	mk = fX
ch:
	if mk != 89 {
		goto k
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	if uint32(fY-97) < 26 {
		goto ci
	}
	ml = fY
cj:
	if ml != 80 {
		goto k
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if uint32(fZ-97) < 26 {
		goto ck
	}
	mm = fZ
cl:
	if mm != 69 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5227(m, c)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
ao:
	sN = m.G0
	cC = sN - 16
	m.G0 = cC
	kC = *(*int32)(unsafe.Add(a, uint32(c)+472))
	sO = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if sO <= 1 {
		goto cm
	}
	mb = J
	mc = c
	md = cC
	me = K
	mf = kC
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = mf
	m.G0 = md + 16
	Y = mb
	u = mc
	Z = me
	goto f
bv:
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + ij
	p4 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = p4 + ij
	ik = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if p5&524288 != 0 {
		goto co
	}
	il = 10000000
cp:
	m.StepsLeft = b - 1
	eh = Fn5226(m, c, 10451252, ik, ik, il)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	im = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	if p7 == 62 {
		goto cq
	}
cr:
	if eh == 0 {
		Y = J
		u = c
		Z = K
		goto f
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	if io == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(io)+80))
	if ip == 0 {
		goto G
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if p9 != 0 {
		goto G
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[ip].(func(*base.Module, int32, int32))(m, qa, eh)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
G:
	qc = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[qc].(func(*base.Module, int32))(m, eh)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
bt:
	n4 = m.G0
	L = n4 - 48
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gP = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gQ = 2
	dI = gP + gQ
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = dI
	gR = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = gR + gQ
	n5 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if uint32(n5) <= uint32(dI) {
		goto cs
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if gX == 62 {
		goto ct
	}
	if 26 <= uint32((gX|32-97)&255) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn5220(m, L+40, c, 0)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5223(m, c)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g5 = aR + 16
	dN = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if uint32(g6) <= uint32(dN) {
		dP = aR
		bJ = dN
		dQ = g5
		goto aw
	}
	ae = aR
	ad = dN
	aq = g5
	g7 = g6
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	g9 = g8 - 47
	if g9 != 0 {
		goto cw
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if op == 62 {
		hk = ae
		hl = ad
		hm = aq
		goto ax
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if oq == -1 {
		dP = ae
		bJ = ad
		dQ = aq
		goto aw
	}
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ad + ha
	or = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = or + ha
ay:
	m.StepsLeft = b - 1
	Fn5223(m, c)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hc = aS + 16
	dO = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if uint32(dO) < uint32(hd) {
		ae = aS
		ad = dO
		aq = hc
		g7 = hd
		goto cv
	}
	dP = aS
	bJ = dO
	dQ = hc
aw:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	dR = dP
	bK = bJ
	dS = dQ
	he = oA
cx:
	hf = he - 47
	if hf == 0 {
		goto cy
	}
	if hf != 15 {
		goto b
	}
	hg = dR
	hh = bK
	hi = dS
cz:
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hh + hj
	dT = hg
	ho = hj
cA:
	oC = *(*int32)(unsafe.Add(a, uint32(dT)+32))
	*(*int32)(unsafe.Add(a, uint32(dT)+32)) = oC + ho
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if oD&4 != 0 {
		goto cB
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if oG <= 0 {
		goto az
	}
	hr = 8509412
	if e == hr {
		goto cC
	}
	if e == 0 {
		goto cD
	}
	dU = e
	dV = hr
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hs != oH {
		goto cF
	}
	ht = 1
	if hs != 0 {
		dU = dU + ht
		dV = dV + ht
		goto cE
	}
	bL = 1
H:
	if bL != 0 {
		goto aA
	}
	hu = 8396716
	if e == hu {
		goto cG
	}
	if e == 0 {
		goto cH
	}
	dW = e
	dX = hu
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if hv != oI {
		goto cJ
	}
	hw = 1
	if hv != 0 {
		dW = dW + hw
		dX = dX + hw
		goto cI
	}
	bM = 1
I:
	if bM != 0 {
		goto aA
	}
	hx = 8602613
	if e == hx {
		goto cK
	}
	if e == 0 {
		goto cL
	}
	dY = e
	dZ = hx
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if hy != oJ {
		goto cN
	}
	hz = 1
	if hy != 0 {
		dY = dY + hz
		dZ = dZ + hz
		goto cM
	}
	bN = 1
J:
	if bN == 0 {
		goto az
	}
aA:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = oK - 1
b:
	m.G0 = L + 48
	Y = J
	u = c
	Z = K
	goto f
cs:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if n6&67117056 != 0 {
		goto aB
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if n7 == 0 {
		goto aB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	gS = 8602613
	if dJ == gS {
		goto cO
	}
	if dJ == 0 {
		goto cP
	}
	dK = dJ
	dL = gS
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if gT != n8 {
		goto cR
	}
	gU = 1
	if gT != 0 {
		dK = dK + gU
		dL = dL + gU
		goto cQ
	}
	bH = 1
K:
	if bH != 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	Fn5222(m, c, 8480821)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
aB:
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if gV == 0 {
		goto b
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if ob != 0 {
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+68))
	if gW == 0 {
		goto b
	}
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[gW].(func(*base.Module, int32, int32, int32))(m, oc, 8680981, 2)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	goto b
cO:
	bH = 1
	goto K
cP:
	bH = 0
	goto K
cR:
	bH = 0
	goto K
cS:
	m.StepsLeft = b - 1
	Fn5221(m, c, 8480821)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto cT
ct:
	gY = 3
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = gR + gY
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = gP + gY
	goto b
cu:
	gZ = 0
	oe = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if oe&524288 != 0 {
		goto cU
	}
	g0 = 10000000
cV:
	m.StepsLeft = b - 1
	dM = Fn5226(m, c, 10451252, gZ, gZ, g0)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	if og == 62 {
		goto cW
	}
cX:
	if dM == 0 {
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if g3 == 0 {
		goto L
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+80))
	if g4 == 0 {
		goto L
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if oi != 0 {
		goto L
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[g4].(func(*base.Module, int32, int32))(m, oj, dM)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
L:
	ol = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[ol].(func(*base.Module, int32))(m, dM)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto b
cU:
	g0 = 1000000000
	goto cV
cW:
	g2 = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = g1 + g2
	oh = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	*(*int32)(unsafe.Add(a, uint32(bI)+32)) = oh + g2
	goto cX
ax:
	hn = 2
	*(*int32)(unsafe.Add(a, uint32(hm))) = hl + hn
	dT = hk
	ho = hn
	goto cA
cy:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if oB != 62 {
		goto b
	}
	hk = dR
	hl = bK
	hm = dS
	goto ax
cY:
	os = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if os == -1 {
		dR = ae
		bK = ad
		dS = aq
		he = g8
		goto cx
	}
	if 249 < g7-ad {
		goto aC
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if ot&64 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	ou = Fn6020(m, c)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
aC:
	m.StepsLeft = b - 1
	Fn5224(m, L+40, c, L+36)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if hb == 0 {
		goto ay
	}
	ox = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[ox].(func(*base.Module, int32))(m, hb)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	goto ay
cw:
	if g9 != 15 {
		goto cY
	}
	hg = ae
	hh = ad
	hi = aq
	goto cz
cB:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if hp == 0 {
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+60))
	if hq == 0 {
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[hq].(func(*base.Module, int32, int32))(m, oE, e)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto b
az:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d0 = hA<<2 - 4
	hB = hA + 1
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = hB - 1
	if hC <= 0 {
		goto c0
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d1 = *(*int32)(unsafe.Add(a, uint32(oL+d0)))
	if e == d1 {
		goto c1
	}
	if e == 0 {
		goto c2
	}
	if d1 == 0 {
		goto c3
	}
	d2 = e
	d3 = d1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if hD != oM {
		goto c5
	}
	hE = 1
	if hD != 0 {
		d2 = d2 + hE
		d3 = d3 + hE
		goto c4
	}
	aT = 1
r:
	if aT == 0 {
		d0 = d0 - 4
		hB = hC
		goto cZ
	}
	oN = m.G0
	aU = oN - 16
	m.G0 = aU
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if oO&4 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	oP = Fn5025(m, 8401444, e)
	a = m.M
	b = m.StepsLeft
	if oP != 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	oR = Fn5025(m, 8570492, e)
	a = m.M
	b = m.StepsLeft
	if oR != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	oT = Fn5025(m, 8519678, e)
	a = m.M
	b = m.StepsLeft
	if oT != 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	oV = Fn5025(m, 8461683, e)
	a = m.M
	b = m.StepsLeft
	if oV != 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	oX = Fn5025(m, 8602612, e)
	a = m.M
	b = m.StepsLeft
	if oX != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	oZ = Fn5025(m, 8396415, e)
	a = m.M
	b = m.StepsLeft
	if oZ != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	o1 = Fn5025(m, 8410787, e)
	a = m.M
	b = m.StepsLeft
	if o1 != 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	o3 = Fn5025(m, 8557413, e)
	a = m.M
	b = m.StepsLeft
	if o3 != 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	o5 = Fn5025(m, 8602613, e)
	a = m.M
	b = m.StepsLeft
	if o5 != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	o7 = Fn5025(m, 8396716, e)
	a = m.M
	b = m.StepsLeft
	if o7 != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	o9 = Fn5025(m, 8509412, e)
	a = m.M
	b = m.StepsLeft
	if o9 != 0 {
		goto dg
	}
	hF = 10451000
dh:
	pa = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	R = pa
d:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bO = hG<<2 - 4
	hH = hG + 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = hH - 1
	if hI <= 0 {
		goto s
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d4 = *(*int32)(unsafe.Add(a, uint32(pb+bO)))
	if e == d4 {
		goto dj
	}
	if e == 0 {
		goto dk
	}
	if d4 == 0 {
		goto dl
	}
	d5 = e
	d6 = d4
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if hJ != pc {
		goto dn
	}
	hK = 1
	if hJ != 0 {
		d5 = d5 + hK
		d6 = d6 + hK
		goto dm
	}
	aV = 1
t:
	if aV != 0 {
		goto do
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+196))
	S = *(*int32)(unsafe.Add(a, uint32(pt+bO)))
	m.StepsLeft = b - 1
	pu = Fn5025(m, 8401444, S)
	a = m.M
	b = m.StepsLeft
	if pu != 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	pw = Fn5025(m, 8570492, S)
	a = m.M
	b = m.StepsLeft
	if pw != 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	py = Fn5025(m, 8519678, S)
	a = m.M
	b = m.StepsLeft
	if py != 0 {
		goto dr
	}
	m.StepsLeft = b - 1
	pA = Fn5025(m, 8461683, S)
	a = m.M
	b = m.StepsLeft
	if pA != 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	pC = Fn5025(m, 8602612, S)
	a = m.M
	b = m.StepsLeft
	if pC != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	pE = Fn5025(m, 8396415, S)
	a = m.M
	b = m.StepsLeft
	if pE != 0 {
		goto du
	}
	m.StepsLeft = b - 1
	pG = Fn5025(m, 8410787, S)
	a = m.M
	b = m.StepsLeft
	if pG != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	pI = Fn5025(m, 8557413, S)
	a = m.M
	b = m.StepsLeft
	if pI != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	pK = Fn5025(m, 8602613, S)
	a = m.M
	b = m.StepsLeft
	if pK != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	pM = Fn5025(m, 8396716, S)
	a = m.M
	b = m.StepsLeft
	if pM != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	pO = Fn5025(m, 8509412, S)
	a = m.M
	b = m.StepsLeft
	if pO != 0 {
		goto dz
	}
	h2 = 10451000
dA:
	pP = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	T = pP
e:
	if T <= R {
		bO = bO - 4
		hH = hI
		goto di
	}
s:
	m.G0 = aU + 16
	bT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bT == 0 {
		goto b
	}
	if bT == e {
		goto dB
	}
	if bT == 0 {
		goto dC
	}
	if e == 0 {
		goto dD
	}
	ed = bT
	ee = e
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if h3 != pQ {
		goto dF
	}
	h4 = 1
	if h3 != 0 {
		ed = ed + h4
		ee = ee + h4
		goto dE
	}
	aY = 1
u:
	if aY == 0 {
		goto dG
	}
dH:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bU == 0 {
		goto b
	}
	if bU == e {
		goto dI
	}
	if bU == 0 {
		goto dJ
	}
	if e == 0 {
		goto dK
	}
	ef = bU
	eg = e
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if h7 != pS {
		goto dM
	}
	h8 = 1
	if h7 != 0 {
		ef = ef + h8
		eg = eg + h8
		goto dL
	}
	aZ = 1
v:
	if aZ == 0 {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h9 == 0 {
		goto M
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if pT == 0 {
		goto M
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(bV))) = h9
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pU = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(bW)+36))
	pW = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	pX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = pV + pW - pX
	m.StepsLeft = b - 1
	Fn6048(m, c, bV)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if bX <= 0 {
		goto M
	}
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bX - ia
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if bX != ia {
		goto dN
	}
	ib = 0
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = ib
M:
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic == 0 {
		goto aD
	}
	id = *(*int32)(unsafe.Add(a, uint32(ic)+60))
	if id == 0 {
		goto aD
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[id].(func(*base.Module, int32, int32))(m, p0, e)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bY <= 0 {
		goto b
	}
	ie = 1
	ig = bY - ie
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bY != ie {
		goto dP
	}
	ii = 0
dQ:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ii
	*(*int32)(unsafe.Add(a, uint32(ih+ig<<2))) = 0
	goto b
cC:
	bL = 1
	goto H
cD:
	bL = 0
	goto H
cF:
	bL = 0
	goto H
cG:
	bM = 1
	goto I
cH:
	bM = 0
	goto I
cJ:
	bM = 0
	goto I
cK:
	bN = 1
	goto J
cL:
	bN = 0
	goto J
cN:
	bN = 0
	goto J
c0:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = e
	m.StepsLeft = b - 1
	Fn6015(m, c, 5, 76, 2, e, bZ, bZ, bZ, 8736218, L+16)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto b
c1:
	aT = 1
	goto r
c2:
	aT = 0
	goto r
c3:
	aT = 0
	goto r
c5:
	aT = 0
	goto r
c6:
	oQ = *(*int32)(unsafe.Add(a, _consts[28]))
	R = oQ
	goto d
c7:
	oS = *(*int32)(unsafe.Add(a, _consts[29]))
	R = oS
	goto d
c8:
	oU = *(*int32)(unsafe.Add(a, _consts[30]))
	R = oU
	goto d
c9:
	oW = *(*int32)(unsafe.Add(a, _consts[31]))
	R = oW
	goto d
da:
	oY = *(*int32)(unsafe.Add(a, _consts[32]))
	R = oY
	goto d
db:
	o0 = *(*int32)(unsafe.Add(a, _consts[33]))
	R = o0
	goto d
dc:
	o2 = *(*int32)(unsafe.Add(a, _consts[34]))
	R = o2
	goto d
dd:
	o4 = *(*int32)(unsafe.Add(a, _consts[35]))
	R = o4
	goto d
de:
	o6 = *(*int32)(unsafe.Add(a, _consts[36]))
	R = o6
	goto d
df:
	o8 = *(*int32)(unsafe.Add(a, _consts[37]))
	R = o8
	goto d
dg:
	hF = 10450992
	goto dh
dj:
	aV = 1
	goto t
dk:
	aV = 0
	goto t
dl:
	aV = 0
	goto t
dn:
	aV = 0
	goto t
do:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if e == d7 {
		goto dR
	}
	if e == 0 {
		goto dS
	}
	if d7 == 0 {
		goto dT
	}
	d8 = e
	d9 = d7
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if hL != pd {
		goto dV
	}
	hM = 1
	if hL != 0 {
		d8 = d8 + hM
		d9 = d9 + hM
		goto dU
	}
	aW = 1
w:
	if aW != 0 {
		goto s
	}
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if hN == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	hO = Fn10573(m, hN, 10419792, 100, 40, 2856)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if hO == 0 {
		goto N
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+5)))
	if pf != 3 {
		goto N
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(aU))) = e
	hQ = 0
	m.StepsLeft = b - 1
	Fn6015(m, c, 5, 76, 2, e, hP, hQ, hQ, 8735036, aU)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
N:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hR == 0 {
		goto O
	}
	ph = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ph == 0 {
		goto O
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(bP))) = hR
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pi = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(bQ)+36))
	pk = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = pj + pk - pl
	m.StepsLeft = b - 1
	Fn6048(m, c, bP)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if bR <= 0 {
		goto O
	}
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bR - hS
	pn = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if bR != hS {
		goto dX
	}
	hT = 0
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = hT
O:
	hU = *(*int32)(unsafe.Add(a, uint32(c)))
	if hU == 0 {
		goto aE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+60))
	if hV == 0 {
		goto aE
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	m.T0[hV].(func(*base.Module, int32, int32))(m, po, pp)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 0 < bS {
		goto dZ
	}
d0:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if e == ea {
		goto d1
	}
	if e == 0 {
		goto d2
	}
	if ea == 0 {
		goto d3
	}
	eb = e
	ec = ea
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if h0 != ps {
		goto d5
	}
	h1 = 1
	if h0 != 0 {
		eb = eb + h1
		ec = ec + h1
		goto d4
	}
	aX = 1
x:
	if aX == 0 {
		goto dW
	}
	goto s
dR:
	aW = 1
	goto w
dS:
	aW = 0
	goto w
dT:
	aW = 0
	goto w
dV:
	aW = 0
	goto w
dX:
	hT = pn + bR*20 - 40
	goto dY
dZ:
	hW = 1
	hX = bS - hW
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bS != hW {
		goto d6
	}
	hZ = 0
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = hZ
	*(*int32)(unsafe.Add(a, uint32(hY+hX<<2))) = 0
	goto d0
d6:
	pr = *(*int32)(unsafe.Add(a, uint32(hY+bS<<2-8)))
	hZ = pr
	goto d7
d1:
	aX = 1
	goto x
d2:
	aX = 0
	goto x
d3:
	aX = 0
	goto x
d5:
	aX = 0
	goto x
dp:
	pv = *(*int32)(unsafe.Add(a, _consts[28]))
	T = pv
	goto e
dq:
	px = *(*int32)(unsafe.Add(a, _consts[29]))
	T = px
	goto e
dr:
	pz = *(*int32)(unsafe.Add(a, _consts[30]))
	T = pz
	goto e
ds:
	pB = *(*int32)(unsafe.Add(a, _consts[31]))
	T = pB
	goto e
dt:
	pD = *(*int32)(unsafe.Add(a, _consts[32]))
	T = pD
	goto e
du:
	pF = *(*int32)(unsafe.Add(a, _consts[33]))
	T = pF
	goto e
dv:
	pH = *(*int32)(unsafe.Add(a, _consts[34]))
	T = pH
	goto e
dw:
	pJ = *(*int32)(unsafe.Add(a, _consts[35]))
	T = pJ
	goto e
dx:
	pL = *(*int32)(unsafe.Add(a, _consts[36]))
	T = pL
	goto e
dy:
	pN = *(*int32)(unsafe.Add(a, _consts[37]))
	T = pN
	goto e
dz:
	h2 = 10450992
	goto dA
dB:
	aY = 1
	goto u
dC:
	aY = 0
	goto u
dD:
	aY = 0
	goto u
dF:
	aY = 0
	goto u
dG:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	h6 = 0
	m.StepsLeft = b - 1
	Fn6015(m, c, 5, 76, 2, e, h5, h6, h6, 8735036, L)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	goto dH
dI:
	aZ = 1
	goto v
dJ:
	aZ = 0
	goto v
dK:
	aZ = 0
	goto v
dM:
	aZ = 0
	goto v
dN:
	ib = pZ + bX*20 - 40
	goto dO
dP:
	p2 = *(*int32)(unsafe.Add(a, uint32(ih+bY<<2-8)))
	ii = p2
	goto dQ
co:
	il = 1000000000
	goto cp
cq:
	in = 1
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = im + in
	p8 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	*(*int32)(unsafe.Add(a, uint32(b0)+32)) = p8 + in
	goto cr
bx:
	a0 = 0
	qe = m.G0
	g = qe - 112
	m.G0 = g
	if c == a0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if U == 0 {
		goto g
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if qf == 0 {
		goto d8
	}
	qh = *(*int32)(unsafe.Add(a, uint32(U)+28))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+16))
	qi = *(*int32)(unsafe.Add(a, uint32(U)+36))
	qj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ir = iq
	is = qh
	it = iq + qi - qj
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 0
	iu = 1
	iv = ir + iu
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = iv
	qk = *(*int32)(unsafe.Add(a, uint32(U)+32))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = qk + iu
	ql = *(*int32)(unsafe.Add(a, uint32(c)+304))
	qm = *(*int32)(unsafe.Add(a, uint32(c)+300))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+52)))
	if qn&64 != 0 {
		goto aF
	}
	qo = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if 249 < qo-iv {
		goto aF
	}
	m.StepsLeft = b - 1
	qp = Fn6020(m, c)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
aF:
	m.StepsLeft = b - 1
	Fn5220(m, g+72, c, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if o == 0 {
		goto y
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if qs&4 != 0 {
		b8 = a0
		goto P
	}
	m.StepsLeft = b - 1
	Fn5221(m, c, o)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5222(m, c, o)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 0 < qv {
		goto ea
	}
	iA = a0
eb:
	iB = 8602613
	if o == iB {
		goto ec
	}
	if o == 0 {
		goto ed
	}
	el = o
	em = iB
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if iC != qA {
		goto ef
	}
	iD = 1
	if iC != 0 {
		el = el + iD
		em = em + iD
		goto ee
	}
	b3 = 1
Q:
	if b3 == 0 {
		a1 = iA
		goto aG
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	m.StepsLeft = b - 1
	Fn6015(m, c, 5, 800, 2, o, b4, b4, b4, 8739385, g+32)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	iE = 1
	qC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qC + iE
	a1 = iE
aG:
	iF = 8396716
	if o == iF {
		goto eg
	}
	if o == 0 {
		goto eh
	}
	en = o
	eo = iF
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if iG != qD {
		goto ej
	}
	iH = 1
	if iG != 0 {
		en = en + iH
		eo = eo + iH
		goto ei
	}
	b5 = 1
R:
	if b5 == 0 {
		b8 = a1
		goto P
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if qE <= 0 {
		b8 = a1
		goto P
	}
	ep = a0
	iI = 0
	iJ = a1
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(qF+ep)))
	iK = 8396716
	if eq == iK {
		goto el
	}
	if eq == 0 {
		goto em
	}
	er = eq
	es = iK
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if iL != qG {
		goto eo
	}
	iM = 1
	if iL != 0 {
		er = er + iM
		es = es + iM
		goto en
	}
	b6 = 1
S:
	if b6 != 0 {
		goto ep
	}
	et = iJ
eq:
	iO = iI + 1
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if iO < qJ {
		ep = ep + 4
		iI = iO
		iJ = et
		goto ek
	}
	b8 = et
P:
	m.StepsLeft = b - 1
	Fn5223(m, c)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iP = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if uint32(iQ) <= uint32(iP) {
		goto y
	}
	N = 0
	ca = b9
	s = qm
	iR = b9 + 16
	iS = iQ
	a2 = iP
	V = ql
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	iT = qL - 47
	if iT != 0 {
		goto es
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	if q3 == 62 {
		goto z
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if 1 < q4 {
		goto z
	}
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(iR))) = a2 + i4
	q5 = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	*(*int32)(unsafe.Add(a, uint32(ca)+32)) = q5 + i4
	a3 = N
	a4 = s
	ce = V
T:
	m.StepsLeft = b - 1
	Fn5223(m, c)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if uint32(i5) < uint32(i6) {
		N = a3
		ca = cf
		s = a4
		iR = cf + 16
		iS = i6
		a2 = i5
		V = ce
		goto er
	}
	am = a3
	an = a4
n:
	if base.B2i32(an == 0)|base.B2i32(am < 2) != 0 {
		goto y
	}
	eW = an + 4
	j1 = 1
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if j2 != 0 {
		goto eu
	}
ev:
	j3 = j1 + 2
	if j3 < am {
		eW = eW + 8
		j1 = j3
		goto et
	}
y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if cq == 0 {
		goto g
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if r2 == 0 {
		goto U
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if j4 < a7 {
		goto ew
	}
	if a7 <= 0 {
		goto ex
	}
	if 107374182 < uint32(a7) {
		goto ey
	}
	j5 = 1
	eX = int32(uint32(a7+j5)>>(uint(j5)%32)) + a7
ez:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	r5 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	eY = m.T0[r5].(func(*base.Module, int32, int32) int32)(m, r4, eX*20)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	if eY == 0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = eY
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	j6 = eY
	j7 = r8
eB:
	j8 = 20
	cr = j6 + j7*j8
	*(*int64)(unsafe.Add(a, uint32(cr)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = is
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = it
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = j9 + 1
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = r9 + j9*j8
U:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ka = sb - 47
	if ka != 0 {
		goto eC
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1)))
	if sc != 62 {
		goto g
	}
	kb = 2
	kc = cs + kb
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = kc
	sd = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = sd + kb
	kd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if kd == 0 {
		goto V
	}
	se = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if se == 0 {
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+448))
	sf = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = sf
	*(*int32)(unsafe.Add(a, uint32(ct))) = kd
	sg = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	sh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = sg + kc - sh
	m.StepsLeft = b - 1
	Fn6048(m, c, ct)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if cu <= 0 {
		goto V
	}
	ke = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = cu - ke
	sj = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if cu != ke {
		goto eD
	}
	kf = 0
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = kf
V:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if sk&4 != 0 {
		goto W
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if kg == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+60))
	if kh == 0 {
		goto W
	}
	sl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kh].(func(*base.Module, int32, int32))(m, sl, cq)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cv <= 0 {
		goto g
	}
	ki = 1
	kj = cv - ki
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cv != ki {
		goto eF
	}
	kl = 0
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = kl
	*(*int32)(unsafe.Add(a, uint32(kk+kj<<2))) = 0
g:
	m.G0 = g + 112
	Y = J
	u = c
	Z = K
	goto f
d8:
	qg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ir = qg
	is = a0
	it = 0
	goto d9
ea:
	iw = 8509412
	if o == iw {
		goto eH
	}
	if o == 0 {
		goto eI
	}
	ei = o
	ej = iw
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if ix != qw {
		goto eK
	}
	iy = 1
	if ix != 0 {
		ei = ei + iy
		ej = ej + iy
		goto eJ
	}
	b1 = 1
X:
	if b1 != 0 {
		goto eL
	}
	ek = 0
eM:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if qz == 1 {
		a1 = ek
		goto aG
	}
	iA = ek
	goto eb
eH:
	b1 = 1
	goto X
eI:
	b1 = 0
	goto X
eK:
	b1 = 0
	goto X
eL:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = o
	m.StepsLeft = b - 1
	Fn6015(m, c, 5, 800, 2, o, b2, b2, b2, 8739344, g+48)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qy + iz
	ek = iz
	goto eM
ec:
	b3 = 1
	goto Q
ed:
	b3 = 0
	goto Q
ef:
	b3 = 0
	goto Q
eg:
	b5 = 1
	goto R
eh:
	b5 = 0
	goto R
ej:
	b5 = 0
	goto R
el:
	b6 = 1
	goto S
em:
	b6 = 0
	goto S
eo:
	b6 = 0
	goto S
ep:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	m.StepsLeft = b - 1
	Fn6015(m, c, 5, 800, 2, o, b7, b7, b7, 8739303, g+16)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qI + iN
	et = iN
	goto eq
eN:
	if N < 3 {
		goto eO
	}
	W = 4
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = 1
	if uint32(int32(uint32(W)>>(uint(i7)%32))) < uint32(int32(uint32(N)>>1)) {
		W = W << (uint(i7) % 32)
		goto eP
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if uint32(W) <= uint32(q7) {
		goto eQ
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	i8 = W << 2
	ra = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	ey = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, q9, i8)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if ey == 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = ey
	ez = i8
	i9 = ey
eS:
	if ez != 0 {
		goto eT
	}
eU:
	eA = 0
	a5 = eA
	eB = eA
	eC = eA
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+492))
	rc = *(*int32)(unsafe.Add(a, uint32(c)+340))
	eD = 2
	rd = *(*int32)(unsafe.Add(a, uint32(rc+eB<<(uint(eD)%32))))
	jb = (rd | -2147483648) & (W - 1)
	eE = s + eC<<(uint(eD)%32)
	jc = *(*int32)(unsafe.Add(a, uint32(eE)))
	cg = ja + jb<<(uint(eD)%32)
	jd = jb
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eF < 0 {
		goto eX
	}
	ch = jd + 1
	re = base.B2i32(uint32(ch) < uint32(W))
	if uint32(ch) < uint32(W) {
		goto eY
	}
	je = 0
eZ:
	if uint32(ch) < uint32(W) {
		goto e0
	}
	jf = ja
e1:
	rf = *(*int32)(unsafe.Add(a, uint32(c)+300))
	rg = *(*int32)(unsafe.Add(a, uint32(rf+eF<<2)))
	if jc != rg {
		cg = jf
		jd = je
		goto eW
	}
	if eF == 2147483647 {
		goto aH
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	ri = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[ri].(func(*base.Module, int32))(m, rh)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	eG = a5
e2:
	ji = eC + 2
	if ji < N {
		a5 = eG
		eB = eB + 1
		eC = ji
		goto eV
	}
	af = eG
e3:
	if af <= 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(s+af<<2))) = 0
	rl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(rl)+52)))
	if rm&1 != 0 {
		goto i
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if base.B2i32(eH == 0)|base.B2i32(eH != jj) != 0 {
		eL = eH
		eM = jj
		goto aI
	}
	eI = o + 1
	eJ = 8609021
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if ci == 0 {
		eL = ci
		eM = eK
		goto aI
	}
	jk = 1
	if ci == eK {
		eI = eI + jk
		eJ = eJ + jk
		goto e4
	}
	eL = ci
	eM = eK
aI:
	if eL-eM != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(s)))
	if jl == 0 {
		goto i
	}
	jm = 0
	cj = s + 8
	a6 = jm
	aa = jl
	ck = jm
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cj-4)))
	if ar == 0 {
		cl = a6
		cm = ck
		goto aJ
	}
	jn = 8401395
	if aa != jn {
		goto e6
	}
e7:
	jr = 0
e8:
	js = jr
e9:
	if js != 0 {
		goto aK
	}
	jt = 8549171
	if ar != jt {
		goto fa
	}
fb:
	jx = 0
fc:
	jy = jx
fd:
	if jy != 0 {
		goto aK
	}
	cl = a6
	cm = 1
aJ:
	jN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jN != 0 {
		cj = cj + 8
		a6 = cl
		aa = jN
		ck = cm
		goto e5
	}
	cn = cl
	jO = cm
fe:
	jP = 0
	if base.B2i32(jO == jP)|base.B2i32(cn == jP) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	rB = Fn5143(m, cn, g+72)
	a = m.M
	b = m.StepsLeft
	if rB == 0 {
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	rC = *(*int32)(unsafe.Add(a, uint32(g)+76))
	m.StepsLeft = b - 1
	jR = Fn5021(m, cn+jQ, rC-jQ)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if jR != 0 {
		al = jR
		goto aL
	}
	m.StepsLeft = b - 1
	Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
i:
	if b8 != 0 {
		goto ff
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if rU&4 == 0 {
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cp <= 0 {
		goto aM
	}
	jV = 1
	jW = cp - jV
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cp != jV {
		goto fg
	}
	jY = 0
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = jY
	*(*int32)(unsafe.Add(a, uint32(jX+jW<<2))) = 0
aM:
	m.StepsLeft = b - 1
	Fn5225(m, c, o)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if jZ == 0 {
		goto fi
	}
	eV = *(*int32)(unsafe.Add(a, uint32(jZ)+56))
	if eV == 0 {
		goto fj
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 0 {
		goto fk
	}
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32, int32))(m, j0, o, 0)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	goto y
z:
	goto eN
es:
	if iT == 15 {
		goto z
	}
	qM = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if 2 <= qM {
		goto z
	}
	if 249 < iS-a2 {
		goto aN
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	if qN&64 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	qO = Fn6020(m, c)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
aN:
	m.StepsLeft = b - 1
	Fn5224(m, g+72, c, g+68)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if iU != 0 {
		goto fl
	}
	ew = s
fm:
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if iZ == 0 {
		a3 = N
		a4 = ew
		ce = V
		goto T
	}
	qZ = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[qZ].(func(*base.Module, int32))(m, iZ)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	a3 = N
	a4 = ew
	ce = V
	goto T
aO:
	cd = 2
	i3 = ex + N<<(uint(cd)%32)
	*(*int32)(unsafe.Add(a, uint32(i3))) = iU
	q1 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(i3+4))) = q1
	q2 = base.I32_div_s(N, cd)
	*(*int32)(unsafe.Add(a, uint32(i1+q2<<(uint(cd)%32)))) = qR
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 0
	a3 = N + cd
	a4 = ex
	ce = i2
	goto T
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = eu
	i0 = cb << 1
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = i0
	ex = cc
	i1 = eu
	i2 = i0
	goto aO
fl:
	qR = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if N+4 <= V {
		goto fo
	}
	if V <= 0 {
		goto fp
	}
	if 99999999 < uint32(V) {
		ev = s
		goto aP
	}
	iV = 100000000
	iW = 1
	iX = int32(uint32(V+iW) >> (uint(iW) % 32))
	if uint32(iV-iX) < uint32(V) {
		goto fq
	}
	iY = iX + V
fr:
	cb = iY
fs:
	qT = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	cc = m.T0[qT].(func(*base.Module, int32, int32) int32)(m, s, cb<<3)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if cc == 0 {
		ev = s
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = cc
	qV = *(*int32)(unsafe.Add(a, uint32(c)+340))
	qW = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	eu = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, qV, cb<<2)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	if eu != 0 {
		goto fn
	}
	ev = cc
aP:
	m.StepsLeft = b - 1
	Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	ew = ev
	goto fm
fo:
	qS = *(*int32)(unsafe.Add(a, uint32(c)+340))
	ex = s
	i1 = qS
	i2 = V
	goto aO
fp:
	cb = 11
	goto fs
fq:
	iY = iV
	goto fr
eR:
	m.StepsLeft = b - 1
	Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	am = N
	an = s
	goto n
eO:
	af = N
	goto e3
eQ:
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	ez = W << 2
	i9 = q8
	goto eS
eT:
	base.MemoryFill(m, i9, int32(255), ez)
	goto eU
aH:
	jg = 2
	jh = s + a5<<(uint(jg)%32)
	*(*int32)(unsafe.Add(a, uint32(jh))) = jc
	rk = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	*(*int32)(unsafe.Add(a, uint32(jh+4))) = rk
	eG = a5 + jg
	goto e2
eX:
	*(*int32)(unsafe.Add(a, uint32(cg))) = a5
	goto aH
eY:
	je = ch
	goto eZ
e0:
	jf = cg + 4
	goto e1
aL:
	rF = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(g)+80)) = uint8(rF)
	uq = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = uq
	rG = *(*int32)(unsafe.Add(a, uint32(c)+512))
	rH = *(*int32)(unsafe.Add(a, uint32(c)+516))
	m.StepsLeft = b - 1
	jS = Fn5239(m, al, 5, rG, rH, g+108)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	if jS != 0 {
		goto ft
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if jT == 0 {
		goto aQ
	}
	jU = 8
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = jU
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = jU
	m.StepsLeft = b - 1
	rK = Fn5242(m, jT, g+99, g+88, g+72, g+92, 1)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	rM = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	Fn5245(m, rM)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if rK != 0 {
		goto Y
	}
	rO = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if rO != 8 {
		goto Y
	}
	rP = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if rP != 8 {
		goto Y
	}
	ur = *(*int64)(unsafe.Add(a, uint32(g)+72))
	us = *(*int64)(unsafe.Add(a, uint32(g)+99))
	if ur == us {
		goto aQ
	}
Y:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	m.StepsLeft = b - 1
	Fn6015(m, c, 5, 32, 2, al, co, co, co, 8556811, g)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
fu:
	rR = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[rR].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto i
aK:
	jz = 8421909
	if aa != jz {
		goto fv
	}
fw:
	jD = 0
fx:
	jE = jD
fy:
	if jE == 0 {
		goto fz
	}
	jG = 8412904
	if aa != jG {
		goto fA
	}
fB:
	jK = 0
fC:
	jL = jK
fD:
	if jL != 0 {
		goto fE
	}
	jM = ar
fF:
	cl = jM
	cm = ck
	goto aJ
e6:
	if aa == 0 {
		goto fG
	}
	eN = aa
	eO = jn
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn)+uint32(_consts[42]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+uint32(_consts[42]))))
	jp = ro - rp
	if jp != 0 {
		jr = jp
		goto e8
	}
	jq = 1
	if jo != 0 {
		eN = eN + jq
		eO = eO + jq
		goto fH
	}
	goto e7
fG:
	js = -1
	goto e9
fa:
	if ar == 0 {
		goto fI
	}
	eP = ar
	eQ = jt
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[42]))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[42]))))
	jv = rr - rs
	if jv != 0 {
		jx = jv
		goto fc
	}
	jw = 1
	if ju != 0 {
		eP = eP + jw
		eQ = eQ + jw
		goto fJ
	}
	goto fb
fI:
	jy = -1
	goto fd
fv:
	if aa == 0 {
		goto fK
	}
	eR = aa
	eS = jz
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[42]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[42]))))
	jB = ru - rv
	if jB != 0 {
		jD = jB
		goto fx
	}
	jC = 1
	if jA != 0 {
		eR = eR + jC
		eS = eS + jC
		goto fL
	}
	goto fw
fK:
	jE = -1
	goto fy
fz:
	m.StepsLeft = b - 1
	jF = Fn5022(m, ar)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if jF != 0 {
		al = jF
		goto aL
	}
	m.StepsLeft = b - 1
	Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	cn = a6
	jO = ck
	goto fe
fA:
	if aa == 0 {
		goto fM
	}
	eT = aa
	eU = jG
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(ry)+uint32(_consts[42]))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[42]))))
	jI = rz - rA
	if jI != 0 {
		jK = jI
		goto fC
	}
	jJ = 1
	if jH != 0 {
		eT = eT + jJ
		eU = eU + jJ
		goto fN
	}
	goto fB
fM:
	jL = -1
	goto fD
fE:
	jM = a6
	goto fF
aQ:
	m.StepsLeft = b - 1
	Fn6031(m, c, al)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto i
ft:
	m.StepsLeft = b - 1
	Fn6018(m, c, jS, al)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto fu
ff:
	am = af
	an = s
	goto n
fg:
	rV = *(*int32)(unsafe.Add(a, uint32(jX+cp<<2-8)))
	jY = rV
	goto fh
fi:
	am = af
	an = s
	goto n
fj:
	am = af
	an = s
	goto n
fk:
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32, int32))(m, j0, o, s)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	am = af
	an = s
	goto n
eu:
	r0 = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[r0].(func(*base.Module, int32))(m, j2)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	goto ev
ey:
	m.StepsLeft = b - 1
	Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto U
ew:
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	j6 = r3
	j7 = j4
	goto eB
ex:
	eX = 5
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto U
fO:
	km = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cs + km
	so = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = so + km
	m.StepsLeft = b - 1
	eZ = Fn10573(m, cq, 10419792, 100, 40, 2856)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	if eZ != 0 {
		goto fP
	}
fQ:
	goto g
eC:
	if ka == 15 {
		goto fO
	}
	goto g
eD:
	kf = sj + cu*20 - 40
	goto eE
eF:
	sn = *(*int32)(unsafe.Add(a, uint32(kk+cv<<2-8)))
	kl = sn
	goto eG
fP:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+7)))
	if sq == 0 {
		sC = *(*int32)(unsafe.Add(a, uint32(eZ)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+472)) = sC
		goto fQ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if kn == 0 {
		goto Z
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if sr == 0 {
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(cw))) = kn
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ss = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	su = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	sv = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = st + su - sv
	m.StepsLeft = b - 1
	Fn6048(m, c, cw)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if cy <= 0 {
		goto Z
	}
	ko = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = cy - ko
	sx = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if cy != ko {
		goto fR
	}
	kp = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = kp
Z:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if sy&4 != 0 {
		goto aa
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	if kq == 0 {
		goto aa
	}
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+60))
	if kr == 0 {
		goto aa
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kr].(func(*base.Module, int32, int32))(m, sz, cq)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cz <= 0 {
		goto g
	}
	ks = 1
	kt = cz - ks
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cz != ks {
		goto fT
	}
	kv = 0
fU:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = kv
	*(*int32)(unsafe.Add(a, uint32(ku+kt<<2))) = 0
	goto g
fR:
	kp = sx + cy*20 - 40
	goto fS
fT:
	sB = *(*int32)(unsafe.Add(a, uint32(ku+cz<<2-8)))
	kv = sB
	goto fU
by:
	cA = 1
	goto C
bz:
	cA = 0
	goto C
bB:
	cA = 0
	goto C
bC:
	m.StepsLeft = b - 1
	Fn5221(m, c, 8480821)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto bD
cm:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sP = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	sQ = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	sR = *(*int32)(unsafe.Add(a, uint32(cD)+32))
	a8 = J
	x = c
	e3 = 0
	e4 = kC
	t = cC
	y = cD
	a9 = K
	e5 = sR
	e6 = sP & 64
	e7 = sQ
	ba = cC + 13
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = kD
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = kD
	bb = *(*int32)(unsafe.Add(a, uint32(y)+16))
	sS = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if 1 < sS {
		goto fW
	}
	sT = *(*int32)(unsafe.Add(a, uint32(y)+20))
	e9 = 0
	bc = bb
	bd = sT - bb
	cE = bb
	be = e9
	f = e4
	k = e9
	l = e9
	bf = e5
	q = 8762000
	cF = e6
	j = e7
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 < uint32(bd) {
		goto fY
	}
	if cF != 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bc
	m.StepsLeft = b - 1
	sU = Fn6020(m, x)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kE = cE - bc + fa
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = kE
	sW = *(*int32)(unsafe.Add(a, uint32(y)+20))
	kF = sW - fa
	fb = fa
	fc = kF
	fd = kE
	fe = base.B2i32(bd == kF)
f0:
	if fc != 0 {
		goto f1
	}
	av = fb
	aw = 0
	ax = 1
	ay = fd
	az = f
	aA = k
	aB = l
	aC = bf
	aD = q
	aE = fe
	aF = j
o:
	c4 = a8
	c5 = av
	ag = x
	c6 = e3
	fz = aw
	fA = ax
	by = ay
	aG = az
	ah = aA
	X = t
	ai = y
	aH = aB
	c7 = a9
	c8 = aC
	fB = aD
	fC = aE
	c9 = aF
	da = ba
aR:
	if aH <= 0 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aH
	if ah&-32 == 128 {
		goto f3
	}
	if base.B2i32(ah <= 0)|base.B2i32(1114111 < uint32(ah))|base.B2i32(ah&2147481600 == 55296) != 0 {
		bz = 65533
		goto f4
	}
	aI = ah
f5:
	if aI < 128 {
		goto f6
	}
	if uint32(aI) < 2048 {
		goto f7
	}
	bz = aI
f4:
	tp = base.B2i32(uint32(bz) < 65536)
	if uint32(bz) < 65536 {
		goto f8
	}
	lC = 240
f9:
	if uint32(bz) < 65536 {
		goto ga
	}
	lD = 18
gb:
	fD = bz
	lE = lC
	bA = lD
gc:
	tq = int32(uint32(fD)>>(uint(bA)%32)) | lE
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(tq)
	fE = 6
	fF = 1
	lF = 255
	tr = base.I32_div_u_s((bA-fF)&lF, fE)
	lG = 2
	ts = base.I32_div_u_s((bA-lG)&lF+fF, fE)
	lH = ts + fF
	fG = bA - fE
	fH = da
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = int32(uint32(fD)>>(uint(fG)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(tt)
	lI = 1
	lJ = lH - lI
	if lJ != 0 {
		lH = lJ
		fG = fG - 6
		fH = fH + lI
		goto gd
	}
	lK = tr + lG
ge:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = lK
	fI = c5 - aH
	lL = aH
	lM = X + 12
gf:
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if uint32(by) < uint32(fI) {
		goto gg
	}
	lP = lL
	lQ = lN
gh:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lQ + lP
	lR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 0 < lR {
		goto gi
	}
gj:
	db = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(db)+52)))
	if ty&64 != 0 {
		goto p
	}
	lS = *(*int32)(unsafe.Add(a, uint32(db)+16))
	tz = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if lS-tz < 501 {
		goto p
	}
	tA = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if 499 < tA-lS {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fJ == 0 {
		goto p
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	tC = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	dc = tB - tC
	if uint32(dc) < 81 {
		goto p
	}
	tD = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	m.StepsLeft = b - 1
	fK = Fn5127(m, tD, dc-80)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto gk
	}
	lW = dc
gl:
	tE = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	m.StepsLeft = b - 1
	Fn5139(m, tE, aJ, lW)
	a = m.M
	b = m.StepsLeft
p:
	if fA != 0 {
		goto gm
	}
	fL = c4
	dd = ag
	fM = c6
	fN = aG
	fO = X
	fP = ai
	fQ = c7
	fR = c8
	lX = fC
	fS = c9
	lY = da
gn:
	tF = *(*int32)(unsafe.Add(a, uint32(dd)+212))
	if tF < 2 {
		a8 = fL
		x = dd
		e3 = fM
		e4 = fN
		t = fO
		y = fP
		a9 = fQ
		e5 = fR
		e6 = lX
		e7 = fS
		ba = lY
		goto fV
	}
	lZ = fL
	l3 = dd
	l4 = fM
	l5 = fN
	l6 = fO
	fT = fP
	l7 = fQ
	l8 = fR
	l9 = fS
gp:
	*(*int32)(unsafe.Add(a, uint32(fT)+32)) = l8
	*(*int32)(unsafe.Add(a, uint32(fT)+28)) = l9
	if l4 != 0 {
		goto gq
	}
	ma = l5
gr:
	mb = lZ
	mc = l3
	md = l6
	me = l7
	mf = ma
	goto cn
gm:
	lZ = c4
	l3 = ag
	l4 = c6
	l5 = aG
	l6 = X
	fT = ai
	l7 = c7
	l8 = c8
	l9 = c9
	goto gp
q:
	av = bo
	aw = bp
	ax = 0
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	aE = bw
	aF = bx
	goto o
fW:
	e8 = 0
	bo = bb
	bp = e8
	bq = bb
	br = e4
	bs = e8
	bt = e8
	bu = e5
	bv = 8762000
	bw = e6
	bx = e7
	goto q
gs:
	bo = cW
	bp = 0
	bq = O
	br = cX
	bs = cY
	bt = cZ
	bu = c0
	bv = c1
	bw = c2
	bx = c3
	goto q
aS:
	if be == 0 {
		goto gt
	}
	kJ = bf + 1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	kK = fg - 48
	if 10 <= uint32(kK&255) {
		goto gu
	}
	kM = kK
gv:
	kN = kM + be*k
	if 1114112 <= kN {
		goto gw
	}
	kO = kN
gx:
	kP = 1
	z = as
	A = bg
	v = kP
	B = be
	C = f
	D = kO
	E = l + kP
	F = kJ
	G = q
	H = j
c:
	cW = z + v
	fx = A - v
	fy = B
	cX = C
	cY = D
	cZ = E
	c0 = F
	c1 = G
	c2 = P
	c3 = H
aT:
	tn = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if tn < 2 {
		bc = cW
		bd = fx
		cE = O
		be = fy
		f = cX
		k = cY
		l = cZ
		bf = c0
		q = c1
		cF = c2
		j = c3
		goto fX
	}
	goto gs
fY:
	as = bc
	bg = bd
	O = cE
	P = cF
	goto aS
fZ:
	fb = bc
	fc = bd
	fd = cE
	fe = cF
	goto f0
f1:
	as = fb
	bg = fc
	O = fd
	P = fe
	goto aS
aU:
	z = h
	A = i
	v = lA
	B = 0
	C = lB
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
gy:
	bm = 1
	switch f {
	case 0:
		c4 = a8
		c5 = h
		ag = x
		c6 = bm
		fz = f
		fA = bm
		by = O
		aG = f
		ah = k
		X = t
		ai = y
		aH = l
		c7 = a9
		c8 = r
		fB = q
		fC = P
		c9 = j
		da = ba
		goto aR
	default:
	case 3:
		z = h
		A = i
		v = bm
		B = 0
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	if i == 1 {
		ac = f
		goto h
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(f != 4)|base.B2i32(cV != 33) == 0 {
		goto gz
	}
	tl = base.B2i32(cV == 47)
	if cV == 47 {
		goto gA
	}
	fu = 1
gB:
	if base.B2i32(tl|base.B2i32(f == 5) == 0)|base.B2i32(uint32(i) <= uint32(fu)) != 0 {
		ac = f
		goto h
	}
	tm = *(*int32)(unsafe.Add(a, uint32(x)+184))
	fv = fu
	fw = tm
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(fv+h))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if lx == 0 {
		goto gD
	}
	if lx != bn|32 {
		ac = f
		goto h
	}
	ly = 1
	lz = fv + ly
	if uint32(lz) < uint32(i) {
		fv = lz
		fw = fw + ly
		goto gC
	}
	ac = f
h:
	lA = bm
	lB = ac
	goto aU
aV:
	z = h
	A = i
	v = 1
	B = 0
	C = f
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
aW:
	k6 = 1
	fl = h + k6
	cI = i - k6
	bi = 0
	if uint32(cI) < 2 {
		cU = bi
		goto ab
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if 25 < uint32(k7|32-97) {
		cU = bi
		goto ab
	}
	k8 = k7 & 63 * 3
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+uint32(_consts[43]))))
	if k9 == 0 {
		cU = bi
		goto ab
	}
	la = 1
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(k8)+uint32(_consts[44]))))
	cJ = lb
	fm = lb + k9
	bj = la
	bk = bi
	bl = bi
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = 1
	cK = int32(uint32(fm-cJ)>>(uint(lc)%32)) + cJ
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<(uint(lc)%32))+uint32(_consts[45]))))
	fn = cL + 10426000
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[46]))))
	at = ld & 63
	le = fl + bj
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[47]))))
	lf = tc - td
	if lf != 0 {
		cM = lf
		goto aX
	}
	lg = cL + 10426002
	lh = le + 1
	if uint32(cI) < uint32(at) {
		goto gF
	}
	m.StepsLeft = b - 1
	te = Fn10598(m, lh, lg, at-1)
	a = m.M
	b = m.StepsLeft
	cM = te
aX:
	if cM < 0 {
		goto gG
	}
	if cM != 0 {
		goto gH
	}
	lj = 0
	cN = at + bj
	lk = base.B2i32(uint32(cI) <= uint32(cN))
	if lk == lj {
		goto gI
	}
	fp = lj
gJ:
	ll = fp
	lm = base.B2i32(uint32(fp-58) < 4294967286)
gK:
	ln = base.I32_extend8_s(ld)
	lo = base.B2i32(ll == 59)
	if lo == 0 {
		goto gL
	}
gM:
	lp = at + fn + 1
	lq = lp
	lr = 2
	fq = lp
	cO = lo + cN
gN:
	if ln&64 == 0 {
		au = fq
		cT = cO
		goto ac
	}
	ls = lr + fq
	if lm|lk != 0 {
		au = ls
		cT = cO
		goto ac
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(lq))))
	lt = cK + tf
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(at+fn)+2)))
	cP = lt
	cQ = lt + tg
	fr = cN
	cR = ls
	cS = cO
aY:
	if uint32(cP) < uint32(cQ) {
		cJ = cP
		fm = cQ
		bj = fr
		bk = cR
		bl = cS
		goto gE
	}
	au = cR
	cT = cS
ac:
	if au == 0 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = cT
	th = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = th
	cU = au + 1
ab:
	fs = cU
gP:
	if fs != 0 {
		goto gQ
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ft
	z = h
	A = i
	v = ao
	B = ft
	C = f
	D = k
	E = l
	F = r
	G = ft
	H = j
	goto c
gR:
	fk = 1
	z = h
	A = i
	v = fk
	B = 0
	C = f
	D = k
	E = l
	F = fk
	G = q
	H = j + fk
	goto c
aZ:
	if 0 <= base.I32_extend8_s(bh) {
		goto aV
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+52)))
	if s2&1 == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	k3 = Fn5233(m, x, h, i)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	k4 = 0
	if k4 < k3 {
		z = h
		A = i
		v = k3
		B = k4
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 3
	k5 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k5
	av = h
	aw = k5
	ax = 0
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = 8388622
	aE = P
	aF = j
	goto o
gT:
	if bh == 60 {
		goto gy
	}
	goto aZ
gU:
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fi
	k2 = 0
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if s1 == 10 {
		av = h
		aw = fi
		ax = k2
		ay = O
		az = f
		aA = k
		aB = l
		aC = r
		aD = q
		aE = P
		aF = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	av = h
	aw = fi
	ax = k2
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = 8761975
	aE = P
	aF = j
	goto o
gV:
	kY = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = kY
	kZ = 0
	if f != 0 {
		goto gW
	}
	k0 = kZ
gX:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k0
	if f != 0 {
		goto gY
	}
	k1 = 8762000
gZ:
	av = h
	aw = kY
	ax = kZ
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = k1
	aE = P
	aF = j
	goto o
g0:
	ao = 1
	if uint32(ao) < uint32(f) {
		goto g1
	}
	if i != 1 {
		goto g2
	}
	goto aW
g3:
	if uint32(f-7) < 4294967294 {
		goto aV
	}
	kR = 1
	if i == kR {
		fh = f
		goto a0
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(i == 2)|base.B2i32(sY != 45) != 0 {
		fh = f
		goto a0
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if sZ == 62 {
		goto g4
	}
	kS = f
g5:
	fh = kS
a0:
	lA = kR
	lB = fh
	goto aU
gt:
	h = as
	i = bg
	cG = bf
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	sX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>3)&28)+uint32(_consts[48])))
	if int32(uint32(sX)>>(uint(bh)%32))&1 != 0 {
		goto g7
	}
	ff = 1
	kG = i - ff
	if kG != 0 {
		h = h + ff
		i = kG
		cG = cG + ff
		goto g6
	}
	kH = 0
	cW = as + bg
	fx = kH
	fy = kH
	cX = f
	cY = k
	cZ = l
	c0 = bg + bf
	c1 = q
	c2 = P
	c3 = j
	goto aT
g7:
	if P|base.B2i32(65 <= uint32(i)) == 0 {
		goto g8
	}
	r = cG + 1
	switch bh {
	case 0:
		goto gV
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44:
		goto aZ
	case 10:
		goto gR
	case 13:
		goto gU
	case 38:
		goto g0
	case 45:
		goto g3
	default:
		goto gT
	}
g8:
	kI = 0
	cW = h
	fx = i
	fy = kI
	cX = f
	cY = k
	cZ = l
	c0 = cG
	c1 = q
	c2 = kI
	c3 = j
	goto aT
a1:
	kQ = base.B2i32(fg == 59)
	bo = kQ + as
	bp = 0
	bq = O
	br = f
	bs = k
	bt = l + kQ
	bu = kJ
	bv = q
	bw = P
	bx = j
	goto q
gu:
	if be != 16 {
		goto a1
	}
	kL = fg | 32
	if 5 < uint32(kL-97) {
		goto a1
	}
	kM = kL - 87
	goto gv
gw:
	kO = 1114112
	goto gx
g4:
	kS = 4
	goto g5
g1:
	z = h
	A = i
	v = ao
	B = 0
	C = f
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
g2:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if s0 != 35 {
		goto aW
	}
	cH = 0
	if i == 2 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if kT&223 == 88 {
		goto g9
	}
	if 9 < uint32((kT-48)&255) {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kX = 2
	z = h
	A = i
	v = kX
	B = 10
	C = f
	D = 0
	E = kX
	F = r
	G = q
	H = j
	goto c
g9:
	if uint32(i) < 4 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	kV = 255
	if base.B2i32(10 <= uint32((kU-48)&kV))&base.B2i32(5 < uint32((kU|32-97)&kV)) != 0 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kW = 3
	z = h
	A = i
	v = kW
	B = 16
	C = f
	D = 0
	E = kW
	F = r
	G = q
	H = j
	goto c
gW:
	k0 = 3
	goto gX
gY:
	k1 = 8388622
	goto gZ
gS:
	if uint32(O) < uint32(h) {
		goto ha
	}
	m.StepsLeft = b - 1
	fj = Fn5235(m, x)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	if fj == 0 {
		goto hb
	}
	m.StepsLeft = b - 1
	Fn6029(m, x, fj)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	s6 = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[s6].(func(*base.Module, int32))(m, fj)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
hc:
	s8 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = s8 | 1
	s9 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+52))
	fL = a8
	dd = x
	fM = e3
	fN = f
	fO = t
	fP = y
	fQ = a9
	fR = r
	lX = ta & 64
	fS = j
	lY = ba
	goto gn
ha:
	bo = h
	bp = 0
	bq = O
	br = f
	bs = k
	bt = l
	bu = r
	bv = q
	bw = P
	bx = j
	goto q
hb:
	m.StepsLeft = b - 1
	Fn6026(m, x, 31)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto hc
gF:
	m.StepsLeft = b - 1
	li = Fn10598(m, lh, lg, cI-la)
	a = m.M
	b = m.StepsLeft
	if li != 0 {
		cM = li
		goto aX
	}
	au = bk
	cT = bl
	goto ac
gG:
	cP = cJ
	cQ = cK
	fr = bj
	cR = bk
	cS = bl
	goto aY
gH:
	cP = cK + 1
	cQ = fm
	fr = bj
	cR = bk
	cS = bl
	goto aY
gI:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fl+cN))))
	if uint32(fo|32-97) < 26 {
		ll = fo
		lm = 0
		goto gK
	}
	fp = fo
	goto gJ
hd:
	lq = at + fn + 1
	lr = 0
	fq = bk
	cO = bl
	goto gN
gL:
	if 0 <= ln {
		goto hd
	}
	goto gM
gO:
	fs = 0
	goto gP
gQ:
	ti = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lu = ti + 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = lu
	bo = h
	bp = lu
	bq = O
	br = f
	bs = k
	bt = l
	bu = r
	bv = fs
	bw = P
	bx = j
	goto q
gz:
	lv = 4
	if i == 2 {
		ac = lv
		goto h
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if base.B2i32(tj != 45)|base.B2i32(uint32(i) < 4) != 0 {
		ac = lv
		goto h
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if tk == 45 {
		goto he
	}
	lw = 4
hf:
	ac = lw
	goto h
he:
	lw = 5
	goto hf
gA:
	fu = 2
	goto gB
gD:
	switch bn - 47 {
	case 0, 15:
		goto a2
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto hg
	default:
	}
	if bn == 32 {
		goto a2
	}
hg:
	if base.B2i32(bn == 11)|base.B2i32(4 < uint32((bn-9)&255)) != 0 {
		ac = f
		goto h
	}
a2:
	if base.B2i32(cV == 47)|base.B2i32(f != 5) == 0 {
		goto hh
	}
	if f != 6 {
		goto hi
	}
	ac = 5
	goto h
hh:
	ac = 6
	goto h
hi:
	c4 = a8
	c5 = h
	ag = x
	c6 = 1
	fz = 0
	fA = bm
	by = O
	aG = f
	ah = k
	X = t
	ai = y
	aH = l
	c7 = a9
	c8 = r
	fB = q
	fC = P
	c9 = j
	da = ba
	goto aR
f2:
	fI = c5
	lL = fz
	lM = fB
	goto gf
f7:
	fD = aI
	lE = 192
	bA = 6
	goto gc
f6:
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(aI)
	lK = 1
	goto ge
f3:
	to = int32(*(*int16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[49]))))
	aI = to
	goto f5
f8:
	lC = 224
	goto f9
ga:
	lD = 12
	goto gb
gg:
	lO = fI - by
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lN + lO
	m.StepsLeft = b - 1
	Fn5236(m, ag, by, lO, aG)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	tv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	lP = tv
	lQ = tw
	goto gh
gi:
	m.StepsLeft = b - 1
	Fn5236(m, ag, lM, lR, aG)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	goto gj
gk:
	lT = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	lU = lT + fK
	if uint32(lU) < uint32(lT) {
		goto hj
	}
	lV = lU
hk:
	*(*int32)(unsafe.Add(a, uint32(aJ)+36)) = lV
	lW = dc - fK
	goto gl
hj:
	lV = -1
	goto hk
gq:
	ma = 0
	goto gr
k:
	if de != 45 {
		goto a3
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if tH != 45 {
		goto a3
	}
	mn = 4
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + mn
	tI = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = tI + mn
	m.StepsLeft = b - 1
	Fn5228(m, c)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
b8:
	mg = de & 95
	goto b9
ca:
	mh = fU & 95
	goto cb
cc:
	mi = fV & 95
	goto cd
ce:
	mj = fW & 95
	goto cf
cg:
	mk = fX & 95
	goto ch
ci:
	ml = fY & 95
	goto cj
ck:
	mm = fZ & 95
	goto cl
a3:
	mo = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + mo
	tK = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = tK + mo
	mp = 0
	tL = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if tL&524288 != 0 {
		goto hl
	}
	mq = 10000000
hm:
	m.StepsLeft = b - 1
	f0 = Fn5226(m, c, 10451252, mp, mp, mq)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mr = *(*int32)(unsafe.Add(a, uint32(df)+16))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if tN == 62 {
		goto hn
	}
ho:
	if f0 == 0 {
		Y = J
		u = c
		Z = K
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	if mt == 0 {
		goto ad
	}
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+80))
	if mu == 0 {
		goto ad
	}
	tP = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if tP != 0 {
		goto ad
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[mu].(func(*base.Module, int32, int32))(m, tQ, f0)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
ad:
	tS = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[tS].(func(*base.Module, int32))(m, f0)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
hl:
	mq = 1000000000
	goto hm
hn:
	ms = 1
	*(*int32)(unsafe.Add(a, uint32(df)+16)) = mr + ms
	tO = *(*int32)(unsafe.Add(a, uint32(df)+32))
	*(*int32)(unsafe.Add(a, uint32(df)+32)) = tO + ms
	goto ho
bE:
	mw = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	mx = mw + f2
	if uint32(mx) < uint32(mw) {
		goto hp
	}
	my = mx
hq:
	*(*int32)(unsafe.Add(a, uint32(aK)+36)) = my
	mz = dh - f2
	goto bF
hp:
	my = -1
	goto hq
bG:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+363)))
	if t8&4 != 0 {
		goto a4
	}
	mC = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if mC <= 0 {
		goto a4
	}
	mD = mC + 1
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if mE == 0 {
		goto ae
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if t9 == 0 {
		goto ae
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)+448))
	*(*int32)(unsafe.Add(a, uint32(dj))) = mE
	dk = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ua = *(*int32)(unsafe.Add(a, uint32(dk)+28))
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(dk)+36))
	uc = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = ub + uc - ud
	m.StepsLeft = b - 1
	Fn6048(m, n, dj)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)+452))
	if dl <= 0 {
		goto ae
	}
	mF = 1
	*(*int32)(unsafe.Add(a, uint32(n)+452)) = dl - mF
	uf = *(*int32)(unsafe.Add(a, uint32(n)+460))
	if dl != mF {
		goto hs
	}
	mG = 0
ht:
	*(*int32)(unsafe.Add(a, uint32(n)+448)) = mG
ae:
	mH = *(*int32)(unsafe.Add(a, uint32(n)))
	if mH == 0 {
		goto a5
	}
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+60))
	if mI == 0 {
		goto a5
	}
	ug = *(*int32)(unsafe.Add(a, uint32(n)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(n)+184))
	m.StepsLeft = b - 1
	m.T0[mI].(func(*base.Module, int32, int32))(m, ug, uh)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
a5:
	dm = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if 0 < dm {
		goto hu
	}
hv:
	mN = 1
	mO = mD - mN
	if uint32(mN) < uint32(mO) {
		mD = mO
		goto hr
	}
a4:
	goto bH
hs:
	mG = uf + dl*20 - 40
	goto ht
hu:
	mJ = 1
	mK = dm - mJ
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(n)+196))
	if dm != mJ {
		goto hw
	}
	mM = 0
hx:
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = mM
	*(*int32)(unsafe.Add(a, uint32(mL+mK<<2))) = 0
	goto hv
hw:
	uj = *(*int32)(unsafe.Add(a, uint32(mL+dm<<2-8)))
	mM = uj
	goto hx
}
func Fn7820(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gL, gM, qH, qI, bK, qJ, dn, bL, gN, do, dp, c, qK, dq, gO, qL int32
	var qM, qN, qO, j, qP, qQ, qR, gP, qS, qT, bM, gQ, qU, bN, gR, qV int32
	var qW, gS, qX, dr, qY, ds, Q, qZ, q0, q1, dt, q2, q3, q4, q5, q6 int32
	var gT, q7, gU, gV, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, du, gW, gX, gY int32
	var dv, bO, rw, rx, q, ry, rz, g, au, h, gZ, r, n, G, H, rA int32
	var g0, g1, bP, rB, g2, g3, g4, rC, g5, g6, g7, rD, g8, g9, ha, hb int32
	var rE, hc, hd, he, rF, hf, hg, hh, rG, hi, hj, hk, rH, hl, rI, hm int32
	var R, hn, N, ho, hp, av, aw, aU, rJ, hq, hr, dw, rK, hs, ht, hu int32
	var rL, hv, hw, rM, rN, hx, ax, hy, bQ, bR, dx, bS, rO, hz, hA, dy int32
	var hB, rP, rQ, hC, aV, aW, hD, bT, hE, bU, hF, hG, s, t, u, O int32
	var hH, rR, dz, dA, hI, rS, rT, rU, d, bV, rV, k, dB, hJ, rW, rX int32
	var rY, bW, aX, hK, S, rZ, T, dC, ay, r0, hL, hM, dD, dE, dF, dG int32
	var r1, hN, hO, hP, dH, dI, bX, bY, r2, hQ, r3, hR, hS, aY, r4, r5 int32
	var r6, r7, hT, hU, hV, dJ, aZ, a0, r8, hW, r9, hX, sa, hY, hZ, h0 int32
	var h1, h2, dK, U, V, sb, h3, sc, h4, sd, h5, se, h6, sf, h7, sg int32
	var h8, h9, a1, bZ, sh, si, sj, b0, sk, dL, sl, ia, ib, ic, dM, b1 int32
	var sm, sn, id, so, a2, sp, sq, sr, ie, az, dN, P, I, dO, W, ss int32
	var dP, X, st, ig, ih, su, ii, ij, sv, ik, il, sw, im, in, sx, io int32
	var ip, sy, iq, ir, sz, sA, is, a3, aA, aB, b2, sB, it, sC, iu, iv int32
	var sD, iw, ix, sE, sF, iy, iz, b3, dQ, b4, sG, iA, iB, sH, sI, iC int32
	var iD, v, w, sJ, iE, iF, dR, iG, sK, a4, sL, iH, sM, sN, sO, b5 int32
	var iI, x, iJ, iK, sP, sQ, iL, sR, iM, sS, iN, iO, sT, iP, sU, iQ int32
	var sV, iR, sW, iS, iT, iU, iV, a5, iW, iX, sX, sY, iY, sZ, b6, dS int32
	var y, iZ, i0, i1, s0, i2, s1, i3, i4, dT, i5, s2, aC, i6, b7, dU int32
	var i7, i8, i9, ja, dV, jb, jc, jd, b8, je, jf, jg, dW, dX, jh, ji int32
	var jj, jk, jl, jm, jn, jo, s3, b9, jp, jq, ca, dY, dZ, jr, d0, d1 int32
	var js, aD, d2, jt, s4, ju, jv, jw, jx, jy, jz, jA, jB, jC, a6, d3 int32
	var d4, jD, d5, d6, s5, s6, jE, aE, d7, jF, s7, jG, jH, d8, jI, s8 int32
	var jJ, jK, jL, s9, d9, ta, aj, tb, aF, tc, z, jM, td, jN, te, jO int32
	var tf, jP, tg, jQ, th, ti, jR, jS, ak, tj, tk, tl, J, jT, tm, tn int32
	var jU, to, tp, jV, jW, tq, jX, Y, tr, jY, A, jZ, j0, ts, tt, j1 int32
	var tu, j2, tv, j3, j4, tw, j5, tx, j6, ty, j7, tz, j8, j9, ka, a7 int32
	var kb, kc, kd, tA, tB, ke, a8, kf, tC, kg, kh, tD, ki, kj, ea, tE int32
	var tF, a9, cb, tG, Z, tH, kk, al, kl, tI, cc, tJ, eb, km, tK, tL int32
	var kn, tM, tN, ko, tO, tP, kp, kq, kr, cd, ks, tQ, tR, kt, ku, B int32
	var kv, tS, aa, tT, kw, tU, tV, kx, tW, tX, ky, tY, tZ, kz, t0, t1 int32
	var kA, t2, t3, kB, t4, t5, kC, t6, t7, kD, kE, kF, ba, kG, t8, kH int32
	var t9, kI, kJ, ua, ub, kK, ab, uc, kL, am, kM, ud, ce, ue, kN, kO int32
	var uf, ug, kP, uh, ui, kQ, kR, uj, uk, kS, kT, kU, cf, kV, ul, um int32
	var kW, kX, C, kY, un, ac, uo, kZ, up, uq, k0, ur, us, k1, ut, uu int32
	var k2, uv, uw, k3, ux, uy, k4, k5, uz, uA, k6, uB, uC, k7, k8, k9 int32
	var bb, la, uD, lb, uE, lc, ld, uF, uG, le, lf, uH, ad, ec, l, uI int32
	var lg, D, lh, li, uJ, uK, lj, lk, uL, ll, uM, lm, uN, ln, uO, lo int32
	var uP, lp, uQ, lq, lr, ls, lt, bc, lu, uR, uS, lv, lw, E, lx, ly int32
	var uT, uU, lz, uV, lA, uW, lB, uX, lC, uY, lD, uZ, lE, u0, lF, lG int32
	var lH, lI, bd, lJ, u1, u2, lK, lL, an, u3, lM, u4, lN, u5, lO, u6 int32
	var lP, lQ, be, u7, u8, lR, ao, u9, lS, va, lT, vb, lU, vc, lV, lW int32
	var bf, vd, ve, vf, lX, vg, aG, vh, cg, lY, ap, lZ, vi, ch, vj, l2 int32
	var vk, vl, l3, vm, vn, l4, vo, vp, l5, l6, l7, l8, l9, ci, vq, vr int32
	var ma, mb, vs, ed, ee, mc, md, aq, me, vt, cj, vu, mf, vv, vw, mg int32
	var mh, vx, vy, mi, vz, vA, mj, mk, ml, mm, ck, vB, vC, mn, ef, mo int32
	var mp, mq, F, mr, vD, ae, vE, ms, vF, vG, mt, mu, vH, vI, mv, vJ int32
	var vK, mw, vL, vM, mx, vN, vO, my, vP, vQ, mz, vR, vS, mA, mB, mC int32
	var mD, bg, vT, mE, vU, mF, mG, vV, vW, mH, mI, vX, vY, vZ, v0, cl int32
	var mJ, aH, v1, eg, mK, mL, mM, aI, eh, mN, v2, mO, mP, v3, v4, v5 int32
	var bh, v6, mQ, v7, mR, v8, v9, mS, mT, aJ, wa, mU, wb, wc, wd, mV int32
	var mW, af, mX, we, mY, mZ, wf, bi, ei, wg, wh, m0, m1, m2, wi, m3 int32
	var wj, m4, wk, wl, m5, wm, m6, wn, cm, m7, m8, ej, bj, ag, ar, wo int32
	var wp, ek, wq, el, em, en, m9, na, wr, nb, eo, ep, eq, ws, cn, er int32
	var nc, co, es, nd, et, eu, cp, ev, ne, wt, cq, ew, ex, ey, ez, eA int32
	var eB, wu, cr, wv, cs, ww, ct, eC, nf, cu, eD, cv, eE, eF, eG, eH int32
	var eI, cw, wx, cx, wy, cy, eJ, ng, nh, wz, eK, wA, ni, eL, wB, i int32
	var ah, f, nj, nk, nl, nm, nn, bk, no, np, nq, nr, ns, nt, nu, nv int32
	var nw, eM, nx, ny, nz, eN, nA, nB, nC, nD, nE, eO, nF, nG, nH, nI int32
	var nJ, nK, ai, p, e, bl, eP, eQ, eR, nL, nM, nN, K, L, wC, nO int32
	var wD, nP, wE, nQ, wF, nR, wG, nS, wH, nT, wI, nU, wJ, eS, eT, eU int32
	var nV, nW, nX, nY, eV, eW, wK, eX, nZ, n0, n1, cz, cA, eY, n2, eZ int32
	var e0, n3, wL, cB, e1, wM, wN, n4, n5, n6, n7, n8, n9, oa, aK, ob int32
	var aL, aM, wO, e2, wP, wQ, e3, wR, e4, wS, wT, wU, wV, wW, wX, wY int32
	var wZ, cC, oc, cD, e5, cE, e6, od, oe, of, aN, aO, og, e7, oh, e8 int32
	var oi, e9, oj, fa, ok, ol, om, on, oo, op, oq, or, fb, fc, fd, fe int32
	var os, ot, ou, ov, ow, ff, fg, ox, fh, oy, oz, oA, fi, oB, oC, oD int32
	var cF, fj, fk, oE, fl, fm, fn, fo, w0, w1, fp, oF, oG, cG, cH, cI int32
	var oH, aP, cJ, as, w2, oI, oJ, fq, bm, cK, fr, cL, w3, cM, w4, w5 int32
	var fs, w6, w7, w8, ft, w9, xa, xb, cN, xc, xd, xe, bn, oK, oL, oM int32
	var fu, fv, oN, fw, fx, xf, xg, xh, cO, oO, cP, xi, cQ, xj, fy, fz int32
	var fA, oP, fB, xk, xl, fC, oQ, oR, cR, cS, cT, oS, aQ, cU, bo, xm int32
	var fD, cV, cW, xn, cX, oT, oU, bp, cY, cZ, xo, c0, xp, at, xq, xr int32
	var xs, xt, fE, xu, xv, xw, fF, xx, xy, xz, bq, oV, oW, oX, oY, oZ int32
	var o0, fG, fH, fI, o1, xA, xB, br, xC, o2, o3, o4, o5, bs, bt, bu int32
	var o6, o7, xD, xE, xF, bv, xG, o8, o9, pa, pb, pc, c1, c2, c3, c4 int32
	var pd, xH, aR, xI, xJ, xK, xL, xM, xN, xO, bw, pe, c5, xP, fJ, bx int32
	var c6, xQ, c7, pf, pg, by, ph, pi, xR, pj, xS, bz, fK, xT, xU, fL int32
	var pk, pl, pm, pn, fM, bA, po, pp, pq, pr, fN, fO, fP, xV, xW, fQ int32
	var ps, pt, fR, c8, fS, fT, fU, fV, pu, fW, fX, fY, fZ, xX, xY, xZ int32
	var f0, pv, pw, c9, bB, da, px, db, dc, dd, x0, f1, bC, x1, bD, de int32
	var py, pz, bE, df, dg, x2, dh, x3, x4, f2, x5, x6, x7, f3, x8, x9 int32
	var ya, f4, yb, yc, yd, bF, di, ye, f5, bG, yf, bH, dj, pA, bI, pB int32
	var pC, pD, yg, pE, yh, f6, f7, yi, yj, f8, pF, pG, pH, pI, f9, bJ int32
	var pJ, pK, pL, ga, gb, gc, pM, yk, yl, gd, pN, pO, ge, gf, gg, dk int32
	var gh, gi, gj, gk, gl, gm, gn, pP, ym, gp, pQ, pR, gq, pS, pT, pU int32
	var gr, pV, pW, pX, gs, pY, pZ, p0, p1, gt, p2, p3, dl, aS, gu, p4 int32
	var p5, p6, p7, p8, p9, qa, gv, gw, qb, gx, yn, yo, yp, dm, qc, qd int32
	var qe, qf, gy, gz, gA, gB, gC, qg, gD, gE, gF, yq, gG, qh, qi, gH int32
	var qj, qk, ql, gI, qm, qn, qo, gJ, qp, qq, qr, qs, yr, aT, qt, o int32
	var ys, yt, qu, yu, yv, yw, qv, qw, yx, yy, yz, qx, yA, qy, yB, qz int32
	var yC, yD, yE, yF, yG, qA, qB, qC, qD, qE, gK, qF, qG int32
	_, _ = s4, s7
	gL = 0
	if l0 == gL {
		goto C
	}
	gM = 1
	if l0 == 0 {
		bK = gM
		goto D
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if qH == 0 {
		bK = gM
		goto D
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = qI | 2
	bK = 7
D:
	if bK <= 0 {
		goto C
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	dn = l0
	bL = l1
	gN = qJ
	do = bK
	dp = gL
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN != 0 {
		goto Y
	}
	qC = dn
	qD = bL
	qE = 0
	gK = do
	qF = dp
Z:
	qG = qF + 1
	if qG != gK {
		dn = qC
		bL = qD
		gN = qE
		do = gK
		dp = qG
		goto X
	}
C:
	m.StepsLeft = b
	return
Y:
	c = dn
	qK = bL
	dq = bL
	gO = 0
	qL = do
	qM = dp
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dq)))
	qO = m.G0
	j = qO - 16
	m.G0 = j
	if c == 0 {
		goto j
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if qP != 0 {
		goto v
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if qQ != 0 {
		goto v
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if qR&4 == 0 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+360))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	bM = qS * qT
	if 8 <= uint32(bM) {
		goto ac
	}
	gQ = int32(uint32(gP*bM+7) >> 3)
ad:
	*(*uint8)(unsafe.Add(a, uint32(c)+446)) = uint8(bM)
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(qU)
	bN = gQ + 1
	m.StepsLeft = b - 1
	gR = Fn7781(m, c, bN)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(qW)
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = gR
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	qX = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if qX == 1 {
		goto ae
	}
	dr = gS
af:
	qY = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if qY == 1 {
		goto ag
	}
	ds = dr
ah:
	if ds != 0 {
		goto ai
	}
	Q = 8
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+438)) = uint8(Q)
	if uint32(Q) < 16 {
		goto E
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if qZ != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	q0 = Fn7781(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = q0
	dt = 1
	if uint32(int32(uint32(Q)>>5)&dt+int32(uint32(Q)>>7)+int32(uint32(Q)>>4)&dt+int32(uint32(Q)>>6)&dt) < 2 {
		goto F
	}
	m.StepsLeft = b - 1
	q2 = Fn7781(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = q2
F:
	if uint32(Q) < 32 {
		goto E
	}
	m.StepsLeft = b - 1
	q4 = Fn7780(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = q4
E:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if q6 != 0 {
		goto ak
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = q9
al:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = ra
v:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rb == 0 {
		goto k
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if rc&2 == 0 {
		goto k
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	switch rd {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	default:
	}
k:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+439)))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(rv)
	du = *(*int32)(unsafe.Add(a, uint32(c)+372))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = du
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(gX)
	gY = gX * gW
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(gY)
	dv = gY & 255
	if 8 <= uint32(dv) {
		goto at
	}
	bO = int32(uint32(dv*du+7) >> 3)
au:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bO
	if bO != 0 {
		goto av
	}
aw:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rx == 0 {
		goto p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if 5 < uint32(q) {
		goto p
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if ry&2 == 0 {
		goto p
	}
	rz = *(*int32)(unsafe.Add(a, uint32(c)+396))
	g = rz + 1
	if uint32(q) <= 5 {
		goto ax
	}
ay:
	rS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if rS != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
j:
	m.G0 = j + 16
	qA = gO + 1
	qB = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(qA) < uint32(qB) {
		dq = dq + 4
		gO = qA
		goto aa
	}
	qC = c
	qD = qK
	qE = qB
	gK = qL
	qF = qM
	goto Z
G:
	m.StepsLeft = b - 1
	Fn7785(m, c, 8466354)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn7785(m, c, 8400541)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gQ = gP * int32(uint32(bM)>>3)
	goto ad
a:
	m.StepsLeft = b
	return
ae:
	dr = gS & 31
	goto af
ag:
	ds = dr & 47
	goto ah
ai:
	Q = ds
	goto aj
ak:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+364))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if q7&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+368)) = gT
		goto al
	}
	gU = 7
	gV = 3
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = int32(uint32(gT+gU) >> (uint(gV) % 32))
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = int32(uint32(q8+gU) >> (uint(gV) % 32))
	goto v
as:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rt&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto j
ar:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rq&1 == 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	goto j
aq:
	ro = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if ro&3 == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto j
ap:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rl&3 == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto j
ao:
	rj = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if rj&7 == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto j
an:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rg&7 == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	goto j
am:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if re&7 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	goto j
aD:
	rh = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 4 < uint32(rh) {
		goto k
	}
	goto aE
aB:
	rm = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 2 < uint32(rm) {
		goto k
	}
	goto aC
az:
	rr = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 1 < uint32(rr) {
		goto k
	}
	goto aA
at:
	bO = int32(uint32(dv)>>3) * du
	goto au
av:
	rw = *(*int32)(unsafe.Add(a, uint32(c)+396))
	base.MemoryCopy(m, rw+1, qN, bO)
	goto aw
p:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if rU != 0 {
		goto aF
	}
aG:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	if mI != vX {
		goto G
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	if mI != vY {
		goto G
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+744)))
	if vZ&4 == 0 {
		goto l
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+748)))
	if v0 != 64 {
		goto l
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cl&2 == 0 {
		m6 = cl
		goto aH
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	switch v1 - 8 {
	case 0:
		goto aI
	default:
	case 8:
		goto aJ
	}
l:
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	m6 = wm
aH:
	if m6&255 != 3 {
		goto b
	}
	wn = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if wn < 0 {
		goto b
	}
	cm = j + 4
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+424)))
	if m7 == 0 {
		goto b
	}
	m8 = 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+9)))
	if base.B2i32(m8<<(uint(ej)%32) <= m7)|base.B2i32(base.I32_popcnt(ej) != m8) != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ag = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ar = bj + ag
	wo = *(*int32)(unsafe.Add(a, uint32(cm)))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+11)))
	ek = (0 - wo*wp) & 7
	switch base.I32_ctz(ej) {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	default:
	}
b:
	eL = j + 4
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+11)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	f = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if 33554431 <= uint32(f) {
		goto aO
	}
	nj = 8
	if base.B2i32(ah&nj == 0)|base.B2i32(ah == nj) != 0 {
		ai = -257
		p = ah
		goto q
	}
	if f == 0 {
		goto aP
	}
	nk = f & 3
	nl = 0
	if 4 <= uint32(f) {
		goto aQ
	}
	nB = nl
	nC = i
aR:
	nD = nB
	nE = nk
	eO = nC + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	nG = nF & 255
	if nF < 0 {
		goto aT
	}
	nH = nG
aU:
	nI = nD + nH
	nJ = 1
	nK = nE - nJ
	if nK != 0 {
		nD = nI
		nE = nK
		eO = eO + nJ
		goto aS
	}
	ai = nI
	p = ah
q:
	e = int32(uint32(wB+7) >> 3)
	if p == 16 {
		goto aV
	}
	if p&16 == 0 {
		aP = ai
		cJ = i
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+400))
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(e5)
	cE = i + e5
	e6 = cD + e5
	if e == 0 {
		goto aW
	}
	od = 3
	oe = e & od
	if uint32(e-1) < uint32(od) {
		goto aX
	}
	of = 0
	aN = cE
	aO = e6
	og = e & 60
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(e7)
	oh = 1
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oh))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oh))) = uint8(e8)
	oi = 2
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oi))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oi))) = uint8(e9)
	oj = 3
	fa = int32(*(*int8)(unsafe.Add(a, uint32(aN+oj))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oj))) = uint8(fa)
	ok = e7 & 255
	if e7 < 0 {
		goto aZ
	}
	ol = ok
a0:
	om = e8 & 255
	if e8 < 0 {
		goto a1
	}
	on = om
a2:
	oo = e9 & 255
	if e9 < 0 {
		goto a3
	}
	op = oo
a4:
	oq = fa & 255
	if fa < 0 {
		goto a5
	}
	or = oq
a6:
	fb = of + ol + on + op + or
	fc = 4
	fd = aN + fc
	fe = aO + fc
	os = og - fc
	if os != 0 {
		of = fb
		aN = fd
		aO = fe
		og = os
		goto aY
	}
	if oe == 0 {
		cF = fb
		fj = fd
		fk = fe
		goto I
	}
	ot = fb
	ou = fd
	ov = fe
a7:
	ow = ot
	ff = ou
	fg = ov
	ox = oe
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*int8)(unsafe.Add(a, uint32(ff))))
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(fh)
	oy = fh & 255
	if fh < 0 {
		goto a9
	}
	oz = oy
ba:
	oA = ow + oz
	fi = 1
	oB = ff + fi
	oC = fg + fi
	oD = ox - fi
	if oD != 0 {
		ow = oA
		ff = oB
		fg = oC
		ox = oD
		goto a8
	}
	cF = oA
	fj = oB
	fk = oC
I:
	if uint32(f) <= uint32(e) {
		cI = cF
		goto J
	}
	oE = cF
	fl = cE
	fm = fj
	fn = fk
	fo = e + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	fp = w0 - w1
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(fp)
	oF = fp & 255
	if base.I32_extend8_s(fp) < 0 {
		goto bc
	}
	oG = oF
bd:
	cG = oE + oG
	if uint32(ai) < uint32(cG) {
		cI = cG
		goto J
	}
	cH = 1
	if uint32(fo) < uint32(f) {
		oE = cG
		fl = fl + cH
		fm = fm + cH
		fn = fn + cH
		fo = fo + cH
		goto bb
	}
	cI = cG
J:
	if uint32(ai) <= uint32(cI) {
		aP = ai
		cJ = i
		goto H
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oH != 0 {
		goto be
	}
bf:
	aP = cI
	cJ = cD
H:
	if p == 32 {
		goto bg
	}
	if p&32 == 0 {
		aQ = aP
		cU = cJ
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xi = 2
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(xi)
	if f == 0 {
		goto bh
	}
	cQ = 1
	xj = *(*int32)(unsafe.Add(a, uint32(c)+392))
	fy = xj + cQ
	fz = f - cQ
	fA = cP + cQ
	oP = 0
	fB = i + cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	fC = xk - xl
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(fC)
	oQ = fC & 255
	if base.I32_extend8_s(fC) < 0 {
		goto bj
	}
	oR = oQ
bk:
	cR = oP + oR
	if uint32(aP) < uint32(cR) {
		cT = cR
		goto L
	}
	cS = 1
	if fz != 0 {
		fy = fy + cS
		fz = fz - cS
		fA = fA + cS
		oP = cR
		fB = fB + cS
		goto bi
	}
	cT = cR
L:
	if uint32(aP) <= uint32(cT) {
		aQ = aP
		cU = cJ
		goto K
	}
	oS = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oS != 0 {
		goto bl
	}
bm:
	aQ = cT
	cU = cP
K:
	if p == 64 {
		goto bn
	}
	if p&64 == 0 {
		db = aQ
		dc = cU
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xP = 3
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(xP)
	fJ = 1
	bx = i + fJ
	c6 = c5 + fJ
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+392))
	c7 = xQ + fJ
	if e == 0 {
		goto bo
	}
	if e == 1 {
		goto bp
	}
	pf = 0
	pg = pf
	by = pf
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = by + c6
	pi = bx + by
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(pi))))
	pj = c7 + by
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(pj))))
	bz = 1
	fK = xR - int32(uint32(xS)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph))) = uint8(fK)
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(pi+bz))))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(pj+bz))))
	fL = xT - int32(uint32(xU)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph+bz))) = uint8(fL)
	pk = fK & 255
	if base.I32_extend8_s(fK) < 0 {
		goto br
	}
	pl = pk
bs:
	pm = fL & 255
	if base.I32_extend8_s(fL) < 0 {
		goto bt
	}
	pn = pm
bu:
	fM = pg + pl + pn
	bA = by + 2
	if e&62 != bA {
		pg = fM
		by = bA
		goto bq
	}
	po = c7 + bA
	pp = bA + c6
	pq = bx + bA
	if e&1 == 0 {
		c8 = fM
		fS = po
		fT = pp
		fU = pq
		goto N
	}
	pr = fM
	fN = po
	fO = pq
	fP = pp
bv:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fQ = xV - int32(uint32(xW)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(fQ)
	ps = fQ & 255
	if base.I32_extend8_s(fQ) < 0 {
		goto bw
	}
	pt = ps
bx:
	fR = 1
	c8 = pr + pt
	fS = fN + fR
	fT = fP + fR
	fU = fO + fR
N:
	if uint32(f) <= uint32(e) {
		da = c8
		goto O
	}
	fV = bx
	pu = c8
	fW = fS
	fX = fU
	fY = fT
	fZ = e + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	f0 = xX - int32(uint32(xY+xZ)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(f0)
	pv = f0 & 255
	if base.I32_extend8_s(f0) < 0 {
		goto bz
	}
	pw = pv
bA:
	c9 = pu + pw
	if uint32(aQ) < uint32(c9) {
		da = c9
		goto O
	}
	bB = 1
	if uint32(fZ) < uint32(f) {
		fV = fV + bB
		pu = c9
		fW = fW + bB
		fX = fX + bB
		fY = fY + bB
		fZ = fZ + bB
		goto by
	}
	da = c9
O:
	if uint32(aQ) <= uint32(da) {
		db = aQ
		dc = cU
		goto M
	}
	px = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if px != 0 {
		goto bB
	}
bC:
	db = da
	dc = c5
M:
	if p == 128 {
		goto bD
	}
	if p&128 == 0 {
		o = dc
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+400))
	ye = 4
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ye)
	f5 = 1
	bG = i + f5
	yf = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bH = yf + f5
	dj = di + f5
	if e == 0 {
		goto bE
	}
	if e == 1 {
		goto bF
	}
	pA = 0
	bI = pA
	pB = pA
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = bI + dj
	pD = bI + bG
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(pD))))
	pE = bH + bI
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	f6 = yg - yh
	*(*uint8)(unsafe.Add(a, uint32(pC))) = uint8(f6)
	f7 = 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(pD+f7))))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(pE+f7))))
	f8 = yi - yj
	*(*uint8)(unsafe.Add(a, uint32(pC+f7))) = uint8(f8)
	pF = f6 & 255
	if base.I32_extend8_s(f6) < 0 {
		goto bH
	}
	pG = pF
bI:
	pH = f8 & 255
	if base.I32_extend8_s(f8) < 0 {
		goto bJ
	}
	pI = pH
bK:
	f9 = pB + pG + pI
	bJ = bI + 2
	if e&62 != bJ {
		bI = bJ
		pB = f9
		goto bG
	}
	pJ = bJ + bG
	pK = bJ + dj
	pL = bH + bJ
	if e&1 == 0 {
		gf = pJ
		gg = pK
		dk = f9
		gh = pL
		goto P
	}
	ga = pL
	gb = pJ
	gc = pK
	pM = f9
bL:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	gd = yk - yl
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(gd)
	pN = gd & 255
	if base.I32_extend8_s(gd) < 0 {
		goto bM
	}
	pO = pN
bN:
	ge = 1
	gf = gb + ge
	gg = gc + ge
	dk = pM + pO
	gh = ga + ge
P:
	if uint32(f) <= uint32(e) {
		gu = dk
		goto Q
	}
	gi = bH
	gj = gh
	gk = bG
	gl = gf
	gm = gg
	gn = e + 1
	pP = dk
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	gq = pR - gp
	pS = 31
	pT = gq >> (uint(pS) % 32)
	pU = gq ^ pT - pT
	gr = pQ - gp
	pV = gq + gr
	pW = pV >> (uint(pS) % 32)
	pX = pV ^ pW - pW
	if uint32(pX) < uint32(pU) {
		goto bP
	}
	gs = pQ
bQ:
	pY = gr >> 31
	pZ = gr ^ pY - pY
	if uint32(pX) < uint32(pZ) {
		goto bR
	}
	p0 = pR
bS:
	if uint32(pU) < uint32(pZ) {
		goto bT
	}
	p1 = p0
bU:
	gt = ym - p1
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(gt)
	p2 = gt & 255
	if base.I32_extend8_s(gt) < 0 {
		goto bV
	}
	p3 = p2
bW:
	dl = pP + p3
	if uint32(db) < uint32(dl) {
		gu = dl
		goto Q
	}
	aS = 1
	if uint32(gn) < uint32(f) {
		gi = gi + aS
		gj = gj + aS
		gk = gk + aS
		gl = gl + aS
		gm = gm + aS
		gn = gn + aS
		pP = dl
		goto bO
	}
	gu = dl
Q:
	if uint32(db) <= uint32(gu) {
		o = dc
		goto d
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if p4 != 0 {
		goto bX
	}
bY:
	o = di
d:
	ys = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	m.StepsLeft = b - 1
	Fn7823(m, c, o, ys+1, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if qu != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn7832(m, c)
	a = m.M
	b = m.StepsLeft
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c)+488))
	qv = 1
	qw = yw + qv
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = qw
	yx = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if uint32(yx-qv) < uint32(qw) {
		goto b1
	}
b2:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if qz == 0 {
		goto j
	}
	yC = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	m.StepsLeft = b - 1
	m.T0[qz].(func(*base.Module, int32, int32, int32))(m, c, yC, yD)
	a = m.M
	b = m.StepsLeft
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	goto j
ax:
	au = j + 4
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	switch gZ - 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	case 3:
		goto b5
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[50]))))
	if uint32(h) <= uint32(aV) {
		O = aV
		goto m
	}
	aW = int32(uint32(gZ) >> 3)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))))
	bT = g
	hE = aV
	bU = g + aW*aV
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = 0
	if base.B2i32(aW == hF)|base.B2i32(bT == bU) == hF {
		goto b7
	}
b8:
	hG = hE + hD
	if uint32(hG) < uint32(h) {
		bT = bT + aW
		hE = hG
		bU = aW*hD + bU
		goto b6
	}
	O = aV
m:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))))
	rR = *(*int32)(unsafe.Add(a, uint32(au)))
	dz = base.I32_div_u_s(hH+rR+(O^-1), hH)
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	if 8 <= uint32(dA) {
		goto b9
	}
	hI = int32(uint32(dA*dz+7) >> 3)
ca:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = hI
	goto ay
h:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(u)
	O = t
	goto m
cb:
	s = bR
	t = ax
	u = hA & 240
	goto h
b5:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[50]))))
	if uint32(h) <= uint32(ax) {
		O = ax
		goto m
	}
	hy = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))))
	bR = g
	dx = ax
	bS = ax << (uint(hy) % 32)
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dx)>>1)))))
	hz = 4
	hA = int32(uint32(rO)>>(uint((bS^-1)&hz)%32)) << (uint(hz) % 32)
	dy = dx + bQ
	if uint32(h) <= uint32(dy) {
		goto cb
	}
	hB = 1
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dy)>>(uint(hB)%32))))))
	rQ = int32(uint32(rP)>>(uint((bS+bQ<<(uint(hy)%32)^-1)&4)%32))&15 | hA
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(rQ)
	hC = dy + bQ
	if uint32(hC) < uint32(h) {
		bR = bR + hB
		dx = hC
		bS = bQ<<3 + bS
		goto cc
	}
	O = ax
	goto m
b4:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[50]))))
	if uint32(h) <= uint32(R) {
		O = R
		goto m
	}
	hn = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))))
	ho = N << (uint(hn) % 32)
	hp = 3
	av = g
	aw = R << (uint(hn) % 32)
	aU = R
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>2)))))
	hq = 6
	hr = int32(uint32(rJ)>>(uint((aw^-1)&hq)%32)) << (uint(hq) % 32) & 192
	dw = aU + N
	if uint32(h) <= uint32(dw) {
		s = av
		t = R
		u = hr
		goto h
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dw)>>2)))))
	hs = int32(uint32(rK)>>(uint((aw+ho^-1)&6)%32))<<4&48 | hr
	ht = aU + ho
	if uint32(h) <= uint32(ht) {
		s = av
		t = R
		u = hs
		goto h
	}
	hu = 2
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ht)>>(uint(hu)%32))))))
	hv = int32(uint32(rL)>>(uint((aw+N<<2^-1)&6)%32))<<(uint(hu)%32)&12 | hs
	hw = aU + N*hp
	if uint32(h) <= uint32(hw) {
		s = av
		t = R
		u = hv
		goto h
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hw)>>2)))))
	rN = int32(uint32(rM)>>(uint((aw+N*6^-1)&6)%32))&3 | hv
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(rN)
	hx = N + dw + N + N
	if uint32(hx) < uint32(h) {
		av = av + 1
		aw = aw + N<<(uint(hp)%32)
		aU = hx
		goto cd
	}
	O = R
	goto m
b3:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[50]))))
	if uint32(h) <= uint32(r) {
		O = r
		goto m
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))))
	G = g
	H = r
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(H)>>3)))))
	g0 = 7
	g1 = int32(uint32(rA)>>(uint((H^-1)&g0)%32)) << (uint(g0) % 32) & 128
	bP = H + n
	if uint32(h) <= uint32(bP) {
		s = G
		t = r
		u = g1
		goto h
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(bP)>>3)))))
	g2 = int32(uint32(rB)>>(uint((bP^-1)&7)%32))<<6&64 | g1
	g3 = bP + n
	if uint32(h) <= uint32(g3) {
		s = G
		t = r
		u = g2
		goto h
	}
	g4 = H + n<<1
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g4)>>3)))))
	g5 = g2 | int32(uint32(rC)>>(uint((g4^-1)&7)%32))<<5&32
	g6 = g3 + n
	if uint32(h) <= uint32(g6) {
		s = G
		t = r
		u = g5
		goto h
	}
	g7 = H + n*3
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g7)>>3)))))
	g8 = g5 | int32(uint32(rD)>>(uint((g7^-1)&7)%32))<<4&16
	g9 = g6 + n
	if uint32(h) <= uint32(g9) {
		s = G
		t = r
		u = g8
		goto h
	}
	ha = H + n<<2
	hb = 3
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ha)>>(uint(hb)%32))))))
	hc = g8 | int32(uint32(rE)>>(uint((ha^-1)&7)%32))<<(uint(hb)%32)&8
	hd = g9 + n
	if uint32(h) <= uint32(hd) {
		s = G
		t = r
		u = hc
		goto h
	}
	he = H + n*5
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(he)>>3)))))
	hf = hc | int32(uint32(rF)>>(uint((he^-1)&7)%32))<<2&4
	hg = hd + n
	if uint32(h) <= uint32(hg) {
		s = G
		t = r
		u = hf
		goto h
	}
	hh = H + n*6
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hh)>>3)))))
	hi = hf | int32(uint32(rG)>>(uint((hh^-1)&7)%32))<<1&2
	hj = hg + n
	if uint32(h) <= uint32(hj) {
		s = G
		t = r
		u = hi
		goto h
	}
	hk = H + n*7
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hk)>>3)))))
	hl = 1
	rI = int32(uint32(rH)>>(uint((hk^-1)&7)%32))&hl | hi
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(rI)
	hm = hj + n
	if uint32(hm) < uint32(h) {
		G = G + hl
		H = hm
		goto ce
	}
	O = r
	goto m
b7:
	base.MemoryCopy(m, bT, bU, aW)
	goto b8
b9:
	hI = int32(uint32(dA)>>3) * dz
	goto ca
aF:
	d = j + 4
	bV = 0
	rV = m.G0
	k = rV - 32
	m.G0 = k
	if c == bV {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if dB&1048576 == 0 {
		bW = dB
		goto R
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if hJ == 0 {
		bW = dB
		goto R
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	m.StepsLeft = b - 1
	m.T0[hJ].(func(*base.Module, int32, int32, int32))(m, c, d, rW+1)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bW = rY
R:
	if bW&32768 != 0 {
		goto cf
	}
	dL = bW
cg:
	if dL&65536 != 0 {
		goto ch
	}
	a2 = dL
ci:
	if a2&4 == 0 {
		a4 = a2
		goto w
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sp != 8 {
		a4 = a2
		goto w
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if sq != 1 {
		a4 = a2
		goto w
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ie = 1
	az = sr + ie
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	switch dN - ie {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	case 3:
		goto cl
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(dN)
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	iE = sJ * dN
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(iE)
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = iE & 255
	if 8 <= uint32(dR) {
		goto cm
	}
	iG = int32(uint32(dR*iF+7) >> 3)
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iG
	sK = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a4 = sK
w:
	if a4&16 != 0 {
		goto co
	}
	b6 = a4
cp:
	if b6&8 == 0 {
		d9 = b6
		goto S
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dS == 3 {
		d9 = b6
		goto S
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dS&2 != 0 {
		goto cq
	}
	i2 = 4
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	i3 = s1
	i4 = k | i2
	dT = 1
	i5 = k + 16 | i2
cr:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aC = i3 & 255
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y - aC
	if dS&4 != 0 {
		goto cs
	}
	b7 = dT
ct:
	dU = s2 + 1
	if uint32(y) <= 7 {
		goto cu
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = s3 * b7
	if y == 8 {
		goto cv
	}
	if b9 == 0 {
		goto o
	}
	jB = 0
	jC = jB
	a6 = dU
	d3 = jB
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 0
	jD = d3 << 2
	d5 = *(*int32)(unsafe.Add(a, uint32(jD+(k+16))))
	d6 = *(*int32)(unsafe.Add(a, uint32(jD+k)))
	if d4-d6 < d5 {
		goto cx
	}
	d8 = d4
cy:
	jI = 8
	s8 = d8<<(uint(jI)%32) | int32(uint32(d8&65280)>>(uint(jI)%32))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(s8)
	jJ = d3 + 1
	if jJ != b7 {
		goto cz
	}
	jK = 0
cA:
	jL = jC + 1
	if jL != b9 {
		jC = jL
		a6 = a6 + 2
		d3 = jK
		goto cw
	}
o:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	d9 = s9
S:
	if d9&131072 == 0 {
		goto g
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aj = ta + 1
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tb - 4 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
g:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+226)))
	if tF&8 == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	cb = a9 + 1
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tG - 4 {
	case 0:
		goto cD
	default:
	case 2:
		goto cE
	}
e:
	lf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if lf&1 != 0 {
		goto cF
	}
	lX = lf
cG:
	if lX&32 == 0 {
		goto f
	}
	vg = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aG = vg + 1
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch vh {
	case 0:
		goto cH
	default:
	case 4:
		goto cI
	}
f:
	m.G0 = k + 32
	goto aG
cf:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+396))
	hK = 1
	S = aX + hK
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	T = int32(uint32(rZ^-1)>>7) & hK
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = S + dC
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	switch r0 - 2 {
	case 0:
		goto cJ
	default:
	case 2:
		goto cK
	}
x:
	sk = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dL = sk
	goto cg
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b0 - S
	goto x
cK:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch r7 - 8 {
	case 0:
		goto cL
	default:
		goto x
	case 8:
		goto cM
	}
cJ:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch hL - 8 {
	case 0:
		goto cN
	default:
		goto x
	case 8:
		goto cO
	}
s:
	r4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(r4)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(hL)
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r5 != 4 {
		b0 = aY
		goto r
	}
	r6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r6)
	b0 = aY
	goto r
cO:
	hP = aX + 3
	if T != 0 {
		goto cP
	}
	dH = hP
cQ:
	if T != 0 {
		goto cR
	}
	dI = aX + 5
cS:
	if uint32(ay) <= uint32(dI) {
		aY = dH
		goto s
	}
	bX = dI
	bY = dH
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(r2)
	hQ = 1
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+hQ))))
	*(*uint8)(unsafe.Add(a, uint32(bY+hQ))) = uint8(r3)
	hR = bY + 2
	hS = bX + 4
	if uint32(hS) < uint32(ay) {
		bX = hS
		bY = hR
		goto cT
	}
	aY = hR
	goto s
cN:
	hM = aX + 2
	if T != 0 {
		goto cU
	}
	dD = hM
cV:
	if T != 0 {
		goto cW
	}
	dE = aX + 3
cX:
	if uint32(ay) <= uint32(dE) {
		aY = dD
		goto s
	}
	dF = dE
	dG = dD
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(r1)
	hN = dG + 1
	hO = dF + 2
	if uint32(hO) < uint32(ay) {
		dF = hO
		dG = hN
		goto cY
	}
	aY = hN
	goto s
cU:
	dD = S
	goto cV
cW:
	dE = hM
	goto cX
cP:
	dH = S
	goto cQ
cR:
	dI = hP
	goto cS
t:
	sh = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bZ)
	si = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if si != 6 {
		b0 = a1
		goto r
	}
	sj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(sj)
	b0 = a1
	goto r
cM:
	if T != 0 {
		goto cZ
	}
	h0 = 6
c0:
	h1 = S + h0
	h2 = 48
	if T != 0 {
		goto c1
	}
	dK = 8
c2:
	if uint32(dC) <= uint32(dK) {
		a1 = h1
		bZ = h2
		goto t
	}
	U = S + dK
	V = h1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(sb)
	h3 = 1
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(U+h3))))
	*(*uint8)(unsafe.Add(a, uint32(V+h3))) = uint8(sc)
	h4 = 2
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(U+h4))))
	*(*uint8)(unsafe.Add(a, uint32(V+h4))) = uint8(sd)
	h5 = 3
	se = int32(*(*uint8)(unsafe.Add(a, uint32(U+h5))))
	*(*uint8)(unsafe.Add(a, uint32(V+h5))) = uint8(se)
	h6 = 4
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(U+h6))))
	*(*uint8)(unsafe.Add(a, uint32(V+h6))) = uint8(sf)
	h7 = 5
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(U+h7))))
	*(*uint8)(unsafe.Add(a, uint32(V+h7))) = uint8(sg)
	h8 = V + 6
	h9 = U + 8
	if uint32(h9) < uint32(ay) {
		U = h9
		V = h8
		goto c3
	}
	a1 = h8
	bZ = h2
	goto t
cL:
	if T != 0 {
		goto c4
	}
	hT = 3
c5:
	hU = S + hT
	hV = 24
	if T != 0 {
		goto c6
	}
	dJ = 4
c7:
	if uint32(dC) <= uint32(dJ) {
		a1 = hU
		bZ = hV
		goto t
	}
	aZ = S + dJ
	a0 = hU
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(r8)
	hW = 1
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hW))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hW))) = uint8(r9)
	hX = 2
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hX))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hX))) = uint8(sa)
	hY = a0 + 3
	hZ = aZ + 4
	if uint32(hZ) < uint32(ay) {
		aZ = hZ
		a0 = hY
		goto c8
	}
	a1 = hY
	bZ = hV
	goto t
c4:
	hT = 0
	goto c5
c6:
	dJ = 1
	goto c7
cZ:
	h0 = 0
	goto c0
c1:
	dK = 2
	goto c2
ch:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ia = sl + 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 7 < uint32(ib) {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch ib - 1 {
	case 0:
		dM = 10811744
		goto z
	case 1:
		goto c9
	default:
	case 3:
		goto da
	}
y:
	so = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a2 = so
	goto ci
z:
	if ic == 0 {
		goto y
	}
	b1 = ia
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(dM+sm))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(sn)
	id = b1 + 1
	if uint32(id) < uint32(ia+ic) {
		b1 = id
		goto db
	}
	goto y
da:
	dM = 10812256
	goto z
c9:
	dM = 10812000
	goto z
i:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	goto n
cl:
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	if iz == 0 {
		goto n
	}
	b3 = az
	dQ = iz
	b4 = az
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	iA = sG << 4
	if dQ == 1 {
		goto dd
	}
	iB = 1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b4+iB))))
	sI = sH&15 | iA
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(sI)
	iC = 2
	iD = dQ - iC
	if iD != 0 {
		b3 = b3 + iB
		dQ = iD
		b4 = b4 + iC
		goto dc
	}
	goto n
ck:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 == 0 {
		goto n
	}
	aA = az
	aB = bV
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = az + aB
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	it = sB << 6
	if aB == a3-1 {
		v = it
		w = aA
		goto i
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b2+1))))
	iu = it | sC<<4&48
	if a3-2 == aB {
		v = iu
		w = aA
		goto i
	}
	iv = 2
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(b2+iv))))
	iw = iu | sD<<(uint(iv)%32)&12
	if aB == a3-3 {
		v = iw
		w = aA
		goto i
	}
	ix = 3
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b2+ix))))
	sF = sE&ix | iw
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(sF)
	iy = aB + 4
	if a3 != iy {
		aA = aA + 1
		aB = iy
		goto de
	}
	goto n
cj:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == 0 {
		goto n
	}
	I = bV
	dO = bV
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = az + I
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ss != 0 {
		goto dg
	}
	dP = 0
dh:
	X = az + dO
	if I == P-1 {
		v = dP
		w = X
		goto i
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	if st != 0 {
		goto di
	}
	ig = 0
dj:
	ih = ig | dP
	if I == P-2 {
		v = ih
		w = X
		goto i
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	if su != 0 {
		goto dk
	}
	ii = 0
dl:
	ij = ii | ih
	if I == P-3 {
		v = ij
		w = X
		goto i
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	if sv != 0 {
		goto dm
	}
	ik = 0
dn:
	il = ik | ij
	if I == P-4 {
		v = il
		w = X
		goto i
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(W+4))))
	if sw != 0 {
		goto do
	}
	im = 0
dp:
	in = im | il
	if I == P-5 {
		v = in
		w = X
		goto i
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(W+5))))
	if sx != 0 {
		goto dq
	}
	io = 0
dr:
	ip = io | in
	if P-6 == I {
		v = ip
		w = X
		goto i
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(W+6))))
	if sy != 0 {
		goto ds
	}
	iq = 0
dt:
	ir = iq | ip
	if I == P-7 {
		v = ir
		w = X
		goto i
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(W+7))))
	sA = ir | base.B2i32(sz != 0)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(sA)
	is = I + 8
	if P != is {
		I = is
		dO = dO + 1
		goto df
	}
	goto n
dg:
	dP = 128
	goto dh
di:
	ig = 64
	goto dj
dk:
	ii = 32
	goto dl
dm:
	ik = 16
	goto dn
do:
	im = 8
	goto dp
dq:
	io = 4
	goto dr
ds:
	iq = 2
	goto dt
dd:
	v = iA
	w = b3
	goto i
cm:
	iG = int32(uint32(dR)>>3) * iF
	goto cn
co:
	sL = *(*int32)(unsafe.Add(a, uint32(c)+396))
	iH = sL + 1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sM != 16 {
		goto A
	}
	sN = *(*int32)(unsafe.Add(a, uint32(d)))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	b5 = sN * sO
	if b5 == 0 {
		goto A
	}
	iI = b5 & 3
	if 4 <= uint32(b5) {
		goto du
	}
	iU = iH
dv:
	iV = iI
	a5 = iU
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = 1
	iX = a5 + iW
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(sY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(sX)
	iY = iV - iW
	if iY != 0 {
		iV = iY
		a5 = a5 + 2
		goto dw
	}
A:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	b6 = sZ
	goto cp
du:
	x = iH
	iJ = b5 & -4
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = x + 1
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(sQ)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(sP)
	iL = x + 2
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	iM = x + 3
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(sS)
	*(*uint8)(unsafe.Add(a, uint32(iM))) = uint8(sR)
	iN = 4
	iO = x + iN
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	iP = x + 5
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	*(*uint8)(unsafe.Add(a, uint32(iO))) = uint8(sU)
	*(*uint8)(unsafe.Add(a, uint32(iP))) = uint8(sT)
	iQ = x + 6
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = x + 7
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(sW)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(sV)
	iS = x + 8
	iT = iJ - iN
	if iT != 0 {
		x = iS
		iJ = iT
		goto dx
	}
	if iI == 0 {
		goto A
	}
	iU = iS
	goto dv
cq:
	iZ = 12
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+574)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i0
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+575)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y - i0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y - i1
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	i3 = s0
	i4 = k | iZ
	dT = 3
	i5 = k + 16 | iZ
	goto cr
cs:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6
	*(*int32)(unsafe.Add(a, uint32(i5))) = y - i6
	b7 = dT + 1
	goto ct
cu:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i7 == 0 {
		goto o
	}
	i8 = 255
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if i9 == 3 {
		goto dy
	}
	ja = i8
dz:
	if y != 4 {
		goto dA
	}
	dV = ja
dB:
	if i9 == 1 {
		goto dC
	}
	jb = dV
dD:
	if y == 2 {
		goto dE
	}
	jc = dV
dF:
	jd = 0
	b8 = dU
	je = jd
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = 0
	if y != 0 {
		goto dH
	}
	jm = jf
dI:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(jm)
	jn = 1
	jo = je + jn
	if jo != i7 {
		b8 = b8 + jn
		je = jo
		goto dG
	}
	goto o
dy:
	ja = 17
	goto dz
dA:
	dV = i8
	goto dB
dC:
	jb = 85
	goto dD
dE:
	jc = jb
	goto dF
dH:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dW = y
	dX = aC - y
	jh = jf
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = dW + (jd - aC)
	if 0 < ji {
		goto dK
	}
	jj = int32(uint32(jg)>>(uint(dX)%32)) & jc
dL:
	jk = jh | jj
	jl = dW - aC
	if 0 < jl {
		dW = jl
		dX = dX + aC
		jh = jk
		goto dJ
	}
	jm = jk
	goto dI
dK:
	jj = jg << (uint(ji) % 32)
	goto dL
cv:
	if b9 == 0 {
		goto o
	}
	jp = 0
	jq = jp
	ca = dU
	dY = jp
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 0
	jr = dY << 2
	d0 = *(*int32)(unsafe.Add(a, uint32(jr+(k+16))))
	d1 = *(*int32)(unsafe.Add(a, uint32(jr+k)))
	if dZ-d1 < d0 {
		goto dN
	}
	jw = dZ
dO:
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(jw)
	jx = dY + 1
	if jx != b7 {
		goto dP
	}
	jy = 0
dQ:
	jz = 1
	jA = jq + jz
	if jA != b9 {
		jq = jA
		ca = ca + jz
		dY = jy
		goto dM
	}
	goto o
dN:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aD = d0
	d2 = 0 - d0
	jt = dZ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = base.B2i32(0 < aD)
	if 0 < aD {
		goto dS
	}
	ju = int32(uint32(js) >> (uint(d2) % 32))
dT:
	jv = ju | jt
	if 0 < aD {
		aD = aD - d1
		d2 = d2 + d1
		jt = jv
		goto dR
	}
	jw = jv
	goto dO
dS:
	ju = js << (uint(aD) % 32)
	goto dT
dP:
	jy = jx
	goto dQ
cx:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	jE = s5 | s6<<8
	aE = d5
	d7 = 0 - d5
	jF = d4
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = base.B2i32(0 < aE)
	if 0 < aE {
		goto dV
	}
	jG = int32(uint32(jE) >> (uint(d7) % 32))
dW:
	jH = jG | jF
	if 0 < aE {
		aE = aE - d6
		d7 = d7 + d6
		jF = jH
		goto dU
	}
	d8 = jH
	goto cy
dV:
	jG = jE << (uint(aE) % 32)
	goto dW
cz:
	jK = jJ
	goto cA
cB:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tr == 8 {
		goto dX
	}
	if Y == 0 {
		goto g
	}
	if Y != 1 {
		goto dY
	}
	ea = aj
dZ:
	tE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = base.I32_rotl(tE, int32(16))
	goto g
cC:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tc == 8 {
		goto d0
	}
	if aF == 0 {
		goto g
	}
	J = aj
	jT = aF
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(tn)
	jU = J + 3
	to = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint8)(unsafe.Add(a, uint32(jU))) = uint8(tp)
	jV = 1
	*(*uint16)(unsafe.Add(a, uint32(J+jV))) = uint16(to)
	jW = J + 6
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(jW))))
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(tq)
	*(*uint16)(unsafe.Add(a, uint32(jW))) = uint16(tm)
	jX = jT - jV
	if jX != 0 {
		J = J + 8
		jT = jX
		goto d1
	}
	goto g
d0:
	if aF == 0 {
		goto g
	}
	if aF != 1 {
		goto d2
	}
	ak = aj
d3:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(tk)
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	*(*uint16)(unsafe.Add(a, uint32(ak)+1)) = uint16(tl)
	*(*uint8)(unsafe.Add(a, uint32(ak)+3)) = uint8(tj)
	goto g
d2:
	z = aj
	jM = aF & -2
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	jN = z + 1
	te = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(te)
	jO = 2
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(z+jO))))
	*(*uint16)(unsafe.Add(a, uint32(jN))) = uint16(tf)
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(td)
	jP = z + 4
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = z + 5
	th = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(th)
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(z+6))))
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(ti)
	*(*uint8)(unsafe.Add(a, uint32(z+7))) = uint8(tg)
	jR = z + 8
	jS = jM - jO
	if jS != 0 {
		z = jR
		jM = jS
		goto d4
	}
	if aF&1 == 0 {
		goto g
	}
	ak = jR
	goto d3
dX:
	if Y == 0 {
		goto g
	}
	jY = Y & 3
	if 4 <= uint32(Y) {
		goto d5
	}
	ka = aj
d6:
	a7 = ka
	kb = jY
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = 1
	kd = a7 + kc
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(tA)
	ke = kb - kc
	if ke != 0 {
		a7 = a7 + 2
		kb = ke
		goto d7
	}
	goto g
d5:
	A = aj
	jZ = Y & -4
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = A + 1
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ts)
	j1 = A + 2
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = A + 3
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(tu)
	j3 = 4
	j4 = A + j3
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = A + 5
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(tw)
	j6 = A + 6
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	j7 = A + 7
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(j7))))
	*(*uint8)(unsafe.Add(a, uint32(j6))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(j7))) = uint8(ty)
	j8 = A + 8
	j9 = jZ - j3
	if j9 != 0 {
		A = j8
		jZ = j9
		goto d8
	}
	if jY == 0 {
		goto g
	}
	ka = j8
	goto d6
dY:
	a8 = aj
	kf = Y & -2
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(a8)))
	kg = 16
	*(*int32)(unsafe.Add(a, uint32(a8))) = base.I32_rotl(tC, kg)
	kh = a8 + 4
	tD = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = base.I32_rotl(tD, kg)
	ki = a8 + 8
	kj = kf - 2
	if kj != 0 {
		a8 = ki
		kf = kj
		goto d9
	}
	if Y&1 == 0 {
		goto g
	}
	ea = ki
	goto dZ
cD:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uc == 8 {
		goto ea
	}
	if ab == 0 {
		goto e
	}
	kX = ab & 3
	if 4 <= uint32(ab) {
		goto eb
	}
	k9 = cb
ec:
	bb = k9 + 3
	la = kX
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	lb = -1
	uE = uD ^ lb
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(uE)
	lc = 1
	ld = bb - lc
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	uG = uF ^ lb
	*(*uint8)(unsafe.Add(a, uint32(ld))) = uint8(uG)
	le = la - lc
	if le != 0 {
		bb = bb + 4
		la = le
		goto ed
	}
	goto e
cE:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tH == 8 {
		goto ee
	}
	if Z == 0 {
		goto e
	}
	ku = Z & 3
	if 4 <= uint32(Z) {
		goto ef
	}
	kF = cb
eg:
	ba = kF + 7
	kG = ku
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	kH = -1
	t9 = t8 ^ kH
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(t9)
	kI = 1
	kJ = ba - kI
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	ub = ua ^ kH
	*(*uint8)(unsafe.Add(a, uint32(kJ))) = uint8(ub)
	kK = kG - kI
	if kK != 0 {
		ba = ba + 8
		kG = kK
		goto eh
	}
	goto e
ee:
	if Z == 0 {
		goto e
	}
	kk = Z & 3
	if 4 <= uint32(Z) {
		goto ei
	}
	kr = cb
ej:
	cd = kr + 3
	ks = kk
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	tR = tQ ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(tR)
	kt = ks - 1
	if kt != 0 {
		cd = cd + 4
		ks = kt
		goto ek
	}
	goto e
ei:
	al = a9 + 8
	kl = Z & -4
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cc = -1
	tJ = tI ^ cc
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(tJ)
	eb = 4
	km = al - eb
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	tL = tK ^ cc
	*(*uint8)(unsafe.Add(a, uint32(km))) = uint8(tL)
	kn = al + eb
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	tN = tM ^ cc
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(tN)
	ko = al + 8
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	tP = tO ^ cc
	*(*uint8)(unsafe.Add(a, uint32(ko))) = uint8(tP)
	kp = al + 16
	kq = kl - eb
	if kq != 0 {
		al = kp
		kl = kq
		goto el
	}
	if kk == 0 {
		goto e
	}
	kr = kp - 7
	goto ej
ef:
	B = a9 + 32
	kv = Z & -4
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aa = -1
	tT = tS ^ aa
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(tT)
	kw = B - 25
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	tV = tU ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(tV)
	kx = B - 24
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	tX = tW ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(tX)
	ky = B - 17
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	tZ = tY ^ aa
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(tZ)
	kz = B - 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	t1 = t0 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(t1)
	kA = B - 9
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	t3 = t2 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kA))) = uint8(t3)
	kB = B - 8
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	t5 = t4 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kB))) = uint8(t5)
	kC = B - 1
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	t7 = t6 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kC))) = uint8(t7)
	kD = B + 32
	kE = kv - 4
	if kE != 0 {
		B = kD
		kv = kE
		goto em
	}
	if ku == 0 {
		goto e
	}
	kF = kD - 31
	goto eg
ea:
	if ab == 0 {
		goto e
	}
	kL = ab & 3
	if 4 <= uint32(ab) {
		goto en
	}
	kU = cb
eo:
	cf = kU + 1
	kV = kL
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	um = ul ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(um)
	kW = kV - 1
	if kW != 0 {
		cf = cf + 2
		kV = kW
		goto ep
	}
	goto e
en:
	am = a9 + 4
	kM = ab & -4
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ce = -1
	ue = ud ^ ce
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ue)
	kN = 2
	kO = am - kN
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	ug = uf ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(ug)
	kP = am + kN
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	ui = uh ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(ui)
	kQ = 4
	kR = am + kQ
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	uk = uj ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(uk)
	kS = am + 8
	kT = kM - kQ
	if kT != 0 {
		am = kS
		kM = kT
		goto eq
	}
	if kL == 0 {
		goto e
	}
	kU = kS - 3
	goto eo
eb:
	C = a9 + 16
	kY = ab & -4
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = -1
	uo = un ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(uo)
	kZ = C - 13
	up = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	uq = up ^ ac
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(uq)
	k0 = C - 12
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	us = ur ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(us)
	k1 = C - 9
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	uu = ut ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k1))) = uint8(uu)
	k2 = C - 8
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	uw = uv ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k2))) = uint8(uw)
	k3 = C - 5
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	uy = ux ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(uy)
	k4 = 4
	k5 = C - k4
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	uA = uz ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k5))) = uint8(uA)
	k6 = C - 1
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	uC = uB ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(uC)
	k7 = C + 16
	k8 = kY - k4
	if k8 != 0 {
		C = k7
		kY = k8
		goto er
	}
	if kX == 0 {
		goto e
	}
	k9 = k7 - 15
	goto ec
cF:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ad = uH + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ec&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch uI - 8 {
	case 0:
		goto es
	default:
	case 8:
		goto et
	}
c:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lX = vf
	goto cG
et:
	switch ec - 2 {
	case 0:
		goto eu
	default:
		goto c
	case 4:
		goto ev
	}
es:
	switch ec - 2 {
	case 0:
	default:
		goto c
	case 4:
		goto ew
	}
	if l == 0 {
		goto c
	}
	lw = l & 3
	if 4 <= uint32(l) {
		goto ex
	}
	lH = ad
ey:
	lI = lw
	bd = lH
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = bd + 2
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(lJ))) = uint8(u2)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(u1)
	lK = lI - 1
	if lK != 0 {
		lI = lK
		bd = bd + 3
		goto ez
	}
	goto c
ew:
	if l == 0 {
		goto c
	}
	lg = l & 3
	if 4 <= uint32(l) {
		goto eA
	}
	ls = ad
eB:
	lt = lg
	bc = ls
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = bc + 2
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(lu))) = uint8(uS)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(uR)
	lv = lt - 1
	if lv != 0 {
		lt = lv
		bc = bc + 4
		goto eC
	}
	goto c
eA:
	D = ad
	lh = l & -4
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = D + 2
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(uK)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(uJ)
	lj = 4
	lk = D + lj
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = D + 6
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(uM)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(uL)
	lm = D + 8
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	ln = D + 10
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(uO)
	*(*uint8)(unsafe.Add(a, uint32(ln))) = uint8(uN)
	lo = D + 12
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	lp = D + 14
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	*(*uint8)(unsafe.Add(a, uint32(lo))) = uint8(uQ)
	*(*uint8)(unsafe.Add(a, uint32(lp))) = uint8(uP)
	lq = D + 16
	lr = lh - lj
	if lr != 0 {
		D = lq
		lh = lr
		goto eD
	}
	if lg == 0 {
		goto c
	}
	ls = lq
	goto eB
ex:
	E = ad
	lx = l & -4
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = E + 2
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(uU)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(uT)
	lz = E + 3
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	lA = E + 5
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(uW)
	*(*uint8)(unsafe.Add(a, uint32(lA))) = uint8(uV)
	lB = E + 6
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = E + 8
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(uY)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(uX)
	lD = E + 9
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	lE = E + 11
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	*(*uint8)(unsafe.Add(a, uint32(lD))) = uint8(u0)
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(uZ)
	lF = E + 12
	lG = lx - 4
	if lG != 0 {
		E = lF
		lx = lG
		goto eE
	}
	if lw == 0 {
		goto c
	}
	lH = lF
	goto ey
eu:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eF
	}
	bf = ad
eG:
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(ve)
	*(*uint16)(unsafe.Add(a, uint32(bf)+4)) = uint16(vd)
	goto c
ev:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eH
	}
	be = ad
eI:
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(be)+4)))
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(u8)
	*(*uint16)(unsafe.Add(a, uint32(be)+4)) = uint16(u7)
	goto c
eH:
	lL = l & -2
	an = ad
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	lM = an + 4
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(u4)
	*(*uint16)(unsafe.Add(a, uint32(lM))) = uint16(u3)
	lN = an + 8
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(lN))))
	lO = an + 12
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	*(*uint16)(unsafe.Add(a, uint32(lN))) = uint16(u6)
	*(*uint16)(unsafe.Add(a, uint32(lO))) = uint16(u5)
	lP = an + 16
	lQ = lL - 2
	if lQ != 0 {
		lL = lQ
		an = lP
		goto eJ
	}
	if l&1 == 0 {
		goto c
	}
	be = lP
	goto eI
eF:
	lR = l & -2
	ao = ad
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	lS = ao + 4
	va = int32(*(*uint16)(unsafe.Add(a, uint32(lS))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(va)
	*(*uint16)(unsafe.Add(a, uint32(lS))) = uint16(u9)
	lT = ao + 6
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(lT))))
	lU = ao + 10
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	*(*uint16)(unsafe.Add(a, uint32(lT))) = uint16(vc)
	*(*uint16)(unsafe.Add(a, uint32(lU))) = uint16(vb)
	lV = ao + 12
	lW = lR - 2
	if lW != 0 {
		lR = lW
		ao = lV
		goto eK
	}
	if l&1 == 0 {
		goto c
	}
	bf = lV
	goto eG
cI:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch vs - 8 {
	case 0:
		goto eL
	default:
		goto f
	case 8:
		goto eM
	}
cH:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cg == 0 {
		goto f
	}
	lY = cg & 3
	if 4 <= uint32(cg) {
		goto eN
	}
	l8 = aG
eO:
	l9 = lY
	ci = l8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	vr = vq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(vr)
	ma = 1
	mb = l9 - ma
	if mb != 0 {
		l9 = mb
		ci = ci + ma
		goto eP
	}
	goto f
eN:
	ap = aG
	lZ = cg & -4
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ch = -1
	vj = vi ^ ch
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(vj)
	l2 = ap + 1
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	vl = vk ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(vl)
	l3 = ap + 2
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	vn = vm ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(vn)
	l4 = ap + 3
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	vp = vo ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(vp)
	l5 = 4
	l6 = ap + l5
	l7 = lZ - l5
	if l7 != 0 {
		ap = l6
		lZ = l7
		goto eQ
	}
	if lY == 0 {
		goto f
	}
	l8 = l6
	goto eO
eM:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ef == 0 {
		goto f
	}
	mo = 1
	mp = int32(uint32(ef-mo)>>2) + mo
	mq = mp & 3
	if 13 <= uint32(ef) {
		goto eR
	}
	mC = aG
eS:
	mD = mq
	bg = mC
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	mE = -1
	vU = vT ^ mE
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(vU)
	mF = 1
	mG = bg + mF
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	vW = vV ^ mE
	*(*uint8)(unsafe.Add(a, uint32(mG))) = uint8(vW)
	mH = mD - mF
	if mH != 0 {
		mD = mH
		bg = bg + 4
		goto eT
	}
	goto f
eL:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ed == 0 {
		goto f
	}
	ee = 1
	mc = int32(uint32(ed-ee)>>(uint(ee)%32)) + ee
	md = mc & 3
	if 7 <= uint32(ed) {
		goto eU
	}
	ml = aG
eV:
	mm = md
	ck = ml
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	vC = vB ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(vC)
	mn = mm - 1
	if mn != 0 {
		mm = mn
		ck = ck + 2
		goto eW
	}
	goto f
eU:
	aq = aG
	me = mc & -4
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cj = -1
	vu = vt ^ cj
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(vu)
	mf = aq + 2
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	vw = vv ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(vw)
	mg = 4
	mh = aq + mg
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	vy = vx ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(vy)
	mi = aq + 6
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	vA = vz ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(vA)
	mj = aq + 8
	mk = me - mg
	if mk != 0 {
		aq = mj
		me = mk
		goto eX
	}
	if md == 0 {
		goto f
	}
	ml = mj
	goto eV
eR:
	F = aG
	mr = mp & 2147483644
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ae = -1
	vE = vD ^ ae
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(vE)
	ms = F + 1
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	vG = vF ^ ae
	*(*uint8)(unsafe.Add(a, uint32(ms))) = uint8(vG)
	mt = 4
	mu = F + mt
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	vI = vH ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mu))) = uint8(vI)
	mv = F + 5
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(mv))))
	vK = vJ ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mv))) = uint8(vK)
	mw = F + 8
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	vM = vL ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(vM)
	mx = F + 9
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	vO = vN ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mx))) = uint8(vO)
	my = F + 12
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(my))))
	vQ = vP ^ ae
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(vQ)
	mz = F + 13
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	vS = vR ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(vS)
	mA = F + 16
	mB = mr - mt
	if mB != 0 {
		F = mA
		mr = mB
		goto eY
	}
	if mq == 0 {
		goto f
	}
	mC = mA
	goto eS
aJ:
	switch cl - 2 {
	case 0:
		mV = 6
		goto T
	default:
		goto l
	case 4:
		goto eZ
	}
aI:
	switch cl - 2 {
	case 0:
		eg = 3
	default:
		goto l
	case 4:
		goto e0
	}
e1:
	if aH == 0 {
		goto l
	}
	mK = 1
	mL = mJ + mK
	if aH != mK {
		goto e2
	}
	aJ = mL
e3:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	wb = wa - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(wb)
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	wd = wc - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(wd)
	goto l
e0:
	eg = 4
	goto e1
e2:
	mM = aH & -2
	aI = mL
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 2
	mN = aI + eh
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	mO = 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aI+mO))))
	v3 = v2 - mP
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(v3)
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	v5 = v4 - mP
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(v5)
	bh = eg + aI
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+mO))))
	v7 = v6 - mQ
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(v7)
	mR = bh + eh
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	v9 = v8 - mQ
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(v9)
	mS = eg + bh
	mT = mM - eh
	if mT != 0 {
		mM = mT
		aI = mS
		goto e4
	}
	if aH&1 == 0 {
		goto l
	}
	aJ = mS
	goto e3
T:
	if aH == 0 {
		goto l
	}
	mW = aH
	af = mJ + 3
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = af + 3
	we = int32(*(*uint8)(unsafe.Add(a, uint32(mX))))
	mY = 2
	mZ = af + mY
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	bi = 8
	ei = 1
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(af+ei))))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	m0 = wg | wh<<(uint(bi)%32)
	m1 = we | wf<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(m1)
	m2 = af - ei
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	m3 = af - mY
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = wi | wj<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(m2))) = uint8(m4)
	wk = int32(uint32(m1) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mZ))) = uint8(wk)
	wl = int32(uint32(m4) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(wl)
	m5 = mW - ei
	if m5 != 0 {
		mW = m5
		af = mV + af
		goto e5
	}
	goto l
eZ:
	mV = 8
	goto T
aK:
	if ag == 0 {
		goto b
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if int32(uint32(wz)>>(uint(ek)%32)) != 0 {
		goto e6
	}
e7:
	if ag < 2 {
		goto b
	}
	eK = ar - 1
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if wA != 0 {
		goto e9
	}
fa:
	ni = eK - 1
	if uint32(bj) < uint32(ni) {
		eK = ni
		goto e8
	}
	goto b
aL:
	if ag == 0 {
		goto b
	}
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cq = int32(uint32(wt) >> (uint(ek) % 32))
	ew = int32(uint32(cq) >> 6)
	ex = 3
	ey = int32(uint32(cq)>>4) & ex
	ez = int32(uint32(cq)>>2) & ex
	eA = cq & ex
	eB = *(*int32)(unsafe.Add(a, uint32(c)+428))
	wu = base.B2i32(eB < eA)
	if eB < eA {
		goto fb
	}
	cr = eB
fc:
	wv = base.B2i32(uint32(cr) < uint32(ez))
	if uint32(cr) < uint32(ez) {
		goto fd
	}
	cs = cr
fe:
	ww = base.B2i32(uint32(cs) < uint32(ey))
	if uint32(cs) < uint32(ey) {
		goto ff
	}
	ct = cs
fg:
	if uint32(ct) < uint32(ew) {
		goto fh
	}
	eC = ct
fi:
	nf = 0
	if base.B2i32(ww|(wv|wu) == nf)&base.B2i32(uint32(ew) <= uint32(ct)) == nf {
		goto fj
	}
fk:
	if ag < 2 {
		goto b
	}
	cu = eC
	eD = ar - 1
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eE = int32(uint32(cv) >> 6)
	eF = 3
	eG = int32(uint32(cv)>>4) & eF
	eH = int32(uint32(cv)>>2) & eF
	eI = cv & eF
	if cu < eI {
		goto fm
	}
	cw = cu
fn:
	wx = base.B2i32(uint32(cw) < uint32(eH))
	if uint32(cw) < uint32(eH) {
		goto fo
	}
	cx = cw
fp:
	wy = base.B2i32(uint32(cx) < uint32(eG))
	if uint32(cx) < uint32(eG) {
		goto fq
	}
	cy = cx
fr:
	if uint32(cy) < uint32(eE) {
		goto fs
	}
	eJ = cy
ft:
	ng = 0
	if base.B2i32(wy|(base.B2i32(uint32(cu) < uint32(eI))|wx) == ng)&base.B2i32(uint32(eE) <= uint32(cy)) == ng {
		goto fu
	}
fv:
	nh = eD - 1
	if uint32(bj) < uint32(nh) {
		cu = eJ
		eD = nh
		goto fl
	}
	goto b
aM:
	if ag == 0 {
		goto b
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	nb = int32(uint32(wr) >> (uint(ek) % 32))
	eo = int32(uint32(nb) >> 4)
	ep = nb & 15
	eq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	ws = base.B2i32(eq < ep)
	if eq < ep {
		goto fw
	}
	cn = eq
fx:
	if uint32(cn) < uint32(eo) {
		goto fy
	}
	er = cn
fz:
	nc = 0
	if base.B2i32(ws == nc)&base.B2i32(uint32(eo) <= uint32(cn)) == nc {
		goto fA
	}
fB:
	if ag < 2 {
		goto b
	}
	co = er
	es = ar - 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	et = int32(uint32(nd) >> 4)
	eu = nd & 15
	if co < eu {
		goto fD
	}
	cp = co
fE:
	if uint32(cp) < uint32(et) {
		goto fF
	}
	ev = cp
fG:
	if base.B2i32(uint32(et) <= uint32(cp))&base.B2i32(uint32(eu) <= uint32(co)) == 0 {
		goto fH
	}
fI:
	ne = es - 1
	if uint32(bj) < uint32(ne) {
		co = ev
		es = ne
		goto fC
	}
	goto b
aN:
	if ag == 0 {
		goto b
	}
	wq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	el = ar
	em = wq
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if em < en {
		goto fK
	}
	m9 = em
fL:
	na = el - 1
	if uint32(bj) < uint32(na) {
		el = na
		em = m9
		goto fJ
	}
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = en
	m9 = en
	goto fL
fw:
	cn = ep
	goto fx
fy:
	er = eo
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = er
	goto fB
fD:
	cp = eu
	goto fE
fF:
	ev = et
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = ev
	goto fI
fb:
	cr = eA
	goto fc
fd:
	cs = ez
	goto fe
ff:
	ct = ey
	goto fg
fh:
	eC = ew
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eC
	goto fk
fm:
	cw = eI
	goto fn
fo:
	cx = eH
	goto fp
fq:
	cy = eG
	goto fr
fs:
	eJ = eE
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eJ
	goto fv
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto e7
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto fa
aO:
	ai = -257
	p = ah & (0 - ah)
	goto q
aP:
	ai = 0
	p = ah
	goto q
aQ:
	nm = nl
	nn = f & 33554428
	bk = i
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*int8)(unsafe.Add(a, uint32(bk+1))))
	np = no & 255
	if no < 0 {
		goto fN
	}
	nq = np
fO:
	nr = int32(*(*int8)(unsafe.Add(a, uint32(bk+2))))
	ns = nr & 255
	if nr < 0 {
		goto fP
	}
	nt = ns
fQ:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(bk+3))))
	nv = nu & 255
	if nu < 0 {
		goto fR
	}
	nw = nv
fS:
	eM = bk + 4
	nx = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	ny = nx & 255
	if nx < 0 {
		goto fT
	}
	nz = ny
fU:
	eN = nm + nq + nt + nw + nz
	nA = nn - 4
	if nA != 0 {
		nm = eN
		nn = nA
		bk = eM
		goto fM
	}
	if nk == 0 {
		ai = eN
		p = ah
		goto q
	}
	nB = eN
	nC = eM
	goto aR
fN:
	nq = 256 - np
	goto fO
fP:
	nt = 256 - ns
	goto fQ
fR:
	nw = 256 - nv
	goto fS
fT:
	nz = 256 - ny
	goto fU
aT:
	nH = 256 - nG
	goto aU
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+400))
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(eP)
	eQ = i + eP
	eR = bl + eP
	if e == 0 {
		cz = eR
		cA = eQ
		goto U
	}
	nL = 7
	nM = e & nL
	if uint32(nL) <= uint32(e-1) {
		goto fV
	}
	nW = eR
	nX = eQ
fW:
	nY = nM
	eV = nW
	eW = nX
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(wK)
	eX = 1
	nZ = eW + eX
	n0 = eV + eX
	n1 = nY - eX
	if n1 != 0 {
		nY = n1
		eV = n0
		eW = nZ
		goto fX
	}
	cz = n0
	cA = nZ
U:
	if uint32(f) <= uint32(e) {
		o = bl
		goto d
	}
	eY = (f - e) & 3
	if eY == 0 {
		goto fY
	}
	n2 = eY
	eZ = cz
	e0 = cA
	n3 = i
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	cB = 1
	e1 = n3 + cB
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	wN = wL - wM
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(wN)
	n4 = eZ + cB
	n5 = e0 + cB
	n6 = n2 - cB
	if n6 != 0 {
		n2 = n6
		eZ = n4
		e0 = n5
		n3 = e1
		goto fZ
	}
	n7 = eY + e
	n8 = n4
	n9 = n5
	oa = e1
f0:
	if 4294967292 < uint32(e-f) {
		o = bl
		goto d
	}
	aK = oa + 4
	ob = f - n7
	aL = n8
	aM = n9
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	e2 = 3
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e2))))
	wQ = wO - wP
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(wQ)
	e3 = 1
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e3))))
	e4 = 2
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e4))))
	wT = wR - wS
	*(*uint8)(unsafe.Add(a, uint32(aL+e3))) = uint8(wT)
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e4))))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e3))))
	wW = wU - wV
	*(*uint8)(unsafe.Add(a, uint32(aL+e4))) = uint8(wW)
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e2))))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	wZ = wX - wY
	*(*uint8)(unsafe.Add(a, uint32(aL+e2))) = uint8(wZ)
	cC = 4
	oc = ob - cC
	if oc != 0 {
		aK = aK + cC
		ob = oc
		aL = aL + cC
		aM = aM + cC
		goto f1
	}
	o = bl
	goto d
fV:
	nN = e & 56
	K = eR
	L = eQ
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(wC)
	nO = 1
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(L+nO))))
	*(*uint8)(unsafe.Add(a, uint32(K+nO))) = uint8(wD)
	nP = 2
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(L+nP))))
	*(*uint8)(unsafe.Add(a, uint32(K+nP))) = uint8(wE)
	nQ = 3
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(L+nQ))))
	*(*uint8)(unsafe.Add(a, uint32(K+nQ))) = uint8(wF)
	nR = 4
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(L+nR))))
	*(*uint8)(unsafe.Add(a, uint32(K+nR))) = uint8(wG)
	nS = 5
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(L+nS))))
	*(*uint8)(unsafe.Add(a, uint32(K+nS))) = uint8(wH)
	nT = 6
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(L+nT))))
	*(*uint8)(unsafe.Add(a, uint32(K+nT))) = uint8(wI)
	nU = 7
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+nU))))
	*(*uint8)(unsafe.Add(a, uint32(K+nU))) = uint8(wJ)
	eS = 8
	eT = L + eS
	eU = K + eS
	nV = nN - eS
	if nV != 0 {
		nN = nV
		K = eU
		L = eT
		goto f2
	}
	if nM == 0 {
		cz = eU
		cA = eT
		goto U
	}
	nW = eU
	nX = eT
	goto fW
fY:
	n7 = e
	n8 = cz
	n9 = cA
	oa = i
	goto f0
aW:
	cF = 0
	fj = cE
	fk = e6
	goto I
aX:
	ot = 0
	ou = cE
	ov = e6
	goto a7
aZ:
	ol = 256 - ok
	goto a0
a1:
	on = 256 - om
	goto a2
a3:
	op = 256 - oo
	goto a4
a5:
	or = 256 - oq
	goto a6
a9:
	oz = 256 - oy
	goto ba
bc:
	oG = 256 - oF
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oH
	goto bf
bg:
	as = *(*int32)(unsafe.Add(a, uint32(c)+400))
	w2 = 2
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(w2)
	if f == 0 {
		o = as
		goto d
	}
	oI = 3
	oJ = f & oI
	fq = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if uint32(f-1) < uint32(oI) {
		goto f3
	}
	bm = 0
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = bm + as
	fr = 1
	cL = bm + i
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fr))))
	cM = fq + bm
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fr))))
	w5 = w3 - w4
	*(*uint8)(unsafe.Add(a, uint32(cK+fr))) = uint8(w5)
	fs = 2
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fs))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fs))))
	w8 = w6 - w7
	*(*uint8)(unsafe.Add(a, uint32(cK+fs))) = uint8(w8)
	ft = 3
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+ft))))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(cM+ft))))
	xb = w9 - xa
	*(*uint8)(unsafe.Add(a, uint32(cK+ft))) = uint8(xb)
	cN = 4
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(cL+cN))))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN))))
	xe = xc - xd
	*(*uint8)(unsafe.Add(a, uint32(cK+cN))) = uint8(xe)
	bn = bm + cN
	if f&-4 != bn {
		bm = bn
		goto f4
	}
	if oJ == 0 {
		o = as
		goto d
	}
	oK = fq + bn
	oL = bn + i
	oM = bn + as
f5:
	fu = 1
	fv = oK + fu
	oN = oJ
	fw = oM + fu
	fx = oL + fu
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	xh = xf - xg
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(xh)
	cO = 1
	oO = oN - cO
	if oO != 0 {
		fv = fv + cO
		oN = oO
		fw = fw + cO
		fx = fx + cO
		goto f6
	}
	o = as
	goto d
f3:
	oK = fq
	oL = i
	oM = as
	goto f5
bh:
	cT = 0
	goto L
bj:
	oR = 256 - oQ
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oS
	goto bm
bn:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xm = 3
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(xm)
	fD = 1
	cV = i + fD
	cW = bo + fD
	xn = *(*int32)(unsafe.Add(a, uint32(c)+392))
	cX = xn + fD
	if e == 0 {
		bs = cX
		bt = cW
		bu = cV
		goto V
	}
	oT = 3
	oU = e & oT
	if uint32(oT) <= uint32(e-1) {
		goto f7
	}
	oY = cX
	oZ = cW
	o0 = cV
f8:
	fG = oY
	fH = oZ
	fI = o0
	o1 = oU
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	br = 1
	xC = xA - int32(uint32(xB)>>(uint(br)%32))
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(xC)
	o2 = fI + br
	o3 = fH + br
	o4 = fG + br
	o5 = o1 - br
	if o5 != 0 {
		fG = o4
		fH = o3
		fI = o2
		o1 = o5
		goto f9
	}
	bs = o4
	bt = o3
	bu = o2
V:
	if uint32(f) <= uint32(e) {
		o = bo
		goto d
	}
	o6 = 1
	o7 = e + o6
	if (f-e)&o6 != 0 {
		goto ga
	}
	o8 = bs
	o9 = bt
	pa = bu
	pb = e
	pc = i
gb:
	if o7 == f {
		o = bo
		goto d
	}
	c1 = o8
	c2 = pc + 2
	c3 = o9
	c4 = pa
	pd = f - pb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	aR = 1
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(c2-aR))))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	xK = xH - int32(uint32(xI+xJ)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(xK)
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(c4+aR))))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(c1+aR))))
	xO = xL - int32(uint32(xM+xN)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3+aR))) = uint8(xO)
	bw = 2
	pe = pd - bw
	if pe != 0 {
		c1 = c1 + bw
		c2 = c2 + bw
		c3 = c3 + bw
		c4 = c4 + bw
		pd = pe
		goto gc
	}
	o = bo
	goto d
f7:
	bp = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = bp + cW
	cZ = bp + cV
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = cX + bp
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	at = 1
	xq = xo - int32(uint32(xp)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(xq)
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+at))))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(c0+at))))
	xt = xr - int32(uint32(xs)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+at))) = uint8(xt)
	fE = 2
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fE))))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fE))))
	xw = xu - int32(uint32(xv)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fE))) = uint8(xw)
	fF = 3
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fF))))
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fF))))
	xz = xx - int32(uint32(xy)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fF))) = uint8(xz)
	bq = bp + 4
	if e&60 != bq {
		bp = bq
		goto gd
	}
	oV = cX + bq
	oW = bq + cW
	oX = bq + cV
	if oU == 0 {
		bs = oV
		bt = oW
		bu = oX
		goto V
	}
	oY = oV
	oZ = oW
	o0 = oX
	goto f8
ga:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bv = 1
	xG = xD - int32(uint32(xE+xF)>>(uint(bv)%32))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(xG)
	o8 = bs + bv
	o9 = bt + bv
	pa = bu + bv
	pb = o7
	pc = i + bv
	goto gb
bo:
	c8 = 0
	fS = c7
	fT = c6
	fU = bx
	goto N
bp:
	pr = 0
	fN = c7
	fO = bx
	fP = c6
	goto bv
br:
	pl = 256 - pk
	goto bs
bt:
	pn = 256 - pm
	goto bu
bw:
	pt = 256 - ps
	goto bx
bz:
	pw = 256 - pv
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = px
	goto bC
B:
	if uint32(f) <= uint32(e) {
		o = dd
		goto d
	}
	gB = gy
	gC = bC
	qg = f - e
	gD = gz
	gE = gA
	gF = bD
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	gH = qi - gG
	qj = 31
	qk = gH >> (uint(qj) % 32)
	ql = gH ^ qk - qk
	gI = qh - gG
	qm = gH + gI
	qn = qm >> (uint(qj) % 32)
	qo = qm ^ qn - qn
	if uint32(qo) < uint32(ql) {
		goto gf
	}
	gJ = qh
gg:
	qp = gI >> 31
	qq = gI ^ qp - qp
	if uint32(qo) < uint32(qq) {
		goto gh
	}
	qr = qi
gi:
	if uint32(ql) < uint32(qq) {
		goto gj
	}
	qs = qr
gk:
	yr = yq - qs
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(yr)
	aT = 1
	qt = qg - aT
	if qt != 0 {
		gB = gB + aT
		gC = gC + aT
		qg = qt
		gD = gD + aT
		gE = gE + aT
		gF = gF + aT
		goto ge
	}
	o = dd
	goto d
W:
	gv = p8
	gw = p9
	qb = pz
	gx = qa
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	yp = yn - yo
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(yp)
	dm = 1
	qc = gv + dm
	qd = gx + dm
	qe = gw + dm
	qf = qb - dm
	if qf != 0 {
		gv = qc
		gw = qe
		qb = qf
		gx = qd
		goto gl
	}
	gy = qc
	gz = qe
	gA = qd
	goto B
gm:
	p5 = bF + bC
	p6 = bF + de
	p7 = bF + bD
	if pz == 0 {
		gy = p7
		gz = p5
		gA = p6
		goto B
	}
	p8 = p7
	p9 = p5
	qa = p6
	goto W
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+400))
	x0 = 4
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(x0)
	f1 = 1
	bC = i + f1
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bD = x1 + f1
	de = dd + f1
	if e == 0 {
		goto gn
	}
	py = 3
	pz = e & py
	if uint32(e-1) < uint32(py) {
		goto gp
	}
	bE = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = bE + de
	dg = bE + bC
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	dh = bE + bD
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	x4 = x2 - x3
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(x4)
	f2 = 1
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f2))))
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f2))))
	x7 = x5 - x6
	*(*uint8)(unsafe.Add(a, uint32(df+f2))) = uint8(x7)
	f3 = 2
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f3))))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f3))))
	ya = x8 - x9
	*(*uint8)(unsafe.Add(a, uint32(df+f3))) = uint8(ya)
	f4 = 3
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f4))))
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f4))))
	yd = yb - yc
	*(*uint8)(unsafe.Add(a, uint32(df+f4))) = uint8(yd)
	bF = bE + 4
	if e&60 != bF {
		bE = bF
		goto gq
	}
	goto gm
gn:
	gy = bD
	gz = bC
	gA = de
	goto B
gp:
	p8 = bD
	p9 = bC
	qa = de
	goto W
bE:
	gf = bG
	gg = dj
	dk = 0
	gh = bH
	goto P
bF:
	ga = bH
	gb = bG
	gc = dj
	pM = 0
	goto bL
bH:
	pG = 256 - pF
	goto bI
bJ:
	pI = 256 - pH
	goto bK
bM:
	pO = 256 - pN
	goto bN
bP:
	gs = gp
	goto bQ
bR:
	p0 = gs
	goto bS
bT:
	p1 = gs
	goto bU
bV:
	p3 = 256 - p2
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = p4
	goto bY
gf:
	gJ = gG
	goto gg
gh:
	qr = gJ
	goto gi
gj:
	qs = gJ
	goto gk
bZ:
	yu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = qu
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = yu
	goto b0
b1:
	if c == 0 {
		goto u
	}
	yy = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yz = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if uint32(yz) <= uint32(yy) {
		goto u
	}
	qx = 0
	m.StepsLeft = b - 1
	Fn7823(m, c, qx, qx, 2)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if qy != 0 {
		goto gr
	}
u:
	goto b2
gr:
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn7852(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, jc, a5, dy, dz, dA, dB, dC, dD, l, F, dE, bF, dF, dG, dH int32
	var dI, jd, je, dJ, dK, bG, dL, jf, dM, a6, jg, jh, dN, dO, ji, bH int32
	var jj, W, jk, dP, r, c, X, ay, a7, az, s, j, aA, n, dQ, dR int32
	var dS, dT, Y, dU, dV, dW, dX, aB, Z, dY, dZ, aa, d0, d1, aC, a8 int32
	var d2, d3, d4, bI, d5, d6, ab, d7, aD, a9, d8, d9, ea, bJ, eb, ec int32
	var z, ed, t, jl, ee, jm, ef, ac, bK, eg, ad, aE, eh, ei, ej, ek int32
	var el, jn, jo, em, en, eo, ep, eq, er, es, et, eu, jp, jq, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, jr, js, eE, eF, eG, eH, ba, bb, bc int32
	var bd, eI, o, eJ, p, eK, eL, A, bL, be, aF, bf, aG, jt, eM, ju int32
	var jv, u, jw, jx, eN, bM, jy, jz, jA, bN, ae, jB, eO, bO, eP, eQ int32
	var bP, eR, eS, bQ, jC, eT, jD, jE, eU, aH, eV, aI, aJ, eW, eX, eY int32
	var eZ, G, H, jF, e0, e1, af, e2, jG, jH, bR, jI, jJ, jK, e3, e4 int32
	var e5, bS, aK, jL, bg, jM, e6, jN, jO, e7, jP, jQ, e8, jR, jS, bT int32
	var e9, fa, bh, jT, jU, fb, fc, jV, v, jW, jX, bi, bj, bk, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, bl, j7, j8, j9, ka, kb, kc, kd, ke int32
	var kf, kg, kh, fd, ki, kj, kk, kl, fe, km, kn, aL, ko, ff, fg, fh int32
	var fi, kp, bU, w, kq, bV, bm, bW, kr, bX, fj, bY, ag, ks, fk, fl int32
	var kt, fm, ku, fn, fo, kv, fp, kw, fq, kx, fr, ky, kz, kA, kB, kC int32
	var bZ, fs, ft, fu, b0, fv, aM, ah, bn, b1, kD, ai, B, fw, fx, I int32
	var fy, kE, fz, fA, kF, fB, fC, kG, kH, kI, kJ, aN, fD, fE, kK, b2 int32
	var kL, aj, C, fF, fG, J, fH, kM, fI, fJ, kN, fK, fL, kO, kP, kQ int32
	var kR, aO, fM, fN, b3, kS, ak, D, fO, fP, K, fQ, kT, fR, fS, kU int32
	var fT, fU, kV, kW, kX, kY, aP, fV, fW, kZ, fX, fY, fZ, b4, f0, k0 int32
	var b5, b6, f1, f2, k1, f3, f4, f5, E, e, g, k2, b7, b8, k3, k4 int32
	var q, al, b9, am, ca, f6, bo, f7, f8, bp, f9, k5, cb, ga, gb, gc int32
	var L, aQ, k6, aR, gd, k7, ge, k8, cc, k9, N, gf, cd, gg, bq, gh int32
	var la, ce, lb, gi, gj, gk, O, aS, lc, aT, br, gl, ld, gm, le, gn int32
	var lf, gp, lg, lh, li, lj, an, lk, ll, gq, lm, cf, ln, cg, gr, lo int32
	var gs, lp, gt, lq, ch, lr, ls, lt, lu, lv, gu, gv, gw, gx, gy, gz int32
	var gA, ao, ap, bs, gB, ci, gC, cj, gD, lw, lx, ck, cl, cm, bt, gE int32
	var cn, gF, co, gG, ly, lz, cp, cq, cr, cs, ct, cu, cv, bu, d, lA int32
	var lB, aU, bv, aV, lC, lD, gH, lE, cw, cx, cy, cz, lF, lG, gI, lH int32
	var lI, lJ, lK, lL, gJ, lM, lN, lO, lP, lQ, cA, x, cB, gK, aq, lR int32
	var gL, gM, lS, lT, gN, lU, gO, gP, lV, lW, gQ, lX, cC, lY, lZ, gR int32
	var l1, l2, gS, l3, l4, gT, l5, gU, l6, l7, l8, gV, gW, gX, gY, gZ int32
	var g0, g1, l9, g2, g3, g4, g5, g6, g7, g8, ma, mb, f, h, mc, md int32
	var aW, g9, me, ha, cD, mf, aX, hb, mg, hc, cE, mh, k, mi, mj, mk int32
	var hd, ml, he, cF, mm, aY, hf, mn, hg, cG, mo, aZ, hh, mp, hi, cH int32
	var mq, a0, hj, mr, hk, cI, ms, a1, hl, mt, hm, cJ, mu, a2, hn, mv int32
	var ho, cK, mw, cL, mx, my, mz, hp, a3, hq, y, hr, cM, P, mA, mB int32
	var hs, mC, mD, ht, mE, mF, hu, mG, mH, hv, mI, mJ, hw, mK, mL, hx int32
	var hy, ar, mM, mN, mO, mP, mQ, mR, cN, Q, mS, i, hz, hA, hB, hC int32
	var hD, bw, R, hE, mT, mU, hF, mV, mW, hG, mX, mY, hH, mZ, m0, cO int32
	var hI, hJ, bx, m1, m2, hK, hL, hM, hN, hO, hP, by, S, hQ, m3, m4 int32
	var hR, m5, m6, hS, m7, m8, hT, m9, na, cP, hU, hV, bz, nb, nc, hW int32
	var hX, hY, hZ, h0, h1, bA, h2, T, nd, ne, h3, nf, ng, h4, nh, ni int32
	var h5, nj, nk, cQ, h6, h7, bB, nl, nm, h8, nn, h9, ia, ib, ic, id int32
	var ie, no, np, nq, ig, nr, ih, as, ii, ij, ns, ik, cR, at, nt, nu int32
	var il, im, in, nv, nw, nx, au, ny, U, bC, io, nz, ip, iq, ir, av int32
	var nA, cS, is, it, iu, aw, nB, nC, iv, iw, ax, nD, cT, cU, ix, iy int32
	var a4, nE, nF, nG, nH, nI, iz, nJ, nK, nL, nM, nN, iA, iB, nO, iC int32
	var iD, iE, nP, iF, iG, nQ, iH, nR, nS, nT, nU, nV, nW, nX int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, bD, c7, bE, c8 float64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, iI, dl, iJ, dm float64
	var dn, do, iK, nY, dp, iL, nZ, dq, iM, n0, dr, iN, iO, iP, n1, ds float64
	var dt, iQ, n2, iR, n3, iS, n4, iT, n5, iU, n6, iV, n7, du, dv, dw float64
	var dx, iW, n8, iX, n9, iY, oa, iZ, ob, i0, oc, i1, od, i2, oe, i3 float64
	var of, i4, og, i5, oh, i6, oi, i7, oj, i8, ok, i9, ol, ja, om, jb float64
	var on float64
	var oo int64
	_ = mc
	V = 0
	jc = m.G0
	a5 = jc - 16
	m.G0 = a5
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if dy != 0 {
		l = dy
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if dz != 0 {
		l = dz
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if dA != 0 {
		l = dA
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if dB == 0 {
		goto u
	}
	cV = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(dB)), float64(0.5)))
	if base.F64_ge(cV, float64(-2.147483648e+09)) != 0 {
		goto ak
	}
	dC = 0
al:
	if base.F64_le(cV, float64(2.147483647e+09)) != 0 {
		goto am
	}
	dD = 0
an:
	l = dD
k:
	if l <= 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if 0 < F {
		goto ao
	}
	cX = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l)), float64(0.5)))
	if base.F64_ge(cX, float64(-2.147483648e+09)) != 0 {
		goto ap
	}
	dH = 0
aq:
	if base.F64_le(cX, float64(2.147483647e+09)) != 0 {
		goto ar
	}
	dI = 0
as:
	dK = l
	bG = dI
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = dK
	dL = bG
au:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dM = dL
	a6 = jf & -8193
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a6
	if a6&262272 == 262144 {
		goto aw
	}
ax:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(uint32(dM-105001) < 4294957295) == 0 {
		goto ay
	}
	bH = dN
az:
	if bH&6291456 != 0 {
		goto aA
	}
	u = bH
aB:
	if u&256 != 0 {
		goto aC
	}
	eN = 16512
	if u&eN != eN {
		goto e
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if bM != jy {
		goto e
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if bM != jz {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(bM)
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = jA | 2048
e:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if bN == 3 {
		goto aD
	}
	if bN&4 != 0 {
		goto aE
	}
	eT = u & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eT
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jD & -8193
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if jE != 0 {
		aH = eT
		goto v
	}
	eU = u & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eU
	aH = eU
v:
	eV = 4352
	if bN&2|base.B2i32(aH&eV != eV) != 0 {
		goto w
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+592)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if base.I32_popcnt(eW) != 1 {
		G = aI
		H = aJ
		goto g
	}
	switch base.I32_ctz(eW) {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
		G = aI
		H = aJ
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(H)
	if aH&33554432 != 0 {
		goto w
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+590)) = uint16(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+586)) = uint16(G)
w:
	v = aH
l:
	if v&896 != 640 {
		goto x
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if jW == 16 {
		goto x
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bi = 255
	bj = 32895
	bk = 16
	jY = int32(uint32(jX*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jY)
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	j0 = int32(uint32(jZ*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(j0)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	j2 = int32(uint32(j1*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(j2)
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	j4 = int32(uint32(j3*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(j4)
x:
	if base.B2i32(v&67109888 == 0)|base.B2i32(v&384 != 128) != 0 {
		goto y
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if j5 != 16 {
		goto y
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bl = 257
	j7 = j6 * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(j7)
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	j9 = j8 * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(j9)
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	kb = ka * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(kb)
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	kd = kc * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(kd)
y:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(ke)
	oo = *(*int64)(unsafe.Add(a, uint32(l0)+460))
	*(*int64)(unsafe.Add(a, uint32(l0)+470)) = oo
	if v&8192 != 0 {
		goto d
	}
	if v&6291456 != 0 {
		goto aI
	}
	fd = v
aJ:
	if fd&128 == 0 {
		goto z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(ki-105001) < 4294957295 {
		goto d
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(kj-105001) < 4294957295 {
		goto d
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	if kk != 3 {
		goto z
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if uint32(kl-105001) < 4294957295 {
		goto d
	}
z:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if fe&8388608 != 0 {
		goto aK
	}
	aL = fe
aL:
	if aL&128 == 0 {
		Q = aL
		goto f
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if ko != 3 {
		Q = aL
		goto f
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if ff != 0 {
		goto aM
	}
	fr = aL
aN:
	cN = fr & -129
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = cN
	Q = cN
f:
	if Q&4104 != 8 {
		goto h
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if mS != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = Q & -4105
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hz-1)&255)) != 0 {
		goto A
	}
	hA = 8 - hz
	hB = i & 3
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hD = 0
	if 4 <= uint32(i) {
		goto aP
	}
	hI = hD
aQ:
	hJ = hB
	bx = hC + hI*3
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	m2 = int32(uint32(m1) >> (uint(hA&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(m2)
	hK = hJ - 1
	if hK != 0 {
		hJ = hK
		bx = bx + 3
		goto aR
	}
A:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hL-1)&255)) != 0 {
		goto B
	}
	hM = 8 - hL
	hN = i & 3
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hP = 0
	if 4 <= uint32(i) {
		goto aS
	}
	hU = hP
aT:
	hV = hN
	bz = hU*3 + hO + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	nc = int32(uint32(nb) >> (uint(hM&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(nc)
	hW = hV - 1
	if hW != 0 {
		hV = hW
		bz = bz + 3
		goto aU
	}
B:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hX-1)&255)) != 0 {
		goto h
	}
	hY = 8 - hX
	hZ = i & 3
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	h1 = 0
	if 4 <= uint32(i) {
		goto aV
	}
	h6 = h1
aW:
	h7 = hZ
	bB = h6*3 + h0 + 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	nm = int32(uint32(nl) >> (uint(hY&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(nm)
	h8 = h7 - 1
	if h8 != 0 {
		h7 = h8
		bB = bB + 3
		goto aX
	}
h:
	m.G0 = a5 + 16
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if nn != 0 {
		goto aY
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = nq
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ig
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ih = ig
	as = nr
aZ:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	if as&4 != 0 {
		goto a0
	}
	cR = ii
a1:
	at = cR & 255
	if as&4096 != 0 {
		goto a2
	}
	if as&512 == 0 {
		U = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = as & -4609
	U = at
m:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	io = bC & 32768
	if io == 0 {
		av = U
		goto n
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch nz {
	case 0:
		goto a3
	default:
		av = U
	case 2, 3:
		goto a4
	}
n:
	if bC&16384 == 0 {
		aw = av
		goto o
	}
	if io != 0 {
		goto C
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if int32(uint32(bC)>>12)&base.B2i32(nA != 0) != 0 {
		goto C
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if cS != 4 {
		goto a5
	}
C:
	if uint32(av) < 17 {
		goto a6
	}
	is = 64
a7:
	aw = is
o:
	if bC&1048576 != 0 {
		goto a8
	}
	ax = aw
a9:
	nD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+447)) = uint8(nD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+446)) = uint8(ax)
	cT = 7
	cU = 3
	ix = (ih + cT) & -8
	if uint32(cT) < uint32(ax) {
		goto ba
	}
	iy = int32(uint32(ix*ax) >> (uint(cU) % 32))
bb:
	a4 = int32(uint32(ax+cT)>>(uint(cU)%32)) + iy + 49
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if uint32(nE) < uint32(a4) {
		goto bc
	}
bd:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if iF != -1 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8393173)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dJ = 100000
	dK = dJ
	bG = dJ
	goto at
ak:
	dC = base.I32_trunc_sat_f64_s(cV)
	goto al
am:
	dD = dC
	goto an
D:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dM = F
	a6 = je | 8192
	goto av
bf:
	jd = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = l
	if base.B2i32(uint32(jd-105001) < 4294957295) == 0 {
		dL = F
		goto au
	}
	goto D
ao:
	dE = 0
	if base.B2i32(l == dE)|base.B2i32(F == dE) != 0 {
		goto bg
	}
	bF = 0
	cW = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(l), base.F64_convert_i32_s(F)), float64(100000)), float64(0.5)))
	if base.B2i32(base.F64_le(cW, float64(2.147483647e+09)) == bF)|base.B2i32(base.F64_ge(cW, float64(-2.147483648e+09)) == bF) != 0 {
		dG = bF
		goto bh
	}
	dF = base.I32_trunc_sat_f64_s(cW)
bi:
	*(*int32)(unsafe.Add(a, uint32(a5+12))) = dF
	dG = 1
bh:
	if dG != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = l
	goto D
bg:
	dF = 0
	goto bi
ap:
	dH = base.I32_trunc_sat_f64_s(cX)
	goto aq
ar:
	dI = dH
	goto as
aw:
	jg = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(jg)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a6 & -41943425
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jh & -8193
	goto ax
ay:
	dO = dN & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dO
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = ji & -8193
	bH = dO
	goto az
aA:
	jj = m.G0
	W = jj - 48
	m.G0 = W
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+733)))
	if jk != 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if base.B2i32(dP&65536 == 0)&base.B2i32(dP&8388672 != 64) != 0 {
		goto E
	}
	r = W + 12
	c = l0 + 492
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 110000 < uint32(X) {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(ay < 0)|base.B2i32(110000-X < ay) != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 110000 < uint32(a7) {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(az < 0)|base.B2i32(110000-a7 < az) != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 110000 < uint32(s) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(j < 0)|base.B2i32(110000-s < j) != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 110000 < uint32(aA) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(n < 5)|base.B2i32(110000-aA < n) != 0 {
		goto a
	}
	dQ = ay - j
	dR = a7 - s
	dS = base.B2i32(s == a7)
	if dS|base.B2i32(j == ay) == 0 {
		goto bj
	}
	Y = V
bk:
	dU = X - s
	dV = az - j
	dW = base.B2i32(s == X)
	if dW|base.B2i32(j == az) != 0 {
		Z = Y
		goto F
	}
	cZ = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dU), base.F64_convert_i32_s(dV)), float64(0.125)), float64(0.5)))
	dX = 0
	if base.B2i32(base.F64_le(cZ, float64(2.147483647e+09)) == dX)|base.B2i32(base.F64_ge(cZ, float64(-2.147483648e+09)) == dX) != 0 {
		goto a
	}
	aB = base.I32_trunc_sat_f64_s(cZ)
	if 0 < aB {
		goto bl
	}
	if 0 <= aB {
		Z = Y
		goto F
	}
	if aB+2147483647 < Y {
		goto a
	}
bm:
	Z = Y - aB
F:
	dY = n - j
	if dS|base.B2i32(j == n) == 0 {
		goto bn
	}
	aa = V
bo:
	d0 = aA - s
	if base.B2i32(j == az)|base.B2i32(s == aA) != 0 {
		a8 = aa
		goto G
	}
	c1 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dV), base.F64_convert_i32_s(d0)), float64(0.125)), float64(0.5)))
	d1 = 0
	if base.B2i32(base.F64_le(c1, float64(2.147483647e+09)) == d1)|base.B2i32(base.F64_ge(c1, float64(-2.147483648e+09)) == d1) != 0 {
		goto a
	}
	aC = base.I32_trunc_sat_f64_s(c1)
	if 0 < aC {
		goto bp
	}
	if 0 <= aC {
		a8 = aa
		goto G
	}
	if aC+2147483647 < aa {
		goto H
	}
bq:
	a8 = aa - aC
G:
	if a8 == 0 {
		goto a
	}
	d2 = a8
	d3 = 1
br:
	if Z != 0 {
		goto bs
	}
	bI = 0
bt:
	if d3&base.B2i32(n < bI) == 0 {
		goto a
	}
	d5 = 0
	if base.B2i32(j == ay)|base.B2i32(s == aA) == d5 {
		goto bu
	}
	ab = d5
bv:
	if dW|base.B2i32(j == n) != 0 {
		a9 = ab
		goto I
	}
	c4 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dU), base.F64_convert_i32_s(dY)), float64(0.125)), float64(0.5)))
	d7 = 0
	if base.B2i32(base.F64_le(c4, float64(2.147483647e+09)) == d7)|base.B2i32(base.F64_ge(c4, float64(-2.147483648e+09)) == d7) != 0 {
		goto a
	}
	aD = base.I32_trunc_sat_f64_s(c4)
	if 0 < aD {
		goto bw
	}
	if 0 <= aD {
		a9 = ab
		goto I
	}
	if aD+2147483647 < ab {
		goto J
	}
bx:
	a9 = ab - aD
I:
	if a9 != 0 {
		d8 = a9
		d9 = 1
		goto K
	}
a:
	eH = 1
by:
	if eH != 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ba < 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(W)+28))
	bd = bb + (bc + ba)
	if bd <= 0 {
		goto c
	}
	if ba != 0 {
		goto bz
	}
	o = 0
bA:
	if base.B2i32(bc < 0)|base.B2i32(32768 < uint32(o)) != 0 {
		goto c
	}
	if bc != 0 {
		goto bB
	}
	p = 0
bC:
	if base.B2i32(bb < 0)|base.B2i32(32768 < uint32(p)) != 0 {
		goto c
	}
	if bb == 0 {
		goto bD
	}
	dk = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bb), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eK = 0
	if base.B2i32(base.F64_le(dk, float64(2.147483647e+09)) == eK)|base.B2i32(base.F64_ge(dk, float64(-2.147483648e+09)) == eK) != 0 {
		goto c
	}
	eL = base.I32_trunc_sat_f64_s(dk)
	if 32768 < uint32(eL) {
		goto c
	}
	A = eL
bE:
	bL = p + o + A
	if 32769 < uint32(bL) {
		goto c
	}
	if bL == 32769 {
		goto bF
	}
	if 32767 < uint32(bL) {
		aF = p
		bf = A
		aG = o
		goto p
	}
	be = 1
bG:
	if base.B2i32(uint32(p) < uint32(A))|base.B2i32(uint32(p) < uint32(o)) == 0 {
		goto bH
	}
	if base.B2i32(uint32(o) < uint32(A))|base.B2i32(uint32(o) < uint32(p)) == 0 {
		goto bI
	}
	aF = p
	bf = A + be
	aG = o
p:
	if aF+aG+bf != 32768 {
		goto bJ
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(aG)
	eM = aF
bK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+736)) = uint16(eM)
c:
	m.G0 = W + 48
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	u = jv
	goto aB
bJ:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8433111)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jt = 6968
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(jt)
	eM = 23434
	goto bK
bj:
	cY = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dR), base.F64_convert_i32_s(dQ)), float64(0.125)), float64(0.5)))
	dT = 0
	if base.B2i32(base.F64_le(cY, float64(2.147483647e+09)) == dT)|base.B2i32(base.F64_ge(cY, float64(-2.147483648e+09)) == dT) != 0 {
		goto a
	}
	Y = base.I32_trunc_sat_f64_s(cY)
	goto bk
bl:
	if Y < aB-2147483647 {
		goto a
	}
	goto bm
bn:
	c0 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dR), base.F64_convert_i32_s(dY)), float64(0.125)), float64(0.5)))
	dZ = 0
	if base.B2i32(base.F64_le(c0, float64(2.147483647e+09)) == dZ)|base.B2i32(base.F64_ge(c0, float64(-2.147483648e+09)) == dZ) != 0 {
		goto a
	}
	aa = base.I32_trunc_sat_f64_s(c0)
	goto bo
H:
	d2 = 50000
	d3 = 0
	goto br
bp:
	if aC-2147483647 <= aa {
		goto bq
	}
	goto H
bs:
	c2 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(n), base.F64_convert_i32_s(Z)), base.F64_convert_i32_s(d2)), float64(0.5)))
	d4 = 0
	if base.B2i32(base.F64_le(c2, float64(2.147483647e+09)) == d4)|base.B2i32(base.F64_ge(c2, float64(-2.147483648e+09)) == d4) != 0 {
		goto a
	}
	bI = base.I32_trunc_sat_f64_s(c2)
	goto bt
bu:
	c3 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dQ), base.F64_convert_i32_s(d0)), float64(0.125)), float64(0.5)))
	d6 = 0
	if base.B2i32(base.F64_le(c3, float64(2.147483647e+09)) == d6)|base.B2i32(base.F64_ge(c3, float64(-2.147483648e+09)) == d6) != 0 {
		goto a
	}
	ab = base.I32_trunc_sat_f64_s(c3)
	goto bv
K:
	if Z != 0 {
		goto bL
	}
	bJ = 0
bM:
	if d9&base.B2i32(n < bJ) == 0 {
		goto a
	}
	eb = 0
	c6 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_u(n)), float64(0.5)))
	if base.F64_ge(c6, float64(-2.147483648e+09)) != 0 {
		goto bN
	}
	ec = eb
bO:
	if base.F64_le(c6, float64(2.147483647e+09)) != 0 {
		goto bP
	}
	z = 0
bQ:
	bD = base.F64_convert_i32_u(bI)
	c7 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bD), float64(0.5)))
	if base.F64_ge(c7, float64(-2.147483648e+09)) != 0 {
		goto bR
	}
	ed = 0
bS:
	if base.F64_le(c7, float64(2.147483647e+09)) != 0 {
		goto bT
	}
	t = 0
bU:
	if 0 < t {
		goto bV
	}
	if 0 <= t {
		ac = z
		bK = eb
		goto L
	}
	jm = base.B2i32(t+2147483647 < z)
	if t+2147483647 < z {
		goto bW
	}
	ef = z - t
bX:
	ac = ef
	bK = jm
L:
	bE = base.F64_convert_i32_u(bJ)
	c8 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bE), float64(0.5)))
	if base.F64_ge(c8, float64(-2.147483648e+09)) != 0 {
		goto bY
	}
	eg = 0
bZ:
	if base.F64_le(c8, float64(2.147483647e+09)) != 0 {
		goto b0
	}
	ad = 0
b1:
	if 0 < ad {
		goto b2
	}
	if 0 <= ad {
		aE = ac
		goto M
	}
	if ac <= ad+2147483647 {
		goto N
	}
	goto a
J:
	d8 = 50000
	d9 = 0
	goto K
bw:
	if aD-2147483647 <= ab {
		goto bx
	}
	goto J
bL:
	c5 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(n), base.F64_convert_i32_s(Z)), base.F64_convert_i32_s(d8)), float64(0.5)))
	ea = 0
	if base.B2i32(base.F64_le(c5, float64(2.147483647e+09)) == ea)|base.B2i32(base.F64_ge(c5, float64(-2.147483648e+09)) == ea) != 0 {
		goto a
	}
	bJ = base.I32_trunc_sat_f64_s(c5)
	goto bM
bN:
	ec = base.I32_trunc_sat_f64_s(c6)
	goto bO
bP:
	z = ec
	goto bQ
bR:
	ed = base.I32_trunc_sat_f64_s(c7)
	goto bS
bT:
	t = ed
	goto bU
bV:
	jl = base.B2i32(z < t-2147483647)
	if z < t-2147483647 {
		goto b3
	}
	ee = z - t
b4:
	ac = ee
	bK = jl
	goto L
b3:
	ee = 50000
	goto b4
bW:
	ef = 50000
	goto bX
M:
	if bK|base.B2i32(aE <= 0) != 0 {
		goto a
	}
	if X != 0 {
		goto b5
	}
	ei = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ej != 0 {
		goto b7
	}
	el = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = el
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	em = jn + jo
	if em != 100000 {
		goto b9
	}
	eo = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ep != 0 {
		goto cb
	}
	er = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if es != 0 {
		goto cd
	}
	eu = 0
ce:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eu
	jp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ev = jp + jq
	if ev != 100000 {
		goto cf
	}
	ex = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ey != 0 {
		goto ch
	}
	eA = 0
ci:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eB != 0 {
		goto cj
	}
	eD = 0
ck:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = eD
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	js = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eE = jr + js
	if eE != 100000 {
		goto cl
	}
	eG = 0
cm:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = eG
	eH = 0
	goto by
N:
	aE = ac - ad
	goto M
bY:
	eg = base.I32_trunc_sat_f64_s(c8)
	goto bZ
b0:
	ad = eg
	goto b1
b2:
	if ac < ad-2147483647 {
		goto a
	}
	goto N
b5:
	c9 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(X), float64(100000)), bD), float64(0.5)))
	eh = 0
	if base.B2i32(base.F64_le(c9, float64(2.147483647e+09)) == eh)|base.B2i32(base.F64_ge(c9, float64(-2.147483648e+09)) == eh) != 0 {
		goto a
	}
	ei = base.I32_trunc_sat_f64_s(c9)
	goto b6
b7:
	da = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(ej), float64(100000)), bD), float64(0.5)))
	ek = 0
	if base.B2i32(base.F64_le(da, float64(2.147483647e+09)) == ek)|base.B2i32(base.F64_ge(da, float64(-2.147483648e+09)) == ek) != 0 {
		goto a
	}
	el = base.I32_trunc_sat_f64_s(da)
	goto b8
b9:
	db = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-em), float64(100000)), bD), float64(0.5)))
	en = 0
	if base.B2i32(base.F64_le(db, float64(2.147483647e+09)) == en)|base.B2i32(base.F64_ge(db, float64(-2.147483648e+09)) == en) != 0 {
		goto a
	}
	eo = base.I32_trunc_sat_f64_s(db)
	goto ca
cb:
	dc = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(ep), float64(100000)), bE), float64(0.5)))
	eq = 0
	if base.B2i32(base.F64_le(dc, float64(2.147483647e+09)) == eq)|base.B2i32(base.F64_ge(dc, float64(-2.147483648e+09)) == eq) != 0 {
		goto a
	}
	er = base.I32_trunc_sat_f64_s(dc)
	goto cc
cd:
	dd = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(es), float64(100000)), bE), float64(0.5)))
	et = 0
	if base.B2i32(base.F64_le(dd, float64(2.147483647e+09)) == et)|base.B2i32(base.F64_ge(dd, float64(-2.147483648e+09)) == et) != 0 {
		goto a
	}
	eu = base.I32_trunc_sat_f64_s(dd)
	goto ce
cf:
	de = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-ev), float64(100000)), bE), float64(0.5)))
	ew = 0
	if base.B2i32(base.F64_le(de, float64(2.147483647e+09)) == ew)|base.B2i32(base.F64_ge(de, float64(-2.147483648e+09)) == ew) != 0 {
		goto a
	}
	ex = base.I32_trunc_sat_f64_s(de)
	goto cg
ch:
	df = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(ey)), float64(100000)), float64(0.5)))
	ez = 0
	if base.B2i32(base.F64_le(df, float64(2.147483647e+09)) == ez)|base.B2i32(base.F64_ge(df, float64(-2.147483648e+09)) == ez) != 0 {
		goto a
	}
	eA = base.I32_trunc_sat_f64_s(df)
	goto ci
cj:
	dg = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(eB)), float64(100000)), float64(0.5)))
	eC = 0
	if base.B2i32(base.F64_le(dg, float64(2.147483647e+09)) == eC)|base.B2i32(base.F64_ge(dg, float64(-2.147483648e+09)) == eC) != 0 {
		goto a
	}
	eD = base.I32_trunc_sat_f64_s(dg)
	goto ck
cl:
	dh = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(100000-eE)), float64(100000)), float64(0.5)))
	eF = 0
	if base.B2i32(base.F64_le(dh, float64(2.147483647e+09)) == eF)|base.B2i32(base.F64_ge(dh, float64(-2.147483648e+09)) == eF) != 0 {
		goto a
	}
	eG = base.I32_trunc_sat_f64_s(dh)
	goto cm
bz:
	di = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(ba), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eI = 0
	if base.B2i32(base.F64_le(di, float64(2.147483647e+09)) == eI)|base.B2i32(base.F64_ge(di, float64(-2.147483648e+09)) == eI) != 0 {
		goto c
	}
	o = base.I32_trunc_sat_f64_s(di)
	goto bA
bB:
	dj = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bc), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eJ = 0
	if base.B2i32(base.F64_le(dj, float64(2.147483647e+09)) == eJ)|base.B2i32(base.F64_ge(dj, float64(-2.147483648e+09)) == eJ) != 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_s(dj)
	goto bC
bD:
	A = 0
	goto bE
bF:
	be = -1
	goto bG
bH:
	aF = p + be
	bf = A
	aG = o
	goto p
bI:
	aF = p
	bf = A
	aG = o + be
	goto p
b:
	m.StepsLeft = b
	return
aC:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if jw&2 != 0 {
		goto e
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = jx | 2048
	goto e
q:
	e2 = 4352
	if af&e2 != e2 {
		v = af
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	bR = jG + jH*3
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jI)
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(jJ)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(jK)
	if base.B2i32(ae == 0)|base.B2i32(af&34078720 != 524288) != 0 {
		v = af
		goto l
	}
	e3 = ae & 3
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	e5 = 0
	if 4 <= uint32(ae) {
		goto cn
	}
	e9 = e5
co:
	fa = e3
	bh = e9 + e4
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	jU = jT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(jU)
	fb = 1
	fc = fa - fb
	if fc != 0 {
		fa = fc
		bh = bh + fb
		goto cp
	}
cq:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	v = jV
	goto l
O:
	e1 = e0 & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = e1
	af = e1
	goto q
cr:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jF & -8193
	e0 = u
	goto O
aD:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if ae == 0 {
		goto cr
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	eO = ae
	bO = jB
	eP = V
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if eQ != 255 {
		goto ct
	}
	bP = eP
cu:
	eR = 1
	eS = eO - eR
	if eS != 0 {
		eO = eS
		bO = bO + eR
		eP = bP
		goto cs
	}
	bQ = u & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bQ
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jC & -8193
	if bP != 0 {
		af = bQ
		goto q
	}
	e0 = bQ
	goto O
ct:
	if eQ != 0 {
		af = u
		goto q
	}
	bP = 1
	goto cu
aE:
	aH = u
	goto v
aH:
	eZ = 17
	G = aI * eZ
	H = aJ * eZ
	goto g
aG:
	eY = 85
	G = aI * eY
	H = aJ * eY
	goto g
aF:
	eX = 255
	G = aI * eX
	H = aJ * eX
	goto g
cn:
	bS = e5
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = bS + e4
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bg = -1
	jM = jL ^ bg
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(jM)
	e6 = aK + 1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	jO = jN ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(jO)
	e7 = aK + 2
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	jQ = jP ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(jQ)
	e8 = aK + 3
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	jS = jR ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(jS)
	bT = bS + 4
	if ae&65532 != bT {
		bS = bT
		goto cv
	}
	if e3 == 0 {
		goto cq
	}
	e9 = bT
	goto co
d:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if kz == 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8419806)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7904(m, l0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto b
	}
cy:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	iI = base.F64_convert_i32_s(bZ)
	dl = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), iI), float64(0.5)))
	if base.F64_ge(dl, float64(-2.147483648e+09)) != 0 {
		goto cz
	}
	fs = 0
cA:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ft <= 0 {
		goto cB
	}
	iJ = base.F64_convert_i32_u(ft)
	dm = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), iJ), float64(0.5)))
	if base.F64_ge(dm, float64(-2.147483648e+09)) != 0 {
		goto cC
	}
	fu = 0
cD:
	if base.F64_le(dm, float64(2.147483647e+09)) != 0 {
		goto cE
	}
	b0 = 0
cF:
	if bZ == 0 {
		goto P
	}
	dn = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), iJ), iI), float64(0.5)))
	fv = 0
	if base.B2i32(base.F64_le(dn, float64(2.147483647e+09)) == fv)|base.B2i32(base.F64_ge(dn, float64(-2.147483648e+09)) == fv) != 0 {
		goto P
	}
	aM = b0
	ah = base.I32_trunc_sat_f64_s(dn)
Q:
	if base.F64_le(dl, float64(2.147483647e+09)) != 0 {
		goto cG
	}
	bn = 0
cH:
	if uint32(ky) <= 8 {
		goto cI
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if kZ&2 != 0 {
		goto cJ
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+571)))
	b5 = k0
cK:
	if uint32((b5-1)&255) < 15 {
		goto cL
	}
	b6 = 0
cM:
	f1 = b6 & 255
	if uint32(f1) <= 5 {
		goto cN
	}
	f2 = f1
cO:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f3 = k1 & 67109888
	if f3 != 0 {
		goto cP
	}
	f4 = b6
cQ:
	f5 = f4 & 255
	if 8 <= uint32(f5) {
		goto cR
	}
	E = f5
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = E
	if f3 != 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn7905(m, l0, l0+548, E, ah)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto b
	}
r:
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if lh&6291584 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7905(m, l0, l0+564, E, bn)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7905(m, l0, l0+560, E, aM)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto b
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if an&128 != 0 {
		goto cU
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if an&6291456 != 0 {
		goto cV
	}
	hp = 0
cW:
	if base.B2i32(mz != 3)|hp != 0 {
		Q = an
		goto f
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if a3 == 0 {
		goto R
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if a3 != 1 {
		goto cX
	}
	hy = V
cY:
	ar = hq + hy*3
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(y+mM))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(mN)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(y+mO))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(mP)
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(y+mQ))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(mR)
R:
	cN = an & -8321
	goto aO
aI:
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(kf-105001) < 4294957295 {
		goto d
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(kg-105001) < 4294957295 {
		goto d
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fd = kh
	goto aJ
aK:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(km-105001) < 4294957295 {
		goto d
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aL = kn
	goto aL
aM:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bU = 0
	w = kp
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	bV = kq + bU
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if bm == 255 {
		goto S
	}
	if bm == 0 {
		goto c0
	}
	bW = 255
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bX = 128
	fj = fi*(bm^bW) + kr*bm + bX
	bY = 65280
	ag = 8
	ks = int32(uint32(int32(uint32(fj&bY)>>(uint(ag)%32))+fj) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ks)
	fk = w + 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	fm = fh*(fl^bW) + fl*kt + bX
	ku = int32(uint32(int32(uint32(fm&bY)>>(uint(ag)%32))+fm) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(ku)
	fn = w + 2
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	fp = fg*(fo^bW) + fo*kv + bX
	kw = int32(uint32(int32(uint32(fp&bY)>>(uint(ag)%32))+fp) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(kw)
S:
	fq = bU + 1
	if ff != fq {
		bU = fq
		w = w + 3
		goto cZ
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fr = kx
	goto aN
c0:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(w+2))) = uint8(fg)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(fh)
	goto S
cw:
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if kA == 0 {
		goto cy
	}
	goto cx
cz:
	fs = base.I32_trunc_sat_f64_s(dl)
	goto cA
cB:
	aM = bZ
	ah = 100000
	goto Q
cC:
	fu = base.I32_trunc_sat_f64_s(dm)
	goto cD
cE:
	b0 = fu
	goto cF
P:
	aM = b0
	ah = 0
	goto Q
cG:
	bn = fs
	goto cH
cI:
	m.StepsLeft = b - 1
	b1 = Fn7781(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = b1
	if uint32(ah-95000) <= 10000 {
		goto c1
	}
	aN = 0
	do = float64(0)
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aN-1) <= 253 {
		goto c3
	}
	fD = aN
c4:
	*(*uint8)(unsafe.Add(a, uint32(aN+b1))) = uint8(fD)
	fE = aN + 1
	if fE != 256 {
		aN = fE
		do = base.F64_add(do, float64(1))
		goto c2
	}
c5:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if kK&6291584 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	b2 = Fn7781(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = b2
	if uint32(bn-95000) <= 10000 {
		goto c6
	}
	aO = 0
	dp = float64(0)
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aO-1) <= 253 {
		goto c8
	}
	fM = aO
c9:
	*(*uint8)(unsafe.Add(a, uint32(aO+b2))) = uint8(fM)
	fN = aO + 1
	if fN != 256 {
		aO = fN
		dp = base.F64_add(dp, float64(1))
		goto c7
	}
da:
	m.StepsLeft = b - 1
	b3 = Fn7781(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = b3
	if uint32(aM-95000) <= 10000 {
		goto db
	}
	aP = 0
	dq = float64(0)
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aP-1) <= 253 {
		goto dd
	}
	fV = aP
de:
	*(*uint8)(unsafe.Add(a, uint32(aP+b3))) = uint8(fV)
	fW = aP + 1
	if fW != 256 {
		aP = fW
		dq = base.F64_add(dq, float64(1))
		goto dc
	}
	goto i
c1:
	ai = 7
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = ai + b1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ai)
	fw = 1
	fx = 7
	I = ai - fx
	fy = 6
	kE = I + fy
	*(*uint8)(unsafe.Add(a, uint32(B-fw))) = uint8(kE)
	fz = 2
	fA = 5
	kF = I + fA
	*(*uint8)(unsafe.Add(a, uint32(B-fz))) = uint8(kF)
	fB = 3
	fC = 4
	kG = I + fC
	*(*uint8)(unsafe.Add(a, uint32(B-fB))) = uint8(kG)
	kH = I + fB
	*(*uint8)(unsafe.Add(a, uint32(B-fC))) = uint8(kH)
	kI = I + fz
	*(*uint8)(unsafe.Add(a, uint32(B-fA))) = uint8(kI)
	kJ = I + fw
	*(*uint8)(unsafe.Add(a, uint32(B-fy))) = uint8(kJ)
	*(*uint8)(unsafe.Add(a, uint32(B-fx))) = uint8(I)
	if ai != 255 {
		ai = ai + 8
		goto df
	}
	goto c5
c3:
	iK = float64(255)
	m.StepsLeft = b - 1
	nY = Fn10526(m, base.F64_div(do, iK), base.F64_mul(base.F64_convert_i32_s(ah), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nY, iK), float64(0.5))))
	goto c4
c6:
	aj = 7
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aj + b2
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aj)
	fF = 1
	fG = 7
	J = aj - fG
	fH = 6
	kM = J + fH
	*(*uint8)(unsafe.Add(a, uint32(C-fF))) = uint8(kM)
	fI = 2
	fJ = 5
	kN = J + fJ
	*(*uint8)(unsafe.Add(a, uint32(C-fI))) = uint8(kN)
	fK = 3
	fL = 4
	kO = J + fL
	*(*uint8)(unsafe.Add(a, uint32(C-fK))) = uint8(kO)
	kP = J + fK
	*(*uint8)(unsafe.Add(a, uint32(C-fL))) = uint8(kP)
	kQ = J + fI
	*(*uint8)(unsafe.Add(a, uint32(C-fJ))) = uint8(kQ)
	kR = J + fF
	*(*uint8)(unsafe.Add(a, uint32(C-fH))) = uint8(kR)
	*(*uint8)(unsafe.Add(a, uint32(C-fG))) = uint8(J)
	if aj != 255 {
		aj = aj + 8
		goto dg
	}
	goto da
c8:
	iL = float64(255)
	m.StepsLeft = b - 1
	nZ = Fn10526(m, base.F64_div(dp, iL), base.F64_mul(base.F64_convert_i32_s(bn), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fM = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nZ, iL), float64(0.5))))
	goto c9
db:
	ak = 7
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = ak + b3
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ak)
	fO = 1
	fP = 7
	K = ak - fP
	fQ = 6
	kT = K + fQ
	*(*uint8)(unsafe.Add(a, uint32(D-fO))) = uint8(kT)
	fR = 2
	fS = 5
	kU = K + fS
	*(*uint8)(unsafe.Add(a, uint32(D-fR))) = uint8(kU)
	fT = 3
	fU = 4
	kV = K + fU
	*(*uint8)(unsafe.Add(a, uint32(D-fT))) = uint8(kV)
	kW = K + fT
	*(*uint8)(unsafe.Add(a, uint32(D-fU))) = uint8(kW)
	kX = K + fR
	*(*uint8)(unsafe.Add(a, uint32(D-fS))) = uint8(kX)
	kY = K + fO
	*(*uint8)(unsafe.Add(a, uint32(D-fQ))) = uint8(kY)
	*(*uint8)(unsafe.Add(a, uint32(D-fP))) = uint8(K)
	if base.B2i32(ak == 255) == 0 {
		ak = ak + 8
		goto dh
	}
	goto i
dd:
	iM = float64(255)
	m.StepsLeft = b - 1
	n0 = Fn10526(m, base.F64_div(dq, iM), base.F64_mul(base.F64_convert_i32_s(aM), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fV = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n0, iM), float64(0.5))))
	goto de
cJ:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if uint32(fZ) < uint32(fY) {
		goto di
	}
	b4 = fZ
dj:
	if uint32(b4) < uint32(fX) {
		goto dk
	}
	f0 = b4
dl:
	b5 = f0
	goto cK
di:
	b4 = fY
	goto dj
dk:
	f0 = fX
	goto dl
cL:
	b6 = 16 - b5
	goto cM
cN:
	f2 = 5
	goto cO
cP:
	f4 = f2
	goto cQ
cR:
	E = 8
	goto cS
cT:
	e = 8 - E
	m.StepsLeft = b - 1
	g = Fn7780(m, l0, int32(4)<<(uint(e)%32))
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = g
	b7 = g
	b8 = 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k3 = Fn7781(m, l0, 512)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = k3
	if int32(uint32(b8)>>(uint(e)%32)) == 0 {
		b7 = b7 + 4
		b8 = b8 + 1
		goto dm
	}
	dr = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(ah)), float64(0.5)))
	if base.F64_ge(dr, float64(-2.147483648e+09)) != 0 {
		goto dn
	}
	iN = float64(0)
do:
	if base.F64_le(dr, float64(2.147483647e+09)) != 0 {
		goto dp
	}
	iO = float64(0)
dq:
	q = int32(base.Ui32(int32(255)) >> (uint(E) % 32))
	al = 0
	b9 = V
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = b9 * 257
	ca = 65535
	iP = float64(65535)
	m.StepsLeft = b - 1
	n1 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(am&ca+128), iP), iO)
	a = m.M
	b = m.StepsLeft
	f6 = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n1, iP), float64(0.5)))) & ca
	bo = base.I32_div_u_s(f6<<(uint(16-E)%32)-f6+32768, ca)
	if uint32(al) <= uint32(bo) {
		goto ds
	}
	N = al
dt:
	gf = b9 + 1
	if gf != 255 {
		al = N
		b9 = gf
		goto dr
	}
	cd = int32(256) << (uint(e) % 32)
	if uint32(cd) <= uint32(N) {
		goto r
	}
	gg = (0 - N) & 3
	if gg != 0 {
		goto du
	}
	gk = N
dv:
	if 4294967292 < uint32(N-cd) {
		goto r
	}
	O = gk
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 2
	lc = *(*int32)(unsafe.Add(a, uint32(g+O&q<<(uint(aS)%32))))
	aT = 1
	br = 65535
	*(*uint16)(unsafe.Add(a, uint32(lc+int32(uint32(O)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gl = O + aT
	ld = *(*int32)(unsafe.Add(a, uint32(g+gl&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(ld+int32(uint32(gl)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gm = O + aS
	le = *(*int32)(unsafe.Add(a, uint32(g+gm&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(le+int32(uint32(gm)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gn = O + 3
	lf = *(*int32)(unsafe.Add(a, uint32(g+gn&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(lf+int32(uint32(gn)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gp = O + 4
	if gp != cd {
		O = gp
		goto dw
	}
	goto r
dn:
	iN = base.F64_mul(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dr)), float64(1e-05))
	goto do
dp:
	iO = iN
	goto dq
ds:
	f7 = bo - al
	f8 = (f7 + 1) & 3
	if f8 != 0 {
		goto dx
	}
	gc = al
dy:
	if 3 <= uint32(f7) {
		goto dz
	}
dA:
	N = bo + 1
	goto dt
dx:
	bp = al
	f9 = f8
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(g+bp&q<<2)))
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(k5+int32(uint32(bp)>>(uint(e)%32))<<(uint(cb)%32)))) = uint16(am)
	ga = bp + cb
	gb = f9 - cb
	if gb != 0 {
		bp = ga
		f9 = gb
		goto dB
	}
	gc = ga
	goto dy
dz:
	L = gc
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 2
	k6 = *(*int32)(unsafe.Add(a, uint32(g+L&q<<(uint(aQ)%32))))
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(k6+int32(uint32(L)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	gd = L + aR
	k7 = *(*int32)(unsafe.Add(a, uint32(g+gd&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k7+int32(uint32(gd)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	ge = L + aQ
	k8 = *(*int32)(unsafe.Add(a, uint32(g+ge&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k8+int32(uint32(ge)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	cc = L + 3
	k9 = *(*int32)(unsafe.Add(a, uint32(g+cc&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k9+int32(uint32(cc)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	if cc != bo {
		L = L + 4
		goto dC
	}
	goto dA
du:
	bq = N
	gh = gg
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = *(*int32)(unsafe.Add(a, uint32(g+bq&q<<2)))
	ce = 1
	lb = 65535
	*(*uint16)(unsafe.Add(a, uint32(la+int32(uint32(bq)>>(uint(e)%32))<<(uint(ce)%32)))) = uint16(lb)
	gi = bq + ce
	gj = gh - ce
	if gj != 0 {
		bq = gi
		gh = gj
		goto dD
	}
	gk = gi
	goto dv
cU:
	if an&6291456 != 0 {
		goto dE
	}
dF:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if ll == 3 {
		goto dG
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch l7 - 1 {
	case 0:
		goto dH
	case 1:
		goto dI
	case 2:
		goto dJ
	default:
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8548455)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8398147)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto b
	}
	goto dF
dG:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	cf = 100000
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch ln - 1 {
	case 0:
		goto dK
	case 1:
		goto dL
	case 2:
		goto dM
	default:
		ao = cf
		ap = cf
	}
T:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ap-105001) < 4294957295 {
		goto dN
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	ck = lw
	cl = bs
	cm = lx
dO:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ao-105001) < 4294957295 {
		goto dP
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	cp = ly
	cq = bt
	cr = ck
	cs = lz
	ct = cl
	cu = cm
U:
	if gq != 0 {
		goto dQ
	}
dR:
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	gU = l5 & -8321
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = gU
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l6 & -8193
	Q = gU
	goto f
dM:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	ds = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(lv)), float64(0.5)))
	if base.F64_ge(ds, float64(-2.147483648e+09)) != 0 {
		goto dS
	}
	gu = 0
dT:
	if base.F64_le(ds, float64(2.147483647e+09)) != 0 {
		goto dU
	}
	gv = 0
dV:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	gy = 0
	if base.B2i32(gw == gy)|base.B2i32(gx == gy) != 0 {
		goto V
	}
	dt = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gw)), base.F64_convert_i32_s(gx)), float64(0.5)))
	gz = 0
	if base.B2i32(base.F64_le(dt, float64(2.147483647e+09)) == gz)|base.B2i32(base.F64_ge(dt, float64(-2.147483648e+09)) == gz) != 0 {
		goto V
	}
	gA = base.I32_trunc_sat_f64_s(dt)
dW:
	ao = gv
	ap = gA
	goto T
dK:
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	ao = lu
	ap = cf
	goto T
dL:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gr))))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gs))))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gt))))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(gr+ch))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ch+gs))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ch+gt))))
	cp = lo
	cq = lq
	cr = ls
	cs = lp
	ct = lt
	cu = lr
	goto U
dS:
	gu = base.I32_trunc_sat_f64_s(ds)
	goto dT
dU:
	gv = gu
	goto dV
V:
	gA = 0
	goto dW
dN:
	if uint32(bs-1) <= 253 {
		goto dX
	}
	gB = bs
dY:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(ci-1) <= 253 {
		goto dZ
	}
	gC = ci
d0:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(cj-1) <= 253 {
		goto d1
	}
	gD = cj
d2:
	ck = gC & 255
	cl = gB & 255
	cm = gD & 255
	goto dO
dX:
	iQ = float64(255)
	m.StepsLeft = b - 1
	n2 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(bs), iQ), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gB = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n2, iQ), float64(0.5))))
	goto dY
dZ:
	iR = float64(255)
	m.StepsLeft = b - 1
	n3 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(ci), iR), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gC = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n3, iR), float64(0.5))))
	goto d0
d1:
	iS = float64(255)
	m.StepsLeft = b - 1
	n4 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(cj), iS), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n4, iS), float64(0.5))))
	goto d2
dP:
	if uint32(bt-1) <= 253 {
		goto d3
	}
	gE = bt
d4:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(cn-1) <= 253 {
		goto d5
	}
	gF = cn
d6:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(co-1) <= 253 {
		goto d7
	}
	gG = co
d8:
	cp = gG & 255
	cq = gE & 255
	cr = ck
	cs = gF & 255
	ct = cl
	cu = cm
	goto U
d3:
	iT = float64(255)
	m.StepsLeft = b - 1
	n5 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(bt), iT), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n5, iT), float64(0.5))))
	goto d4
d5:
	iU = float64(255)
	m.StepsLeft = b - 1
	n6 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(cn), iU), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n6, iU), float64(0.5))))
	goto d6
d7:
	iV = float64(255)
	m.StepsLeft = b - 1
	n7 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(co), iV), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n7, iV), float64(0.5))))
	goto d8
dQ:
	cv = 255
	bu = 0
	d = lm
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if uint32(lA) <= uint32(bu) {
		goto W
	}
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	aU = lB + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if bv == 255 {
		goto W
	}
	if bv == 0 {
		goto ea
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lC))))
	gH = lD * bv
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+221)))
	if lE&32 != 0 {
		goto eb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	x = 255
	cB = 128
	gK = (bv^x)*(cq&cv) + gH + cB
	aq = 8
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gK)>>(uint(aq)%32))&x+gK)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lR)
	gL = d + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lS))))
	gN = (gM^x)*(cs&cv) + gM*lT + cB
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gN)>>(uint(aq)%32))&x+gN)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(gL))) = uint8(lU)
	gO = d + 2
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lV))))
	gQ = (gP^x)*(cp&cv) + gP*lW + cB
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gQ)>>(uint(aq)%32))&x+gQ)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(gO))) = uint8(lX)
s:
	gT = bu + 1
	if gq != gT {
		bu = gT
		d = d + 3
		goto d9
	}
	goto dR
W:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cC+lY))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lZ)
	gR = d + 1
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+l1))))
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(l2)
	gS = d + 2
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+l3))))
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(l4)
	goto s
ea:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(cr)
	goto s
eb:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	cx = 128
	cy = 65535
	cz = 255
	lF = base.I32_div_u_s((gH+cx)&cy, cz)
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lF))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lG)
	gI = d + 1
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lI))))
	lK = base.I32_div_u_s((lH*lJ+cx)&cy, cz)
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lK))))
	*(*uint8)(unsafe.Add(a, uint32(gI))) = uint8(lL)
	gJ = d + 2
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lN))))
	lP = base.I32_div_u_s((lM*lO+cx)&cy, cz)
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lP))))
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(lQ)
	goto s
t:
	mc = base.B2i32(uint32(f-105001) < 4294957295)
	md = base.B2i32(uint32(h-105001) < 4294957295)
	if uint32(f-105001) < 4294957295 {
		goto ec
	}
ed:
	if uint32(h-105001) < 4294957295 {
		goto ee
	}
ef:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if k != mi {
		goto X
	}
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if k != mj {
		goto X
	}
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	if k == mk {
		goto eg
	}
X:
	if uint32(f-105001) < 4294957295 {
		goto eh
	}
ei:
	if md == 0 {
		goto Y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	hj = a0 - 1
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mr == 8 {
		goto ej
	}
	if 65533 < uint32(hj) {
		cI = a0
		goto Z
	}
	i7 = float64(65535)
	m.StepsLeft = b - 1
	oj = Fn10526(m, base.F64_div(base.F64_convert_i32_u(a0), i7), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cI = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oj, i7), float64(0.5))))
Z:
	ms = cI & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(ms)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	hl = a1 - 1
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mt == 8 {
		goto ek
	}
	if 65533 < uint32(hl) {
		cJ = a1
		goto aa
	}
	i9 = float64(65535)
	m.StepsLeft = b - 1
	ol = Fn10526(m, base.F64_div(base.F64_convert_i32_u(a1), i9), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cJ = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ol, i9), float64(0.5))))
aa:
	mu = cJ & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(mu)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	hn = a2 - 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mv == 8 {
		goto el
	}
	if 65533 < uint32(hn) {
		cK = a2
		goto ab
	}
	jb = float64(65535)
	m.StepsLeft = b - 1
	on = Fn10526(m, base.F64_div(base.F64_convert_i32_u(a2), jb), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cK = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(on, jb), float64(0.5))))
ab:
	mw = cK & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(mw)
Y:
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+452)) = uint8(mx)
	my = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	Q = my
	goto f
dH:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	f = mb
	h = 100000
	goto t
dJ:
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	dw = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l9)), float64(0.5)))
	if base.F64_ge(dw, float64(-2.147483648e+09)) != 0 {
		goto em
	}
	g2 = 0
en:
	if base.F64_le(dw, float64(2.147483647e+09)) != 0 {
		goto eo
	}
	g3 = 0
ep:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	g6 = 0
	if base.B2i32(g4 == g6)|base.B2i32(g5 == g6) != 0 {
		goto ac
	}
	dx = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(g4)), base.F64_convert_i32_s(g5)), float64(0.5)))
	g7 = 0
	if base.B2i32(base.F64_le(dx, float64(2.147483647e+09)) == g7)|base.B2i32(base.F64_ge(dx, float64(-2.147483648e+09)) == g7) != 0 {
		goto ac
	}
	g8 = base.I32_trunc_sat_f64_s(dx)
eq:
	f = g3
	h = g8
	goto t
dI:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	du = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l8)), float64(0.5)))
	if base.F64_ge(du, float64(-2.147483648e+09)) != 0 {
		goto er
	}
	gV = 0
es:
	if base.F64_le(du, float64(2.147483647e+09)) != 0 {
		goto et
	}
	gW = 0
eu:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	gZ = 0
	if base.B2i32(gX == gZ)|base.B2i32(gY == gZ) != 0 {
		goto ad
	}
	dv = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gX)), base.F64_convert_i32_s(gY)), float64(0.5)))
	g0 = 0
	if base.B2i32(base.F64_le(dv, float64(2.147483647e+09)) == g0)|base.B2i32(base.F64_ge(dv, float64(-2.147483648e+09)) == g0) != 0 {
		goto ad
	}
	g1 = base.I32_trunc_sat_f64_s(dv)
ev:
	f = gW
	h = g1
	goto t
er:
	gV = base.I32_trunc_sat_f64_s(du)
	goto es
et:
	gW = gV
	goto eu
ad:
	g1 = 0
	goto ev
em:
	g2 = base.I32_trunc_sat_f64_s(dw)
	goto en
eo:
	g3 = g2
	goto ep
ac:
	g8 = 0
	goto eq
ec:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	g9 = aW - 1
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if me == 8 {
		goto ew
	}
	if 65533 < uint32(g9) {
		cD = aW
		goto ae
	}
	iX = float64(65535)
	m.StepsLeft = b - 1
	n9 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aW), iX), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n9, iX), float64(0.5))))
ae:
	mf = cD & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(mf)
	goto ed
ew:
	if uint32(g9) <= 253 {
		goto ex
	}
	ha = aW
ey:
	cD = ha & 255
	goto ae
ex:
	iW = float64(255)
	m.StepsLeft = b - 1
	n8 = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aW), iW), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	ha = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n8, iW), float64(0.5))))
	goto ey
ee:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	hb = aX - 1
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mg == 8 {
		goto ez
	}
	if 65533 < uint32(hb) {
		cE = aX
		goto af
	}
	iZ = float64(65535)
	m.StepsLeft = b - 1
	ob = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aX), iZ), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ob, iZ), float64(0.5))))
af:
	mh = cE & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(mh)
	goto ef
ez:
	if uint32(hb) <= 253 {
		goto eA
	}
	hc = aX
eB:
	cE = hc & 255
	goto af
eA:
	iY = float64(255)
	m.StepsLeft = b - 1
	oa = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aX), iY), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hc = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oa, iY), float64(0.5))))
	goto eB
eg:
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(k)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+478)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(cL)
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(cL)
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(cL)
	goto Y
eh:
	hd = k - 1
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if ml == 8 {
		goto eC
	}
	if 65533 < uint32(hd) {
		cF = k
		goto ag
	}
	i1 = float64(65535)
	m.StepsLeft = b - 1
	od = Fn10526(m, base.F64_div(base.F64_convert_i32_u(k), i1), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(od, i1), float64(0.5))))
ag:
	mm = cF & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(mm)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	hf = aY - 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mn == 8 {
		goto eD
	}
	if 65533 < uint32(hf) {
		cG = aY
		goto ah
	}
	i3 = float64(65535)
	m.StepsLeft = b - 1
	of = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aY), i3), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(of, i3), float64(0.5))))
ah:
	mo = cG & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(mo)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	hh = aZ - 1
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mp == 8 {
		goto eE
	}
	if 65533 < uint32(hh) {
		cH = aZ
		goto ai
	}
	i5 = float64(65535)
	m.StepsLeft = b - 1
	oh = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aZ), i5), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cH = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oh, i5), float64(0.5))))
ai:
	mq = cH & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(mq)
	goto ei
eC:
	if uint32(hd) <= 253 {
		goto eF
	}
	he = k
eG:
	cF = he & 255
	goto ag
eF:
	i0 = float64(255)
	m.StepsLeft = b - 1
	oc = Fn10526(m, base.F64_div(base.F64_convert_i32_u(k), i0), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	he = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oc, i0), float64(0.5))))
	goto eG
eD:
	if uint32(hf) <= 253 {
		goto eH
	}
	hg = aY
eI:
	cG = hg & 255
	goto ah
eH:
	i2 = float64(255)
	m.StepsLeft = b - 1
	oe = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aY), i2), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hg = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oe, i2), float64(0.5))))
	goto eI
eE:
	if uint32(hh) <= 253 {
		goto eJ
	}
	hi = aZ
eK:
	cH = hi & 255
	goto ai
eJ:
	i4 = float64(255)
	m.StepsLeft = b - 1
	og = Fn10526(m, base.F64_div(base.F64_convert_i32_u(aZ), i4), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hi = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(og, i4), float64(0.5))))
	goto eK
ej:
	if uint32(hj) <= 253 {
		goto eL
	}
	hk = a0
eM:
	cI = hk & 255
	goto Z
eL:
	i6 = float64(255)
	m.StepsLeft = b - 1
	oi = Fn10526(m, base.F64_div(base.F64_convert_i32_u(a0), i6), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hk = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oi, i6), float64(0.5))))
	goto eM
ek:
	if uint32(hl) <= 253 {
		goto eN
	}
	hm = a1
eO:
	cJ = hm & 255
	goto aa
eN:
	i8 = float64(255)
	m.StepsLeft = b - 1
	ok = Fn10526(m, base.F64_div(base.F64_convert_i32_u(a1), i8), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hm = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ok, i8), float64(0.5))))
	goto eO
el:
	if uint32(hn) <= 253 {
		goto eP
	}
	ho = a2
eQ:
	cK = ho & 255
	goto ab
eP:
	ja = float64(255)
	m.StepsLeft = b - 1
	om = Fn10526(m, base.F64_div(base.F64_convert_i32_u(a2), ja), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	ho = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(om, ja), float64(0.5))))
	goto eQ
cV:
	hp = an & 4096
	goto cW
cX:
	hr = 1
	cM = V
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = hq + cM
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(y+mA))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(mB)
	hs = P + 1
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(y+mC))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(mD)
	ht = P + 2
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(y+mE))))
	*(*uint8)(unsafe.Add(a, uint32(ht))) = uint8(mF)
	hu = P + 3
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(y+mG))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(mH)
	hv = P + 4
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+mI))))
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(mJ)
	hw = P + 5
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(y+mK))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(mL)
	hx = cM + 6
	if int32(uint32(a3)>>(uint(hr)%32))*6 != hx {
		cM = hx
		goto eR
	}
	if a3&hr == 0 {
		goto R
	}
	hy = a3 & 65534
	goto cY
aP:
	bw = hA & 65535
	R = hC
	hE = hD
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	mU = int32(uint32(mT) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(mU)
	hF = R + 3
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	mW = int32(uint32(mV) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(mW)
	hG = R + 6
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	mY = int32(uint32(mX) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(mY)
	hH = R + 9
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	m0 = int32(uint32(mZ) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hH))) = uint8(m0)
	cO = hE + 4
	if i&65532 != cO {
		R = R + 12
		hE = cO
		goto eS
	}
	if hB == 0 {
		goto A
	}
	hI = cO
	goto aQ
aS:
	by = hM & 65535
	S = hO + 10
	hQ = hP
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	m4 = int32(uint32(m3) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(m4)
	hR = S - 9
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	m6 = int32(uint32(m5) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hR))) = uint8(m6)
	hS = S - 6
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	m8 = int32(uint32(m7) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(m8)
	hT = S - 3
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	na = int32(uint32(m9) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(na)
	cP = hQ + 4
	if i&65532 != cP {
		S = S + 12
		hQ = cP
		goto eT
	}
	if hN == 0 {
		goto B
	}
	hU = cP
	goto aT
aV:
	bA = hY & 65535
	h2 = h1
	T = h0 + 11
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ne = int32(uint32(nd) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ne)
	h3 = T - 9
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	ng = int32(uint32(nf) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(ng)
	h4 = T - 6
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	ni = int32(uint32(nh) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(ni)
	h5 = T - 3
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	nk = int32(uint32(nj) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(nk)
	cQ = h2 + 4
	if i&65532 != cQ {
		h2 = cQ
		T = T + 12
		goto eU
	}
	if hZ == 0 {
		goto h
	}
	h6 = cQ
	goto aW
aY:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ia&2 != 0 {
		goto eV
	}
	ib = int32(uint32(h9+7) >> 3)
eW:
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[52]))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[53]))))
	np = base.I32_div_u_s(ic+ie+(no^-1), ie)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = np
	ih = ic
	as = ia
	goto aZ
eV:
	ib = h9
	goto eW
a0:
	ij = 8
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if uint32(ns) < uint32(ij) {
		goto eX
	}
	ik = ii
eY:
	cR = ik
	goto a1
eX:
	ik = ij
	goto eY
a2:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch nt {
	case 0:
		goto eZ
	default:
		au = at
	case 2:
		goto e0
	case 3:
		goto e1
	}
j:
	if as&512 == 0 {
		U = au
		goto m
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	U = au << (uint(base.B2i32(uint32(ny) < 16)) % 32)
	goto m
e0:
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if nw == 0 {
		au = at
		goto j
	}
	nx = base.I32_div_u_s(cR&255<<2, int32(3))
	au = nx
	goto j
eZ:
	im = 8
	if uint32(at) <= uint32(im) {
		goto e2
	}
	in = at
e3:
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	au = in << (uint(base.B2i32(nv != 0)) % 32)
	goto j
e1:
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if nu != 0 {
		goto e4
	}
	il = 24
e5:
	au = il
	goto j
e4:
	il = 32
	goto e5
e2:
	in = im
	goto e3
a4:
	iq = 32
	if uint32(iq) < uint32(U) {
		goto e6
	}
	ir = iq
e7:
	av = ir
	goto n
a3:
	if uint32(U) < 9 {
		goto e8
	}
	ip = 32
e9:
	av = ip
	goto n
e8:
	ip = 16
	goto e9
e6:
	ir = 64
	goto e7
a5:
	if uint32(av) <= 8 {
		goto fa
	}
	if cS == 6 {
		goto fb
	}
	iu = 48
fc:
	aw = iu
	goto o
a6:
	is = 32
	goto a7
fa:
	if cS == 6 {
		goto fd
	}
	it = 24
fe:
	aw = it
	goto o
fd:
	it = 32
	goto fe
fb:
	iu = 64
	goto fc
a8:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+213)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	iv = nB * nC
	if uint32(aw) < uint32(iv) {
		goto ff
	}
	iw = aw
fg:
	ax = iw
	goto a9
ff:
	iw = iv
	goto fg
ba:
	iy = ix * int32(uint32(ax)>>(uint(cU)%32))
	goto bb
bc:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	m.StepsLeft = b - 1
	Fn7779(m, l0, nF)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	m.StepsLeft = b - 1
	Fn7779(m, l0, nH)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto b
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = iz
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = iz
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if nJ != 0 {
		goto fh
	}
	m.StepsLeft = b - 1
	nM = Fn7781(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto b
	}
	iA = nM
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = iA
	m.StepsLeft = b - 1
	iB = Fn7781(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = iB
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = a4
	iC = 32
	iD = -16
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = (iB+iC)&iD - iE
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = (nP+iC)&iD - iE
	goto bd
fh:
	m.StepsLeft = b - 1
	nK = Fn7780(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto b
	}
	iA = nK
	goto fi
fj:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn7785(m, l0, nW)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	iG = iF + 1
	if iG != 0 {
		goto fk
	}
fl:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if iH != 0 {
		goto fm
	}
aj:
	m.StepsLeft = b - 1
	nS = Fn7853(m, l0, 1229209940)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
	if nS != 0 {
		goto fj
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = nU | 64
	m.StepsLeft = b
	return
fk:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	base.MemoryFill(m, nQ, int32(0), iG)
	goto fl
fm:
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	m.StepsLeft = b - 1
	Fn7779(m, l0, iH)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto b
	}
	goto aj
	goto aj
}
func Fn8399(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dK, g1, V, dL, dM, b, B, aN, n, y, K, z, am, u, L, cr int32
	var dN, dO, an, W, cs, ct, g2, dP, cu, cv, dQ, dR, s, C, D, X int32
	var Y, g3, dS, g4, cw, d, cx, aO, i, dT, g5, aP, ao, g6, g7, g8 int32
	var g9, cy, aQ, ha, hb, hc, cz, aR, hd, aS, he, cA, cB, cC, dU, cD int32
	var cE, cF, cG, dV, ap, aT, dW, aU, cH, dX, Z, cI, dY, hf, aV, hg int32
	var cJ, hh, cK, hi, hj, hk, aW, hl, cL, hm, aX, dZ, hn, d0, d1, d2 int32
	var cM, cN, aY, cO, cP, aq, cQ, cR, d3, d4, ho, hp, ar, aZ, d5, hq int32
	var as, hr, aa, cS, E, A, F, cT, cU, d6, a0, d7, hs, d8, a1, ht int32
	var d9, ea, ab, cV, hu, eb, ec, ed, ee, ef, cW, a2, cX, cY, eg, eh int32
	var cZ, ei, ej, ek, el, em, en, hv, eo, ep, hw, hx, hy, at, au, hz int32
	var eq, hA, c0, q, er, e, o, es, hB, hC, hD, ac, hE, av, hF, aw int32
	var hG, et, hH, ad, hI, eu, c1, ev, hJ, c2, hK, ew, p, v, c3, hL int32
	var a3, hM, a4, hN, ex, hO, ax, hP, a5, hQ, a6, ey, hR, a7, N, a8 int32
	var ae, a9, ba, ez, hS, eA, hT, bb, ay, eB, hU, c4, eC, G, eD, eE int32
	var az, bc, bd, be, bf, bg, bh, eF, hV, eG, hW, hX, hY, c5, bi, bj int32
	var eH, hZ, O, bk, H, eI, eJ, eK, eL, eM, eN, eO, bl, c6, g, eP int32
	var aA, eQ, h0, eR, bm, h1, h2, h3, w, P, bn, af, bo, bp, h4, h5 int32
	var eS, bq, h6, h7, eT, eU, eV, h8, eW, br, h9, ia, eX, eY, ib, eZ int32
	var ic, e0, bs, ag, bt, bu, bv, bw, c7, id, e1, bx, ie, ig, e2, c8 int32
	var ih, e3, e4, e5, ii, e6, ij, e7, ik, il, im, c9, by, bz, e8, e9 int32
	var in, da, db, bA, dc, dd, de, aB, fa, fb, df, io, fc, bB, ip, iq int32
	var fd, bC, fe, ff, ir, fg, dg, dh, is, fh, it, fi, iu, fj, iv, fk int32
	var bD, iw, ix, iy, Q, R, fl, fm, iz, di, ah, iA, f, r, fn, fo int32
	var fp, bE, iB, iC, t, dj, bF, iD, dk, iE, dl, iF, bG, iG, x, S int32
	var bH, bI, iH, bJ, fq, iI, ai, bK, bL, iJ, iK, fr, bM, iL, iM, fs int32
	var ft, fu, iN, fv, bN, iO, iP, fw, fx, iQ, fy, iR, fz, bO, aC, fA int32
	var iS, dm, fB, bP, aj, bQ, bR, bS, bT, dn, iT, fC, bU, iU, iV, fD int32
	var do, iW, fE, fF, fG, iX, fH, iY, fI, iZ, i0, i1, dp, bV, bW, fJ int32
	var fK, i2, dq, dr, bX, ds, dt, du, aD, fL, fM, dv, i3, fN, bY, i4 int32
	var i5, fO, bZ, fP, fQ, i6, fR, dw, dx, i7, fS, i8, fT, i9, fU, b0 int32
	var I, ja, jb, fV, b1, jc, jd, je, fW, dy, jf, fX, jg, fY, jh, fZ int32
	var ji, f0, b2, jj, jk, jl, T, U, f1, f2, jm, dz, ak, jn, jo, l int32
	var jp, jq, jr, js, jt, f3, ju, f4, jv, jw, J, f5, jx, aE, b3, b4 int32
	var jy, f6, aF, aG, aH, aI, aJ, aK, aL, dA, dB, dC, dD, jz, h, b5 int32
	var k, j, b6, b7, f7, f8, dE, f9, b8, al, ga, gb, gc, gd, jA, ge int32
	var jB, gf, gg, gh, gi, jC, jD, jE, jF, gj, jG, jH, jI, gk, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, gl, jS, jT, jU, jV, jW, jX, jY, gm int32
	var gn, gp, gq, jZ, j0, j1, j2, gr, j3, j4, gs, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, gt, kd, ke, kf, kg, kh, ki, kj, gu, gv, kk, dF, dG int32
	var gw, gx, gy, kl, dH, km, gz, kn, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, ko, b9, ca, cb, cc, cd, aM, ce, gN, cf, kp int32
	var kq, gO, kr, gP, gQ, gR, gS, gT, gU, cg, ch, ci, cj, ck, cl, cm int32
	var cn, dI, co, gV, cp, gW, gX, ks, gY, kt, dJ, cq, ku, kv, kw int32
	var gZ, g0, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int64
	var kK float64
	dK = 0
	gZ = 0
	g1 = m.G0
	V = g1 - 3440
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+3432)) = gZ
	*(*int64)(unsafe.Add(a, uint32(V)+3424)) = gZ
	dL = V + 16
	dM = V + 3216
	b = l0
	B = -2
	aN = dL
	n = V
	y = dK
	K = dM
	z = dM
	am = 200
	u = l0 + 40
	L = dK
	cr = dL
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(y)
	if uint32(z+am-1) <= uint32(K) {
		goto bj
	}
	s = aN
	C = K
	D = z
	X = am
	Y = cr
bk:
	if y == 16 {
		gP = B
		gQ = s
		gR = n
		gS = C
		gT = D
		gU = L
		goto am
	}
	g0 = int64(1) << (uint(base.I64_extend_i32_u(y)) % 64)
	if g0&771450936318 != 0 {
		aF = b
		aG = B
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))))
	if B != -2 {
		J = B
		goto O
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = g4
	cx = dS
	aO = dS
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if cw <= 1 {
		goto bl
	}
	if cw != 2 {
		eL = d
		goto ao
	}
	eM = d
bm:
	eN = eM
	eO = 1
bn:
	bl = eN
	c6 = eO
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if c6 == 0 {
		goto bo
	}
	f = bl
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(r) <= 223 {
		goto bp
	}
	if uint32(r) <= 239 {
		goto bq
	}
	if r == 240 {
		goto br
	}
	if uint32(r) < 244 {
		goto bs
	}
	if r != 244 {
		goto aq
	}
	bF = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	iD = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -112 <= iD {
		I = bF
		goto k
	}
	bJ = bF
ar:
	fq = f + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	iI = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -64 <= iI {
		b0 = bJ
		goto P
	}
	bO = bJ
	aC = fq
Q:
	fA = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	iS = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	if -64 <= iS {
		b0 = bO
		goto P
	}
	dm = fA
as:
	fB = dm + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	f = fB
	goto F
at:
	if co != -2 {
		goto bt
	}
bu:
	dJ = gV - dI<<4
	cq = gW - dI
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cn != cq {
		goto bw
	}
	if cp+3216 != cn {
		goto bx
	}
by:
	m.G0 = cp + 3440
	m.StepsLeft = c
	return gX
G:
	cn = cl
	dI = cg
	co = ch
	gV = ci
	cp = cj
	gW = ck
	gX = cm
	goto at
am:
	cg = 0
	ch = gP
	ci = gQ
	cj = gR
	ck = gS
	cl = gT
	cm = gU
	goto G
H:
	ce = ca
	gN = cc
	cf = cd
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cf == aM {
		goto bA
	}
	kp = int32(*(*int8)(unsafe.Add(a, uint32(gN)+uint32(_consts[55]))))
	m.StepsLeft = c - 1
	Fn8402(m, kp, ce)
	a = m.M
	c = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto d
	}
	gO = cf - 1
	kr = int32(*(*int8)(unsafe.Add(a, uint32(gO))))
	ce = ce - 16
	gN = kr
	cf = gO
	goto bz
h:
	gM = b6 - al
	ko = int32(*(*int8)(unsafe.Add(a, uint32(gM))))
	b9 = b5
	ca = k - al<<4
	cb = j
	cc = ko
	cd = gM
	aM = b7
	goto H
au:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = gL
	goto h
bB:
	gL = 1
	goto au
av:
	goto bB
aw:
	b = gA
	B = gB
	aN = gK
	n = gC
	y = gD
	K = gE + 1
	z = gF
	am = gG
	u = gH
	L = gI
	cr = gJ
	goto bi
f:
	dG = k - al<<4
	kI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(dG)+24)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(dG)+16)) = kJ
	gw = b6 - al
	gx = int32(*(*int8)(unsafe.Add(a, uint32(gw))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[56]))))
	kl = int32(*(*int8)(unsafe.Add(a, uint32(gy)+uint32(_consts[57]))))
	dH = gx + kl
	if 26 < uint32(dH) {
		goto ax
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[58]))))
	if km != gx&255 {
		goto ax
	}
	gz = dH + 10884064
bC:
	kn = int32(*(*int8)(unsafe.Add(a, uint32(gz))))
	gA = h
	gB = b5
	gC = j
	gD = kn
	gE = gw
	gF = b7
	gG = f7
	gH = f8
	gI = dE
	gJ = f9
	gK = dG + 16
	goto aw
R:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dF
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(j))) = 10397548
	dF = 7
	goto R
bD:
	cn = W
	dI = 0
	co = B
	gV = dR
	cp = n
	gW = dQ
	gX = 1
	goto at
az:
	gu = 2
	gv = 0
	kk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if kk != 0 {
		cg = gv
		ch = B
		ci = aN
		cj = n
		ck = K
		cl = z
		cm = gu
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	cg = gv
	ch = B
	ci = aN
	cj = n
	ck = K
	cl = z
	cm = gu
	goto G
bj:
	if 9999 < am {
		goto az
	}
	dN = 10000
	dO = am << 1
	if dN <= dO {
		goto bE
	}
	an = dO
bF:
	m.StepsLeft = c - 1
	W = Fn10607(m, an*17+15)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		goto az
	}
	cs = K - z
	ct = cs + 1
	if ct != 0 {
		goto bG
	}
bH:
	g2 = base.I32_div_s(an+15, int32(16))
	dP = 4
	cu = W + g2<<(uint(dP)%32)
	cv = ct << (uint(dP) % 32)
	if cv != 0 {
		goto bI
	}
bJ:
	if n+3216 != z {
		goto bK
	}
bL:
	dQ = W + cs
	dR = cu + cv - 16
	if an-1 <= cs {
		goto bD
	}
	s = dR
	C = dQ
	D = W
	X = an
	Y = cu
	goto bk
bE:
	an = dN
	goto bF
bG:
	base.MemoryCopy(m, W, z, ct)
	goto bH
bI:
	base.MemoryCopy(m, cu, cr, cv)
	goto bJ
bK:
	m.StepsLeft = c - 1
	Fn10608(m, z)
	a = m.M
	c = m.StepsLeft
	goto bL
bM:
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	if kj != 0 {
		b9 = aG
		ca = aH
		cb = aI
		cc = aJ
		cd = aK
		aM = aL
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = 4
	b9 = aG
	ca = aH
	cb = aI
	cc = aJ
	cd = aK
	aM = aL
	goto H
aA:
	al = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[59]))))
	ga = s + (1-al)<<4
	kC = *(*int64)(unsafe.Add(a, uint32(ga)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(ga)))
	*(*int64)(unsafe.Add(a, uint32(j))) = kD
	gb = 2
	switch b8 - gb {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		goto f
	case 4, 12:
		gL = gb
		goto au
	case 5:
		goto bQ
	case 7:
		goto bR
	case 8:
		goto bS
	case 9:
		goto bT
	case 10:
		goto bU
	case 13:
		goto bV
	case 15:
		goto bW
	case 16:
		goto bX
	}
N:
	if g0&328041767937 != 0 {
		goto bM
	}
	jz = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[60]))))
	h = aF
	b5 = aG
	k = aH
	j = aI
	b6 = aK
	b7 = aL
	f7 = dA
	f8 = dB
	dE = dC
	f9 = dD
	b8 = jz
	goto aA
O:
	if J <= 0 {
		goto bY
	}
	if J == 256 {
		goto bZ
	}
	if 266 < uint32(J) {
		aE = J
		b3 = 2
		goto aB
	}
	jx = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[61]))))
	aE = J
	b3 = jx
aB:
	b4 = g3 + b3
	if 26 < uint32(b4) {
		aF = b
		aG = aE
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	jy = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[58]))))
	if b3 != jy {
		aF = b
		aG = aE
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[62]))))
	if b4 != 20 {
		goto b0
	}
	h = b
	b5 = aE
	k = s
	j = n
	b6 = C
	b7 = D
	f7 = X
	f8 = u
	dE = L
	f9 = Y
	b8 = 0 - f6
	goto aA
e:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jp != 4455 {
		goto I
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jq != 4456 {
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr != 4457 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if js != 4458 {
		goto I
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if jt == 0 {
		goto aC
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	ju = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = ju - 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	if f4 != 0 {
		goto aC
	}
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	Fn4930(m, jv)
	a = m.M
	c = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto d
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+3432)) = 0
	J = l
	goto O
B:
	m.StepsLeft = c - 1
	kK = Fn288(m, d, 0)
	a = m.M
	c = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = kK
	l = 262
	goto e
g:
	l = 266
	goto e
ao:
	eN = eL
	eO = 0
	goto bn
aD:
	e = er
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(o) <= 193 {
		goto b1
	}
	if uint32(o) <= 237 {
		goto b2
	}
	if 240 < uint32(o) {
		goto b3
	}
	if o == 240 {
		goto b4
	}
b5:
	aw = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	hG = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hG {
		H = aw
		goto l
	}
	bb = aw
	ay = aw
S:
	eB = ay + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	hU = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	if -64 <= hU {
		bk = bb
		goto T
	}
	c4 = eB
aE:
	eC = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	e = eC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	goto m
C:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hu = base.B2i32(cV == 45)
	if cV == 45 {
		goto b6
	}
	eb = 0
b7:
	ec = eb - d + ab
	if uint32(ec) < 10 {
		goto aF
	}
	if ec != 10 {
		goto aG
	}
	ed = d + hu
	ee = 8666433
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if ef == 0 {
		goto b8
	}
	cW = ed + 1
	a2 = ee
	cX = 9
	cY = ef
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = 0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if base.B2i32(cX == eg)|(base.B2i32(cY != eh)|base.B2i32(eh == eg)) != 0 {
		ek = a2
		el = cY
		goto ca
	}
	cZ = 1
	ei = a2 + cZ
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if ej != 0 {
		cW = cW + cZ
		a2 = ei
		cX = cX - cZ
		cY = ej
		goto b9
	}
	ek = ei
	el = 0
ca:
	em = ek
	en = el
cb:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	eo = en - hv
	if eo < 0 {
		goto aF
	}
	ep = 0
	if base.B2i32(eo == ep)&base.B2i32(cV == 45) == ep {
		goto aG
	}
aF:
	m.StepsLeft = c - 1
	hw = Fn10580(m, d, 0, 10)
	a = m.M
	c = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hw
	l = 261
	goto e
aH:
	if d9 != 0 {
		goto p
	}
	ab = ea
	goto C
V:
	d6 = F + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if uint32(a0) <= 44 {
		goto cc
	}
	if a0 == 45 {
		goto aI
	}
	if 10 <= uint32((a0-48)&255) {
		goto W
	}
	d8 = d6
cd:
	a1 = d8 + 1
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((ht-48)&255) < 10 {
		a1 = a1 + 1
		goto ce
	}
	goto B
cf:
	if cS&223 != 69 {
		goto B
	}
	F = aa
	cT = 0
	cU = 3
	goto V
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	d9 = E
	ea = A
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if 9 < uint32((hr-48)&255) {
		E = 0
		A = as
		goto n
	}
	aa = as + 2
cg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 68 < uint32(cS) {
		goto cf
	}
	if uint32((cS-48)&255) < 10 {
		aa = aa + 1
		goto cg
	}
	goto B
ch:
	d5 = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	hq = int32(*(*int8)(unsafe.Add(a, uint32(ar)+1)))
	if hq < -64 {
		q = d5
		goto i
	}
	c0 = aZ
	goto U
ci:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(i) <= 93 {
		goto cj
	}
	if uint32(i) <= 125 {
		goto ck
	}
	if uint32(i) <= 236 {
		goto cl
	}
	if uint32(i) <= 240 {
		goto cm
	}
	if uint32(i) < 244 {
		goto cn
	}
	if i == 244 {
		goto co
	}
cp:
	c0 = d + 1
	goto U
bl:
	if cw != 1 {
		goto ci
	}
	er = d
	goto aD
J:
	goto ch
aK:
	cN = d
	cO = d0
	aq = d2
	cR = d1
	cM = cN
	aY = cO
	cP = aq
	cQ = cR
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cP == 0 {
		goto cq
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&255)+uint32(_consts[63]))))
	if hp&64 == 0 {
		d = aY
		cx = aY
		aO = cQ
		goto an
	}
	cN = aY
	aq = 0
	cM = cN
	cP = aq
	goto aL
cr:
	d0 = cA
	d1 = cB
	d2 = 1
	goto aK
aM:
	d0 = cx
	d1 = aO
	d2 = 0
	goto aK
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 44
	goto e
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	l = 259
	goto e
X:
	dZ = d + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	hn = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= hn {
		c0 = aX
		goto U
	}
	ar = dZ
	aZ = aX
	goto J
cu:
	cL = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((hm+112)&255) {
		goto m
	}
	aX = cL
	goto X
aN:
	aW = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	hl = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hl {
		goto m
	}
	ar = aW
	aZ = aW
	goto J
cv:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hj != 117 {
		E = cz
		A = aR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hk == 101 {
		goto ct
	}
	E = cz
	A = aR
	goto n
co:
	cK = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(b))) = cK
	hi = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if hi < -112 {
		aX = cK
		goto X
	}
	goto m
cn:
	cJ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	hh = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hh {
		goto m
	}
	aX = cJ
	goto X
cw:
	aV = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	hg = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= hg {
		goto m
	}
	ar = aV
	aZ = aV
	goto J
cx:
	dY = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	hf = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if hf < -64 {
		q = dY
		goto i
	}
	goto m
cy:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 125
	goto e
cz:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 123
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 93
	goto e
cB:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 91
	goto e
cC:
	if aT&223 != 69 {
		ab = aU
		goto C
	}
	F = aU
	cT = 1
	cU = 0
	goto V
aO:
	dX = 1
	Z = cH + dX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+1)))
	if uint32(cI) <= 68 {
		goto cD
	}
	if cI&223 != 69 {
		ab = Z
		goto C
	}
	F = Z
	cT = dX
	cU = 0
	goto V
aP:
	ap = dV + 1
cE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	dW = ap + 1
	if 245 < uint32((aT-58)&255) {
		ap = dW
		goto cE
	}
	aU = dW - 1
	if 68 < uint32(aT) {
		goto cC
	}
	if aT != 46 {
		ab = aU
		goto C
	}
	as = aU
	goto aJ
cF:
	cF = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(cG) < 48 {
		goto p
	}
	if cG == 48 {
		cH = cF
		goto aO
	}
	if 57 < uint32(cG) {
		goto p
	}
	dV = cF
	goto aP
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	cE = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	er = cE
	goto aD
aQ:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	kx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx + 1
	d = cD
	cx = cC
	aO = dU
	goto an
cH:
	cA = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cB != 10 {
		goto cr
	}
	cC = cA
	dU = cB
	goto aQ
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
cj:
	if uint32(i) <= 34 {
		goto cJ
	}
	if uint32(i) <= 48 {
		goto cK
	}
	if uint32(i) <= 90 {
		goto cL
	}
	switch i - 91 {
	case 0:
		goto cB
	default:
		q = d
		goto i
	case 2:
		goto cA
	}
cJ:
	if uint32(i) <= 12 {
		goto cM
	}
	if 31 < uint32(i) {
		goto cN
	}
	if i == 13 {
		goto cH
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	goto g
cN:
	switch i - 32 {
	case 0:
		goto aM
	default:
		q = d
		goto i
	case 2:
		goto cG
	}
cM:
	if uint32(i) <= 8 {
		goto cO
	}
	if i == 9 {
		goto aM
	}
	if 11 <= uint32(i) {
		goto aR
	}
	cC = d
	dU = aO
	goto aQ
cO:
	if i != 0 {
		goto aR
	}
	dT = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(dT) <= uint32(g5) {
		goto cI
	}
	l = 265
	goto e
cK:
	if uint32(i) <= 44 {
		goto cP
	}
	switch i - 45 {
	case 0:
		goto cF
	default:
		q = d
		goto i
	case 3:
		cH = d
		goto aO
	}
cP:
	if i == 44 {
		goto cs
	}
	q = d
	goto i
cL:
	if uint32(i) < 58 {
		dV = d
		goto aP
	}
	if i != 58 {
		q = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 58
	goto e
ck:
	if uint32(i) <= 115 {
		goto cQ
	}
	if uint32(i) <= 122 {
		goto cR
	}
	switch i - 123 {
	case 0:
		goto cz
	default:
		q = d
		goto i
	case 2:
		goto cy
	}
cQ:
	if uint32(i) <= 102 {
		goto cS
	}
	if i != 110 {
		q = d
		goto i
	}
	cy = 1
	aQ = d + cy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ha != 117 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hb != 108 {
		E = cy
		A = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hc != 108 {
		E = cy
		A = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	l = 258
	goto e
cS:
	if i != 102 {
		q = d
		goto i
	}
	aP = 1
	ao = d + aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g6 != 97 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if g7 != 108 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if g8 != 115 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if g9 != 101 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	l = 260
	goto e
cR:
	if i != 116 {
		q = d
		goto i
	}
	cz = 1
	aR = d + cz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hd == 114 {
		goto cv
	}
	goto p
cl:
	if uint32(i) <= 193 {
		goto cT
	}
	if uint32(i) < 224 {
		goto cx
	}
	if i != 224 {
		goto aN
	}
	aS = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if he&224 != 160 {
		goto m
	}
	ar = aS
	aZ = aS
	goto J
cT:
	if 0 <= base.I32_extend8_s(i) {
		q = d
		goto i
	}
	goto cp
cm:
	switch i - 237 {
	case 0:
		goto cw
	default:
		goto aN
	case 3:
		goto cu
	}
cD:
	if cI == 46 {
		as = Z
		goto aJ
	}
	ab = Z
	goto C
cq:
	d3 = 1
	d4 = cM + d3
	*(*int32)(unsafe.Add(a, uint32(b))) = d4
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+1)))
	cO = d4
	aq = d3
	cR = ho
	aY = cO
	cP = aq
	cQ = cR
	goto aL
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if cT == 0 {
		goto B
	}
	d9 = cU
	ea = F
	goto aH
aI:
	d7 = F + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if 246 <= uint32((hs-58)&255) {
		d8 = d7
		goto cd
	}
	goto W
cc:
	if a0 != 43 {
		goto W
	}
	goto aI
aG:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if hy&2 != 0 {
		goto cU
	}
	goto B
b6:
	eb = -1
	goto b7
b8:
	em = ee
	en = 0
	goto cb
d:
	m.StepsLeft = c
	return 0
cU:
	at = ab - d
	m.StepsLeft = c - 1
	au = Fn4978(m, at&-8+24)
	a = m.M
	c = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = 94489280513
	eq = au + 16
	if at != 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(at+eq))) = uint8(hA)
	l = 263
	goto e
cV:
	base.MemoryCopy(m, eq, d, at)
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
l:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eI&3145728 != 0 {
		goto cZ
	}
	goto cY
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	H = bk
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	goto q
c:
	O = e + 1
	goto r
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 10
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 6
	goto aS
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 11
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if uint32(bj) <= 64 {
		goto c0
	}
	if uint32(bj) < 71 {
		goto aT
	}
	if uint32((bj-103)&255) < 250 {
		goto j
	}
aT:
	eH = e + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ + 8
	e = eH
	goto o
c1:
	if uint32(bi) < 71 {
		goto Y
	}
	if uint32((bi-103)&255) < 250 {
		goto j
	}
	goto Y
c2:
	if uint32(bh) < 71 {
		goto j
	}
	if 6 <= uint32((bh-97)&255) {
		O = az
		goto r
	}
	goto j
Z:
	eG = e + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(b))) = eG
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if hW != 92 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if hX != 117 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if hY&223 != 68 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 9
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.B2i32(uint32(c5) < 67)|base.B2i32(uint32((c5-103)&255) < 252)&base.B2i32(71 <= uint32(c5)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 10
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if 64 < uint32(bi) {
		goto c1
	}
	if uint32((bi-58)&255) < 246 {
		goto j
	}
	goto Y
c3:
	if uint32(bg) < 71 {
		goto Z
	}
	if 6 <= uint32((bg-97)&255) {
		goto c
	}
	goto Z
aa:
	eF = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	hV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV + 3
	e = eF
	goto o
c4:
	if uint32(be) < 71 {
		goto aa
	}
	if 6 <= uint32((be-97)&255) {
		goto c
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bh) {
		goto c2
	}
	if 10 <= uint32((bh-48)&255) {
		O = az
		goto r
	}
	goto j
c5:
	if uint32(bc) < 71 {
		goto ab
	}
	if 6 <= uint32((bc-97)&255) {
		O = az
		goto r
	}
	goto ab
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bf) <= 64 {
		goto c6
	}
	if uint32(bf) < 71 {
		goto aV
	}
	if 6 <= uint32((bf-97)&255) {
		goto c
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bg) {
		goto c3
	}
	if 10 <= uint32((bg-48)&255) {
		goto c
	}
	goto Z
c7:
	if uint32((G-58)&255) < 7 {
		goto c
	}
	goto aU
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bd) <= 64 {
		goto c8
	}
	if uint32(bd) < 71 {
		goto aW
	}
	if 6 <= uint32((bd-97)&255) {
		goto c
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(be) {
		goto c4
	}
	if 10 <= uint32((be-48)&255) {
		goto c
	}
	goto aa
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(G) <= 66 {
		goto c9
	}
	if uint32(G) <= 96 {
		goto da
	}
	if uint32(G) < 99 {
		goto aU
	}
	eE = e + 1
	if 103 <= uint32(G) {
		O = eE
		goto r
	}
	az = eE
db:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(bc) {
		goto c5
	}
	if 10 <= uint32((bc-48)&255) {
		O = az
		goto r
	}
	goto ab
dc:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(N) <= 57 {
		goto dd
	}
	if 70 < uint32(N) {
		goto de
	}
	if uint32(N) < 65 {
		goto c
	}
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(a7) <= 64 {
		goto df
	}
	if uint32(a7) < 71 {
		goto s
	}
	if 6 <= uint32((a7-97)&255) {
		goto c
	}
	goto s
dg:
	if v == 48 {
		goto dc
	}
	goto K
ac:
	ey = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	hR = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -64 <= hR {
		bk = a6
		goto T
	}
	bb = a6
	ay = ey
	goto S
b4:
	a5 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 48 <= uint32((hQ+112)&255) {
		H = a5
		goto l
	}
	a6 = a5
	goto ac
dh:
	ax = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hP&224 != 160 {
		H = ax
		goto l
	}
	bb = ax
	ay = ax
	goto S
di:
	if uint32(v) <= 99 {
		goto dj
	}
	if v == 100 {
		goto aX
	}
	if 103 <= uint32(v) {
		goto c
	}
	goto K
dk:
	if uint32(v) < 65 {
		goto c
	}
	if v != 68 {
		goto K
	}
	goto aX
t:
	ex = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	hO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO + 1
	e = ex
	goto o
dl:
	if p != 98 {
		goto q
	}
	goto t
dm:
	a4 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	hN = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -112 <= hN {
		H = a4
		goto l
	}
	a6 = a4
	goto ac
dn:
	a3 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	hM = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hM {
		H = a3
		goto l
	}
	a6 = a3
	goto ac
do:
	c3 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	hL = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if hL < -64 {
		c4 = c3
		goto aE
	}
	H = c3
	goto l
dp:
	ew = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(p) <= 101 {
		goto dq
	}
	if uint32(p) <= 113 {
		goto dr
	}
	if uint32(p) <= 115 {
		goto ds
	}
	if p == 116 {
		goto t
	}
	if 118 <= uint32(p) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 68 < uint32(v) {
		goto di
	}
	if 57 < uint32(v) {
		goto dk
	}
	if 48 <= uint32(v) {
		goto dg
	}
	goto c
dt:
	m.StepsLeft = c - 1
	ad = Fn4990(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto d
	}
	if ad == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	c1 = ad + 16
	*(*uint8)(unsafe.Add(a, uint32(c1+ac))) = uint8(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ev|hJ != 0 {
		goto du
	}
	if ac != 0 {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	l = 263
	goto e
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	goto g
dy:
	et = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	hH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(hH) < uint32(et) {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
aY:
	bk = e + 1
	goto T
b1:
	if uint32(o) <= 34 {
		goto dA
	}
	if o == 92 {
		goto dp
	}
	if base.I32_extend8_s(o) < 0 {
		goto aY
	}
dB:
	c4 = e
	goto aE
dA:
	if o == 0 {
		goto dy
	}
	if uint32(o) < 32 {
		goto dx
	}
	if o != 34 {
		goto dB
	}
	es = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	hB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = hB + (hC + hD ^ -1 + es)
	if ac != 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 6
	hE = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hE
	l = 264
	goto e
b3:
	if uint32(o) < 244 {
		goto dn
	}
	if o == 244 {
		goto dm
	}
	goto aY
b2:
	if uint32(o) < 224 {
		goto do
	}
	if o == 224 {
		goto dh
	}
	if o != 237 {
		goto b5
	}
	av = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	hF = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -96 <= hF {
		H = av
		goto l
	}
	bb = av
	ay = av
	goto S
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
du:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	if ev == 0 {
		eL = c2
		goto ao
	}
	eM = c2
	goto bm
dv:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, c1, hK, ac)
	goto dw
dq:
	if uint32(p) <= 47 {
		goto dC
	}
	if 92 < uint32(p) {
		goto dl
	}
	if p != 92 {
		goto q
	}
	goto t
dC:
	if p == 34 {
		goto t
	}
	if p != 47 {
		goto q
	}
	goto t
dr:
	if p&119 != 102 {
		goto q
	}
	goto t
ds:
	if p != 114 {
		goto q
	}
	goto t
dj:
	if 230 <= uint32((v-97)&255) {
		goto c
	}
	goto K
df:
	if 10 <= uint32((a7-48)&255) {
		goto c
	}
	goto s
ad:
	eA = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hT + 4
	e = eA
	goto o
dD:
	if uint32(a9) < 71 {
		goto ad
	}
	if 6 <= uint32((a9-97)&255) {
		goto c
	}
	goto ad
dE:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if uint32(ba) <= 64 {
		goto dF
	}
	if uint32(ba) < 71 {
		goto aZ
	}
	if 6 <= uint32((ba-97)&255) {
		goto c
	}
aZ:
	ez = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ez
	hS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hS + 5
	e = ez
	goto o
de:
	if 6 <= uint32((N-97)&255) {
		goto c
	}
	goto s
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(a9) {
		goto dD
	}
	if 10 <= uint32((a9-48)&255) {
		goto c
	}
	goto ad
dG:
	if uint32(a8) < 71 {
		goto y
	}
	if 6 <= uint32((a8-97)&255) {
		goto c
	}
	goto y
dH:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(ae) <= 64 {
		goto dI
	}
	if uint32(ae) < 71 {
		goto y
	}
	if 6 <= uint32((ae-97)&255) {
		goto c
	}
	goto y
dd:
	if uint32(N) < 48 {
		goto c
	}
	if N == 48 {
		goto dH
	}
	if 56 <= uint32(N) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(a8) {
		goto dG
	}
	if 10 <= uint32((a8-48)&255) {
		goto c
	}
	goto y
dI:
	if uint32(ae) < 48 {
		goto c
	}
	if uint32(ae) < 56 {
		goto dE
	}
	if 58 <= uint32(ae) {
		goto c
	}
	goto y
dF:
	if 10 <= uint32((ba-48)&255) {
		goto c
	}
	goto aZ
c9:
	if 55 < uint32(G) {
		goto c7
	}
	if uint32(G) < 48 {
		goto c
	}
	goto s
da:
	eD = e + 1
	if 71 <= uint32(G) {
		O = eD
		goto r
	}
	az = eD
	goto db
c8:
	if 10 <= uint32((bd-48)&255) {
		goto c
	}
	goto aW
c6:
	if 10 <= uint32((bf-48)&255) {
		goto c
	}
	goto aV
c0:
	if uint32((bj-58)&255) < 246 {
		goto j
	}
	goto aT
cZ:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eI&2097152 != 0 {
		goto dJ
	}
	eK = -1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eJ + eK
	e = H
	goto o
dJ:
	if 2147483646 <= eJ {
		goto cX
	}
	eK = 2
	goto dK
bo:
	g = bl
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = g + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if eP != 92 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if h3 == 117 {
		goto dM
	}
dN:
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bD = iv + (0 + fk ^ -1)
	if bD != 0 {
		goto dO
	}
dP:
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	switch Q - 110 {
	case 0:
		goto dQ
	case 1, 2, 3, 5:
		goto a1
	case 4:
		goto dR
	case 6:
		goto dS
	default:
	}
	switch Q - 98 {
	case 0:
		R = 8
		goto u
	case 1, 2, 3:
		goto a1
	case 4:
		goto dT
	default:
	}
	if base.B2i32(Q == 34)|base.B2i32(Q == 47) != 0 {
		goto dU
	}
	if Q == 92 {
		R = Q
		goto u
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
dV:
	bl = ah
	c6 = 1
	goto ap
dL:
	if eP != 34 {
		g = aA
		goto a0
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eQ
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = h0 + (eQ + eR ^ -1)
	if bm != 0 {
		goto dW
	}
dX:
	l = 263
	goto e
dW:
	if bm != 0 {
		goto dY
	}
dZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2 + bm
	goto dX
dY:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h1, eR, bm)
	goto dZ
D:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if iA == 0 {
		g = ah
		goto a0
	}
	goto dV
dM:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(w) <= 68 {
		goto d0
	}
	if uint32(w) <= 99 {
		goto d1
	}
	if w == 100 {
		goto a2
	}
	if uint32(w) < 103 {
		goto L
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	goto dN
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if ik != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7
	il = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if il != 117 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 8
	im = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if im&223 != 68 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 9
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if base.B2i32(uint32(c9) < 67)|base.B2i32(uint32((c9-103)&255) < 252)&base.B2i32(71 <= uint32(c9)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if uint32(by) <= 64 {
		goto d2
	}
	if uint32(by) < 71 {
		goto a3
	}
	if uint32((by-103)&255) < 250 {
		goto b
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if uint32(bz) <= 64 {
		goto d3
	}
	if uint32(bz) < 71 {
		goto a4
	}
	if uint32((bz-103)&255) < 250 {
		goto b
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 12
	m.StepsLeft = c - 1
	e8 = Fn8398(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	e9 = 0
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	db = in - 7
	dc = e9
	de = e9
	da = db
	bA = dc
	dd = de
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA != 16 {
		goto d5
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = io + (11 + fc ^ -1)
	if bB != 0 {
		goto d6
	}
d7:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd + bC
	fe = dd<<10&1047552 | e8&1023
	ff = fe + 65536
	ir = int32(uint32(ff)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(ir)
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fg + bC
	dg = 63
	dh = 128
	is = int32(uint32(ff)>>12)&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(is)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh + bC
	it = int32(uint32(fe)>>6)&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(it)
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fi + bC
	iu = e8&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(iu)
	fj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	ah = fj
	goto D
d8:
	if uint32(bw) < 71 {
		goto ae
	}
	if 6 <= uint32((bw-97)&255) {
		goto b
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	c7 = Fn8398(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = id + (5 + e1 ^ -1)
	if bx != 0 {
		goto d9
	}
ea:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2 + c8
	ih = int32(uint32(c7)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(ih)
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3 + c8
	e4 = 63
	e5 = 128
	ii = int32(uint32(c7)>>6)&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(ii)
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e6 + c8
	ij = c7&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(ij)
	e7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e7
	ah = e7
	goto D
eb:
	if uint32(bv) < 71 {
		goto af
	}
	if 6 <= uint32((bv-97)&255) {
		goto b
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bw) {
		goto d8
	}
	if 10 <= uint32((bw-48)&255) {
		goto b
	}
	goto ae
ec:
	if uint32(bt) < 71 {
		goto ag
	}
	if 6 <= uint32((bt-97)&255) {
		goto b
	}
	goto ag
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(bu) <= 64 {
		goto ed
	}
	if uint32(bu) < 71 {
		goto a5
	}
	if 6 <= uint32((bu-97)&255) {
		goto b
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bv) {
		goto eb
	}
	if 10 <= uint32((bv-48)&255) {
		goto b
	}
	goto af
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(ag) <= 64 {
		goto ee
	}
	if uint32(ag) < 67 {
		goto a6
	}
	if 2 <= uint32((ag-97)&255) {
		goto b
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(bt) {
		goto ec
	}
	if 10 <= uint32((bt-48)&255) {
		goto b
	}
	goto ag
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(bs) <= 64 {
		goto ef
	}
	if uint32(bs) < 71 {
		goto v
	}
	if 6 <= uint32((bs-97)&255) {
		goto b
	}
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	eV = Fn8398(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = h8 + (5 + eW ^ -1)
	if br != 0 {
		goto eg
	}
eh:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX + eY
	ib = int32(uint32(eV)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(ib)
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eZ + eY
	ic = eV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(ic)
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	ah = e0
	goto D
ei:
	if uint32(bo) < 71 {
		goto ah
	}
	if 6 <= uint32((bo-97)&255) {
		goto b
	}
	goto ah
ej:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if uint32(bp) <= 64 {
		goto ek
	}
	if uint32(bp) < 71 {
		goto a7
	}
	if 6 <= uint32((bp-97)&255) {
		goto b
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	h4 = Fn8398(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = h5 + (5 + eS ^ -1)
	if bq != 0 {
		goto el
	}
em:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eT + 1
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(h4)
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eU
	ah = eU
	goto D
en:
	if 6 <= uint32((P-97)&255) {
		goto b
	}
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bo) {
		goto ei
	}
	if 10 <= uint32((bo-48)&255) {
		goto b
	}
	goto ah
eo:
	if uint32(bn) < 71 {
		goto z
	}
	if 6 <= uint32((bn-97)&255) {
		goto b
	}
	goto z
ep:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(af) <= 64 {
		goto eq
	}
	if uint32(af) < 71 {
		goto z
	}
	if 6 <= uint32((af-97)&255) {
		goto b
	}
	goto z
er:
	if 70 < uint32(P) {
		goto en
	}
	if uint32(P) < 65 {
		goto b
	}
	goto v
d0:
	if uint32(w) <= 57 {
		goto es
	}
	if uint32(w) < 65 {
		goto b
	}
	if w != 68 {
		goto L
	}
	goto a2
es:
	if uint32(w) < 48 {
		goto b
	}
	if w != 48 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 57 < uint32(P) {
		goto er
	}
	if uint32(P) < 48 {
		goto b
	}
	if P == 48 {
		goto ep
	}
	if 56 <= uint32(P) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(bn) {
		goto eo
	}
	if 10 <= uint32((bn-48)&255) {
		goto b
	}
	goto z
d1:
	if 230 <= uint32((w-97)&255) {
		goto b
	}
	goto L
eq:
	if uint32(af) < 48 {
		goto b
	}
	if uint32(af) < 56 {
		goto ej
	}
	if 58 <= uint32(af) {
		goto b
	}
	goto z
ek:
	if 10 <= uint32((bp-48)&255) {
		goto b
	}
	goto a7
el:
	if bq != 0 {
		goto et
	}
eu:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h7 + bq
	goto em
et:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h6, eS, bq)
	goto eu
eg:
	if br != 0 {
		goto ev
	}
ew:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ia + br
	goto eh
ev:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h9, eW, br)
	goto ew
ef:
	if 10 <= uint32((bs-48)&255) {
		goto b
	}
	goto v
ee:
	if uint32(ag) < 48 {
		goto b
	}
	if uint32(ag) < 56 {
		goto v
	}
	if 58 <= uint32(ag) {
		goto b
	}
	goto a6
ed:
	if 10 <= uint32((bu-48)&255) {
		goto b
	}
	goto a5
d9:
	if bx != 0 {
		goto ex
	}
ey:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig + bx
	goto ea
ex:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ie, e1, bx)
	goto ey
d2:
	if uint32((by-58)&255) < 246 {
		goto b
	}
	goto a3
d3:
	if uint32((bz-58)&255) < 246 {
		goto b
	}
	goto a4
d5:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	fa = aB - 48
	if uint32(fa&255) <= 9 {
		df = fa
		goto a8
	}
	if uint32((aB-65)&255) <= 5 {
		goto ez
	}
	if 6 <= uint32((aB-97)&255) {
		goto eA
	}
	fb = aB - 87
eB:
	df = fb
a8:
	db = da - 1
	dc = bA + 4
	de = int32(int64(df<<(uint(bA)%32)) | int64(dd))
	da = db
	bA = dc
	dd = de
	goto d4
ez:
	df = aB - 55
	goto a8
eA:
	fb = -1
	goto eB
d6:
	if bB != 0 {
		goto eC
	}
eD:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iq + bB
	goto d7
eC:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ip, fc, bB)
	goto eD
dO:
	if bD != 0 {
		goto eE
	}
eF:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ix + bD
	goto dP
eE:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iw, fk, bD)
	goto eF
u:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fl + fm
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(R)
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	di = iz + fm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	ah = di
	goto D
dU:
	R = Q
	goto u
dT:
	R = 12
	goto u
dS:
	R = 9
	goto u
dR:
	R = 13
	goto u
dQ:
	R = 10
	goto u
eG:
	bl = ak
	c6 = 0
	goto ap
E:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jn != 0 {
		f = ak
		goto F
	}
	goto eG
a9:
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = ji + (0 + f0 ^ -1)
	if b2 != 0 {
		goto eH
	}
eI:
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	switch T - 110 {
	case 0:
		goto eJ
	case 1, 2, 3, 5:
		goto ba
	case 4:
		goto eK
	case 6:
		goto eL
	default:
	}
	switch T - 98 {
	case 0:
		U = 8
		goto w
	case 1, 2, 3:
		goto ba
	case 4:
		goto eM
	default:
	}
	if base.B2i32(T == 34)|base.B2i32(T == 47) != 0 {
		goto eN
	}
	if T == 92 {
		U = T
		goto w
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
k:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ja == 0 {
		f = I
		goto F
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b1 = jb + (0 + fV ^ -1)
	if b1 != 0 {
		goto eO
	}
eP:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if je&32 != 0 {
		goto eQ
	}
eR:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f = fZ
	goto F
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	I = b0
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	goto a9
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if iZ != 92 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if i0 != 117 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i1&223 != 68 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if base.B2i32(uint32(dp) < 67)|base.B2i32(uint32((dp-103)&255) < 252)&base.B2i32(71 <= uint32(dp)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 10
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if uint32(bV) <= 64 {
		goto eS
	}
	if uint32(bV) < 71 {
		goto bb
	}
	if uint32((bV-103)&255) < 250 {
		goto a
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 11
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if uint32(bW) <= 64 {
		goto eT
	}
	if uint32(bW) < 71 {
		goto bc
	}
	if uint32((bW-103)&255) < 250 {
		goto a
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12
	m.StepsLeft = c - 1
	fJ = Fn8398(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	fK = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(b)))
	dr = i2 - 7
	ds = fK
	du = fK
	dq = dr
	bX = ds
	dt = du
eU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bX != 16 {
		goto eV
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = i3 + (11 + fN ^ -1)
	if bY != 0 {
		goto eW
	}
eX:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fO + bZ
	fP = dt<<10&1047552 | fJ&1023
	fQ = fP + 65536
	i6 = int32(uint32(fQ)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(i6)
	fR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fR + bZ
	dw = 63
	dx = 128
	i7 = int32(uint32(fQ)>>12)&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(i7)
	fS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fS + bZ
	i8 = int32(uint32(fP)>>6)&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(i8)
	fT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT + bZ
	i9 = fJ&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(i9)
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fU
	ak = fU
	goto E
eY:
	if uint32(bT) < 71 {
		goto ai
	}
	if 6 <= uint32((bT-97)&255) {
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	dn = Fn8398(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(b)))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = iT + (5 + fC ^ -1)
	if bU != 0 {
		goto eZ
	}
e0:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fD + do
	iW = int32(uint32(dn)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(iW)
	fE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fE + do
	fF = 63
	fG = 128
	iX = int32(uint32(dn)>>6)&fF | fG
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(iX)
	fH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH + do
	iY = dn&fF | fG
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(iY)
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fI
	ak = fI
	goto E
e1:
	if uint32(bS) < 71 {
		goto aj
	}
	if 6 <= uint32((bS-97)&255) {
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bT) {
		goto eY
	}
	if 10 <= uint32((bT-48)&255) {
		goto a
	}
	goto ai
e2:
	if uint32(bQ) < 71 {
		goto ak
	}
	if 6 <= uint32((bQ-97)&255) {
		goto a
	}
	goto ak
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(bR) <= 64 {
		goto e3
	}
	if uint32(bR) < 71 {
		goto bd
	}
	if 6 <= uint32((bR-97)&255) {
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bS) {
		goto e1
	}
	if 10 <= uint32((bS-48)&255) {
		goto a
	}
	goto aj
be:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(aj) <= 64 {
		goto e4
	}
	if uint32(aj) < 67 {
		goto bf
	}
	if 2 <= uint32((aj-97)&255) {
		goto a
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bQ) {
		goto e2
	}
	if 10 <= uint32((bQ-48)&255) {
		goto a
	}
	goto ak
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(bP) <= 64 {
		goto e5
	}
	if uint32(bP) < 71 {
		goto x
	}
	if 6 <= uint32((bP-97)&255) {
		goto a
	}
	goto x
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	fu = Fn8398(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = iN + (5 + fv ^ -1)
	if bN != 0 {
		goto e6
	}
e7:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fw + fx
	iQ = int32(uint32(fu)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(iQ)
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fy + fx
	iR = fu&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(iR)
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fz
	ak = fz
	goto E
e8:
	if uint32(bK) < 71 {
		goto al
	}
	if 6 <= uint32((bK-97)&255) {
		goto a
	}
	goto al
e9:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if uint32(bL) <= 64 {
		goto fa
	}
	if uint32(bL) < 71 {
		goto bg
	}
	if 6 <= uint32((bL-97)&255) {
		goto a
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	iJ = Fn8398(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	iK = *(*int32)(unsafe.Add(a, uint32(b)))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = iK + (5 + fr ^ -1)
	if bM != 0 {
		goto fb
	}
fc:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs + 1
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(iJ)
	ft = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ft
	ak = ft
	goto E
fd:
	if 6 <= uint32((S-97)&255) {
		goto a
	}
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bK) {
		goto e8
	}
	if 10 <= uint32((bK-48)&255) {
		goto a
	}
	goto al
fe:
	if uint32(bH) < 71 {
		goto A
	}
	if 6 <= uint32((bH-97)&255) {
		goto a
	}
	goto A
ff:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(ai) <= 64 {
		goto fg
	}
	if uint32(ai) < 71 {
		goto A
	}
	if 6 <= uint32((ai-97)&255) {
		goto a
	}
	goto A
fh:
	if 70 < uint32(S) {
		goto fd
	}
	if uint32(S) < 65 {
		goto a
	}
	goto x
br:
	bI = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 48 <= uint32((iH+112)&255) {
		I = bI
		goto k
	}
	bJ = bI
	goto ar
fi:
	if dj&-32 != -96 {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(x) <= 68 {
		goto fk
	}
	if uint32(x) <= 99 {
		goto fl
	}
	if x == 100 {
		goto be
	}
	if uint32(x) < 103 {
		goto M
	}
	goto a
bs:
	bG = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	iG = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iG {
		I = bG
		goto k
	}
	bJ = bG
	goto ar
fm:
	if -96 <= dj {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fn:
	dl = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	iF = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iF {
		I = dl
		goto k
	}
	dm = dl
	goto as
aq:
	b0 = f + 1
	goto P
fo:
	if 194 <= uint32(r) {
		goto fn
	}
	goto aq
fp:
	dk = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if iE == 117 {
		goto fj
	}
	goto a9
bp:
	if uint32(r) <= 91 {
		goto fq
	}
	if r == 92 {
		goto fp
	}
	if base.I32_extend8_s(r) < 0 {
		goto fo
	}
fr:
	dm = f
	goto as
fq:
	if r != 34 {
		goto fr
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	fo = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = fo + (fn + fp ^ -1)
	if bE != 0 {
		goto fs
	}
ft:
	l = 263
	goto e
fs:
	if bE != 0 {
		goto fu
	}
fv:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iC + bE
	goto ft
fu:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iB, fp, bE)
	goto fv
bq:
	t = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	dj = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if r == 224 {
		goto fi
	}
	if r == 237 {
		goto fm
	}
	if -64 <= dj {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fk:
	if uint32(x) <= 57 {
		goto fw
	}
	if uint32(x) < 65 {
		goto a
	}
	if x != 68 {
		goto M
	}
	goto be
fw:
	if uint32(x) < 48 {
		goto a
	}
	if x != 48 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 57 < uint32(S) {
		goto fh
	}
	if uint32(S) < 48 {
		goto a
	}
	if S == 48 {
		goto ff
	}
	if 56 <= uint32(S) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bH) {
		goto fe
	}
	if 10 <= uint32((bH-48)&255) {
		goto a
	}
	goto A
fl:
	if 230 <= uint32((x-97)&255) {
		goto a
	}
	goto M
fg:
	if uint32(ai) < 48 {
		goto a
	}
	if uint32(ai) < 56 {
		goto e9
	}
	if 58 <= uint32(ai) {
		goto a
	}
	goto A
fa:
	if 10 <= uint32((bL-48)&255) {
		goto a
	}
	goto bg
fb:
	if bM != 0 {
		goto fx
	}
fy:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iM + bM
	goto fc
fx:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iL, fr, bM)
	goto fy
e6:
	if bN != 0 {
		goto fz
	}
fA:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iP + bN
	goto e7
fz:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iO, fv, bN)
	goto fA
e5:
	if 10 <= uint32((bP-48)&255) {
		goto a
	}
	goto x
e4:
	if uint32(aj) < 48 {
		goto a
	}
	if uint32(aj) < 56 {
		goto x
	}
	if 58 <= uint32(aj) {
		goto a
	}
	goto bf
e3:
	if 10 <= uint32((bR-48)&255) {
		goto a
	}
	goto bd
eZ:
	if bU != 0 {
		goto fB
	}
fC:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iV + bU
	goto e0
fB:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iU, fC, bU)
	goto fC
eS:
	if uint32((bV-58)&255) < 246 {
		goto a
	}
	goto bb
eT:
	if uint32((bW-58)&255) < 246 {
		goto a
	}
	goto bc
eV:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	fL = aD - 48
	if uint32(fL&255) <= 9 {
		dv = fL
		goto bh
	}
	if uint32((aD-65)&255) <= 5 {
		goto fD
	}
	if 6 <= uint32((aD-97)&255) {
		goto fE
	}
	fM = aD - 87
fF:
	dv = fM
bh:
	dr = dq - 1
	ds = bX + 4
	du = int32(int64(dv<<(uint(bX)%32)) | int64(dt))
	dq = dr
	bX = ds
	dt = du
	goto eU
fD:
	dv = aD - 55
	goto bh
fE:
	fM = -1
	goto fF
eW:
	if bY != 0 {
		goto fG
	}
fH:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i5 + bY
	goto eX
fG:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, i4, fN, bY)
	goto fH
eO:
	if b1 != 0 {
		goto fI
	}
fJ:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jd + b1
	goto eP
fI:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, jc, fV, b1)
	goto fJ
eQ:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + dy
	jf = 239
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(jf)
	fX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX + dy
	jg = 191
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(jg)
	fY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fY + dy
	jh = 189
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(jh)
	goto eR
eH:
	if b2 != 0 {
		goto fK
	}
fL:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jk + b2
	goto eI
fK:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, jj, f0, b2)
	goto fL
w:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f1 + f2
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(U)
	jm = *(*int32)(unsafe.Add(a, uint32(b)))
	dz = jm + f2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	ak = dz
	goto E
eN:
	U = T
	goto w
eM:
	U = 12
	goto w
eL:
	U = 9
	goto w
eK:
	U = 13
	goto w
eJ:
	U = 10
	goto w
I:
	ky = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+3432)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(n)+3424)) = kz
	J = l
	goto O
bY:
	f5 = 0
	aE = f5
	b3 = f5
	goto aB
bZ:
	b9 = 257
	ca = s
	cb = n
	cc = y
	cd = C
	aM = D
	goto H
b0:
	kA = *(*int64)(unsafe.Add(a, uint32(n)+3432))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(n)+3424))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kB
	gA = b
	gB = -2
	gC = n
	gD = f6
	gE = C
	gF = D
	gG = X
	gH = u
	gI = L
	gJ = Y
	gK = s + 16
	goto aw
bX:
	gt = k - 32
	kd = *(*int32)(unsafe.Add(a, uint32(h)+96))
	m.StepsLeft = c - 1
	ke = m.T0[kd].(func(*base.Module, int32, int32, int32) int32)(m, h, gt, k)
	a = m.M
	c = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto d
	}
	if ke == -1 {
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(k-24)))
	kh = *(*int32)(unsafe.Add(a, uint32(gt)))
	ki = *(*int32)(unsafe.Add(a, uint32(k-28)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ki
	*(*int32)(unsafe.Add(a, uint32(j))) = kh
	dF = kg
	goto R
bW:
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	m.StepsLeft = c - 1
	j8 = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto d
	}
	if j8 == -1 {
		goto h
	}
	ka = *(*int32)(unsafe.Add(a, uint32(h)+96))
	m.StepsLeft = c - 1
	kb = m.T0[ka].(func(*base.Module, int32, int32, int32) int32)(m, h, j, k)
	a = m.M
	c = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto d
	}
	if kb != -1 {
		goto f
	}
	goto h
bV:
	gs = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if gs == 4460 {
		goto ay
	}
	m.StepsLeft = c - 1
	j5 = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto d
	}
	if j5 == -1 {
		goto h
	}
	goto f
bU:
	kH = *(*int64)(unsafe.Add(a, uint32(k-16)))
	j1 = *(*int32)(unsafe.Add(a, uint32(k-8)))
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = j2 - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j1
	*(*int64)(unsafe.Add(a, uint32(j))) = kH
	gr = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if gr == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	j3 = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto d
	}
	if j3 == -1 {
		goto h
	}
	goto f
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+88))
	gn = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if gm <= gn {
		goto fM
	}
	gp = 0
fN:
	if gp != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = gn + 1
	gq = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if gq == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jZ = m.T0[gq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto d
	}
	if jZ == -1 {
		goto h
	}
	goto f
bS:
	gl = k + -64
	jS = *(*int32)(unsafe.Add(a, uint32(k-32)))
	jT = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = c - 1
	jU = m.T0[jT].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, gl, jS, k)
	a = m.M
	c = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto d
	}
	if jU == -1 {
		goto h
	}
	jW = *(*int32)(unsafe.Add(a, uint32(k-56)))
	jX = *(*int32)(unsafe.Add(a, uint32(gl)))
	jY = *(*int32)(unsafe.Add(a, uint32(k-60)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = jY
	*(*int32)(unsafe.Add(a, uint32(j))) = jX
	dF = jW
	goto R
bR:
	jL = *(*int32)(unsafe.Add(a, uint32(h)+108))
	m.StepsLeft = c - 1
	jM = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto d
	}
	if jM == -1 {
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(k-32)))
	jP = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = c - 1
	jQ = m.T0[jP].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, jO, k)
	a = m.M
	c = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto d
	}
	if jQ == -1 {
		goto h
	}
	goto f
bQ:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	gk = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if jI&1&base.B2i32(gk == 4459) != 0 {
		goto ay
	}
	m.StepsLeft = c - 1
	jJ = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto d
	}
	if jJ == -1 {
		goto h
	}
	goto f
bP:
	kG = *(*int64)(unsafe.Add(a, uint32(k-16)))
	jE = *(*int32)(unsafe.Add(a, uint32(k-8)))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = jF - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jE
	*(*int64)(unsafe.Add(a, uint32(j))) = kG
	gj = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if gj == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jG = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto d
	}
	if jG == -1 {
		goto h
	}
	goto f
bO:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+88))
	gg = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if gf <= gg {
		goto fO
	}
	gh = 0
fP:
	if gh != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = gg + 1
	gi = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if gi == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jC = m.T0[gi].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto d
	}
	if jC == -1 {
		goto h
	}
	goto f
bN:
	gc = k - 16
	kE = *(*int64)(unsafe.Add(a, uint32(gc)))
	gd = k - 8
	jA = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jA
	*(*int64)(unsafe.Add(a, uint32(j))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(h)+80))
	jB = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = jB
	*(*int64)(unsafe.Add(a, uint32(ge))) = kF
	cg = al
	ch = b5
	ci = k
	cj = j
	ck = b6
	cl = b7
	cm = dE
	goto G
fO:
	gh = gf
	goto fP
fM:
	gp = gm
	goto fN
ax:
	gz = gy + 10884202
	goto bC
bA:
	gP = b9
	gQ = ce
	gR = cb
	gS = cf
	gT = aM
	gU = 1
	goto am
bt:
	if uint32(co) <= 266 {
		goto fQ
	}
	gY = 2
fR:
	m.StepsLeft = c - 1
	Fn8402(m, gY, cp+3424)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	goto bu
fQ:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(co)+uint32(_consts[61]))))
	gY = ks
	goto fR
bw:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ku)+uint32(_consts[55]))))
	m.StepsLeft = c - 1
	Fn8402(m, kv, dJ)
	a = m.M
	c = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto d
	}
	dJ = dJ - 16
	cq = cq - 1
	goto bv
bx:
	m.StepsLeft = c - 1
	Fn10608(m, cn)
	a = m.M
	c = m.StepsLeft
	goto by
}
