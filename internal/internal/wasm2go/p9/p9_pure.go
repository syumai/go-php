package p9

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p3"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32, l1 int32) float64 {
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
	ma = *(*float64)(unsafe.Add(a, uint32(8581408-q<<3)))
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
	bi = 8581648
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
	bh = 8581600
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
	bl = Fn93(m, cY)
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
	kN = Fn94(m, p, 10, kM-48)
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
	fz = Fn94(m, fx, 10, j2-48)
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
	kW = Fn95(m, c+56, c+88, c+92)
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
	dy = Fn100(m, kW, dx+1)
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
	dz = Fn96(m, hc)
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
	k5 = Fn97(m, by, 1-aR)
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
	la = Fn108(m, k9)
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
	c2 = Fn93(m, j5)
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
	T = Fn95(m, c+56, c+84, c+80)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fJ = Fn96(m, 1)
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
	fR = Fn97(m, fJ, bm)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kc = Fn98(m, fR, T)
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
	d = Fn101(m, h, i)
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
	bt = Fn100(m, d, 1)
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
	Fn6156(m, T)
	a = m.M
	b = m.StepsLeft
	goto af
de:
	m.StepsLeft = b - 1
	kf = Fn100(m, da, fQ)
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
	kh = Fn97(m, c2, bn)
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
	kj = Fn100(m, db, fU)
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
	kl = Fn100(m, c9, fV)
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
	ag = Fn108(m, aP)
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
	ah = Fn108(m, aQ)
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
	Fn6156(m, h)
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
	Fn6156(m, i)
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
	Fn6156(m, e)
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
	Fn6156(m, v)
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
	Fn6156(m, h)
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
	Fn6156(m, i)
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
	Fn6156(m, e)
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
	Fn6156(m, p)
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
	Fn6156(m, j)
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
	kU = Fn96(m, g6)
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
	k3 = Fn97(m, dz, aR-1)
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
	lb = Fn100(m, bA, hh)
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
	ld = Fn100(m, aj, hi)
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
	lj = Fn102(m, t, k)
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
	w = Fn94(m, t, 10, 0)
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
	lr = Fn102(m, w, k)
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
	z = Fn94(m, y, 10, 0)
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
	x = Fn94(m, U, 10, 0)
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
	lC = Fn102(m, x, k)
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
	lN = Fn102(m, z, k)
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
	Fn6156(m, A)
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
	Fn6156(m, k)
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
	Fn6156(m, al)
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
	Fn6156(m, an)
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
	Fn6156(m, ak)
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
	Fn6156(m, V)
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
	Fn6156(m, am)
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
func Fn400(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h2, c, v, h3, h4, h5, h6, bL, h7, h8, h9, ia, bM, ib, dE int32
	var dF, ic, dG, ai, id, dH, aL, w, ie, ig, ih, ii, ij, ik, il, bN int32
	var im, in, io, ip, dI, iq, aM, ir, aN, is, dJ, aO, it, bO, I, dK int32
	var dL, dM, dN, bP, dO, dP, dQ, bQ, dR, dS, iu, aj, bR, ak, iv, al int32
	var iw, ix, dT, iy, dU, dV, dW, iz, t, iA, dX, iB, iC, dY, iD, iE int32
	var dZ, d0, d1, iF, bS, iG, d2, iH, iI, d3, iJ, x, iK, aP, iL, aQ int32
	var iM, aR, iN, bT, J, d4, d5, d6, d7, bU, d8, d9, ea, bV, eb, ec int32
	var iO, am, ed, iP, ee, iQ, bW, bX, bY, iR, aS, bZ, iS, iT, e, iU int32
	var ef, b0, iV, iW, b1, iX, iY, eg, iZ, i0, i1, i2, i3, i4, i5, i6 int32
	var b2, i7, eh, i8, i9, ja, jb, jc, ei, ej, jd, je, jf, ek, b3, el int32
	var b4, b5, aT, b6, l, an, D, aU, j, k, K, b7, L, E, jg, jh int32
	var ji, b8, jj, em, b9, jk, ca, en, eo, cb, cc, cd, aV, ep, ce, cf int32
	var N, f, jl, jm, jn, jo, jp, jq, aW, jr, aX, js, eq, aY, jt, cg int32
	var O, er, es, et, eu, ch, ev, ew, ex, ci, ey, ez, ju, ao, eA, jv int32
	var jw, jx, jy, eB, eC, eD, jz, aZ, eE, cj, jA, jB, jC, jD, jE, P int32
	var F, eF, jF, jG, jH, a0, jI, a1, jJ, a2, jK, ck, Q, eG, eH, eI int32
	var eJ, cl, eK, eL, eM, cm, eN, eO, jL, ap, R, eP, jM, eQ, jN, jO int32
	var jP, cn, eR, eS, jQ, a3, jR, a4, jS, eT, a5, jT, co, S, eU, eV int32
	var eW, eX, cp, eY, eZ, e0, cq, e1, e2, jU, aq, T, jV, e3, jW, jX int32
	var jY, e4, cr, e5, e6, e7, cs, jZ, j0, j1, j2, j3, e8, j4, a6, j5 int32
	var j6, j7, j8, a7, ct, cu, cv, e9, fa, h, j9, a8, ka, kb, cw, fb int32
	var fc, fd, fe, kc, ff, kd, U, ke, fg, cx, fh, cy, ar, as, cz, kf int32
	var kg, fi, fj, fk, a9, ba, kh, ki, kj, kk, kl, km, n, kn, fl, fm int32
	var ko, bb, kp, bc, kq, fn, bd, kr, cA, V, fo, fp, fq, fr, cB, fs int32
	var ft, fu, cC, fv, fw, ks, at, fx, kt, ku, kv, kw, fy, cD, fz, cE int32
	var au, av, cF, kx, ky, fA, fB, fC, be, bf, kz, kA, kB, fD, kC, kD int32
	var kE, q, kF, fE, fF, kG, bg, kH, bh, kI, fG, bi, kJ, cG, W, fH int32
	var fI, fJ, fK, cH, fL, fM, fN, cI, fO, fP, kK, aw, fQ, kL, kM, kN int32
	var kO, kP, y, kQ, cJ, kR, kS, kT, fR, fS, fT, X, Y, fU, bj, kU int32
	var cK, cL, kV, kW, fV, kX, kY, cM, bk, fW, fX, kZ, k0, k1, k2, k3 int32
	var k4, bl, fY, fZ, k5, k6, k7, cN, f0, k8, k9, la, lb, lc, f1, f2 int32
	var ld, le, lf, lg, lh, li, f3, lj, lk, f4, cO, f5, cP, ax, ay, cQ int32
	var ll, lm, f6, f7, f8, bm, bn, ln, lo, lp, lq, lr, ls, lt, lu, lv int32
	var f9, lw, ga, lx, ly, lz, gb, lA, lB, cR, lC, gc, lD, lE, gd, az int32
	var ge, lF, lG, lH, d, gf, gg, lI, G, bo, gh, gi, gj, gk, gl, bp int32
	var gm, gn, cS, gp, gq, lJ, lK, gr, lL, lM, lN, lO, lP, lQ, gs, gt int32
	var lR, lS, lT, lU, gu, gv, lV, gw, lW, lX, gx, lY, lZ, gy, l2, aA int32
	var cT, cU, aB, Z, gz, gA, l3, l4, l5, cV, l6, H, cW, gB, l7, aC int32
	var l8, gC, gD, bq, br, l9, ma, mb, mc, aa, gE, gF, gG, md, me, cX int32
	var gH, mf, gI, mg, mh, gJ, gK, gL, gM, mi, mj, aD, gN, mk, ml, gO int32
	var mm, cY, gP, gQ, cZ, c0, gR, gS, mn, o, mo, bs, mp, bt, mq, gT int32
	var bu, mr, c1, ab, gU, gV, gW, gX, c2, gY, gZ, g0, c3, g1, g2, ms int32
	var aE, g3, mt, mu, bv, mv, bw, mw, g4, bx, mx, c4, ac, g5, g6, g7 int32
	var g8, c5, g9, ha, hb, c6, hc, hd, my, aF, c7, mz, he, mA, mB, u int32
	var r, by, mC, bz, mD, bA, mE, hf, bB, mF, c8, ad, hg, hh, hi, hj int32
	var c9, hk, hl, hm, da, hn, ho, mG, aG, db, hp, mH, mI, g, i, mJ int32
	var mK, bC, mL, bD, mM, hq, bE, mN, dc, ae, hr, hs, ht, hu, dd, hv int32
	var hw, hx, de, hy, hz, mO, aH, hA, hB, mP, mQ, mR, mS, mT, z, mU int32
	var hC, mV, mW, hD, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, hE, nb, bF, nc, nd, ne, nf, bG, hF, hG, ng, bH, nh, df int32
	var ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, aI, nv, nw int32
	var nx, dg, ny, hH, hI, nz, nA, nB, bI, nC, nD, nE, nF, nG, nH, nI int32
	var nJ, nK, bJ, nL, dh, nM, di, nN, dj, nO, dk, af, hJ, hK, hL, hM int32
	var dl, hN, hO, hP, dm, hQ, hR, nP, aJ, ag, aK, nQ, hS, nR, nS, nT int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var nU, nV, nW, nX, A, B, C, hT, nY, nZ, n0, n1, n2, n3, n4, hU int32
	var n5, hV, n6, hW, n7, n8, hX, hY int32
	var ah, hZ, n9, oa, ob, oc, od, oe, h0, of, s, og, h1, bK, oh, oi int64
	var oj, ok, dD, ol int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = in, iB, iH, iX, lg, lj, lx, lD, lG, lY, mb, mg, mi, mQ, mS, mX
	_, _, _, _, _, _, _, _, _, _, _, _, _ = mZ, m2, m4, ni, nk, nq, ns, nC, nE, nH, nJ, nV, nY
	p = 0
	h2 = m.G0
	c = h2 - 10784
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = p
	v = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = p
	h3 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if h3 == 1 {
		goto ar
	}
	m.StepsLeft = b - 1
	h5 = Fn124(m, 8425531, 16)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bL = h5
as:
	h7 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if h7 == 1 {
		goto at
	}
	m.StepsLeft = b - 1
	h9 = Fn124(m, 8413076, 24)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bM = h9
au:
	ib = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if ib != 0 {
		goto av
	}
	dE = 11257108
aw:
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ic != 0 {
		goto ax
	}
	dG = 11257388
ay:
	ai = *(*int32)(unsafe.Add(a, uint32(dG)))
	id = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if id != 0 {
		goto az
	}
	dH = 300
aA:
	aL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	w = Fn388(m)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	ih = m.T0[ig].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, _consts[13]))
	ik = *(*int32)(unsafe.Add(a, _consts[14]))
	il = *(*int32)(unsafe.Add(a, _consts[15]))
	if aL <= 0 {
		goto K
	}
	bN = *(*int32)(unsafe.Add(a, _consts[16]))
	if bN <= aL {
		goto K
	}
	if v&1 != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bN
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8422339, c+16)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
b:
	m.G0 = c + 10784
	m.StepsLeft = b
	return
ar:
	h4 = *(*int32)(unsafe.Add(a, _consts[17]))
	bL = h4
	goto as
a:
	m.StepsLeft = b
	return
at:
	h8 = *(*int32)(unsafe.Add(a, _consts[18]))
	bM = h8
	goto au
av:
	dE = 11249172
	goto aw
ax:
	dG = 11249148
	goto ay
az:
	dH = 436
	goto aA
K:
	m.StepsLeft = b - 1
	dI = Fn6152(m, l0, 8391302)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto aC
	}
	if l0&3 == 0 {
		I = l0
		goto e
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if iq == 0 {
		goto aD
	}
	aM = l0 + 1
	if aM&3 == 0 {
		I = aM
		goto e
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ir == 0 {
		aj = aM
		goto f
	}
	aN = l0 + 2
	if aN&3 == 0 {
		I = aN
		goto e
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if is == 0 {
		aj = aN
		goto f
	}
	dJ = 3
	aO = l0 + dJ
	if aO&dJ == 0 {
		I = aO
		goto e
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if it == 0 {
		aj = aO
		goto f
	}
	bO = l0 + 4
	if bO&3 != 0 {
		aj = bO
		goto f
	}
	I = bO
e:
	dK = I - 5
	dL = I - 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = 4
	dN = dK + dM
	bP = dL + dM
	dO = *(*int32)(unsafe.Add(a, uint32(bP)))
	dP = -2139062144
	if (16843008-dO|dO)&dP == dP {
		dK = dN
		dL = bP
		goto aE
	}
	dQ = dN
	bQ = bP
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = 1
	dS = dQ + dR
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if iu != 0 {
		dQ = dS
		bQ = bQ + dR
		goto aF
	}
	aj = dS
f:
	bR = aj - l0
aG:
	m.StepsLeft = b - 1
	ak = Fn4620(m, l0, bR)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	al = ak
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) < uint32(ak+bR) {
		goto aI
	}
	m.StepsLeft = b - 1
	dT = Fn6152(m, ak, 8391302)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4610(m, ak)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if dT == 0 {
		goto aJ
	}
	dU = l0 + (dT - ak)
aK:
	dV = 61
	m.StepsLeft = b - 1
	dW = Fn6136(m, dU, dV)
	a = m.M
	b = m.StepsLeft
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if iz == dV {
		goto aL
	}
	t = 0
aM:
	if t != 0 {
		goto aN
	}
aJ:
	if v&1 != 0 {
		goto aO
	}
	dY = 0
	m.StepsLeft = b - 1
	Fn5906(m, dY, 2, 8516638, dY)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto b
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	im = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	in = Fn2795(m, im, 0, 8422339, c)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto b
aN:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if iE == 34 {
		goto aP
	}
	x = t + 1
	if x&3 == 0 {
		J = x
		goto g
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if iK == 0 {
		goto aQ
	}
	aP = t + 2
	if aP&3 == 0 {
		J = aP
		goto g
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if iL == 0 {
		am = aP
		goto h
	}
	hX = 3
	aQ = t + hX
	if aQ&hX == 0 {
		J = aQ
		goto g
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if iM == 0 {
		am = aQ
		goto h
	}
	aR = t + 4
	if aR&3 == 0 {
		J = aR
		goto g
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if iN == 0 {
		am = aR
		goto h
	}
	bT = t + 5
	if bT&3 != 0 {
		am = bT
		goto h
	}
	J = bT
g:
	d4 = J - 5
	d5 = J - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 4
	d7 = d4 + d6
	bU = d5 + d6
	d8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	d9 = -2139062144
	if (16843008-d8|d8)&d9 == d9 {
		d4 = d7
		d5 = bU
		goto aR
	}
	ea = d7
	bV = bU
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = 1
	ec = ea + eb
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if iO != 0 {
		ea = ec
		bV = bV + eb
		goto aS
	}
	am = ec
h:
	ed = am - x
aT:
	m.StepsLeft = b - 1
	iP = Fn6139(m, x, 8550228)
	a = m.M
	b = m.StepsLeft
	ee = iP + x
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if iQ != 0 {
		goto aU
	}
	bW = 0
aV:
	if bW == 0 {
		aS = ed
		bZ = x
		goto aW
	}
	bX = x
	bY = bW
aX:
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(iR)
	aS = bY - bX
	bZ = bX
aW:
	if 5117 <= uint32(aS) {
		goto aY
	}
	m.StepsLeft = b - 1
	e = Fn4618(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	ef = 5114
	if uint32(aS) <= uint32(ef) {
		goto aZ
	}
	b0 = aS
a0:
	m.StepsLeft = b - 1
	iV = Fn4618(m, 1, b0+7)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b0 + 6
	*(*int32)(unsafe.Add(a, uint32(e))) = iV
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = bZ
	b1 = e + 16
	m.StepsLeft = b - 1
	iX = Fn4526(m, b1, 8427441, c+432)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = bZ
	eg = e + 20
	m.StepsLeft = b - 1
	iZ = Fn4526(m, eg, 8427440, c+416)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = iZ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i1
	i2 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	i3 = m.T0[i2].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 != 0 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
a2:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b2
	m.StepsLeft = b - 1
	Fn4429(m, 11257152, 8, b2, b2)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eh = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4429(m, eh, 8, 101, 0)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = eh
	ja = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ja != 7 {
		goto a3
	}
a4:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(ei)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = 102
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = ei
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = 0
	ej = *(*int32)(unsafe.Add(a, _consts[27]))
	if ej != 0 {
		goto a5
	}
a6:
	ek = 0
	b3 = base.B2i32(ih != ek) & base.B2i32(w != ek)
	if b3 != 0 {
		goto a7
	}
	el = 103
a8:
	if b3 != 0 {
		goto a9
	}
	b4 = 104
ba:
	if b3 != 0 {
		goto bb
	}
	b5 = 105
bc:
	if bM < 0 {
		goto bd
	}
	aT = bM
be:
	b6 = 0
	l = p
	an = b6
	D = b6
	aU = b6
	j = p
	k = p
	K = bL
	b7 = aT
	L = p
	E = p
	ah = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jg == 0 {
		goto bf
	}
bg:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = b8
	m.StepsLeft = b - 1
	Fn87(m, c+5632)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	hZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = hZ
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = hZ
	em = *(*int32)(unsafe.Add(a, uint32(b1)))
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b9 = Fn407(m, e)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if b9 == 0 {
		A = l
		B = j
		C = k
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if base.B2i32(ca == 0)|base.B2i32(ca != en) != 0 {
		ce = ca
		cf = en
		goto M
	}
	eo = 1
	cb = b9 + eo
	cc = em + eo
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if aV == 0 {
		ce = aV
		cf = cd
		goto M
	}
	ep = 1
	if aV == cd {
		cb = cb + ep
		cc = cc + ep
		goto bi
	}
	ce = aV
	cf = cd
M:
	if ce-cf != 0 {
		goto bh
	}
	N = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = Fn407(m, e)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if f == 0 {
		goto O
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jm == 0 {
		goto O
	}
	jn = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	jo = m.T0[jn].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if jo != 0 {
		goto bj
	}
bk:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(eB == 32)|base.B2i32(4294967290 < uint32(eB-14)) != 0 {
		goto P
	}
	eC = 58
	m.StepsLeft = b - 1
	eD = Fn6136(m, f, eC)
	a = m.M
	b = m.StepsLeft
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if jz == eC {
		goto bl
	}
	aZ = 0
bm:
	if aZ == 0 {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	cj = 0
	if base.B2i32(eE == cj)|base.B2i32(N == cj) == cj {
		goto bn
	}
bo:
	jE = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(jE)
	P = aZ
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = P + 1
	eF = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(eF == 32)|base.B2i32(4294967290 < uint32(eF-14)) != 0 {
		P = F
		goto bp
	}
	m.StepsLeft = b - 1
	jF = Fn4619(m, f)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if F&3 == 0 {
		Q = F
		goto i
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if jH == 0 {
		goto bq
	}
	a0 = P + 2
	if a0&3 == 0 {
		Q = a0
		goto i
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if jI == 0 {
		ap = a0
		goto j
	}
	hY = 3
	a1 = P + hY
	if a1&hY == 0 {
		Q = a1
		goto i
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if jJ == 0 {
		ap = a1
		goto j
	}
	a2 = P + 4
	if a2&3 == 0 {
		Q = a2
		goto i
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if jK == 0 {
		ap = a2
		goto j
	}
	ck = P + 5
	if ck&3 != 0 {
		ap = ck
		goto j
	}
	Q = ck
i:
	eG = Q - 5
	eH = Q - 4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 4
	eJ = eG + eI
	cl = eH + eI
	eK = *(*int32)(unsafe.Add(a, uint32(cl)))
	eL = -2139062144
	if (16843008-eK|eK)&eL == eL {
		eG = eJ
		eH = cl
		goto br
	}
	eM = eJ
	cm = cl
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 1
	eO = eM + eN
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if jL != 0 {
		eM = eO
		cm = cm + eN
		goto bs
	}
	ap = eO
j:
	R = ap - F
bt:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if eP != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn4638(m, c+5664, R)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	cn = jP
	eR = jO
bw:
	if R != 0 {
		goto bx
	}
by:
	e5 = jF
	e6 = R + cn
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = e6
	N = e5
	goto N
aC:
	dU = dI
	goto aK
aD:
	bR = 0
	goto aG
aI:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ix)
	al = al + 1
	goto aH
aL:
	t = dW
	goto aM
aO:
	iA = *(*int32)(unsafe.Add(a, _consts[19]))
	dX = 0
	m.StepsLeft = b - 1
	iB = Fn2795(m, iA, dX, 8516638, dX)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto b
aP:
	dZ = t + 2
	d0 = 34
	m.StepsLeft = b - 1
	d1 = Fn6136(m, dZ, d0)
	a = m.M
	b = m.StepsLeft
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if iF == d0 {
		goto bA
	}
	bS = 0
bB:
	if bS != 0 {
		bX = dZ
		bY = bS
		goto aX
	}
	if v&1 != 0 {
		goto bC
	}
	d3 = 0
	m.StepsLeft = b - 1
	Fn5906(m, d3, 2, 8516688, d3)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto b
bA:
	bS = d1
	goto bB
bC:
	iG = *(*int32)(unsafe.Add(a, _consts[19]))
	d2 = 0
	m.StepsLeft = b - 1
	iH = Fn2795(m, iG, d2, 8516688, d2)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto b
aQ:
	ed = 0
	goto aT
aU:
	bW = ee
	goto aV
aY:
	iS = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[iS].(func(*base.Module, int32, int32, int32))(m, 2, 8516738, 0)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto b
aZ:
	b0 = ef
	goto a0
a1:
	i5 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	m.T0[i5].(func(*base.Module, int32, int32))(m, e+32, e+36)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	jb = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 775
	*(*int32)(unsafe.Add(a, _consts[34])) = jb
	goto a4
c:
	hT = *(*int32)(unsafe.Add(a, _consts[27]))
	if hT != 0 {
		goto bD
	}
bE:
	if A != 0 {
		goto bF
	}
bG:
	if C != 0 {
		goto bH
	}
bI:
	if B != 0 {
		goto bJ
	}
bK:
	m.StepsLeft = b - 1
	Fn4476(m, 11257152)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn87(m, c+5632)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if hU != 0 {
		goto bL
	}
bM:
	hV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if hV != 0 {
		goto bN
	}
bO:
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if hW != 0 {
		goto bP
	}
Q:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	goto b
a5:
	jd = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = jd
	m.StepsLeft = b - 1
	je = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, 0, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je == -1 {
		A = p
		B = p
		C = p
		goto c
	}
	goto a6
a7:
	el = ij
	goto a8
a9:
	b4 = ik
	goto ba
bb:
	b5 = il
	goto bc
bd:
	aT = bL + ai
	goto be
bQ:
	if v&1 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8556909, c+48)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	A = l
	B = j
	C = k
	goto c
bf:
	m.StepsLeft = b - 1
	jh = Fn406(m, e)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if jh == 0 {
		A = l
		B = j
		C = k
		goto c
	}
	goto bg
bS:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	cs = 0
	if base.B2i32(e7 == cs)|base.B2i32(N == cs) == cs {
		goto bT
	}
bU:
	n9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = ob
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = j3
	e8 = c + 384
	m.StepsLeft = b - 1
	j4 = Fn90(m, e8, 0)
	a = m.M
	b = m.StepsLeft
	a6 = j4
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 0 {
		a7 = 0
		goto R
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	j6 = Fn6133(m, j5, 8452249)
	a = m.M
	b = m.StepsLeft
	if j6 == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	j8 = Fn91(m, e8, 0)
	a = m.M
	b = m.StepsLeft
	a6 = j8
	goto bV
O:
	goto bS
bj:
	if f&3 == 0 {
		O = f
		goto k
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jq == 0 {
		goto bX
	}
	aW = f + 1
	if aW&3 == 0 {
		O = aW
		goto k
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if jr == 0 {
		ao = aW
		goto l
	}
	aX = f + 2
	if aX&3 == 0 {
		O = aX
		goto k
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if js == 0 {
		ao = aX
		goto l
	}
	eq = 3
	aY = f + eq
	if aY&eq == 0 {
		O = aY
		goto k
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if jt == 0 {
		ao = aY
		goto l
	}
	cg = f + 4
	if cg&3 != 0 {
		ao = cg
		goto l
	}
	O = cg
k:
	er = O - 5
	es = O - 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = 4
	eu = er + et
	ch = es + et
	ev = *(*int32)(unsafe.Add(a, uint32(ch)))
	ew = -2139062144
	if (16843008-ev|ev)&ew == ew {
		er = eu
		es = ch
		goto bY
	}
	ex = eu
	ci = ch
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = 1
	ez = ex + ey
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if ju != 0 {
		ex = ez
		ci = ci + ey
		goto bZ
	}
	ao = ez
l:
	eA = ao - f
b0:
	jv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	jx = Fn386(m, f, eA, jv, jw)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = jx
	goto bk
bX:
	eA = 0
	goto b0
P:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if eS == 0 {
		goto N
	}
	if f&3 == 0 {
		S = f
		goto m
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jQ == 0 {
		goto b1
	}
	a3 = f + 1
	if a3&3 == 0 {
		S = a3
		goto m
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if jR == 0 {
		aq = a3
		goto n
	}
	a4 = f + 2
	if a4&3 == 0 {
		S = a4
		goto m
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if jS == 0 {
		aq = a4
		goto n
	}
	eT = 3
	a5 = f + eT
	if a5&eT == 0 {
		S = a5
		goto m
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if jT == 0 {
		aq = a5
		goto n
	}
	co = f + 4
	if co&3 != 0 {
		aq = co
		goto n
	}
	S = co
m:
	eU = S - 5
	eV = S - 4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = 4
	eX = eU + eW
	cp = eV + eW
	eY = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = -2139062144
	if (16843008-eY|eY)&eZ == eZ {
		eU = eX
		eV = cp
		goto b2
	}
	e0 = eX
	cq = cp
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 1
	e2 = e0 + e1
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jU != 0 {
		e0 = e2
		cq = cq + e1
		goto b3
	}
	aq = e2
n:
	T = aq - f
b4:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if uint32(jV-e3) <= uint32(T) {
		goto b5
	}
	e4 = eS
	cr = e3
b6:
	if T != 0 {
		goto b7
	}
b8:
	e5 = N
	e6 = T + cr
	goto bz
bl:
	aZ = eD
	goto bm
bn:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(eE+jA))) = uint8(jB)
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = N
	jC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = jC
	m.StepsLeft = b - 1
	Fn85(m, c+5632, c+456)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	goto bo
bq:
	R = 0
	goto bt
bu:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if uint32(R) < uint32(jM-eQ) {
		cn = eQ
		eR = eP
		goto bw
	}
	goto bv
bx:
	base.MemoryCopy(m, cn+eR, F, R)
	goto by
b1:
	T = 0
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn4638(m, c+5664, T)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	e4 = jY
	cr = jX
	goto b6
b7:
	base.MemoryCopy(m, e4+cr, f, T)
	goto b8
bT:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e7+jZ))) = uint8(j0)
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = N
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = j1
	m.StepsLeft = b - 1
	Fn85(m, c+5632, c+456)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto bU
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = a7
	if a7 == 0 {
		goto L
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = ct
	if ct < b7 {
		goto ca
	}
	goto bQ
R:
	goto b9
bW:
	j7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = j7
	goto R
ca:
	cu = a7
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if base.B2i32(cv == 32)|base.B2i32(4294967290 < uint32(base.I32_extend8_s(cv)-14)) != 0 {
		goto cc
	}
	fa = cv
	h = 0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fa&255 == 0 {
		goto S
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	a8 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, j9, c+492, 59)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = a8
	if a8 == 0 {
		goto S
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c)+492))
	cw = kb
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	if base.B2i32(fb != 32)&base.B2i32(uint32(fb-14) < 4294967291) == 0 {
		goto cf
	}
	fd = 61
	m.StepsLeft = b - 1
	fe = Fn6136(m, a8, fd)
	a = m.M
	b = m.StepsLeft
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if kc == fd {
		goto cg
	}
	ff = 0
ch:
	if ff == 0 {
		cJ = h
		goto T
	}
	kd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	U = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, kd, c+480, 61)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	fg = 8487576
	cx = 0
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fh == cx {
		a9 = fg
		ba = cx
		goto D
	}
	cy = U + 1
	ar = fg
	as = fh
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cz == 0 {
		goto cj
	}
	if as == cz {
		goto U
	}
	m.StepsLeft = b - 1
	kf = Fn6049(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kg = Fn6049(m, cz)
	a = m.M
	b = m.StepsLeft
	if kf == kg {
		goto U
	}
	a9 = ar
	ba = as
D:
	m.StepsLeft = b - 1
	kh = Fn6049(m, ba)
	a = m.M
	b = m.StepsLeft
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	m.StepsLeft = b - 1
	kj = Fn6049(m, ki)
	a = m.M
	b = m.StepsLeft
	if kh-kj == 0 {
		goto ck
	}
	fy = 8486586
	cD = 0
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fz == cD {
		be = fy
		bf = cD
		goto E
	}
	cE = U + 1
	au = fy
	av = fz
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cF == 0 {
		goto cm
	}
	if av == cF {
		goto V
	}
	m.StepsLeft = b - 1
	kx = Fn6049(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ky = Fn6049(m, cF)
	a = m.M
	b = m.StepsLeft
	if kx == ky {
		goto V
	}
	be = au
	bf = av
E:
	m.StepsLeft = b - 1
	kz = Fn6049(m, bf)
	a = m.M
	b = m.StepsLeft
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	m.StepsLeft = b - 1
	kB = Fn6049(m, kA)
	a = m.M
	b = m.StepsLeft
	if kz-kB != 0 {
		y = h
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if fD != 0 {
		goto cn
	}
co:
	kD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+480))
	m.StepsLeft = b - 1
	q = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, kD, kE)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = q
	fE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fF = 0
	if base.B2i32(fE == fF)|base.B2i32(w == fF) != 0 {
		y = h
		goto d
	}
	if q&3 == 0 {
		W = q
		goto o
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if kG == 0 {
		goto cp
	}
	bg = q + 1
	if bg&3 == 0 {
		W = bg
		goto o
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if kH == 0 {
		aw = bg
		goto p
	}
	bh = q + 2
	if bh&3 == 0 {
		W = bh
		goto o
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if kI == 0 {
		aw = bh
		goto p
	}
	fG = 3
	bi = q + fG
	if bi&fG == 0 {
		W = bi
		goto o
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if kJ == 0 {
		aw = bi
		goto p
	}
	cG = q + 4
	if cG&3 != 0 {
		aw = cG
		goto p
	}
	W = cG
o:
	fH = W - 5
	fI = W - 4
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = 4
	fK = fH + fJ
	cH = fI + fJ
	fL = *(*int32)(unsafe.Add(a, uint32(cH)))
	fM = -2139062144
	if (16843008-fL|fL)&fM == fM {
		fH = fK
		fI = cH
		goto cq
	}
	fN = fK
	cI = cH
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 1
	fP = fN + fO
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if kK != 0 {
		fN = fP
		cI = cI + fO
		goto cr
	}
	aw = fP
p:
	fQ = aw - q
cs:
	m.StepsLeft = b - 1
	kL = Fn387(m, c+5664, c+456, q, fQ, w, fE)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL == -1 {
		y = h
		goto d
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn4610(m, kN)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = kP
	y = h
d:
	if U == 0 {
		cJ = y
		goto T
	}
	m.StepsLeft = b - 1
	Fn4610(m, U)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	cJ = y
T:
	m.StepsLeft = b - 1
	Fn4610(m, a8)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)+492))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(kS))))
	fa = kT
	h = cJ
	goto cd
cc:
	e9 = cu + 1
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = e9
	cu = e9
	goto cb
ct:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+488))
	fS = 0
	if fR|base.B2i32(h == fS) == fS {
		goto cu
	}
	lv = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if lv != 1 {
		goto cv
	}
	if 0 < K {
		cR = aU
		goto F
	}
	f9 = 1
	if K != 0 {
		cR = f9
		goto F
	}
	if v&1 != 0 {
		goto cw
	}
	gb = 0
	m.StepsLeft = b - 1
	Fn5906(m, gb, 2, 8508843, gb)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if h|lB == 0 {
		goto W
	}
cx:
	gd = f9
	az = -1
cy:
	if h == 0 {
		goto cz
	}
	d = h
	gf = L
cA:
	if gd == 0 {
		goto cB
	}
cC:
	cS = 0
cD:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = gp
	if cS == gp {
		goto G
	}
	gq = *(*int32)(unsafe.Add(a, _consts[27]))
	if gq == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = d
	of = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint32(of)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = c + 488
	m.StepsLeft = b - 1
	lJ = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, 2, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if lJ != -1 {
		goto G
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = gr
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn4610(m, lM)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	dn = l
	do = D
	dp = gr
	dq = j
	dr = k
	ds = az
	dt = E
X:
	du = an
	dv = dn
	dw = do
	dx = dp
	dy = dq
	dz = dr
	dA = ds
	dB = gf
	dC = dt
	dD = ah
Y:
	l = dv
	an = du
	D = dw
	aU = dx
	j = dy
	k = dz
	K = dA
	b7 = b7 - 1
	L = dB
	E = dC
	ah = dD
	goto L
S:
	goto ct
cf:
	fc = cw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = fc
	cw = fc
	goto ce
cg:
	ff = fe
	goto ch
cE:
	a9 = fj
	ba = cx
	goto D
cj:
	a9 = ar
	ba = as
	goto D
U:
	fi = 1
	fj = ar + fi
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if fk != 0 {
		cy = cy + fi
		ar = fj
		as = fk
		goto ci
	}
	goto cE
ck:
	if h != 0 {
		goto cF
	}
cG:
	kl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	km = *(*int32)(unsafe.Add(a, uint32(c)+480))
	m.StepsLeft = b - 1
	n = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, kl, km)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fm = 0
	if base.B2i32(fl == fm)|base.B2i32(w == fm) != 0 {
		y = n
		goto d
	}
	if n&3 == 0 {
		V = n
		goto q
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ko == 0 {
		goto cH
	}
	bb = n + 1
	if bb&3 == 0 {
		V = bb
		goto q
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if kp == 0 {
		at = bb
		goto r
	}
	bc = n + 2
	if bc&3 == 0 {
		V = bc
		goto q
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if kq == 0 {
		at = bc
		goto r
	}
	fn = 3
	bd = n + fn
	if bd&fn == 0 {
		V = bd
		goto q
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if kr == 0 {
		at = bd
		goto r
	}
	cA = n + 4
	if cA&3 != 0 {
		at = cA
		goto r
	}
	V = cA
q:
	fo = V - 5
	fp = V - 4
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = 4
	fr = fo + fq
	cB = fp + fq
	fs = *(*int32)(unsafe.Add(a, uint32(cB)))
	ft = -2139062144
	if (16843008-fs|fs)&ft == ft {
		fo = fr
		fp = cB
		goto cI
	}
	fu = fr
	cC = cB
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = 1
	fw = fu + fv
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if ks != 0 {
		fu = fw
		cC = cC + fv
		goto cJ
	}
	at = fw
r:
	fx = at - n
cK:
	m.StepsLeft = b - 1
	kt = Fn387(m, c+5664, c+456, n, fx, w, fl)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if kt == -1 {
		y = n
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	y = kw
	goto d
cF:
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto cG
cH:
	fx = 0
	goto cK
cL:
	be = fB
	bf = cD
	goto E
cm:
	be = au
	bf = av
	goto E
V:
	fA = 1
	fB = au + fA
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fC != 0 {
		cE = cE + fA
		au = fB
		av = fC
		goto cl
	}
	goto cL
cn:
	m.StepsLeft = b - 1
	Fn4610(m, fD)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto co
cp:
	fQ = 0
	goto cs
cu:
	fT = 0
	X = fT
	Y = fT
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = c + 5664
	m.StepsLeft = b - 1
	bj = Fn409(m, e, fU, 0)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if bj == 0 {
		goto cM
	}
	cK = bj + Y
	m.StepsLeft = b - 1
	cL = Fn4611(m, X, cK+1)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if bj == 0 {
		X = cL
		Y = cK
		goto Z
	}
	base.MemoryCopy(m, cL+Y, fU, bj)
	X = cL
	Y = cK
	goto Z
cM:
	if X != 0 {
		goto cN
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = fV
	m.StepsLeft = b - 1
	kX = Fn4619(m, 8581403)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	cM = kX
	bk = fV
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = cM
	fW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fX = 0
	if base.B2i32(fW == fX)|base.B2i32(w == fX) != 0 {
		bl = bk
		goto aa
	}
	m.StepsLeft = b - 1
	kZ = Fn387(m, c+5664, c+472, cM, bk, w, fW)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ == -1 {
		bl = bk
		goto aa
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn4610(m, k1)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+472))
	bl = k4
aa:
	fY = an + 1
	if ai <= an {
		goto ab
	}
	fZ = c + 456
	k5 = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	k6 = m.T0[k5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 0, h, fZ, bl, c+440)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 == 0 {
		goto ab
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+440))
	f0 = *(*int32)(unsafe.Add(a, _consts[27]))
	if f0 != 0 {
		goto cP
	}
	f2 = cN
cQ:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn410(m, h, ld, f2, l1)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
ac:
	f4 = 8530743
	cO = 0
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if f5 == cO {
		bm = f4
		bn = cO
		goto H
	}
	cP = h + 1
	ax = f4
	ay = f5
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cQ == 0 {
		goto cS
	}
	if ay == cQ {
		goto ad
	}
	m.StepsLeft = b - 1
	ll = Fn6049(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lm = Fn6049(m, cQ)
	a = m.M
	b = m.StepsLeft
	if ll == lm {
		goto ad
	}
	bm = ax
	bn = ay
H:
	m.StepsLeft = b - 1
	ln = Fn6049(m, bn)
	a = m.M
	b = m.StepsLeft
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	m.StepsLeft = b - 1
	lp = Fn6049(m, lo)
	a = m.M
	b = m.StepsLeft
	if ln-lp == 0 {
		goto cT
	}
	h0 = ah
cU:
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn4610(m, lt)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	du = fY
	dv = l
	dw = D
	dx = aU
	dy = j
	dz = k
	dA = K
	dB = L
	dC = E
	dD = h0
	goto Y
cN:
	kW = 0
	*(*uint8)(unsafe.Add(a, uint32(X+Y))) = uint8(kW)
	cM = X
	bk = Y
	goto cO
ab:
	if an != ai {
		goto ae
	}
	if v&1 != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ai
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8557102, c+80)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
ae:
	f3 = *(*int32)(unsafe.Add(a, _consts[27]))
	if f3 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = h
	od = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint32(od)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = c + 456
	m.StepsLeft = b - 1
	lj = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, 1, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto ac
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = cN
	oc = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint32(oc)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = c + 472
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = fZ
	m.StepsLeft = b - 1
	k8 = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, 1, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if k8 != -1 {
		f1 = *(*int32)(unsafe.Add(a, uint32(c)+472))
		*(*int32)(unsafe.Add(a, uint32(c)+440)) = f1
		f2 = f1
		goto cQ
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn4610(m, lb)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	du = fY
	dv = l
	dw = D
	dx = aU
	dy = j
	dz = k
	dA = K
	dB = L
	dC = E
	dD = ah
	goto Y
cV:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	lf = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	lg = Fn2795(m, lf, 0, 8557102, c - -64)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto ae
cW:
	bm = f7
	bn = cO
	goto H
cS:
	bm = ax
	bn = ay
	goto H
ad:
	f6 = 1
	f7 = ax + f6
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if f8 != 0 {
		cP = cP + f6
		ax = f7
		ay = f8
		goto cR
	}
	goto cW
cT:
	lq = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	oe = Fn6126(m, lq)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	h0 = oe
	goto cU
cB:
	G = 0
	bo = d
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	switch gh - 91 {
	case 0:
		goto cY
	case 1:
		bp = G
		goto s
	case 2:
		goto cZ
	default:
	}
	if gh != 0 {
		bp = G
		goto s
	}
	gm = G
	gn = 1
c0:
	cS = gn & base.B2i32(gm == 0)
	goto cD
W:
	gg = 0
	m.StepsLeft = b - 1
	Fn5906(m, gg, 2, 8507444, gg)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	A = l
	B = j
	C = k
	goto c
af:
	lC = *(*int32)(unsafe.Add(a, _consts[19]))
	gc = 0
	m.StepsLeft = b - 1
	lD = Fn2795(m, lC, gc, 8507444, gc)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	A = l
	B = j
	C = k
	goto c
F:
	if fR|h != 0 {
		gd = cR
		az = K
		goto cy
	}
	if v&1 == 0 {
		goto W
	}
	goto af
cv:
	cR = 1
	goto F
cw:
	lw = *(*int32)(unsafe.Add(a, _consts[19]))
	ga = 0
	m.StepsLeft = b - 1
	lx = Fn2795(m, lw, ga, 8508843, ga)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if h|lz == 0 {
		goto af
	}
	goto cx
cz:
	m.StepsLeft = b - 1
	ge = Fn4589(m)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = L
	m.StepsLeft = b - 1
	lG = Fn399(m, ge, 33, 8397432, c+368)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	d = ge
	gf = L + 1
	goto cA
s:
	G = bp
	bo = bo + 1
	goto cX
cY:
	bp = G + 1
	goto s
cZ:
	gi = 1
	gj = G - gi
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bo+gi))))
	gl = 0
	if base.B2i32(gk == 91)|base.B2i32(gk == gl) == gl {
		goto c1
	}
	if G <= 0 {
		goto cC
	}
	bp = gj
	goto s
c1:
	gm = gj
	gn = 0
	goto c0
G:
	if cS == 0 {
		goto c2
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = gs
	gt = -1
	lR = *(*int32)(unsafe.Add(a, uint32(c)+488))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	if lS == gs {
		aA = gt
		cT = az
		cU = 4
		goto ag
	}
	m.StepsLeft = b - 1
	lT = Fn409(m, e, c+496, c+476)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = lT
	gu = 1
	gv = az - gu
	lV = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	gw = Fn2295(m, lV, 8447549, c+5660, gu)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if gw != -1 {
		goto c3
	}
	if v&1 != 0 {
		goto c4
	}
	gy = 0
	m.StepsLeft = b - 1
	Fn5906(m, gy, 2, 8488255, gy)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
c5:
	aA = gt
	cT = gv
	cU = 6
ag:
	aB = cU
	Z = 0
	s = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto ai
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if gz == 0 {
		goto ai
	}
	gA = *(*int32)(unsafe.Add(a, _consts[27]))
	if gA != 0 {
		goto c6
	}
c7:
	if dF <= 0 {
		goto aj
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if l5+base.I32_wrap_i64(s) <= dF {
		goto aj
	}
	bq = 1
	br = Z
	bK = s
I:
	m.StepsLeft = b - 1
	l9 = Fn409(m, e, c+496, c+476)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = l9
	aB = bq
	Z = br
	s = bK
	goto ah
c2:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn4610(m, lP)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	dn = l
	do = D
	dp = 1
	dq = j
	dr = k
	ds = az
	dt = E
	goto X
c3:
	aA = gw
	cT = gv
	cU = 0
	goto ag
c4:
	lX = *(*int32)(unsafe.Add(a, _consts[19]))
	gx = 0
	m.StepsLeft = b - 1
	lY = Fn2795(m, lX, gx, 8488255, gx)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto c5
c8:
	if aA != -1 {
		goto c9
	}
da:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+476))
	if aB|mc != 0 {
		goto db
	}
	aa = 3
dc:
	gE = *(*int32)(unsafe.Add(a, _consts[27]))
	if gE != 0 {
		goto dd
	}
de:
	if aa != 0 {
		goto df
	}
	mf = *(*int32)(unsafe.Add(a, _consts[20]))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = gI
	m.StepsLeft = b - 1
	mg = Fn4452(m, mf, gI, c+5664)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	gQ = 0
	cZ = 1
dg:
	c0 = 0
	gR = 91
	m.StepsLeft = b - 1
	gS = Fn6136(m, d, gR)
	a = m.M
	b = m.StepsLeft
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if mn == gR {
		goto dh
	}
	o = c0
di:
	if o == 0 {
		u = c0
		r = j
		by = E
		goto ak
	}
	if d&3 == 0 {
		ab = d
		goto t
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if mo == 0 {
		goto dj
	}
	bs = d + 1
	if bs&3 == 0 {
		ab = bs
		goto t
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if mp == 0 {
		aE = bs
		goto u
	}
	bt = d + 2
	if bt&3 == 0 {
		ab = bt
		goto t
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if mq == 0 {
		aE = bt
		goto u
	}
	gT = 3
	bu = d + gT
	if bu&gT == 0 {
		ab = bu
		goto t
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if mr == 0 {
		aE = bu
		goto u
	}
	c1 = d + 4
	if c1&3 != 0 {
		aE = c1
		goto u
	}
	ab = c1
t:
	gU = ab - 5
	gV = ab - 4
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = 4
	gX = gU + gW
	c2 = gV + gW
	gY = *(*int32)(unsafe.Add(a, uint32(c2)))
	gZ = -2139062144
	if (16843008-gY|gY)&gZ == gZ {
		gU = gX
		gV = c2
		goto dk
	}
	g0 = gX
	c3 = c2
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = 1
	g2 = g0 + g1
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if ms != 0 {
		g0 = g2
		c3 = c3 + g1
		goto dl
	}
	aE = g2
u:
	g3 = aE - d
dm:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(g3+d-1))))
	if mt != 93 {
		u = c0
		r = j
		by = E
		goto ak
	}
	if o&3 == 0 {
		ac = o
		goto v
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if mu == 0 {
		goto dn
	}
	bv = o + 1
	if bv&3 == 0 {
		ac = bv
		goto v
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if mv == 0 {
		aF = bv
		goto w
	}
	bw = o + 2
	if bw&3 == 0 {
		ac = bw
		goto v
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if mw == 0 {
		aF = bw
		goto w
	}
	g4 = 3
	bx = o + g4
	if bx&g4 == 0 {
		ac = bx
		goto v
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if mx == 0 {
		aF = bx
		goto w
	}
	c4 = o + 4
	if c4&3 != 0 {
		aF = c4
		goto w
	}
	ac = c4
v:
	g5 = ac - 5
	g6 = ac - 4
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = 4
	g8 = g5 + g7
	c5 = g6 + g7
	g9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ha = -2139062144
	if (16843008-g9|g9)&ha == ha {
		g5 = g8
		g6 = c5
		goto do
	}
	hb = g8
	c6 = c5
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = 1
	hd = hb + hc
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if my != 0 {
		hb = hd
		c6 = c6 + hc
		goto dp
	}
	aF = hd
w:
	c7 = aF - o
dq:
	if j != 0 {
		goto dr
	}
ds:
	he = 1
	m.StepsLeft = b - 1
	mA = Fn4620(m, o+he, c7-2)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	u = he
	r = mA
	by = c7
ak:
	if d&3 == 0 {
		ad = d
		goto x
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if mC == 0 {
		goto dt
	}
	bz = d + 1
	if bz&3 == 0 {
		ad = bz
		goto x
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if mD == 0 {
		aG = bz
		goto y
	}
	bA = d + 2
	if bA&3 == 0 {
		ad = bA
		goto x
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if mE == 0 {
		aG = bA
		goto y
	}
	hf = 3
	bB = d + hf
	if bB&hf == 0 {
		ad = bB
		goto x
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if mF == 0 {
		aG = bB
		goto y
	}
	c8 = d + 4
	if c8&3 != 0 {
		aG = c8
		goto y
	}
	ad = c8
x:
	hg = ad - 5
	hh = ad - 4
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = 4
	hj = hg + hi
	c9 = hh + hi
	hk = *(*int32)(unsafe.Add(a, uint32(c9)))
	hl = -2139062144
	if (16843008-hk|hk)&hl == hl {
		hg = hj
		hh = c9
		goto du
	}
	hm = hj
	da = c9
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = 1
	ho = hm + hn
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if mG != 0 {
		hm = ho
		da = da + hn
		goto dv
	}
	aG = ho
y:
	db = aG - d
dw:
	hp = db + 13
	if uint32(D) < uint32(hp) {
		goto dx
	}
	g = l
	i = D
dy:
	if u != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	m.StepsLeft = b - 1
	mS = Fn399(m, g, i, 8486714, c+352)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	z = k
dA:
	mU = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	hC = m.T0[el].(func(*base.Module, int32, int32) int32)(m, w, mU)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if hC != 0 {
		goto dB
	}
	hD = mW
dC:
	if u != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d
	m.StepsLeft = b - 1
	mZ = Fn399(m, g, i, 8519136, c+320)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
dE:
	m.StepsLeft = b - 1
	Fn411(m, g, hD)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if u != 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = d
	m.StepsLeft = b - 1
	m4 = Fn399(m, g, i, 8519091, c+288)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
dG:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn411(m, g, m6)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn4610(m, m8)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	if cZ != 0 {
		goto dH
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 8581403
dJ:
	df = 0
dK:
	if u != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = d
	m.StepsLeft = b - 1
	nk = Fn399(m, g, i, 8519114, c+224)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
dM:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	Fn411(m, g, nm)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	if df != 0 {
		goto dN
	}
dO:
	m.StepsLeft = b - 1
	Fn412(m, d)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if u != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	m.StepsLeft = b - 1
	ns = Fn399(m, g, i, 8519123, c+192)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
dQ:
	m.StepsLeft = b - 1
	Fn412(m, g)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if aI != 0 {
		goto dR
	}
	nx = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = nx
	dg = 6
al:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = dg
	m.StepsLeft = b - 1
	Fn209(m, g, c+5664, 11257312)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = gQ
	if cZ == 0 {
		goto dS
	}
	if 2147483648 <= s {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*uint32)(unsafe.Add(a, uint32(c)+456)) = uint32(s)
	bI = 0
am:
	if u != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d
	m.StepsLeft = b - 1
	nE = Fn399(m, g, i, 8519049, c+144)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
dV:
	m.StepsLeft = b - 1
	Fn413(m, g, c+440, 0)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if u != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	m.StepsLeft = b - 1
	nJ = Fn399(m, g, i, 8519105, c+112)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
dX:
	if bI != 0 {
		goto dY
	}
dZ:
	m.StepsLeft = b - 1
	Fn413(m, g, c+456, bI)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	dn = g
	do = i
	dp = 0
	dq = r
	dr = z
	ds = cT
	dt = by
	goto X
ai:
	goto c8
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = gz
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = Z
	og = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint32(og)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = c + 484
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = c + 496
	m.StepsLeft = b - 1
	l3 = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, 3, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if l3 == -1 {
		aB = 8
		goto ah
	}
	goto c7
aj:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if base.B2i32(ah == 0)|base.B2i32(base.I64_extend_i32_s(cV+base.I32_wrap_i64(s)) <= ah) == 0 {
		goto d0
	}
	if cV == 0 {
		goto d1
	}
	l6 = m.G0
	H = l6 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c + 496
	m.StepsLeft = b - 1
	cW = Fn5987(m, aA, H+8, 1, H+4)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		goto d2
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aC = l7
d3:
	m.G0 = H + 16
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+484))
	gC = base.B2i32(aC == -1) | base.B2i32(uint32(aC) < uint32(l8))
	if gC != 0 {
		goto d4
	}
	gD = 0
d5:
	if gC != 0 {
		goto d6
	}
	h1 = base.I64_extend_i32_u(aC)
d7:
	bq = gD
	br = aC + Z
	bK = h1 + s
	goto I
d0:
	bq = 2
	br = Z
	bK = s
	goto I
d1:
	bq = 0
	br = Z
	bK = s
	goto I
d2:
	if cW == 76 {
		goto d8
	}
	gB = cW
d9:
	*(*int32)(unsafe.Add(a, _consts[43])) = gB
	aC = -1
	goto d3
d8:
	gB = 8
	goto d9
d4:
	gD = 7
	goto d5
d6:
	h1 = 0
	goto d7
c9:
	m.StepsLeft = b - 1
	mb = Fn5982(m, aA)
	a = m.M
	b = m.StepsLeft
	goto da
db:
	aa = aB
	goto dc
J:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = gP
	gQ = cY
	cZ = gP
	goto dg
an:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if mk&64 != 0 {
		goto ao
	}
	ml = *(*int32)(unsafe.Add(a, uint32(aD)))
	gO = ml - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gO
	if gO != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn4610(m, aD)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
ao:
	cY = gN
	goto J
ap:
	m.StepsLeft = b - 1
	mi = Fn6006(m, gM+16)
	a = m.M
	b = m.StepsLeft
	mj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	aD = mj
	gN = gL
	goto an
ea:
	gJ = 8
	gK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if gK == 0 {
		cY = gJ
		goto J
	}
	gL = gJ
	gM = gK
	goto ap
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = aa
	oh = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint32(oh)
	gF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if gF != 0 {
		goto eb
	}
	gG = 0
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = gG
	m.StepsLeft = b - 1
	md = m.T0[gE].(func(*base.Module, int32, int32, int32) int32)(m, 4, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if md == -1 {
		goto ea
	}
	goto de
eb:
	gG = gF + 16
	goto ec
df:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if cX == 0 {
		cY = aa
		goto J
	}
	gH = 6
	if aa == gH {
		aD = cX
		gN = gH
		goto an
	}
	gL = aa
	gM = cX
	goto ap
dh:
	o = gS
	goto di
dj:
	g3 = 0
	goto dm
dn:
	c7 = 0
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto ds
dt:
	db = 0
	goto dw
dx:
	m.StepsLeft = b - 1
	mH = Fn4615(m, l, db, 1, 13)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	g = mH
	i = hp
	goto dy
dz:
	if k != 0 {
		goto ed
	}
ee:
	if d&3 == 0 {
		ae = d
		goto z
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if mK == 0 {
		goto ef
	}
	bC = d + 1
	if bC&3 == 0 {
		ae = bC
		goto z
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if mL == 0 {
		aH = bC
		goto A
	}
	bD = d + 2
	if bD&3 == 0 {
		ae = bD
		goto z
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if mM == 0 {
		aH = bD
		goto A
	}
	hq = 3
	bE = d + hq
	if bE&hq == 0 {
		ae = bE
		goto z
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if mN == 0 {
		aH = bE
		goto A
	}
	dc = d + 4
	if dc&3 != 0 {
		aH = dc
		goto A
	}
	ae = dc
z:
	hr = ae - 5
	hs = ae - 4
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = 4
	hu = hr + ht
	dd = hs + ht
	hv = *(*int32)(unsafe.Add(a, uint32(dd)))
	hw = -2139062144
	if (16843008-hv|hv)&hw == hw {
		hr = hu
		hs = dd
		goto eg
	}
	hx = hu
	de = dd
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = 1
	hz = hx + hy
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if mO != 0 {
		hx = hz
		de = de + hy
		goto eh
	}
	aH = hz
A:
	hA = aH - d
ei:
	m.StepsLeft = b - 1
	hB = Fn4620(m, d, hA-by)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = hB
	m.StepsLeft = b - 1
	mQ = Fn399(m, g, i, 8518903, c+336)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	z = hB
	goto dA
ed:
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto ee
ef:
	hA = 0
	goto ei
dB:
	hD = hC
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = z
	m.StepsLeft = b - 1
	mX = Fn399(m, g, i, 8518990, c+304)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = z
	m.StepsLeft = b - 1
	m2 = Fn399(m, g, i, 8518929, c+272)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto dG
ej:
	nh = 0
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(nh)
	df = bH
	goto dK
ek:
	hF = 59
	m.StepsLeft = b - 1
	hG = Fn6136(m, bG, hF)
	a = m.M
	b = m.StepsLeft
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	if ng == hF {
		goto el
	}
	bH = 0
em:
	if bH != 0 {
		goto ej
	}
	goto dJ
dH:
	na = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = na
	oi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = ok
	hE = c + 240
	m.StepsLeft = b - 1
	nb = Fn90(m, hE, 0)
	a = m.M
	b = m.StepsLeft
	bF = nb
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 0 {
		bG = 0
		goto aq
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = b - 1
	nd = Fn6133(m, nc, 8484412)
	a = m.M
	b = m.StepsLeft
	if nd == 0 {
		goto eo
	}
	m.StepsLeft = b - 1
	nf = Fn91(m, hE, 0)
	a = m.M
	b = m.StepsLeft
	bF = nf
	goto en
ep:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bG
	if bG != 0 {
		goto ek
	}
	goto dI
aq:
	goto ep
eo:
	ne = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = ne
	goto aq
el:
	bH = hG
	goto em
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = z
	m.StepsLeft = b - 1
	ni = Fn399(m, g, i, 8518960, c+208)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	goto dM
dN:
	no = 59
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(no)
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = z
	m.StepsLeft = b - 1
	nq = Fn399(m, g, i, 8518973, c+176)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = aI
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if nv&64 != 0 {
		dg = 6
		goto al
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = nw + 1
	dg = 262
	goto al
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = hH
	bI = hH
	goto am
dT:
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = s
	hI = c + 5664
	m.StepsLeft = b - 1
	nz = Fn399(m, hI, 65, 8498667, c+160)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = 0
	*(*uint8)(unsafe.Add(a, uint32(nz+hI))) = uint8(nB)
	bI = 1
	goto am
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = z
	m.StepsLeft = b - 1
	nC = Fn399(m, g, i, 8518915, c+128)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = z
	m.StepsLeft = b - 1
	nH = Fn399(m, g, i, 8518947, c+96)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto dX
dY:
	bJ = c + 5664
	if bJ&3 == 0 {
		af = bJ
		goto B
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	if nL == 0 {
		goto eq
	}
	dh = c + 5665
	if dh&3 == 0 {
		af = dh
		goto B
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	if nM == 0 {
		aJ = dh
		goto C
	}
	di = c + 5666
	if di&3 == 0 {
		af = di
		goto B
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	if nN == 0 {
		aJ = di
		goto C
	}
	dj = c + 5667
	if dj&3 == 0 {
		af = dj
		goto B
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	if nO == 0 {
		aJ = dj
		goto C
	}
	dk = c + 5668
	if dk&3 != 0 {
		aJ = dk
		goto C
	}
	af = dk
B:
	hJ = af - 5
	hK = af - 4
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = 4
	hM = hJ + hL
	dl = hK + hL
	hN = *(*int32)(unsafe.Add(a, uint32(dl)))
	hO = -2139062144
	if (16843008-hN|hN)&hO == hO {
		hJ = hM
		hK = dl
		goto er
	}
	hP = hM
	dm = dl
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = 1
	hR = hP + hQ
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if nP != 0 {
		hP = hR
		dm = dm + hQ
		goto es
	}
	aJ = hR
C:
	ag = aJ - bJ
et:
	m.StepsLeft = b - 1
	aK = Fn4609(m, ag&-8+24)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 94489280513
	hS = aK + 16
	if ag != 0 {
		goto eu
	}
ev:
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+hS))) = uint8(nR)
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = aK
	goto dZ
eq:
	ag = 0
	goto et
eu:
	base.MemoryCopy(m, hS, bJ, ag)
	goto ev
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aT
	nU = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	nV = Fn2795(m, nU, 0, 8556909, c+32)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	A = l
	B = j
	C = k
	goto c
bD:
	ol = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint32(ol)
	m.StepsLeft = b - 1
	nY = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, 5, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4610(m, A)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4610(m, C)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4610(m, B)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4610(m, hU)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn4610(m, hV)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn4610(m, hW)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	goto Q
	goto Q
}
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cG, d, c, aY, Y, aZ, g3, cH, g4, g5, g6, g7, g8, g9, F, Z int32
	var a0, a1, a2, e, f, g, y, q, a3, a4, o, v, a5, ha, hb, cI int32
	var n, h, G, cJ, cK, hc, a6, cL, hd, he, aa, a7, hf, hg, hh, cM int32
	var cN, cO, hi, ab, a8, hj, cP, cQ, cR, cS, a9, cT, ba, bb, bc, ac int32
	var cU, hk, cV, cW, cX, hl, hm, hn, ho, hp, z, cY, cZ, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, c0, c1, c2, hA, ad, bd, hB, c3, c4 int32
	var c5, c6, be, c7, bf, bg, bh, ae, c8, hC, c9, da, db, hD, hE, hF int32
	var hG, hH, bi, hI, hJ, hK, hL, dc, dd, de, hM, af, bj, hN, df, dg int32
	var dh, di, bk, dj, bl, bm, bn, ag, dk, hO, dl, dm, dn, hP, hQ, hR int32
	var hS, hT, do, hU, hV, dp, hW, hX, dq, dr, ds, hY, ah, bo, hZ, dt int32
	var du, dv, dw, bp, dx, bq, br, bs, ai, dy, h0, dz, dA, dB, h1, h2 int32
	var h3, h4, aj, h5, h6, h7, dC, dD, dE, h8, ak, bt, h9, dF, dG, dH int32
	var dI, bu, dJ, bv, bw, bx, al, dK, ia, dL, dM, dN, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, im, dO, dP, dQ, in, am, by, io, dR, dS int32
	var dT, dU, bz, dV, bA, H, I, an, dW, ip, dX, dY, dZ, iq, d0, ir int32
	var is, it, iu, iv, iw, d1, d2, d3, ix, ao, bB, iy, d4, d5, d6, d7 int32
	var bC, d8, bD, bE, bF, ap, d9, iz, ea, eb, ec, iA, iB, iC, iD, ed int32
	var iE, iF, iG, ee, ef, eg, iH, aq, bG, iI, eh, ei, ej, ek, bH, el int32
	var bI, bJ, bK, ar, em, iJ, en, eo, ep, iK, iL, iM, iN, iO, eq, iP int32
	var er, bL, bM, J, A, es, iQ, iR, iS, iT, iU, iV, et, eu, ev, iW int32
	var as, bN, iX, ew, ex, ey, ez, bO, eA, bP, K, L, at, eB, iY, eC int32
	var eD, eE, eF, au, bQ, eG, iZ, bR, i0, i1, i2, i3, eH, eI, eJ, i4 int32
	var av, bS, i5, eK, eL, eM, eN, bT, eO, bU, bV, bW, aw, eP, i6, eQ int32
	var eR, eS, i7, i8, i9, ja, eT, jb, jc, eU, eV, eW, jd, ax, bX, je int32
	var eX, eY, eZ, e0, bY, e1, bZ, b0, b1, ay, e2, jf, e3, e4, e5, jg int32
	var jh, ji, jj, e6, jk, jl, e7, e8, e9, jm, az, b2, jn, fa, fb, fc int32
	var fd, b3, fe, b4, b5, b6, aA, ff, jo, fg, fh, fi, jp, jq, jr, fj int32
	var js, jt, ju, jv, fk, fl, fm, jw, aB, b7, jx, fn, fo, fp, fq, b8 int32
	var fr, b9, ca, cb, aC, fs, jy, ft, fu, fv, jz, jA, jB, fw, jC, jD int32
	var fx, jE, B, aD, jF, jG, jH, cc, fy, jI, jJ, jK, jL, jM, jN, fz int32
	var fA, fB, jO, aE, cd, jP, fC, fD, fE, fF, ce, fG, cf, N, O, aF int32
	var fH, jQ, fI, fJ, fK, jR, jS, p, fL, P, jT, Q, jU, cg, jV, jW int32
	var fM, R, fN, fO, jX, ch, jY, jZ, t, r, fP, j0, fQ, j1, aG, aH int32
	var j2, j3, j4, j5, fR, fS, fT, j6, aI, ci, j7, fU, fV, fW, fX, cj int32
	var fY, ck, aJ, aK, aL, fZ, j8, f0, f1, f2, j9, f3, ka, kb, kc, cl int32
	var kd, ke, kf, kg, cm, kh, ki, kj, f4, kk, kl, km, f5, kn, ko, cn int32
	var aM, kp, kq, f6, f7, kr, ks, f8, kt, ku, kv, f9, ga, gb, co, cp int32
	var S, gc, gd, kw, T, ge, u, s, kx, aN, ky, w, kz, aO, kA, aP int32
	var kB, U, cq, cr, kC, aQ, kD, kE, C, gf, gg, gh, cs, gi, ct, gj int32
	var cu, cv, kF, cw, gk, kG, cx, kH, cy, gl, kI, gm, kJ, kK, cz, gn int32
	var i, j, k, l, gp, gq, gr, gs, gt, kL, gu, gv int32
	var gw, x, gx, kM, gy, kN, gz, gA, gB, V, gC, gD, gE, kO, gF, gG int64
	var kP, W, gH, gI, gJ, gK, gL, gM, gN, gO, X, kQ, kR, gP, aR, kS int64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, gQ, aS, k2, k3, k4, k5, k6 int64
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, D, gR, gS int64
	var cA, gT, lk, ll, gU, aT, aU, E, aV, cB, lm, ln, cC, aW, gV, aX int64
	var lo, gW, gX, cD, gY, gZ, g0, g1, g2, cE, cF, lp int64
	var lq, lr float64
	_ = jW
	cG = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	aY = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	base.MemoryFill(m, d+-52, cG, int32(48))
	m.StepsLeft = b - 1
	aZ = Fn4586(m)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(aZ))) = gw
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aZ
	m.StepsLeft = b - 1
	cH = Fn487(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cH
	x = -9999999
	*(*int64)(unsafe.Add(a, uint32(cH))) = x
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g5)+16)) = x
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g6)+8)) = x
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g7)+24)) = x
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g8)+32)) = x
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g9)+40)) = x
	F = -9999999
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(Z)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(Z)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	a0 = cG
	a1 = l1
	a2 = l0
	e = F
	f = F
	g = F
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = a2
	q = a1
	a3 = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	o = base.I32_extend8_s(a4)
	v = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if v != 0 {
		goto T
	}
	if o == 0 {
		goto i
	}
	if a0&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 538, 8516504, l1, q)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
V:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if f9 == 0 {
		goto i
	}
	ga = f9
W:
	gb = 0
	co = ga
	cp = y + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gb|base.B2i32(co&255 == 0) != 0 {
		goto i
	}
	S = aY
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 15
	if S == 0 {
		T = gc
		goto q
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if gd == 0 {
		T = gc
		goto q
	}
	if base.I32_extend8_s(co)&255 != gd {
		goto Z
	}
	kw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = kw
q:
	switch T - 23 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	if T == 0 {
		aN = T
		goto j
	}
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 539, 8410895, l1, q)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	aN = 1
j:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	gb = aN
	co = ky
	cp = cp + 1
	goto X
ac:
	m.StepsLeft = b
	return kK
a:
	m.StepsLeft = b
	return 0
r:
	y = y + 1
	q = gu
	a3 = gv
	goto S
s:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a0 = gp
	a1 = kL
	a2 = gq + 1
	e = gr
	f = gs
	g = gt
	goto R
b:
	gp = a0
	gq = i
	gr = j
	gs = k
	gt = l
	goto s
k:
	gn = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+184)) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cz + gn
	if W == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = W + gK
	i = h
	j = e
	k = f
	l = g
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	k9 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	if k9 == -9999999 {
		goto ad
	}
	aO = w
ae:
	ld = *(*int64)(unsafe.Add(a, uint32(aO)+32))
	if ld == -9999999 {
		goto af
	}
	aP = aO
ag:
	le = *(*int64)(unsafe.Add(a, uint32(aP)+40))
	if le == -9999999 {
		goto ah
	}
	U = aP
ai:
	lf = *(*int64)(unsafe.Add(a, uint32(U)+48))
	if lf != -9999999 {
		cq = U
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(U)+48)) = 0
	cq = U
t:
	lg = *(*int64)(unsafe.Add(a, uint32(cq)))
	if lg != -9999999 {
		goto aj
	}
ak:
	if g == -9999999 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lh = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if lh != -9999999 {
		goto v
	}
	li = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if li != -9999999 {
		goto v
	}
	lj = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	if lj == -9999999 {
		C = aQ
		goto al
	}
v:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 549, 8500133, l1, q)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	C = kE
al:
	D = base.I64_extend_i32_s(g)
	if f == -9999999 {
		goto am
	}
	gf = f
an:
	if e == -9999999 {
		goto ao
	}
	gg = e
ap:
	gR = 7
	gS = 1
	m.StepsLeft = b - 1
	cA = Fn450(m, D, gS, gS)
	a = m.M
	b = m.StepsLeft
	if 4 < cA {
		goto aq
	}
	gT = cA
ar:
	*(*int64)(unsafe.Add(a, uint32(C))) = D
	gh = 0
	if base.B2i32(D&3 == 0) == gh {
		cs = gh
		goto w
	}
	lk = base.I64_rem_s(D, int64(100))
	if base.B2i32(lk == 0) == 0 {
		cs = 1
		goto w
	}
	ll = base.I64_rem_s(D, int64(400))
	cs = base.B2i32(ll == 0)
w:
	gU = 1
	gi = cs
	aT = D + gU
	aU = base.I64_extend_i32_s(gf)*gR + base.I64_extend_i32_s(gg) - gT - 7 + gU
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aU {
		goto at
	}
	aX = aT - 2
	*(*int64)(unsafe.Add(a, uint32(C))) = aX
	if base.B2i32(aX&3 == 0) == 0 {
		goto au
	}
	lo = base.I64_rem_s(aX, int64(100))
	if base.B2i32(lo == 0) == 0 {
		goto av
	}
	gW = base.I64_rem_s(aX, int64(400))
	kF = base.B2i32(gW == 0)
	if gW == 0 {
		goto aw
	}
	gX = 365
ax:
	cw = kF
	cD = gX
x:
	gi = cw
	aT = aT - 1
	aU = cD + aU
	goto as
T:
	if o == 0 {
		ga = v
		goto W
	}
	if Y != 0 {
		goto ay
	}
	n = a1
	h = a2
az:
	G = aY
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 15
	if G == 0 {
		a6 = cJ
		goto y
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cK == 0 {
		a6 = cJ
		goto y
	}
	if v&255 != cK {
		goto aB
	}
	hc = *(*int32)(unsafe.Add(a, uint32(G+4)))
	a6 = hc
y:
	switch a6 {
	case 0:
		gp = 1
		gq = h
		gr = e
		gs = f
		gt = g
		goto s
	case 1:
		goto aC
	case 2, 3:
		goto aD
	case 4:
		goto aE
	default:
	case 6:
		goto aF
	case 7:
		goto aG
	case 9:
		goto aH
	case 10:
		goto aI
	case 11, 12:
		goto aJ
	case 13, 14:
		goto aK
	case 16:
		goto aL
	case 17:
		goto aM
	case 18:
		goto aN
	case 19:
		goto aO
	case 20, 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	case 24:
		goto aS
	case 25:
		goto aT
	case 26:
		goto aU
	case 27:
		goto aV
	case 28, 29:
		goto aW
	case 30, 31:
		goto aX
	case 32:
		goto aY
	case 33:
		goto aZ
	case 34:
		goto a0
	case 36:
		goto a1
	case 37:
		goto a2
	case 38:
		goto a3
	case 39:
		goto a4
	case 40:
		goto a5
	}
	if v != o {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
ay:
	a5 = v & 255
	ha = base.B2i32(a5 == Y)
	if (a3|ha)&1 != 0 {
		goto a8
	}
a9:
	if v != o {
		goto ba
	}
bb:
	cI = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cI
	gu = cI
	gv = 0
	goto r
z:
	n = q
	h = y
	goto az
bc:
	if a5 == Y {
		gu = q
		gv = 1
		goto r
	}
	goto z
a8:
	if a3&1 == 0 {
		goto bc
	}
	if Y != a5 {
		goto z
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 548, 8496632, l1, q)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto bb
aZ:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch a4 - 43 {
	case 0, 2:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(cn)+56)) = -9999999
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 547, 8422599, l1, n)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aY:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	kl = Fn593(m, d+-4, f4+68, f4, d+-56, kk)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f5)+56)) = kl
	kn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kn != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+192)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aE:
	m.StepsLeft = b - 1
	k1 = Fn602(m, d+-4, 1)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	cm = base.I32_wrap_i64(k1)
	if cm == -9999999 {
		goto bg
	}
	if uint32(cm-8) <= 4294967288 {
		goto bh
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kj)+188)) = 1
bi:
	i = h
	j = cm
	k = f
	l = g
	goto b
a0:
	m.StepsLeft = b - 1
	k0 = Fn602(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	cl = base.I32_wrap_i64(k0)
	if cl == -9999999 {
		goto bj
	}
	if uint32(cl-54) <= 4294967242 {
		goto bk
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kf)+188)) = 1
bl:
	i = h
	j = e
	k = cl
	l = g
	goto b
a5:
	m.StepsLeft = b - 1
	kZ = Fn602(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	f3 = base.I32_wrap_i64(kZ)
	if f3 == -9999999 {
		goto bm
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kb)+188)) = 1
	i = h
	j = e
	k = f
	l = f3
	goto b
aV:
	aG = n + 1
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	aH = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	j2 = 8550518
	j3 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if j3 == aH&255 {
		goto bo
	}
	j4 = 8550519
	j5 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if j5 == aH&255 {
		aJ = j4
		aK = 18
		goto l
	}
	fR = 17
	fS = 8550520
	fT = aH & 255
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if base.B2i32(fT == j6)|0 == 0 {
		goto bp
	}
	fY = fS
	ck = fR
bq:
	if ck == 0 {
		goto br
	}
	aJ = fY
	aK = ck
l:
	aL = aJ
	fZ = aK
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aH&255 == j8 {
		goto bt
	}
	f0 = 1
	f1 = fZ - f0
	if f1 != 0 {
		aL = aL + f0
		fZ = f1
		goto bs
	}
br:
	f2 = 0
bu:
	if f2 == 0 {
		aG = aG + 1
		goto bn
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aI:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fP == 0 {
		goto bv
	}
	fQ = h + 1
	if fP != o&255 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = fQ
	j = e
	k = f
	l = g
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aS:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kS = *(*int64)(unsafe.Add(a, uint32(r)))
	if kS == -9999999 {
		goto bx
	}
by:
	kT = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if kT == -9999999 {
		goto bz
	}
bA:
	kU = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if kU == -9999999 {
		goto bB
	}
bC:
	kV = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if kV == -9999999 {
		goto bD
	}
bE:
	kW = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if kW == -9999999 {
		goto bF
	}
bG:
	kX = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if kX == -9999999 {
		goto bH
	}
bI:
	kY = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if kY == -9999999 {
		goto bJ
	}
bK:
	i = h
	j = e
	k = f
	l = g
	goto b
aR:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 0
	gP = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gP
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gP
	*(*int64)(unsafe.Add(a, uint32(t))) = 1970
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = aR
	i = h
	j = e
	k = f
	l = g
	goto b
aU:
	if v != o {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aC:
	R = aY
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = 15
	if R == 0 {
		ch = fN
		goto A
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if fO == 0 {
		ch = fN
		goto A
	}
	if o&255 != fO {
		goto bN
	}
	jX = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ch = jX
A:
	if ch != 26 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aH:
	jI = 8550537
	jJ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if jJ == o&255 {
		goto bP
	}
	jK = 8550538
	jL = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if jL == o&255 {
		N = jK
		O = 12
		goto c
	}
	jM = 8550539
	jN = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if jN == o&255 {
		N = jM
		O = 11
		goto c
	}
	fz = 10
	fA = 8550540
	fB = o & 255
	jO = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(fB == jO)|0 == 0 {
		goto bQ
	}
	fG = fA
	cf = fz
bR:
	if cf == 0 {
		goto bS
	}
	N = fG
	O = cf
c:
	aF = N
	fH = O
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if o&255 == jQ {
		goto bU
	}
	fI = 1
	fJ = fH - fI
	if fJ != 0 {
		aF = aF + fI
		fH = fJ
		goto bT
	}
bS:
	fK = 0
bV:
	if fK == 0 {
		goto bW
	}
bX:
	m.StepsLeft = b - 1
	X = Fn604(m, d+-52, d+-4, 24)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fL
	*(*int64)(unsafe.Add(a, uint32(p)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = X
	P = 0
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = P
	jT = m.G0
	Q = jT - 16
	m.G0 = Q
	jU = *(*int32)(unsafe.Add(a, uint32(p)+216))
	switch jU - fL {
	case 0, 1:
		goto bY
	case 2:
		goto bZ
	default:
	}
	m.StepsLeft = b - 1
	Fn460(m, p, X)
	a = m.M
	b = m.StepsLeft
B:
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(p)+212)) = fM
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fM
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = P
	m.G0 = Q + 16
	i = h
	j = e
	k = f
	l = g
	goto b
a1:
	fx = d + -4
	jE = *(*int32)(unsafe.Add(a, uint32(fx)))
	B = jE
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(aD == 9)|base.B2i32(aD == 32) != 0 {
		cc = 1
		goto C
	}
	if aD != 194 {
		goto b1
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if jH != 160 {
		goto d
	}
	cc = 2
C:
	fy = cc + B
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	B = fy
	goto b0
aN:
	ju = 8550539
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if jv == o&255 {
		goto b2
	}
	fk = 10
	fl = 8550540
	fm = o & 255
	jw = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(fm == jw)|0 == 0 {
		goto b3
	}
	fr = fl
	b9 = fk
b4:
	if b9 == 0 {
		goto b5
	}
	ca = fr
	cb = b9
D:
	aC = ca
	fs = cb
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if o&255 == jy {
		goto b7
	}
	ft = 1
	fu = fs - ft
	if fu != 0 {
		aC = aC + ft
		fs = fu
		goto b6
	}
b5:
	fv = 0
b8:
	if fv == 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	gO = Fn602(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if gO != -9999999 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 540, 8497770, l1, n)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aM:
	jk = 8550539
	jl = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if jl == o&255 {
		goto cd
	}
	e7 = 10
	e8 = 8550540
	e9 = o & 255
	jm = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(e9 == jm)|0 == 0 {
		goto ce
	}
	fe = e8
	b4 = e7
cf:
	if b4 == 0 {
		goto cg
	}
	b5 = fe
	b6 = b4
E:
	aA = b5
	ff = b6
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if o&255 == jo {
		goto ci
	}
	fg = 1
	fh = ff - fg
	if fh != 0 {
		aA = aA + fg
		ff = fh
		goto ch
	}
cg:
	fi = 0
cj:
	if fi == 0 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	gN = Fn602(m, d+-4, 6)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if gN != -9999999 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 533, 8497727, l1, n)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aT:
	jb = 8550539
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if jc == o&255 {
		goto co
	}
	eU = 10
	eV = 8550540
	eW = o & 255
	jd = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(eW == jd)|0 == 0 {
		goto cp
	}
	e1 = eV
	bZ = eU
cq:
	if bZ == 0 {
		goto cr
	}
	b0 = e1
	b1 = bZ
F:
	ay = b0
	e2 = b1
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if o&255 == jf {
		goto ct
	}
	e3 = 1
	e4 = e2 - e3
	if e4 != 0 {
		ay = ay + e3
		e2 = e4
		goto cs
	}
cr:
	e5 = 0
cu:
	if e5 == 0 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	gM = Fn603(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if gM != -9999999 {
		goto cx
	}
cy:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 532, 8497815, l1, n)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aO:
	i2 = 8550539
	i3 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if i3 == o&255 {
		goto cz
	}
	eH = 10
	eI = 8550540
	eJ = o & 255
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(eJ == i4)|0 == 0 {
		goto cA
	}
	eO = eI
	bU = eH
cB:
	if bU == 0 {
		goto cC
	}
	bV = eO
	bW = bU
G:
	aw = bV
	eP = bW
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if o&255 == i6 {
		goto cE
	}
	eQ = 1
	eR = eP - eQ
	if eR != 0 {
		aw = aw + eQ
		eP = eR
		goto cD
	}
cC:
	eS = 0
cF:
	if eS == 0 {
		goto cG
	}
cH:
	m.StepsLeft = b - 1
	gL = Fn603(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if gL != -9999999 {
		goto cI
	}
cJ:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 531, 8497634, l1, n)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aL:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gG = *(*int64)(unsafe.Add(a, uint32(eq)+24))
	if gG == -9999999 {
		goto cK
	}
	bL = eq
	W = gG
cL:
	bM = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = n + bM
	A = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	es = A & 255
	if es == 0 {
		goto m
	}
	iQ = 8447973
	iR = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if iR == A&255 {
		goto cN
	}
	iS = 8447974
	iT = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if iT == A&255 {
		K = iS
		L = 4
		goto e
	}
	iU = 8447975
	iV = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if iV == A&255 {
		K = iU
		L = 3
		goto e
	}
	et = 2
	eu = 8447976
	ev = A & 255
	iW = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if base.B2i32(ev == iW)|1 == 0 {
		goto cO
	}
	eA = eu
	bP = et
cP:
	if bP == 0 {
		goto cQ
	}
	K = eA
	L = bP
e:
	at = K
	eB = L
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if A&255 == iY {
		goto cS
	}
	eC = 1
	eD = eB - eC
	if eD != 0 {
		at = at + eC
		eB = eD
		goto cR
	}
cQ:
	eE = 0
cT:
	if eE == 0 {
		goto cU
	}
	if W == 12 {
		goto cV
	}
	gH = 0
cW:
	gI = 12
	if W != gI {
		goto cX
	}
	gJ = 0
cY:
	if es|32 == 97 {
		goto cZ
	}
	gK = gJ
c0:
	au = J + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bQ != 46 {
		goto c1
	}
	eG = J + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eG
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if iZ|32 != 109 {
		goto m
	}
	bR = J + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bR
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if i0 == 46 {
		cz = bR
		goto k
	}
m:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 530, 8497405, l1, n)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aK:
	iF = 8550539
	iG = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if iG == o&255 {
		goto c2
	}
	ee = 10
	ef = 8550540
	eg = o & 255
	iH = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(eg == iH)|0 == 0 {
		goto c3
	}
	el = ef
	bI = ee
c4:
	if bI == 0 {
		goto c5
	}
	bJ = el
	bK = bI
H:
	ar = bJ
	em = bK
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if o&255 == iJ {
		goto c7
	}
	en = 1
	eo = em - en
	if eo != 0 {
		ar = ar + en
		em = eo
		goto c6
	}
c5:
	ep = 0
c8:
	if ep == 0 {
		goto c9
	}
da:
	m.StepsLeft = b - 1
	gF = Fn602(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iM)+24)) = gF
	if gF == -9999999 {
		goto db
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iO)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aJ:
	iv = 8550539
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if iw == o&255 {
		goto dc
	}
	d1 = 10
	d2 = 8550540
	d3 = o & 255
	ix = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(d3 == ix)|0 == 0 {
		goto dd
	}
	d8 = d2
	bD = d1
de:
	if bD == 0 {
		goto df
	}
	bE = d8
	bF = bD
I:
	ap = bE
	d9 = bF
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if o&255 == iz {
		goto dh
	}
	ea = 1
	eb = d9 - ea
	if eb != 0 {
		ap = ap + ea
		d9 = eb
		goto dg
	}
df:
	ec = 0
di:
	if ec == 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	gE = Fn602(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iC)+24)) = gE
	if gE == -9999999 {
		goto dl
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kO = *(*int64)(unsafe.Add(a, uint32(ed)+24))
	if 13 <= kO {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ed)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a4:
	ih = 8550537
	ii = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ii == o&255 {
		goto dn
	}
	ij = 8550538
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if ik == o&255 {
		H = ij
		I = 12
		goto f
	}
	il = 8550539
	im = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if im == o&255 {
		H = il
		I = 11
		goto f
	}
	dO = 10
	dP = 8550540
	dQ = o & 255
	in = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(dQ == in)|0 == 0 {
		goto do
	}
	dV = dP
	bA = dO
dp:
	if bA == 0 {
		goto dq
	}
	H = dV
	I = bA
f:
	an = H
	dW = I
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if o&255 == ip {
		goto ds
	}
	dX = 1
	dY = dW - dX
	if dY != 0 {
		an = an + dX
		dW = dY
		goto dr
	}
dq:
	dZ = 0
dt:
	if dZ == 0 {
		goto du
	}
dv:
	d0 = d + -52
	m.StepsLeft = b - 1
	gD = Fn604(m, d0, d+-4, 19)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(is))) = gD
	if gD == -9999999 {
		goto dw
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iu)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a3:
	h6 = 8550539
	h7 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if h7 == o&255 {
		goto dx
	}
	dC = 10
	dD = 8550540
	dE = o & 255
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(dE == h8)|0 == 0 {
		goto dy
	}
	dJ = dD
	bv = dC
dz:
	if bv == 0 {
		goto dA
	}
	bw = dJ
	bx = bv
J:
	al = bw
	dK = bx
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if o&255 == ia {
		goto dC
	}
	dL = 1
	dM = dK - dL
	if dM != 0 {
		al = al + dL
		dK = dM
		goto dB
	}
dA:
	dN = 0
dD:
	if dN == 0 {
		goto dE
	}
dF:
	m.StepsLeft = b - 1
	gC = Fn602(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(id))) = gC
	if gC == -9999999 {
		goto dG
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ig)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	hW = 8550539
	hX = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if hX == o&255 {
		goto dH
	}
	dq = 10
	dr = 8550540
	ds = o & 255
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(ds == hY)|0 == 0 {
		goto dI
	}
	dx = dr
	bq = dq
dJ:
	if bq == 0 {
		goto dK
	}
	br = dx
	bs = bq
K:
	ai = br
	dy = bs
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if o&255 == h0 {
		goto dM
	}
	dz = 1
	dA = dy - dz
	if dA != 0 {
		ai = ai + dz
		dy = dA
		goto dL
	}
dK:
	dB = 0
dN:
	if dB == 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	gB = Fn603(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(h3))) = gB
	if gB == -9999999 {
		goto dQ
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(aj)+188)) = 1
	V = *(*int64)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(99 < V)|base.B2i32(V == -9999999) != 0 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < h5 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	if V <= 69 {
		goto dR
	}
	*(*int64)(unsafe.Add(a, uint32(aj))) = V + 1900
	i = h
	j = e
	k = f
	l = g
	goto b
aX:
	m.StepsLeft = b - 1
	do = Fn611(m, d+-4)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if do == 0 {
		goto dS
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dp)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(dp)+8)) = base.I64_extend_i32_s(do)
	i = h
	j = e
	k = f
	l = g
	goto b
aP:
	hK = 8550539
	hL = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if hL == o&255 {
		goto dT
	}
	dc = 10
	dd = 8550540
	de = o & 255
	hM = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(de == hM)|0 == 0 {
		goto dU
	}
	dj = dd
	bl = dc
dV:
	if bl == 0 {
		goto dW
	}
	bm = dj
	bn = bl
L:
	ag = bm
	dk = bn
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if o&255 == hO {
		goto dY
	}
	dl = 1
	dm = dk - dl
	if dm != 0 {
		ag = ag + dl
		dk = dm
		goto dX
	}
dW:
	dn = 0
dZ:
	if dn == 0 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	gA = Fn602(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hR)+8)) = gA
	if gA == -9999999 {
		goto d2
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hT)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aF:
	hy = 8550539
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if hz == o&255 {
		goto d3
	}
	c0 = 10
	c1 = 8550540
	c2 = o & 255
	hA = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(c2 == hA)|0 == 0 {
		goto d4
	}
	c7 = c1
	bf = c0
d5:
	if bf == 0 {
		goto d6
	}
	bg = c7
	bh = bf
M:
	ae = bg
	c8 = bh
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if o&255 == hC {
		goto d8
	}
	c9 = 1
	da = c8 - c9
	if da != 0 {
		ae = ae + c9
		c8 = da
		goto d7
	}
d6:
	db = 0
d9:
	if db == 0 {
		goto ea
	}
eb:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kM = *(*int64)(unsafe.Add(a, uint32(hE)))
	if kM == -9999999 {
		goto ec
	}
ed:
	m.StepsLeft = b - 1
	gy = Fn602(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if gy == -9999999 {
		goto ee
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kN = *(*int64)(unsafe.Add(a, uint32(bi)))
	if kN == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	gz = 1
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = gz
	*(*int32)(unsafe.Add(a, uint32(bi)+188)) = 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hI)+16)) = gy + gz
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn484(m, hJ)
	a = m.M
	b = m.StepsLeft
	i = h
	j = e
	k = f
	l = g
	goto b
aG:
	z = d + -4
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	if base.B2i32(cZ == 32)|base.B2i32(4294967290 < uint32(cZ-14)) != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	hq = Fn502(m, cY, 8498593)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hs = Fn502(m, hr, 8496205)
	a = m.M
	b = m.StepsLeft
	if hs == 0 {
		goto n
	}
	ht = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hu = Fn502(m, ht, 8400917)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto n
	}
	hv = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hw = Fn502(m, hv, 8469661)
	a = m.M
	b = m.StepsLeft
	if hw != 0 {
		goto N
	}
n:
	hx = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hx + 2
N:
	i = h
	j = e
	k = f
	l = g
	goto b
aD:
	hg = 8550539
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if hh == o&255 {
		goto ef
	}
	cM = 10
	cN = 8550540
	cO = o & 255
	hi = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(cO == hi)|0 == 0 {
		goto eg
	}
	cT = cN
	ba = cM
eh:
	if ba == 0 {
		goto ei
	}
	bb = cT
	bc = ba
O:
	ac = bb
	cU = bc
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if o&255 == hk {
		goto ek
	}
	cV = 1
	cW = cU - cV
	if cW != 0 {
		ac = ac + cV
		cU = cW
		goto ej
	}
ei:
	cX = 0
el:
	if cX == 0 {
		goto em
	}
en:
	m.StepsLeft = b - 1
	gx = Fn602(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hn)+16)) = gx
	if gx == -9999999 {
		goto eo
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hp)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aW:
	m.StepsLeft = b - 1
	cL = Fn612(m, d+-4)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if cL == 0 {
		goto ep
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+196)) = a7
	*(*int32)(unsafe.Add(a, uint32(aa)+168)) = a7
	hf = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+128)) = hf
	*(*int32)(unsafe.Add(a, uint32(aa)+132)) = a7
	i = h
	j = e
	k = f
	l = g
	goto b
aB:
	G = G + 8
	goto aA
ep:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 520, 8497037, l1, n)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
ef:
	bb = hg
	bc = 11
	goto O
eg:
	ab = cN
	a8 = cM
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ab)))
	cP = hj ^ cO*16843009
	cQ = -2139062144
	if (16843008-cP|cP)&cQ != cQ {
		bb = ab
		bc = a8
		goto O
	}
	cR = 4
	cS = ab + cR
	a9 = a8 - cR
	if 3 < uint32(a9) {
		ab = cS
		a8 = a9
		goto eq
	}
	cT = cS
	ba = a9
	goto eh
ek:
	cX = ac
	goto el
em:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto en
eo:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 521, 8497002, l1, n)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
d3:
	bg = hy
	bh = 11
	goto M
d4:
	ad = c1
	bd = c0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ad)))
	c3 = hB ^ c2*16843009
	c4 = -2139062144
	if (16843008-c3|c3)&c4 != c4 {
		bg = ad
		bh = bd
		goto M
	}
	c5 = 4
	c6 = ad + c5
	be = bd - c5
	if 3 < uint32(be) {
		ad = c6
		bd = be
		goto er
	}
	c7 = c6
	bf = be
	goto d5
d8:
	db = ae
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 529, 8496913, l1, n)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 522, 8497204, l1, n)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dT:
	bm = hK
	bn = 11
	goto L
dU:
	af = dd
	bj = dc
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(af)))
	df = hN ^ de*16843009
	dg = -2139062144
	if (16843008-df|df)&dg != dg {
		bm = af
		bn = bj
		goto L
	}
	dh = 4
	di = af + dh
	bk = bj - dh
	if 3 < uint32(bk) {
		af = di
		bj = bk
		goto es
	}
	dj = di
	bl = bk
	goto dV
dY:
	dn = ag
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 523, 8497562, l1, n)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dS:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 524, 8497599, l1, n)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dH:
	br = hW
	bs = 11
	goto K
dI:
	ah = dr
	bo = dq
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	dt = hZ ^ ds*16843009
	du = -2139062144
	if (16843008-dt|dt)&du != du {
		br = ah
		bs = bo
		goto K
	}
	dv = 4
	dw = ah + dv
	bp = bo - dv
	if 3 < uint32(bp) {
		ah = dw
		bo = bp
		goto et
	}
	dx = dw
	bq = bp
	goto dJ
dM:
	dB = ai
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 525, 8497286, l1, n)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dR:
	*(*int64)(unsafe.Add(a, uint32(aj))) = V + 2000
	i = h
	j = e
	k = f
	l = g
	goto b
dx:
	bw = h6
	bx = 11
	goto J
dy:
	ak = dD
	bt = dC
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	dF = h9 ^ dE*16843009
	dG = -2139062144
	if (16843008-dF|dF)&dG != dG {
		bw = ak
		bx = bt
		goto J
	}
	dH = 4
	dI = ak + dH
	bu = bt - dH
	if 3 < uint32(bu) {
		ak = dI
		bt = bu
		goto eu
	}
	dJ = dI
	bv = bu
	goto dz
dC:
	dN = al
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 526, 8497249, l1, n)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dn:
	H = ih
	I = 13
	goto f
do:
	am = dP
	by = dO
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(am)))
	dR = io ^ dQ*16843009
	dS = -2139062144
	if (16843008-dR|dR)&dS != dS {
		H = am
		I = by
		goto f
	}
	dT = 4
	dU = am + dT
	bz = by - dT
	if 3 < uint32(bz) {
		am = dU
		by = bz
		goto ev
	}
	dV = dU
	bA = bz
	goto dp
ds:
	dZ = an
	goto dt
du:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn614(m, d0, 526, 8497322, l1, n)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dc:
	bE = iv
	bF = 11
	goto I
dd:
	ao = d2
	bB = d1
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ao)))
	d4 = iy ^ d3*16843009
	d5 = -2139062144
	if (16843008-d4|d4)&d5 != d5 {
		bE = ao
		bF = bB
		goto I
	}
	d6 = 4
	d7 = ao + d6
	bC = bB - d6
	if 3 < uint32(bC) {
		ao = d7
		bB = bC
		goto ew
	}
	d8 = d7
	bD = bC
	goto de
dh:
	ec = ap
	goto di
dj:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 527, 8497127, l1, n)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dm:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 528, 8554009, l1, n)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
c2:
	bJ = iF
	bK = 11
	goto H
c3:
	aq = ef
	bG = ee
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aq)))
	eh = iI ^ eg*16843009
	ei = -2139062144
	if (16843008-eh|eh)&ei != ei {
		bJ = aq
		bK = bG
		goto H
	}
	ej = 4
	ek = aq + ej
	bH = bG - ej
	if 3 < uint32(bH) {
		aq = ek
		bG = bH
		goto ex
	}
	el = ek
	bI = bH
	goto c4
c7:
	ep = ar
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto da
db:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 527, 8497127, l1, n)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
cK:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 529, 8496861, l1, n)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kP = *(*int64)(unsafe.Add(a, uint32(er)+24))
	bL = er
	W = kP
	goto cL
cN:
	K = iQ
	L = 5
	goto e
cO:
	as = eu
	bN = et
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(as)))
	ew = iX ^ ev*16843009
	ex = -2139062144
	if (16843008-ew|ew)&ex != ex {
		K = as
		L = bN
		goto e
	}
	ey = 4
	ez = as + ey
	bO = bN - ey
	if 3 < uint32(bO) {
		as = ez
		bN = bO
		goto ey
	}
	eA = ez
	bP = bO
	goto cP
cS:
	eE = at
	goto cT
cU:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J + eF
	bM = bM + eF
	goto cM
cV:
	gH = -12
	goto cW
cX:
	gJ = gI
	goto cY
cZ:
	gK = gH
	goto c0
c1:
	if bQ == 109 {
		cz = au
		goto k
	}
	if bQ != 77 {
		goto m
	}
	cz = au
	goto k
cz:
	bV = i2
	bW = 11
	goto G
cA:
	av = eI
	bS = eH
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(av)))
	eK = i5 ^ eJ*16843009
	eL = -2139062144
	if (16843008-eK|eK)&eL != eL {
		bV = av
		bW = bS
		goto G
	}
	eM = 4
	eN = av + eM
	bT = bS - eM
	if 3 < uint32(bT) {
		av = eN
		bS = bT
		goto ez
	}
	eO = eN
	bU = bT
	goto cB
cE:
	eS = aw
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto cH
eA:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eT)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(eT)+32)) = gL
	i = h
	j = e
	k = f
	l = g
	goto b
cI:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i9 == 2 {
		goto eA
	}
	goto cJ
co:
	b0 = jb
	b1 = 11
	goto F
cp:
	ax = eV
	bX = eU
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(ax)))
	eX = je ^ eW*16843009
	eY = -2139062144
	if (16843008-eX|eX)&eY != eY {
		b0 = ax
		b1 = bX
		goto F
	}
	eZ = 4
	e0 = ax + eZ
	bY = bX - eZ
	if 3 < uint32(bY) {
		ax = e0
		bX = bY
		goto eB
	}
	e1 = e0
	bZ = bY
	goto cq
ct:
	e5 = ay
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto cw
eC:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(e6)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(e6)+40)) = gM
	i = h
	j = e
	k = f
	l = g
	goto b
cx:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ji == 2 {
		goto eC
	}
	goto cy
cd:
	b5 = jk
	b6 = 11
	goto E
ce:
	az = e8
	b2 = e7
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(az)))
	fa = jn ^ e9*16843009
	fb = -2139062144
	if (16843008-fa|fa)&fb != fb {
		b5 = az
		b6 = b2
		goto E
	}
	fc = 4
	fd = az + fc
	b3 = b2 - fc
	if 3 < uint32(b3) {
		az = fd
		b2 = b3
		goto eD
	}
	fe = fd
	b4 = b3
	goto cf
ci:
	fi = aA
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto cl
eE:
	m.StepsLeft = b - 1
	lq = Fn6078(m, float64(10), base.F64_convert_i32_s(6-fj))
	a = m.M
	b = m.StepsLeft
	jt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jt)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(lq, base.F64_convert_i64_s(gN)))
	i = h
	j = e
	k = f
	l = g
	goto b
cm:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fj = jr - n
	if 0 < fj {
		goto eE
	}
	goto cn
b2:
	ca = ju
	cb = 11
	goto D
b3:
	aB = fl
	b7 = fk
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aB)))
	fn = jx ^ fm*16843009
	fo = -2139062144
	if (16843008-fn|fn)&fo != fo {
		ca = aB
		cb = b7
		goto D
	}
	fp = 4
	fq = aB + fp
	b8 = b7 - fp
	if 3 < uint32(b8) {
		aB = fq
		b7 = b8
		goto eF
	}
	fr = fq
	b9 = b8
	goto b4
b7:
	fv = aC
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto ca
eG:
	m.StepsLeft = b - 1
	lr = Fn6078(m, float64(10), base.F64_convert_i32_s(3-fw))
	a = m.M
	b = m.StepsLeft
	jD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jD)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(lr, base.F64_convert_i64_s(gO)), float64(1000)))
	i = h
	j = e
	k = f
	l = g
	goto b
cb:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fw = jB - n
	if 0 < fw {
		goto eG
	}
	goto cc
eH:
	i = h
	j = e
	k = f
	l = g
	goto b
d:
	goto eH
b1:
	if aD != 226 {
		goto d
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if jF != 128 {
		goto d
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if jG != 175 {
		goto d
	}
	cc = 3
	goto C
bP:
	N = jI
	O = 13
	goto c
bQ:
	aE = fA
	cd = fz
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aE)))
	fC = jP ^ fB*16843009
	fD = -2139062144
	if (16843008-fC|fC)&fD != fD {
		N = aE
		O = cd
		goto c
	}
	fE = 4
	fF = aE + fE
	ce = cd - fE
	if 3 < uint32(ce) {
		aE = fF
		cd = ce
		goto eI
	}
	fG = fF
	cf = ce
	goto bR
bU:
	fK = aF
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto bX
bZ:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cg
	jV = *(*int32)(unsafe.Add(a, uint32(p)+64))
	m.StepsLeft = b - 1
	jW = Fn481(m, X, jV, Q+12, cg, cg)
	a = m.M
	b = m.StepsLeft
	kQ = *(*int64)(unsafe.Add(a, uint32(p)+176))
	kR = int64(*(*int32)(unsafe.Add(a, uint32(Q)+12)))
	m.StepsLeft = b - 1
	Fn460(m, p, kQ+kR)
	a = m.M
	b = m.StepsLeft
	goto B
bY:
	m.StepsLeft = b - 1
	Fn460(m, p, base.I64_extend_i32_s(int32(0))+(X+base.I64_extend_i32_s(P)))
	a = m.M
	b = m.StepsLeft
	goto B
bN:
	R = R + 8
	goto bM
bO:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 534, 8497853, l1, n)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bL:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 534, 8497435, l1, n)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bx:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1970
	goto by
bz:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
	goto bA
bB:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	goto bE
bF:
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	goto bG
bH:
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	goto bI
bJ:
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	goto bK
bv:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 535, 8502251, l1, n)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bw:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 536, 8497163, l1, n)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	i = fQ
	j = e
	k = f
	l = g
	goto b
bo:
	aJ = j2
	aK = 19
	goto l
bp:
	aI = fS
	ci = fR
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	fU = j7 ^ fT*16843009
	fV = -2139062144
	if (16843008-fU|fU)&fV != fV {
		aJ = aI
		aK = ci
		goto l
	}
	fW = 4
	fX = aI + fW
	cj = ci - fW
	if 3 < uint32(cj) {
		aI = fX
		ci = cj
		goto eJ
	}
	fY = fX
	ck = cj
	goto bq
bt:
	f2 = aL
	goto bu
bm:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 541, 8497364, l1, n)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = -9999999
	goto b
bj:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 542, 8497522, l1, n)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	i = h
	j = e
	k = -9999999
	l = g
	goto b
bk:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 543, 8553261, l1, n)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	goto bl
bg:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 544, 8497476, l1, n)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	i = h
	j = -9999999
	k = f
	l = g
	goto b
bh:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 545, 8551791, l1, n)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto bi
bf:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 514, 8482023, l1, n)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
P:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(cn)+68)) = f7
	*(*int64)(unsafe.Add(a, uint32(cn)+212)) = 4294967297
	m.StepsLeft = b - 1
	kr = Fn6128(m, n+1, f7, 10)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f8)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(f8)+56)) = kr * f6
	i = h
	j = e
	k = f
	l = g
	goto b
eK:
	f6 = -60
	goto P
bd:
	aM = n + 1
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aM
	kp = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if uint32(kp-48) < 10 {
		aM = aM + 1
		goto eL
	}
	switch a4 - 43 {
	case 0:
		f6 = 60
		goto P
	default:
		goto be
	case 2:
		goto eK
	}
a6:
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 537, 8470249, l1, n)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto a7
U:
	m.StepsLeft = b - 1
	Fn617(m, d+-52, 282, 8516504, l1, q)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto V
ab:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	k2 = *(*int64)(unsafe.Add(a, uint32(s)))
	if k2 == -9999999 {
		goto eM
	}
eN:
	k3 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if k3 == -9999999 {
		goto eO
	}
eP:
	k4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if k4 == -9999999 {
		goto eQ
	}
eR:
	k5 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if k5 == -9999999 {
		goto eS
	}
eT:
	k6 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	if k6 == -9999999 {
		goto eU
	}
eV:
	k7 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	if k7 == -9999999 {
		goto eW
	}
eX:
	k8 = *(*int64)(unsafe.Add(a, uint32(s)+48))
	if k8 == -9999999 {
		goto eY
	}
eZ:
	aN = 0
	goto j
aa:
	ge = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = ge
	gQ = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gQ
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(u))) = 1970
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = aS
	aN = ge
	goto j
Z:
	S = S + 8
	goto Y
eM:
	*(*int64)(unsafe.Add(a, uint32(s))) = 1970
	goto eN
eO:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
	goto eP
eQ:
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 1
	goto eR
eS:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	goto eT
eU:
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 0
	goto eV
eW:
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	goto eX
eY:
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = 0
	goto eZ
ad:
	la = *(*int64)(unsafe.Add(a, uint32(w)+32))
	if la != -9999999 {
		goto Q
	}
	lb = *(*int64)(unsafe.Add(a, uint32(w)+40))
	if lb != -9999999 {
		goto Q
	}
	lc = *(*int64)(unsafe.Add(a, uint32(w)+48))
	if lc == -9999999 {
		cq = w
		goto t
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = kz
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(aO)+32)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = kA
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(aP)+40)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	U = kB
	goto ai
o:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gY = *(*int64)(unsafe.Add(a, uint32(cx)+24))
	if gY == -9999999 {
		goto g
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(cx)+32))
	if gZ == -9999999 {
		goto g
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(cx)+40))
	if g0 == -9999999 {
		goto g
	}
	g1 = 60
	if base.B2i32(uint64(gY) < 24)&base.B2i32(uint64(gZ) < uint64(g1))&base.B2i32(uint64(g0) < uint64(g1)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn617(m, d+-52, 258, 8499077, l1, q)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
g:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g2 = *(*int64)(unsafe.Add(a, uint32(cy)))
	if g2 == -9999999 {
		goto h
	}
	cE = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	if cE == -9999999 {
		goto h
	}
	cF = *(*int64)(unsafe.Add(a, uint32(cy)+16))
	if cF == -9999999 {
		goto h
	}
	if base.B2i32(uint64(cE-13) < 18446744073709551604)|base.B2i32(cF <= 0) != 0 {
		goto e0
	}
	m.StepsLeft = b - 1
	lp = Fn454(m, g2, cE)
	a = m.M
	b = m.StepsLeft
	gl = base.B2i32(cF <= lp)
e1:
	if gl != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn617(m, d+-52, 259, 8499049, l1, q)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
h:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	Fn497(m, gm)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
e3:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.G0 = c - -64
	goto ac
u:
	gk = -9999999
	if base.B2i32(f == gk)&base.B2i32(e == gk) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn617(m, d+-52, 259, 8499049, l1, q)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto o
aj:
	cr = -9999999
	if base.B2i32(base.B2i32(f != cr)|base.B2i32(g != cr) == 0)&base.B2i32(e == cr) != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn614(m, d+-52, 549, 8500133, l1, q)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto ak
am:
	gf = 1
	goto an
ao:
	gg = 1
	goto ap
aq:
	gT = cA - gR
	goto ar
at:
	ct = gi
	E = aT
	aV = aU
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct&1 != 0 {
		goto e5
	}
	cB = 365
e6:
	if cB < aV {
		goto e7
	}
	if ct&1 != 0 {
		goto e8
	}
	gj = 8643620
e9:
	cu = gj
	cC = 1
	aW = aV
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(C+8))) = cC
	gV = int64(*(*int32)(unsafe.Add(a, uint32(cu))))
	if gV < aW {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(C+16))) = aW
	goto o
p:
	ct = cv
	E = E + 1
	aV = aV - cB
	goto e4
e5:
	cB = 366
	goto e6
e7:
	*(*int64)(unsafe.Add(a, uint32(C))) = E
	if base.B2i32(E&3 == 0) == 0 {
		goto fc
	}
	lm = base.I64_rem_s(E, int64(100))
	if base.B2i32(lm == 0) == 0 {
		goto fd
	}
	ln = base.I64_rem_s(E, int64(400))
	cv = base.B2i32(ln == 0)
	goto p
fc:
	cv = 0
	goto p
fd:
	cv = 1
	goto p
e8:
	gj = 8643556
	goto e9
fb:
	cu = cu + 4
	cC = cC + 1
	aW = aW - gV
	goto fa
au:
	cw = 0
	cD = 365
	goto x
av:
	cw = 1
	cD = 366
	goto x
aw:
	gX = 366
	goto ax
e0:
	gl = 0
	goto e1
e2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = gm
	goto e3
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, eP, c, cB, eQ, e, aU, x, cC, u, eR, eS, bo, bp, bq, br int32
	var D, L, N, E, ao, aV, aW, cD, bs, aX, bt, cE, ab, eT, bu, eU int32
	var cF, cG, cH, cI, bv, cJ, cK, aY, aZ, ac, T, ap, a0, a1, cL, eV int32
	var eW, bw, cM, eX, aq, bx, cN, cO, cP, by, O, cQ, ar, cR, cS, a2 int32
	var cT, cU, bz, cV, cW, cX, eY, eZ, cY, e0, e1, e2, cZ, a3, c0, c1 int32
	var e3, as, c2, c3, e4, c4, c5, c6, e5, c7, ad, c8, e6, e7, c9, ae int32
	var da, db, e8, at, e9, fa, fb, bA, dc, bB, bC, dd, de, fc, bD, bE int32
	var df, dg, fd, dh, fe, ff, fg, fh, fi, di, dj, dk, dl, dm, fj, fk int32
	var fl, fm, dn, do, af, au, y, z, P, A, ag, av, bF, a4, bG, bH int32
	var a5, dp, dq, fn, fo, bI, fp, dr, d, a6, bJ, v, ds, fq, fr, dt int32
	var du, fs, a7, aw, w, dv, dw, ft, a8, ah, bK, dx, dy, ax, fu, fv int32
	var fw, fx, dz, dA, dB, dC, q, i, t, g, h, dD, dE, bL, bM, dF int32
	var dG, fy, f, bN, bO, bP, bQ, dH, bR, dI, dJ, ai, dK, dL, ay, fz int32
	var fA, fB, az, aA, fC, dM, fD, fE, bS, fF, U, a9, bT, dN, ba, fG int32
	var bU, dO, bV, bW, bX, bY, dP, bZ, aB, b0, dQ, dR, aC, fH, dS, fI int32
	var fJ, aD, bb, dT, dU, dV, dW, dX, b1, V, I, W, X, bc, bd, dY int32
	var fK, b2, fL, dZ, d0, d1, b3, b4, b5, be, d2, d3, d4, d5, aE, d6 int32
	var bf, b6, b7, bg, b8, fM, d7, fN, b9, fO, d8, d9, ea, eb, ec, ed int32
	var Y, fP, fQ, ee, ef, aF, fR, fS, fT, aG, aH, fU, eg, fV, fW, eh int32
	var ei, ej, aj, B, ca, cb, bh, cc, cd, aI, aJ, ek, el, fX, ak, al int32
	var Z, em, ce, fY, en, eo, cf, aK, ep, fZ, eq, er, aL, f0, f1, f2 int32
	var f3, aM, f4, f5, f6, es, et, aa, r, j, Q, J, cg, eu, ev, bi int32
	var ch, ew, ci, R, S, cj, ck, f7, K, F, G, s, cl, f8, ex, H int32
	var cm, cn, aN, f9, ey, ga, gb, ez, eA, co, aO, gc, gd, ge, aP, gf int32
	var bj, gg, bk, gh, bl, gi, cp, am, eB, eC, eD, eE, cq, eF, eG, eH int32
	var cr, eI, eJ, gj, aQ, an, aR, gk, eK, gl, gm, eL, eM, cs, aS, gn int32
	var gp, gq, gr, eN, gs, bm, gt, k, l, n, o, p, eO, ct, cu, cv int32
	var cw, cx, cy, gu, bn, gv, cz, gw, aT int32
	var cA float64
	_, _, _, _, _ = eV, fg, fG, f5, ga
	C = 0
	eP = m.G0
	c = eP - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	cB = c + 88
	eQ = m.G0
	e = eQ - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l1
	if l2 < C {
		goto V
	}
	aU = C
W:
	x = l2 - aU
	cC = 0
	if cC < x {
		goto X
	}
	u = cC
Y:
	if u < 17 {
		goto Z
	}
	m.StepsLeft = b - 1
	eR = Fn4613(m, 4, u, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bo = eR
	bp = u
aa:
	bq = bp
	br = bo
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq != 0 {
		goto ac
	}
	D = l1
	L = bo
	N = bp
	E = C
	ao = C
	aV = C
	aW = C
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cD != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = D
	if E != 0 {
		goto ae
	}
	cS = ao
af:
	if u != 0 {
		goto ag
	}
	a2 = cS
ah:
	if cB != 0 {
		goto ai
	}
aj:
	cT = 0
	if cT < a2 {
		goto ak
	}
	cU = cT
al:
	bz = L
	cV = cU + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = cV - 1
	if cW == 0 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 2 <= cX {
		goto ao
	}
	if cX|E != 0 {
		bz = bz + 4
		cV = cW
		goto am
	}
	m.StepsLeft = b - 1
	Fn4555(m, 8417693, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
e:
	dd = -2
	if L == e - -64 {
		bD = dd
		goto t
	}
	de = dd
ap:
	m.StepsLeft = b - 1
	Fn4610(m, L)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bD = de
t:
	m.G0 = e + 144
	if bD != 0 {
		goto aq
	}
	fg = base.B2i32(x <= 0)
	if x <= 0 {
		goto ar
	}
	dn = aU - 1
as:
	if x <= 0 {
		goto at
	}
	do = aU
au:
	af = l1
	au = do
	y = l0
	z = C
	P = C
	A = C
	ag = C
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if av == 0 {
		goto g
	}
	bF = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bF
	if base.B2i32(av != 32)&base.B2i32(uint32(base.I32_extend8_s(av)-14) < 4294967291) == 0 {
		goto aw
	}
	if av != 37 {
		goto u
	}
	bH = af + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bH
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if a5 == 37 {
		goto u
	}
	if a5 == 42 {
		goto ax
	}
	dq = 0
	if 9 < uint32((a5-48)&255) {
		goto v
	}
	m.StepsLeft = b - 1
	fn = Fn6127(m, bF, c+84, 10)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if fp != 36 {
		goto v
	}
	dr = bI + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dr
	d = fn + dn
	a6 = dr
	bJ = bI + 1
	v = dq
w:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if uint32((ds-48)&255) <= 9 {
		goto ay
	}
	a7 = ds
	aw = a6
	w = 0
az:
	dv = a7 & 255
	switch dv - 104 {
	case 0, 4:
		goto aA
	case 1, 2, 3:
		a8 = a7
		ah = aw
		goto x
	default:
	}
	if dv != 76 {
		a8 = a7
		ah = aw
		goto x
	}
aA:
	dw = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dw
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a8 = ft
	ah = dw
x:
	bK = a8 & 255
	switch bK - 91 {
	case 0:
		goto aB
	case 1, 2, 3, 4, 5, 6, 7, 13, 15, 16, 17, 18, 21, 22, 23, 25, 27, 28:
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	case 8:
		goto aC
	case 9:
		goto y
	case 10, 11, 12:
		goto z
	case 14:
		goto aD
	case 19:
		goto aE
	case 20:
		goto aF
	case 24:
		dz = z
		dA = A
		goto A
	case 26:
		goto aG
	case 29:
		goto aH
	default:
	}
	switch bK - 68 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if bK != 88 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
aH:
	q = w
	i = 16
	t = v
	g = 105
	h = 307
c:
	dD = 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dE == 0 {
		bn = dD
		goto j
	}
	if t&1 != 0 {
		f = y
		goto B
	}
	bL = dE
	bM = y
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = bL & 255
	if dF == 0 {
		bn = dD
		goto j
	}
	if base.B2i32(dF != 32)&base.B2i32(uint32(base.I32_extend8_s(bL)-14) < 4294967291) != 0 {
		f = bM
		goto B
	}
	dG = bM + 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	bL = fy
	bM = dG
	goto aI
h:
	m.G0 = c + 96
	m.StepsLeft = b
	return aT
V:
	aU = 256
	goto W
X:
	u = x
	goto Y
Z:
	bo = e - -64
	bp = 16
	goto aa
a:
	m.StepsLeft = b
	return 0
ac:
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bq = bq - 1
	br = br + 4
	goto ab
C:
	dg = bE + T<<2
	fd = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = fd + dh
	fe = *(*int32)(unsafe.Add(a, uint32(e)+140))
	D = fe
	L = bE
	N = df
	E = ac
	ao = T + dh
	aV = ap
	aW = a0
	goto i
D:
	if a1 != 0 {
		D = c9
		E = ac
		ao = T
		aV = ap
		aW = a0
		goto i
	}
	if T < N {
		bE = L
		df = N
		goto C
	}
	if ac != 0 {
		goto aJ
	}
	ae = N + 16
aK:
	if e - -64 == L {
		goto aL
	}
	m.StepsLeft = b - 1
	fa = Fn4611(m, L, ae<<2)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bA = fa
aM:
	if N < ae {
		goto aN
	}
	dc = N
aO:
	bB = dc - N
	bC = bA + N<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB != 0 {
		goto aQ
	}
	bE = bA
	df = ae
	goto C
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	c9 = ad
	goto D
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_extend8_s(ar)
	m.StepsLeft = b - 1
	Fn4555(m, 8566144, e+32)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto e
k:
	m.StepsLeft = b - 1
	Fn4555(m, 8471998, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto e
E:
	if c2&255 != 93 {
		goto aT
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if e4 == 0 {
		goto k
	}
	c4 = as + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c4
	c5 = as
	c6 = c4
aU:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	c7 = e5
	ad = c6
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c7&255 == 93 {
		goto aR
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c8 != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	goto k
aX:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	as = a3
	c2 = e3
	c3 = O
	goto E
F:
	c9 = O
	goto D
aY:
	if base.B2i32(ar == 88)|base.B2i32(uint32(ar-68) < 2) != 0 {
		goto F
	}
	if ar != 91 {
		goto aS
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cZ == 0 {
		goto k
	}
	a3 = O + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = a3
	if cZ != 94 {
		goto aX
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if c0 == 0 {
		goto k
	}
	c1 = O + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c1
	as = c1
	c2 = c0
	c3 = a3
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8417808
	m.StepsLeft = b - 1
	Fn4555(m, 8435481, e+48)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto e
aZ:
	m.StepsLeft = b - 1
	Fn4555(m, 8417855, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8490826
	m.StepsLeft = b - 1
	Fn4555(m, 8435481, e+16)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto e
a0:
	if ap == 0 {
		goto aZ
	}
	goto o
ad:
	bs = D + 1
	if cD != 37 {
		D = bs
		goto i
	}
	aX = D + 2
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if bt == 37 {
		D = aX
		goto i
	}
	if bt == 42 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aX
	if 9 < uint32(base.I32_extend8_s(bt)-48) {
		goto H
	}
	m.StepsLeft = b - 1
	ab = Fn6127(m, bs, e+136, 10)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+136))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if eU != 36 {
		goto H
	}
	cF = bu + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cF
	if aW != 0 {
		goto G
	}
	cG = 0
	if base.B2i32(u != cG)&base.B2i32(u < ab)|base.B2i32(ab <= cG) != 0 {
		goto o
	}
	if u == 0 {
		goto a2
	}
	cI = E
a3:
	bv = 1
	cJ = 0
	aY = cF
	aZ = bu + bv
	ac = cI
	T = ab - bv
	ap = bv
	a0 = cJ
	a1 = cJ
I:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32((cL-48)&255) <= 9 {
		goto a4
	}
	aq = aY
	bx = aZ
	cN = cL
a5:
	cO = cN & 255
	switch cO - 104 {
	case 0, 4:
		goto J
	case 1, 2, 3:
		by = bx
		O = aq
		goto K
	default:
	}
	if cO == 76 {
		goto J
	}
	by = bx
	O = aq
K:
	cQ = 0
	if base.B2i32(base.B2i32(u == cQ)|a1 == cQ)&base.B2i32(u <= T) != 0 {
		goto a0
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	cR = ar - 99
	if base.B2i32(21 < uint32(cR))|base.B2i32(int32(1)<<(uint(cR)%32)&2431071 == 0) != 0 {
		goto aY
	}
	goto F
a1:
	cE = D + 3
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cE
	aY = cE
	aZ = aX
	ac = E
	T = ao
	ap = aV
	a0 = aW
	a1 = 1
	goto I
H:
	if aV != 0 {
		goto G
	}
	cK = 0
	aY = aX
	aZ = bs
	ac = E
	T = ao
	ap = cK
	a0 = 1
	a1 = cK
	goto I
a2:
	if 255 < uint32(ab) {
		goto o
	}
	if ab < E {
		goto a6
	}
	cH = ab
a7:
	cI = cH
	goto a3
a6:
	cH = E
	goto a7
a4:
	m.StepsLeft = b - 1
	eV = Fn6127(m, aY-1, e+140, 10)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+140))
	cM = bw + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cM
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	aq = cM
	bx = bw
	cN = eX
	goto a5
J:
	cP = aq + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cP
	by = aq
	O = cP
	goto K
ae:
	cS = E
	goto af
ag:
	a2 = u
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(cB))) = a2
	goto aj
ak:
	cU = a2
	goto al
an:
	cY = 0
	if L != e - -64 {
		de = cY
		goto ap
	}
	bD = cY
	goto t
ao:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8417747
	m.StepsLeft = b - 1
	Fn4555(m, 8435481, e)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto e
aT:
	c5 = c3
	c6 = as
	goto aU
aW:
	c7 = c8
	ad = ad + 1
	goto aV
aJ:
	ae = ac
	goto aK
aL:
	da = 0
	m.StepsLeft = b - 1
	db = Fn4613(m, ae, 4, da)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	at = da
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 64 {
		bA = db
		goto aM
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e - -64 + at)))
	*(*int32)(unsafe.Add(a, uint32(at+db))) = e9
	at = at + 4
	goto a8
aN:
	dc = ae
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bB = bB - 1
	bC = bC + 4
	goto aP
aq:
	m.StepsLeft = b - 1
	Fn899(m, u, l4)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aT = -2
	goto h
ar:
	m.StepsLeft = b - 1
	fh = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4))) = fh
	di = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dj = 0
	if dj < di {
		goto a9
	}
	dk = dj
ba:
	dl = dk + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = dl - 1
	if dm == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	fj = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	fk = Fn4465(m, fj, c+16)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk != 0 {
		dl = dm
		goto bb
	}
	m.StepsLeft = b - 1
	Fn4352(m, l4)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aT = -1
	goto h
a9:
	dk = di
	goto ba
bc:
	dn = -1
	goto as
at:
	do = 0
	goto au
g:
	cz = 0
	if x <= cz {
		aT = cz
		goto h
	}
	m.StepsLeft = b - 1
	Fn4337(m, l4)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	aT = cz
	goto h
bd:
	if base.B2i32(bn == 0)|ag != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn899(m, u, l4)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	aT = -1
	goto h
j:
	goto bd
p:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = gu
	au = ct
	y = cu
	z = cv
	P = cw
	A = cx
	ag = cy
	goto av
aw:
	a4 = y
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if base.B2i32(bG != 32)&base.B2i32(uint32(base.I32_extend8_s(bG)-14) < 4294967291) != 0 {
		ct = au
		cu = a4
		cv = z
		cw = P
		cx = A
		cy = ag
		goto p
	}
	if bG == 0 {
		goto g
	}
	a4 = a4 + 1
	goto be
u:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eO == 0 {
		goto bf
	}
	if eO != av {
		goto g
	}
	ct = au
	cu = y + 1
	cv = z
	cw = P
	cx = A
	cy = ag
	goto p
ax:
	dp = af + 3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dp
	d = au
	a6 = dp
	bJ = bH
	v = 2
	goto w
v:
	d = au
	a6 = bH
	bJ = bF
	v = dq
	goto w
ay:
	m.StepsLeft = b - 1
	fq = Fn6127(m, a6-1, c+92, 10)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+92))
	du = dt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = du
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	a7 = fs
	aw = du
	w = fq
	goto az
b:
	ct = k
	cu = l
	cv = n
	cw = o
	cx = p
	cy = ag + 1
	goto p
aB:
	q = w
	i = z
	t = v | 1
	g = 91
	h = A
	goto c
aC:
	dB = 1
	if uint32(w) <= uint32(dB) {
		goto bg
	}
	dC = w
bh:
	q = dC
	i = z
	t = v | 1
	g = 115
	h = A
	goto c
A:
	q = w
	i = dz
	t = v
	g = a8
	h = dA
	goto c
aD:
	dz = 0
	dA = 307
	goto A
z:
	q = w
	i = z
	t = v
	g = 102
	h = A
	goto c
aG:
	q = w
	i = 10
	t = v | 4
	g = 105
	h = 308
	goto c
aF:
	q = w
	i = 8
	t = v
	g = 105
	h = 307
	goto c
y:
	q = w
	i = 10
	t = v
	g = 105
	h = 307
	goto c
aE:
	if a5 == 42 {
		k = d
		l = y
		n = z
		o = P
		p = A
		goto b
	}
	dx = 0
	dy = base.B2i32(x <= dx)
	if base.B2i32(dy == dx)&base.B2i32(l2 <= d) != 0 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
	if dy == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn2857(m, l4, d, y-l0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
L:
	k = d + 1
	l = y
	n = z
	o = P
	p = A
	goto b
bi:
	ax = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fu = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if fu != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn4338(m, ax+8)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = y - l0
	goto L
bj:
	m.StepsLeft = b - 1
	Fn2897(m, ax, y-l0)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto L
bg:
	dC = dB
	goto bh
B:
	bN = g & 255
	switch bN - 99 {
	case 0:
		goto bk
	case 1, 2, 4, 5:
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	case 3:
		goto bl
	case 6:
		goto bm
	default:
	}
	if bN == 91 {
		goto bn
	}
	if bN != 115 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	if q != 0 {
		goto bo
	}
	bO = -1
bp:
	bP = 0
	bQ = f
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bP + f
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if bR == 0 {
		goto br
	}
	if base.B2i32(bR == 32)|base.B2i32(4294967290 < uint32(base.I32_extend8_s(bR)-14)) != 0 {
		ai = dH
		goto M
	}
	dI = 1
	dJ = bP + dI
	if bO != dJ {
		bP = dJ
		bQ = bQ + dI
		goto bq
	}
	ai = f + bO
M:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ai
	if t&2 != 0 {
		bm = d
		goto q
	}
	dK = 0
	dL = base.B2i32(x <= dK)
	if base.B2i32(dL == dK)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if dL == 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn2859(m, l4, d, f, ai-f)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
N:
	bm = d + 1
q:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	k = bm
	l = gt
	n = i
	o = g
	p = h
	goto b
O:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	bn = base.B2i32(gs == 0)
	goto j
bm:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(es)
	if uint32(q+-64) < 4294967233 {
		goto bt
	}
	et = q
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 16
	aa = es
	r = t | 112
	j = i
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = f + aa
	J = c + 16 + aa
	if aa == et {
		K = J
		F = r
		G = Q
		s = j
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch cg - 43 {
	case 0, 2:
		goto bw
	case 1, 3, 4, 15, 16, 17, 18, 19, 20, 21, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		K = J
		F = r
		G = Q
		s = j
		goto d
	case 5:
		goto bx
	case 6, 7, 8, 9, 10, 11, 12:
		goto by
	case 13, 14:
		goto bz
	case 22, 23, 24, 25, 26, 27, 54, 55, 56, 57, 58, 59:
		goto bA
	case 45:
		goto bB
	default:
	}
	if cg != 120 {
		K = J
		F = r
		G = Q
		s = j
		goto d
	}
bB:
	if base.B2i32(r&128 == 0)|base.B2i32(aa != 1) != 0 {
		K = J
		F = r
		G = Q
		s = j
		goto d
	}
	R = 16
	S = r & -129
f:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cg)
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = J + cj
	ck = aa + cj
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+f+cj))))
	if f7 != 0 {
		aa = ck
		r = S
		j = R
		goto bv
	}
	K = c + 16 + ck
	F = S
	G = ck + f
	s = R
d:
	if F&32 != 0 {
		eN = G
		goto O
	}
	cl = K - 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if f8|32 != 120 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cl
	ex = cl
	H = G - 1
bD:
	if F&2 != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(cm)
	cn = c + 16
	m.StepsLeft = b - 1
	aN = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, cn, cm, s)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ey = 0
	if base.B2i32(F&4 == cm)|base.B2i32(ey <= aN) == ey {
		goto bE
	}
	eL = 0
	eM = base.B2i32(x <= eL)
	if base.B2i32(eM == eL)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	cs = d + 1
	if eM == 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	Fn2857(m, l4, d, aN)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	k = cs
	l = H
	n = s
	o = g
	p = h
	goto b
bl:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(eh)
	if uint32(q+-64) < 4294967233 {
		goto bG
	}
	ei = q
bH:
	ej = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ej
	aj = eh
	B = t | 816
	ca = f
	cb = ej
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ei == aj {
		goto l
	}
	bh = c + 16 + aj
	cc = aj + f
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	switch cd - 43 {
	case 0, 2:
		goto bJ
	case 1, 4, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		ak = bh
		al = B
		Z = cc
		goto r
	case 3:
		goto bK
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bL
	case 26:
		goto bM
	default:
	}
	if cd != 101 {
		ak = bh
		al = B
		Z = cc
		goto r
	}
bM:
	if B&544 != 512 {
		goto l
	}
	aI = B&-817 | 48
s:
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cd)
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bh + aJ
	ek = aj + aJ
	el = ca + aJ
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aj+f+aJ))))
	if fX != 0 {
		aj = ek
		B = aI
		ca = el
		cb = cb + aJ
		goto bI
	}
	ak = c + 16 + ek
	al = aI
	Z = el
r:
	if al&32 == 0 {
		goto bN
	}
	if al&512 != 0 {
		eN = Z
		goto O
	}
	em = 1
	ce = ak - em
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ce
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fY|32 == 101 {
		cf = ce
		aK = Z - em
		goto P
	}
	en = 2
	eo = ak - en
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eo
	cf = eo
	aK = Z - en
P:
	if al&2 != 0 {
		k = d
		l = aK
		n = i
		o = g
		p = h
		goto b
	}
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(ep)
	m.StepsLeft = b - 1
	cA = Fn92(m, c+16, ep)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	eq = 0
	er = base.B2i32(x <= eq)
	if base.B2i32(er == eq)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = aK
		n = i
		o = g
		p = h
		goto b
	}
	if er == 0 {
		goto bO
	}
	f3 = m.G0
	aM = f3 - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(aM))) = cA
	f4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	f5 = Fn4467(m, f4, d, aM)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.G0 = aM + 16
Q:
	k = d + 1
	l = aK
	n = i
	o = g
	p = h
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bS != 94 {
		goto bP
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	U = ah + 1
	a9 = fF
bQ:
	if q != 0 {
		goto bR
	}
	bT = -1
bS:
	dN = U + 2
	ba = U + 1
	fG = base.B2i32(a9&255 == 93)
	if a9&255 == 93 {
		goto bT
	}
	bU = ba
bU:
	if a9&255 == 93 {
		goto bV
	}
	dO = U
bW:
	bW = bU
	bY = bU + (U ^ -1)
	bZ = dO
	b0 = 0
	bV = bW
	bX = bY
	dP = bZ
	aB = b0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ != 45 {
		goto bY
	}
	dT = aB + 1
bZ:
	dU = 1
	bW = bV + dU
	bY = bX + dU
	bZ = bV
	b0 = dT
	bV = bW
	bX = bY
	dP = bZ
	aB = b0
	goto bX
bo:
	bO = q
	goto bp
br:
	ai = bQ
	goto M
bs:
	ay = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fz = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if fz != 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn4338(m, ay+8)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	az = ai - f
	m.StepsLeft = b - 1
	aA = Fn4609(m, az&-8+24)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 94489280513
	dM = aA + 16
	if az != 0 {
		goto b1
	}
b2:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(az+dM))) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aA
	goto N
b0:
	m.StepsLeft = b - 1
	Fn2902(m, ay, f, ai-f)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto N
b1:
	base.MemoryCopy(m, dM, f, az)
	goto b2
bP:
	U = ah
	a9 = bS
	goto bQ
bR:
	bT = q
	goto bS
bT:
	bU = dN
	goto bU
bV:
	dO = ba
	goto bW
R:
	b1 = dV
	V = dW
	I = dX
	W = bb
	X = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if bc != 93 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	d2 = 0
	if d2 < X {
		goto b5
	}
	d3 = d2
b6:
	d4 = 0
	if d4 < I {
		goto b7
	}
	d5 = d4
b8:
	aE = f
	d6 = bT
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if bf == 0 {
		Y = aE
		goto S
	}
	b6 = d5
	b7 = aC
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 == 0 {
		goto cb
	}
	b9 = 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fO != bf&255 {
		b6 = b6 - b9
		b7 = b7 + b9
		goto ca
	}
	d8 = b9
cc:
	d9 = d8
	ea = 0
cd:
	if bS == 94 {
		goto ce
	}
	eb = d9
cf:
	if eb == 0 {
		Y = aE
		goto S
	}
	ec = 1
	ed = d6 - ec
	if ed != 0 {
		aE = aE + ec
		d6 = ed
		goto b9
	}
	Y = f + bT
S:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Y
	m.StepsLeft = b - 1
	Fn4610(m, aC)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if aD != 0 {
		goto cg
	}
ch:
	if f == Y {
		goto g
	}
	if t&2 != 0 {
		bm = d
		goto q
	}
	ee = 0
	ef = base.B2i32(x <= ee)
	if base.B2i32(ef == ee)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if ef == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn2859(m, l4, d, f, Y-f)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
T:
	bm = d + 1
	goto q
cj:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bb)
	dV = ba
	dW = dN
	dX = 1
	goto R
bY:
	if dQ != 93 {
		dT = aB
		goto bZ
	}
	dR = 0
	m.StepsLeft = b - 1
	aC = Fn4613(m, 1, bX, dR)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	dS = 0
	if dS < aB {
		goto ck
	}
	aD = dS
cl:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(bb == 93)|base.B2i32(bb == 45) != 0 {
		goto cj
	}
	dV = U
	dW = ba
	dX = dR
	goto R
ck:
	m.StepsLeft = b - 1
	fI = Fn4613(m, 2, aB, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aD = fI
	goto cl
b4:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if bd == 45 {
		goto cm
	}
	if bc == 45 {
		goto cn
	}
	*(*uint8)(unsafe.Add(a, uint32(I+aC))) = uint8(bc)
	d1 = I + 1
co:
	b3 = d1
	b4 = W
	b5 = X
	be = V
U:
	b1 = be
	V = be + 1
	I = b3
	W = b4
	X = b5
	goto b3
cm:
	b3 = I
	b4 = bc
	b5 = X
	be = V
	goto U
cn:
	if bd == 93 {
		goto cp
	}
	b2 = aD + X<<1
	if base.I32_extend8_s(W) < bd {
		goto cq
	}
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(bd)
	dZ = W
cr:
	*(*uint8)(unsafe.Add(a, uint32(b2)+1)) = uint8(dZ)
	d0 = 1
	b3 = I
	b4 = W
	b5 = X + d0
	be = V + d0
	goto U
cp:
	dY = I + aC
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(W)
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(dY+1))) = uint8(fK)
	d1 = I + 2
	goto co
cq:
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(W)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	dZ = fL
	goto cr
b5:
	d3 = X
	goto b6
b7:
	d5 = I
	goto b8
cb:
	bg = aD
	b8 = d3
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == 0 {
		goto ct
	}
	fM = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if fM <= bf {
		goto cu
	}
cv:
	bg = bg + 2
	b8 = b8 - 1
	goto cs
ct:
	d9 = 0
	ea = 1
	goto cd
cu:
	d7 = 1
	fN = int32(*(*int8)(unsafe.Add(a, uint32(bg+d7))))
	if bf <= fN {
		d8 = d7
		goto cc
	}
	goto cv
ce:
	eb = ea
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4610(m, aD)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto ch
ci:
	aF = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fR = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if fR != 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	Fn4338(m, aF+8)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	aG = Y - f
	m.StepsLeft = b - 1
	aH = Fn4609(m, aG&-8+24)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = 94489280513
	eg = aH + 16
	if aG != 0 {
		goto cx
	}
cy:
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+eg))) = uint8(fV)
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aH
	goto T
cw:
	m.StepsLeft = b - 1
	Fn2902(m, aF, f, Y-f)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto T
cx:
	base.MemoryCopy(m, eg, f, aG)
	goto cy
bG:
	ei = 63
	goto bH
l:
	ak = cb
	al = B
	Z = ca
	goto r
bK:
	if B&256 == 0 {
		goto l
	}
	aI = B & -273
	goto s
bJ:
	if B&16 == 0 {
		goto l
	}
	aI = B & -17
	goto s
bL:
	aI = B & -49
	goto s
bN:
	cf = ak
	aK = Z
	goto P
bO:
	aL = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if f0 != 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn4338(m, aL+8)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(aL)+8)) = cA
	goto Q
cz:
	m.StepsLeft = b - 1
	Fn2898(m, aL, cA)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto Q
bt:
	et = 63
	goto bu
bw:
	if r&16 == 0 {
		K = J
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -17
	goto f
bA:
	if j < 11 {
		K = J
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -177
	goto f
bz:
	if j != 0 {
		goto cA
	}
	ci = 10
cB:
	if ci < 9 {
		K = J
		F = r
		G = Q
		s = j
		goto d
	}
	R = ci
	S = r & -177
	goto f
by:
	if j != 0 {
		goto cC
	}
	ew = 10
cD:
	R = ew
	S = r & -177
	goto f
bx:
	eu = r | 128
	if j == 16 {
		goto cE
	}
	ev = r
cF:
	if j != 0 {
		goto cG
	}
	bi = eu
cH:
	if j != 0 {
		goto cI
	}
	ch = 8
cJ:
	if bi&64 != 0 {
		R = ch
		S = bi & -113
		goto f
	}
	R = ch
	S = bi & -241
	goto f
cE:
	ev = eu
	goto cF
cG:
	bi = ev
	goto cH
cI:
	ch = j
	goto cJ
cC:
	ew = j
	goto cD
cA:
	ci = j
	goto cB
bC:
	ex = K
	H = G
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	m.StepsLeft = b - 1
	ga = Fn399(m, cn, 64, 8397432, c)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ez = 0
	eA = base.B2i32(x <= ez)
	if base.B2i32(eA == ez)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	co = d + 1
	if eA == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	Fn2858(m, l4, d, c+16)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	k = co
	l = H
	n = s
	o = g
	p = h
	goto b
cK:
	aO = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	gc = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if gc != 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	Fn4338(m, aO+8)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	aP = c + 16
	if aP&3 == 0 {
		am = aP
		goto m
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if gf == 0 {
		goto cM
	}
	bj = c + 17
	if bj&3 == 0 {
		am = bj
		goto m
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if gg == 0 {
		aQ = bj
		goto n
	}
	bk = c + 18
	if bk&3 == 0 {
		am = bk
		goto m
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if gh == 0 {
		aQ = bk
		goto n
	}
	bl = c + 19
	if bl&3 == 0 {
		am = bl
		goto m
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if gi == 0 {
		aQ = bl
		goto n
	}
	cp = c + 20
	if cp&3 != 0 {
		aQ = cp
		goto n
	}
	am = cp
m:
	eB = am - 5
	eC = am - 4
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 4
	eE = eB + eD
	cq = eC + eD
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	eG = -2139062144
	if (16843008-eF|eF)&eG == eG {
		eB = eE
		eC = cq
		goto cN
	}
	eH = eE
	cr = cq
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 1
	eJ = eH + eI
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if gj != 0 {
		eH = eJ
		cr = cr + eI
		goto cO
	}
	aQ = eJ
n:
	an = aQ - aP
cP:
	m.StepsLeft = b - 1
	aR = Fn4609(m, an&-8+24)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = 94489280513
	eK = aR + 16
	if an != 0 {
		goto cQ
	}
cR:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(an+eK))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aR
	k = co
	l = H
	n = s
	o = g
	p = h
	goto b
cL:
	m.StepsLeft = b - 1
	Fn2901(m, aO, cn)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	k = co
	l = H
	n = s
	o = g
	p = h
	goto b
cM:
	an = 0
	goto cP
cQ:
	base.MemoryCopy(m, eK, aP, an)
	goto cR
bF:
	aS = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	gn = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if gn != 0 {
		goto cS
	}
	m.StepsLeft = b - 1
	Fn4338(m, aS+8)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aN
	k = cs
	l = H
	n = s
	o = g
	p = h
	goto b
cS:
	m.StepsLeft = b - 1
	Fn2897(m, aS, aN)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	k = cs
	l = H
	n = s
	o = g
	p = h
	goto b
bf:
	bn = 1
	goto j
}
func Fn1030(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, d, aL, c0, bm, aM, c1, c2, i, c3, S, c4, c5, c6, c7 int32
	var c8, c9, aN, da, db, bn, dc, dd, de, df, aO, bo, dg, dh, bp, bq int32
	var br, di, dj, bs, aP, dk, bt, aQ, bu, s, ab, dl, dm, aR, dn, do int32
	var dp, dq, ac, ad, bv, bw, bx, aS, ae, by, aT, bz, bA, bB, dr, bC int32
	var bD, y, c, af, ds, g, ag, dt, du, dv, t, ah, aU, dw, aV, bE int32
	var bF, bG, bH, dx, u, bI, bJ, bK, f, bL, n, dy, bM, bN, bO, dz int32
	var bP, dA, bQ, z, l, A, j, dB, dC, dD, dE, dF, dG, dH, ai, aW int32
	var dI, bR, dJ, bS, dK, dL, dM, B, aj, aX, dN, aY, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, ak, o, C, al, dO, dP, dQ, b1, dR, dS, dT, am int32
	var aZ, dU, b2, dV, b3, dW, dX, dY, D, an, a0, dZ, a1, b4, b5, b6 int32
	var b7, a2, a3, v, p, E, F, d0, d1, d2, b8, d3, b9, d4, d5, d6 int32
	var d7, d8, d9, ao, a4, ea, ca, eb, cb, ec, ed, ee, G, ap, a5, ef int32
	var a6, cc, cd, ce, cf, a7, a8, aq, T, U, eg, eh, ei, H, ar, a9 int32
	var ej, ek, cg, el, em, en, ch, ci, eo, as, w, at, V, ep, eq, er int32
	var es, et, eu, ev, au, ba, ew, cj, ex, ck, ey, ez, eA, I, av, bb int32
	var eB, bc, cl, cm, cn, co, cp, cq, cr, cs, q, r, J, k, eC, eD int32
	var ct, eE, eF, eG, eH, eI, eJ, eK, aw, bd, eL, cu, eM, cv, eN, eO int32
	var eP, K, ax, be, eQ, bf, cw, cx, cy, cz, cA, cB, cC, L, W, ay int32
	var eR, eS, eT, cD, h, X, N, eU, eV, eW, cE, eX, cF, eY, eZ, e0 int32
	var e1, e2, cG, az, aA, Y, e3, e4, e5, O, aB, bg, e6, bh, cH, cI int32
	var cJ, cK, e7, e8, e9, P, aC, bi, fa, fb, cL, fc, fd, fe, cM, cN int32
	var Q, aD, Z, x, ff, fg, cO, fh, fi, fj, fk, fl, fm, fn, aE, bj int32
	var fo, cP, fp, cQ, fq, fr, fs, R, aF, bk, ft, bl, cR, cS, cT, cU int32
	var cV, cW, cX, aG, fu, fv, cY, fw, fx, cZ, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, aH, aI, aJ, aK, fI int32
	_, _, _, _, _, _, _, _, _, _, _ = dD, d4, em, er, eE, eG, eY, e0, fd, fh, fj
	aa = 0
	e = m.G0
	d = e + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aL-5) <= 4294967292 {
		goto C
	}
	bm = l0 + 48
	aM = 9
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if c1 == 10 {
		goto D
	}
	i = bm
E:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c3 != 7 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c4) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	c5 = Fn4449(m, S)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if c7&64 != 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c8 - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c9 != 7 {
		goto g
	}
h:
	aN = l0 - -64
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if da == 4 {
		goto F
	}
	bn = 2
	m.StepsLeft = b - 1
	dc = Fn2822(m, aN, e+-48, bn)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto i
	}
	aH = aN
	aI = 0
	aJ = aM
	aK = bn
d:
	m.StepsLeft = b - 1
	Fn2807(m, aJ, aK, 0, aI, aH)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
e:
	m.G0 = d - -64
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 == 0 {
		aH = aa
		aI = aa
		aJ = 1
		aK = aa
		goto d
	}
a:
	m.StepsLeft = b
	return
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = c2 + 8
	goto E
g:
	aH = i
	aI = 6
	aJ = aM
	aK = 1
	goto d
i:
	if aL == 2 {
		goto G
	}
	aO = l0 + 80
	bo = 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch dg - bo {
	case 0:
		bp = 0
		bq = bo
		goto j
	default:
	case 3:
		goto H
	}
	br = 3
	m.StepsLeft = b - 1
	di = Fn2822(m, aO, e+-52, br)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto I
	}
	bs = 0
J:
	if aL == 4 {
		goto K
	}
	aP = 0
L:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+24))
	if bs == 0 {
		s = bt
		ab = aP
		goto M
	}
	aQ = bt
	bu = aP
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	s = aQ
	ab = bu
M:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dl == 4 {
		goto O
	}
P:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aR == 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do == 1 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aR)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+27)))
	if dq != 0 {
		goto f
	}
	bC = 10170688
	bD = 7
	y = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab != 0 {
		goto R
	}
	g = 0
S:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, _consts[60]))
	du = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, _consts[61]))
	t = du
	ah = dv
	aU = dt * 12
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto U
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u < af {
		f = u
		goto k
	}
	if 0 <= af {
		goto V
	}
	bI = af + u
	bJ = 0
	if bJ < bI {
		goto W
	}
	bK = bJ
X:
	f = bK
k:
	if uint32(u) < uint32(ag+f) {
		goto Y
	}
	bL = ag
Z:
	if ag < 0 {
		goto aa
	}
	n = bL
ab:
	if g != 0 {
		goto ac
	}
	bM = 0
ad:
	bN = 0
	if bN < n {
		goto ae
	}
	bO = bN
af:
	m.StepsLeft = b - 1
	Fn4429(m, e+-44, bM+bO, 80, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dA&4 != 0 {
		goto ag
	}
	cs = 0
	q = bP
	r = t
	J = cs
	k = cs
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= k {
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eC) <= uint32(J) {
		goto l
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if eD != 0 {
		goto ai
	}
	cB = r
	cC = k
aj:
	q = q + 24
	r = cB
	J = J + 1
	k = cC
	goto ah
F:
	db = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = db
	goto i
G:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+24))
	aQ = df
	bu = 0
	goto N
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	bs = bq
	goto J
H:
	dh = *(*int32)(unsafe.Add(a, uint32(aO)))
	bp = dh
	bq = 0
	goto j
I:
	aH = aO
	aI = 1
	aJ = aM
	aK = br
	goto d
K:
	aP = l0 + 96
	goto L
O:
	m.StepsLeft = b - 1
	Fn4359(m, ab)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto P
f:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= s {
		goto ak
	}
	aS = s
al:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS
	ae = aS
am:
	if uint32(s) < uint32(ae+ac) {
		goto an
	}
	by = ac
ao:
	if ac < 0 {
		goto ap
	}
	aT = by
aq:
	bz = 0
	if bz < aT {
		goto ar
	}
	bA = bz
as:
	m.StepsLeft = b - 1
	bB = Fn4431(m, bA)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bC = bB
	bD = 775
	y = bB
	goto Q
ak:
	if 0 <= ad {
		goto at
	}
	bv = s + ad
	bw = 0
	if bw < bv {
		goto au
	}
	bx = bw
av:
	aS = bx
	goto al
at:
	ae = ad
	goto am
au:
	bx = bv
	goto av
an:
	by = s - ae
	goto ao
ap:
	aT = s + ac - ae
	goto aq
ar:
	bA = aT
	goto as
R:
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	g = ds
	goto S
U:
	dw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c == dw {
		goto aw
	}
	bG = t
ax:
	bH = 12
	t = bG
	ah = ah + bH
	aU = aU - bH
	goto T
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if uint32(aV) < uint32(t) {
		goto ay
	}
	bE = t
az:
	if uint32(aV) < 0 {
		goto aA
	}
	bF = bE
aB:
	bG = bF
	goto ax
ay:
	bE = aV
	goto az
aA:
	bF = t
	goto aB
V:
	f = af
	goto k
W:
	bK = bI
	goto X
Y:
	bL = u - f
	goto Z
aa:
	n = u + ag - f
	goto ab
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bM = dy
	goto ad
ae:
	bO = u - n
	goto af
m:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aG)
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = fv - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY == aG {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn4476(m, c)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fB
	fE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fH
	goto e
ag:
	bQ = 0
	z = bP
	l = t
	A = bQ
	j = bQ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= j {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dB) <= uint32(A) {
		goto n
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if dC != 0 {
		goto aE
	}
	bY = l
	bZ = j
aF:
	z = z + 16
	l = bY
	A = A + 1
	j = bZ
	goto aD
aG:
	b0 = f + n
	if y == 0 {
		goto aH
	}
	v = z
	p = l
	E = A
	F = j
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= F-f {
		aq = p
		T = E
		U = F
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d0) <= uint32(E) {
		aq = p
		T = E
		U = F
		goto b
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if d1 == 0 {
		a7 = p
		a8 = F
		goto o
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+9))))
	if d2 != 0 {
		goto aJ
	}
aK:
	b9 = F + 1
	m.StepsLeft = b - 1
	d4 = Fn4466(m, y, v)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4470(m, c, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if p != E {
		a7 = p
		a8 = b9
		goto o
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if d7 != 0 {
		goto aL
	}
aM:
	ec = *(*int32)(unsafe.Add(a, _consts[60]))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ee = *(*int32)(unsafe.Add(a, _consts[61]))
	G = ed
	ap = ee
	a5 = ec * 12
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 != 0 {
		goto aO
	}
	a7 = G
	a8 = b9
o:
	v = v + 16
	p = a7
	E = E + 1
	F = a8
	goto aI
n:
	goto aG
aE:
	m.StepsLeft = b - 1
	dD = Fn4466(m, e+-44, z)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if l == A {
		goto aP
	}
	bX = l
aQ:
	bY = bX
	bZ = j + 1
	goto aF
aP:
	if l == j {
		goto p
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dF == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, _consts[60]))
	dH = *(*int32)(unsafe.Add(a, _consts[61]))
	ai = dH
	aW = dG * 12
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW != 0 {
		goto aS
	}
p:
	dK = *(*int32)(unsafe.Add(a, _consts[60]))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dM = *(*int32)(unsafe.Add(a, _consts[61]))
	B = dL
	aj = dM
	aX = dK * 12
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != 0 {
		goto aU
	}
	bX = B
	goto aQ
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dI != c {
		goto q
	}
	bR = ai + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dJ != l {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = j
q:
	bS = 12
	ai = ai + bS
	aW = aW - bS
	goto aR
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c == dN {
		goto aV
	}
	bV = B
aW:
	bW = 12
	B = bV
	aj = aj + bW
	aX = aX - bW
	goto aT
aV:
	aY = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if uint32(aY) < uint32(B) {
		goto aX
	}
	bT = B
aY:
	if uint32(aY) < uint32(l+1) {
		goto aZ
	}
	bU = bT
a0:
	bV = bU
	goto aW
aX:
	bT = aY
	goto aY
aZ:
	bU = B
	goto a0
b:
	if g == 0 {
		ci = U
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = eh
	ar = U
	a9 = ei
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 0 {
		ci = ar
		goto r
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if ej != 0 {
		goto a2
	}
	ch = ar
a3:
	H = H + (eg<<1&8 ^ 24)
	ar = ch
	a9 = a9 - 1
	goto a1
aH:
	ak = z
	o = l
	C = A
	al = j
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= al-f {
		aq = o
		T = C
		U = j
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dO) <= uint32(C) {
		aq = o
		T = C
		U = j
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if dP == 0 {
		a2 = o
		a3 = al
		goto s
	}
	m.StepsLeft = b - 1
	Fn4470(m, c, ak)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b1 = al + 1
	if o != C {
		a2 = o
		a3 = b1
		goto s
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dR != 0 {
		goto a5
	}
a6:
	dW = *(*int32)(unsafe.Add(a, _consts[60]))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dY = *(*int32)(unsafe.Add(a, _consts[61]))
	D = dX
	an = dY
	a0 = dW * 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 != 0 {
		goto a8
	}
	a2 = D
	a3 = b1
s:
	ak = ak + 16
	o = a2
	C = C + 1
	al = a3
	goto a4
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[60]))
	dT = *(*int32)(unsafe.Add(a, _consts[61]))
	am = dT
	aZ = dS * 12
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		goto a6
	}
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if dU != c {
		goto t
	}
	b2 = am + 4
	dV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dV != o {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = b0
t:
	b3 = 12
	am = am + b3
	aZ = aZ - b3
	goto a9
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if c == dZ {
		goto ba
	}
	b6 = D
bb:
	b7 = 12
	D = b6
	an = an + b7
	a0 = a0 - b7
	goto a7
ba:
	a1 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if uint32(a1) < uint32(D) {
		goto bc
	}
	b4 = D
bd:
	if uint32(a1) < uint32(o+1) {
		goto be
	}
	b5 = b4
bf:
	b6 = b5
	goto bb
bc:
	b4 = a1
	goto bd
be:
	b5 = D
	goto bf
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = d3 + 1
	goto aK
aL:
	d8 = *(*int32)(unsafe.Add(a, _consts[60]))
	d9 = *(*int32)(unsafe.Add(a, _consts[61]))
	ao = d9
	a4 = d8 * 12
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ea != c {
		goto u
	}
	ca = ao + 4
	eb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if eb != p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = b0
u:
	cb = 12
	ao = ao + cb
	a4 = a4 - cb
	goto bg
aO:
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c == ef {
		goto bh
	}
	ce = G
bi:
	cf = 12
	G = ce
	ap = ap + cf
	a5 = a5 - cf
	goto aN
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if uint32(a6) < uint32(G) {
		goto bj
	}
	cc = G
bk:
	if uint32(a6) < uint32(p+1) {
		goto bl
	}
	cd = cc
bm:
	ce = cd
	goto bi
bj:
	cc = a6
	goto bk
bl:
	cd = G
	goto bm
r:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = eo + T<<4
	w = aq
	at = T
	V = ci
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ep) <= uint32(at) {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(as+8))))
	if eq != 0 {
		goto bo
	}
	cq = w
	cr = V
bp:
	as = as + 16
	w = cq
	at = at + 1
	V = cr
	goto bn
a2:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(H+9))))
	if ek != 0 {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	em = Fn4466(m, e+-44, H)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ch = ar + 1
	goto a3
bq:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	el = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = el + 1
	goto br
bo:
	m.StepsLeft = b - 1
	er = Fn4466(m, e+-44, as)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if w == at {
		goto bs
	}
	cp = w
bt:
	cq = cp
	cr = V + 1
	goto bp
bs:
	if w == V {
		goto v
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if et == 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, _consts[60]))
	ev = *(*int32)(unsafe.Add(a, _consts[61]))
	au = ev
	ba = eu * 12
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba != 0 {
		goto bv
	}
v:
	ey = *(*int32)(unsafe.Add(a, _consts[60]))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eA = *(*int32)(unsafe.Add(a, _consts[61]))
	I = ez
	av = eA
	bb = ey * 12
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb != 0 {
		goto bx
	}
	cp = I
	goto bt
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	if ew != c {
		goto w
	}
	cj = au + 4
	ex = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ex != w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = V
w:
	ck = 12
	au = au + ck
	ba = ba - ck
	goto bu
bx:
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if c == eB {
		goto by
	}
	cn = I
bz:
	co = 12
	I = cn
	av = av + co
	bb = bb - co
	goto bw
by:
	bc = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(bc) < uint32(I) {
		goto bA
	}
	cl = I
bB:
	if uint32(bc) < uint32(w+1) {
		goto bC
	}
	cm = cl
bD:
	cn = cm
	goto bz
bA:
	cl = bc
	goto bB
bC:
	cm = I
	goto bD
bE:
	if y == 0 {
		goto bF
	}
	h = q
	X = J
	N = k
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= N-f {
		az = h
		aA = X
		Y = N
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eU) <= uint32(X) {
		az = h
		aA = X
		Y = N
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if eV != 0 {
		goto bH
	}
	cG = N
bI:
	h = h + 24
	X = X + 1
	N = cG
	goto bG
l:
	goto bE
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if ct == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	eG = Fn4455(m, e+-44, ct, q)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
bK:
	if r == J {
		goto bL
	}
	cA = r
bM:
	cB = cA
	cC = k + 1
	goto aj
bJ:
	m.StepsLeft = b - 1
	eE = Fn4466(m, e+-44, q)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bK
bL:
	if r == k {
		goto x
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if eI == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[60]))
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	aw = eK
	bd = eJ * 12
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd != 0 {
		goto bO
	}
x:
	eN = *(*int32)(unsafe.Add(a, _consts[60]))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = *(*int32)(unsafe.Add(a, _consts[61]))
	K = eO
	ax = eP
	be = eN * 12
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be != 0 {
		goto bQ
	}
	cA = K
	goto bM
bO:
	eL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eL != c {
		goto y
	}
	cu = aw + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if eM != r {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k
y:
	cv = 12
	aw = aw + cv
	bd = bd - cv
	goto bN
bQ:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c == eQ {
		goto bR
	}
	cy = K
bS:
	cz = 12
	K = cy
	ax = ax + cz
	be = be - cz
	goto bP
bR:
	bf = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if uint32(bf) < uint32(K) {
		goto bT
	}
	cw = K
bU:
	if uint32(bf) < uint32(r+1) {
		goto bV
	}
	cx = cw
bW:
	cy = cx
	goto bS
bT:
	cw = bf
	goto bU
bV:
	cx = K
	goto bW
c:
	e3 = *(*int32)(unsafe.Add(a, _consts[60]))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e5 = *(*int32)(unsafe.Add(a, _consts[61]))
	O = e4
	aB = e5
	bg = e3 * 12
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != 0 {
		goto bY
	}
	if g == 0 {
		cN = Y
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	P = e8
	aC = Y
	bi = e9
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		cN = aC
		goto z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	if fa != 0 {
		goto b0
	}
	cM = aC
b1:
	P = P + (e7<<1&8 ^ 24)
	aC = cM
	bi = bi - 1
	goto bZ
bF:
	L = q
	W = J
	ay = k
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= ay-f {
		az = L
		aA = W
		Y = k
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eR) <= uint32(W) {
		az = L
		aA = W
		Y = k
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if eS != 0 {
		goto b3
	}
	cD = ay
b4:
	L = L + 24
	W = W + 1
	ay = cD
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4471(m, c, L)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cD = ay + 1
	goto b4
bH:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if eW != 0 {
		goto b5
	}
b6:
	cF = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if cF == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	e0 = Fn4455(m, y, cF, h)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
b8:
	m.StepsLeft = b - 1
	Fn4471(m, c, h)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cG = N + 1
	goto bI
b5:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = eX + 1
	goto b6
b7:
	m.StepsLeft = b - 1
	eY = Fn4466(m, y, h)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto b8
bY:
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c == e6 {
		goto b9
	}
	cJ = O
ca:
	cK = 12
	O = cJ
	aB = aB + cK
	bg = bg - cK
	goto bX
b9:
	bh = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if uint32(bh) < uint32(O) {
		goto cb
	}
	cH = O
cc:
	if uint32(bh) < uint32(r) {
		goto cd
	}
	cI = cH
ce:
	cJ = cI
	goto ca
cb:
	cH = bh
	goto cc
cd:
	cI = O
	goto ce
z:
	Q = az
	aD = aA
	Z = cN
	x = O
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ff) <= uint32(aD) {
		goto m
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if fg != 0 {
		goto cg
	}
	cW = Z
	cX = x
ch:
	Q = Q + 24
	aD = aD + 1
	Z = cW
	x = cX
	goto cf
b0:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	if fb != 0 {
		goto ci
	}
cj:
	m.StepsLeft = b - 1
	fd = Fn4466(m, e+-44, P)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cM = aC + 1
	goto b1
ci:
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	fc = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = fc + 1
	goto cj
cg:
	cO = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	if cO == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	fj = Fn4455(m, e+-44, cO, Q)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
cl:
	if aD == x {
		goto cm
	}
	cV = x
cn:
	cW = Z + 1
	cX = cV
	goto ch
ck:
	m.StepsLeft = b - 1
	fh = Fn4466(m, e+-44, Q)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto cl
cm:
	if Z == x {
		goto A
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if fl == 0 {
		goto A
	}
	fm = *(*int32)(unsafe.Add(a, _consts[60]))
	fn = *(*int32)(unsafe.Add(a, _consts[61]))
	aE = fn
	bj = fm * 12
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj != 0 {
		goto cp
	}
A:
	fq = *(*int32)(unsafe.Add(a, _consts[60]))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fs = *(*int32)(unsafe.Add(a, _consts[61]))
	R = fr
	aF = fs
	bk = fq * 12
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != 0 {
		goto cr
	}
	cV = R
	goto cn
cp:
	fo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fo != c {
		goto B
	}
	cP = aE + 4
	fp = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fp != x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = Z
B:
	cQ = 12
	aE = aE + cQ
	bj = bj - cQ
	goto co
cr:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c == ft {
		goto cs
	}
	cT = R
ct:
	cU = 12
	R = cT
	aF = aF + cU
	bk = bk - cU
	goto cq
cs:
	bl = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if uint32(bl) < uint32(R) {
		goto cu
	}
	cR = R
cv:
	if uint32(bl) < uint32(x+1) {
		goto cw
	}
	cS = cR
cx:
	cT = cS
	goto ct
cu:
	cR = bl
	goto cv
cw:
	cS = R
	goto cx
aC:
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4476(m, e+-44)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cZ = 0
	m.StepsLeft = b - 1
	Fn4551(m, cZ, 8454103, cZ)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, r, c, bh, dQ, hL, bi, hM, hN, dR, hO, hP, dS, dT, dU, dV int32
	var hQ, H, hR, az, hS, aA, hT, aB, hU, aC, hV, bj, I, dW, dX, dY int32
	var dZ, bk, d0, d1, d2, bl, d3, d4, hW, U, d5, hX, d6, bm, d7, hY int32
	var hZ, aD, h0, V, h1, h2, h3, aE, W, d8, h4, h5, bn, h6, h7, h8 int32
	var h9, d, ia, X, bo, ib, q, p, ic, id, ie, bp, bq, d9, ea, eb int32
	var br, ec, ed, bs, bt, ee, ef, eg, bu, eh, ei, bv, bw, ej, ek, el int32
	var bx, em, en, ig, ih, eo, ii, by, ij, bz, bA, ep, eq, er, bB, es int32
	var et, bC, bD, eu, ev, ew, bE, ex, ey, bF, bG, ez, eA, eB, bH, eC int32
	var eD, ik, bI, bJ, eE, eF, eG, bK, eH, eI, eJ, bL, bM, eK, eL, eM int32
	var bN, eN, eO, il, im, in, io, ip, iq, ir, is, it, iu, eP, bO, iv int32
	var bP, bQ, eQ, eR, eS, bR, eT, eU, eV, iw, ix, iy, aF, eW, iz, v int32
	var eX, eY, bS, iA, bT, iB, bU, Y, eZ, bV, iC, iD, iE, iF, iG, Z int32
	var e0, e1, aG, iH, bW, iI, e2, iJ, iK, iL, iM, e3, iN, iO, iP, iQ int32
	var iR, aH, bX, J, iS, iT, e4, e5, e6, iU, iV, iW, iX, iY, iZ, e7 int32
	var f, e8, i0, i1, i2, i3, aa, i4, i5, i6, e9, fa, i7, i8, i9, ja int32
	var fb, jb, jc, jd, je, aI, jf, jg, fc, aJ, fd, fe, ff, fg, jh, ji int32
	var K, jj, jk, aK, jl, ab, bY, bZ, b0, s, b1, jm, b2, aL, fh, fi int32
	var ac, b3, b4, b5, b6, b7, jn, b8, aM, fj, fk, ad, b9, ca, cb, cc int32
	var cd, jo, ce, jp, aN, fl, fm, ae, cf, cg, ch, ci, cj, jq, ck, aO int32
	var fn, fo, af, cl, cm, cn, co, cp, jr, cq, js, fp, jt, ju, jv, jw int32
	var cr, jx, fq, aP, fr, fs, ft, cs, jy, jz, jA, jB, aQ, ct, jC, jD int32
	var jE, jF, cu, jG, jH, fu, fv, jI, cv, fw, jJ, jK, jL, jM, jN, jO int32
	var cw, jP, jQ, jR, jS, jT, jU, jV, jW, fx, jX, cx, jY, L, jZ, j0 int32
	var j1, j2, fy, j3, j4, j5, fz, fA, j6, j7, fB, fC, fD, fE, j8, j9 int32
	var fF, fG, fH, fI, fJ, fK, fL, ag, ka, kb, kc, cy, kd, ke, kf, kg int32
	var kh, ki, kj, cz, kk, kl, fM, km, fN, z, kn, cA, ko, kp, fO, kq int32
	var kr, ks, fP, fQ, fR, fS, cB, fT, kt, ku, cC, cD, fU, fV, fW, cE int32
	var fX, fY, N, kv, O, kw, kx, ky, fZ, f0, kz, kA, kB, f1, f2, kC int32
	var kD, kE, kF, f3, f4, kG, kH, cF, f5, kI, kJ, kK, E, kL, e, P int32
	var f6, t, f7, f8, kM, f9, kN, ga, aR, gb, kO, cG, gc, kP, ah, gd int32
	var kQ, cH, cI, aS, ge, kR, kS, cJ, gf, kT, Q, gg, kU, kV, kW, F int32
	var w, A, x, cK, gh, kX, y, aT, cL, kY, gi, cM, cN, aU, gj, kZ int32
	var gk, gl, cO, cP, aV, gm, k0, gn, gp, cQ, cR, cS, gq, k1, ai, gr int32
	var k2, cT, cU, G, gs, k3, gt, gu, k4, cV, cW, R, gv, k5, cX, gw int32
	var k6, cY, cZ, c0, gx, k7, gy, c1, c2, k8, c3, gz, k9, gA, gB, la int32
	var aW, c4, gC, c5, gD, gE, gF, lb, c6, gG, lc, c7, ld, c8, gH, c9 int32
	var da, db, aX, gI, dc, dd, gJ, le, lf, lg, lh, li, lj, aY, aZ, aj int32
	var ak, al, lk, gK, gL, de, gM, ll, gN, df, dg, dh, gO, lm, ln, am int32
	var gP, gQ, lo, a0, gR, a1, lp, lq, an, ao, di, a2, dj, dk, lr, dl int32
	var dm, a3, gS, ls, dn, do, a4, gT, lt, a5, a6, S, dp, gU, gV, lu int32
	var dq, dr, ds, gW, lv, gX, gY, gZ, g0, lw, g1, g2, g3, lx, a7, a8 int32
	var B, a9, ly, lz, lA, lB, lC, lD, lE, ap, g4, lF, ba, aq, T, ar int32
	var as, lG, g5, lH, lI, g6, lJ, lK, g7, lL, lM, dt, g8, lN, lO, du int32
	var g9, lP, C, ha, dv, lQ, hb, dw, dx, bb, hc, lR, dy, dz, dA, hd int32
	var lS, lT, lU, bc, dB, dC, at, he, D, bd, lV, lW, lX, lY, lZ, l3 int32
	var l4, au, hf, l5, dD, dE, be, hg, l6, hh, hi, hj, hk, hl, l7, hm int32
	var l8, l9, hn, dF, ma, ho, mb, hp, hq, mc, o, hr, u, hs, ht, dG int32
	var dH, dI, dJ, dK, dL, dM, md, hu, me, mf, mg, mh, hv, mi, hw, mj int32
	var hx, hy, bf, mk, ml, bg, hz, mm, mn, mo, mp, hA, mq, g, h, i int32
	var l, j, n, mr, ms, mt, mu, mv, mw, mx, dN, my, mz, dO, mA, mB int32
	var hB, mC, mD, mE, hC, mF, hD, mG, hE, mH, mI, mJ, dP, hF, mK, hG int32
	var mL, mM, hH, mN, mO, mP, av, aw, ax, hI, hJ, mQ, mR, ay int32
	var mS, hK, mT, mU, mV, mW, mX int64
	_, _, _, _, _ = jV, kh, me, mC, mQ
	k = 0
	r = m.G0
	c = r + -64
	m.G0 = c
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(bh-3) <= 4294967293 {
		goto X
	}
	bi = l0 + 48
	hM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if hM == 6 {
		goto Y
	}
	dR = 1
	m.StepsLeft = a - 1
	hO = Fn2829(m, bi, r+-52, dR)
	b = m.M
	a = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != 0 {
		goto C
	}
	dS = 9
	dT = dR
	dU = bi
	dV = 4
Z:
	m.StepsLeft = a - 1
	Fn2807(m, dS, dT, 0, dV, dU)
	b = m.M
	a = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	ay = c
k:
	m.G0 = ay - -64
	m.StepsLeft = a
	return
C:
	if l2 == 0 {
		goto D
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	hR = *(*int32)(unsafe.Add(b, uint32(H)+12))
	az = H + 16
	if az&3 == 0 {
		I = az
		goto l
	}
	hS = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if hS == 0 {
		goto aa
	}
	aA = H + 17
	if aA&3 == 0 {
		I = aA
		goto l
	}
	hT = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if hT == 0 {
		U = aA
		goto m
	}
	aB = H + 18
	if aB&3 == 0 {
		I = aB
		goto l
	}
	hU = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if hU == 0 {
		U = aB
		goto m
	}
	aC = H + 19
	if aC&3 == 0 {
		I = aC
		goto l
	}
	hV = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if hV == 0 {
		U = aC
		goto m
	}
	bj = H + 20
	if bj&3 != 0 {
		U = bj
		goto m
	}
	I = bj
l:
	dW = I - 5
	dX = I - 4
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = 4
	dZ = dW + dY
	bk = dX + dY
	d0 = *(*int32)(unsafe.Add(b, uint32(bk)))
	d1 = -2139062144
	if (16843008-d0|d0)&d1 == d1 {
		dW = dZ
		dX = bk
		goto ab
	}
	d2 = dZ
	bl = bk
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d3 = 1
	d4 = d2 + d3
	hW = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	if hW != 0 {
		d2 = d4
		bl = bl + d3
		goto ac
	}
	U = d4
m:
	d5 = U - az
ad:
	if hR == d5 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8422045, 0)
	b = m.M
	a = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ay = c
	goto k
X:
	dQ = 1
	m.StepsLeft = a - 1
	Fn2806(m, dQ, 2)
	b = m.M
	a = m.StepsLeft
	hL = m.ExcPending
	if hL == 0 {
		dS = dQ
		dT = k
		dU = k
		dV = 0
		goto Z
	}
a:
	m.StepsLeft = a
	return
Y:
	hN = *(*int32)(unsafe.Add(b, uint32(bi)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = hN
	goto C
D:
	d6 = l0 - -64
	if bh != 1 {
		goto ae
	}
	bm = 0
af:
	if bh != 2 {
		aE = bm
		goto E
	}
	m.StepsLeft = a - 1
	d7 = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if hZ == 10 {
		goto ag
	}
	V = bm
ah:
	m.StepsLeft = a - 1
	Fn4338(m, V)
	b = m.M
	a = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(V)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(V))) = d7
	aE = V
E:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l2 != 0 {
		goto ai
	}
	m.StepsLeft = a - 1
	bn = Fn438(m, 1)
	b = m.M
	a = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if bn != 0 {
		goto aj
	}
ak:
	d = bn
al:
	if d == 0 {
		goto am
	}
	ia = *(*int32)(unsafe.Add(b, uint32(c)+12))
	X = ia + 16
	bo = 0
	ib = m.G0
	q = ib - 80
	m.G0 = q
	p = q + 68
	m.StepsLeft = a - 1
	ic = Fn2385(m, d, p, 3)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic != 3 {
		goto an
	}
	bp = p
	bq = 9205064
	d9 = 3
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(bp))))
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if ea == eb {
		goto ap
	}
	ed = ea - eb
aq:
	if ed == 0 {
		goto ar
	}
	bs = p
	bt = 9205077
	ee = 3
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	eg = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if ef == eg {
		goto at
	}
	ei = ef - eg
au:
	if ei == 0 {
		goto av
	}
	bv = p
	bw = 9205080
	ej = 3
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ek = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	el = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if ek == el {
		goto ax
	}
	en = ek - el
ay:
	if en == 0 {
		goto az
	}
	bz = p
	bA = 9205071
	ep = 3
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eq = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	er = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	if eq == er {
		goto aB
	}
	et = eq - er
aC:
	if et == 0 {
		goto aD
	}
	bC = p
	bD = 9205074
	eu = 3
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	if ev == ew {
		goto aF
	}
	ey = ev - ew
aG:
	if ey == 0 {
		goto aH
	}
	bF = p
	bG = 9205067
	ez = 3
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(bF))))
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	if eA == eB {
		goto aJ
	}
	eD = eA - eB
aK:
	if eD == 0 {
		goto aL
	}
	ik = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	if ik == 19778 {
		goto aM
	}
	bI = p
	bJ = 9205088
	eE = 3
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eF = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	if eF == eG {
		goto aO
	}
	eI = eF - eG
aP:
	if eI == 0 {
		goto aQ
	}
	eJ = q + 71
	bL = p
	bM = 9205103
	eK = 3
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eL = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	if eL == eM {
		goto aS
	}
	eO = eL - eM
aT:
	if eO == 0 {
		goto aU
	}
	m.StepsLeft = a - 1
	io = Fn2385(m, d, eJ, 1)
	b = m.M
	a = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if io != 1 {
		goto aV
	}
	ir = *(*int32)(unsafe.Add(b, uint32(p)))
	if ir == 2771273 {
		goto aW
	}
	is = *(*int32)(unsafe.Add(b, uint32(p)))
	if is == 704662861 {
		goto aX
	}
	it = *(*int32)(unsafe.Add(b, uint32(p)))
	if it == 1297239878 {
		goto aY
	}
	iu = *(*int32)(unsafe.Add(b, uint32(p)))
	if iu == 65536 {
		goto aZ
	}
	eP = q + 72
	m.StepsLeft = a - 1
	bO = Fn2385(m, d, eP, 8)
	b = m.M
	a = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if bO != 8 {
		goto F
	}
	bP = p
	bQ = 9205091
	eQ = 12
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if eR == eS {
		goto a1
	}
	eU = eR - eS
a2:
	if eU != 0 {
		goto F
	}
	f = 10
c:
	m.G0 = q + 80
	switch f {
	case 0:
		av = l1
		aw = c
		ax = d
		goto g
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	case 6:
		goto a8
	case 7:
		goto a9
	case 8:
		goto ba
	case 9:
		goto bb
	case 10:
		goto G
	default:
	case 13:
		goto bc
	case 14:
		goto bd
	case 15:
		goto be
	case 16:
		goto bf
	case 17:
		goto bg
	case 18:
		goto bh
	case 19:
		goto H
	case 20:
		goto bi
	}
	me = 11246776
	mf = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if mf&4 != 0 {
		goto bj
	}
	hw = *(*int32)(unsafe.Add(b, _consts[63]))
	mj = *(*int32)(unsafe.Add(b, _consts[64]))
	hx = hw + (mj|f)<<2
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hy = *(*int32)(unsafe.Add(b, uint32(hx)))
	if hy == -1 {
		goto u
	}
	bf = hy + hw
	mk = *(*int32)(unsafe.Add(b, uint32(bf)+16))
	if f == mk {
		goto bl
	}
bm:
	hx = bf + 12
	goto bk
aa:
	d5 = 0
	goto ad
ae:
	bm = d6
	goto af
bn:
	m.StepsLeft = a - 1
	h2 = Fn2903(m, aD, d7)
	b = m.M
	a = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	if h2 == -1 {
		ay = c
		goto k
	}
	aE = aD + 8
	goto E
ag:
	aD = *(*int32)(unsafe.Add(b, uint32(d6)))
	h0 = *(*int32)(unsafe.Add(b, uint32(aD)+24))
	if h0 != 0 {
		goto bn
	}
	V = aD + 8
	goto ah
ai:
	d8 = 0
	m.StepsLeft = a - 1
	h4 = Fn2415(m, W+16, 8515694, 24, d8, d8)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	d = h4
	goto al
aj:
	h7 = *(*int32)(unsafe.Add(b, uint32(bn)+4))
	h8 = int32(*(*uint8)(unsafe.Add(b, uint32(W)+4)))
	if h8&64 == 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(b, uint32(h7))) = W
	goto ak
bo:
	h9 = *(*int32)(unsafe.Add(b, uint32(W)))
	*(*int32)(unsafe.Add(b, uint32(W))) = h9 + 1
	goto bp
am:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	ay = c
	goto k
an:
	*(*int32)(unsafe.Add(b, uint32(q)+64)) = X
	m.StepsLeft = a - 1
	Fn5906(m, 0, 8, 8568123, q - -64)
	b = m.M
	a = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	f = bo
	goto c
ap:
	br = 1
	ec = d9 - br
	if ec != 0 {
		bp = bp + br
		bq = bq + br
		d9 = ec
		goto ao
	}
	ed = 0
	goto aq
ar:
	f = 1
	goto c
at:
	bu = 1
	eh = ee - bu
	if eh != 0 {
		bs = bs + bu
		bt = bt + bu
		ee = eh
		goto as
	}
	ei = 0
	goto au
av:
	f = 2
	goto c
ax:
	bx = 1
	em = ej - bx
	if em != 0 {
		bv = bv + bx
		bw = bw + bx
		ej = em
		goto aw
	}
	en = 0
	goto ay
az:
	m.StepsLeft = a - 1
	ig = Fn2385(m, d, q+71, 5)
	b = m.M
	a = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig != 5 {
		goto bq
	}
	mS = *(*int64)(unsafe.Add(b, uint32(p)))
	if mS == 727905341920923785 {
		f = 3
		goto c
	}
	by = 0
	m.StepsLeft = a - 1
	Fn5906(m, by, 2, 8455295, by)
	b = m.M
	a = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	f = by
	goto c
bq:
	*(*int32)(unsafe.Add(b, uint32(q))) = X
	eo = 0
	m.StepsLeft = a - 1
	Fn5906(m, eo, 8, 8568123, q)
	b = m.M
	a = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	f = eo
	goto c
aB:
	bB = 1
	es = ep - bB
	if es != 0 {
		bz = bz + bB
		bA = bA + bB
		ep = es
		goto aA
	}
	et = 0
	goto aC
aD:
	f = 4
	goto c
aF:
	bE = 1
	ex = eu - bE
	if ex != 0 {
		bC = bC + bE
		bD = bD + bE
		eu = ex
		goto aE
	}
	ey = 0
	goto aG
aH:
	f = 13
	goto c
aJ:
	bH = 1
	eC = ez - bH
	if eC != 0 {
		bF = bF + bH
		bG = bG + bH
		ez = eC
		goto aI
	}
	eD = 0
	goto aK
aL:
	f = 5
	goto c
aM:
	f = 6
	goto c
aO:
	bK = 1
	eH = eE - bK
	if eH != 0 {
		bI = bI + bK
		bJ = bJ + bK
		eE = eH
		goto aN
	}
	eI = 0
	goto aP
aQ:
	f = 9
	goto c
br:
	iZ = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if iZ == 1346520407 {
		goto bs
	}
	e7 = 0
bt:
	f = e7
	goto c
aS:
	bN = 1
	eN = eK - bN
	if eN != 0 {
		bL = bL + bN
		bM = bM + bN
		eK = eN
		goto aR
	}
	eO = 0
	goto aT
aU:
	m.StepsLeft = a - 1
	il = Fn2385(m, d, eJ, 9)
	b = m.M
	a = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	if il == 9 {
		goto br
	}
	*(*int32)(unsafe.Add(b, uint32(q)+16)) = X
	m.StepsLeft = a - 1
	Fn5906(m, 0, 8, 8568123, q+16)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	f = bo
	goto c
aV:
	*(*int32)(unsafe.Add(b, uint32(q)+48)) = X
	m.StepsLeft = a - 1
	Fn5906(m, 0, 8, 8568123, q+48)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	f = bo
	goto c
aW:
	f = 7
	goto c
aX:
	f = 8
	goto c
aY:
	f = 14
	goto c
aZ:
	f = 17
	goto c
F:
	eV = 0
	m.StepsLeft = a - 1
	iw = Fn2397(m, d, eV, eV)
	b = m.M
	a = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if iw != 0 {
		goto I
	}
	iy = m.G0
	aF = iy - 80
	m.G0 = aF
	*(*int32)(unsafe.Add(b, uint32(aF)+12)) = d
	eW = 0
	iz = m.G0
	v = iz - 48
	m.G0 = v
	*(*int32)(unsafe.Add(b, uint32(v)+20)) = 463
	*(*int32)(unsafe.Add(b, uint32(v)+16)) = 462
	eX = 12
	eY = aF + eX
	*(*int32)(unsafe.Add(b, uint32(v)+12)) = eY
	*(*int32)(unsafe.Add(b, uint32(v)+24)) = eW
	m.StepsLeft = a - 1
	bS = Fn1382(m, v+eX, -1, v+24, v+28)
	b = m.M
	a = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if bS == 0 {
		goto bu
	}
	if uint32(bS) < 3 {
		aG = 1
		goto v
	}
	Z = bS
n:
	e0 = 3
	if Z == e0 {
		goto bv
	}
	e1 = e0
bw:
	aG = e1
v:
	m.G0 = v + 48
	m.G0 = aF + 80
	if aG != 0 {
		goto I
	}
	f = 19
	goto c
a1:
	bR = 1
	eT = eQ - bR
	if eT != 0 {
		bP = bP + bR
		bQ = bQ + bR
		eQ = eT
		goto a0
	}
	eU = 0
	goto a2
I:
	if bO != 8 {
		goto J
	}
	iH = *(*int32)(unsafe.Add(b, uint32(eP)))
	if iH != 1887007846 {
		goto J
	}
	bW = 20
	iI = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if iI == 828795245 {
		f = bW
		goto c
	}
	e2 = q + 76
	iJ = *(*int32)(unsafe.Add(b, uint32(e2)))
	if iJ == 1667851624 {
		f = bW
		goto c
	}
	iK = *(*int32)(unsafe.Add(b, uint32(e2)))
	if iK == 2020173160 {
		f = bW
		goto c
	}
J:
	m.StepsLeft = a - 1
	iL = Fn1392(m, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL != 0 {
		goto bx
	}
	if bO != 8 {
		goto by
	}
	m.StepsLeft = a - 1
	iO = Fn1393(m, d, 0)
	b = m.M
	a = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if iO != 0 {
		goto bz
	}
	iQ = *(*int32)(unsafe.Add(b, _consts[65]))
	iR = *(*int32)(unsafe.Add(b, _consts[63]))
	aH = 0
	bX = iQ
	J = iR
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bX == 0 {
		goto bB
	}
	iS = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if iS&4 != 0 {
		goto bC
	}
	iT = *(*int32)(unsafe.Add(b, uint32(J)+16))
	e4 = aH
	e5 = iT
	e6 = J + 24
bD:
	iU = int32(*(*uint8)(unsafe.Add(b, uint32(J)+8)))
	if iU != 0 {
		goto bE
	}
bF:
	aH = e4
	bX = bX - 1
	J = e6
	goto bA
bG:
	aG = 1
	goto v
bu:
	bT = 4
	iB = *(*int32)(unsafe.Add(b, uint32(v)+32))
	if iB != 1887007846 {
		Z = bT
		goto n
	}
	bU = *(*int32)(unsafe.Add(b, uint32(v)+44))
	if uint32(bU) < 8 {
		Z = bT
		goto n
	}
	Y = eW
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eZ = Y + 4
	if uint32(bU) < uint32(eZ) {
		Z = bT
		goto n
	}
	m.StepsLeft = a - 1
	bV = Fn1387(m, eY, 4)
	b = m.M
	a = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if bV == 0 {
		goto bG
	}
	if Y == 4 {
		goto K
	}
	iD = *(*int32)(unsafe.Add(b, uint32(bV)))
	if iD == 1718187617 {
		goto L
	}
	iE = *(*int32)(unsafe.Add(b, uint32(bV)))
	if iE == 1936291425 {
		goto L
	}
	if uint32(Y) <= 128 {
		goto K
	}
	Z = 3
	goto n
bI:
	m.StepsLeft = a - 1
	iF = Fn1383(m, v+12, bU-Y-4)
	b = m.M
	a = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	aG = base.B2i32(iF != 0)
	goto v
L:
	goto bI
K:
	Y = eZ
	goto bH
bv:
	e1 = 2
	goto bw
bx:
	f = 15
	goto c
by:
	*(*int32)(unsafe.Add(b, uint32(q)+32)) = X
	e3 = 0
	m.StepsLeft = a - 1
	Fn5906(m, e3, 8, 8568123, q+32)
	b = m.M
	a = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	f = e3
	goto c
bz:
	f = 16
	goto c
bB:
	f = 0
	goto c
bC:
	e4 = aH + 1
	e5 = aH
	e6 = J + 16
	goto bD
bE:
	iV = *(*int32)(unsafe.Add(b, uint32(J)))
	iW = *(*int32)(unsafe.Add(b, uint32(iV)+12))
	m.StepsLeft = a - 1
	iX = m.T0[iW].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if iX == 0 {
		f = e5
		goto c
	}
	goto bF
bs:
	e7 = 18
	goto bt
M:
	m.StepsLeft = a - 1
	mQ = Fn2379(m, hJ, 3)
	b = m.M
	a = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	ay = hI
	goto k
g:
	*(*int32)(unsafe.Add(b, uint32(av)+8)) = 2
	hI = aw
	hJ = ax
	goto M
b:
	if h == 0 {
		av = g
		aw = i
		ax = l
		goto g
	}
	m.StepsLeft = a - 1
	mr = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(g))) = mr
	mt = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn2857(m, g, 0, mt)
	b = m.M
	a = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	Fn2857(m, g, 1, mv)
	b = m.M
	a = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2857(m, g, 2, j)
	b = m.M
	a = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if dN != 0 {
		goto bJ
	}
bK:
	dO = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if dO != 0 {
		goto bL
	}
bM:
	mX = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(i))) = mX
	hB = i + 16
	m.StepsLeft = a - 1
	mC = Fn399(m, hB, 41, 8566053, i)
	b = m.M
	a = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2858(m, g, 3, hB)
	b = m.M
	a = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
o:
	hC = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if hC != 0 {
		goto bN
	}
bO:
	hD = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if hD != 0 {
		goto bP
	}
bQ:
	if n != 0 {
		goto bR
	}
	if int32(base.Ui32(int32(2091007))>>(uint(j)%32))&1&base.B2i32(uint32(j) <= 20) == 0 {
		goto bS
	}
	mJ = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[66])))
	dP = mJ
N:
	hF = dP
bT:
	m.StepsLeft = a - 1
	Fn2854(m, g, 8486224, 4, hF)
	b = m.M
	a = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if hG != 0 {
		goto bU
	}
	m.StepsLeft = a - 1
	Fn2854(m, g, 8405971, 10, 8394570)
	b = m.M
	a = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
bV:
	hH = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if hH != 0 {
		goto bW
	}
	m.StepsLeft = a - 1
	Fn2854(m, g, 8405959, 11, 8394570)
	b = m.M
	a = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
O:
	m.StepsLeft = a - 1
	Fn4610(m, h)
	b = m.M
	a = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	hI = i
	hJ = l
	goto M
w:
	g = l1
	h = 0
	i = c
	l = d
	j = f
	n = k
	goto b
bc:
	hA = 0
	m.StepsLeft = a - 1
	Fn5906(m, hA, 8, 8507623, hA)
	b = m.M
	a = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	av = l1
	aw = c
	ax = d
	goto g
H:
	kK = m.G0
	E = kK - 96
	m.G0 = E
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = d
	kL = m.G0
	e = kL - 352
	m.G0 = e
	P = E + 80
	if P != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(b, uint32(e)+268)) = 463
	*(*int32)(unsafe.Add(b, uint32(e)+264)) = 462
	f6 = 12
	t = E + f6
	*(*int32)(unsafe.Add(b, uint32(e)+260)) = t
	f7 = 0
	*(*int32)(unsafe.Add(b, uint32(e)+256)) = f7
	base.MemoryFill(m, e+f6, f7, int32(244))
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	f8 = Fn1382(m, e+260, -1, e+256, e+272)
	b = m.M
	a = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if f8 != 0 {
		u = f8
		goto e
	}
	f9 = *(*int32)(unsafe.Add(b, uint32(e)+288))
	kN = *(*int32)(unsafe.Add(b, uint32(e)+276))
	if kN == 1635018093 {
		goto b0
	}
	m.StepsLeft = a - 1
	hq = Fn1383(m, e+260, f9)
	b = m.M
	a = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if hq == 0 {
		goto bZ
	}
	u = hq
e:
	hs = 3
	if u == hs {
		goto b1
	}
	ht = hs
b2:
	if 3 <= uint32(u) {
		dG = l1
		dH = c
		dI = d
		dJ = f
		dK = k
		dL = ht
		goto P
	}
	dG = l1
	dH = c
	dI = d
	dJ = f
	dK = k
	dL = 1
P:
	m.G0 = e + 352
	if dL == 0 {
		goto b3
	}
	hu = 0
b4:
	m.G0 = E + 96
	g = dG
	h = hu
	i = dH
	l = dI
	j = dJ
	n = dK
	goto b
bi:
	f5 = 0
	m.StepsLeft = a - 1
	kI = Fn2397(m, d, f5, f5)
	b = m.M
	a = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if kI != 0 {
		av = l1
		aw = c
		ax = d
		goto g
	}
	goto H
bh:
	cB = 0
	fT = r + -48
	m.StepsLeft = a - 1
	kt = Fn2385(m, d, fT, 18)
	b = m.M
	a = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if kt != 18 {
		g = l1
		h = cB
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	cC = fT
	cD = 9205107
	fU = 3
b5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(cC))))
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(cD))))
	if fV == fW {
		goto b6
	}
	fY = fV - fW
b7:
	if fY != 0 {
		g = l1
		h = cB
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+19)))
	kv = base.B2i32(N != 76)
	if base.B2i32(base.B2i32(N == 32)|base.B2i32(N == 88) == 0)&kv != 0 {
		g = l1
		h = cB
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if N != 88 {
		goto b8
	}
	kE = int32(*(*uint16)(unsafe.Add(b, uint32(c)+28)))
	kF = int32(*(*uint8)(unsafe.Add(b, uint32(c)+30)))
	f3 = 16
	f4 = 1
	*(*int32)(unsafe.Add(b, uint32(O))) = kE | kF<<(uint(f3)%32) + f4
	kG = int32(*(*uint16)(unsafe.Add(b, uint32(c)+31)))
	kH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+33)))
	cF = kG | kH<<(uint(f3)%32) + f4
Q:
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = cF
b9:
	*(*int32)(unsafe.Add(b, uint32(O)+16)) = 8
	g = l1
	h = O
	i = c
	l = d
	j = f
	n = k
	goto b
bg:
	cz = 0
	m.StepsLeft = a - 1
	kk = Fn2385(m, d, r+-48, 2)
	b = m.M
	a = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk != 2 {
		g = l1
		h = cz
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if fM != 0 {
		g = l1
		h = cz
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	km = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	fN = km | fM<<8
	if fN == 0 {
		g = l1
		h = cz
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	cA = fN
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cA <= 0 {
		goto R
	}
	m.StepsLeft = a - 1
	ko = Fn2385(m, d, r+-48, 16)
	b = m.M
	a = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if ko != 16 {
		goto R
	}
	fO = int32(*(*uint16)(unsafe.Add(b, uint32(c)+22)))
	kq = *(*int32)(unsafe.Add(b, uint32(z)+16))
	if uint32(kq) <= uint32(fO) {
		goto cb
	}
cc:
	cA = cA - 1
	goto ca
bf:
	m.StepsLeft = a - 1
	kh = Fn1393(m, d, r+-48)
	b = m.M
	a = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = *(*int32)(unsafe.Add(b, uint32(c)+16))
	g = l1
	h = kj
	i = c
	l = d
	j = f
	n = k
	goto b
be:
	m.StepsLeft = a - 1
	cy = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = cy
	m.StepsLeft = a - 1
	ke = Fn1392(m, d, r+-48, 0)
	b = m.M
	a = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke != 0 {
		g = l1
		h = cy
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	Fn4610(m, cy)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto w
bd:
	L = 0
	m.StepsLeft = a - 1
	jZ = Fn2385(m, d, r+-48, 8)
	b = m.M
	a = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ != 8 {
		g = l1
		h = L
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	j1 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if j1 != 1296190537 {
		goto cd
	}
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fy = r + -48
	m.StepsLeft = a - 1
	j3 = Fn2385(m, d, fy, 8)
	b = m.M
	a = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if j3 != 8 {
		goto w
	}
	j5 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	fz = j5 << 24
	if fz < 0 {
		g = l1
		h = L
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+23)))
	j6 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+21)))
	j7 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+22)))
	fB = 8
	fC = fA | (j6<<16 | j7<<(uint(fB)%32) | fz) + fA&1
	fD = *(*int32)(unsafe.Add(b, uint32(c)+16))
	fE = 16711935
	if base.I32_rotr(fD&fE, fB)|base.I32_rotr(fD, int32(24))&fE == 1112361028 {
		goto ce
	}
	m.StepsLeft = a - 1
	kb = Fn2397(m, d, fC, 1)
	b = m.M
	a = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb == 0 {
		goto h
	}
	g = l1
	h = L
	i = c
	l = d
	j = f
	n = k
	goto b
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cw = Fn1400(m, d)
	b = m.M
	a = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	jQ = Fn2385(m, d, r+-48, 4)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ != 4 {
		goto x
	}
	if cw == 1 {
		goto w
	}
	jS = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if jS != 1664249962 {
		goto cf
	}
	m.StepsLeft = a - 1
	jV = Fn2397(m, d, 3, 1)
	b = m.M
	a = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fx = Fn1399(m, d)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if fx != 0 {
		g = l1
		h = fx
		i = c
		l = d
		j = f
		n = k
		goto b
	}
x:
	cx = 0
	m.StepsLeft = a - 1
	Fn5906(m, cx, 2, 8465006, cx)
	b = m.M
	a = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	g = l1
	h = cx
	i = c
	l = d
	j = f
	n = k
	goto b
bb:
	m.StepsLeft = a - 1
	jN = Fn1399(m, d)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	g = l1
	h = jN
	i = c
	l = d
	j = f
	n = k
	goto b
ba:
	m.StepsLeft = a - 1
	jL = Fn1398(m, d, 1)
	b = m.M
	a = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	g = l1
	h = jL
	i = c
	l = d
	j = f
	n = k
	goto b
a9:
	m.StepsLeft = a - 1
	jJ = Fn1398(m, d, 0)
	b = m.M
	a = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	g = l1
	h = jJ
	i = c
	l = d
	j = f
	n = k
	goto b
a8:
	cs = 0
	m.StepsLeft = a - 1
	jy = Fn2397(m, d, 11, 1)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy != 0 {
		g = l1
		h = cs
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	jA = Fn2385(m, d, r+-48, 16)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if jA != 16 {
		g = l1
		h = cs
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if aQ == 12 {
		goto cg
	}
	if base.B2i32(aQ&2147483631 != 108)&base.B2i32(65 <= uint32(aQ))|base.B2i32(aQ < 13) != 0 {
		g = l1
		h = cs
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	cu = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(cu))) = jH
	fu = *(*int32)(unsafe.Add(b, uint32(c)+24))
	fv = fu >> 31
	*(*int32)(unsafe.Add(b, uint32(cu)+4)) = fu ^ fv - fv
	jI = int32(*(*uint16)(unsafe.Add(b, uint32(c)+30)))
	cv = cu
	fw = jI
ch:
	*(*int32)(unsafe.Add(b, uint32(cv)+16)) = fw
	g = l1
	h = cv
	i = c
	l = d
	j = f
	n = k
	goto b
a7:
	fp = 0
	m.StepsLeft = a - 1
	jt = Fn2397(m, d, 11, 1)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if jt != 0 {
		g = l1
		h = fp
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	jv = Fn2385(m, d, r+-48, 8)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if jv != 8 {
		g = l1
		h = fp
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	cr = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aP = 16711935
	fr = 8
	fs = 24
	*(*int32)(unsafe.Add(b, uint32(cr)+4)) = base.I32_rotr(fq&aP, fr) | base.I32_rotr(fq, fs)&aP
	ft = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(cr))) = base.I32_rotr(ft&aP, fr) | base.I32_rotr(ft, fs)&aP
	g = l1
	h = cr
	i = c
	l = d
	j = f
	n = k
	goto b
a6:
	fg = 0
	m.StepsLeft = a - 1
	jh = Fn2397(m, d, 5, 1)
	b = m.M
	a = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if jh != 0 {
		g = l1
		h = fg
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	K = r + -48
	m.StepsLeft = a - 1
	jj = Fn2385(m, d, K, 32)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if jj != 32 {
		g = l1
		h = fg
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	aK = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	bY = 0
	b0 = 4
	b1 = 0
	ab = bY
	bZ = b0
	s = b1
ci:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ab != 5 {
		goto cj
	}
	aL = s + 5
	fh = aL + s
	if uint32(fh) < uint32(aL) {
		goto ck
	}
	fi = fh
cl:
	b3 = aL
	b5 = s - 1
	b7 = 0
	ac = b3
	b4 = b5
	b6 = b7
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ac != fi {
		goto cn
	}
	aM = 5
	fj = aM + s
	if uint32(fj) < uint32(aM) {
		goto co
	}
	fk = fj
cp:
	b9 = aM
	cb = s - 1
	cd = 0
	ad = b9
	ca = cb
	cc = cd
cq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad != fk {
		goto cr
	}
	jp = base.I32_div_u_s(b6-cc, int32(20))
	*(*int32)(unsafe.Add(b, uint32(aK))) = jp
	aN = s*3 + 5
	fl = aN + s
	if uint32(fl) < uint32(aN) {
		goto cs
	}
	fm = fl
ct:
	cf = aN
	ch = s - 1
	cj = 0
	ae = cf
	cg = ch
	ci = cj
cu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae != fm {
		goto cv
	}
	aO = s<<1 + 5
	fn = aO + s
	if uint32(fn) < uint32(aO) {
		goto cw
	}
	fo = fn
cx:
	cl = aO
	cn = s - 1
	cp = 0
	af = cl
	cm = cn
	co = cp
cy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af != fo {
		goto cz
	}
	*(*int64)(unsafe.Add(b, uint32(aK)+16)) = 0
	js = base.I32_div_u_s(ci-co, int32(20))
	*(*int32)(unsafe.Add(b, uint32(aK)+4)) = js
	g = l1
	h = aK
	i = c
	l = d
	j = f
	n = k
	goto b
a5:
	fb = 0
	m.StepsLeft = a - 1
	jb = Fn2397(m, d, 8, 1)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb != 0 {
		g = l1
		h = fb
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	jd = Fn2385(m, d, r+-48, 9)
	b = m.M
	a = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if uint32(jd) < 9 {
		g = l1
		h = fb
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	aI = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	*(*int32)(unsafe.Add(b, uint32(aI)+16)) = jg
	fc = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aJ = 16711935
	fd = 8
	fe = 24
	*(*int32)(unsafe.Add(b, uint32(aI))) = base.I32_rotr(fc&aJ, fd) | base.I32_rotr(fc, fe)&aJ
	ff = *(*int32)(unsafe.Add(b, uint32(c)+20))
	*(*int32)(unsafe.Add(b, uint32(aI)+4)) = base.I32_rotr(ff&aJ, fd) | base.I32_rotr(ff, fe)&aJ
	g = l1
	h = aI
	i = c
	l = d
	j = f
	n = k
	goto b
a4:
	if aE != 0 {
		goto cA
	}
	m.StepsLeft = a - 1
	i9 = Fn1396(m, d, 0)
	b = m.M
	a = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	g = l1
	h = i9
	i = c
	l = d
	j = f
	n = k
	goto b
a3:
	e8 = 0
	m.StepsLeft = a - 1
	i0 = Fn2397(m, d, 3, 1)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if i0 != 0 {
		g = l1
		h = e8
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	i2 = Fn2385(m, d, r+-48, 5)
	b = m.M
	a = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 != 5 {
		g = l1
		h = e8
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	aa = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aa)+20)) = 3
	i5 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+16)))
	*(*int32)(unsafe.Add(b, uint32(aa))) = i5
	i6 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+18)))
	*(*int32)(unsafe.Add(b, uint32(aa)+4)) = i6
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	fa = 7
	*(*int32)(unsafe.Add(b, uint32(aa)+16)) = int32(uint32(base.I32_extend8_s(e9))>>(uint(fa)%32)) & (e9&fa + 1)
	g = l1
	h = aa
	i = c
	l = d
	j = f
	n = k
	goto b
cA:
	m.StepsLeft = a - 1
	i7 = Fn1396(m, d, aE)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	g = l1
	h = i7
	i = c
	l = d
	j = f
	n = k
	goto b
cj:
	jm = int32(*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(ab)>>3)))))
	b2 = 1
	bY = ab + b2
	b0 = bZ - b2
	b1 = int32(int64(int32(uint32(jm)>>(uint((ab^-1)&7)%32))&b2<<(uint(bZ)%32)) + int64(s))
	ab = bY
	bZ = b0
	s = b1
	goto ci
ck:
	fi = aL
	goto cl
cn:
	jn = int32(*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(ac)>>3)))))
	b8 = 1
	b3 = ac + b8
	b5 = b4 - b8
	b7 = int32(int64(int32(uint32(jn)>>(uint((ac^-1)&7)%32))&b8<<(uint(b4)%32)) + int64(b6))
	ac = b3
	b4 = b5
	b6 = b7
	goto cm
co:
	fk = aM
	goto cp
cr:
	jo = int32(*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(ad)>>3)))))
	ce = 1
	b9 = ad + ce
	cb = ca - ce
	cd = int32(int64(int32(uint32(jo)>>(uint((ad^-1)&7)%32))&ce<<(uint(ca)%32)) + int64(cc))
	ad = b9
	ca = cb
	cc = cd
	goto cq
cs:
	fm = aN
	goto ct
cv:
	jq = int32(*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(ae)>>3)))))
	ck = 1
	cf = ae + ck
	ch = cg - ck
	cj = int32(int64(int32(uint32(jq)>>(uint((ae^-1)&7)%32))&ck<<(uint(cg)%32)) + int64(ci))
	ae = cf
	cg = ch
	ci = cj
	goto cu
cw:
	fo = aO
	goto cx
cz:
	jr = int32(*(*uint8)(unsafe.Add(b, uint32(K+int32(uint32(af)>>3)))))
	cq = 1
	cl = af + cq
	cn = cm - cq
	cp = int32(int64(int32(uint32(jr)>>(uint((af^-1)&7)%32))&cq<<(uint(cm)%32)) + int64(co))
	af = cl
	cm = cn
	co = cp
	goto cy
cg:
	m.StepsLeft = a - 1
	ct = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = int32(*(*uint16)(unsafe.Add(b, uint32(c)+20)))
	*(*int32)(unsafe.Add(b, uint32(ct))) = jD
	jE = int32(*(*uint16)(unsafe.Add(b, uint32(c)+22)))
	*(*int32)(unsafe.Add(b, uint32(ct)+4)) = jE
	jF = int32(*(*uint8)(unsafe.Add(b, uint32(c)+27)))
	cv = ct
	fw = jF
	goto ch
cf:
	if cw <= 0 {
		goto x
	}
	m.StepsLeft = a - 1
	jT = Fn2397(m, d, cw-8, 1)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if jT == 0 {
		goto G
	}
	goto x
cd:
	j2 = *(*int32)(unsafe.Add(b, uint32(r+-44)))
	if j2 != 541934160 {
		g = l1
		h = L
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	goto h
ce:
	if uint32(fC) < 9 {
		g = l1
		h = L
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	j8 = Fn2385(m, d, fy, 9)
	b = m.M
	a = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	if j8 != 9 {
		g = l1
		h = L
		i = c
		l = d
		j = f
		n = k
		goto b
	}
	fF = int32(*(*uint16)(unsafe.Add(b, uint32(c)+16)))
	fG = 8
	fH = base.I32_extend16_s(fF<<(uint(fG)%32) | int32(uint32(fF)>>(uint(fG)%32)))
	if fH <= 0 {
		goto h
	}
	fI = int32(*(*uint16)(unsafe.Add(b, uint32(c)+18)))
	fJ = 8
	fK = base.I32_extend16_s(fI<<(uint(fJ)%32) | int32(uint32(fI)>>(uint(fJ)%32)))
	if fK <= 0 {
		goto h
	}
	fL = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if 31 < uint32((fL-1)&255) {
		goto h
	}
	m.StepsLeft = a - 1
	ag = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(ag)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(ag)+16)) = fL
	*(*int32)(unsafe.Add(b, uint32(ag)+4)) = fK
	*(*int32)(unsafe.Add(b, uint32(ag))) = fH
	g = l1
	h = ag
	i = c
	l = d
	j = f
	n = k
	goto b
cB:
	fP = *(*int32)(unsafe.Add(b, uint32(z)))
	if fP != 0 {
		goto cC
	}
	fQ = 256
cD:
	*(*int32)(unsafe.Add(b, uint32(z))) = fQ
	fR = *(*int32)(unsafe.Add(b, uint32(z)+4))
	if fR != 0 {
		goto cE
	}
	fS = 256
cF:
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = fS
	g = l1
	h = z
	i = c
	l = d
	j = f
	n = k
	goto b
R:
	goto cB
cb:
	kr = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int32)(unsafe.Add(b, uint32(z))) = kr
	*(*int32)(unsafe.Add(b, uint32(z)+16)) = fO
	ks = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = ks
	goto cc
cC:
	fQ = fP
	goto cD
cE:
	fS = fR
	goto cF
b6:
	cE = 1
	fX = fU - cE
	if fX != 0 {
		cC = cC + cE
		cD = cD + cE
		fU = fX
		goto b5
	}
	fY = 0
	goto b7
b8:
	if N == 76 {
		kB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+25)))
		f1 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+26)))
		f2 = 1
		*(*int32)(unsafe.Add(b, uint32(O))) = kB | f1&63<<8 + f2
		kC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+27)))
		kD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+28)))
		cF = kC<<2 | int32(uint32(f1)>>6) | kD&15<<10 + f2
		goto Q
	}
	if N != 32 {
		goto b9
	}
	kx = int32(*(*uint8)(unsafe.Add(b, uint32(c)+30)))
	ky = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	fZ = 63
	f0 = 8
	*(*int32)(unsafe.Add(b, uint32(O))) = kx | ky&fZ<<(uint(f0)%32)
	kz = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	kA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+33)))
	cF = kz | kA&fZ<<(uint(f0)%32)
	goto Q
bX:
	hK = 0
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = hK
	*(*int64)(unsafe.Add(b, uint32(P))) = hK
	goto bY
d:
	hr = 0
	if base.B2i32(P == hr)|o == hr {
		goto cG
	}
	if o != 0 {
		u = o
		goto e
	}
cH:
	dG = l1
	dH = c
	dI = d
	dJ = f
	dK = k
	dL = 0
	goto P
y:
	o = 4
	goto d
f:
	o = 2
	goto d
cI:
	o = 0
	goto d
S:
	goto cI
b0:
	ga = e + 229
	aR = f9
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	gb = Fn1382(m, e+260, aR, e+256, e+292)
	b = m.M
	a = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if gb != 0 {
		u = gb
		goto e
	}
	cG = *(*int32)(unsafe.Add(b, uint32(e)+296))
	if cG != 1717924457 {
		goto cK
	}
	lM = *(*int32)(unsafe.Add(b, uint32(e)+308))
	dt = lM
cL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g8 = Fn1382(m, e+260, dt, e+256, e+332)
	b = m.M
	a = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if g8 != 0 {
		dF = g8
		goto T
	}
	lO = *(*int32)(unsafe.Add(b, uint32(e)+336))
	if lO == 1735223652 {
		goto cM
	}
	l7 = *(*int32)(unsafe.Add(b, uint32(e)+348))
	m.StepsLeft = a - 1
	hm = Fn1383(m, e+260, l7)
	b = m.M
	a = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	if hm != 0 {
		dF = hm
		goto T
	}
cN:
	l9 = *(*int32)(unsafe.Add(b, uint32(e)+332))
	hn = dt - l9
	if hn != 0 {
		dt = hn
		goto cL
	}
i:
	ma = *(*int32)(unsafe.Add(b, uint32(e)+292))
	ho = aR - ma
	if ho != 0 {
		aR = ho
		goto cJ
	}
	mb = int32(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	if mb != 0 {
		goto cO
	}
	hp = 4
cP:
	u = hp
	goto e
cK:
	if cG != 1886548073 {
		goto cQ
	}
	kS = *(*int32)(unsafe.Add(b, uint32(e)+308))
	cJ = kS
cR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	gf = Fn1382(m, e+260, cJ, e+256, e+312)
	b = m.M
	a = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if gf != 0 {
		ba = gf
		goto z
	}
	Q = *(*int32)(unsafe.Add(b, uint32(e)+328))
	gg = *(*int32)(unsafe.Add(b, uint32(e)+316))
	if gg != 1634562153 {
		goto cS
	}
	gL = 4
	if uint32(Q) < uint32(gL) {
		o = gL
		goto d
	}
	de = 2
	m.StepsLeft = a - 1
	gM = Fn1387(m, t, 4)
	b = m.M
	a = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if gM == 0 {
		o = de
		goto d
	}
	gN = 4
	df = gM
	dg = gN
	dh = 0
cT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dg != 0 {
		goto cU
	}
	ln = *(*int32)(unsafe.Add(b, uint32(e)+320))
	if ln != 0 {
		goto cV
	}
	am = 2
cW:
	gP = 1
	gQ = am | gP
	lo = *(*int32)(unsafe.Add(b, uint32(e)+324))
	a0 = lo & gP
	if a0 != 0 {
		goto cX
	}
	gR = -129
cY:
	a1 = a0 + 1
	lp = int32(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	lq = int32(*(*uint8)(unsafe.Add(b, uint32(e)+66)))
	an = gN
	ao = lq
	di = lp
	a2 = 0
cZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a2 == dh {
		goto c0
	}
	if base.B2i32(a2 == 32)|base.B2i32(31 < uint32(ao&255)) != 0 {
		goto c1
	}
	dj = an + gQ
	if uint32(Q) < uint32(dj) {
		goto y
	}
	m.StepsLeft = a - 1
	dk = Fn1387(m, t, gQ)
	b = m.M
	a = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	if dk == 0 {
		o = de
		goto d
	}
	dl = dk
	dm = am
	a3 = 0
c2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dm != 0 {
		goto c3
	}
	dn = dk + am
	do = 1
	a4 = 0
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if do != 0 {
		goto c5
	}
	a5 = 0
	a6 = dj
	S = ao
	dp = di
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a5 != a4 {
		goto c7
	}
	an = a4*a1 + dj
	ao = S
	di = dp
	a2 = a2 + 1
	goto cZ
c8:
	lK = *(*int32)(unsafe.Add(b, uint32(e)+308))
	m.StepsLeft = a - 1
	g7 = Fn1383(m, e+260, lK)
	b = m.M
	a = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if g7 != 0 {
		u = g7
		goto e
	}
	goto i
c9:
	*(*uint8)(unsafe.Add(b, uint32(e)+14)) = uint8(aS)
	lH = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+12)) = uint8(lH)
	lI = *(*int32)(unsafe.Add(b, uint32(e)+308))
	m.StepsLeft = a - 1
	g6 = Fn1383(m, e+260, lI-ah)
	b = m.M
	a = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if g6 != 0 {
		u = g6
		goto e
	}
	goto i
cQ:
	if cG != 1836345712 {
		goto c8
	}
	gc = 4
	kP = *(*int32)(unsafe.Add(b, uint32(e)+300))
	if kP != 0 {
		goto da
	}
	ah = 2
db:
	if uint32(aR) < uint32(ah) {
		u = gc
		goto e
	}
	m.StepsLeft = a - 1
	gd = Fn1387(m, t, ah)
	b = m.M
	a = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if gd == 0 {
		goto dc
	}
	cH = gd
	cI = ah
	aS = 0
dd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cI != 0 {
		goto de
	}
	if uint32(aS) <= 255 {
		goto c9
	}
	u = 3
	goto e
da:
	ah = gc
	goto db
dc:
	u = 2
	goto e
de:
	ge = 1
	kR = int32(*(*uint8)(unsafe.Add(b, uint32(cH))))
	cH = cH + ge
	cI = cI - ge
	aS = kR | aS<<8
	goto dd
p:
	lG = *(*int32)(unsafe.Add(b, uint32(e)+312))
	g5 = cJ - lG
	if g5 != 0 {
		cJ = g5
		goto cR
	}
	goto i
j:
	*(*uint8)(unsafe.Add(b, uint32(e)+131)) = uint8(ar)
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(aq)
	*(*uint8)(unsafe.Add(b, uint32(e)+13)) = uint8(as)
	if T != 1 {
		o = T
		goto d
	}
	goto p
z:
	if ba != 1 {
		u = ba
		goto e
	}
	goto i
q:
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(a8)
	B = e + 12
	a9 = 1
	ly = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ly == 0 {
		ap = a9
		goto r
	}
	lz = int32(*(*uint8)(unsafe.Add(b, uint32(B)+119)))
	if lz == 0 {
		ap = a9
		goto r
	}
	lA = int32(*(*uint8)(unsafe.Add(b, uint32(B)+216)))
	if lA == 0 {
		ap = a9
		goto r
	}
	lB = int32(*(*uint8)(unsafe.Add(b, uint32(B)+2)))
	m.StepsLeft = a - 1
	lC = Fn1386(m, B, lB, 0)
	b = m.M
	a = m.StepsLeft
	if lC != 0 {
		ap = a9
		goto r
	}
	lD = int32(*(*uint8)(unsafe.Add(b, uint32(B)+1)))
	if lD != 0 {
		goto df
	}
dg:
	ap = 0
r:
	if ap == 0 {
		goto S
	}
	m.StepsLeft = a - 1
	g4 = Fn1383(m, e+260, Q-a7)
	b = m.M
	a = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if g4 == 0 {
		goto p
	}
	ba = g4
	goto z
c1:
	*(*uint8)(unsafe.Add(b, uint32(e)+66)) = uint8(ao)
	a7 = an
	a8 = 1
	goto q
c0:
	*(*uint8)(unsafe.Add(b, uint32(e)+66)) = uint8(ao)
	a7 = an
	a8 = di
	goto q
dh:
	m.StepsLeft = a - 1
	g3 = Fn1383(m, e+260, Q)
	b = m.M
	a = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if g3 != 0 {
		ba = g3
		goto z
	}
	goto p
cS:
	if gg != 1868787817 {
		goto dh
	}
	kU = int32(*(*uint8)(unsafe.Add(b, uint32(e)+131)))
	kV = int32(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	kW = int32(*(*uint8)(unsafe.Add(b, uint32(e)+13)))
	F = kV
	w = kU
	A = 1
	x = kW
	cK = Q
di:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	gh = Fn1382(m, e+260, cK, e+256, e+332)
	b = m.M
	a = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if gh != 0 {
		aq = F
		T = gh
		ar = w
		as = x
		goto j
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+348))
	aT = *(*int32)(unsafe.Add(b, uint32(e)+336))
	if aT != 1127315041 {
		goto dj
	}
	gA = 4
	if uint32(y) < 3 {
		o = gA
		goto d
	}
	m.StepsLeft = a - 1
	gB = Fn1387(m, t, 3)
	b = m.M
	a = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if gB == 0 {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(gB)+2)))
	if aW&96 == 32 {
		o = gA
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+228)))
	if base.B2i32(7 < uint32(c4))|base.B2i32(255 < uint32(A)) == 0 {
		goto dk
	}
	c6 = 1
dl:
	m.StepsLeft = a - 1
	gG = Fn1383(m, e+260, y-3)
	b = m.M
	a = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if gG == 0 {
		aj = c6
		ak = w
		al = x
		goto s
	}
	aq = c6
	T = gG
	ar = w
	as = x
	goto j
dm:
	*(*uint8)(unsafe.Add(b, uint32(e)+131)) = uint8(ak)
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(aj)
	*(*uint8)(unsafe.Add(b, uint32(e)+13)) = uint8(al)
	goto p
s:
	lk = *(*int32)(unsafe.Add(b, uint32(e)+332))
	gK = cK - lk
	if gK != 0 {
		F = aj
		w = ak
		A = A + 1
		x = al
		cK = gK
		goto di
	}
	goto dm
A:
	if aZ != 0 {
		aq = F
		T = aZ
		ar = w
		as = aY
		goto j
	}
	aj = F
	ak = w
	al = aY
	goto s
dn:
	m.StepsLeft = a - 1
	li = Fn1383(m, e+260, y)
	b = m.M
	a = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	aY = x
	aZ = li
	goto A
do:
	if 44 <= uint32(y) {
		goto dp
	}
	m.StepsLeft = a - 1
	lg = Fn1383(m, e+260, y)
	b = m.M
	a = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	aY = x
	aZ = lg
	goto A
dj:
	if aT == 1131967841 {
		goto do
	}
	if aT != 1769498992 {
		goto dq
	}
	ai = 4
	if y == 0 {
		o = ai
		goto d
	}
	m.StepsLeft = a - 1
	gr = Fn1387(m, t, 1)
	b = m.M
	a = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if gr == 0 {
		goto f
	}
	cT = gr
	cU = 1
	G = 0
dr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cU != 0 {
		goto ds
	}
	if G == 0 {
		o = ai
		goto d
	}
	gt = G + 1
	if uint32(y) < uint32(gt) {
		o = ai
		goto d
	}
	m.StepsLeft = a - 1
	gu = Fn1387(m, t, 1)
	b = m.M
	a = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if gu == 0 {
		goto f
	}
	cV = gu
	cW = 1
	R = 0
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cW != 0 {
		goto du
	}
	if R == 0 {
		o = ai
		goto d
	}
	cX = 1
dv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cX == G {
		goto dw
	}
	m.StepsLeft = a - 1
	gw = Fn1387(m, t, 1)
	b = m.M
	a = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if gw == 0 {
		goto f
	}
	cY = gw
	cZ = 1
	c0 = 0
dx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cZ != 0 {
		goto dy
	}
	if c0 != R {
		o = ai
		goto d
	}
	gy = cX + 1
	if gy != 34 {
		cX = gy
		goto dv
	}
	o = 3
	goto d
dq:
	if aT != 1701868393 {
		goto dn
	}
	if uint32(y) < 8 {
		goto y
	}
	m.StepsLeft = a - 1
	cL = Fn1387(m, t, 8)
	b = m.M
	a = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if cL == 0 {
		goto f
	}
	gi = 4
	cM = cL
	cN = gi
	aU = 0
dz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cN != 0 {
		goto dA
	}
	gk = 0
	gl = 4
	cO = cL + gl
	cP = gl
	aV = gk
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cP != 0 {
		goto dC
	}
	if base.B2i32(aU == gk)|base.B2i32(aV == 0) != 0 {
		o = gi
		goto d
	}
	gn = 255
	gp = w & gn
	if base.B2i32(7 < uint32(gp))|base.B2i32(uint32(gn) < uint32(A)) == 0 {
		goto dD
	}
	cR = 1
	cS = w
dE:
	m.StepsLeft = a - 1
	gq = Fn1383(m, e+260, y-8)
	b = m.M
	a = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if gq != 0 {
		aq = cR
		T = gq
		ar = cS
		as = x
		goto j
	}
	aj = cR
	ak = cS
	al = x
	goto s
dA:
	gj = 1
	kZ = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	cM = cM + gj
	cN = cN - gj
	aU = kZ | aU<<8
	goto dz
dC:
	gm = 1
	k0 = int32(*(*uint8)(unsafe.Add(b, uint32(cO))))
	cO = cO + gm
	cP = cP - gm
	aV = k0 | aV<<8
	goto dB
dD:
	cQ = e + 132 + gp*12
	*(*int32)(unsafe.Add(b, uint32(cQ)+8)) = aV
	*(*int32)(unsafe.Add(b, uint32(cQ)+4)) = aU
	*(*uint8)(unsafe.Add(b, uint32(cQ))) = uint8(A)
	cR = F
	cS = w + 1
	goto dE
ds:
	gs = 1
	k3 = int32(*(*uint8)(unsafe.Add(b, uint32(cT))))
	cT = cT + gs
	cU = cU - gs
	G = k3 | G<<8
	goto dr
du:
	gv = 1
	k5 = int32(*(*uint8)(unsafe.Add(b, uint32(cV))))
	cV = cV + gv
	cW = cW - gv
	R = k5 | R<<8
	goto dt
dw:
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+228)))
	if base.B2i32(7 < uint32(c1))|base.B2i32(255 < uint32(A|G|R)) == 0 {
		goto dF
	}
	c3 = 1
dG:
	m.StepsLeft = a - 1
	gz = Fn1383(m, e+260, y-gt)
	b = m.M
	a = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if gz != 0 {
		aq = c3
		T = gz
		ar = w
		as = x
		goto j
	}
	aj = c3
	ak = w
	al = x
	goto s
dy:
	gx = 1
	k7 = int32(*(*uint8)(unsafe.Add(b, uint32(cY))))
	cY = cY + gx
	cZ = cZ - gx
	c0 = k7 | c0<<8
	goto dx
dF:
	c2 = ga + c1*3
	*(*uint8)(unsafe.Add(b, uint32(c2)+2)) = uint8(G)
	*(*uint8)(unsafe.Add(b, uint32(c2)+1)) = uint8(R)
	*(*uint8)(unsafe.Add(b, uint32(c2))) = uint8(A)
	k8 = c1 + 1
	*(*uint8)(unsafe.Add(b, uint32(e)+228)) = uint8(k8)
	c3 = F
	goto dG
dk:
	gC = 3
	c5 = ga + c4*gC
	if aW&16 != 0 {
		goto dH
	}
	gD = gC
dI:
	*(*uint8)(unsafe.Add(b, uint32(c5)+2)) = uint8(gD)
	if aW&32 != 0 {
		goto dJ
	}
	gE = 10
dK:
	if aW&64 != 0 {
		goto dL
	}
	gF = 8
dM:
	*(*uint8)(unsafe.Add(b, uint32(c5)+1)) = uint8(gF)
	*(*uint8)(unsafe.Add(b, uint32(c5))) = uint8(A)
	lb = c4 + 1
	*(*uint8)(unsafe.Add(b, uint32(e)+228)) = uint8(lb)
	c6 = F
	goto dl
dH:
	gD = 1
	goto dI
dJ:
	gE = 12
	goto dK
dL:
	gF = gE
	goto dM
dp:
	m.StepsLeft = a - 1
	c7 = Fn1387(m, t, 44)
	b = m.M
	a = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if c7 == 0 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(c7))))
	gH = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if base.B2i32(c8 == 0)|base.B2i32(c8 != gH) != 0 {
		dc = c8
		dd = gH
		goto U
	}
	c9 = c7 + 1
	da = 8517834
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	db = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c9))))
	if aX == 0 {
		dc = aX
		dd = db
		goto U
	}
	gI = 1
	if aX == db {
		c9 = c9 + gI
		da = da + gI
		goto dN
	}
	dc = aX
	dd = db
U:
	if dc-dd != 0 {
		goto dO
	}
	gJ = 1
dP:
	m.StepsLeft = a - 1
	le = Fn1383(m, e+260, y-44)
	b = m.M
	a = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	aY = gJ
	aZ = le
	goto A
dO:
	gJ = x
	goto dP
cU:
	gO = 1
	lm = int32(*(*uint8)(unsafe.Add(b, uint32(df))))
	df = df + gO
	dg = dg - gO
	dh = lm | dh<<8
	goto cT
cV:
	am = 4
	goto cW
cX:
	gR = -32769
	goto cY
c3:
	gS = 1
	ls = int32(*(*uint8)(unsafe.Add(b, uint32(dl))))
	dl = dl + gS
	dm = dm - gS
	a3 = ls | a3<<8
	goto c2
c5:
	gT = 1
	lt = int32(*(*uint8)(unsafe.Add(b, uint32(dn))))
	dn = dn + gT
	do = do - gT
	a4 = lt | a4<<8
	goto c4
V:
	a5 = a5 + 1
	a6 = a6 + a1
	S = g1
	dp = g2
	goto c6
dQ:
	g1 = S
	g2 = 1
	goto V
dR:
	lw = 32
	*(*uint8)(unsafe.Add(b, uint32(e)+66)) = uint8(lw)
	a7 = a6
	a8 = 1
	goto q
dS:
	*(*uint8)(unsafe.Add(b, uint32(e)+66)) = uint8(S)
	a7 = an + (a0<<5 | am + 33)
	a8 = 1
	goto q
c7:
	if a5 == 32 {
		goto dS
	}
	gU = S & 255
	if 31 < uint32(gU) {
		goto dR
	}
	if uint32(Q) < uint32(a6+a0+1) {
		goto y
	}
	m.StepsLeft = a - 1
	gV = Fn1387(m, t, a1)
	b = m.M
	a = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	if gV == 0 {
		o = de
		goto d
	}
	dq = gV
	dr = a1
	ds = 0
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dr != 0 {
		goto dU
	}
	gX = ds & gR
	gY = 255
	if base.B2i32(uint32(gY) < uint32(gX))|base.B2i32(uint32(gY) < uint32(a3)) != 0 {
		goto dQ
	}
	gZ = 1
	g0 = e + 67 + gU<<(uint(gZ)%32)
	*(*uint8)(unsafe.Add(b, uint32(g0)+1)) = uint8(a3)
	*(*uint8)(unsafe.Add(b, uint32(g0))) = uint8(gX)
	g1 = S + gZ
	g2 = dp
	goto V
dU:
	gW = 1
	lv = int32(*(*uint8)(unsafe.Add(b, uint32(dq))))
	dq = dq + gW
	dr = dr - gW
	ds = lv | ds<<8
	goto dT
df:
	lE = *(*int32)(unsafe.Add(b, uint32(B)+16))
	*(*int32)(unsafe.Add(b, uint32(B)+16)) = lE + 1
	goto dg
dV:
	if dF != 1 {
		u = dF
		goto e
	}
	goto i
T:
	goto dV
cM:
	du = 4
	g9 = *(*int32)(unsafe.Add(b, uint32(e)+348))
	lP = *(*int32)(unsafe.Add(b, uint32(e)+340))
	if lP != 0 {
		goto dW
	}
	C = 2
dX:
	ha = C + 2
	if uint32(g9) < uint32(ha) {
		o = du
		goto d
	}
	m.StepsLeft = a - 1
	dv = Fn1387(m, t, ha)
	b = m.M
	a = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if dv == 0 {
		goto f
	}
	hb = 0
	dw = dv
	dx = C
	bb = hb
dY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dx != 0 {
		goto dZ
	}
	dy = C + dv
	dz = 2
	dA = 0
d0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dz != 0 {
		goto d1
	}
	lT = int32(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	lU = int32(*(*uint8)(unsafe.Add(b, uint32(e)+33)))
	bc = hb
	dB = lT
	dC = C<<1 + 2
	at = lU
d2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bc != dA {
		goto d3
	}
	he = dB
d4:
	*(*uint8)(unsafe.Add(b, uint32(e)+32)) = uint8(he)
	*(*uint8)(unsafe.Add(b, uint32(e)+33)) = uint8(at)
	D = e + 12
	bd = 1
	lV = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if lV == 0 {
		au = bd
		goto t
	}
	lW = int32(*(*uint8)(unsafe.Add(b, uint32(D)+119)))
	if lW == 0 {
		au = bd
		goto t
	}
	lX = int32(*(*uint8)(unsafe.Add(b, uint32(D)+216)))
	if lX == 0 {
		au = bd
		goto t
	}
	lY = int32(*(*uint8)(unsafe.Add(b, uint32(D)+2)))
	m.StepsLeft = a - 1
	lZ = Fn1386(m, D, lY, 0)
	b = m.M
	a = m.StepsLeft
	if lZ != 0 {
		au = bd
		goto t
	}
	l3 = int32(*(*uint8)(unsafe.Add(b, uint32(D)+1)))
	if l3 != 0 {
		goto d5
	}
d6:
	au = 0
t:
	if au == 0 {
		goto S
	}
	goto cN
dW:
	C = du
	goto dX
dZ:
	hc = 1
	lR = int32(*(*uint8)(unsafe.Add(b, uint32(dw))))
	dw = dw + hc
	dx = dx - hc
	bb = lR | bb<<8
	goto dY
d1:
	hd = 1
	lS = int32(*(*uint8)(unsafe.Add(b, uint32(dy))))
	dy = dy + hd
	dz = dz - hd
	dA = lS | dA<<8
	goto d0
d7:
	if uint32(g9) < uint32(dC) {
		o = du
		goto d
	}
	m.StepsLeft = a - 1
	hf = Fn1387(m, t, C)
	b = m.M
	a = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if hf == 0 {
		goto f
	}
	dD = hf
	dE = C
	be = 0
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dE != 0 {
		goto d9
	}
	if base.B2i32(255 < uint32(bb))|base.B2i32(255 < uint32(be)) != 0 {
		goto W
	}
	hh = at & 255
	if 15 < uint32(hh) {
		goto W
	}
	hi = 1
	hj = e + 34 + hh<<(uint(hi)%32)
	*(*uint8)(unsafe.Add(b, uint32(hj)+1)) = uint8(bb)
	*(*uint8)(unsafe.Add(b, uint32(hj))) = uint8(be)
	hk = dB
	hl = at + hi
ea:
	bc = bc + 1
	dB = hk
	dC = C + dC
	at = hl
	goto d2
d3:
	if bc != 16 {
		goto d7
	}
	he = 1
	goto d4
d5:
	l4 = *(*int32)(unsafe.Add(b, uint32(D)+16))
	*(*int32)(unsafe.Add(b, uint32(D)+16)) = l4 + 1
	goto d6
W:
	hk = 1
	hl = at
	goto ea
d9:
	hg = 1
	l6 = int32(*(*uint8)(unsafe.Add(b, uint32(dD))))
	dD = dD + hg
	dE = dE - hg
	be = l6 | be<<8
	goto d8
cO:
	hp = 3
	goto cP
cG:
	mT = *(*int64)(unsafe.Add(b, uint32(e)+24))
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = mT
	mU = *(*int64)(unsafe.Add(b, uint32(e)+16))
	*(*int64)(unsafe.Add(b, uint32(P))) = mU
	goto cH
b1:
	ht = 2
	goto b2
b3:
	m.StepsLeft = a - 1
	dM = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	mV = *(*int64)(unsafe.Add(b, uint32(E)+80))
	*(*int64)(unsafe.Add(b, uint32(dM))) = mV
	mW = *(*int64)(unsafe.Add(b, uint32(E)+88))
	*(*int64)(unsafe.Add(b, uint32(dM)+16)) = mW
	hu = dM
	goto b4
eb:
	if bg == 0 {
		av = l1
		aw = c
		ax = d
		goto g
	}
	hz = *(*int32)(unsafe.Add(b, uint32(bg)))
	mm = *(*int32)(unsafe.Add(b, uint32(hz)+16))
	m.StepsLeft = a - 1
	mn = m.T0[mm].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = *(*int32)(unsafe.Add(b, uint32(hz)))
	g = l1
	h = mn
	i = c
	l = d
	j = f
	n = mp
	goto b
B:
	goto eb
u:
	bg = 0
	goto B
bj:
	mg = *(*int32)(unsafe.Add(b, _consts[65]))
	if uint32(mg) <= uint32(f) {
		goto u
	}
	mh = *(*int32)(unsafe.Add(b, _consts[63]))
	hv = mh + f<<4
	mi = int32(*(*uint8)(unsafe.Add(b, uint32(hv)+8)))
	if mi != 0 {
		bg = hv
		goto B
	}
	goto u
bl:
	ml = *(*int32)(unsafe.Add(b, uint32(bf)+20))
	if ml == 0 {
		bg = bf
		goto B
	}
	goto bm
bJ:
	my = *(*int32)(unsafe.Add(b, uint32(dN)+12))
	if my != 2 {
		goto o
	}
	mz = int32(*(*uint16)(unsafe.Add(b, uint32(dN)+16)))
	if mz != 30832 {
		goto o
	}
	goto bK
bL:
	mA = *(*int32)(unsafe.Add(b, uint32(dO)+12))
	if mA != 2 {
		goto o
	}
	mB = int32(*(*uint16)(unsafe.Add(b, uint32(dO)+16)))
	if mB != 30832 {
		goto o
	}
	goto bM
bN:
	m.StepsLeft = a - 1
	Fn2849(m, g, 8414574, 4, hC)
	b = m.M
	a = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto bO
bP:
	m.StepsLeft = a - 1
	Fn2849(m, g, 8420272, 8, hD)
	b = m.M
	a = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto bQ
bR:
	hF = n
	goto bT
bS:
	m.StepsLeft = a - 1
	hE = Fn4488(m, 11246776, j)
	b = m.M
	a = m.StepsLeft
	if hE != 0 {
		mH = *(*int32)(unsafe.Add(b, uint32(hE)))
		mI = *(*int32)(unsafe.Add(b, uint32(mH)))
		dP = mI
		goto N
	}
	dP = 8462229
	goto N
bU:
	m.StepsLeft = a - 1
	Fn2853(m, g, 8405971, 10, hG)
	b = m.M
	a = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto bV
bW:
	m.StepsLeft = a - 1
	Fn2853(m, g, 8405959, 11, hH)
	b = m.M
	a = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	goto O
	goto O
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, gm, c, gn, gp, av, aa, bY, gq, bZ, b0, a5, a6, gr, gs, b1 int32
	var k, b2, b3, aw, a7, gt, ax, gu, gv, gw, gx, b4, a8, gy, b5, ay int32
	var a9, gz, b6, ba, bb, bc, b7, b8, b9, bd, ca, be, cb, g, gA, gB int32
	var gC, gD, gE, gF, cc, cd, bf, gG, gH, ce, cf, az, cg, ch, gI, w int32
	var ci, gJ, cj, ck, gK, gL, gM, gN, cl, gO, cm, cn, gP, co, gQ, x int32
	var cp, gR, cq, gS, gT, gU, gV, cr, ab, gW, gX, gY, gZ, cs, ct, bg int32
	var cu, cv, cw, g0, cx, g1, y, cy, g2, cz, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, cA, cB, cC, cD, z, ac, l, ad, ae, j, af, bh, aA, bi int32
	var cE, hb, hc, cF, hd, he, cG, bj, r, bk, cH, hf, hg, hh, hi, hj int32
	var hk, ag, hl, e, bl, cI, n, hm, hn, cJ, ho, hp, cK, bm, s, bn int32
	var cL, hq, hr, hs, ht, hu, hv, aB, hw, bo, h, hx, i, ah, cM, hy int32
	var cN, cO, cP, hz, hA, bp, cQ, hB, cR, cS, cT, hC, hD, bq, cU, hE int32
	var cV, cW, cX, hF, hG, br, cY, hH, cZ, c0, c1, hI, hJ, c2, hK, f int32
	var hL, hM, ai, hN, c3, hO, c4, hP, c5, c6, hQ, c7, c8, c9, hR, da int32
	var hS, A, db, hT, dc, hU, hV, hW, hX, aC, hY, aj, dd, hZ, de, bs int32
	var df, h0, h1, h2, dg, bt, h3, h4, dh, di, aD, h5, dj, dk, h6, B int32
	var dl, h7, dm, dn, h8, h9, ia, ib, do, ic, dp, dq, id, dr, ie, C int32
	var ds, ig, dt, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, D int32
	var it, iu, du, dv, dw, iv, iw, bu, aE, ix, dx, iy, iz, iA, dy, dz int32
	var dA, iB, iC, bv, aF, iD, dB, iE, iF, iG, dC, dD, dE, iH, iI, bw int32
	var aG, iJ, dF, iK, iL, iM, iN, dG, dH, dI, dJ, iO, dK, iP, E, dL int32
	var iQ, dM, iR, iS, iT, iU, iV, iW, iX, d, iY, iZ, aH, i0, F, dN int32
	var i1, dO, bx, dP, i2, dQ, i3, dR, i4, dS, dT, i5, i6, dU, dV, aI int32
	var i7, dW, dX, i8, G, dY, i9, dZ, d0, ja, jb, jc, jd, d1, je, d2 int32
	var d3, jf, d4, jg, H, d5, jh, d6, ji, jj, jk, jl, I, aJ, by, jm int32
	var jn, J, bz, jo, ak, jp, d7, jq, d8, jr, d9, ea, js, jt, eb, ec int32
	var aK, ju, ed, ee, jv, K, ef, jw, eg, eh, jx, jy, jz, jA, jB, ei int32
	var jC, ej, ek, el, jD, em, jE, L, en, jF, eo, jG, jH, jI, jJ, o int32
	var aL, N, jK, ep, jL, eq, jM, er, es, jN, et, eu, ev, jO, ew, jP int32
	var O, ex, jQ, ey, jR, jS, jT, jU, jV, t, ez, aM, jW, jX, jY, eA int32
	var jZ, aN, j0, j1, eB, j2, j3, eC, eD, al, eE, eF, j4, j5, j6, am int32
	var eG, j7, eH, j8, j9, P, eI, eJ, ka, aO, eK, eL, eM, kb, kc, kd int32
	var eN, ke, kf, kg, kh, eO, eP, eQ, eR, ki, an, eS, kj, eT, kk, kl int32
	var km, kn, ko, aP, bA, eU, eV, eW, eX, kp, eY, kq, Q, eZ, kr, e0 int32
	var ks, kt, ku, kv, kw, ao, kx, e1, e2, e3, bB, e4, ky, ap, e5, kz int32
	var e6, kA, kB, kC, kD, kE, bC, bD, bE, aQ, kF, e7, e8, e9, kG, fa int32
	var kH, R, fb, kI, fc, kJ, kK, kL, kM, fd, fe, ff, fg, fh, fi, fj int32
	var kN, fk, kO, S, fl, kP, fm, kQ, kR, kS, kT, kU, u, fn, kV, kW int32
	var p, kX, bF, bG, fo, kY, fp, aq, kZ, fq, aR, aS, T, k0, k1, fr int32
	var fs, bH, ft, fu, k2, aT, bI, aU, k3, k4, k5, fv, k6, fw, fx, k7 int32
	var k8, k9, la, fy, fz, lb, fA, lc, ld, fB, fC, aV, q, bJ, fD, le int32
	var lf, ar, bK, fE, lg, fF, bL, fG, aW, aX, lh, fH, li, lj, fI, bM int32
	var fJ, bN, as, lk, fK, ll, fL, U, lm, ln, fM, lo, lp, aY, aZ, lq int32
	var bO, lr, ls, fN, lt, fO, fP, lu, lv, lw, lx, fQ, fR, ly, fS, lz int32
	var lA, fT, fU, lB, fV, lC, fW, bP, fX, a0, V, W, at, bQ, a1, lD int32
	var lE, lF, fY, fZ, f0, f1, bR, lG, lH, f2, bS, f3, f4, f5, lI, a2 int32
	var bT, a3, lJ, lK, lL, lM, f6, f7, lN, f8, lO, lP, lQ, lR, f9, lS int32
	var bU, bV, lT, v, lU, lV, lW, lX, lY, lZ, ga, l4, l5, X, bW, gb int32
	var l6, a4, l7, l8, gc, l9, ma, mb, mc, gd, md, ge, me, gf, gg, gh int32
	var gi, mf, au, gj, mg, gk, mh, mi, mj, mk, ml, mm, mn, Y, Z, mo int32
	var gl, mp, mq, mr int32
	var ms, mt, mu, mv, mw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gq, gG, g8, h3, in, ir, iz, iF, iL, iW, i5, js, ke, kg, k9, lw
	_, _, _ = lL, mb, mm
	bX = 0
	gm = m.G0
	c = gm - 48
	m.G0 = c
	m.StepsLeft = b - 1
	gn = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = gn
	av = *(*int32)(unsafe.Add(a, _consts[68]))
	if av == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[69]))
	if aa != 0 {
		goto Y
	}
Z:
	if l1 == 0 {
		goto aa
	}
	ha = *(*int32)(unsafe.Add(a, uint32(av)+32))
	cA = ha
	cB = av
ab:
	cC = l2 & 2
	cD = 0
	z = cB
	ac = cD
	l = cD
	ad = cA
	ae = bX
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = ad
	af = ac
	bh = 0
	aA = ae
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 0
	if base.B2i32(j == bi)|base.B2i32(base.B2i32(l3 == bi)|base.B2i32(aA < l3) == bi) != 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cE == 0 {
		goto ad
	}
	e = j
	bl = cE
ae:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	n = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if n == 0 {
		goto af
	}
	if cI&16777216 == 0 {
		bo = bl
		h = n
		goto q
	}
	hm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if hm != 0 {
		aB = n
		goto h
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if hn != 8 {
		aB = n
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	hp = *(*int32)(unsafe.Add(a, _consts[70]))
	if ho != hp {
		aB = n
		goto h
	}
	bm = n + 32
	bn = cJ
	cK = bm
	s = bn
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	hq = *(*int32)(unsafe.Add(a, uint32(s)+128))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+128))
	if hr != 0 {
		goto ah
	}
	hu = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hu)+32)) = cL
	hv = *(*int32)(unsafe.Add(a, uint32(s)+48))
	aB = hv
h:
	hw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = hw
	h = aB
q:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if hx == 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if ah&252 != 204 {
		goto b
	}
	cM = 0
	hy = base.B2i32(ah == 204)
	if ah == 204 {
		goto r
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	cO = i + 4
	cP = 0
	if base.I32_popcnt(cN) != 1 {
		bp = cP
		goto s
	}
	switch base.I32_ctz(cN) {
	case 0:
		goto ai
	case 1, 2, 3:
		goto aj
	default:
		bp = cP
	}
s:
	cQ = bp
ak:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if hB == 0 {
		goto b
	}
	if uint32(ah) < 206 {
		goto r
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	cS = i + 8
	cT = 0
	if base.I32_popcnt(cR) != 1 {
		bq = cT
		goto t
	}
	switch base.I32_ctz(cR) {
	case 0:
		goto al
	case 1, 2, 3:
		goto am
	default:
		bq = cT
	}
t:
	cU = bq
an:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+8)))
	if hE == 0 {
		goto b
	}
	if ah == 207 {
		goto ao
	}
	cZ = cM
ap:
	c0 = cZ
	c1 = 1
aq:
	hI = *(*int32)(unsafe.Add(a, _consts[71]))
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(hI+hJ<<2)))
	if z != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	f = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4435(m, f)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if hN&64 != 0 {
		goto at
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hO + 1
	c4 = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c4
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = hP
	c6 = c4
au:
	hQ = *(*int32)(unsafe.Add(a, _consts[72]))
	c7 = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c8 + c9
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = c8 * 24
	hS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = da + hS
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	db = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = db
	hT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dc = (db | hT) << 2
	hU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(dc+hU)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(hW+dc))) = da
	hX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = hX + c9
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aC == 0 {
		goto i
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if hY == 1 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aC)+100))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+24)))
	if hZ == 149 {
		goto av
	}
	bs = dd + 20
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	df = *(*int32)(unsafe.Add(a, uint32(bs)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if h0&64 == 0 {
		goto aw
	}
	dg = aj
	bt = 6
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	h3 = 11253840
	h4 = *(*int32)(unsafe.Add(a, _consts[72]))
	dh = *(*int32)(unsafe.Add(a, uint32(h4)))
	di = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = di + aD
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = 24
	dk = di * dj
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = dk + h6
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dh
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	dl = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dl
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dm = 2
	dn = (dl | h7) << (uint(dm) % 32)
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(dn+h8)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ia+dn))) = dk
	ib = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ib + aD
	do = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do
	ic = *(*int32)(unsafe.Add(a, _consts[72]))
	dp = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dq + aD
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = dq * dj
	ie = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = dr + ie
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	ds = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ds
	ig = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dt = (ds | ig) << (uint(dm) % 32)
	ih = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(dt+ih)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ij+dt))) = dr
	ik = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ik + aD
	if af == 0 {
		goto i
	}
	il = *(*int32)(unsafe.Add(a, _consts[72]))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.StepsLeft = b - 1
	in = Fn4472(m, af, im)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, _consts[72]))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	m.StepsLeft = b - 1
	ir = Fn4472(m, af, iq)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
i:
	if cC == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	iW = Fn4466(m, iV, c)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	d = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4435(m, d)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aH == 0 {
		goto j
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if i0 == 1 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(aH)+100))
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+24)))
	if i1 == 149 {
		goto aA
	}
	bx = dN + 20
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	dP = *(*int32)(unsafe.Add(a, uint32(bx)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if i2&64 != 0 {
		goto aB
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i3 + 1
	dR = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	dS = dR
	dT = i4
aC:
	i5 = 11253840
	i6 = *(*int32)(unsafe.Add(a, _consts[72]))
	dU = *(*int32)(unsafe.Add(a, uint32(i6)))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dV + aI
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = 24
	dX = dV * dW
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = dX + i8
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	dY = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dY
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dZ = 2
	d0 = (dY | i9) << (uint(dZ) % 32)
	ja = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(d0+ja)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jc+d0))) = dX
	jd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jd + aI
	d1 = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d1
	je = *(*int32)(unsafe.Add(a, _consts[72]))
	d2 = *(*int32)(unsafe.Add(a, uint32(je)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d3 + aI
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = d3 * dW
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = d4 + jg
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = d2
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	d5 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = d5
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d6 = (d5 | jh) << (uint(dZ) % 32)
	ji = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(d6+ji)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jk+d6))) = d4
	jl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jl + aI
	o = F
k:
	if bh != 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if N == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if jK&64 != 0 {
		goto aD
	}
	jL = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = jL + 1
	eq = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eq
	jM = *(*int32)(unsafe.Add(a, uint32(c)))
	er = jM
	es = eq
aE:
	jN = *(*int32)(unsafe.Add(a, _consts[72]))
	et = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eu + ev
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = eu * 24
	jP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = ew + jP
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = et
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = jO
	*(*int32)(unsafe.Add(a, uint32(O))) = er
	ex = *(*int32)(unsafe.Add(a, uint32(et)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ex
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ey = (ex | jQ) << 2
	jR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jS = *(*int32)(unsafe.Add(a, uint32(ey+jR)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jT+ey))) = ew
	jU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jU + ev
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if jV == 8 {
		goto aF
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if eD == 0 {
		goto aG
	}
	al = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	eE = 28
	eF = 12
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if j4&64 != 0 {
		bC = al
		bD = eF
		bE = eE
		aQ = 6
		goto x
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = j5 + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = j6
	bD = eF
	bE = eE
	aQ = 262
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	kF = *(*int32)(unsafe.Add(a, _consts[72]))
	e7 = *(*int32)(unsafe.Add(a, uint32(kF+bD)))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e8 + e9
	kG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = e8 * 24
	kH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = fa + kH
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e7
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	fb = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = fb
	kI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fc = (fb | kI) << 2
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kK = *(*int32)(unsafe.Add(a, uint32(fc+kJ)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kL+fc))) = fa
	kM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kM + e9
	fd = bE
aH:
	fe = *(*int32)(unsafe.Add(a, _consts[72]))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+fd)))
	fg = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fh + fi
	fj = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	kN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = fh * 24
	kO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = fk + kO
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = fg
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = kN
	*(*int32)(unsafe.Add(a, uint32(S))) = ff
	fl = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = fl
	kP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fm = (fl | kP) << 2
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kR = *(*int32)(unsafe.Add(a, uint32(fm+kQ)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kS+fm))) = fk
	kT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kT + fi
aG:
	if cC != 0 {
		goto l
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if kU == 4 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	fB = 10170688
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	v = fB
aJ:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if lU&8 != 0 {
		goto aK
	}
	ge = v
aL:
	me = *(*int32)(unsafe.Add(a, _consts[72]))
	gf = *(*int32)(unsafe.Add(a, uint32(me)+32))
	gg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gh = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gg + gh
	mw = *(*int64)(unsafe.Add(a, uint32(c)+4))
	gi = gg * 24
	mf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = gi + mf
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = gf
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = mw
	*(*int32)(unsafe.Add(a, uint32(au))) = ge
	gj = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = gj
	mg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gk = (gj | mg) << 2
	mh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(gk+mh)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mj+gk))) = gi
	mk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mk + gh
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ml = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	mm = Fn4466(m, ml, c)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	Y = d
	Z = aA + 1
aM:
	mo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if base.B2i32(h == 0)|bh|base.B2i32(mo&196608 != 131072) != 0 {
		z = e
		ac = Y
		l = o
		ad = h
		ae = Z
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gl == 0 {
		z = e
		ac = Y
		l = o
		ad = h
		ae = Z
		goto c
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if mp == 1 {
		z = e
		ac = Y
		l = o
		ad = h
		ae = Z
		goto c
	}
	mq = *(*int32)(unsafe.Add(a, uint32(h)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+24)))
	if mr == 73 {
		j = e
		af = Y
		bh = 1
		aA = Z
		goto ac
	}
	z = e
	ac = Y
	l = o
	ad = h
	ae = Z
	goto c
a:
	m.StepsLeft = b
	return
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return
Y:
	bY = *(*int32)(unsafe.Add(a, _consts[73]))
	gq = 11253664
	*(*int64)(unsafe.Add(a, _consts[69])) = -4294967296
	bZ = *(*int32)(unsafe.Add(a, _consts[69]))
	if bZ != 0 {
		goto aN
	}
	b0 = 11252760
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if a5 == 0 {
		goto aP
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aQ
	}
aR:
	b0 = a5 + 32
	goto aO
y:
	b2 = *(*int32)(unsafe.Add(a, _consts[73]))
	if b2 == -1 {
		goto aS
	}
	b5 = b2
aT:
	ay = b5
aU:
	if k == 0 {
		goto z
	}
	if k == aa {
		goto aV
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if a9 != gz {
		goto A
	}
	b6 = 16
	ba = 0
	if a9 == ba {
		be = ba
		goto B
	}
	bb = k + b6
	bc = aa + b6
	b7 = a9
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if b8 == b9 {
		goto aX
	}
	be = b8 - b9
B:
	cb = base.B2i32(be == 0)
aY:
	if cb == 0 {
		goto A
	}
	if ay == bY {
		goto z
	}
A:
	m.StepsLeft = b - 1
	g = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4435(m, g)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if gC&64 != 0 {
		goto aZ
	}
	gD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gD + 1
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = gF
	cd = gE
	bf = 262
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	gG = 11253840
	gH = *(*int32)(unsafe.Add(a, _consts[72]))
	ce = *(*int32)(unsafe.Add(a, uint32(gH)))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cf + az
	cg = 24
	ch = cf * cg
	gI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = ch + gI
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	ci = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ci
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cj = 2
	ck = (ci | gJ) << (uint(cj) % 32)
	gK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(ck+gK)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(gM+ck))) = ch
	gN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = gN + az
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	gO = *(*int32)(unsafe.Add(a, _consts[72]))
	cm = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cn + az
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = cn * cg
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = co + gQ
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	cp = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cp
	gR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cq = (cp | gR) << (uint(cj) % 32)
	gS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(cq+gS)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(gU+cq))) = co
	gV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = gV + az
	cr = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = *(*int32)(unsafe.Add(a, uint32(cr)+308))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if gW&64 == 0 {
		goto a1
	}
	cs = ab
	ct = cr
	bg = 6
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cv + cw
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = cv * 24
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	y = cx + g1
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = cu
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(y))) = cs
	cy = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cy
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cz = (cy | g2) << 2
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(cz+g3)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g5+cz))) = cx
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g6 + cw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g8 = Fn4466(m, g7, c)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, _consts[73])) = bY
	*(*int32)(unsafe.Add(a, _consts[69])) = aa
	goto Z
aN:
	b1 = bZ
a3:
	k = b1
	goto y
a4:
	gs = *(*int32)(unsafe.Add(a, uint32(a6)+100))
	b1 = gs
	goto a3
aP:
	k = 0
	goto y
aQ:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gr != 1 {
		goto a4
	}
	goto aR
aS:
	b3 = 11252760
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b3)))
	if aw == 0 {
		goto a6
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if a7 != 0 {
		goto a7
	}
a8:
	b3 = aw + 32
	goto a5
a9:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto ba
	}
	gv = *(*int32)(unsafe.Add(a, _consts[74]))
	if gv == 0 {
		goto m
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+24)))
	if gw != 149 {
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if gx != 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[75]))
	if b4 != 0 {
		a8 = b4
		goto C
	}
m:
	a8 = ax
C:
	gy = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	b5 = gy
	goto aT
a6:
	ay = 0
	goto aU
a7:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if gt != 1 {
		goto a9
	}
	goto a8
ba:
	gu = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	a8 = gu
	goto C
aV:
	cb = 1
	goto aY
aX:
	bd = 1
	ca = b7 - bd
	if ca != 0 {
		bb = bb + bd
		bc = bc + bd
		b7 = ca
		goto aW
	}
	be = ba
	goto B
aZ:
	cc = k
	cd = bX
	bf = 6
	goto a0
a1:
	gX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = gX + 1
	gY = *(*int32)(unsafe.Add(a, _consts[72]))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = gZ
	ct = gY
	bg = 262
	goto a2
aa:
	cA = av
	cB = 0
	goto ab
ad:
	hb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hb != 0 {
		ag = j
		goto n
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if hc != 8 {
		ag = j
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	he = *(*int32)(unsafe.Add(a, _consts[70]))
	if hd != he {
		ag = j
		goto n
	}
	bj = j + 32
	bk = cF
	cG = bj
	r = bk
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	hf = *(*int32)(unsafe.Add(a, uint32(r)+128))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+128))
	if hg != 0 {
		goto bc
	}
	hj = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hj)+32)) = cH
	hk = *(*int32)(unsafe.Add(a, uint32(r)+48))
	ag = hk
n:
	hl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	e = ag
	bl = hl
	goto ae
bc:
	hh = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hh)+32)) = cH
	hi = *(*int32)(unsafe.Add(a, uint32(r)+128))
	bj = r + 48
	bk = hi
	cG = bj
	r = bk
	goto bb
af:
	if cI&131072 == 0 {
		goto g
	}
	bo = bl
	h = 0
	goto q
ah:
	hs = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hs)+32)) = cL
	ht = *(*int32)(unsafe.Add(a, uint32(s)+128))
	bm = s + 48
	bn = ht
	cK = bm
	s = bn
	goto ag
r:
	c0 = cM
	c1 = 0
	goto aq
aj:
	hA = *(*int32)(unsafe.Add(a, uint32(cO)))
	bp = e + hA
	goto s
ai:
	hz = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = hz
	goto ak
am:
	hD = *(*int32)(unsafe.Add(a, uint32(cS)))
	bq = e + hD
	goto t
al:
	hC = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = hC
	goto an
ao:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+53)))
	cW = i + 32
	cX = 0
	if base.I32_popcnt(cV) != 1 {
		br = cX
		goto D
	}
	switch base.I32_ctz(cV) {
	case 0:
		goto bd
	case 1, 2, 3:
		goto be
	default:
		br = cX
	}
D:
	cY = br
bf:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+8)))
	if hH == 0 {
		goto b
	}
	cZ = 1
	goto ap
be:
	hG = *(*int32)(unsafe.Add(a, uint32(cW)))
	br = e + hG
	goto D
bd:
	hF = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = hF
	goto bf
ar:
	hK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if hK == c2 {
		goto b
	}
	goto as
at:
	c3 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c3
	c5 = ai
	c6 = c3
	goto au
av:
	de = *(*int32)(unsafe.Add(a, _consts[75]))
	if de == 0 {
		bs = aC + 108
		goto u
	}
	bs = de + 20
	goto u
aw:
	h1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = h1 + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = h2
	bt = 262
	goto ax
ay:
	m.StepsLeft = b - 1
	D = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4435(m, D)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if hy == 0 {
		goto bg
	}
bh:
	if c1 != 0 {
		goto bi
	}
bj:
	if c0 != 0 {
		goto bk
	}
bl:
	iN = *(*int32)(unsafe.Add(a, _consts[72]))
	dG = *(*int32)(unsafe.Add(a, uint32(iN)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dH + dI
	dJ = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	iO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = dH * 24
	iP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	E = dK + iP
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = dG
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	dL = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = dL
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dM = (dL | iQ) << 2
	iR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iS = *(*int32)(unsafe.Add(a, uint32(dM+iR)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(iT+dM))) = dK
	iU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = iU + dI
	goto az
bg:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	dv = i + 4
	dw = 0
	if base.I32_popcnt(du) != 1 {
		bu = dw
		goto E
	}
	switch base.I32_ctz(du) {
	case 0:
		goto bm
	case 1, 2, 3:
		goto bn
	default:
		bu = dw
	}
E:
	aE = bu
bo:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+9)))
	if ix != 0 {
		goto bp
	}
bq:
	m.StepsLeft = b - 1
	iz = Fn4466(m, D, aE)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto bh
bn:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bu = e + iw
	goto E
bm:
	iv = *(*int32)(unsafe.Add(a, uint32(dv)))
	aE = iv
	goto bo
bp:
	dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	iy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = iy + 1
	goto bq
bi:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	dz = i + 8
	dA = 0
	if base.I32_popcnt(dy) != 1 {
		bv = dA
		goto F
	}
	switch base.I32_ctz(dy) {
	case 0:
		goto br
	case 1, 2, 3:
		goto bs
	default:
		bv = dA
	}
F:
	aF = bv
bt:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+9)))
	if iD != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	iF = Fn4466(m, D, aF)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto bj
bs:
	iC = *(*int32)(unsafe.Add(a, uint32(dz)))
	bv = e + iC
	goto F
br:
	iB = *(*int32)(unsafe.Add(a, uint32(dz)))
	aF = iB
	goto bt
bu:
	dB = *(*int32)(unsafe.Add(a, uint32(aF)))
	iE = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = iE + 1
	goto bv
bk:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+53)))
	dD = i + 32
	dE = 0
	if base.I32_popcnt(dC) != 1 {
		bw = dE
		goto G
	}
	switch base.I32_ctz(dC) {
	case 0:
		goto bw
	case 1, 2, 3:
		goto bx
	default:
		bw = dE
	}
G:
	aG = bw
by:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	if iJ != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	iL = Fn4466(m, D, aG)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto bl
bx:
	iI = *(*int32)(unsafe.Add(a, uint32(dD)))
	bw = e + iI
	goto G
bw:
	iH = *(*int32)(unsafe.Add(a, uint32(dD)))
	aG = iH
	goto by
bz:
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	iK = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = iK + 1
	goto bA
j:
	I = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 0
	if I == aJ {
		o = aJ
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if by == 0 {
		goto H
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if jm != 1 {
		goto H
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(by)+6)))
	if jn&4 == 0 {
		o = aJ
		goto k
	}
H:
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if J == 0 {
		I = J
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bz == 0 {
		I = J
		goto o
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if jo == 1 {
		I = J
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bz)+100))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if jp&64 != 0 {
		goto bB
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = jq + 1
	d8 = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d8
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	d9 = jr
	ea = d8
bC:
	js = 11253840
	jt = *(*int32)(unsafe.Add(a, _consts[72]))
	eb = *(*int32)(unsafe.Add(a, uint32(jt)))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ec + aK
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = 24
	ee = ec * ed
	jv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = ee + jv
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ju
	*(*int32)(unsafe.Add(a, uint32(K))) = d9
	ef = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ef
	jw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = 2
	eh = (ef | jw) << (uint(eg) % 32)
	jx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jy = *(*int32)(unsafe.Add(a, uint32(eh+jx)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jz+eh))) = ee
	jA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jA + aK
	jB = *(*int32)(unsafe.Add(a, uint32(J)))
	ei = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ei
	jC = *(*int32)(unsafe.Add(a, _consts[72]))
	ej = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(jB)+20))
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = el + aK
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = el * ed
	jE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = em + jE
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = ej
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	en = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = en
	jF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eo = (en | jF) << (uint(eg) % 32)
	jG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jH = *(*int32)(unsafe.Add(a, uint32(eo+jG)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jI+eo))) = em
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jJ + aK
	o = aJ
	goto k
aA:
	dO = *(*int32)(unsafe.Add(a, _consts[75]))
	if dO == 0 {
		bx = aH + 108
		goto v
	}
	bx = dO + 20
	goto v
aB:
	dQ = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dQ
	dS = dQ
	dT = F
	goto aC
bB:
	d7 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d7
	d9 = ak
	ea = d7
	goto bC
d:
	kx = *(*int32)(unsafe.Add(a, _consts[72]))
	e1 = *(*int32)(unsafe.Add(a, uint32(kx)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e2 + e3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	bB = 24
	ms = *(*int64)(unsafe.Add(a, uint32(c)))
	e4 = e2 * bB
	ky = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = e4 + ky
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = e1
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(ap))) = ms
	e5 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = e5
	kz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e6 = (e5 | kz) << 2
	kA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(e6+kA)))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kC+e6))) = e4
	kD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kD + e3
	if l2&1 == 0 {
		fd = bB
		goto aH
	}
	kE = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = kE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	bC = t
	bD = 16
	bE = bB
	aQ = 776
	goto x
I:
	ao = 6
	goto d
w:
	am = 0
	if h == am {
		P = am
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eG == 0 {
		P = am
		goto e
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if j7 == 1 {
		P = am
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+24)))
	if j8 != 73 {
		P = am
		goto e
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	P = j9
e:
	if base.I32_popcnt(P) != 1 {
		goto bD
	}
	switch base.I32_ctz(P) {
	case 0:
		eI = 52
		goto bE
	case 1:
		aO = 56
		goto f
	case 2:
		goto bF
	case 3:
		goto bG
	case 4:
		goto bH
	default:
	}
bD:
	if o == 0 {
		goto bI
	}
	eI = 36
bE:
	eJ = *(*int32)(unsafe.Add(a, _consts[72]))
	ka = *(*int32)(unsafe.Add(a, uint32(eJ+eI)))
	aP = ka
	bA = eJ
J:
	eU = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eW + eX
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = eW * 24
	kq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = eY + kq
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = eV
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = kp
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP
	eZ = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = eZ
	kr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e0 = (eZ | kr) << 2
	ks = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kt = *(*int32)(unsafe.Add(a, uint32(e0+ks)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ku+e0))) = eY
	kv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kv + eX
	goto l
aD:
	ep = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ep
	er = N
	es = ep
	goto aE
aF:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if ez != 0 {
		goto bJ
	}
	jY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(jY)+68))
	if eA == 1491 {
		goto bK
	}
	m.StepsLeft = b - 1
	eB = m.T0[eA].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eB
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+4)))
	if j3&64 != 0 {
		goto bL
	}
	eC = 262
bM:
	ao = eC
	goto d
bJ:
	aM = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if jW&64 != 0 {
		goto I
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = jX + 1
	ao = 262
	goto d
bK:
	jZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if j0&64 != 0 {
		goto I
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = j1 + 1
	ao = 262
	goto d
bL:
	eC = 6
	goto bM
bI:
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	Y = af
	Z = aA
	goto aM
f:
	eK = *(*int32)(unsafe.Add(a, _consts[72]))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+aO)))
	if l == 0 {
		aP = eL
		bA = eK
		goto J
	}
	m.StepsLeft = b - 1
	eM = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if kc&64 != 0 {
		goto bN
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = kd + 1
	eN = 262
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eN
	m.StepsLeft = b - 1
	ke = Fn4466(m, eM, c)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = 11253840
	kh = *(*int32)(unsafe.Add(a, _consts[72]))
	eO = *(*int32)(unsafe.Add(a, uint32(kh)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eP + eQ
	eR = eP * 24
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = eR + ki
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = eO
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(an))) = eM
	eS = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = eS
	kj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eT = (eS | kj) << 2
	kk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kl = *(*int32)(unsafe.Add(a, uint32(eT+kk)))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(km+eT))) = eR
	kn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kn + eQ
	ko = *(*int32)(unsafe.Add(a, _consts[72]))
	aP = eL
	bA = ko
	goto J
bG:
	aO = 60
	goto f
bH:
	aO = 68
	goto f
bF:
	aO = 64
	goto f
bN:
	eN = 6
	goto bO
K:
	V = bP
	W = 0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != u {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	bR = u + fX - bP
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = bR
	lG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bR
	lH = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = lH + (bR - lG)
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f2)+24)) = u
	v = f2
	goto aJ
L:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(fU)+56))
	fV = 4
	lC = *(*int32)(unsafe.Add(a, uint32(fU)+44))
	fW = fT
	bP = aq
	fX = aq + bF
	a0 = e + lB<<(uint(fV)%32) + lC<<(uint(fV)%32) + 48
	goto K
bR:
	fC = 0
	aV = fC
	q = bG
	bJ = fC
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == aq {
		fT = q
		goto L
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	le = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(lf+bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(fD)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(bK+(fE|lg)<<2)))
	if fF == -1 {
		goto M
	}
	bL = fF + bK
	fG = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	if fG == ar {
		bN = bL
		goto N
	}
	aW = bL
	aX = fG
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if base.B2i32(aX == 0)|base.B2i32(lh != fE) != 0 {
		goto O
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	li = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if fH != li {
		goto O
	}
	m.StepsLeft = b - 1
	lj = Fn6131(m, aX+16, ar+16, fH)
	a = m.M
	b = m.StepsLeft
	if lj == 0 {
		bN = aW
		goto N
	}
O:
	fI = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if fI == -1 {
		goto M
	}
	bM = fI + bK
	fJ = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	if fJ != ar {
		aW = bM
		aX = fJ
		goto bT
	}
	bN = bM
N:
	as = bN
bU:
	if as == 0 {
		goto bV
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if lk != 12 {
		U = as
		goto P
	}
	fK = *(*int32)(unsafe.Add(a, uint32(as)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+8)))
	if ll != 0 {
		goto bW
	}
	fL = 0
bX:
	U = fL
P:
	lm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+32))
	m.StepsLeft = b - 1
	fM = Fn152(m, ln, 8441386, 18, aV+1)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if fM != 0 {
		goto Q
	}
	fN = 1
bZ:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fO = fN
	fP = lt
b0:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	*(*int32)(unsafe.Add(a, uint32(q+8))) = fO
	*(*int32)(unsafe.Add(a, uint32(q+4))) = lu
b1:
	aV = aV + 1
	q = q + 16
	bJ = bJ + 4
	goto bS
aI:
	m.StepsLeft = b - 1
	fn = Fn4431(m, u)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = fn
	m.StepsLeft = b - 1
	Fn4434(m, fn)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	kX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bG = kX + bF<<4
	fo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if kY != 2 {
		goto b2
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	if uint32(u) < uint32(fp) {
		goto b3
	}
	aq = fp
b4:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if kZ&16 != 0 {
		goto bR
	}
	fq = 0
	aR = fq
	aS = fq
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aR + bG
	if aS != aq {
		goto b6
	}
	fT = T
	goto L
b2:
	fW = bG
	bP = 0
	fX = bF
	a0 = e + 48
	goto K
b3:
	aq = u
	goto b4
R:
	aR = aR + 16
	aS = aS + 1
	goto b5
S:
	k8 = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	k9 = Fn2846(m, c+16, k8)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(fz)+184))
	fA = 0
	m.StepsLeft = b - 1
	Fn4111(m, lb, fy, fz, fA, 1, c+32, fA)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mt = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(T+4))) = mt
	*(*int32)(unsafe.Add(a, uint32(T))) = ld
	goto R
b6:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+32))
	m.StepsLeft = b - 1
	fr = Fn152(m, k1, 8441386, 18, aS+1)
	a = m.M
	b = m.StepsLeft
	fs = e + aR
	bH = *(*int32)(unsafe.Add(a, uint32(fs+56)))
	if bH != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if fr != 0 {
		goto S
	}
	fv = 1
b8:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fw = fv
	fx = k6
b9:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(T))) = fx
	*(*int32)(unsafe.Add(a, uint32(T+8))) = fw
	*(*int32)(unsafe.Add(a, uint32(T+4))) = k7
	goto R
ca:
	if aT&65280 == 0 {
		fw = aT
		fx = aU
		goto b9
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = k4 + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fv = k5
	goto b8
b7:
	ft = fs + 48
	if bH&255 == 10 {
		goto cb
	}
	aT = bH
	bI = ft
cc:
	aU = *(*int32)(unsafe.Add(a, uint32(bI)))
	k3 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU
	if fr == 0 {
		goto ca
	}
	goto S
cb:
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	k2 = *(*int32)(unsafe.Add(a, uint32(fu)+16))
	aT = k2
	bI = fu + 8
	goto cc
M:
	as = 0
	goto bU
bV:
	U = 0
	goto P
bW:
	fL = fK
	goto bX
Q:
	lv = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	lw = Fn2846(m, c+16, lv)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+16))
	ly = *(*int32)(unsafe.Add(a, uint32(fR)+184))
	fS = 0
	m.StepsLeft = b - 1
	Fn4111(m, ly, fQ, fR, fS, 1, c+32, fS)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(c)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = lA
	*(*int64)(unsafe.Add(a, uint32(q))) = mu
	goto b1
cd:
	if bO&65280 == 0 {
		fO = bO
		fP = aZ
		goto b0
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lr + 1
	ls = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fN = ls
	goto bZ
bY:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if lo == 10 {
		goto ce
	}
	aY = U
cf:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	lq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aZ
	if fM == 0 {
		goto cd
	}
	goto Q
ce:
	lp = *(*int32)(unsafe.Add(a, uint32(U)))
	aY = lp + 8
	goto cf
T:
	V = V + 1
	W = W + 16
	goto bP
p:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(at))) = bV
	*(*int32)(unsafe.Add(a, uint32(at+8))) = bU
	*(*int32)(unsafe.Add(a, uint32(at+4))) = lT
	goto T
U:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bU = f9
	bV = lS
	goto p
cg:
	if a2&65280 == 0 {
		bU = a2
		bV = a3
		goto p
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = lQ + 1
	lR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f9 = lR
	goto U
V:
	lK = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	lL = Fn2846(m, c+16, lK)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(f7)+184))
	f8 = 0
	m.StepsLeft = b - 1
	Fn4111(m, lN, f6, f7, f8, 1, c+32, f8)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mv = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(at+4))) = mv
	*(*int32)(unsafe.Add(a, uint32(at))) = lP
	goto T
W:
	f4 = W + a0
	if bS&255 == 10 {
		goto ch
	}
	a2 = bS
	bT = f4
ci:
	a3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lJ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a3
	if f3 == 0 {
		goto cg
	}
	goto V
bQ:
	at = W + fW
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	lD = base.B2i32(uint32(V) < uint32(a1))
	if lD == 0 {
		goto cj
	}
ck:
	lF = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	if uint32(V) < uint32(a1) {
		goto cl
	}
	fY = a1
cm:
	m.StepsLeft = b - 1
	fZ = Fn152(m, lF, 8441386, 18, fY+1)
	a = m.M
	b = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(a, uint32(W+a0+8)))
	if f0 != 0 {
		bS = f0
		f3 = base.B2i32(fZ != 0)
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if fZ != 0 {
		goto V
	}
	f9 = 1
	goto U
cn:
	f1 = *(*int32)(unsafe.Add(a, uint32(W+a0+8)))
	if f1 != 0 {
		bS = f1
		f3 = 0
		goto W
	}
	bU = 1
	bV = a1
	goto p
cj:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+5)))
	if lE&64 == 0 {
		goto cn
	}
	goto ck
cl:
	fY = V
	goto cm
ch:
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	lI = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	a2 = lI
	bT = f5 + 8
	goto ci
aK:
	lV = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(lV) < 2 {
		goto X
	}
	m.StepsLeft = b - 1
	lW = Fn4449(m, v)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = lW
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if lY&64 != 0 {
		goto X
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = lZ - 1
X:
	ga = *(*int32)(unsafe.Add(a, uint32(e)+44))
	l4 = *(*int32)(unsafe.Add(a, uint32(ga)+20))
	l5 = *(*int32)(unsafe.Add(a, uint32(ga)+16))
	X = l5
	bW = l4 * 24
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == 0 {
		md = *(*int32)(unsafe.Add(a, uint32(c)))
		ge = md
		goto aL
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(X+8))))
	if gb != 0 {
		goto cp
	}
cq:
	gd = 24
	X = X + gd
	bW = bW - gd
	goto co
cp:
	if gb == 10 {
		goto cr
	}
	a4 = X
cs:
	l7 = *(*int32)(unsafe.Add(a, uint32(X+20)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+9)))
	if l8 != 0 {
		goto ct
	}
cu:
	ma = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mb = Fn4455(m, ma, l7, a4)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto cq
cr:
	l6 = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = l6 + 8
	goto cs
ct:
	gc = *(*int32)(unsafe.Add(a, uint32(a4)))
	l9 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = l9 + 1
	goto cu
}
func Fn4091(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, dn, a7, av, e, a8, V, q, W, do, dp, dq, dr, ds, aw, dt int32
	var a9, ba, bb, r, X, du, dv, K, ax, dw, dx, dy, dz, C, bc, bd int32
	var be, bf, dA, dB, ay, Y, bg, bh, az, aA, bi, bj, Z, dC, dD, bk int32
	var dE, bl, dF, dG, dH, bm, bn, aB, bo, aC, bp, dI, aD, dJ, bq, dK int32
	var j, dL, dM, dN, br, s, D, bs, dO, dP, aa, t, dQ, bt, dR, bu int32
	var dS, dT, L, dU, dV, bv, dW, N, dX, dY, bw, dZ, k, d0, d1, bx int32
	var d2, d3, d4, d5, d6, d7, by, d8, d9, bz, bA, bB, ea, eb, bC, bD int32
	var bE, bF, bG, ec, ed, ee, bH, bI, bJ, ef, ab, aE, eg, ac, eh, ad int32
	var ei, bK, bL, ej, bM, ek, bN, el, bO, aF, aG, bP, em, f, en, O int32
	var eo, bQ, aH, ep, eq, ae, bR, l, er, aI, aJ, bS, bT, bU, es, bV int32
	var bW, af, aK, et, eu, ev, ew, ex, u, ey, bX, ez, bY, eA, bZ, eB int32
	var b0, b1, eC, b2, eD, eE, eF, eG, v, P, b3, eH, eI, ag, aL, eJ int32
	var Q, eK, eL, eM, b4, eN, b5, eO, eP, b6, eQ, ah, eR, eS, E, eT int32
	var b7, eU, b8, eV, eW, n, eX, eY, b9, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, ai, aM, e8, R, e9, fa, ca, fb, cb, fc, fd, cc, cd, fe int32
	var S, aN, ff, w, fg, ce, fh, cf, fi, cg, fj, ch, ci, fk, cj, fl int32
	var fm, fn, fo, fp, fq, fr, fs, o, ft, fu, ck, fv, fw, fx, fy, fz int32
	var fA, aj, aO, fB, ak, fC, al, fD, cl, cm, fE, cn, fF, co, fG, cp int32
	var fH, T, fI, aP, fJ, fK, am, fL, an, ao, fM, cq, cr, fN, cs, fO int32
	var F, ct, fP, cu, cv, cw, cx, ap, aQ, aR, fQ, fR, fS, fT, fU, aS int32
	var cy, cz, cA, aT, x, cB, fV, fW, fX, fY, cC, aU, y, aV, cD, fZ int32
	var f0, f1, f2, cE, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, aW, cF int32
	var cG, cH, c, h, g, aX, gd, ge, i, G, cI, gf, cJ, cK, cL, cM int32
	var aq, aY, aZ, gg, gh, gi, gj, gk, a0, H, cN, gl, cO, cP, cQ, cR int32
	var ar, a1, a2, gm, gn, gp, gq, gr, a3, gs, as, gt, gu, p, gv, gw int32
	var gx, gy, gz, cS, z, I, cT, gA, gB, at, gC, gD, gE, gF, cU, gG int32
	var gH, cV, cW, cX, gI, gJ, cY, cZ, c0, c1, c2, gK, gL, A, gM, c3 int32
	var B, J, c4, gN, gO, au, gP, gQ, gR, c5, gS, gT, c6, c7, c8, gU int32
	var gV, c9, da, db, dc, dd, gW, gX, de, df, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, dg, ha, hb, hc, dh, hd, di, d, he, dj int32
	var dk, a4, dl, a5, dm, hf, a6, hg, hh, hi, hj int32
	var hk, hl int64
	_, _, _, _ = dr, dw, f9, gb
	U = 0
	dn = m.G0
	a7 = dn - 368
	m.G0 = a7
	av = U
	e = a7
	a8 = -1
	V = U
	q = U
	W = U
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch a8 - 1 {
	case 0:
		cH = av
		c = e
		h = V
		g = q
		aX = W
		goto v
	case 1:
		bb = av
		r = V
		X = W
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	do = W & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, _consts[77]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = 11252696
	ds = *(*int32)(unsafe.Add(a, _consts[78]))
	aw = e + 192
	*(*int32)(unsafe.Add(a, _consts[78])) = aw
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	a9 = e + 12
	ba = 0
	if 0|base.B2i32(a9 == ba) == ba {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = c + 368
	m.StepsLeft = b
	return
a:
	he = int32(m.ExcTag)
	hl = int64(m.ExcVals[0])
	m.ExcPending = 0
	if he == 0 {
		goto V
	}
	m.ExcPending = 1
W:
	m.StepsLeft = b
	return
v:
	if cH == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[78])) = g
	i = aX & 1
	if i != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	gs = *(*int32)(unsafe.Add(a, _consts[80]))
	as = gs
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		goto ab
	}
	p = *(*int32)(unsafe.Add(a, _consts[81]))
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if gv == 1 {
		goto ac
	}
	gz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	z = gz + cS*24
	I = cS
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto x
	}
	cT = z - 24
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(z-16))))
	if gA == 0 {
		goto y
	}
	gB = *(*int32)(unsafe.Add(a, _consts[82]))
	if I == gB {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	at = *(*int32)(unsafe.Add(a, uint32(z-4)))
	gC = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.StepsLeft = b - 1
	Fn2437(m, gC)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		d = c
		goto a
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if gE&64 != 0 {
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(at)))
	cU = gF - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = cU
	if cU != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4610(m, at)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		d = c
		goto a
	}
z:
	gH = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = gH - 1
	cV = 24
	cW = I*cV - cV
	cX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(z-8)))
	cY = cX + (gI|gJ)<<2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cW != cZ {
		goto ae
	}
	gL = *(*int32)(unsafe.Add(a, uint32(z-12)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = gL
y:
	z = cT
	I = I - 1
	goto ad
w:
	if bb == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[78])) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	K = X & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	ax = 0
	dw = 11253181
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	dy = dx | 4
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(dy)
	dz = m.G0
	C = dz - 192
	m.G0 = C
	bc = ax
	bd = ax
	be = -1
	bf = ax
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be != 1 {
		goto ai
	}
	ay = bc
	Y = bf
	bg = 1
aj:
	bh = bd
	az = bg
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto ak
	}
	if bh != 0 {
		goto al
	}
	Z = ay - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z != -1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = Y
	m.G0 = C + 192
	bq = 0
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(bq)
	if K == bq {
		goto ao
	}
	F = *(*int32)(unsafe.Add(a, _consts[85]))
	ct = *(*int32)(unsafe.Add(a, _consts[86]))
	fP = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ct
	cu = 24
	cv = fP * cu
	cw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cx = cw + cv
	ap = cx - 12
	aQ = ct*cu - cv
	aR = cx
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 0 {
		goto aq
	}
ar:
	cy = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(cy) < 2 {
		goto B
	}
	cz = cy << 2
	cA = *(*int32)(unsafe.Add(a, _consts[88]))
	if K == 0 {
		goto as
	}
	aU = cz - 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aU+cA)))
	if y&1 != 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aV&512 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aV | 512
	cD = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aV&128 == 0 {
		goto au
	}
av:
	f0 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f0 + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		d = e
		goto a
	}
n:
	cE = aU - 4
	if cE != 0 {
		aU = cE
		goto at
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	m.StepsLeft = b - 1
	Fn4476(m, 11253576)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	f4 = *(*int32)(unsafe.Add(a, _consts[89]))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+16))
	m.StepsLeft = b - 1
	Fn4610(m, f5)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		d = e
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	Fn4610(m, f7)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		d = e
		goto a
	}
	f9 = 11249944
	ga = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ga + 1
	gb = 11252696
	gc = *(*int32)(unsafe.Add(a, _consts[78]))
	aW = e + 16
	*(*int32)(unsafe.Add(a, _consts[78])) = aW
	cF = e + 12
	cG = 0
	if 0|base.B2i32(cF == cG) == cG {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bb = 0
	r = ds
	X = base.B2i32(dq == 0) & (dt ^ 1)
	goto w
T:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aw))) = a9
	goto ax
af:
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	du = X & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(du)
	m.StepsLeft = b - 1
	Fn87(m, 11252112)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		d = e
		goto a
	}
	goto ag
ai:
	dA = *(*int32)(unsafe.Add(a, _consts[78]))
	dB = *(*int32)(unsafe.Add(a, _consts[91]))
	ay = dB
	Y = dA
	bg = 0
	goto aj
ak:
	aA = C + 16
	*(*int32)(unsafe.Add(a, _consts[78])) = aA
	bi = C + 12
	bj = 0
	if 0|base.B2i32(bi == bj) == bj {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bh = 0
	az = 1
	goto A
ay:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bi
	goto az
al:
	*(*int32)(unsafe.Add(a, _consts[78])) = Y
	az = 0
	goto A
o:
	Z = Z - 1
	goto am
an:
	dC = *(*int32)(unsafe.Add(a, _consts[92]))
	dD = *(*int32)(unsafe.Add(a, _consts[93]))
	bk = dC + (dD<<1&8^24)*Z
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+8)))
	if dE == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	dF = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if dF < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4132(m, bl)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG == 0 {
		goto o
	}
	dH = int32(m.ExcTag)
	hk = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dH != 0 {
		m.ExcPending = 1
		d = e
		goto a
	}
	bm = int32(hk)
	m.G0 = C
	bn = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = C + 12
	aC = 0
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if base.B2i32(bp == aC)|base.B2i32(bo == aC) == aC {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if aD == 0 {
		goto aC
	}
	bc = ay
	bd = bn
	be = aD
	bf = Y
	goto ah
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dI == bo {
		goto aD
	}
	aD = 0
aE:
	goto aB
aD:
	aD = bp
	goto aE
aC:
	m.StepsLeft = b - 1
	Fn5958(m, aB, bn)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		d = e
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn4480(m, 11252608)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[85]))
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if dL == 1 {
		goto aF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	br = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = dN + br*24
	D = br
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto C
	}
	bs = s - 24
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(s-16))))
	if dO == 0 {
		goto D
	}
	dP = *(*int32)(unsafe.Add(a, _consts[86]))
	if D == dP {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s-4)))
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if dQ == 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	dR = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dR - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto E
	}
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		d = e
		goto a
	}
E:
	L = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if L == 0 {
		goto p
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if dU&64 != 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(L)))
	bv = dV - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	if bv != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, L)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		d = e
		goto a
	}
p:
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == 0 {
		goto q
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if dX&64 != 0 {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	bw = dY - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bw
	if bw != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4610(m, N)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		d = e
		goto a
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if k == 0 {
		goto d
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if d0&64 != 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4476(m, k)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		d = e
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if d3&128 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		d = e
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4610(m, t)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		d = e
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if d6&64 != 0 {
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	by = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = by
	if by != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4610(m, aa)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		d = e
		goto a
	}
F:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = d9 - 1
	bz = 24
	bA = D*bz - bz
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(s-8)))
	bC = bB + (ea|eb)<<2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bA != bD {
		goto aI
	}
	ed = *(*int32)(unsafe.Add(a, uint32(s-12)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ed
D:
	s = bs
	D = D - 1
	goto aG
G:
	m.StepsLeft = b - 1
	Fn4337(m, 11252712)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	bH = *(*int32)(unsafe.Add(a, _consts[81]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	bJ = 24
	ef = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	ab = bI*bJ + ef - bJ
	aE = bI
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 0 {
		goto H
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	if eg == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eh == 1 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	if ad == 0 {
		goto e
	}
	if ad&1 != 0 {
		goto aK
	}
	bL = ad
aL:
	m.StepsLeft = b - 1
	Fn4478(m, bL)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		d = e
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	if bM&1 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+68)) = 0
e:
	ab = ab - 24
	aE = aE - 1
	goto aJ
aF:
	m.StepsLeft = b - 1
	Fn4483(m, j, 2674)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		d = e
		goto a
	}
	goto G
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	goto G
C:
	goto aN
aH:
	m.StepsLeft = b - 1
	Fn6156(m, k)
	a = m.M
	b = m.StepsLeft
	goto d
aI:
	bE = bD
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = bE + bB
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if bG != bA {
		bE = bG
		goto aO
	}
	ec = *(*int32)(unsafe.Add(a, uint32(s-12)))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = ec
	goto D
aP:
	bN = *(*int32)(unsafe.Add(a, _consts[95]))
	el = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	aF = el + bO*24
	aG = bO
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 0 {
		goto aR
	}
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if fl != 0 {
		goto aS
	}
aT:
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if fn != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	Fn66(m, 11252944, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn66(m, 11252960, 80)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn66(m, 11252976, 80)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		d = e
		goto a
	}
	goto ar
H:
	goto aP
aK:
	ei = *(*int32)(unsafe.Add(a, _consts[98]))
	bK = *(*int32)(unsafe.Add(a, uint32(ei+ad)))
	if bK == 0 {
		goto e
	}
	bL = bK
	goto aL
aM:
	ek = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(ek+bM))) = 0
	goto e
f:
	aF = bP
	aG = aG - 1
	goto aQ
g:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if fy&64 == 0 {
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(f)+60))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aj = fA
	aO = fz * 24
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO != 0 {
		goto aX
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+276))
	if fG == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+100))
	fH = *(*int32)(unsafe.Add(a, uint32(f)+104))
	T = cp
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == cp+fH*24 {
		goto f
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if fI == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if fJ != f {
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aP)+36))
	if fK == 0 {
		goto h
	}
	am = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 8 {
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aP)+36))
	an = *(*int32)(unsafe.Add(a, uint32(fL+am)))
	if an == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if ao == 0 {
		goto i
	}
	if ao&1 != 0 {
		goto a0
	}
	cr = ao
a1:
	m.StepsLeft = b - 1
	Fn4478(m, cr)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		d = e
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if cs&1 != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = 0
i:
	am = am + 4
	goto aZ
b:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fs != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+308))
	if o == 0 {
		goto g
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ft&64 != 0 {
		goto r
	}
	fu = *(*int32)(unsafe.Add(a, uint32(o)))
	ck = fu - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ck
	if ck != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4476(m, o)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		d = e
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fw&128 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		d = e
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+308)) = 0
	goto g
aR:
	bP = aF - 24
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aF-16))))
	if em == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	en = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if en != 0 {
		goto a4
	}
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if b2 != 0 {
		goto a6
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e4 != 2 {
		goto g
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if e5&128 != 0 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+148))
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	ai = e7
	aM = e6 * 24
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto a8
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cd == 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = cd
	aN = fe << 4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 0 {
		goto b
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(S+9))))
	if ff == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	ce = fg - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce == 0 {
		goto ba
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cf == 26 {
		goto bb
	}
	ch = w
	ci = cf
bc:
	if ci&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4321(m, ch)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		d = e
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 0
	cj = 16
	S = S + cj
	aN = aN - cj
	goto a9
a4:
	O = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if O == 0 {
		goto I
	}
	if O&1 != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ae = O
	bR = O + eq<<4
be:
	l = ae
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != bR {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn4610(m, ae)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		d = e
		goto a
	}
I:
	goto a5
bd:
	eo = *(*int32)(unsafe.Add(a, _consts[98]))
	bQ = eo + O
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if aH == 0 {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	ae = aH
	bR = aH + ep<<4
	goto be
k:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ex == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	ey = *(*int32)(unsafe.Add(a, uint32(u)))
	bX = ey - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX == 0 {
		goto bh
	}
	bY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bY == 26 {
		goto bi
	}
	b0 = u
	b1 = bY
bj:
	if b1&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4321(m, b0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		d = e
		goto a
	}
l:
	l = l + 16
	goto bf
bg:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if er != 10 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	if aJ == 0 {
		goto k
	}
	bS = aI + 24
	if aJ&1 != 0 {
		goto bk
	}
	bV = bS
	bW = aI + 28
bl:
	af = bV
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bW) <= uint32(af) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	et = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if et != f {
		goto J
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if (l-ae)>>4 != eu {
		goto J
	}
	m.StepsLeft = b - 1
	Fn2970(m, bS, aK)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		d = e
		goto a
	}
	goto k
bk:
	bT = aJ & -2
	bU = bT + 8
	es = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = bU
	bW = bU + es<<2
	goto bl
J:
	af = af + 4
	goto bm
bh:
	m.StepsLeft = b - 1
	Fn4336(m, u)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		d = e
		goto a
	}
	goto l
bi:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if eA&2 == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = bZ
	b1 = eB
	goto bj
a6:
	eD = *(*int32)(unsafe.Add(a, _consts[98]))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+b2)))
	if eE == 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, _consts[98]))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+172))
	v = *(*int32)(unsafe.Add(a, uint32(eF+eG)))
	if v != 0 {
		goto bn
	}
bo:
	goto b
bn:
	P = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b3 = 0
	if base.B2i32(P == b3)|base.B2i32(P == f+128) == b3 {
		goto bp
	}
bq:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah == 0 {
		goto K
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ah == eR {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	E = ah
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) < uint32(ah+eS<<4) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
K:
	n = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if n != 0 {
		goto bt
	}
bu:
	e2 = *(*int32)(unsafe.Add(a, _consts[98]))
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	*(*int32)(unsafe.Add(a, uint32(e2+e3))) = 0
	goto bo
bp:
	eH = *(*int32)(unsafe.Add(a, uint32(P)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ag = eI
	aL = eH * 24
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn4476(m, P)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto bq
bw:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	if eJ == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ag)))
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if f != eK {
		goto bx
	}
by:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if eM == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	eN = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = eN - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4336(m, eO)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		d = e
		goto a
	}
m:
	b6 = 24
	ag = ag + b6
	aL = aL - b6
	goto bv
bx:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	if eL&8 == 0 {
		goto m
	}
	goto by
bs:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if eT == 0 {
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	eU = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = eU - 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		goto L
	}
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn4336(m, eV)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		d = e
		goto a
	}
L:
	E = E + 16
	goto br
bt:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if eX&64 != 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	b9 = eY - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4476(m, n)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		d = e
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if e0&128 != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		d = e
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	goto bu
bz:
	m.StepsLeft = b - 1
	Fn6156(m, n)
	a = m.M
	b = m.StepsLeft
	goto s
a8:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	if e8 == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(ai)))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if e9 != f {
		goto M
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if fa == 0 {
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	fb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = fb - 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if cb != 0 {
		goto N
	}
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4336(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		d = e
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
M:
	cc = 24
	ai = ai + cc
	aM = aM - cc
	goto a7
ba:
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		d = e
		goto a
	}
	goto j
bb:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if fi&2 == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ch = cg
	ci = fj
	goto bc
aS:
	m.StepsLeft = b - 1
	Fn4337(m, 11252912)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4337(m, 11252928)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	goto aV
a3:
	m.StepsLeft = b - 1
	Fn6156(m, o)
	a = m.M
	b = m.StepsLeft
	goto r
aX:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aj+8))))
	if fB == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fC != 2 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	if al == 0 {
		goto c
	}
	if al&1 != 0 {
		goto bA
	}
	cm = al
bB:
	m.StepsLeft = b - 1
	Fn4478(m, cm)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		d = e
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	if cn&1 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = 0
c:
	co = 24
	aj = aj + co
	aO = aO - co
	goto aW
bA:
	fD = *(*int32)(unsafe.Add(a, _consts[98]))
	cl = *(*int32)(unsafe.Add(a, uint32(fD+al)))
	if cl == 0 {
		goto c
	}
	cm = cl
	goto bB
bC:
	fF = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(fF+cn))) = 0
	goto c
h:
	T = T + 24
	goto aY
a0:
	fM = *(*int32)(unsafe.Add(a, _consts[98]))
	cq = *(*int32)(unsafe.Add(a, uint32(fM+ao)))
	if cq == 0 {
		goto i
	}
	cr = cq
	goto a1
a2:
	fO = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(fO+cs))) = 0
	goto i
aq:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR-16))))
	if fQ != 0 {
		goto bD
	}
bE:
	aS = 24
	ap = ap - aS
	aQ = aQ + aS
	aR = aR - aS
	goto ap
bD:
	fR = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = fR - 1
	fS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	fU = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(cw+(fS|fT)<<2))) = fU
	goto bE
as:
	aT = cz - 4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aT+cA)))
	if x&1 != 0 {
		goto O
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cB&512 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cB | 512
	fV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = fV + 1
	fW = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	m.StepsLeft = b - 1
	m.T0[fX].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		d = e
		goto a
	}
O:
	cC = aT - 4
	if cC != 0 {
		aT = cC
		goto bF
	}
	goto B
au:
	fZ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if fZ == 1478 {
		goto n
	}
	goto av
bG:
	cH = 0
	c = e
	h = r
	g = gc
	aX = X
	goto v
aw:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cF
	goto bG
X:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	gd = aX & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(gd)
	m.StepsLeft = b - 1
	Fn88(m, 11249468, 2675)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		d = c
		goto a
	}
	goto Y
t:
	di = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = di
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	*(*int32)(unsafe.Add(a, _consts[99])) = di
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	cI = *(*int32)(unsafe.Add(a, _consts[82]))
	gf = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cI
	cJ = 24
	cK = gf * cJ
	cL = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cM = cL + cK
	aq = cM - 12
	aY = cI*cJ - cK
	aZ = cM
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	cN = *(*int32)(unsafe.Add(a, _consts[100]))
	gl = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cN
	cO = 24
	cP = gl * cO
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cR = cQ + cP
	ar = cR - 12
	a1 = cN*cO - cP
	a2 = cR
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 != 0 {
		goto bK
	}
	goto t
bI:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ-16))))
	if gg != 0 {
		goto bL
	}
bM:
	a0 = 24
	aq = aq - a0
	aY = aY + a0
	aZ = aZ - a0
	goto bH
bL:
	gh = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = gh - 1
	gi = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(cL+(gi|gj)<<2))) = gk
	goto bM
bK:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if gm != 0 {
		goto bN
	}
bO:
	a3 = 24
	ar = ar - a3
	a1 = a1 + a3
	a2 = a2 - a3
	goto bJ
bN:
	gn = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = gn - 1
	gp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	gr = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(cQ+(gp|gq)<<2))) = gr
	goto bO
ab:
	gt = *(*int32)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	Fn4610(m, as)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		d = c
		goto a
	}
	as = gt
	goto aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, _consts[101]))
	if 11252472 < uint32(de) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4476(m, 11252652)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn64(m, 11252944)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn64(m, 11252960)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn64(m, 11252976)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4476(m, 11253036)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	g8 = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	Fn4610(m, g8)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	dg = *(*int32)(unsafe.Add(a, _consts[102]))
	if dg != 0 {
		goto bQ
	}
bR:
	dh = *(*int32)(unsafe.Add(a, _consts[61]))
	if dh == 11253200 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4610(m, dh)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		d = c
		goto a
	}
	goto t
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4483(m, p, 2676)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	gx = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	Fn4483(m, gx, 2677)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		d = c
		goto a
	}
	goto u
bS:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = I
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	gM = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	B = gM + c3*24
	J = c3
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto P
	}
	c4 = B - 24
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(B-16))))
	if gN == 0 {
		goto Q
	}
	gO = *(*int32)(unsafe.Add(a, _consts[100]))
	if J == gO {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	au = *(*int32)(unsafe.Add(a, uint32(B-4)))
	m.StepsLeft = b - 1
	Fn2441(m, c4)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		d = c
		goto a
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if gQ&64 != 0 {
		goto R
	}
	gR = *(*int32)(unsafe.Add(a, uint32(au)))
	c5 = gR - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = c5
	if c5 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4610(m, au)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		d = c
		goto a
	}
R:
	gT = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = gT - 1
	c6 = 24
	c7 = J*c6 - c6
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(B-8)))
	c9 = c8 + (gU|gV)<<2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if c7 != da {
		goto bU
	}
	gX = *(*int32)(unsafe.Add(a, uint32(B-12)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = gX
Q:
	B = c4
	J = J - 1
	goto bT
x:
	goto bS
ae:
	c0 = cZ
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = c0 + cX
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	if c2 != cW {
		c0 = c2
		goto bV
	}
	gK = *(*int32)(unsafe.Add(a, uint32(z-12)))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = gK
	goto y
bW:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = J
	goto u
P:
	goto bW
bU:
	db = da
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = db + c8
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if dd != c7 {
		db = dd
		goto bX
	}
	gW = *(*int32)(unsafe.Add(a, uint32(B-12)))
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = gW
	goto Q
bP:
	df = de - 4
	*(*int32)(unsafe.Add(a, _consts[101])) = df
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	gY = *(*int32)(unsafe.Add(a, uint32(df)))
	m.StepsLeft = b - 1
	Fn4476(m, gY)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	g0 = *(*int32)(unsafe.Add(a, _consts[101]))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.StepsLeft = b - 1
	Fn4606(m, g1)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		d = c
		goto a
	}
	goto u
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4476(m, dg)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	hb = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	Fn4606(m, hb)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		d = c
		goto a
	}
	goto bR
V:
	dj = int32(hl)
	m.G0 = d
	dk = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = d + 12
	a5 = 0
	dm = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if base.B2i32(dm == a5)|base.B2i32(dl == a5) == a5 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	if a6 != 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn5958(m, a4, dk)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	hf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hf == dl {
		goto b1
	}
	a6 = 0
b2:
	goto bZ
b1:
	a6 = dm
	goto b2
b0:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+367)))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+360))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+356))
	av = dk
	e = d
	a8 = a6
	V = hh
	q = hi
	W = hg
	goto S
}
func Fn4288(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, c int32
	b = int32(*(*uint16)(unsafe.Add(d, uint32(l0))))
	if base.B2i32(uint32(b-512) < 4)|base.B2i32(b == 256) != 0 {
		c = 1
	} else {
		a = int32(*(*uint16)(unsafe.Add(d, uint32(l0))))
		c = base.B2i32(uint32(a-768) < 3) | base.B2i32(a == 516) | base.B2i32(a == 551)
	}
	return c
}
func Fn4449(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, f2, bM, f3, ah, f4, cY, f5, f6, bN, cZ, c0, f7, f8, f9 int32
	var c1, ga, gb, c2, c3, c4, gc, gd, ge, c5, gf, gg, c6, c7, gh, gi int32
	var c8, gj, gk, gl, aQ, c9, bO, da, db, gm, gn, aR, bP, L, bQ, aS int32
	var gp, bR, gq, gr, gs, ai, dc, gt, aj, gu, gv, gw, dd, de, gx, df int32
	var gy, dg, dh, gz, di, dj, gA, gB, dk, ak, dl, d, f, aT, aU, dm int32
	var gC, gD, k, al, D, bS, dn, do, dp, N, bT, aV, gE, bU, gF, gG int32
	var gH, am, dq, gI, aW, gJ, dr, ds, dt, du, gK, gL, gM, dv, gN, dw int32
	var dx, bV, gO, dy, aX, l, O, bW, aY, dz, dA, dB, dC, P, bX, aZ int32
	var gP, bY, gQ, gR, gS, an, dD, gT, a0, gU, dE, gV, gW, dF, gX, gY int32
	var gZ, g0, dG, dH, dI, g1, g2, Q, a1, bZ, g3, b0, dJ, dK, dL, dM int32
	var n, ao, o, E, ap, dN, dO, dP, b1, R, a2, g4, b2, g5, g6, g7 int32
	var aq, dQ, g8, a3, g9, dR, ha, hb, dS, hc, hd, he, hf, b3, hg, hh int32
	var hi, a4, b4, hj, dT, hk, dU, hl, hm, hn, p, a5, b5, ho, b6, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, hp, q, ar, F, b7, d3, d4, hq, S int32
	var a6, a7, hr, b8, hs, ht, hu, as, d5, hv, a8, hw, d6, d7, d8, d9 int32
	var hx, hy, hz, ea, hA, eb, ec, b9, hB, ed, r, a9, T, ca, ba, ee int32
	var ef, eg, hC, U, bb, bc, hD, cb, hE, hF, hG, at, eh, hH, bd, hI int32
	var ei, hJ, hK, ej, hL, hM, hN, hO, ek, el, em, hP, hQ, V, be, cc int32
	var hR, cd, en, eo, ep, eq, s, t, au, G, av, er, es, hS, bf, W int32
	var bg, hT, ce, hU, hV, hW, aw, et, hX, bh, hY, eu, hZ, h0, ev, h1 int32
	var h2, h3, h4, cf, h5, h6, h7, bi, cg, h8, ew, h9, ex, ia, ib, ic int32
	var u, bj, ch, id, ci, ey, ez, eA, eB, eC, eD, eE, eF, ie, v, ax int32
	var H, cj, eG, eH, eI, X, ck, bk, ig, cl, ih, ii, ij, ay, eJ, ik int32
	var bl, il, eK, eL, eM, cm, eN, az, im, in, io, cn, ip, iq, eO, ir int32
	var eP, eQ, co, is, eR, bm, g, Y, cp, bn, eS, eT, eU, eV, Z, cq int32
	var bo, it, cr, iu, iv, iw, aA, eW, ix, bp, iy, cs, aB, iz, iA, iB int32
	var ct, iC, eX, iD, iE, iF, iG, eY, eZ, e0, iH, iI, aa, bq, cu, iJ int32
	var cv, e1, e2, e3, e4, w, aC, h, I, aD, e5, e6, e7, cw, ab, br int32
	var iK, cx, iL, iM, iN, aE, e8, iO, bs, iP, cy, aF, iQ, iR, iS, cz int32
	var iT, e9, iU, iV, iW, iX, cA, iY, iZ, i0, bt, cB, i1, fa, i2, fb int32
	var i3, i4, i5, x, bu, cC, i6, cD, fc, fd, fe, ff, fg, fh, fi, fj int32
	var i7, y, aG, J, cE, fk, fl, i8, ac, bv, bw, i9, cF, ja, jb, jc int32
	var aH, fm, jd, bx, je, fn, fo, fp, cG, fq, aI, jf, jg, jh, cH, ji int32
	var jj, fr, jk, fs, ft, cI, jl, fu, i, by, ad, cJ, bz, fv, fw, fx int32
	var jm, ae, bA, bB, jn, cK, jo, jp, jq, aJ, fy, jr, bC, js, cL, aK int32
	var jt, ju, jv, cM, jw, fz, jx, jy, jz, jA, fA, fB, fC, jB, jC, af int32
	var bD, cN, jD, cO, fD, fE, fF, fG, j, z, aL, K, aM, fH, fI, jE int32
	var bE, ag, bF, jF, cP, jG, jH, jI, aN, fJ, jJ, bG, jK, cQ, aO, jL int32
	var jM, jN, cR, jO, fK, jP, jQ, jR, jS, cS, jT, jU, jV, bH, cT, jW int32
	var fL, jX, fM, jY, jZ, j0, A, bI, cU, j1, cV, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, e, bJ, fV, B, fW, bK, j2, cW, j3, j4, j5, aP, fX int32
	var j6, bL, j7, cX, fY, j8, j9, fZ, f0, f1, ka int32
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int64
	C = 0
	m.StepsLeft = b - 1
	c = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 80
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bM == 0 {
		goto S
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f4&64 != 0 {
		goto T
	}
	if ah&4 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah & 219
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = df
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gy
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dh) < uint32(gz) {
		goto V
	}
	di = 0
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = di
	m.StepsLeft = b - 1
	dj = Fn4609(m, dg*24-df<<2)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = gB << 2
	ak = dj - dk
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	dl = 0 - dk
	if dl != 0 {
		goto X
	}
Y:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = d + f*24
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gC&20 != 0 {
		goto Z
	}
	if dm == f {
		goto aa
	}
	if aU != 0 {
		goto ab
	}
ac:
	y = C
	aG = C
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = y + ak
	cE = y + d
	fk = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	if fk == 12 {
		goto ae
	}
	ac = cE
	bv = fk
af:
	if bv != 0 {
		goto ag
	}
	cI = aG + 1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if jl == 0 {
		goto ah
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fC
	jB = *(*int32)(unsafe.Add(a, _consts[60]))
	jC = *(*int32)(unsafe.Add(a, _consts[61]))
	af = fC
	bD = jC
	cN = jB * 12
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN != 0 {
		goto aj
	}
	j = J
	z = y + d + 24
	aL = af
	K = aG
	aM = cI
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == aT {
		e = K
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if fH == 12 {
		goto al
	}
	bE = fH
	ag = z
am:
	if bE != 0 {
		goto an
	}
	fS = j
	fT = aL
	fU = K
ao:
	j = fS
	z = z + 24
	aL = fT
	K = fU
	aM = aM + 1
	goto ak
b:
	m.StepsLeft = b
	return 0
S:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10170688
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f3
	m.StepsLeft = b
	return c
r:
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, f1, ka+f0, fZ)
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return c
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah & 223
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cY
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f6
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	cZ = cY << 2
	if ah&4 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	c4 = Fn4609(m, bN*24-cZ)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c4 - ge<<(uint(c5)%32)
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c6 = gg << (uint(c5) % 32)
	c7 = gf*24 - c6
	if c7 == 0 {
		goto c
	}
	fZ = c7
	f0 = c6
	f1 = c4
	goto r
ap:
	m.StepsLeft = b - 1
	c0 = Fn4609(m, bN<<4-cZ)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c0 - f9<<(uint(c1)%32)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c2 = gb << (uint(c1) % 32)
	c3 = ga<<4 - c2
	if c3 == 0 {
		goto c
	}
	fZ = c3
	f0 = c2
	f1 = c0
	goto r
s:
	m.StepsLeft = b - 1
	Fn4450(m, l0, c)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto b
	}
	m.StepsLeft = b
	return c
aq:
	bJ = aQ
	fV = bO << 4
	B = db
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fW&65280 == 0 {
		bL = B
		goto t
	}
	if fW&255 != 10 {
		aP = B
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	j2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if j2 != 1 {
		aP = B
		goto d
	}
	cW = bK + 8
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	if j3 == 7 {
		goto as
	}
u:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+17)))
	if j5 == 0 {
		bL = cW
		goto t
	}
	aP = cW
d:
	fX = *(*int32)(unsafe.Add(a, uint32(aP)))
	j6 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = j6 + 1
	bL = aP
t:
	kn = *(*int64)(unsafe.Add(a, uint32(bL)))
	j7 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ+8))) = j7
	*(*int64)(unsafe.Add(a, uint32(bJ))) = kn
	cX = 16
	fY = fV - cX
	if fY != 0 {
		bJ = bJ + cX
		fV = fY
		B = B + cX
		goto ar
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if j8 == 0 {
		goto c
	}
	goto s
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah & 223
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gi
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c8
	m.StepsLeft = b - 1
	gj = Fn4609(m, c8<<4|8)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = gj - gl<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c9) < uint32(bO) {
		goto at
	}
	da = 0
au:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = da
	*(*int64)(unsafe.Add(a, uint32(aQ-8))) = -1
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if gm == gn {
		goto aq
	}
	aR = C
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = aQ + aR
	L = aR + db
	bQ = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if bQ == 0 {
		goto aw
	}
	if bQ&65280 == 0 {
		aj = L
		goto v
	}
	if bQ&255 != 10 {
		ai = L
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	gp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gp != 1 {
		ai = L
		goto e
	}
	bR = aS + 8
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	if gq == 7 {
		goto ax
	}
ay:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	if gs == 0 {
		aj = bR
		goto v
	}
	ai = bR
e:
	dc = *(*int32)(unsafe.Add(a, uint32(ai)))
	gt = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = gt + 1
	aj = ai
v:
	gu = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = gw
	*(*int32)(unsafe.Add(a, uint32(bP+4))) = gv
	dd = gu
az:
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = dd
	de = aR + 16
	if bO<<4 != de {
		aR = de
		goto av
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if gx != 0 {
		goto s
	}
	goto c
at:
	da = c9
	goto au
aw:
	dd = 0
	goto az
ax:
	gr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if gr == l0 {
		ai = L
		goto e
	}
	goto ay
V:
	di = dh
	goto W
X:
	base.MemoryFill(m, dj, int32(255), dl)
	goto Y
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	m.StepsLeft = b
	return c
Z:
	if dm == f {
		goto aA
	}
	if aU != 0 {
		goto aB
	}
aC:
	q = C
	ar = C
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = q + ak
	b7 = q + d
	d3 = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	if d3 == 12 {
		goto aE
	}
	S = b7
	a6 = d3
aF:
	if a6 != 0 {
		goto aG
	}
	b9 = ar + 1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hB == 0 {
		goto aH
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = em
	hP = *(*int32)(unsafe.Add(a, _consts[60]))
	hQ = *(*int32)(unsafe.Add(a, _consts[61]))
	V = em
	be = hQ
	cc = hP * 12
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc != 0 {
		goto aJ
	}
	s = F
	t = q + d + 24
	au = V
	G = ar
	av = b9
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aT {
		e = G
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if er == 12 {
		goto aL
	}
	bf = er
	W = t
aM:
	if bf != 0 {
		goto aN
	}
	eD = s
	eE = au
	eF = G
aO:
	s = eD
	t = t + 24
	au = eE
	G = eF
	av = av + 1
	goto aK
aA:
	if aU != 0 {
		goto aP
	}
aQ:
	k = 0
	al = C
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = k + ak
	bS = k + d
	dn = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	if dn == 12 {
		goto aS
	}
	N = bS
	bT = dn
aT:
	if bT&65280 == 0 {
		aW = N
		goto w
	}
	if bT&255 != 10 {
		am = N
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	gE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if gE != 1 {
		am = N
		goto f
	}
	bU = aV + 8
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	if gF == 7 {
		goto aU
	}
aV:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+17)))
	if gH == 0 {
		aW = bU
		goto w
	}
	am = bU
f:
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	gI = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = gI + 1
	aW = am
w:
	kb = *(*int64)(unsafe.Add(a, uint32(aW)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = gJ
	*(*int64)(unsafe.Add(a, uint32(D+4))) = kb
	dr = 16
	ds = k + d
	dt = *(*int32)(unsafe.Add(a, uint32(ds+dr)))
	*(*int32)(unsafe.Add(a, uint32(D+dr))) = dt
	du = 20
	gK = *(*int32)(unsafe.Add(a, uint32(ds+du)))
	*(*int32)(unsafe.Add(a, uint32(D+du))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = gL + (dt|gM)<<2
	gN = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = gN
	*(*int32)(unsafe.Add(a, uint32(dv))) = k
	dw = al + 1
	dx = k + 24
	if f*24 != dx {
		k = dx
		al = dw
		goto aR
	}
	e = dw
	goto a
aP:
	m.StepsLeft = b - 1
	Fn4450(m, l0, c)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	goto aQ
aW:
	bV = al + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if gO == 0 {
		goto aX
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dI
	g1 = *(*int32)(unsafe.Add(a, _consts[60]))
	g2 = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = dI
	a1 = g2
	bZ = g1 * 12
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ != 0 {
		goto aZ
	}
	n = k + d + 24
	ao = Q
	o = D
	E = al
	ap = bV
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == aT {
		e = E
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dN == 12 {
		goto a1
	}
	b1 = dN
	R = n
a2:
	if b1&65280 == 0 {
		a3 = R
		goto x
	}
	if b1&255 != 10 {
		aq = R
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	g4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if g4 != 1 {
		aq = R
		goto g
	}
	b2 = a2 + 8
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if g5 == 7 {
		goto a3
	}
a4:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	if g7 == 0 {
		a3 = b2
		goto x
	}
	aq = b2
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = g8 + 1
	a3 = aq
x:
	kd = *(*int64)(unsafe.Add(a, uint32(a3)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g9
	*(*int64)(unsafe.Add(a, uint32(o))) = kd
	dR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dR
	ha = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dS = (dR | hb) << 2
	hc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(dS+hc)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(he+dS))) = E * 24
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ap == hf {
		goto a5
	}
a6:
	if uint32(ao) <= uint32(ap) {
		goto a7
	}
	dZ = ao
a8:
	d0 = dZ
	d1 = o + 24
	d2 = E + 1
a9:
	n = n + 24
	ao = d0
	o = d1
	E = d2
	ap = ap + 1
	goto a0
aS:
	do = *(*int32)(unsafe.Add(a, uint32(bS)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if dp == 0 {
		goto aW
	}
	N = do
	bT = dp
	goto aT
aU:
	gG = *(*int32)(unsafe.Add(a, uint32(bU)))
	if gG == l0 {
		am = N
		goto f
	}
	goto aV
aX:
	dy = 24
	aX = k
	l = D
	O = al
	bW = bV
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == f*dy-dy {
		e = O
		goto a
	}
	aY = aX + d
	dz = aY + 24
	dA = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	if dA == 12 {
		goto bb
	}
	P = dz
	bX = dA
bc:
	if bX&65280 == 0 {
		a0 = P
		goto y
	}
	if bX&255 != 10 {
		an = P
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	gP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if gP != 1 {
		an = P
		goto h
	}
	bY = aZ + 8
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if gQ == 7 {
		goto bd
	}
be:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+17)))
	if gS == 0 {
		a0 = bY
		goto y
	}
	an = bY
h:
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	gT = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gT + 1
	a0 = an
y:
	kc = *(*int64)(unsafe.Add(a, uint32(a0)))
	gU = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gU
	*(*int64)(unsafe.Add(a, uint32(l))) = kc
	dE = *(*int32)(unsafe.Add(a, uint32(aY+40)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dE
	gV = *(*int32)(unsafe.Add(a, uint32(aY+44)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dF = (dE | gW) << 2
	gX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(dF+gX)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(gZ+dF))) = O * 24
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g0 == bW {
		goto bf
	}
bg:
	dG = l + 24
	dH = O + 1
bh:
	aX = aX + 24
	l = dG
	O = dH
	bW = bW + 1
	goto ba
bb:
	dB = *(*int32)(unsafe.Add(a, uint32(dz)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if dC == 0 {
		dG = l
		dH = O
		goto bh
	}
	P = dB
	bX = dC
	goto bc
bd:
	gR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if gR == l0 {
		an = P
		goto h
	}
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	goto bg
aZ:
	g3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c == g3 {
		goto bi
	}
	dL = Q
bj:
	dM = 12
	Q = dL
	a1 = a1 + dM
	bZ = bZ - dM
	goto aY
bi:
	b0 = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	if uint32(b0) < uint32(Q) {
		goto bk
	}
	dJ = Q
bl:
	if uint32(b0) < uint32(bV) {
		goto bm
	}
	dK = dJ
bn:
	dL = dK
	goto bj
bk:
	dJ = b0
	goto bl
bm:
	dK = Q
	goto bn
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if dP == 0 {
		d0 = ao
		d1 = o
		d2 = E
		goto a9
	}
	b1 = dP
	R = dO
	goto a2
a3:
	g6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if g6 == l0 {
		aq = R
		goto g
	}
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	goto a6
a7:
	b3 = ao
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hg != 0 {
		goto bp
	}
bq:
	hl = *(*int32)(unsafe.Add(a, _consts[60]))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hn = *(*int32)(unsafe.Add(a, _consts[61]))
	p = hm
	a5 = hn
	b5 = hl * 12
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 != 0 {
		goto bs
	}
	if uint32(p) < uint32(ap) {
		b3 = p
		goto bo
	}
	dZ = p
	goto a8
bp:
	hh = *(*int32)(unsafe.Add(a, _consts[60]))
	hi = *(*int32)(unsafe.Add(a, _consts[61]))
	a4 = hi
	b4 = hh * 12
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 0 {
		goto bq
	}
	hj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hj != c {
		goto z
	}
	dT = a4 + 4
	hk = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hk != b3 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = E
z:
	dU = 12
	a4 = a4 + dU
	b4 = b4 - dU
	goto bt
bs:
	ho = *(*int32)(unsafe.Add(a, uint32(a5)))
	if c == ho {
		goto bu
	}
	dX = p
bv:
	dY = 12
	p = dX
	a5 = a5 + dY
	b5 = b5 - dY
	goto br
bu:
	b6 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if uint32(b6) < uint32(p) {
		goto bw
	}
	dV = p
bx:
	if uint32(b6) < uint32(b3+1) {
		goto by
	}
	dW = dV
bz:
	dX = dW
	goto bv
bw:
	dV = b6
	goto bx
by:
	dW = p
	goto bz
aB:
	m.StepsLeft = b - 1
	Fn4450(m, l0, c)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto b
	}
	goto aC
aE:
	d4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	hq = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	S = d4
	a6 = hq
	goto aF
aG:
	if a6&65280 == 0 {
		a8 = S
		goto A
	}
	if a6&255 != 10 {
		as = S
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	hr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if hr != 1 {
		as = S
		goto i
	}
	b8 = a7 + 8
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	if hs == 7 {
		goto bA
	}
bB:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+17)))
	if hu == 0 {
		a8 = b8
		goto A
	}
	as = b8
i:
	d5 = *(*int32)(unsafe.Add(a, uint32(as)))
	hv = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = hv + 1
	a8 = as
A:
	ke = *(*int64)(unsafe.Add(a, uint32(a8)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	*(*int64)(unsafe.Add(a, uint32(F+4))) = ke
	d6 = 16
	d7 = q + d
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+d6)))
	*(*int32)(unsafe.Add(a, uint32(F+d6))) = d8
	d9 = 20
	hx = *(*int32)(unsafe.Add(a, uint32(d7+d9)))
	*(*int32)(unsafe.Add(a, uint32(F+d9))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ea = hy + (d8|hz)<<2
	hA = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(F+12))) = hA
	*(*int32)(unsafe.Add(a, uint32(ea))) = q
	eb = ar + 1
	ec = q + 24
	if f*24 != ec {
		q = ec
		ar = eb
		goto aD
	}
	e = eb
	goto a
bA:
	ht = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ht == l0 {
		as = S
		goto i
	}
	goto bB
aH:
	ed = 24
	r = F
	a9 = q
	T = ar
	ca = b9
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == f*ed-ed {
		e = T
		goto a
	}
	ba = a9 + d
	ee = ba + 24
	ef = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	if ef == 12 {
		goto bD
	}
	U = ee
	bb = ef
bE:
	if bb != 0 {
		goto bF
	}
	ek = r
	el = T
bG:
	r = ek
	a9 = a9 + 24
	T = el
	ca = ca + 1
	goto bC
bD:
	eg = *(*int32)(unsafe.Add(a, uint32(ee)))
	hC = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	U = eg
	bb = hC
	goto bE
bF:
	if bb&65280 == 0 {
		bd = U
		goto B
	}
	if bb&255 != 10 {
		at = U
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if hD != 1 {
		at = U
		goto j
	}
	cb = bc + 8
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	if hE == 7 {
		goto bH
	}
bI:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+17)))
	if hG == 0 {
		bd = cb
		goto B
	}
	at = cb
j:
	eh = *(*int32)(unsafe.Add(a, uint32(at)))
	hH = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = hH + 1
	bd = at
B:
	kf = *(*int64)(unsafe.Add(a, uint32(bd)))
	hI = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = hI
	*(*int64)(unsafe.Add(a, uint32(r))) = kf
	ei = *(*int32)(unsafe.Add(a, uint32(ba+40)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ei
	hJ = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ej = (ei | hK) << 2
	hL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(ej+hL)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hN+ej))) = T * 24
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if hO == ca {
		goto bJ
	}
bK:
	ek = r + 24
	el = T + 1
	goto bG
bH:
	hF = *(*int32)(unsafe.Add(a, uint32(cb)))
	if hF == l0 {
		at = U
		goto j
	}
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	goto bK
aJ:
	hR = *(*int32)(unsafe.Add(a, uint32(be)))
	if c == hR {
		goto bL
	}
	ep = V
bM:
	eq = 12
	V = ep
	be = be + eq
	cc = cc - eq
	goto aI
bL:
	cd = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if uint32(cd) < uint32(V) {
		goto bN
	}
	en = V
bO:
	if uint32(cd) < uint32(b9) {
		goto bP
	}
	eo = en
bQ:
	ep = eo
	goto bM
bN:
	en = cd
	goto bO
bP:
	eo = V
	goto bQ
aL:
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	hS = *(*int32)(unsafe.Add(a, uint32(es)+8))
	bf = hS
	W = es
	goto aM
aN:
	if bf&65280 == 0 {
		bh = W
		goto C
	}
	if bf&255 != 10 {
		aw = W
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	hT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if hT != 1 {
		aw = W
		goto k
	}
	ce = bg + 8
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if hU == 7 {
		goto bR
	}
bS:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+17)))
	if hW == 0 {
		bh = ce
		goto C
	}
	aw = ce
k:
	et = *(*int32)(unsafe.Add(a, uint32(aw)))
	hX = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = hX + 1
	bh = aw
C:
	kg = *(*int64)(unsafe.Add(a, uint32(bh)))
	hY = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hY
	*(*int64)(unsafe.Add(a, uint32(s))) = kg
	eu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eu
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ev = (eu | h0) << 2
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(ev+h1)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(h3+ev))) = G * 24
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if av == h4 {
		goto bT
	}
bU:
	if uint32(au) <= uint32(av) {
		goto bV
	}
	eC = au
bW:
	eD = s + 24
	eE = eC
	eF = G + 1
	goto aO
bR:
	hV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if hV == l0 {
		aw = W
		goto k
	}
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	goto bU
bV:
	cf = au
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if h5 != 0 {
		goto bY
	}
bZ:
	ia = *(*int32)(unsafe.Add(a, _consts[60]))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ic = *(*int32)(unsafe.Add(a, _consts[61]))
	u = ib
	bj = ic
	ch = ia * 12
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch != 0 {
		goto b1
	}
	if uint32(u) < uint32(av) {
		cf = u
		goto bX
	}
	eC = u
	goto bW
bY:
	h6 = *(*int32)(unsafe.Add(a, _consts[60]))
	h7 = *(*int32)(unsafe.Add(a, _consts[61]))
	bi = h7
	cg = h6 * 12
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		goto bZ
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if h8 != c {
		goto D
	}
	ew = bi + 4
	h9 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if h9 != cf {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = G
D:
	ex = 12
	bi = bi + ex
	cg = cg - ex
	goto b2
b1:
	id = *(*int32)(unsafe.Add(a, uint32(bj)))
	if c == id {
		goto b3
	}
	eA = u
b4:
	eB = 12
	u = eA
	bj = bj + eB
	ch = ch - eB
	goto b0
b3:
	ci = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	if uint32(ci) < uint32(u) {
		goto b5
	}
	ey = u
b6:
	if uint32(ci) < uint32(cf+1) {
		goto b7
	}
	ez = ey
b8:
	eA = ez
	goto b4
b5:
	ey = ci
	goto b6
b7:
	ez = u
	goto b8
aa:
	if aU != 0 {
		goto b9
	}
ca:
	v = 0
	ax = C
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = v + ak
	cj = v + d
	eG = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	if eG == 12 {
		goto cc
	}
	X = cj
	ck = eG
cd:
	if ck&65280 == 0 {
		bl = X
		goto E
	}
	if ck&255 != 10 {
		ay = X
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	ig = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ig != 1 {
		ay = X
		goto l
	}
	cl = bk + 8
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	if ih == 7 {
		goto ce
	}
cf:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+17)))
	if ij == 0 {
		bl = cl
		goto E
	}
	ay = cl
l:
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	ik = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ik + 1
	bl = ay
E:
	kh = *(*int64)(unsafe.Add(a, uint32(bl)+4))
	il = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(H))) = il
	*(*int64)(unsafe.Add(a, uint32(H+4))) = kh
	eK = 16
	eL = H + eK
	eM = v + d
	cm = *(*int32)(unsafe.Add(a, uint32(eM+eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = cm
	eN = 20
	az = *(*int32)(unsafe.Add(a, uint32(eM+eN)))
	*(*int32)(unsafe.Add(a, uint32(H+eN))) = az
	if az == 0 {
		cn = cm
		goto F
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if im&64 != 0 {
		cn = cm
		goto F
	}
	in = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = in + 1
	io = *(*int32)(unsafe.Add(a, uint32(eL)))
	cn = io
F:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eO = ip + (iq|cn)<<2
	ir = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = ir
	*(*int32)(unsafe.Add(a, uint32(eO))) = v
	eP = ax + 1
	eQ = v + 24
	if eQ != f*24 {
		v = eQ
		ax = eP
		goto cb
	}
	e = eP
	goto a
b9:
	m.StepsLeft = b - 1
	Fn4450(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto b
	}
	goto ca
cg:
	co = ax + 1
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if is == 0 {
		goto ch
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e0
	iH = *(*int32)(unsafe.Add(a, _consts[60]))
	iI = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = e0
	bq = iI
	cu = iH * 12
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto cj
	}
	w = v + d + 24
	aC = aa
	h = H
	I = ax
	aD = co
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == aT {
		e = I
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if e5 == 12 {
		goto cl
	}
	cw = e5
	ab = w
cm:
	if cw&65280 == 0 {
		bs = ab
		goto G
	}
	if cw&255 != 10 {
		aE = ab
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	iK = *(*int32)(unsafe.Add(a, uint32(br)))
	if iK != 1 {
		aE = ab
		goto m
	}
	cx = br + 8
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(br)+16)))
	if iL == 7 {
		goto cn
	}
co:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	if iN == 0 {
		bs = cx
		goto G
	}
	aE = cx
m:
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	iO = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = iO + 1
	bs = aE
G:
	kj = *(*int64)(unsafe.Add(a, uint32(bs)))
	iP = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = iP
	*(*int64)(unsafe.Add(a, uint32(h))) = kj
	cy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cy
	aF = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aF
	if aF == 0 {
		cz = cy
		goto H
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if iQ&64 != 0 {
		cz = cy
		goto H
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = iR + 1
	iS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cz = iS
H:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e9 = (iT | cz) << 2
	iU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(e9+iU)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(iW+e9))) = I * 24
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aD == iX {
		goto cp
	}
cq:
	if uint32(aC) <= uint32(aD) {
		goto cr
	}
	fg = aC
cs:
	fh = fg
	fi = h + 24
	fj = I + 1
ct:
	w = w + 24
	aC = fh
	h = fi
	I = fj
	aD = aD + 1
	goto ck
cc:
	eH = *(*int32)(unsafe.Add(a, uint32(cj)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if eI == 0 {
		goto cg
	}
	X = eH
	ck = eI
	goto cd
ce:
	ii = *(*int32)(unsafe.Add(a, uint32(cl)))
	if ii == l0 {
		ay = X
		goto l
	}
	goto cf
ch:
	eR = 24
	bm = v
	g = H
	Y = ax
	cp = co
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == f*eR-eR {
		e = Y
		goto a
	}
	bn = bm + d
	eS = bn + 24
	eT = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	if eT == 12 {
		goto cv
	}
	Z = eS
	cq = eT
cw:
	if cq&65280 == 0 {
		bp = Z
		goto I
	}
	if cq&255 != 10 {
		aA = Z
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	it = *(*int32)(unsafe.Add(a, uint32(bo)))
	if it != 1 {
		aA = Z
		goto n
	}
	cr = bo + 8
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+16)))
	if iu == 7 {
		goto cx
	}
cy:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+17)))
	if iw == 0 {
		bp = cr
		goto I
	}
	aA = cr
n:
	eW = *(*int32)(unsafe.Add(a, uint32(aA)))
	ix = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = ix + 1
	bp = aA
I:
	ki = *(*int64)(unsafe.Add(a, uint32(bp)))
	iy = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = iy
	*(*int64)(unsafe.Add(a, uint32(g))) = ki
	cs = *(*int32)(unsafe.Add(a, uint32(bn+40)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cs
	aB = *(*int32)(unsafe.Add(a, uint32(bn+44)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aB
	if aB == 0 {
		ct = cs
		goto J
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if iz&64 != 0 {
		ct = cs
		goto J
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = iA + 1
	iB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ct = iB
J:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eX = (iC | ct) << 2
	iD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iE = *(*int32)(unsafe.Add(a, uint32(eX+iD)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(iF+eX))) = Y * 24
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if iG == cp {
		goto cz
	}
cA:
	eY = g + 24
	eZ = Y + 1
cB:
	bm = bm + 24
	g = eY
	Y = eZ
	cp = cp + 1
	goto cu
cv:
	eU = *(*int32)(unsafe.Add(a, uint32(eS)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if eV == 0 {
		eY = g
		eZ = Y
		goto cB
	}
	Z = eU
	cq = eV
	goto cw
cx:
	iv = *(*int32)(unsafe.Add(a, uint32(cr)))
	if iv == l0 {
		aA = Z
		goto n
	}
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	goto cA
cj:
	iJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if c == iJ {
		goto cC
	}
	e3 = aa
cD:
	e4 = 12
	aa = e3
	bq = bq + e4
	cu = cu - e4
	goto ci
cC:
	cv = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if uint32(cv) < uint32(aa) {
		goto cE
	}
	e1 = aa
cF:
	if uint32(cv) < uint32(co) {
		goto cG
	}
	e2 = e1
cH:
	e3 = e2
	goto cD
cE:
	e1 = cv
	goto cF
cG:
	e2 = aa
	goto cH
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(w)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if e7 == 0 {
		fh = aC
		fi = h
		fj = I
		goto ct
	}
	cw = e7
	ab = e6
	goto cm
cn:
	iM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if iM == l0 {
		aE = ab
		goto m
	}
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	goto cq
cr:
	cA = aC
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if iY != 0 {
		goto cJ
	}
cK:
	i3 = *(*int32)(unsafe.Add(a, _consts[60]))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i5 = *(*int32)(unsafe.Add(a, _consts[61]))
	x = i4
	bu = i5
	cC = i3 * 12
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cC != 0 {
		goto cM
	}
	if uint32(x) < uint32(aD) {
		cA = x
		goto cI
	}
	fg = x
	goto cs
cJ:
	iZ = *(*int32)(unsafe.Add(a, _consts[60]))
	i0 = *(*int32)(unsafe.Add(a, _consts[61]))
	bt = i0
	cB = iZ * 12
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB == 0 {
		goto cK
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if i1 != c {
		goto K
	}
	fa = bt + 4
	i2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if i2 != cA {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = I
K:
	fb = 12
	bt = bt + fb
	cB = cB - fb
	goto cN
cM:
	i6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if c == i6 {
		goto cO
	}
	fe = x
cP:
	ff = 12
	x = fe
	bu = bu + ff
	cC = cC - ff
	goto cL
cO:
	cD = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if uint32(cD) < uint32(x) {
		goto cQ
	}
	fc = x
cR:
	if uint32(cD) < uint32(cA+1) {
		goto cS
	}
	fd = fc
cT:
	fe = fd
	goto cP
cQ:
	fc = cD
	goto cR
cS:
	fd = x
	goto cT
ab:
	m.StepsLeft = b - 1
	Fn4450(m, l0, c)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto b
	}
	goto ac
ae:
	fl = *(*int32)(unsafe.Add(a, uint32(cE)))
	i8 = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	ac = fl
	bv = i8
	goto af
ag:
	if bv&65280 == 0 {
		bx = ac
		goto L
	}
	if bv&255 != 10 {
		aH = ac
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if i9 != 1 {
		aH = ac
		goto o
	}
	cF = bw + 8
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+16)))
	if ja == 7 {
		goto cU
	}
cV:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+17)))
	if jc == 0 {
		bx = cF
		goto L
	}
	aH = cF
o:
	fm = *(*int32)(unsafe.Add(a, uint32(aH)))
	jd = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = jd + 1
	bx = aH
L:
	kk = *(*int64)(unsafe.Add(a, uint32(bx)+4))
	je = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(J))) = je
	*(*int64)(unsafe.Add(a, uint32(J+4))) = kk
	fn = 16
	fo = J + fn
	fp = y + d
	cG = *(*int32)(unsafe.Add(a, uint32(fp+fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = cG
	fq = 20
	aI = *(*int32)(unsafe.Add(a, uint32(fp+fq)))
	*(*int32)(unsafe.Add(a, uint32(J+fq))) = aI
	if aI == 0 {
		cH = cG
		goto M
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if jf&64 != 0 {
		cH = cG
		goto M
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = jg + 1
	jh = *(*int32)(unsafe.Add(a, uint32(fo)))
	cH = jh
M:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fr = ji + (jj|cH)<<2
	jk = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(J+12))) = jk
	*(*int32)(unsafe.Add(a, uint32(fr))) = y
	fs = aG + 1
	ft = y + 24
	if f*24 == ft {
		e = fs
		goto a
	}
	y = ft
	aG = fs
	goto ad
cU:
	jb = *(*int32)(unsafe.Add(a, uint32(cF)))
	if jb == l0 {
		aH = ac
		goto o
	}
	goto cV
ah:
	fu = 24
	i = J
	by = y
	ad = aG
	cJ = cI
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == f*fu-fu {
		e = ad
		goto a
	}
	bz = by + d
	fv = bz + 24
	fw = *(*int32)(unsafe.Add(a, uint32(bz+32)))
	if fw == 12 {
		goto cX
	}
	ae = fv
	bA = fw
cY:
	if bA != 0 {
		goto cZ
	}
	fA = i
	fB = ad
c0:
	i = fA
	by = by + 24
	ad = fB
	cJ = cJ + 1
	goto cW
cX:
	fx = *(*int32)(unsafe.Add(a, uint32(fv)))
	jm = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	ae = fx
	bA = jm
	goto cY
cZ:
	if bA&65280 == 0 {
		bC = ae
		goto N
	}
	if bA&255 != 10 {
		aJ = ae
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	jn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if jn != 1 {
		aJ = ae
		goto p
	}
	cK = bB + 8
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	if jo == 7 {
		goto c1
	}
c2:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+17)))
	if jq == 0 {
		bC = cK
		goto N
	}
	aJ = cK
p:
	fy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jr = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = jr + 1
	bC = aJ
N:
	kl = *(*int64)(unsafe.Add(a, uint32(bC)))
	js = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = js
	*(*int64)(unsafe.Add(a, uint32(i))) = kl
	cL = *(*int32)(unsafe.Add(a, uint32(bz+40)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cL
	aK = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aK
	if aK == 0 {
		cM = cL
		goto O
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if jt&64 != 0 {
		cM = cL
		goto O
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ju + 1
	jv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cM = jv
O:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fz = (jw | cM) << 2
	jx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jy = *(*int32)(unsafe.Add(a, uint32(fz+jx)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jz+fz))) = ad * 24
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if jA == cJ {
		goto c3
	}
c4:
	fA = i + 24
	fB = ad + 1
	goto c0
c1:
	jp = *(*int32)(unsafe.Add(a, uint32(cK)))
	if jp == l0 {
		aJ = ae
		goto p
	}
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	goto c4
aj:
	jD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c == jD {
		goto c5
	}
	fF = af
c6:
	fG = 12
	af = fF
	bD = bD + fG
	cN = cN - fG
	goto ai
c5:
	cO = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if uint32(cO) < uint32(af) {
		goto c7
	}
	fD = af
c8:
	if uint32(cO) < uint32(cI) {
		goto c9
	}
	fE = fD
da:
	fF = fE
	goto c6
c7:
	fD = cO
	goto c8
c9:
	fE = af
	goto da
al:
	fI = *(*int32)(unsafe.Add(a, uint32(z)))
	jE = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	bE = jE
	ag = fI
	goto am
an:
	if bE&65280 == 0 {
		bG = ag
		goto P
	}
	if bE&255 != 10 {
		aN = ag
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	jF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if jF != 1 {
		aN = ag
		goto q
	}
	cP = bF + 8
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+16)))
	if jG == 7 {
		goto db
	}
dc:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+17)))
	if jI == 0 {
		bG = cP
		goto P
	}
	aN = cP
q:
	fJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	jJ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = jJ + 1
	bG = aN
P:
	km = *(*int64)(unsafe.Add(a, uint32(bG)))
	jK = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jK
	*(*int64)(unsafe.Add(a, uint32(j))) = km
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cQ
	aO = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aO
	if aO == 0 {
		cR = cQ
		goto Q
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if jL&64 != 0 {
		cR = cQ
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = jM + 1
	jN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cR = jN
Q:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fK = (jO | cR) << 2
	jP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(fK+jP)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jR+fK))) = K * 24
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aM == jS {
		goto dd
	}
de:
	if uint32(aL) <= uint32(aM) {
		goto df
	}
	fR = aL
dg:
	fS = j + 24
	fT = fR
	fU = K + 1
	goto ao
db:
	jH = *(*int32)(unsafe.Add(a, uint32(cP)))
	if jH == l0 {
		aN = ag
		goto q
	}
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	goto de
df:
	cS = aL
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if jT != 0 {
		goto di
	}
dj:
	jY = *(*int32)(unsafe.Add(a, _consts[60]))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j0 = *(*int32)(unsafe.Add(a, _consts[61]))
	A = jZ
	bI = j0
	cU = jY * 12
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cU != 0 {
		goto dl
	}
	if uint32(A) < uint32(aM) {
		cS = A
		goto dh
	}
	fR = A
	goto dg
di:
	jU = *(*int32)(unsafe.Add(a, _consts[60]))
	jV = *(*int32)(unsafe.Add(a, _consts[61]))
	bH = jV
	cT = jU * 12
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT == 0 {
		goto dj
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if jW != c {
		goto R
	}
	fL = bH + 4
	jX = *(*int32)(unsafe.Add(a, uint32(fL)))
	if jX != cS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = K
R:
	fM = 12
	bH = bH + fM
	cT = cT - fM
	goto dm
dl:
	j1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if c == j1 {
		goto dn
	}
	fP = A
do:
	fQ = 12
	A = fP
	bI = bI + fQ
	cU = cU - fQ
	goto dk
dn:
	cV = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if uint32(cV) < uint32(A) {
		goto dp
	}
	fN = A
dq:
	if uint32(cV) < uint32(cS+1) {
		goto dr
	}
	fO = fN
ds:
	fP = fO
	goto do
dp:
	fN = cV
	goto dq
dr:
	fO = A
	goto ds
as:
	j4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if j4 == l0 {
		aP = B
		goto d
	}
	goto u
	goto u
}
func Fn4848(m *base.Module, l0 int32, l1 int32) {
	ac := m.StepsLeft
	a := m.M
	var bE, dj, o, e, f, g, h, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, u, G, v, H, I, J, K, L, ad int32
	var N, ae, O, af, ag, w, ah, ai, bj, bV, bW, aj, p, q, ak, n int32
	var r, al, d, am, P, an, ao, i, dk, bX, dl, j, b, dm, k, dn int32
	var l, do, bY, x, ap, aq, dp, dq, dr, ds, bZ, ar, as, dt, du, dv int32
	var dw, b0, at, au, dx, dy, dz, dA, b1, av, aw, ax, ay, az, aA, dB int32
	var dC, dD, dE, b2, aB, aC, dF, dG, dH, dI, b3, aD, aE, dJ, dK, dL int32
	var dM, b4, aF, aG, dN, dO, dP, dQ, b5, aH, dR, dS, dT, dU, b6, aI int32
	var dV, dW, dX, dY, b7, aJ, dZ, d0, d1, d2, b8, aK, d3, d4, d5, d6 int32
	var b9, aL, d7, d8, d9, ea, ca, aM, eb, ec, ed, ee, cb, aN, ef, eg int32
	var eh, ei, cc, aO, ej, ek, el, em, cd, aP, en, eo, ep, eq, ce, aQ int32
	var er, es, et, eu, cf, aR, ev, ew, ex, ey, cg, aS, ez, eA, eB, eC int32
	var ch, aT, eD, eE, eF, eG, ci, aU, eH, eI, eJ, eK, cj, aV, eL, eM int32
	var eN, eO, ck, aW, eP, eQ, eR, eS, cl, aX, eT, eU, eV, eW, cm, aY int32
	var eX, eY, eZ, e0, cn, aZ, e1, e2, e3, e4, co, a0, e5, e6, e7, e8 int32
	var cp, a1, e9, fa, fb, fc, cq, a2, fd, fe, ff, fg, cr, a3, fh, fi int32
	var fj, fk, cs, a4, fl, fm, fn, fo, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, s, c, a5, y, Q, cW, z, bk, bl, cX, bm int32
	var bn, bo, bp, A, bq, br, cY, a6, a7, bs, t, cZ, c0, a8, bt, a9 int32
	var c1, bu, c2, ba, c3, R, B, bb, bv, bc, bw, bx, c4, c5, by, bz int32
	var c6, bd, c7, bA, S, bB, c8, be, c9, da, db, dc, T, dd, de, C int32
	var bf, D, df, dg, bC, bg, dh, U, bD, V, W, X, bh, E, F, Y int32
	var Z, aa, ab, bi, di int32
	bE = 0
	dj = m.G0
	o = dj - 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = e + 3072
	g = e + 2048
	h = e + 1024
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = bP
	G = bR
	v = bQ
	H = bU
	I = bJ
	J = bI
	K = bK
	L = bL
	ad = bO
	N = bT
	ae = bF
	O = bS
	af = bG
	ag = bH
	w = bE
	ah = bM
	ai = bN
	bj = bE
	for {
		ac--
		if ac < 0 {
			ac = base.StepsOut(m, ac)
		}
		if uint32(bj) <= 7 {
			bV = l0 + w
			bW = *(*int32)(unsafe.Add(a, uint32(bV)))
			aj = G ^ I
			p = 16
			q = 16711680
			ak = u ^ L
			n = 8
			r = 65280
			al = ae ^ ai
			d = 255
			am = N ^ ag
			P = 24
			an = aj<<(uint(p)%32)&q | (ak<<(uint(n)%32)&r | al&d) | am<<(uint(P)%32)
			ao = bW + an
			i = 2
			dk = *(*int32)(unsafe.Add(a, uint32(e+ao&d<<(uint(i)%32))))
			bX = 4
			dl = *(*int32)(unsafe.Add(a, uint32(bV+bX)))
			j = 6
			b = 1020
			dm = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ao)>>(uint(j)%32))&b)))
			k = 14
			dn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ao)>>(uint(k)%32))&b)))
			l = 22
			do = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ao)>>(uint(l)%32))&b)))
			bY = dk ^ dl ^ dm ^ dn ^ do
			x = -16777216
			ap = am<<(uint(p)%32)&x | (aj<<(uint(n)%32)&q | (ak&r | int32(uint32(al)>>(uint(n)%32))&d))
			aq = bY + ap
			dp = *(*int32)(unsafe.Add(a, uint32(e+aq&d<<(uint(i)%32))))
			dq = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aq)>>(uint(j)%32))&b)))
			dr = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aq)>>(uint(k)%32))&b)))
			ds = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aq)>>(uint(l)%32))&b)))
			bZ = dp ^ dq ^ dr ^ ds ^ bW
			ar = am<<(uint(n)%32)&x | (aj&q | (int32(uint32(ak)>>(uint(n)%32))&r | int32(uint32(al)>>(uint(p)%32))&d))
			as = bZ + ar
			dt = *(*int32)(unsafe.Add(a, uint32(e+as&d<<(uint(i)%32))))
			du = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(as)>>(uint(j)%32))&b)))
			dv = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(as)>>(uint(k)%32))&b)))
			dw = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(as)>>(uint(l)%32))&b)))
			b0 = dt ^ du ^ dv ^ dw ^ bY
			at = am&x | (int32(uint32(aj)>>(uint(n)%32))&q | (int32(uint32(ak)>>(uint(p)%32))&r | int32(uint32(al)>>(uint(P)%32))))
			au = b0 + at
			dx = *(*int32)(unsafe.Add(a, uint32(e+au&d<<(uint(i)%32))))
			dy = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(au)>>(uint(j)%32))&b)))
			dz = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(au)>>(uint(k)%32))&b)))
			dA = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(au)>>(uint(l)%32))&b)))
			b1 = dx ^ dy ^ dz ^ dA ^ bZ
			av = J ^ O
			aw = v ^ K
			ax = ad ^ ah
			ay = H ^ af
			az = av<<(uint(p)%32)&q | (aw<<(uint(n)%32)&r | ax&d) | ay<<(uint(P)%32)
			aA = b1 + az
			dB = *(*int32)(unsafe.Add(a, uint32(e+aA&d<<(uint(i)%32))))
			dC = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aA)>>(uint(j)%32))&b)))
			dD = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aA)>>(uint(k)%32))&b)))
			dE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aA)>>(uint(l)%32))&b)))
			b2 = dB ^ dC ^ dD ^ dE ^ b0
			aB = ay<<(uint(p)%32)&x | (av<<(uint(n)%32)&q | (aw&r | int32(uint32(ax)>>(uint(n)%32))&d))
			aC = b2 + aB
			dF = *(*int32)(unsafe.Add(a, uint32(e+aC&d<<(uint(i)%32))))
			dG = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aC)>>(uint(j)%32))&b)))
			dH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aC)>>(uint(k)%32))&b)))
			dI = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aC)>>(uint(l)%32))&b)))
			b3 = dF ^ dG ^ dH ^ dI ^ b1
			aD = ay<<(uint(n)%32)&x | (av&q | (int32(uint32(aw)>>(uint(n)%32))&r | int32(uint32(ax)>>(uint(p)%32))&d))
			aE = b3 + aD
			dJ = *(*int32)(unsafe.Add(a, uint32(e+aE&d<<(uint(i)%32))))
			dK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aE)>>(uint(j)%32))&b)))
			dL = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aE)>>(uint(k)%32))&b)))
			dM = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aE)>>(uint(l)%32))&b)))
			b4 = dJ ^ dK ^ dL ^ dM ^ b2
			aF = ay&x | (int32(uint32(av)>>(uint(n)%32))&q | (int32(uint32(aw)>>(uint(p)%32))&r | int32(uint32(ax)>>(uint(P)%32))))
			aG = b4 + aF
			dN = *(*int32)(unsafe.Add(a, uint32(e+aG&d<<(uint(i)%32))))
			dO = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aG)>>(uint(j)%32))&b)))
			dP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aG)>>(uint(k)%32))&b)))
			dQ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aG)>>(uint(l)%32))&b)))
			b5 = dN ^ dO ^ dP ^ dQ ^ b3
			aH = b5 + an
			dR = *(*int32)(unsafe.Add(a, uint32(e+aH&d<<(uint(i)%32))))
			dS = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>(uint(j)%32))&b)))
			dT = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aH)>>(uint(k)%32))&b)))
			dU = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aH)>>(uint(l)%32))&b)))
			b6 = dR ^ dS ^ dT ^ dU ^ b4
			aI = b6 + ap
			dV = *(*int32)(unsafe.Add(a, uint32(e+aI&d<<(uint(i)%32))))
			dW = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aI)>>(uint(j)%32))&b)))
			dX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aI)>>(uint(k)%32))&b)))
			dY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aI)>>(uint(l)%32))&b)))
			b7 = dV ^ dW ^ dX ^ dY ^ b5
			aJ = b7 + ar
			dZ = *(*int32)(unsafe.Add(a, uint32(e+aJ&d<<(uint(i)%32))))
			d0 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b)))
			d1 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b)))
			d2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b)))
			b8 = dZ ^ d0 ^ d1 ^ d2 ^ b6
			aK = b8 + at
			d3 = *(*int32)(unsafe.Add(a, uint32(e+aK&d<<(uint(i)%32))))
			d4 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aK)>>(uint(j)%32))&b)))
			d5 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aK)>>(uint(k)%32))&b)))
			d6 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aK)>>(uint(l)%32))&b)))
			b9 = d3 ^ d4 ^ d5 ^ d6 ^ b7
			aL = b9 + az
			d7 = *(*int32)(unsafe.Add(a, uint32(e+aL&d<<(uint(i)%32))))
			d8 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aL)>>(uint(j)%32))&b)))
			d9 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aL)>>(uint(k)%32))&b)))
			ea = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aL)>>(uint(l)%32))&b)))
			ca = d7 ^ d8 ^ d9 ^ ea ^ b8
			aM = ca + aB
			eb = *(*int32)(unsafe.Add(a, uint32(e+aM&d<<(uint(i)%32))))
			ec = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aM)>>(uint(j)%32))&b)))
			ed = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aM)>>(uint(k)%32))&b)))
			ee = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aM)>>(uint(l)%32))&b)))
			cb = eb ^ ec ^ ed ^ ee ^ b9
			aN = cb + aD
			ef = *(*int32)(unsafe.Add(a, uint32(e+aN&d<<(uint(i)%32))))
			eg = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aN)>>(uint(j)%32))&b)))
			eh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aN)>>(uint(k)%32))&b)))
			ei = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aN)>>(uint(l)%32))&b)))
			cc = ef ^ eg ^ eh ^ ei ^ ca
			aO = cc + aF
			ej = *(*int32)(unsafe.Add(a, uint32(e+aO&d<<(uint(i)%32))))
			ek = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aO)>>(uint(j)%32))&b)))
			el = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aO)>>(uint(k)%32))&b)))
			em = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aO)>>(uint(l)%32))&b)))
			cd = ej ^ ek ^ el ^ em ^ cb
			aP = cd + an
			en = *(*int32)(unsafe.Add(a, uint32(e+aP&d<<(uint(i)%32))))
			eo = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aP)>>(uint(j)%32))&b)))
			ep = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aP)>>(uint(k)%32))&b)))
			eq = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aP)>>(uint(l)%32))&b)))
			ce = en ^ eo ^ ep ^ eq ^ cc
			aQ = ce + ap
			er = *(*int32)(unsafe.Add(a, uint32(e+aQ&d<<(uint(i)%32))))
			es = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b)))
			et = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b)))
			eu = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b)))
			cf = er ^ es ^ et ^ eu ^ cd
			aR = cf + ar
			ev = *(*int32)(unsafe.Add(a, uint32(e+aR&d<<(uint(i)%32))))
			ew = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aR)>>(uint(j)%32))&b)))
			ex = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aR)>>(uint(k)%32))&b)))
			ey = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aR)>>(uint(l)%32))&b)))
			cg = ev ^ ew ^ ex ^ ey ^ ce
			aS = cg + at
			ez = *(*int32)(unsafe.Add(a, uint32(e+aS&d<<(uint(i)%32))))
			eA = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aS)>>(uint(j)%32))&b)))
			eB = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aS)>>(uint(k)%32))&b)))
			eC = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aS)>>(uint(l)%32))&b)))
			ch = ez ^ eA ^ eB ^ eC ^ cf
			aT = ch + az
			eD = *(*int32)(unsafe.Add(a, uint32(e+aT&d<<(uint(i)%32))))
			eE = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aT)>>(uint(j)%32))&b)))
			eF = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aT)>>(uint(k)%32))&b)))
			eG = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aT)>>(uint(l)%32))&b)))
			ci = eD ^ eE ^ eF ^ eG ^ cg
			aU = ci + aB
			eH = *(*int32)(unsafe.Add(a, uint32(e+aU&d<<(uint(i)%32))))
			eI = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aU)>>(uint(j)%32))&b)))
			eJ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>(uint(k)%32))&b)))
			eK = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aU)>>(uint(l)%32))&b)))
			cj = eH ^ eI ^ eJ ^ eK ^ ch
			aV = cj + aD
			eL = *(*int32)(unsafe.Add(a, uint32(e+aV&d<<(uint(i)%32))))
			eM = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aV)>>(uint(j)%32))&b)))
			eN = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aV)>>(uint(k)%32))&b)))
			eO = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aV)>>(uint(l)%32))&b)))
			ck = eL ^ eM ^ eN ^ eO ^ ci
			aW = ck + aF
			eP = *(*int32)(unsafe.Add(a, uint32(e+aW&d<<(uint(i)%32))))
			eQ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aW)>>(uint(j)%32))&b)))
			eR = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aW)>>(uint(k)%32))&b)))
			eS = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aW)>>(uint(l)%32))&b)))
			cl = eP ^ eQ ^ eR ^ eS ^ cj
			aX = cl + aF
			eT = *(*int32)(unsafe.Add(a, uint32(e+aX&d<<(uint(i)%32))))
			eU = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aX)>>(uint(j)%32))&b)))
			eV = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aX)>>(uint(k)%32))&b)))
			eW = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aX)>>(uint(l)%32))&b)))
			cm = eT ^ eU ^ eV ^ eW ^ ck
			aY = cm + aD
			eX = *(*int32)(unsafe.Add(a, uint32(e+aY&d<<(uint(i)%32))))
			eY = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aY)>>(uint(j)%32))&b)))
			eZ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aY)>>(uint(k)%32))&b)))
			e0 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aY)>>(uint(l)%32))&b)))
			cn = eX ^ eY ^ eZ ^ e0 ^ cl
			aZ = cn + aB
			e1 = *(*int32)(unsafe.Add(a, uint32(e+aZ&d<<(uint(i)%32))))
			e2 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aZ)>>(uint(j)%32))&b)))
			e3 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aZ)>>(uint(k)%32))&b)))
			e4 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aZ)>>(uint(l)%32))&b)))
			co = e1 ^ e2 ^ e3 ^ e4 ^ cm
			a0 = co + az
			e5 = *(*int32)(unsafe.Add(a, uint32(e+a0&d<<(uint(i)%32))))
			e6 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a0)>>(uint(j)%32))&b)))
			e7 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a0)>>(uint(k)%32))&b)))
			e8 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a0)>>(uint(l)%32))&b)))
			cp = e5 ^ e6 ^ e7 ^ e8 ^ cn
			a1 = cp + at
			e9 = *(*int32)(unsafe.Add(a, uint32(e+a1&d<<(uint(i)%32))))
			fa = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a1)>>(uint(j)%32))&b)))
			fb = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a1)>>(uint(k)%32))&b)))
			fc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a1)>>(uint(l)%32))&b)))
			cq = e9 ^ fa ^ fb ^ fc ^ co
			a2 = cq + ar
			fd = *(*int32)(unsafe.Add(a, uint32(e+a2&d<<(uint(i)%32))))
			fe = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a2)>>(uint(j)%32))&b)))
			ff = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a2)>>(uint(k)%32))&b)))
			fg = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a2)>>(uint(l)%32))&b)))
			cr = fd ^ fe ^ ff ^ fg ^ cp
			a3 = cr + ap
			fh = *(*int32)(unsafe.Add(a, uint32(e+a3&d<<(uint(i)%32))))
			fi = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a3)>>(uint(j)%32))&b)))
			fj = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a3)>>(uint(k)%32))&b)))
			fk = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a3)>>(uint(l)%32))&b)))
			cs = fh ^ fi ^ fj ^ fk ^ cq
			a4 = cs + an
			fl = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a4)>>(uint(l)%32))&b)))
			fm = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a4)>>(uint(k)%32))&b)))
			fn = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a4)>>(uint(j)%32))&b)))
			fo = *(*int32)(unsafe.Add(a, uint32(e+a4&d<<(uint(i)%32))))
			ct = o + w
			*(*int32)(unsafe.Add(a, uint32(ct))) = cs
			*(*int32)(unsafe.Add(a, uint32(ct+bX))) = fl ^ (fm ^ (fo ^ fn)) ^ cr
			if w != P {
				cu = v ^ ad
				cv = u ^ ae
				if w != 8 {
					cy = G
					cz = N
					cA = O
					cB = cu
					cC = v
					cD = u
					cE = H
					cF = cv
				} else {
					cw = -16711936
					cx = 16711935
					cy = G ^ cx
					cz = N ^ 16776960
					cA = O ^ cx
					cB = cu ^ -16711681
					cC = v ^ cw
					cD = u ^ cw
					cE = H ^ -16776961
					cF = cv ^ 255
				}
				cG = cy
				cH = cz
				cI = cA
				cJ = cB
				cK = L ^ ai
				cL = K ^ ah
				cM = af
				cN = ag
				cO = cC
				cP = cF
				cQ = cD
				cR = cE
				cS = J ^ K
				cT = I ^ L
				cU = J
				cV = I
			} else {
				cG = u
				cH = G
				cI = v
				cJ = H
				cK = I
				cL = J
				cM = K
				cN = L
				cO = ad
				cP = N
				cQ = ae
				cR = O
				cS = af
				cT = ag
				cU = ah
				cV = ai
			}
			u = cG
			G = cH
			v = cI
			H = cJ
			I = cK
			J = cL
			K = cM
			L = cN
			ad = cO
			N = cP
			ae = cQ
			O = cR
			af = cS
			ag = cT
			w = w + 8
			ah = cU
			ai = cV
			bj = bj + 2
			continue
		}
		break
		break
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+28))
	c = 16
	a5 = int32(uint32(s) >> (uint(c) % 32))
	y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = int32(uint32(Q) >> (uint(c) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = z << (uint(c) % 32)
	bl = cW | bk
	cX = y ^ (bl ^ bL)
	bm = int32(uint32(z) >> (uint(c) % 32))
	bn = (a5^(cX^bm^z^Q))<<(uint(c)%32) ^ bO
	bo = s ^ bM
	bp = bn ^ int32(uint32(bo)>>(uint(c)%32))
	A = 65535
	bq = y ^ bN
	br = int32(uint32(bq)>>(uint(c)%32)) ^ bF
	cY = bo << (uint(c) % 32)
	a6 = br ^ cY
	a7 = int32(uint32(a6) >> (uint(c) % 32))
	bs = br << (uint(c) % 32)
	t = -65536
	cZ = a6 & t
	c0 = a7 | bs ^ cZ
	a8 = int32(uint32(y) >> (uint(c) % 32))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = bt << (uint(c) % 32)
	c1 = Q << (uint(c) % 32)
	bu = Q & A
	c2 = a9 ^ (c1 ^ (bu ^ (bK ^ z&A ^ bl ^ y)))
	ba = int32(uint32(bt) >> (uint(c) % 32))
	c3 = (a8^(c2^ba)^a5^s)<<(uint(c)%32) ^ bP
	R = y << (uint(c) % 32)
	B = c3 ^ int32(uint32(R^(a9^cX)^s)>>(uint(c)%32))
	bb = int32(uint32(c3) >> (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = bv << (uint(c) % 32)
	bw = z & t
	bx = int32(uint32(bv) >> (uint(c) % 32))
	c4 = bc ^ (bw ^ (s&t ^ bI ^ bk ^ bm) ^ bu ^ bt ^ ba) ^ bx
	c5 = a5 ^ a8
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = int32(uint32(by) >> (uint(c) % 32))
	c6 = (c4^(c5^bz))<<(uint(c)%32) ^ bR
	bd = int32(uint32(c6) >> (uint(c) % 32))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bA = c7 << (uint(c) % 32)
	S = s << (uint(c) % 32)
	bB = by << (uint(c) % 32)
	c8 = int32(uint32(bA^(S^(R^(c4^bB))))>>(uint(c)%32)) ^ bS
	be = c8 << (uint(c) % 32)
	c9 = int32(uint32(c7) >> (uint(c) % 32))
	da = c9 ^ (bG ^ (bw | s&A) ^ a8 ^ bk ^ bu ^ c1 ^ ba ^ bc ^ by ^ bz ^ bA)
	db = (da^a5)<<(uint(c)%32) ^ bT
	dc = y ^ bH ^ z ^ cW ^ a9 ^ bv ^ bx
	T = db ^ int32(uint32(R^(dc^bB^bA)^S)>>(uint(c)%32))
	dd = bl ^ Q&t ^ bJ ^ bw ^ bm ^ a9 ^ ba
	de = (dd^(s^c5^bx))<<(uint(c)%32) ^ bQ
	C = de ^ int32(uint32(R^(bc^c2)^S)>>(uint(c)%32))
	bf = C << (uint(c) % 32)
	D = T << (uint(c) % 32)
	df = (dc ^ bz ^ c9 ^ a8) << (uint(c) % 32)
	dg = S ^ da
	bC = bq&t ^ bq<<(uint(c)%32) | int32(uint32(dg)>>(uint(c)%32)) ^ bU
	bg = df ^ (cY ^ (dg^bo)&t) ^ bC
	dh = bg & t
	U = int32(uint32(bg) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp&A ^ c0 ^ B ^ bb ^ bd ^ be ^ T ^ bf ^ D ^ dh ^ U
	bD = bC & A
	V = B << (uint(c) % 32)
	W = c6 ^ int32(uint32(R^(dd^bc)^S^bB)>>(uint(c)%32))
	X = int32(uint32(bn) >> (uint(c) % 32))
	bh = bn & t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD ^ (V ^ (W ^ (X ^ (bh ^ c0) ^ bb ^ B ^ bd) ^ be) ^ bf ^ D) ^ U
	E = bC << (uint(c) % 32)
	F = int32(uint32(db) >> (uint(c) % 32))
	Y = df ^ c8
	Z = int32(uint32(Y) >> (uint(c) % 32))
	aa = W << (uint(c) % 32)
	ab = int32(uint32(de) >> (uint(c) % 32))
	bi = bp << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E ^ (F ^ (Z ^ (aa ^ (ab ^ (bi ^ (X ^ (br&A | bs) ^ bh) ^ V) ^ C)) ^ T) ^ bD) ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi | a7 ^ bp ^ bb ^ B ^ Y ^ ab ^ C ^ aa ^ Z ^ F ^ bf ^ D ^ E
	di = bs ^ cZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = X ^ (di | a7) ^ bh ^ Y ^ V ^ ab ^ aa ^ Z ^ F ^ E ^ bD ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6 ^ a7 ^ X ^ bi ^ W ^ Y ^ V ^ ab ^ C ^ aa ^ Z ^ F ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B ^ a6 ^ bb ^ W ^ bd ^ be ^ Y ^ C ^ Z ^ F ^ T ^ bf ^ D ^ E ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi ^ di | X ^ bh ^ B ^ bd ^ W ^ be ^ V ^ ab ^ C ^ aa ^ F ^ T ^ D ^ E ^ U ^ dh
	m.StepsLeft = ac
	return
}
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bM, c, e, bN, v, av, w, bO, x, bP, aw, bQ, ax, ay, az, bR int32
	var y, aA, z, bS, A, bT, aB, bU, aC, aD, aE, bV, B, aF, C, bW int32
	var D, bX, aG, bY, aH, aI, aJ, aK, bZ, b0, b1, aL, E, aM, p, F int32
	var aN, aO, b2, G, b3, b4, q, aP, H, aQ, aR, b5, I, r, J, aS int32
	var K, b6, L, b7, aT, b8, aU, aV, aW, b9, ca, N, cb, O, cc, P int32
	var cd, ce, Q, aX, cf, cg, aY, ch, ci, cj, aZ, k, l, ck, a0, a1 int32
	var R, S, a2, a3, cl, cm, a4, s, a5, t, a6, T, U, V, n, a7 int32
	var cn, co, h, a8, a9, W, ba, X, cp, Y, cq, bb, cr, bc, bd, be int32
	var cs, bf, Z, aa, bg, g, f, o, bh, ct, cu, cv, cw, cx, cy, cz int32
	var cA, i, bi, j, cB, bj, ab, cC, bk, ac, cD, bl, ad, cE, bm, ae int32
	var cF, bn, af, cG, bo, bp, cH, ag, bq, cI, br, bs, u, cJ, ah, cK int32
	var cL, bt, cM, ai, cN, bu, aj, bv, ak, cO, al, cP, bw, cQ, bx, by int32
	var bz, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bA, c0, c1, c2, am, c3 int32
	var an, c4, ao, c5, c6, ap, bB, c7, c8, aq, c9, bC, da, ar, db, dc int32
	var bD, dd, bE, de, df, dg, bF, as, bG, at, dh, au, di, bH, dj, bI int32
	var bJ, bK, dk, d int32
	var bL float64
	bM = m.G0
	c = bM - 32
	m.G0 = c
	e = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bN - 1 {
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
		goto f
	case 7:
		goto u
	default:
	case 9:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 8
	bF = -1
	if l2&512 == 0 {
		d = bF
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as == 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = bG + 4
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(dh) {
		bI = bG
		bJ = as
		bK = at
		goto x
	}
	au = at
y:
	m.StepsLeft = b - 1
	Fn4634(m, l0, au)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = dj
	bJ = bH
	bK = au
x:
	*(*int32)(unsafe.Add(a, uint32(bI+bJ)+16)) = 1819047278
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = bK
	d = bF
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
v:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	e = dg + 8
	goto e
f:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if bC&65280 != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	ar = Fn4986(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if dc == 0 {
		d = ar
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dd - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		d = ar
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, de)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	d = ar
	goto b
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	if k != l {
		goto B
	}
	V = k
	n = aZ
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+19)))
	if cn&64 != 0 {
		goto D
	}
	h = 0
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8&128 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 | 128
	bf = V + 40
	Z = 8476587
	aa = 13
	bg = 0
	g = 5381
	f = bg
	o = bg
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = aa + o
	if 8 <= uint32(bh) {
		goto H
	}
	j = Z - o
	switch bh - 1 {
	case 0:
		goto I
	case 1:
		bn = g
		af = j
		goto g
	case 2:
		goto J
	case 3:
		bl = g
		ad = j
		goto h
	case 4:
		goto K
	case 5:
		bj = g
		ab = j
		goto i
	case 6:
		goto L
	default:
		ag = g
	}
M:
	bq = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	br = bq + (cI|ag)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == -1 {
		goto O
	}
	u = bs + bq
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cJ != ag|-2147483648 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ah == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cK != aa {
		goto c
	}
	m.StepsLeft = b - 1
	cL = Fn6131(m, ah+16, Z, aa)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		bt = u
		goto j
	}
c:
	br = u + 12
	goto N
t:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	ch = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	ci = Fn4983(m, l0, aY+16, ch, l2, l3)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d = ci
	goto b
s:
	bL = *(*float64)(unsafe.Add(a, uint32(e)))
	if uint64(base.I64_reinterpret_f64(bL)&9223372036854775807) <= 9218868437227405311 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 7
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto Q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cb + 1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(cc) {
		Q = O
		aX = N
		goto R
	}
	P = O
S:
	m.StepsLeft = b - 1
	Fn4634(m, l0, P)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aX = ce
R:
	cf = 48
	*(*uint8)(unsafe.Add(a, uint32(Q+aX+15))) = uint8(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = Q
	d = 0
	goto b
r:
	aL = c + 31
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E < 0 {
		goto T
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(b4)
	q = E
	aP = aL
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = aP - 1
	aQ = 10
	aR = base.I32_div_u_s(q, aQ)
	b5 = q - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(b5)
	if 9 < uint32(q) {
		q = aR
		aP = H
		goto U
	}
	I = H
V:
	r = aL - I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto W
	}
	L = r
X:
	m.StepsLeft = b - 1
	Fn4634(m, l0, L)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = aT
	aV = b8
	aW = L
Y:
	if r != 0 {
		goto Z
	}
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = aW
	d = 0
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aF + 5
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bW) {
		aH = aF
		aI = B
		aJ = C
		goto ac
	}
	D = C
ad:
	m.StepsLeft = b - 1
	Fn4634(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = bY
	aI = aG
	aJ = D
ac:
	aK = aH + aI
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	*(*uint8)(unsafe.Add(a, uint32(aK)+20)) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = aJ
	d = 0
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aA + 4
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(bS) {
		aC = y
		aD = z
		aE = aA
		goto af
	}
	A = z
ag:
	m.StepsLeft = b - 1
	Fn4634(m, l0, A)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = A
	aE = bU
af:
	*(*int32)(unsafe.Add(a, uint32(aC+aE)+16)) = 1702195828
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = aD
	d = 0
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto ah
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = av + 4
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(bO) {
		ax = v
		ay = w
		az = av
		goto ai
	}
	x = w
aj:
	m.StepsLeft = b - 1
	Fn4634(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = x
	az = bQ
ai:
	*(*int32)(unsafe.Add(a, uint32(ax+az)+16)) = 1819047278
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ay
	d = 0
	goto b
ah:
	x = 4
	goto aj
a:
	m.StepsLeft = b
	return 0
ae:
	A = 4
	goto ag
ab:
	D = 5
	goto ad
T:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aM)
	p = aM - E
	F = c + 30
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 10
	aO = base.I32_div_u_s(p, aN)
	b2 = p - aO*aN | 48
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b2)
	G = F - 1
	if 9 < uint32(p) {
		p = aO
		F = G
		goto ak
	}
	b3 = 45
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(b3)
	I = G
	goto V
W:
	aS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aS + r
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(b6) {
		aU = J
		aV = aS
		aW = K
		goto Y
	}
	L = K
	goto X
Z:
	base.MemoryCopy(m, aU+aV+16, I, r)
	goto aa
P:
	m.StepsLeft = b - 1
	Fn4984(m, l0, bL, l2)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = 0
	goto b
Q:
	P = 1
	goto S
al:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+19)))
	if c1&16 == 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+304))
	if c2 != 0 {
		e = T + 48
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 11
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = c3 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(c4) {
		ap = an
		bB = am
		goto an
	}
	ao = an
ao:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = ao
	bB = c6
an:
	c7 = 48
	*(*uint8)(unsafe.Add(a, uint32(ap+bB+15))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = ap
	d = -1
	goto b
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if ck&1 != 0 {
		goto ap
	}
	a4 = k
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	a5 = base.B2i32(s == l)
	if s == l {
		t = a5
		goto d
	}
	if s != 0 {
		a4 = s
		goto aq
	}
	t = a5
d:
	a6 = t
ar:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if a6 == 0 {
		goto al
	}
	V = U
	n = T
	goto C
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if a0 == 0 {
		goto as
	}
	a1 = a0 + 1
	R = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = a1 - 1
	a2 = 0
	a3 = base.B2i32(S != a2)
	if S == a2 {
		t = a3
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+284))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+R)))
	if cm != l {
		a1 = S
		R = R + 4
		goto at
	}
	t = a3
	goto d
as:
	a6 = 0
	goto ar
D:
	co = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	h = n + co<<4 + 44
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	a9 = -1
	if l2&512 == 0 {
		d = a9
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto au
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = ba + 4
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(cp) {
		bc = ba
		bd = W
		be = X
		goto av
	}
	Y = X
aw:
	m.StepsLeft = b - 1
	Fn4634(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cr = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = cr
	bd = bb
	be = Y
av:
	*(*int32)(unsafe.Add(a, uint32(bc+bd)+16)) = 1819047278
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = be
	d = a9
	goto b
au:
	Y = 4
	goto aw
ax:
	cM = *(*int32)(unsafe.Add(a, uint32(bt)))
	ai = 0
	m.StepsLeft = b - 1
	Fn4111(m, cM, n, V, c, ai, ai, ai)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu == 0 {
		goto ay
	}
	if bu != 8 {
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT != n {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cU & -129
	m.StepsLeft = b - 1
	cV = Fn4986(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bA = cV
az:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d = bA
	goto b
H:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[110]))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))))
	i = 33
	bi = 8
	g = ct + (cu+(cv+(cw+(cx+(cy+(cz+(cA+g*i)*i)*i)*i)*i)*i)*i)*i
	f = f + bi
	o = o - bi
	goto G
l:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	ag = cH + bo*33
	goto M
g:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bo = cG + bn*33
	bp = af + 1
	goto l
m:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bn = cF + bm*33
	af = ae + 1
	goto g
h:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bm = cE + bl*33
	ae = ad + 1
	goto m
n:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bl = cD + bk*33
	ad = ac + 1
	goto h
i:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bk = cC + bj*33
	ac = ab + 1
	goto n
L:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))))
	bj = cB + g*33
	ab = Z - o + 1
	goto i
I:
	bo = g
	bp = j
	goto l
J:
	bm = g
	ae = j
	goto m
K:
	bk = g
	ac = j
	goto n
j:
	goto ax
O:
	bt = 0
	goto j
ay:
	if l2&512 != 0 {
		goto aA
	}
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cS & -129
	d = -1
	goto b
aA:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto aC
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bv + 4
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cO) {
		bx = aj
		by = ak
		bz = bv
		goto aD
	}
	al = ak
aE:
	m.StepsLeft = b - 1
	Fn4634(m, l0, al)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = bw
	by = al
	bz = cQ
aD:
	*(*int32)(unsafe.Add(a, uint32(bx+bz)+16)) = 1819047278
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = by
	goto aB
aC:
	al = 4
	goto aE
k:
	m.StepsLeft = b - 1
	cX = Fn4985(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ & -129
	bA = cX
	goto az
am:
	ao = 1
	goto ao
z:
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = da + 1
	goto A
w:
	au = 4
	goto y
}
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, dO, g, dP, j, cm, dQ, cn, dR, X, aR, Y, aS, co, cp, dS int32
	var cq, cr, dT, cs, Z, aa, ab, aT, ct, aU, dU, dV, dW, cu, aV, l int32
	var dX, cv, dY, dZ, aW, d0, d1, aX, aY, cw, aZ, d2, a0, d3, cx, d4 int32
	var cy, cz, cA, d5, a1, d6, a2, d7, a3, d8, d9, a4, cB, ea, eb, ec int32
	var a5, cC, a6, a7, G, ed, ee, ac, cD, ef, eg, eh, cE, ei, a8, ej int32
	var a9, ek, ba, el, em, bb, cF, en, eo, ep, eq, cG, er, es, et, bc int32
	var eu, bd, cH, be, ev, bf, ew, cI, ex, cJ, cK, cL, ey, ez, bg, eA int32
	var bh, eB, cM, cN, eC, bi, eD, eE, bj, eF, bk, eG, bl, eH, eI, bm int32
	var cO, eJ, eK, bn, eL, eM, cP, bo, eN, eO, eP, eQ, eR, cQ, cR, ad int32
	var cS, ae, eS, eT, eU, u, v, w, bp, af, bq, cT, cU, A, ag, br int32
	var bs, cV, bt, eV, bu, eW, cW, eX, cX, cY, cZ, eY, ah, eZ, e0, c0 int32
	var c1, c2, H, ai, aj, ak, bv, c3, e1, bw, e2, bx, c4, by, c5, e3 int32
	var bz, e4, Q, al, am, e5, e6, an, bA, bB, R, e7, e8, ao, e9, fa int32
	var fb, c, B, k, o, x, t, I, f, q, e, C, c6, J, S, y int32
	var D, bC, E, K, fc, c7, c8, c9, fd, fe, T, z, L, p, N, ff int32
	var da, bD, fg, bE, fh, bF, fi, fj, bG, db, fk, fl, fm, fn, fo, fp int32
	var fq, fr, ap, fs, ft, fu, fv, fw, fx, fy, fz, fA, dc, fB, fC, dd int32
	var fD, aq, bH, fE, bI, fF, bJ, fG, fH, bK, de, fI, fJ, fK, fL, fM int32
	var fN, fO, bL, fP, bM, df, bN, fQ, bO, fR, dg, fS, dh, di, dj, fT int32
	var bP, fU, bQ, fV, bR, fW, fX, bS, dk, fY, fZ, f0, f1, bT, f2, bU int32
	var f3, bV, f4, f5, bW, dl, f6, f7, dm, ar, bX, dn, do, f8, bY, f9 int32
	var ga, as, dp, bZ, dq, dr, gb, b0, at, b1, ds, b2, gc, b3, gd, dt int32
	var ge, du, dv, dw, gf, b4, gg, b5, gh, b6, gi, gj, b7, dx, gk, dy int32
	var dz, gl, au, b8, gm, b9, gn, dA, ca, dB, gp, gq, cb, dC, dD, gr int32
	var gs, gt, dE, gu, gv, dF, gw, gx, dG, gy, gz, gA, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, r, U int32
	var F, cc, n, aN, s, cd, ce, dH, dI, gB, aO, gC, gD, dJ, dK, gE int32
	var gF, O, dL, gG, cf, gH, dM, gI, cg, gJ, V, aP, gK, gL, ch, aQ int32
	var ci, gM, W, gN, gO, dN, cj, ck, cl, gP, P, h, i int32
	d = 0
	dO = m.G0
	g = dO - 48
	m.G0 = g
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if dP == 7 {
		goto C
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if dX != 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(cv)+100))
	if dY != 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if dZ != 86 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(aW)+276))
	if d0 != 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 1073741823 < uint32(d1) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aX&32 != 0 {
		goto D
	}
	if aX&64 == 0 {
		goto E
	}
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a1 == 0 {
		goto G
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = d6 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a2) < uint32(d7) {
		a4 = a2
		cB = a1
		goto H
	}
	a3 = a2
I:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = a3
	cB = d9
H:
	ea = 123
	*(*uint8)(unsafe.Add(a, uint32(a4+cB+15))) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = a4
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ec + 1
	a5 = l2 & 512
	cC = 0
	a6 = cC
	a7 = cC
	G = d
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if a6 < ed {
		goto K
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cM&64 == 0 {
		goto L
	}
M:
	cN = *(*int32)(unsafe.Add(a, uint32(l3)))
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eC < cN {
		goto N
	}
O:
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = cN - bi
	if G&bi != 0 {
		goto P
	}
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj != 0 {
		goto R
	}
	bl = bi
S:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bl)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = bl
	cO = eI
T:
	eJ = 125
	*(*uint8)(unsafe.Add(a, uint32(bm+cO+15))) = uint8(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = bm
	h = 0
	i = g
b:
	m.G0 = i + 48
	m.StepsLeft = b
	return h
d:
	h = -1
	i = P
	goto b
g:
	m.StepsLeft = b - 1
	Fn4478(m, ck)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	h = cj
	i = cl
	goto b
n:
	if c2 == 0 {
		goto U
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx == 0 {
		goto V
	}
	by = 1
	c5 = 123
	e3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	bz = e3 + by
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bz) < uint32(e4) {
		an = bz
		bA = bx
		bB = c5
		R = by
		goto o
	}
	Q = bz
	al = c5
	am = by
h:
	m.StepsLeft = b - 1
	Fn4634(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = Q
	bA = e6
	bB = al
	R = am
o:
	*(*uint8)(unsafe.Add(a, uint32(an+bA+15))) = uint8(bB)
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = an
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = e8 + 1
	ao = 0
	if H == ao {
		r = l0
		U = l2
		F = l3
		cc = ao
		n = ai
		aN = aj
		s = g
		cd = ak
		ce = R
		goto i
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if e9 == 0 {
		r = l0
		U = l2
		F = l3
		cc = ao
		n = ai
		aN = aj
		s = g
		cd = ak
		ce = R
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c = l0
	B = l1
	k = l2
	o = l3
	x = ao
	t = fb
	I = H
	f = ai
	q = aj
	e = g
	C = g + 47
	c6 = d
	J = g + 46
	S = d
	y = ak
	D = R
	bC = fa
	E = l2 & 512
	K = l2 & -33
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == 0 {
		r = c
		U = k
		F = o
		cc = x
		n = f
		aN = q
		s = e
		cd = y
		ce = D
		goto i
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if fc&4 != 0 {
		goto X
	}
	c7 = t + 24
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if fd != 12 {
		T = c9
		z = t
		L = c7
		p = c8
		N = S
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	T = c9
	z = fe
	L = c7
	p = c8
	N = S
p:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ff == 0 {
		av = c
		aw = B
		ax = k
		ay = o
		az = x
		aA = I
		aB = f
		aC = q
		aD = e
		aE = L
		aF = C
		aG = p
		aH = J
		aI = N
		aJ = y
		aK = D
		aL = E
		aM = K
		goto j
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = da
	if D == da {
		goto Y
	}
	if p != 0 {
		goto Z
	}
	if x&1 != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn4987(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4988(m, c, k, o)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT == 0 {
		goto ac
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = f2 + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bU) < uint32(f3) {
		bW = bU
		dl = bT
		goto ad
	}
	bV = bU
ae:
	m.StepsLeft = b - 1
	Fn4634(m, c, bV)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = bV
	dl = f5
ad:
	f6 = 34
	*(*uint8)(unsafe.Add(a, uint32(bW+dl+15))) = uint8(f6)
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = bW
	if T < 0 {
		goto af
	}
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ga)
	as = T
	dp = C
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = dp - 1
	dq = 10
	dr = base.I32_div_u_s(as, dq)
	gb = as - dr*dq | 48
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(gb)
	if 9 < uint32(as) {
		as = dr
		dp = bZ
		goto ag
	}
	b0 = bZ
ah:
	at = C - b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 != 0 {
		goto ai
	}
	b3 = at
aj:
	m.StepsLeft = b - 1
	Fn4634(m, c, b3)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	ge = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	du = b3
	dv = dt
	dw = ge
ak:
	if at != 0 {
		goto al
	}
am:
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = du
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4 == 0 {
		goto an
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = gg + 1
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b5) < uint32(gh) {
		b7 = b5
		dx = b4
		goto ao
	}
	b6 = b5
ap:
	m.StepsLeft = b - 1
	Fn4634(m, c, b6)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6
	dx = gj
ao:
	gk = 34
	*(*uint8)(unsafe.Add(a, uint32(b7+dx+15))) = uint8(gk)
	dy = b7
	dz = z
aq:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = dy
	au = dz
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b8 == 0 {
		dA = au
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = gm + 1
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b9) < uint32(gn) {
		cb = b9
		dC = b8
		dD = au
		goto as
	}
	ca = b9
	dB = au
at:
	m.StepsLeft = b - 1
	Fn4634(m, c, ca)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = ca
	dC = gq
	dD = dB
as:
	gr = 58
	*(*uint8)(unsafe.Add(a, uint32(cb+dC+15))) = uint8(gr)
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = cb
	m.StepsLeft = b - 1
	Fn4987(m, c, k, 32)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dE = dD
au:
	m.StepsLeft = b - 1
	gu = Fn4985(m, c, dE, k, o)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if E|base.B2i32(gu != -1) == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4337(m, e)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	av = c
	aw = B
	ax = k
	ay = o
	az = 1
	aA = I
	aB = f
	aC = q
	aD = e
	aE = L
	aF = C
	aG = p
	aH = J
	aI = N
	aJ = y
	aK = D
	aL = E
	aM = K
j:
	c = av
	B = aw
	k = ax
	o = ay
	x = az
	t = aE
	I = aA
	f = aB
	q = aC
	e = aD
	C = aF
	c6 = aG
	J = aH
	S = aI
	y = aJ
	D = aK
	bC = bC - 1
	E = aL
	K = aM
	goto W
aw:
	c1 = 0
	c2 = u
	H = c1
	ai = w
	aj = c1
	ak = 1
	goto n
r:
	br = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if br&32 != 0 {
		goto ax
	}
	if br&64 == 0 {
		goto ay
	}
az:
	c2 = cT
	H = cU
	ai = A
	aj = ag
	ak = 0
	goto n
k:
	cT = bp
	cU = af
	A = bq
	ag = af
	goto r
c:
	if v == 0 {
		goto aw
	}
	bp = u
	af = v
	bq = w
	goto k
C:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2&16 != 0 {
		goto aA
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if cm == 0 {
		bp = d
		af = j
		bq = d
		goto k
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if dQ&4 != 0 {
		goto aB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = dT * 24
	aa = cs + 20
	ab = d
	aT = cs
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 0
	aU = base.B2i32(Z != ct)
	if Z == ct {
		u = aU
		v = j
		w = d
		goto c
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if dU != 0 {
		goto aD
	}
	cu = ab
aE:
	aV = 24
	Z = Z - aV
	aa = aa + aV
	ab = cu
	aT = aT + aV
	goto aC
aA:
	u = 1
	v = j
	w = d
	goto c
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cm == cn {
		bp = d
		af = j
		bq = d
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	X = cn << 4
	aR = dR
	Y = d
	aS = d
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 0
	cp = base.B2i32(X != co)
	if X == co {
		u = cp
		v = j
		w = d
		goto c
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if dS != 0 {
		goto aG
	}
	cq = Y
aH:
	cr = 16
	X = X - cr
	aR = aR + cr
	Y = cq
	aS = aS + 1
	goto aF
aG:
	if Y != aS {
		u = cp
		v = j
		w = d
		goto c
	}
	cq = Y + 1
	goto aH
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dV != 0 {
		u = aU
		v = j
		w = d
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if dW != ab {
		u = aU
		v = j
		w = d
		goto c
	}
	cu = ab + 1
	goto aE
e:
	cS = 1
	m.StepsLeft = b - 1
	ae = Fn2589(m, l1, 4)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+276))
	if eU != 0 {
		cT = cS
		cU = ae
		A = ae
		ag = l
		goto r
	}
	u = cS
	v = ae
	w = ae
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		goto aI
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = cw + 4
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(d2) {
		cy = aY
		cz = aZ
		cA = cw
		goto aJ
	}
	a0 = aZ
aK:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a0)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = a0
	cA = d4
aJ:
	*(*int32)(unsafe.Add(a, uint32(cy+cA)+16)) = 1819047278
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = cz
	P = g
	goto d
aI:
	a0 = 4
	goto aK
a:
	m.StepsLeft = b
	return 0
E:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aX | 32
	goto F
G:
	a3 = 1
	goto I
f:
	a6 = a6 + 1
	a7 = a7 + 4
	G = ad
	goto J
s:
	eN = 58
	*(*uint8)(unsafe.Add(a, uint32(cP+bo+15))) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = bo
	m.StepsLeft = b - 1
	Fn4987(m, l0, l2, 32)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eQ = Fn4985(m, l0, cE, l2, l3)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if a5|base.B2i32(eQ != -1) != 0 {
		ad = 1
		goto f
	}
	cQ = -1
	cR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cR&64 != 0 {
		h = cQ
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cR & -97
	h = cQ
	i = g
	goto b
t:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bn)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = eM
	bo = bn
	goto s
u:
	bn = 1
	goto t
K:
	ee = *(*int32)(unsafe.Add(a, uint32(aW)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(ee+a7)))
	if ac == 0 {
		ad = G
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+16)))
	if ef == 0 {
		goto aL
	}
aM:
	eh = *(*int32)(unsafe.Add(a, uint32(ac)))
	cE = l + eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+8)))
	if ei == 0 {
		ad = G
		goto f
	}
	if G&1 != 0 {
		goto aN
	}
aO:
	m.StepsLeft = b - 1
	Fn4987(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4988(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	er = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	m.StepsLeft = b - 1
	es = Fn4983(m, l0, cG+16, er, l2&-33, l3)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if base.B2i32(a5 == 0)|base.B2i32(es != -1) == 0 {
		goto aP
	}
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		goto u
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = eA + 1
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bh) < uint32(eB) {
		cP = bg
		bo = bh
		goto s
	}
	bn = bh
	goto t
aL:
	eg = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if eg != 0 {
		ad = G
		goto f
	}
	goto aM
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a8 == 0 {
		goto aR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = ej + 1
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a9) < uint32(ek) {
		bb = a9
		cF = a8
		goto aS
	}
	ba = a9
aT:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ba)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = ba
	cF = em
aS:
	en = 44
	*(*uint8)(unsafe.Add(a, uint32(bb+cF+15))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = bb
	goto aO
aR:
	ba = 1
	goto aT
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bc == 0 {
		goto u
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eu - 4
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bd == 0 {
		goto aU
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = cH + 2
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) < uint32(ev) {
		cJ = be
		cK = cH
		cL = bd
		goto aV
	}
	bf = be
aW:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bf)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ex = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = bf
	cK = ex
	cL = cI
aV:
	ey = 8738
	*(*uint16)(unsafe.Add(a, uint32(cK+cL)+16)) = uint16(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = cJ
	goto aQ
aU:
	bf = 2
	goto aW
L:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cM & -97
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	if a5 == 0 {
		h = -1
		i = g
		goto b
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4987(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4988(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto Q
R:
	eF = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = eF + 1
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bk) < uint32(eG) {
		bm = bk
		cO = bj
		goto T
	}
	bl = bk
	goto S
ax:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs == 0 {
		goto aX
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = cV + 4
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bt) < uint32(eV) {
		cX = bs
		cY = bt
		cZ = cV
		goto aY
	}
	bu = bt
aZ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bu)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	eX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = cW
	cY = bu
	cZ = eX
aY:
	*(*int32)(unsafe.Add(a, uint32(cX+cZ)+16)) = 1819047278
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eY)+12)) = cY
	ah = -1
	if A == 0 {
		h = ah
		i = g
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if eZ&64 != 0 {
		h = ah
		i = g
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	c0 = e0 - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 == 0 {
		cj = ah
		ck = A
		cl = g
		goto g
	}
	h = ah
	i = g
	goto b
aX:
	bu = 4
	goto aZ
ay:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = br | 32
	goto az
U:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == 0 {
		goto a0
	}
	c3 = 91
	e1 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = e1 + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e2) <= uint32(bw) {
		Q = bw
		al = c3
		am = d
		goto h
	}
	an = bw
	bA = bv
	bB = c3
	R = d
	goto o
a0:
	Q = 1
	al = 91
	am = d
	goto h
V:
	c4 = 1
	Q = c4
	al = 123
	am = c4
	goto h
i:
	if cd != 0 {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if dH&64 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dH & -97
v:
	dI = *(*int32)(unsafe.Add(a, uint32(F)))
	gB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dI <= gB {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	if U&512 != 0 {
		goto w
	}
	aO = -1
	if n == 0 {
		h = aO
		i = s
		goto b
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if gC&64 != 0 {
		h = aO
		i = s
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(n)))
	dJ = gD - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ == 0 {
		cj = aO
		ck = n
		cl = s
		goto g
	}
	h = aO
	i = s
	goto b
X:
	T = S
	z = t
	L = t + 16
	p = c6
	N = S + 1
	goto p
Y:
	if x&1 != 0 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn4987(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4988(m, c, k, o)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	dE = z
	goto au
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD == 0 {
		goto a3
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = fg + 1
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bE) < uint32(fh) {
		bG = bE
		db = bD
		goto a4
	}
	bF = bE
a5:
	m.StepsLeft = b - 1
	Fn4634(m, c, bF)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = bF
	db = fj
a4:
	fk = 44
	*(*uint8)(unsafe.Add(a, uint32(bG+db+15))) = uint8(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = bG
	goto a2
a3:
	bF = 1
	goto a5
q:
	ca = 1
	dB = dA
	goto at
Z:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if fo != 0 {
		goto x
	}
	fp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if fp == 0 {
		goto x
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if fq == 8 {
		av = c
		aw = B
		ax = k
		ay = o
		az = x
		aA = I
		aB = f
		aC = q
		aD = e
		aE = L
		aF = C
		aG = p
		aH = J
		aI = N
		aJ = y
		aK = D
		aL = E
		aM = K
		goto j
	}
x:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if fr != 13 {
		aq = z
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	if fs&2 != 0 {
		goto a6
	}
a7:
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(B)))
	fx = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.StepsLeft = b - 1
	fy = Fn2912(m, fv, fw, fx, 1, e)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[74]))
	if fA == 0 {
		aq = fy
		goto y
	}
	if y != 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dc&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dc & -97
z:
	if f == 0 {
		P = e
		goto d
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if fB&64 != 0 {
		P = e
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = fC - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		P = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	P = e
	goto d
y:
	if x&1 != 0 {
		goto a8
	}
a9:
	m.StepsLeft = b - 1
	Fn4987(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4988(m, c, k, o)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	fN = Fn4983(m, c, p+16, fM, K, o)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if base.B2i32(E == 0)|base.B2i32(fN != -1) != 0 {
		au = aq
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL == 0 {
		dA = aq
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fP - 4
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM == 0 {
		goto ba
	}
	df = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = df + 2
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bN) < uint32(fQ) {
		dh = bN
		di = bM
		dj = df
		goto bb
	}
	bO = bN
bc:
	m.StepsLeft = b - 1
	Fn4634(m, c, bO)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	fS = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = bO
	di = dg
	dj = fS
bb:
	fT = 8738
	*(*uint16)(unsafe.Add(a, uint32(di+dj)+16)) = uint16(fT)
	dy = dh
	dz = aq
	goto aq
a6:
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if fu == 0 {
		av = c
		aw = B
		ax = k
		ay = o
		az = x
		aA = I
		aB = f
		aC = q
		aD = e
		aE = L
		aF = C
		aG = p
		aH = J
		aI = N
		aJ = y
		aK = D
		aL = E
		aM = K
		goto j
	}
	goto a7
a8:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH == 0 {
		goto bd
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = fE + 1
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bI) < uint32(fF) {
		bK = bI
		de = bH
		goto be
	}
	bJ = bI
bf:
	m.StepsLeft = b - 1
	Fn4634(m, c, bJ)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = bJ
	de = fH
be:
	fI = 44
	*(*uint8)(unsafe.Add(a, uint32(bK+de+15))) = uint8(fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = bK
	goto a9
bd:
	bJ = 1
	goto bf
ba:
	bO = 2
	goto bc
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP == 0 {
		goto bg
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = fU + 1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bQ) < uint32(fV) {
		bS = bQ
		dk = bP
		goto bh
	}
	bR = bQ
bi:
	m.StepsLeft = b - 1
	Fn4634(m, c, bR)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = bR
	dk = fX
bh:
	fY = 44
	*(*uint8)(unsafe.Add(a, uint32(bS+dk+15))) = uint8(fY)
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fZ)+12)) = bS
	goto ab
bg:
	bR = 1
	goto bi
ac:
	bV = 1
	goto ae
af:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dm)
	ar = dm - T
	bX = J
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 10
	do = base.I32_div_u_s(ar, dn)
	f8 = ar - do*dn | 48
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(f8)
	bY = bX - 1
	if 9 < uint32(ar) {
		ar = do
		bX = bY
		goto bj
	}
	f9 = 45
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(f9)
	b0 = bY
	goto ah
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = ds + at
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b2) < uint32(gc) {
		du = b2
		dv = b1
		dw = ds
		goto ak
	}
	b3 = b2
	goto aj
al:
	base.MemoryCopy(m, dv+dw+16, b0, at)
	goto am
an:
	b6 = 1
	goto ap
av:
	if y != 0 {
		goto A
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dF&64 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dF & -97
A:
	if f == 0 {
		goto l
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if gw&64 != 0 {
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)))
	dG = gx - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4478(m, f)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4337(m, e)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	P = e
	goto d
w:
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = dI - dK
	if cc&dK != 0 {
		goto bk
	}
bl:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if ce == 0 {
		goto bm
	}
	if O == 0 {
		goto bn
	}
	dM = 125
	gI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cg = gI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(cg) < uint32(gJ) {
		ch = O
		aQ = cg
		ci = dM
		goto B
	}
	V = cg
	aP = dM
m:
	m.StepsLeft = b - 1
	Fn4634(m, r, V)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = gL
	aQ = V
	ci = aP
B:
	*(*uint8)(unsafe.Add(a, uint32(ch+aQ+15))) = uint8(ci)
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = aQ
	W = 0
	if n == W {
		h = W
		i = s
		goto b
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if gN&64 != 0 {
		h = W
		i = s
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(n)))
	dN = gO - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dN
	if dN != 0 {
		h = W
		i = s
		goto b
	}
	cj = W
	ck = n
	cl = s
	goto g
bk:
	m.StepsLeft = b - 1
	Fn4987(m, r, U, 10)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4988(m, r, U, F)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto bl
bm:
	if O == 0 {
		goto bo
	}
	dL = 93
	gG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cf = gG + 1
	gH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(gH) <= uint32(cf) {
		V = cf
		aP = dL
		goto m
	}
	ch = O
	aQ = cf
	ci = dL
	goto B
bo:
	V = 1
	aP = 93
	goto m
bn:
	V = 1
	aP = 125
	goto m
}
func Fn5160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, eT, c, d, eU, b5, eV, ab, eW, ac, eX, ad, eY, eZ, b6, ae int32
	var e0, e1, e2, e3, af, b7, ag, e4, ah, e5, n, ai, b8, aj, e6, ak int32
	var e7, b9, e8, ca, cb, cc, cd, e9, fa, ce, fb, fc, al, cf, am, fd int32
	var an, fe, cg, ff, ch, ci, cj, fg, fh, fi, ao, ck, ap, fj, aq, fk int32
	var cl, fl, cm, cn, co, cp, fm, o, ar, cq, as, fn, at, fo, cr, fp int32
	var cs, ct, cu, cv, fq, au, cw, av, fr, aw, fs, cx, ft, cy, cz, cA int32
	var cB, fu, fv, ax, cC, ay, fw, az, fx, cD, fy, cE, cF, cG, cH, fz int32
	var fA, aA, cI, aB, fB, aC, fC, cJ, fD, cK, cL, cM, cN, fE, fF, fG int32
	var aD, aE, cO, aF, fH, aG, fI, cP, fJ, cQ, cR, cS, cT, fK, fL, fM int32
	var fN, cU, aH, cV, aI, fO, aJ, fP, cW, fQ, cX, cY, cZ, c0, fR, fS int32
	var aK, c1, aL, fT, aM, fU, c2, fV, c3, c4, c5, c6, fW, fX, I, fY int32
	var c7, J, aN, c8, aO, fZ, aP, f0, c9, f1, da, db, dc, dd, f2, de int32
	var f3, f4, f5, K, f6, p, aQ, df, aR, f7, aS, f8, dg, f9, dh, di int32
	var dj, dk, ga, gb, gc, gd, ge, gf, dl, gg, aT, aU, gh, gi, gj, gk int32
	var gl, aV, dm, aW, gm, aX, gn, dn, gp, do, dp, dq, dr, gq, gr, gs int32
	var gt, gu, gv, gw, ds, gx, dt, gy, du, dv, gz, gA, q, aY, gB, gC int32
	var aZ, r, i, j, gD, a0, f, gE, gF, gG, gH, gI, dw, gJ, gK, gL int32
	var gM, a1, gN, a2, gO, a3, gP, gQ, a4, dx, gR, gS, dy, dz, gT, gU int32
	var dA, gV, k, dB, gW, gX, gY, dC, gZ, g0, dD, dE, g1, dF, g2, dG int32
	var g3, s, g4, g5, dH, g6, dI, t, g7, g8, dJ, dK, dL, dM, a5, g9 int32
	var a6, ha, a7, hb, hc, dN, a8, hd, he, hf, a9, u, ba, dO, bb, hg int32
	var bc, hh, dP, hi, dQ, dR, dS, dT, hj, hk, bd, be, hl, bf, hm, bg int32
	var hn, ho, dU, bh, hp, hq, hr, bi, v, bj, dV, bk, hs, bl, ht, dW int32
	var hu, dX, dY, dZ, d0, hv, hw, w, hx, hy, d1, hz, bm, x, hA, hB int32
	var d2, hC, L, hD, hE, hF, bn, y, N, z, hG, d3, d4, hH, bo, bp int32
	var d5, d6, O, hI, hJ, hK, bq, P, hL, br, d7, hM, hN, d8, hO, hP int32
	var hQ, hR, bs, Q, l, hS, d9, ea, hT, R, eb, S, hU, hV, hW, bt int32
	var T, hX, bu, ec, hY, bv, hZ, bw, h0, bx, h1, h2, by, ed, h3, h4 int32
	var h5, ee, bz, h6, bA, h7, bB, h8, h9, ef, bC, ia, ib, ic, id, eg int32
	var ie, ig, ih, bD, U, ii, bE, eh, ij, ik, ei, il, im, in, A, io int32
	var V, ip, ej, iq, ir, bF, ek, B, g, is, it, e, el, iu, em, iv int32
	var iw, en, ix, iy, bG, bH, iz, eo, bI, ep, W, X, iA, eq, iB, iC int32
	var er, bJ, es, bK, et, iD, C, bL, iE, bM, D, bN, eu, bO, iF, bP int32
	var iG, ev, iH, ew, ex, ey, ez, iI, iJ, E, iK, iL, eA, iM, iN, iO int32
	var iP, bQ, Y, h, iQ, Z, eB, iR, eC, eD, iS, iT, bR, iU, bS, iV int32
	var eE, eF, bT, iW, bU, iX, bV, iY, iZ, bW, eG, i0, i1, i2, i3, aa int32
	var eH, i4, bX, F, bY, eI, bZ, i5, b0, i6, eJ, i7, eK, eL, eM, eN int32
	var i8, b1, i9, b2, ja, b3, jb, jc, b4, eO, jd, je, G, jf, jg, eP int32
	var jh, ji, jj, jk, jl, jm, eQ, eR, jn int32
	var jo, jp, jq, jr, js, jt, eS, ju int64
	_, _, _ = e5, f6, ix
	H = 0
	eT = m.G0
	c = eT - 464
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = l3
	m.StepsLeft = b - 1
	d = Fn4528(m, H, 8570552, c+432)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if b5 != 0 {
		goto P
	}
Q:
	if l2 == 0 {
		goto p
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if e2 != 8 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8569826, c+400)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
R:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e5 = base.B2i32(ah == 2)
	if ah == 2 {
		goto S
	}
	n = 9
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto U
	}
	ak = n
V:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = ak
	cb = b9
	cc = e8
W:
	if n != 0 {
		goto X
	}
Y:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = ca
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fa != 1 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if ce == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = fb
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8427402, c+368)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
q:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == 0 {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = cf + 2
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(fd) {
		ch = am
		ci = cf
		cj = al
		goto aa
	}
	an = am
ab:
	m.StepsLeft = b - 1
	Fn4634(m, l0, an)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = an
	ci = ff
	cj = cg
aa:
	fg = 8254
	*(*uint16)(unsafe.Add(a, uint32(ci+cj)+16)) = uint16(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fh)+12)) = ch
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if fi != 0 {
		goto ac
	}
ad:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o&1 != 0 {
		goto ae
	}
	if o&2 != 0 {
		goto af
	}
	if o&268435456 != 0 {
		goto ag
	}
	if o&80 != 0 {
		goto ah
	}
	aD = o
ai:
	if aD&32 != 0 {
		goto aj
	}
	cU = aD
ak:
	if cU&65536 != 0 {
		goto al
	}
am:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == 0 {
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = c1 + 6
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aL) < uint32(fT) {
		c3 = aK
		c4 = c1
		c5 = aL
		goto ao
	}
	aM = aL
ap:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fV = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = c2
	c4 = fV
	c5 = aM
ao:
	c6 = c3 + c4
	fW = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(c6)+20)) = uint16(fW)
	fX = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c6)+16)) = fX
	I = c5
g:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = I
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN != 0 {
		goto aq
	}
	aP = J
ar:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aP)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = aP
	db = c9
	dc = f1
as:
	if J != 0 {
		goto at
	}
au:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = da
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if de != 0 {
		goto av
	}
aw:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if f5&16 == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	if K == 0 {
		goto r
	}
	f6 = base.B2i32(K == 6)
	if K == 6 {
		goto ax
	}
	p = 5
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ != 0 {
		goto az
	}
	aS = p
aA:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = aS
	di = dg
	dj = f9
aB:
	if p != 0 {
		goto aC
	}
aD:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = dh
r:
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if gb == 0 {
		goto s
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = gf + 16
	if gc&1 != 0 {
		goto aE
	}
	dl = 8429273
aF:
	m.StepsLeft = b - 1
	Fn4637(m, l0, dl, c+336)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aT = 4
	aU = 1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if uint32(gh) <= uint32(aU) {
		goto s
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	gj = *(*int32)(unsafe.Add(a, uint32(gi+aT)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = gk + 16
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8435255, c+320)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl == 0 {
		aT = aT + 4
		aU = aU + 1
		goto aG
	}
a:
	m.StepsLeft = b
	return
P:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = b5 + 16
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8426928, c+416)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == 0 {
		goto aH
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = eW + 1
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ac) < uint32(eX) {
		b6 = ab
		ae = ac
		goto aI
	}
	ad = ac
aJ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = eZ
	ae = ad
aI:
	e0 = 10
	*(*uint8)(unsafe.Add(a, uint32(b6+ae+15))) = uint8(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = ae
	goto Q
aH:
	ad = 1
	goto aJ
p:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af&1 != 0 {
		ag = 8495796
		goto t
	}
	if af&2 != 0 {
		ag = 8406510
		goto t
	}
	if af&268435456 != 0 {
		goto aK
	}
	b7 = 8416206
aL:
	ag = b7
t:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8569847, c+384)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto R
aK:
	b7 = 8461127
	goto aL
S:
	n = 5
	goto T
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = b8 + n
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(e6) {
		ca = aj
		cb = ai
		cc = b8
		goto W
	}
	ak = aj
	goto V
X:
	if ah == 2 {
		goto aM
	}
	cd = 8465967
aN:
	base.MemoryCopy(m, cb+cc+16, cd, n)
	goto Y
aM:
	cd = 8442010
	goto aN
Z:
	an = 2
	goto ab
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == 0 {
		goto aO
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = ck + 14
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(fj) {
		cm = ap
		cn = ck
		co = ao
		goto aP
	}
	aq = ap
aQ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	fl = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = aq
	cn = fl
	co = cl
aP:
	cp = cn + co
	jo = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(cp)+22)) = jo
	jp = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(cp)+16)) = jp
	fm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fm)+12)) = cm
	goto ad
aO:
	aq = 14
	goto aQ
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar == 0 {
		goto aR
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = cq + 10
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(as) < uint32(fn) {
		cs = ar
		ct = cq
		cu = as
		goto aS
	}
	at = as
aT:
	m.StepsLeft = b - 1
	Fn4634(m, l0, at)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	fp = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = fp
	cu = at
aS:
	cv = cs + ct
	fq = int32(*(*uint16)(unsafe.Add(a, _consts[118])))
	*(*uint16)(unsafe.Add(a, uint32(cv)+24)) = uint16(fq)
	jq = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(cv)+16)) = jq
	I = cu
	goto g
aR:
	at = 10
	goto aT
af:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		goto aU
	}
	cw = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = cw + 6
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(fr) {
		cy = au
		cz = cw
		cA = av
		goto aV
	}
	aw = av
aW:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aw)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ft = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = ft
	cA = aw
aV:
	cB = cy + cz
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[120])))
	*(*uint16)(unsafe.Add(a, uint32(cB)+20)) = uint16(fu)
	fv = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = fv
	I = cA
	goto g
aU:
	aw = 6
	goto aW
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax == 0 {
		goto aX
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = cC + 5
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) < uint32(fw) {
		cE = ax
		cF = cC
		cG = ay
		goto aY
	}
	az = ay
aZ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, az)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = cD
	cF = fy
	cG = az
aY:
	cH = cE + cF
	fz = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(cH)+20)) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = fA
	I = cG
	goto g
aX:
	az = 5
	goto aZ
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == 0 {
		goto a0
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = cI + 9
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fB) {
		cK = aB
		cL = cI
		cM = aA
		goto a1
	}
	aC = aB
a2:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aC)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = aC
	cL = fD
	cM = cJ
a1:
	cN = cL + cM
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	*(*uint8)(unsafe.Add(a, uint32(cN)+24)) = uint8(fE)
	jr = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(cN)+16)) = jr
	fF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = cK
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = fG
	goto ai
a0:
	aC = 9
	goto a2
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto a3
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = cO + 6
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fH) {
		cQ = aF
		cR = cO
		cS = aE
		goto a4
	}
	aG = aF
a5:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = aG
	cR = fJ
	cS = cP
a4:
	cT = cR + cS
	fK = int32(*(*uint16)(unsafe.Add(a, _consts[126])))
	*(*uint16)(unsafe.Add(a, uint32(cT)+20)) = uint16(fK)
	fL = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = cQ
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cU = fN
	goto ak
a3:
	aG = 6
	goto a5
al:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		goto a6
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = cV + 9
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fO) {
		cX = aI
		cY = cV
		cZ = aH
		goto a7
	}
	aJ = aI
a8:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = aJ
	cY = fQ
	cZ = cW
a7:
	c0 = cY + cZ
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(c0)+24)) = uint8(fR)
	js = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(c0)+16)) = js
	fS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fS)+12)) = cX
	goto am
a6:
	aJ = 9
	goto a8
an:
	aM = 6
	goto ap
aq:
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = c8 + J
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aO) < uint32(fZ) {
		da = aO
		db = aN
		dc = c8
		goto as
	}
	aP = aO
	goto ar
at:
	dd = 16
	base.MemoryCopy(m, db+dc+dd, c7+dd, J)
	goto au
av:
	f3 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = f3 + 16
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8430077, c+352)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto aw
ax:
	p = 8
	goto ay
az:
	df = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = df + p
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aR) < uint32(f7) {
		dh = aR
		di = aQ
		dj = df
		goto aB
	}
	aS = aR
	goto aA
aC:
	if K == 6 {
		goto a9
	}
	dk = 8403213
ba:
	base.MemoryCopy(m, di+dj+16, dk, p)
	goto aD
a9:
	dk = 8472834
	goto ba
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV == 0 {
		goto bb
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = dm + 5
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(gm) {
		do = aW
		dp = dm
		dq = aV
		goto bc
	}
	aX = aW
bd:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	gp = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = aX
	dp = gp
	dq = dn
bc:
	dr = dp + dq
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(dr)+20)) = uint8(gq)
	gr = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = do
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gt == 2 {
		goto be
	}
bf:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = eS
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = eS
	if gw == 0 {
		bd = H
		goto u
	}
	ds = l1 + 128
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if gx&1 == 0 {
		q = ds
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if dt == 0 {
		q = ds
		goto h
	}
	gy = *(*int32)(unsafe.Add(a, _consts[98]))
	du = *(*int32)(unsafe.Add(a, uint32(gy+dt)))
	if du != 0 {
		goto bg
	}
bh:
	m.StepsLeft = b - 1
	gz = Fn2839(m, l1)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	q = gz
h:
	aY = d + 16
	gB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = gB * 24
	r = gC
	i = H
	j = H
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ != 0 {
		goto bj
	}
	if j == 0 {
		bd = i
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a5 == 0 {
		goto bk
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = g9 + 1
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a6) < uint32(ha) {
		dN = a5
		a8 = a6
		goto bl
	}
	a7 = a6
bm:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a7)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dN = hc
	a8 = a7
bl:
	hd = 10
	*(*uint8)(unsafe.Add(a, uint32(dN+a8+15))) = uint8(hd)
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(he)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572242, c+240)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if a9 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if u == 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba != 0 {
		goto bn
	}
	bc = u
bo:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bc)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = bc
	dR = dP
	dS = hi
bp:
	if u != 0 {
		goto bq
	}
br:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hj)+12)) = dQ
v:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8571613, c+224)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	bd = i
u:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be == 0 {
		goto bs
	}
	hl = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = hl + 1
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bf) < uint32(hm) {
		dU = be
		bh = bf
		goto bt
	}
	bg = bf
bu:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = ho
	bh = bg
bt:
	hp = 10
	*(*uint8)(unsafe.Add(a, uint32(dU+bh+15))) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572172, c+208)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if bi == 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if v == 0 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj != 0 {
		goto bv
	}
	bl = v
bw:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bl)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	hu = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	dX = bl
	dY = dW
	dZ = hu
bx:
	if v != 0 {
		goto by
	}
bz:
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hv)+12)) = dX
w:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8571613, c+192)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if w != 0 {
		goto bA
	}
bB:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bm
	x = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if x != 0 {
		goto bC
	}
bD:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = L
	hD = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if hD <= L {
		d6 = bm
		O = L
		goto x
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bn = hE * 24
	y = bm
	N = hF
	z = L
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 0 {
		d6 = y
		O = z
		goto x
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	if hG == 0 {
		bo = y
		bp = z
		goto y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4&4 == 0 {
		goto z
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if hH == l1 {
		goto z
	}
	bo = y + 1
	bp = z
y:
	d5 = 24
	bn = bn - d5
	y = bo
	N = N + d5
	z = bp
	goto bE
aE:
	dl = 8430077
	goto aF
bb:
	aX = 5
	goto bd
be:
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	jt = *(*int64)(unsafe.Add(a, uint32(l1)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = jt
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = gu + 16
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8573132, c+304)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto bf
b:
	m.G0 = c + 464
	m.StepsLeft = b
	return
A:
	m.StepsLeft = b - 1
	Fn4610(m, eR)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto b
bg:
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv != 0 {
		q = dv
		goto h
	}
	goto bh
bj:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if gD == 0 {
		dK = i
		dL = j
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r+20)))
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if gE&64 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	Fn5135(m, c+456, a0, f, aY)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	dD = i + 1
	dE = j
bG:
	g1 = *(*int32)(unsafe.Add(a, _consts[74]))
	if g1 == 0 {
		dK = dD
		dL = dE
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dF&64 != 0 {
		goto i
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	dG = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto i
	}
	if dF&128 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if s != 0 {
		goto bI
	}
bJ:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = dI
	t = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if t == dI {
		goto b
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if g7&64 != 0 {
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(t)))
	dJ = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ == 0 {
		eR = t
		goto A
	}
	goto b
B:
	dM = 24
	aZ = aZ - dM
	r = r + dM
	i = dK
	j = dL
	goto bi
bF:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if gF == 11 {
		goto bK
	}
bL:
	dw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dw != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = a0 + 16
	m.StepsLeft = b - 1
	Fn4637(m, c+448, 8431975, c+272)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+304))
	if gM == 0 {
		goto bO
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	dz = dy + 48
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+56)))
	if gT == 6 {
		goto bP
	}
	m.StepsLeft = b - 1
	dA = Fn4361(m, dz)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	k = dA
	dB = dA
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dB + 16
	m.StepsLeft = b - 1
	Fn4637(m, c+448, 8572852, c+256)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if gX&64 != 0 {
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(k)))
	dC = gY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
d:
	dD = i
	dE = j + 1
	goto bG
bK:
	gG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	gH = Fn2841(m, f, a0, gG)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == -1 {
		goto d
	}
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = dw + 16
	m.StepsLeft = b - 1
	Fn4637(m, c+448, 8572788, c+288)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto bN
bO:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if a1 == 0 {
		goto bR
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = gN + 1
	gO = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if uint32(a2) < uint32(gO) {
		a4 = a2
		dx = a1
		goto bS
	}
	a3 = a2
bT:
	m.StepsLeft = b - 1
	Fn4634(m, c+448, a3)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+448))
	a4 = a3
	dx = gQ
bS:
	gR = 10
	*(*uint8)(unsafe.Add(a, uint32(a4+dx+15))) = uint8(gR)
	gS = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = a4
	goto d
bR:
	a3 = 1
	goto bT
bP:
	gU = *(*int32)(unsafe.Add(a, uint32(dz)))
	k = 0
	dB = gU
	goto bQ
bH:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
bI:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if g4&64 != 0 {
		goto C
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(s)))
	dH = g5 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4610(m, s)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 0
	goto bJ
bk:
	a7 = 1
	goto bm
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = dO + u
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(hg) {
		dQ = bb
		dR = ba
		dS = dO
		goto bp
	}
	bc = bb
	goto bo
bq:
	dT = 16
	base.MemoryCopy(m, dR+dS+dT, a9+dT, u)
	goto br
bs:
	bg = 1
	goto bu
bv:
	dV = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = dV + v
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bk) < uint32(hs) {
		dX = bk
		dY = bj
		dZ = dV
		goto bx
	}
	bl = bk
	goto bw
by:
	d0 = 16
	base.MemoryCopy(m, dY+dZ+d0, bi+d0, v)
	goto bz
bA:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if hx&64 != 0 {
		goto D
	}
	hy = *(*int32)(unsafe.Add(a, uint32(w)))
	d1 = hy - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4610(m, w)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 0
	goto bB
bC:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if hA&64 != 0 {
		goto E
	}
	hB = *(*int32)(unsafe.Add(a, uint32(x)))
	d2 = hB - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 0
	goto bD
x:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = O
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572267, c+176)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if O <= 0 {
		goto F
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bq = hJ * 24
	P = hK
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 0 {
		goto F
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	if hL == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	d7 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if d7&16 == 0 {
		goto j
	}
	if d7&4 != 0 {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	Fn5161(m, l0, br, 0, d+16)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
j:
	d8 = 24
	bq = bq - d8
	P = P + d8
	goto bU
z:
	bo = y
	bp = int32(uint32(d4)>>4)&1 + z
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8571613, c+160)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if hP <= 0 {
		goto bX
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bs = hQ * 24
	Q = hR
	l = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs == 0 {
		S = l
		goto G
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if hS == 0 {
		R = l
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea&16 == 0 {
		R = l
		goto k
	}
	if ea&4 != 0 {
		goto bZ
	}
b0:
	R = l + 1
k:
	eb = 24
	bs = bs - eb
	Q = Q + eb
	l = R
	goto bY
bV:
	hM = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if hM != l1 {
		goto j
	}
	goto bW
G:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = S
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8388863, c+144)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if 0 < S {
		goto b1
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bz == 0 {
		goto b2
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = h6 + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bA) < uint32(h7) {
		ef = bz
		bC = bA
		goto b3
	}
	bB = bA
b4:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = h9
	bC = bB
b3:
	ia = 10
	*(*uint8)(unsafe.Add(a, uint32(ef+bC+15))) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ib)+12)) = bC
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8571613, c+128)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l3
	eg = id - (d6 + O)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eg
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572334, c+112)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if eg <= 0 {
		goto H
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	ih = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bD = ig * 24
	U = ih
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bD == 0 {
		goto H
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	if ii == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if eh&16 != 0 {
		goto l
	}
	if eh&4 != 0 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn5161(m, l0, bE, 0, d+16)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
l:
	ei = 24
	bD = bD - ei
	U = U + ei
	goto b6
bX:
	S = 0
	goto G
bZ:
	hT = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	if hT != l1 {
		R = l
		goto k
	}
	goto b0
b1:
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bt = hV * 24
	T = hW
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt == 0 {
		goto b5
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	if hX == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	ec = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if ec&16 == 0 {
		goto m
	}
	if ec&4 != 0 {
		goto ca
	}
cb:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == 0 {
		goto cc
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = hZ + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bw) < uint32(h0) {
		by = bw
		ed = bv
		goto cd
	}
	bx = bw
ce:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bx)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = bx
	ed = h2
cd:
	h3 = 10
	*(*uint8)(unsafe.Add(a, uint32(by+ed+15))) = uint8(h3)
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h4)+12)) = by
	m.StepsLeft = b - 1
	Fn5023(m, l0, bu, l1, d+16)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
m:
	ee = 24
	bt = bt - ee
	T = T + ee
	goto b9
ca:
	hY = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if hY != l1 {
		goto m
	}
	goto cb
cc:
	bx = 1
	goto ce
b2:
	bB = 1
	goto b4
H:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8571613, c+96)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if im != 8 {
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	A = Fn2536(m, in)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = 0
	V = 0
	if A == V {
		bL = V
		goto n
	}
	ip = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if ip == 0 {
		bL = V
		goto n
	}
	ej = l1 + 84
	iq = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bF = iq
	ek = 0
	B = ir
	g = V
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 0 {
		bL = g
		goto n
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if is&4 != 0 {
		goto cg
	}
	it = *(*int32)(unsafe.Add(a, uint32(B)+20))
	e = it
	el = B + 24
ch:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	em = 0
	if base.B2i32(iu == em)|base.B2i32(e == em) != 0 {
		C = g
		goto e
	}
	iv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if iv == 0 {
		C = g
		goto e
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if iw == 0 {
		C = g
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if en == 0 {
		goto ci
	}
	bG = en
cj:
	bH = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(bH+(iz|bG)<<2)))
	if eo == -1 {
		goto I
	}
	bI = eo + bH
	ep = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if ep == e {
		bK = bI
		goto J
	}
	W = bI
	X = ep
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(iA != bG) != 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eq != iB {
		goto K
	}
	m.StepsLeft = b - 1
	iC = Fn6131(m, X+16, e+16, eq)
	a = m.M
	b = m.StepsLeft
	if iC == 0 {
		bK = W
		goto J
	}
K:
	er = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if er == -1 {
		goto I
	}
	bJ = er + bH
	es = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if es != e {
		W = bJ
		X = es
		goto ck
	}
	bK = bJ
J:
	et = bK
cl:
	if et != 0 {
		C = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn5161(m, c+440, 0, e+16, d+16)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	C = g + 1
e:
	bF = bF - 1
	ek = e
	B = el
	g = C
	goto cf
b7:
	ij = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if ij != l1 {
		goto l
	}
	goto b8
c:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if 0 < iN-S {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572360, c+48)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8571613, c+16)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8570580, c)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if jl&64 != 0 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	eQ = jm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto b
	}
	eR = d
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8572300, c+80)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if bM == 0 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if D == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bN != 0 {
		goto cn
	}
	bP = D
co:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bP)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	iH = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	ew = bP
	ex = ev
	ey = iH
cp:
	if D != 0 {
		goto cq
	}
cr:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iI)+12)) = ew
L:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8571613, c - -64)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if E == 0 {
		goto c
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if iK&64 != 0 {
		goto c
	}
	iL = *(*int32)(unsafe.Add(a, uint32(E)))
	eA = iL - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, E)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto c
cg:
	e = ek
	el = B + 16
	goto ch
ci:
	m.StepsLeft = b - 1
	ix = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	iy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = iy
	goto cj
I:
	et = 0
	goto cl
cn:
	eu = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = eu + D
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bO) < uint32(iF) {
		ew = bO
		ex = bN
		ey = eu
		goto cp
	}
	bP = bO
	goto co
cq:
	ez = 16
	base.MemoryCopy(m, ex+ey+ez, bM+ez, D)
	goto cr
cm:
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = 0
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	iP = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bQ = iO * 24
	Y = iP
	h = 0
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	m.StepsLeft = b - 1
	Fn4637(m, l0, 8388892, c+32)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if bX == 0 {
		goto M
	}
	F = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if F == 0 {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bY != 0 {
		goto cu
	}
	b0 = F
cv:
	m.StepsLeft = b - 1
	Fn4634(m, l0, b0)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	i7 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = b0
	eL = eJ
	eM = i7
cw:
	if F != 0 {
		goto cx
	}
cy:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i8)+12)) = eK
M:
	if h == 0 {
		goto cz
	}
cA:
	G = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if G == 0 {
		goto f
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if jf&64 != 0 {
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(G)))
	eP = jg - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = eP
	if eP != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, G)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto f
ct:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	if iQ == 0 {
		aa = h
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	eB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if eB&16 != 0 {
		aa = h
		goto o
	}
	if eB&4 != 0 {
		goto cB
	}
cC:
	if l2 == 0 {
		goto N
	}
	eC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eD = 0
	iS = *(*int32)(unsafe.Add(a, _consts[132]))
	if l1 != iS {
		bR = eD
		goto O
	}
	iT = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	if iT != 8 {
		bR = eD
		goto O
	}
	ju = *(*int64)(unsafe.Add(a, uint32(eC)+16))
	bR = base.B2i32(ju == 7308057374787985247)
O:
	if bR == 0 {
		goto N
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	bS = Fn2465(m, iU)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if bS != 0 {
		eE = bS
		eF = bS
		goto cD
	}
N:
	eE = Z
	eF = 0
cD:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if bT == 0 {
		goto cE
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = iW + 1
	iX = *(*int32)(unsafe.Add(a, uint32(c)+444))
	if uint32(bU) < uint32(iX) {
		bW = bU
		eG = bT
		goto cF
	}
	bV = bU
cG:
	m.StepsLeft = b - 1
	Fn4634(m, c+440, bV)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+440))
	bW = bV
	eG = iZ
cF:
	i0 = 10
	*(*uint8)(unsafe.Add(a, uint32(bW+eG+15))) = uint8(i0)
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(i1)+12)) = bW
	m.StepsLeft = b - 1
	Fn5023(m, c+440, eE, l1, d+16)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5068(m, eF)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	aa = h + 1
o:
	eH = 24
	bQ = bQ - eH
	Y = Y + eH
	h = aa
	goto cs
cB:
	iR = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if iR != l1 {
		aa = h
		goto o
	}
	goto cC
cE:
	bV = 1
	goto cG
cu:
	eI = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = eI + F
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bZ) < uint32(i5) {
		eK = bZ
		eL = bY
		eM = eI
		goto cw
	}
	b0 = bZ
	goto cv
cx:
	eN = 16
	base.MemoryCopy(m, eL+eM+eN, bX+eN, F)
	goto cy
cz:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b1 == 0 {
		goto cH
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = i9 + 1
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b2) < uint32(ja) {
		b4 = b2
		eO = b1
		goto cI
	}
	b3 = b2
cJ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = b3
	eO = jc
cI:
	jd = 10
	*(*uint8)(unsafe.Add(a, uint32(b4+eO+15))) = uint8(jd)
	je = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(je)+12)) = b4
	goto cA
cH:
	b3 = 1
	goto cJ
}
func Fn6155(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e0, au, bR, bS, bT, bU, bV, bW, bX, aM, l, bY, bZ, b0, b1, b2 int32
	var e1, b3, B, Q, p, b4, av, aw, b5, b6, ad, b7, ax, aN, b8, e2 int32
	var C, b9, ca, ae, cb, af, aO, cc, aP, aQ, cd, aR, ce, ay, cf, e3 int32
	var aS, aT, aU, e4, aV, h, v, cg, ch, az, e5, aA, e6, ci, cj, ag int32
	var aB, ck, cl, cm, cn, co, D, ah, aW, ai, cp, cq, cr, q, E, cs int32
	var ct, cu, aj, cv, cw, cx, cy, F, aX, aY, aZ, cz, e7, a0, a1, a2 int32
	var a3, a4, cA, a5, a6, a7, a8, a9, cB, cC, e8, ba, bb, cD, cE, cF int32
	var ak, al, cG, e9, aC, fa, bc, bd, cH, fb, be, k, i, fc, am, aD int32
	var cI, cJ, cK, cL, cM, G, an, bf, ao, cN, cO, e, ap, R, aE, cP int32
	var cQ, fd, cR, cS, cT, bg, cU, cV, cW, fe, ff, bh, cX, bi, cY, cZ int32
	var A, c0, c1, c2, fg, S, c3, fh, c4, T, c5, c6, y, c7, c8, c9 int32
	var da, db, dc, dd, aF, H, de, df, dg, dh, U, fi, fj, V, I, di int32
	var W, dj, dk, dl, dm, bj, dn, aG, do, dp, dq, fk, fl, fm, dr, ds int32
	var dt, du, X, bk, dv, g, n, fn, fo, bl, fp, d, Y, dw, dx, dy int32
	var dz, dA, fq, o, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, fr, fs int32
	var dL, dM, ft, fu, dN, dO, fv, fw, J, bm, dP, fx, aH, dQ, fy, aI int32
	var fz, dR, dS, dT, dU, dV, dW, dX, w, fA, fB, fC, bn, dY, fD, z int32
	var bo, dZ, d0, d1, fE, bp, d2, d3, Z, bq, d4, d5, d6, fF, br, K int32
	var fG, d7, d8, d9, ea, bs, bt, bu, bv, eb, fH, bw, ec, ed, fI, ee int32
	var ef, bx, j, c, aJ, fJ, fK, fL, eg, fM, fN, fO, aK, aq, eh, L int32
	var by, fP, fQ, ar, ei, ej, ek, el, em, bz, as, N, at, en, eo, r int32
	var ep, eq, fR, fS, fT, fU, bA, bB, er, fV, es, et, s, bC, eu, ev int32
	var ew, fW, bD, ex, ey, aa, bE, ez, eA, eB, fX, O, bF, fY, eC, eD int32
	var eE, t, eF, eG, fZ, eH, f0, bG, bH, ab, eI, eJ, f1, f, bI, eK int32
	var eL, eM, f2, bJ, eN, eO, ac, bK, eP, eQ, f3, P, bL, f4, eR, eS int32
	var eT, u, eU, eV, f5, f6, bM, bN, eW, eX, f7, bO, bP, eY, aL, eZ int32
	var f8, bQ, x int32
	var f9, ga int64
	_, _, _, _, _, _, _, _, _, _, _, _ = e6, fa, fl, fn, ft, fB, fC, fH, fK, fN, fP, fS
	e0 = m.G0
	au = e0 - 16
	m.G0 = au
	bR = *(*int32)(unsafe.Add(a, _consts[133]))
	if bR == 0 {
		goto D
	}
	B = bR
E:
	if uint32(l0) <= 236 {
		goto F
	}
	if 4294967231 < uint32(l0) {
		e = -1
		goto b
	}
	cr = l0 + 19
	q = cr & -16
	E = *(*int32)(unsafe.Add(a, _consts[134]))
	if E == 0 {
		e = q
		goto b
	}
	cs = 0 - q
	if uint32(l0) <= 16777196 {
		goto G
	}
	aj = 31
H:
	cv = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[135])))
	if cv == 0 {
		goto I
	}
	cx = 0
	if aj != 31 {
		goto J
	}
	cy = cx
K:
	F = cv
	aX = cx
	aY = q << (uint(cy) % 32)
	aZ = cs
	cz = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a0 = e7&-8 - q
	if uint32(aZ) <= uint32(a0) {
		a1 = aZ
		a2 = cz
		goto s
	}
	if a0 != 0 {
		a1 = a0
		a2 = F
		goto s
	}
	cD = F
	cE = 0
	cF = F
M:
	ak = cD
	al = cE
	cG = cF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aC = e9&-8 - q
	fa = base.B2i32(uint32(aC) < uint32(al))
	if uint32(aC) < uint32(al) {
		goto O
	}
	bc = al
P:
	if uint32(aC) < uint32(al) {
		goto Q
	}
	bd = cG
R:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if cH != 0 {
		goto S
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	be = fb
T:
	if be != 0 {
		ak = be
		al = bc
		cG = bd
		goto N
	}
	k = bc
	i = bd
U:
	if i == 0 {
		e = q
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(fc-q) <= uint32(k) {
		e = q
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i != aD {
		goto V
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cJ != 0 {
		goto W
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cK == 0 {
		goto X
	}
	cL = cK
	cM = i + 16
Y:
	an = cL
	ao = cM
	G = an
	bf = ao
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cN != 0 {
		an = cN
		ao = G + 20
		G = an
		bf = ao
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cO != 0 {
		an = cO
		ao = G + 16
		G = an
		bf = ao
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	t = G
u:
	if am == 0 {
		ab = E
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eG = eF << 2
	fZ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[135])))
	if fZ == i {
		goto Z
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if i == f0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = t
ab:
	if t == 0 {
		ab = E
		goto g
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = am
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bG != 0 {
		goto ad
	}
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bH == 0 {
		ab = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = t
	ab = E
g:
	if uint32(k) <= 15 {
		goto af
	}
	f = i + q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k | 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q | 3
	*(*int32)(unsafe.Add(a, uint32(f+k))) = k
	if uint32(k) <= 255 {
		goto ag
	}
	if uint32(k) <= 16777215 {
		goto ah
	}
	ac = 31
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bK = ac << 2
	eP = int32(1) << (uint(ac) % 32)
	if ab&eP == 0 {
		goto aj
	}
	if ac != 31 {
		goto ak
	}
	eQ = 0
al:
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[135])))
	P = f3
	bL = k << (uint(eQ) % 32)
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if f4&-8 == k {
		goto an
	}
	eR = P + int32(uint32(bL)>>29)&4
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	if eS != 0 {
		P = eS
		bL = bL << 1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(eR+16))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
h:
	x = i + 8
a:
	m.G0 = au + 16
	m.StepsLeft = b
	return x
D:
	bS = *(*int32)(unsafe.Add(a, _consts[137]))
	if bS == 0 {
		goto ao
	}
	bW = bS
ap:
	bX = 28037648
	*(*int32)(unsafe.Add(a, _consts[138])) = bX
	*(*int32)(unsafe.Add(a, _consts[139])) = bX
	*(*int32)(unsafe.Add(a, _consts[140])) = bW
	*(*int32)(unsafe.Add(a, _consts[141])) = -1
	aM = 11760
	*(*int32)(unsafe.Add(a, _consts[142])) = aM
	*(*int32)(unsafe.Add(a, _consts[143])) = aM
	*(*int32)(unsafe.Add(a, _consts[144])) = aM
	l = -256
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = l + 28037452
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145]))) = bY
	bZ = l + 28037444
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146]))) = bZ
	b0 = l + 28037460
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))) = bY
	b1 = l + 28037468
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))) = b1
	b2 = l + 32
	if b2 != 0 {
		l = b2
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 56
	e1 = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[154])) = e1
	b3 = 28037656
	*(*int32)(unsafe.Add(a, _consts[133])) = b3
	*(*int32)(unsafe.Add(a, _consts[155])) = 11696
	*(*int32)(unsafe.Add(a, _consts[156])) = 11697
	B = b3
	goto E
ao:
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[157])) = bT
	*(*int64)(unsafe.Add(a, _consts[158])) = -1
	*(*int32)(unsafe.Add(a, _consts[159])) = bT
	bU = (au+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[137])) = bU
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[160])) = bV
	*(*int32)(unsafe.Add(a, _consts[161])) = bV
	bW = bU
	goto ap
k:
	if ag == 0 {
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eV = eU << 2
	f5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[135])))
	if f5 == h {
		goto ar
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if h == f6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
at:
	if u == 0 {
		goto i
	}
au:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ag
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bM != 0 {
		goto av
	}
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bN == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = u
i:
	if uint32(v) <= 15 {
		goto ax
	}
	bO = h + p
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = v | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(v+bO))) = v
	if C != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, _consts[162])) = bO
	*(*int32)(unsafe.Add(a, _consts[136])) = v
aA:
	x = h + 8
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	fI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fI + n
	ee = -8
	ef = 15
	bx = g + (ee-g)&ef
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = e | 3
	j = bm + (ee-bm)&ef
	c = e + bx
	aJ = j - c
	fJ = *(*int32)(unsafe.Add(a, _consts[133]))
	if fJ == j {
		goto aC
	}
	fM = *(*int32)(unsafe.Add(a, _consts[162]))
	if fM == j {
		goto aD
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aq&3 == 1 {
		goto aE
	}
	es = aq
	et = j
	s = aJ
aF:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = es & -2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 1
	if uint32(s) <= 255 {
		goto aG
	}
	if uint32(s) <= 16777215 {
		goto aH
	}
	aa = 31
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bE = aa << 2
	ez = *(*int32)(unsafe.Add(a, _consts[134]))
	eA = int32(1) << (uint(aa) % 32)
	if ez&eA == 0 {
		goto aJ
	}
	if aa != 31 {
		goto aK
	}
	eB = 0
aL:
	fX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[135])))
	O = fX
	bF = s << (uint(eB) % 32)
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fY&-8 == s {
		goto aN
	}
	eC = O + int32(uint32(bF)>>29)&4
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	if eD != 0 {
		O = eD
		bF = bF << 1
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(eC+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
f:
	x = bx + 8
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	x = 0
	goto a
d:
	fn = 28037580
	fo = *(*int32)(unsafe.Add(a, _consts[144]))
	bl = fo + n
	*(*int32)(unsafe.Add(a, _consts[144])) = bl
	fp = *(*int32)(unsafe.Add(a, _consts[143]))
	if uint32(fp) < uint32(bl) {
		goto aO
	}
aP:
	d = *(*int32)(unsafe.Add(a, _consts[133]))
	if d != 0 {
		goto aQ
	}
	dz = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(dz) <= uint32(g) {
		goto aR
	}
	dA = 0
aS:
	if dA == 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, _consts[142])) = n
	*(*int32)(unsafe.Add(a, _consts[138])) = g
	*(*int32)(unsafe.Add(a, _consts[141])) = -1
	fq = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[140])) = fq
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
	o = -256
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = o + 28037452
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145]))) = dB
	dC = o + 28037444
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))) = dC
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))) = dC
	dD = o + 28037460
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))) = dD
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))) = dB
	dE = o + 28037468
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149]))) = dE
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))) = dD
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151]))) = dE
	dF = o + 32
	if dF != 0 {
		o = dF
		goto aV
	}
	dG = (-8 - g) & 15
	dH = g + dG
	dI = 56
	dJ = n - dI
	dK = dJ - dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dK | 1
	fr = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[154])) = fr
	*(*int32)(unsafe.Add(a, _consts[155])) = dK
	*(*int32)(unsafe.Add(a, _consts[133])) = dH
	*(*int32)(unsafe.Add(a, uint32(g+dJ)+4)) = dI
l:
	eb = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(eb) <= uint32(e) {
		goto j
	}
	fH = 28037172
	bw = *(*int32)(unsafe.Add(a, _consts[133]))
	ec = bw + e
	ed = eb - e
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ed | 1
	*(*int32)(unsafe.Add(a, _consts[155])) = ed
	*(*int32)(unsafe.Add(a, _consts[133])) = ec
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = e | 3
	x = bw + 8
	goto a
v:
	if 2147483646 < uint32(A) {
		goto j
	}
	if A == 0 {
		goto aW
	}
	dr = 16
	ds = int32(uint32(A) >> (uint(dr) % 32))
	dt = 0
	if A-ds<<(uint(dr)%32)|base.B2i32(A < dt) == dt {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fl = 28037592
	fm = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = fm | 4
	goto v
aY:
	if U != -1 {
		g = U
		n = H
		goto d
	}
	goto c
X:
	t = 0
	goto u
aZ:
	u = 0
	goto k
b:
	ap = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(e) <= uint32(ap) {
		goto a0
	}
	bg = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(e) < uint32(bg) {
		goto a1
	}
	cW = e + 71
	fe = *(*int32)(unsafe.Add(a, _consts[137]))
	if fe != 0 {
		goto a2
	}
	bh = 65536
	*(*int32)(unsafe.Add(a, _consts[157])) = bh
	*(*int64)(unsafe.Add(a, _consts[158])) = -1
	*(*int32)(unsafe.Add(a, _consts[159])) = bh
	*(*int32)(unsafe.Add(a, _consts[137])) = (au+12)&-16 ^ 1431655768
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[160])) = cX
	*(*int32)(unsafe.Add(a, _consts[161])) = cX
	bi = bh
a3:
	cY = cW + bi
	cZ = 0 - bi
	A = cY & cZ
	if uint32(A) <= uint32(e) {
		goto a4
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[164]))
	if c0 == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[144]))
	c2 = c1 + A
	if base.B2i32(uint32(c1) < uint32(c2))&base.B2i32(uint32(c2) <= uint32(c0)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	x = 0
	goto a
F:
	Q = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(l0) < 11 {
		goto a5
	}
	p = (l0 + 19) & 496
a6:
	b4 = 3
	av = int32(uint32(p) >> (uint(b4) % 32))
	aw = int32(uint32(Q) >> (uint(av) % 32))
	if aw&b4 != 0 {
		goto a7
	}
	C = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(p) <= uint32(C) {
		e = p
		goto b
	}
	if aw != 0 {
		goto a8
	}
	aT = *(*int32)(unsafe.Add(a, _consts[134]))
	if aT == 0 {
		e = p
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aT)<<2)+uint32(_consts[135])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = aU
	h = aU
	v = e4&-8 - p
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if cg == 0 {
		goto ba
	}
	az = cg
bb:
	e5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = e5&-8 - p
	e6 = base.B2i32(uint32(aA) < uint32(v))
	if uint32(aA) < uint32(v) {
		goto bc
	}
	ci = v
bd:
	if uint32(aA) < uint32(v) {
		goto be
	}
	cj = h
bf:
	aV = az
	h = cj
	v = ci
	goto a9
a5:
	p = 16
	goto a6
a7:
	b5 = 1
	b6 = aw&b5 | av ^ b5
	ad = b6 << 3
	b7 = ad + 28037188
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[166])))
	aN = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if b7 == aN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[166]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b7
bh:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ad | 3
	b8 = ad + ax
	e2 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = e2 | 1
	x = ax + 8
	goto a
bg:
	*(*int32)(unsafe.Add(a, _consts[165])) = Q & base.I32_rotl(int32(-2), b6)
	goto bh
a8:
	b9 = int32(2) << (uint(av) % 32)
	ca = base.I32_ctz(int32(int64(b9)|int64(0-b9)) & (aw << (uint(av) % 32)))
	ae = ca << 3
	cb = ae + 28037188
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[166])))
	aO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cb == aO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[166]))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cb
	aP = Q
bj:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p | 3
	aQ = ae - p
	*(*int32)(unsafe.Add(a, uint32(af+ae))) = aQ
	cd = af + p
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aQ | 1
	if C != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, _consts[162])) = cd
	*(*int32)(unsafe.Add(a, _consts[136])) = aQ
	x = af + 8
	goto a
bi:
	cc = Q & base.I32_rotl(int32(-2), ca)
	*(*int32)(unsafe.Add(a, _consts[165])) = cc
	aP = cc
	goto bj
bk:
	aR = C & -8
	ce = aR + 28037188
	ay = *(*int32)(unsafe.Add(a, _consts[162]))
	cf = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if aP&cf == 0 {
		goto bm
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[166])))
	aS = e3
bn:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[166]))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aS
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(aP) | int64(cf))
	aS = ce
	goto bn
bo:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h != aB {
		goto bp
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cl != 0 {
		goto bq
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cm == 0 {
		goto aZ
	}
	cn = cm
	co = h + 16
br:
	ah = cn
	ai = co
	D = ah
	aW = ai
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if cp != 0 {
		ah = cp
		ai = D + 20
		D = ah
		aW = ai
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cq != 0 {
		ah = cq
		ai = D + 16
		D = ah
		aW = ai
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	u = D
	goto k
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if ch == 0 {
		goto bo
	}
	az = ch
	goto bb
bc:
	ci = aA
	goto bd
be:
	cj = az
	goto bf
bp:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ck
	u = aB
	goto k
bq:
	cn = cl
	co = h + 20
	goto br
G:
	ct = base.I32_clz(int32(uint32(cr) >> 8))
	cu = 1
	aj = int32(uint32(q)>>(uint(38-ct)%32))&cu - ct<<(uint(cu)%32) + 62
	goto H
y:
	if a6|a8 == 0 {
		goto bs
	}
	ba = a6
	bb = a8
bt:
	if ba == 0 {
		k = a7
		i = bb
		goto U
	}
	cD = ba
	cE = a7
	cF = bb
	goto M
I:
	cw = 0
	a6 = cw
	a7 = cs
	a8 = cw
	goto y
J:
	cy = 25 - int32(uint32(aj)>>1)
	goto K
bu:
	a6 = a5
	a7 = a1
	a8 = a2
	goto y
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(aY)>>29)&4)+16))
	if a3 == a4 {
		goto bv
	}
	cA = a3
bw:
	if a3 != 0 {
		goto bx
	}
	a5 = aX
by:
	if a4 != 0 {
		F = a4
		aX = a5
		aY = aY << 1
		aZ = a1
		cz = a2
		goto L
	}
	goto bu
bv:
	cA = aX
	goto bw
bx:
	a5 = cA
	goto by
bs:
	a9 = 0
	cB = int32(2) << (uint(aj) % 32)
	cC = int32(int64(cB)|int64(a9-cB)) & E
	if cC == a9 {
		e = q
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cC)<<2)+uint32(_consts[135])))
	ba = e8
	bb = a9
	goto bt
O:
	bc = aC
	goto P
Q:
	bd = ak
	goto R
S:
	be = cH
	goto T
V:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cI
	t = aD
	goto u
W:
	cL = cJ
	cM = i + 20
	goto Y
a0:
	R = *(*int32)(unsafe.Add(a, _consts[162]))
	aE = ap - e
	if 16 <= uint32(aE) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap | 3
	cQ = R + ap
	fd = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = fd | 1
	cR = 0
	cS = cR
	cT = cR
bA:
	*(*int32)(unsafe.Add(a, _consts[136])) = cS
	*(*int32)(unsafe.Add(a, _consts[162])) = cT
	x = R + 8
	goto a
bz:
	cP = R + e
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aE | 1
	*(*int32)(unsafe.Add(a, uint32(R+ap))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e | 3
	cS = aE
	cT = cP
	goto bA
a1:
	cU = e + B
	cV = bg - e
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cV | 1
	*(*int32)(unsafe.Add(a, _consts[133])) = cU
	*(*int32)(unsafe.Add(a, _consts[155])) = cV
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e | 3
	x = B + 8
	goto a
a2:
	ff = *(*int32)(unsafe.Add(a, _consts[157]))
	bi = ff
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	x = 0
	goto a
w:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if fg&4 != 0 {
		goto v
	}
	if B != 0 {
		goto bB
	}
bC:
	T = base.MemorySize(m) << 16
	if T == -1 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[159]))
	c6 = c5 - 1
	if c6&T != 0 {
		goto bD
	}
	y = A
bE:
	if base.B2i32(uint32(y) <= uint32(e))|base.B2i32(2147483646 < uint32(y)) != 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[164]))
	if c7 != 0 {
		goto bF
	}
bG:
	if y == 0 {
		goto bH
	}
	da = 16
	db = int32(uint32(y) >> (uint(da) % 32))
	dc = 0
	if y-db<<(uint(da)%32)|base.B2i32(y < dc) == dc {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.B2i32(V == -1)|base.B2i32(uint32(e+72) <= uint32(I)) == 0 {
		goto bJ
	}
	if V != -1 {
		g = V
		n = I
		goto d
	}
	goto c
bK:
	H = (cY - bg) & cZ
	if 2147483646 < uint32(H) {
		goto c
	}
	if H == 0 {
		goto bL
	}
	de = 16
	df = int32(uint32(H) >> (uint(de) % 32))
	dg = 0
	if H-df<<(uint(de)%32)|base.B2i32(H < dg) == dg {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	S = 28037596
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c3) <= uint32(B) {
		goto bO
	}
bP:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c4 != 0 {
		S = c4
		goto bN
	}
	goto bC
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(B) < uint32(c3+fh) {
		goto bK
	}
	goto bP
bD:
	y = A - T + (T+c6)&(0-c5)
	goto bE
bF:
	c8 = *(*int32)(unsafe.Add(a, _consts[144]))
	c9 = c8 + y
	if base.B2i32(uint32(c9) <= uint32(c8))|base.B2i32(uint32(c7) < uint32(c9)) != 0 {
		goto c
	}
	goto bG
m:
	if aF != T {
		V = aF
		I = y
		goto z
	}
	g = T
	n = y
	goto d
bH:
	aF = base.MemorySize(m) << 16
	goto m
bI:
	dd = base.MemoryGrow(m, db)
	a = m.M
	if dd != -1 {
		aF = dd << 16
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	aF = -1
	goto m
n:
	fi = *(*int32)(unsafe.Add(a, uint32(S)))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if U == fi+fj {
		goto aY
	}
	V = U
	I = H
	goto z
bL:
	U = base.MemorySize(m) << 16
	goto n
bM:
	dh = base.MemoryGrow(m, df)
	a = m.M
	if dh != -1 {
		U = dh << 16
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	U = -1
	goto n
bJ:
	di = *(*int32)(unsafe.Add(a, _consts[157]))
	W = (di + (cW - I)) & (0 - di)
	if 2147483646 < uint32(W) {
		goto bQ
	}
	if W == 0 {
		goto bR
	}
	dj = 16
	dk = int32(uint32(W) >> (uint(dj) % 32))
	dl = 0
	if W-dk<<(uint(dj)%32)|base.B2i32(W < dl) == dl {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	g = V
	n = I
	goto d
o:
	if bj != -1 {
		goto bT
	}
	dn = 0
	aG = dn - I
	if aG == dn {
		goto p
	}
	do = 16
	dp = int32(uint32(aG) >> (uint(do) % 32))
	dq = 0
	if aG-dp<<(uint(do)%32)|base.B2i32(aG < dq) == dq {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	bj = base.MemorySize(m) << 16
	goto o
bS:
	dm = base.MemoryGrow(m, dk)
	a = m.M
	if dm != -1 {
		bj = dm << 16
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	bj = -1
	goto o
bT:
	g = V
	n = W + I
	goto d
p:
	goto c
bU:
	fk = base.MemoryGrow(m, dp)
	a = m.M
	if fk != -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	goto p
q:
	bk = base.MemorySize(m) << 16
	if base.B2i32(X == -1)|base.B2i32(bk == -1)|base.B2i32(uint32(bk) <= uint32(X)) != 0 {
		goto j
	}
	dv = bk - X
	if uint32(dv) <= uint32(e+56) {
		goto j
	}
	g = X
	n = dv
	goto d
aW:
	X = base.MemorySize(m) << 16
	goto q
aX:
	du = base.MemoryGrow(m, ds)
	a = m.M
	if du != -1 {
		X = du << 16
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 48
	X = -1
	goto q
aO:
	*(*int32)(unsafe.Add(a, _consts[143])) = bl
	goto aP
r:
	fw = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(g) < uint32(fw) {
		goto bV
	}
bW:
	J = 28037596
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if g+n != bm {
		goto bY
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if fx&8 == 0 {
		goto aB
	}
bZ:
	aH = 28037596
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(dQ) <= uint32(d) {
		goto b1
	}
b2:
	fz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = fz
	goto b0
b3:
	if base.B2i32(uint32(g) <= uint32(d))|base.B2i32(uint32(d) < uint32(dw)) != 0 {
		goto r
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fs&8 != 0 {
		goto r
	}
	dL = (-8 - d) & 15
	dM = d + dL
	ft = 28037160
	fu = *(*int32)(unsafe.Add(a, _consts[155]))
	dN = fu + n
	dO = dN - dL
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dO | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = n + dx
	fv = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[154])) = fv
	*(*int32)(unsafe.Add(a, _consts[155])) = dO
	*(*int32)(unsafe.Add(a, _consts[133])) = dM
	*(*int32)(unsafe.Add(a, uint32(d+dN)+4)) = 56
	goto l
aQ:
	Y = 28037596
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Y)))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if g == dw+dx {
		goto b3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dy != 0 {
		Y = dy
		goto b4
	}
	goto r
aR:
	dA = dz
	goto aS
aT:
	*(*int32)(unsafe.Add(a, _consts[139])) = g
	goto aU
bV:
	*(*int32)(unsafe.Add(a, _consts[139])) = g
	goto bW
bY:
	dP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dP != 0 {
		J = dP
		goto bX
	}
	goto bZ
b5:
	dR = 15
	dS = (-8 - g) & dR
	dT = g + dS
	dU = 56
	dV = n - dU
	dW = dV - dS
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dW | 1
	*(*int32)(unsafe.Add(a, uint32(g+dV)+4)) = dU
	dX = aI + (55-aI)&dR - 63
	if uint32(dX) < uint32(d+16) {
		goto b6
	}
	w = dX
b7:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 35
	fA = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[154])) = fA
	*(*int32)(unsafe.Add(a, _consts[155])) = dW
	*(*int32)(unsafe.Add(a, _consts[133])) = dT
	fB = 28037604
	f9 = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = f9
	fC = 28037596
	ga = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ga
	*(*int32)(unsafe.Add(a, _consts[167])) = w + 8
	*(*int32)(unsafe.Add(a, _consts[142])) = n
	*(*int32)(unsafe.Add(a, _consts[138])) = g
	*(*int32)(unsafe.Add(a, _consts[163])) = 0
	bn = w + 36
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 7
	dY = bn + 4
	if uint32(dY) < uint32(aI) {
		bn = dY
		goto b8
	}
	if w == d {
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fD & -2
	z = w - d
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z | 1
	if uint32(z) <= 255 {
		goto b9
	}
	if uint32(z) <= 16777215 {
		goto ca
	}
	Z = 31
cb:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bq = Z << 2
	d4 = *(*int32)(unsafe.Add(a, _consts[134]))
	d5 = int32(1) << (uint(Z) % 32)
	if d4&d5 == 0 {
		goto cc
	}
	if Z != 31 {
		goto cd
	}
	d6 = 0
ce:
	fF = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[135])))
	br = z << (uint(d6) % 32)
	K = fF
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if fG&-8 == z {
		goto cg
	}
	d7 = K + int32(uint32(br)>>29)&4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	if d8 != 0 {
		br = br << 1
		K = d8
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d7+16))) = d
	d9 = K
ch:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d9
	bs = d
	bt = d
	bu = 8
	bv = 12
A:
	*(*int32)(unsafe.Add(a, uint32(bv+d))) = bs
	*(*int32)(unsafe.Add(a, uint32(bu+d))) = bt
	goto l
b1:
	fy = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dQ + fy
	if uint32(d) < uint32(aI) {
		goto b5
	}
	goto b2
b6:
	w = d
	goto b7
b9:
	bo = z & 248
	dZ = bo + 28037188
	d0 = *(*int32)(unsafe.Add(a, _consts[165]))
	d1 = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if d0&d1 == 0 {
		goto ci
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[166])))
	bp = fE
cj:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[166]))) = d
	bs = bp
	bt = dZ
	bu = 12
	bv = 8
	goto A
ci:
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(d0) | int64(d1))
	bp = dZ
	goto cj
ca:
	d2 = base.I32_clz(int32(uint32(z) >> 8))
	d3 = 1
	Z = int32(uint32(z)>>(uint(38-d2)%32))&d3 | d2<<(uint(d3)%32) ^ 62
	goto cb
cg:
	ea = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ea
	bs = K
	bt = 0
	bu = 24
	bv = 12
	goto A
cc:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[135]))) = d
	*(*int32)(unsafe.Add(a, _consts[134])) = int32(int64(d5) | int64(d4))
	d9 = bq + 28037452
	goto ch
cd:
	d6 = 25 - int32(uint32(Z)>>1)
	goto ce
aC:
	*(*int32)(unsafe.Add(a, _consts[133])) = c
	fK = 28037160
	fL = *(*int32)(unsafe.Add(a, _consts[155]))
	eg = fL + aJ
	*(*int32)(unsafe.Add(a, _consts[155])) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eg | 1
	goto f
aD:
	*(*int32)(unsafe.Add(a, _consts[162])) = c
	fN = 28037156
	fO = *(*int32)(unsafe.Add(a, _consts[136]))
	aK = fO + aJ
	*(*int32)(unsafe.Add(a, _consts[136])) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK | 1
	*(*int32)(unsafe.Add(a, uint32(aK+c))) = aK
	goto f
aE:
	eh = aq & -8
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aq) <= 255 {
		goto ck
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if L != j {
		goto cl
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ej != 0 {
		goto cm
	}
	ek = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ek == 0 {
		goto cn
	}
	el = ek
	em = j + 16
co:
	as = em
	at = el
	bz = as
	N = at
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if en != 0 {
		as = N + 20
		at = en
		bz = as
		N = at
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if eo != 0 {
		as = N + 16
		at = eo
		bz = as
		N = at
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	r = N
C:
	if ar == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eq = ep << 2
	fR = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[135])))
	if fR == j {
		goto cp
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if j == fU {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = r
cr:
	if r == 0 {
		goto e
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bA != 0 {
		goto ct
	}
cu:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bB == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = r
e:
	er = j + eh
	fV = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = fV
	et = er
	s = aJ + eh
	goto aF
ck:
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if by != L {
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = by
		*(*int32)(unsafe.Add(a, uint32(by)+12)) = L
		goto e
	}
	fP = 28037148
	fQ = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = fQ & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto e
cl:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ei
	r = L
	goto C
cn:
	r = 0
	goto C
cm:
	el = ej
	em = j + 20
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[135]))) = r
	if r != 0 {
		goto cs
	}
	fS = 28037152
	fT = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = fT & base.I32_rotl(int32(-2), ep)
	goto e
cq:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = r
	goto cr
ct:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = r
	goto cu
aG:
	bC = s & 248
	eu = bC + 28037188
	ev = *(*int32)(unsafe.Add(a, _consts[165]))
	ew = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if ev&ew == 0 {
		goto cv
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[166])))
	bD = fW
cw:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[166]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	goto f
cv:
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(ev) | int64(ew))
	bD = eu
	goto cw
aH:
	ex = base.I32_clz(int32(uint32(s) >> 8))
	ey = 1
	aa = int32(uint32(s)>>(uint(38-ex)%32))&ey | ex<<(uint(ey)%32) ^ 62
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[135]))) = c
	*(*int32)(unsafe.Add(a, _consts[134])) = int32(int64(ez) | int64(eA))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE + 28037452
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto f
aK:
	eB = 25 - int32(uint32(aa)>>1)
	goto aL
aN:
	eE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eE
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[135]))) = t
	if t != 0 {
		goto ac
	}
	eH = E & base.I32_rotl(int32(-2), eF)
	*(*int32)(unsafe.Add(a, _consts[134])) = eH
	ab = eH
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = t
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = t
	goto ae
af:
	eI = k | q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eI | 3
	eJ = eI + i
	f1 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = f1 | 1
	goto h
ag:
	bI = k & 248
	eK = bI + 28037188
	eL = *(*int32)(unsafe.Add(a, _consts[165]))
	eM = int32(1) << (uint(int32(uint32(k)>>3)) % 32)
	if eL&eM == 0 {
		goto cx
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[166])))
	bJ = f2
cy:
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[166]))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	goto h
cx:
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(eL) | int64(eM))
	bJ = eK
	goto cy
ah:
	eN = base.I32_clz(int32(uint32(k) >> 8))
	eO = 1
	ac = int32(uint32(k)>>(uint(38-eN)%32))&eO | eN<<(uint(eO)%32) ^ 62
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[135]))) = f
	*(*int32)(unsafe.Add(a, _consts[134])) = int32(int64(eP) | int64(ab))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bK + 28037452
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	goto h
ak:
	eQ = 25 - int32(uint32(ac)>>1)
	goto al
an:
	eT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eT
	goto h
ar:
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[135]))) = u
	if u != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[134])) = aT & base.I32_rotl(int32(-2), eU)
	goto i
as:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = u
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = u
	goto aw
ax:
	eW = v | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eW | 3
	eX = eW + h
	f7 = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = f7 | 1
	goto aA
ay:
	bP = C & -8
	eY = bP + 28037188
	aL = *(*int32)(unsafe.Add(a, _consts[162]))
	eZ = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if eZ&Q == 0 {
		goto cz
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[166])))
	bQ = f8
cA:
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[166]))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eY
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bQ
	goto az
cz:
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(Q) | int64(eZ))
	bQ = eY
	goto cA
}
