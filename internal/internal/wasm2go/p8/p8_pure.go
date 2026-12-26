package p8

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p7"
	"math"
	"unsafe"
)

func Fn143(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cc, jI, c, an, aW, ek, el, em, cd, E, aX, en, aY, ce, C, eo int32
	var cf, aZ, f, K, L, cg, ch, ci, ep, jJ, eq, a0, er, jK, es, cj int32
	var ck, a1, a2, et, eu, ev, ew, ex, ao, ap, U, jL, cl, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, cm, aq, a3, cn, a4, co, a5 int32
	var cp, cq, cr, ar, cs, as, ct, cu, cv, V, cw, cx, cy, eK, cz, eL int32
	var cA, W, X, N, cB, jM, eM, eN, eO, cC, eP, cD, cE, cF, eQ, eR int32
	var eS, eT, eU, eV, jN, eW, eX, D, at, cG, cH, t, a6, O, a7, k int32
	var au, av, a8, cI, eY, eZ, jO, e0, cJ, e1, e2, aw, a9, jP, ba, bb int32
	var e3, e4, cK, e5, cL, e6, P, ax, ay, e7, e8, e9, o, fa, cM, fb int32
	var fc, cN, F, fd, fe, ff, az, bc, fg, fh, cO, aA, fi, fj, fk, fl int32
	var bd, be, bf, Y, fm, cP, p, G, u, cQ, fn, aB, fo, H, fp, fq int32
	var fr, jQ, I, fs, aC, jR, ft, fu, cR, cS, cT, cU, cV, cW, fv, jS int32
	var jT, aD, Q, cX, v, jU, cY, cZ, fw, bg, jV, c0, fx, fy, jW, fz int32
	var jX, fA, fB, fC, fD, fE, fF, c1, c2, n, fG, jY, bh, fH, bi, jZ int32
	var c3, j0, j1, fI, fJ, R, j2, fK, j3, c4, Z, j4, fL, fM, fN, fO int32
	var bj, aE, fP, c5, fQ, aF, bk, aG, c6, c7, c8, c9, fR, bl, fS, fT int32
	var j5, j6, j7, fU, fV, j8, da, db, j9, ka, h, fW, kb, kc, dc, fX int32
	var kd, ke, i, kf, kg, e, d, kh, l, ki, fY, fZ, aH, f0, f1, f2 int32
	var f3, bm, kj, bn, kk, dd, de, kl, km, f4, bo, kn, ko, f5, f6, aI int32
	var f7, f8, f9, ga, gb, aa, gc, gd, ge, gf, df, dg, kp, gg, ab, dh int32
	var gh, gi, gj, kq, gk, kr, gl, di, gm, dj, dk, aJ, ac, gn, ks, gp int32
	var gq, kt, bp, dl, dm, gr, ku, gs, dn, do, dp, gt, dq, dr, aK, ad int32
	var gu, kv, gv, gw, kw, bq, ds, dt, gx, kx, gy, du, dv, ky, kz, kA int32
	var kB, dw, gz, gA, gB, ae, gC, gD, gE, gF, gG, dx, gH, w, gI, gJ int32
	var kC, gK, gL, kD, gM, gN, kE, gO, gP, kF, kG, kH, kI, gQ, gR, gS int32
	var gT, br, bs, q, g, r, gU, gV, kJ, gW, gX, kK, gY, gZ, kL, g0 int32
	var g1, kM, g2, g3, kN, aL, g4, kO, kP, kQ, kR, kS, g5, kT, g6, g7 int32
	var dy, dz, kU, kV, g8, bt, bu, g9, ha, aM, dA, kW, kX, kY, kZ, k0 int32
	var bv, af, aN, k1, bw, k2, k3, k4, hb, hc, hd, he, hf, k5, k6, s int32
	var hg, k7, k8, j, k9, hh, bx, hi, dB, hj, hk, hl, dC, dD, la, hm int32
	var dE, hn, by, dF, ho, hp, lb, bz, bA, lc, bB, ld, bC, dG, hq, hr int32
	var hs, ht, le, bD, dH, lf, aO, x, lg, lh, hu, bE, hv, dI, hw, hx int32
	var hy, dJ, dK, li, hz, dL, hA, bF, dM, hB, hC, lj, bG, bH, lk, bI int32
	var ll, bJ, dN, hD, hE, hF, hG, lm, bK, dO, ln, bL, hH, hI, hJ, dP int32
	var aP, S, dQ, lo, hK, lp, lq, y, lr, ls, hL, bM, hM, dR, hN, hO int32
	var hP, dS, dT, lt, hQ, dU, hR, bN, dV, hS, hT, lu, bO, bP, lv, bQ int32
	var lw, bR, dW, hU, hV, hW, hX, lx, bS, dX, ly, bT, bU, dY, z, dZ int32
	var lz, hY, lA, lB, hZ, A, lC, lD, h0, bV, h1, d0, h2, h3, h4, d1 int32
	var d2, lE, h5, d3, h6, bW, d4, h7, h8, lF, bX, bY, lG, bZ, lH, b0 int32
	var d5, h9, ia, ib, ic, lI, b1, d6, lJ, b2, lK, lL, B, J, id, ie int32
	var lM, ig, ih, lN, ii, b3, lO, ij, lP, ik, lQ, il, im, lR, in, lS int32
	var io, ip, b4, b5, b6, b7, b8, aQ, aR, aS, aT, aU, ag, ah, T, ai int32
	var aj, iq, ir, lT, is, it, lU, iu, iv, lV, iw, ix, lW, iy, iz, lX int32
	var b9, ca int32
	var d7, lY, d8, ak, lZ, l2, l3, l4, al, l5, iA, iB, aV, l6, iC, l7 float64
	var l8, iD, l9, iE, iF, am, ma, iG, mb, iH, d9, cb, iI, iJ, iK, iL float64
	var iM, iN, iO, mc, md, ea, me, eb, iP, mf, mg, iQ, mh, mi, ec, iR float64
	var mj, iS, mk, iT, ml, mm, iU, iV, ed, mn, iW, iX, ee, ef, mo, mp float64
	var eg, eh, ei, mq, mr, iY, iZ float64
	var i0, i1, i2, i3, i4, i5, i6, ms, i7, i8, ej, i9, ja, jb, jc, jd int64
	var je, mt, mu, jf, jg, jh, ji, mv, mw, jj, jk, jl, jm, mx, my, jn int64
	var jo, jp, jq, mz, mA, jr, js, jt, ju, mB, mC, jv, jw, jx, jy, mD int64
	var mE, jz, jA, jB, jC, mF, mG, jD, jE, jF, jG, mH, mI, jH int64
	_, _, _, _, _, _ = jM, jR, jY, j4, kj, k1
	cc = 0
	jI = m.G0
	c = jI - 96
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cc
	an = l0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch aW {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aL
	case 9, 10, 11, 12, 13:
		goto D
	default:
	}
	if aW == 32 {
		goto D
	}
	switch aW + -43 {
	case 0:
		goto aM
	default:
	case 2:
		goto aN
	}
aL:
	cd = an
	E = aW
	aX = 0
aO:
	if E == 48 {
		goto aP
	}
	C = cd
	eo = E
aQ:
	cf = 0
	aZ = eo
	f = cf
	K = cf
	L = cf
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = base.I32_extend8_s(aZ)
	if 9 < uint32((aZ+-48)&255) {
		goto aS
	}
	if 8 < uint32(f) {
		goto aT
	}
	ch = K*10 + cg + -48
	ci = L
E:
	ep = 1
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(C+f+ep))))
	aZ = jJ
	f = f + ep
	K = ch
	L = ci
	goto aR
h:
	if l1 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b9
aU:
	iY = *(*float64)(unsafe.Add(a, uint32(c)+56))
	m.G0 = c + 96
	if ca != 0 {
		goto aV
	}
	iZ = iY
aW:
	m.StepsLeft = b
	return iZ
p:
	b9 = l0
	ca = 0
	goto h
D:
	an = an + 1
	goto aK
F:
	el = an + 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if em != 0 {
		cd = el
		E = em
		aX = ek
		goto aO
	}
	goto p
aN:
	ek = 1
	goto F
aM:
	ek = 0
	goto F
aP:
	en = cd
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = en + 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if ce == 48 {
		en = aY
		goto aX
	}
	if ce != 0 {
		C = aY
		eo = ce
		goto aQ
	}
	b9 = aY
	ca = aX
	goto h
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	eq = C + f
	a0 = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = eq + a0
	if uint32(er) <= uint32(C) {
		goto G
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(er+-1))))
	if jK != 48 {
		goto G
	}
	a0 = a0 + -1
	goto aY
aT:
	if 16 < uint32(f) {
		ch = K
		ci = L
		goto E
	}
	ch = K
	ci = L*10 + cg + -48
	goto E
G:
	es = 0
	cj = es - a0
	if aZ&255 == 46 {
		goto aZ
	}
	ck = 0
	D = C
	at = K
	cG = L
	cH = cg
	t = eq
	a6 = f
	O = ck
	a7 = cj
	k = f
	au = f
	av = ck
	a8 = ck
H:
	if cH&-33 == 69 {
		goto a0
	}
	P = l0
	ax = es
	ay = t
q:
	if k != 0 {
		goto a1
	}
	e7 = base.B2i32(E == 48) | base.B2i32(O != 0)
	if e7 != 0 {
		goto a2
	}
	e8 = P
a3:
	if e7 != 0 {
		goto a4
	}
	e9 = 0
a5:
	b9 = e8
	ca = e9
	goto h
aZ:
	a1 = 1
	a2 = f + a1
	et = a2 + C
	eu = int32(*(*int8)(unsafe.Add(a, uint32(et))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2
	ev = 0
	if f == ev {
		goto a6
	}
	ew = 0
	eB = C
	eC = ew
	eD = eu
	eE = f
	eF = ew
	eG = ev
	eH = f
	eI = a2
	eJ = cc
a7:
	aq = eC
	cn = K
	co = L
	cp = eD
	cr = et
	cs = eF
	ct = eG
	cv = cj
	cw = eH
	cy = eJ
	cm = aq
	a3 = cn
	a4 = co
	a5 = cp
	cq = cr
	ar = cs
	as = ct
	cu = cv
	V = cw
	cx = cy
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch cm {
	case 0:
		goto a8
	default:
	}
	eK = ar + 1
	cz = a5 + -48
	if cz != 0 {
		goto a9
	}
	eQ = a3
	eR = a4
	eS = eK
	eT = as
	eU = cu
	eV = V
ba:
	jN = int32(*(*int8)(unsafe.Add(a, uint32(cx)+1)))
	aq = 0
	cn = eQ
	co = eR
	cp = jN
	cr = cx + 1
	cs = eS
	ct = eT
	cv = eU
	cw = eV
	cm = aq
	a3 = cn
	a4 = co
	a5 = cp
	cq = cr
	ar = cs
	as = ct
	cu = cv
	V = cw
	goto I
a6:
	ex = C + f
	ao = eu
	ap = f ^ -1
	U = 0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 48 {
		jL = int32(*(*int8)(unsafe.Add(a, uint32(ex+U+2))))
		ao = jL
		ap = ap + -1
		U = U + 1
		goto bb
	}
	cl = ex + U + 1
	if !(uint32(ao+-49) <= 8) {
		D = C
		at = K
		cG = L
		cH = ao
		t = cl
		a6 = f
		O = U
		a7 = cj
		k = 0
		au = a2
		av = a1
		a8 = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	ey = 1
	ez = ap + ey
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ez
	eA = 0
	eB = cl
	eC = ey
	eD = ao
	eE = ap
	eF = eA
	eG = U
	eH = eA
	eI = ez
	eJ = cl
	goto a7
bc:
	aq = 1
	cy = cq
	cm = aq
	cx = cy
	goto I
bd:
	if as < 0 {
		goto be
	}
	eW = as
bf:
	if V < 0 {
		goto bg
	}
	eX = V
bh:
	D = eB
	at = a3
	cG = a4
	cH = a5
	t = cq
	a6 = eE
	O = ar
	a7 = cu
	k = eX
	au = eI
	av = a1
	a8 = eW
	goto H
a8:
	if 9 < uint32(a5+-48) {
		goto bd
	}
	goto bc
a9:
	eL = 0
	if eL < ar {
		goto bi
	}
	cA = eL
bj:
	W = V
	X = a3
	N = a4
	cB = cA
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB == 0 {
		goto bl
	}
	jM = base.B2i32(W < 9)
	if W < 9 {
		goto bm
	}
	eM = X
bn:
	if W < 17 {
		goto bo
	}
	eN = N
bp:
	if W < 9 {
		goto bq
	}
	eO = eN
br:
	W = W + 1
	X = eM
	N = eO
	cB = cB + -1
	goto bk
bi:
	cA = ar
	goto bj
bl:
	cC = V + cA
	if 8 < cC {
		goto bs
	}
	cD = X*10 + cz
	cE = N
	cF = 0
J:
	eQ = cD
	eR = cE
	eS = cF
	eT = eK + as
	eU = 0
	eV = cC + 1
	goto ba
bm:
	eM = X * 10
	goto bn
bo:
	eN = N * 10
	goto bp
bq:
	eO = N
	goto br
bs:
	eP = 0
	if 16 < uint32(cC) {
		cD = X
		cE = N
		cF = eP
		goto J
	}
	cD = X
	cE = N*10 + cz
	cF = eP
	goto J
be:
	eW = 17
	goto bf
bg:
	eX = 17
	goto bh
a0:
	if E == 48 {
		goto K
	}
	if k != 0 {
		goto K
	}
	if O == 0 {
		goto p
	}
K:
	cI = 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch eY + -43 {
	case 0:
		eZ = cI
		goto L
	default:
		e0 = t + cI
		cJ = eY
		e1 = cI
	case 2:
		goto bt
	}
bu:
	e2 = 0
	if uint32((cJ+-48)&255) <= 9 {
		goto bv
	}
	P = t
	ax = e2
	ay = t
	goto q
L:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	e0 = t + 2
	cJ = jO
	e1 = eZ
	goto bu
bt:
	eZ = 0
	goto L
bv:
	aw = e0
	a9 = cJ
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9&255 == 48 {
		jP = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
		aw = aw + 1
		a9 = jP
		goto bw
	}
	if !(uint32((a9+-49)&255) <= 8) {
		P = t
		ax = e2
		ay = aw
		goto q
	}
	ba = 1
	bb = (a9 + -48) & 255
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = aw + ba
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if !(9 < uint32((e4+-48)&255)) {
		ba = ba + 1
		bb = bb*10 + e4 + -48
		goto bx
	}
	cK = 19999
	if bb < cK {
		goto by
	}
	e5 = cK
bz:
	if 8 < ba {
		goto bA
	}
	cL = e5
bB:
	if e1 != 0 {
		goto bC
	}
	e6 = 0 - cL
bD:
	P = t
	ax = e6
	ay = e3
	goto q
by:
	e5 = bb
	goto bz
bA:
	cL = cK
	goto bB
bC:
	e6 = cL
	goto bD
a1:
	d7 = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d7
	o = ax - a8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	fa = 17
	if k < fa {
		goto bE
	}
	cM = fa
bF:
	if k < 10 {
		ak = d7
		goto bG
	}
	lY = *(*float64)(unsafe.Add(a, uint32(cM<<3)+uint32(_consts[0])))
	d8 = base.F64_add(base.F64_mul(lY, d7), base.F64_convert_i32_u(cG))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d8
	if 15 < uint32(k) {
		al = d8
		goto r
	}
	ak = d8
bG:
	if o == 0 {
		goto c
	}
	if o < 1 {
		goto bH
	}
	if 22 < uint32(o) {
		goto bI
	}
	lZ = *(*float64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(lZ, ak)
c:
	b9 = ay
	ca = aX
	goto h
a2:
	e8 = ay
	goto a3
a4:
	e9 = aX
	goto a5
bE:
	cM = k
	goto bF
r:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cN
	F = o + (k - cM)
	if F < 1 {
		goto bJ
	}
	fd = F & 15
	if fd == 0 {
		iB = al
		goto bK
	}
	l5 = *(*float64)(unsafe.Add(a, uint32(fd<<3)+uint32(_consts[1])))
	iA = base.F64_mul(l5, al)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iA
	iB = iA
bK:
	fe = F & 2147483632
	if fe == 0 {
		p = cN
		goto g
	}
	ff = 0
	if uint32(fe) < 309 {
		goto bL
	}
	aQ = E
	aR = F
	aS = ff
	aT = P
	aU = O
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405312
	ag = aQ
	ah = aR
	T = aS
	ai = aT
	aj = aU
bM:
	if T == 0 {
		goto c
	}
	if ai == 0 {
		goto M
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if iq < 8 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn7238(m, ai)
	a = m.M
	b = m.StepsLeft
bO:
	if ag == 0 {
		goto N
	}
	is = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if is < 8 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn7238(m, ag)
	a = m.M
	b = m.StepsLeft
bQ:
	if ah == 0 {
		goto O
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if iu < 8 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn7238(m, ah)
	a = m.M
	b = m.StepsLeft
bS:
	if T == 0 {
		goto P
	}
	iw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if iw < 8 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn7238(m, T)
	a = m.M
	b = m.StepsLeft
bU:
	if aj == 0 {
		goto Q
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if iy < 8 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn7238(m, aj)
	a = m.M
	b = m.StepsLeft
bW:
	goto c
bH:
	if uint32(o) < 4294967274 {
		al = ak
		goto r
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(8581408-o<<3)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_div(ak, l4)
	goto c
bI:
	if 37-k < o {
		al = ak
		goto r
	}
	fb = 15 - k
	fc = 3
	l2 = *(*float64)(unsafe.Add(a, uint32(fb<<(uint(fc)%32))+uint32(_consts[1])))
	l3 = *(*float64)(unsafe.Add(a, uint32((o-fb)<<(uint(fc)%32))+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(base.F64_mul(l2, ak), l3)
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	ag = b4
	ah = b5
	T = b6
	ai = b7
	aj = b8
	goto bM
g:
	if f != 0 {
		goto bX
	}
	G = k
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	u = k - a7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	if 41 <= k {
		goto bZ
	}
	aD = G
	Q = o
	cX = at
	v = k
R:
	jU = base.I32_div_s(v+8, int32(9))
	cY = 1
	cZ = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jU <= cY {
		goto b1
	}
	fw = 1
	cY = cY << (uint(fw) % 32)
	cZ = cZ + fw
	goto b0
S:
	p = 0
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fg + 55574528
	goto S
bJ:
	if -1 < F {
		p = cN
		goto g
	}
	cO = 0
	aA = cO - F
	fi = aA & 15
	if fi == cO {
		iF = al
		goto b3
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(fi<<3)+uint32(_consts[1])))
	iE = base.F64_div(al, l9)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iE
	iF = iE
b3:
	fj = int32(uint32(aA) >> 4)
	if fj == 0 {
		p = cO
		goto g
	}
	if 511 < uint32(aA) {
		cP = F
		goto s
	}
	if uint32(aA) < 256 {
		fl = 0
		goto b4
	}
	fk = 106
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fk
	fl = fk
b4:
	bd = 8581648
	be = fj
	am = iF
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 0 {
		goto b6
	}
	if be&1 == 0 {
		iG = am
		goto b7
	}
	ma = *(*float64)(unsafe.Add(a, uint32(bd)))
	iG = base.F64_mul(ma, am)
b7:
	bd = bd + 8
	be = int32(uint32(be) >> 1)
	am = iG
	goto b5
bL:
	az = int32(uint32(F) >> 4)
	bc = 8581600
	aV = iB
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) < 2 {
		goto b9
	}
	if az&1 == 0 {
		iC = aV
		goto ca
	}
	l6 = *(*float64)(unsafe.Add(a, uint32(bc)))
	iC = base.F64_mul(l6, aV)
ca:
	az = int32(uint32(az) >> 1)
	bc = bc + 8
	aV = iC
	goto b8
b9:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aV
	i0 = 32
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aV))>>(uint(i0)%64))) + -55574528
	l7 = *(*float64)(unsafe.Add(a, uint32(bc)))
	l8 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	iD = base.F64_mul(l7, l8)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iD
	fg = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(iD)) >> (uint(i0) % 64)))
	fh = fg & 2146435072
	if 2090860544 < uint32(fh) {
		aQ = E
		aR = az
		aS = ff
		aT = P
		aU = O
		goto i
	}
	if uint32(fh) < 2089811969 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405311
	goto S
s:
	b4 = E
	b5 = cP
	b6 = 0
	b7 = P
	b8 = O
	goto j
b6:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = am
	if uint32(aA) < 256 {
		fm = bd
		iH = am
		goto cb
	}
	i1 = base.I64_reinterpret_f64(am)
	bf = base.I32_wrap_i64(int64(uint64(i1) >> 32))
	Y = int32(uint32(bf)>>20) & 2047
	if 106 < uint32(Y) {
		goto t
	}
	if 75 < uint32(Y) {
		goto cc
	}
	if uint32(Y) < 53 {
		cP = bf
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	if 54 < uint32(Y) {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 57671680
t:
	mb = *(*float64)(unsafe.Add(a, uint32(c)+56))
	fm = bf
	iH = mb
cb:
	if base.F64_ne(iH, float64(0)) != 0 {
		p = fl
		goto g
	}
	cP = fm
	goto s
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = int32(-1) << (uint(107-Y) % 32) & base.I32_wrap_i64(i1)
	goto t
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = int32(-1) << (uint(75-Y) % 32) & bf
	goto t
bX:
	G = f
	goto bY
bZ:
	cQ = 18
	if G < cQ {
		goto ce
	}
	fn = cQ
cf:
	aB = fn
	fo = 19
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = fo + -1
	if aB < a6 {
		goto ch
	}
	fp = a6
ci:
	if au < aB {
		goto cj
	}
	fq = fp
ck:
	fr = fq + -1
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+fr))))
	if jQ == 48 {
		aB = fr
		fo = H
		goto cg
	}
	if G < H {
		goto cl
	}
	I = H
cm:
	fs = ax + k - a8 - H
	if 8 < H {
		aD = I
		Q = fs
		cX = at
		v = H
		goto R
	}
	aC = 0
	jR = base.B2i32(aC < I)
	if aC < I {
		goto cn
	}
	ft = aC
co:
	if aC < I {
		goto cp
	}
	fu = 0
cq:
	cR = D
	cS = aC
	cT = ft
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT != 0 {
		goto cs
	}
	cU = cS
	cV = D + au
	cW = fu
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= cW {
		aD = I
		Q = fs
		cX = cU
		v = H
		goto R
	}
	fv = 1
	jS = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	cU = cU*10 + jS + -48
	cV = cV + fv
	cW = cW + fv
	goto ct
ce:
	fn = av | cQ
	goto cf
ch:
	fp = aB
	goto ci
cj:
	fq = aB
	goto ck
cl:
	I = G
	goto cm
cn:
	ft = I
	goto co
cp:
	fu = I
	goto cq
cs:
	jT = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	cR = cR + 1
	cS = cS*10 + jT + -48
	cT = cT + -1
	goto cr
b1:
	m.StepsLeft = b - 1
	bg = Fn144(m, cZ)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = cX
	if aD < 10 {
		goto cu
	}
	c0 = D + 9
	fx = bg
	fy = aD + -9
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	m.StepsLeft = b - 1
	fz = Fn145(m, fx, 10, jW+-48)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	fA = c0 + 1
	fB = fy + -1
	if fB != 0 {
		c0 = fA
		fx = fz
		fy = fB
		goto cv
	}
	fD = aD
	fE = fA + av
	fF = fz
cw:
	c1 = fD
	c2 = fE
	n = fF
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c1 < v {
		goto cy
	}
	fG = 0
	jY = base.B2i32(-1 < Q)
	if -1 < Q {
		goto cz
	}
	bh = fG - Q
cA:
	fH = 0
	if -1 < Q {
		goto cB
	}
	bi = fH
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	c3 = Fn144(m, jZ)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fI = j1<<2 + 8
	if fI == 0 {
		goto cC
	}
	base.MemoryCopy(m, c3+12, n+12, fI)
cC:
	fJ = 1
	m.StepsLeft = b - 1
	R = Fn146(m, c+56, c+84, c+80)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fK = Fn147(m, 1)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	c4 = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+84))
	j4 = base.B2i32(-1 < Z)
	if -1 < Z {
		goto cD
	}
	fL = Z
cE:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fN = 54 - fM
	if -1 < Z {
		goto cF
	}
	fO = 0
cG:
	bj = fO + bh
	aE = Z - p + fM
	if -1022 < aE {
		aF = fN
		bk = fJ
		aG = c4
		goto u
	}
	fP = -1021 - aE
	c5 = fN - fP
	if uint32(aE) < 4294966244 {
		goto cH
	}
	aF = c5
	bk = int32(1) << (uint(fP) % 32)
	aG = c4
u:
	c6 = aF + bj
	c7 = bi + p - fL + aF
	if c6 < c7 {
		goto cI
	}
	c8 = c7
cJ:
	if c8 < bj {
		goto cK
	}
	c9 = bj
cL:
	fR = 0
	if fR < c9 {
		goto cM
	}
	bl = fR
cN:
	fS = c6 - bl
	if bh != 0 {
		goto cO
	}
	da = fK
	db = R
cP:
	if fS < 1 {
		h = db
		goto cQ
	}
	m.StepsLeft = b - 1
	j9 = Fn151(m, db, fS)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	h = j9
cQ:
	fW = c7 - bl
	if bi < 1 {
		dc = c3
		goto cR
	}
	m.StepsLeft = b - 1
	kb = Fn148(m, c3, bi)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	dc = kb
cR:
	fX = bj - bl
	if fW < 1 {
		i = dc
		goto cS
	}
	m.StepsLeft = b - 1
	kd = Fn151(m, dc, fW)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	i = kd
cS:
	if fX < 1 {
		e = da
		goto cT
	}
	m.StepsLeft = b - 1
	kf = Fn151(m, da, fX)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	e = kf
cT:
	m.StepsLeft = b - 1
	d = Fn152(m, h, i)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fZ = ki - fY
	if fZ != 0 {
		f3 = fZ
		goto U
	}
	aH = fY<<2 + 16
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d+aH)))
	f1 = *(*int32)(unsafe.Add(a, uint32(e+aH)))
	if f0 == f1 {
		goto cV
	}
	if uint32(f0) < uint32(f1) {
		goto cW
	}
	f2 = 1
cX:
	bm = f2
cY:
	kj = base.B2i32(u <= v)
	if u <= v {
		goto V
	}
	if 0 < bm {
		goto V
	}
	if l == 0 {
		goto W
	}
cZ:
	q = l
	g = d
	r = 0
b:
	if h == 0 {
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gU < 8 {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn7238(m, h)
	a = m.M
	b = m.StepsLeft
c1:
	if i == 0 {
		goto Y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if gW < 8 {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn7238(m, i)
	a = m.M
	b = m.StepsLeft
c3:
	if e == 0 {
		goto Z
	}
	gY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gY < 8 {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn7238(m, e)
	a = m.M
	b = m.StepsLeft
c5:
	if n == 0 {
		goto aa
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g0 < 8 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn7238(m, n)
	a = m.M
	b = m.StepsLeft
c7:
	if g == 0 {
		goto ab
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if g2 < 8 {
		goto c8
	}
	m.StepsLeft = b - 1
	Fn7238(m, g)
	a = m.M
	b = m.StepsLeft
c9:
	if r != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o + a7
	aL = o + k
	iW = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_ne(iW, float64(0)) != 0 {
		goto da
	}
	g4 = 1
	m.StepsLeft = b - 1
	kO = Fn147(m, g4)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 57671680
	g8 = 0
	bt = kO
	bu = g4
	g9 = -1075
db:
	ha = 1
	aM = g9 - aL + g8 + ha
	m.StepsLeft = b - 1
	dA = Fn147(m, ha)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if aL < 2 {
		goto dc
	}
	m.StepsLeft = b - 1
	kX = Fn148(m, dA, aL+-1)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	bv = bt
	af = kX
ac:
	aN = 0
	k1 = base.B2i32(aN < aM)
	if aN < aM {
		goto dd
	}
	bw = aN - aM
de:
	k2 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	k3 = *(*int32)(unsafe.Add(a, uint32(af+16+k2<<2)))
	m.StepsLeft = b - 1
	k4 = Fn159(m, k3)
	a = m.M
	b = m.StepsLeft
	hb = 0
	if hb < bw {
		goto df
	}
	hc = hb
dg:
	hd = (k4 - hc + 28) & 31
	if aN < aM {
		goto dh
	}
	he = 0
di:
	hf = hd + he
	if hf == 0 {
		s = bv
		goto dj
	}
	m.StepsLeft = b - 1
	k5 = Fn151(m, bv, hf)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	s = k5
dj:
	hg = hd + bw
	if hg == 0 {
		j = af
		goto dk
	}
	m.StepsLeft = b - 1
	k7 = Fn151(m, af, hg)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	j = k7
dk:
	k9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k9 < hh {
		aO = 0
		goto k
	}
	bx = hh + -1
	hi = bx << 2
	dB = 20
	hj = hi + dB
	hk = s + hj
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	dC = j + dB
	dD = dC + hi
	la = *(*int32)(unsafe.Add(a, uint32(dD)))
	hm = la + 1
	dE = base.I32_div_u_s(hl, hm)
	hn = s + dB
	if uint32(hl) < uint32(hm) {
		bB = bx
		goto w
	}
	jc = 0
	by = hn
	dF = dC
	jd = jc
	je = jc
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = int64(*(*uint32)(unsafe.Add(a, uint32(by))))
	mu = int64(*(*uint32)(unsafe.Add(a, uint32(dF))))
	jf = mu*base.I64_extend_i32_u(dE) + je
	jg = mt - (jd + jf&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(by))) = uint32(jg)
	ho = 4
	jh = 32
	hp = dF + ho
	if uint32(hp) <= uint32(dD) {
		by = by + ho
		dF = hp
		jd = int64(uint64(jg)>>(uint(jh)%64)) & 1
		je = int64(uint64(jf) >> (uint(jh) % 64))
		goto dl
	}
	lb = *(*int32)(unsafe.Add(a, uint32(hk)))
	if lb != 0 {
		bB = bx
		goto w
	}
	bz = bx
	bA = hj
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA < 25 {
		goto ad
	}
	lc = *(*int32)(unsafe.Add(a, uint32(s+bA+-4)))
	if lc != 0 {
		goto ad
	}
	bz = bz + -1
	bA = bA + -4
	goto dm
a:
	m.StepsLeft = b
	return float64(0)
cu:
	fC = 9
	fD = fC
	fE = D + av + fC
	fF = bg
	goto cw
l:
	q = br
	g = bs
	r = 1
	goto b
ae:
	q = 0
	g = gT
	r = 1
	goto b
af:
	gR = 1
	gS = gR - l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gS
	q = gS
	g = d
	r = gR
	goto b
ag:
	if u <= v {
		b4 = i
		b5 = e
		b6 = n
		b7 = h
		b8 = d
		goto j
	}
	gQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gQ
	q = 0
	g = d
	r = gQ
	goto b
cy:
	kG = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	m.StepsLeft = b - 1
	kH = Fn145(m, n, 10, kG+-48)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	c1 = c1 + 1
	c2 = c2 + 1
	n = kH
	goto cx
cz:
	bh = fG
	goto cA
cB:
	bi = Q
	goto T
cD:
	fL = c4
	goto cE
cF:
	fO = Z
	goto cG
cH:
	if uint32(aE) < 4294966224 {
		aF = c5
		bk = fJ
		aG = 2146435072
		goto u
	}
	fQ = 1
	aF = c5
	bk = fQ
	aG = fQ << (uint(-1053-aE) % 32)
	goto u
cI:
	c8 = c6
	goto cJ
cK:
	c9 = c8
	goto cL
cM:
	bl = c9
	goto cN
cO:
	m.StepsLeft = b - 1
	fT = Fn148(m, fK, bh)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j6 = Fn149(m, fT, R)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if R == 0 {
		goto ah
	}
	fU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fU < 8 {
		goto dn
	}
	m.StepsLeft = b - 1
	Fn7238(m, R)
	a = m.M
	b = m.StepsLeft
do:
	da = fT
	db = j6
	goto cP
ah:
	goto do
dn:
	fV = fU << 2
	j8 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(R))) = j8
	*(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[2]))) = R
	goto ah
U:
	bm = f3
	goto cY
dp:
	f3 = 0
	goto U
cV:
	if 24 < aH+4 {
		aH = aH + -4
		goto cU
	}
	goto dp
cW:
	f2 = -1
	goto cX
d:
	if h == 0 {
		goto ai
	}
	gI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gI < 8 {
		goto dq
	}
	m.StepsLeft = b - 1
	Fn7238(m, h)
	a = m.M
	b = m.StepsLeft
dr:
	if i == 0 {
		goto aj
	}
	gK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if gK < 8 {
		goto ds
	}
	m.StepsLeft = b - 1
	Fn7238(m, i)
	a = m.M
	b = m.StepsLeft
dt:
	if e == 0 {
		goto ak
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gM < 8 {
		goto du
	}
	m.StepsLeft = b - 1
	Fn7238(m, e)
	a = m.M
	b = m.StepsLeft
dv:
	if w == 0 {
		goto al
	}
	gO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if gO < 8 {
		goto dw
	}
	m.StepsLeft = b - 1
	Fn7238(m, w)
	a = m.M
	b = m.StepsLeft
dx:
	goto T
dy:
	di = d + 20
	gm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dj = di + gm<<2
	dk = dj + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.StepsLeft = b - 1
	ac = Fn159(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+92))) = 32 - ac
	if 10 < uint32(ac) {
		goto dz
	}
	gn = 11 - ac
	if uint32(dk) <= uint32(di) {
		gp = 0
		goto dA
	}
	ks = *(*int32)(unsafe.Add(a, uint32(dj+-8)))
	gp = ks
dA:
	dn = int32(int64(int32(uint32(gp)>>(uint(gn)%32))) | int64(aJ<<(uint(ac+21)%32)))
	do = int32(uint32(aJ) >> (uint(gn) % 32))
am:
	iK = base.F64_reinterpret_i64(base.I64_extend_i32_u(do|1072693248)<<32 | base.I64_extend_i32_u(dn))
	dp = e + 20
	gt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dq = dp + gt<<2
	dr = dq + -4
	aK = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.StepsLeft = b - 1
	ad = Fn159(m, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+88))) = 32 - ad
	if 10 < uint32(ad) {
		goto dB
	}
	gu = 11 - ad
	if uint32(dr) <= uint32(dp) {
		gv = 0
		goto dC
	}
	kv = *(*int32)(unsafe.Add(a, uint32(dq+-8)))
	gv = kv
dC:
	du = int32(int64(int32(uint32(gv)>>(uint(gu)%32))) | int64(aK<<(uint(ad+21)%32)))
	dv = int32(uint32(aK) >> (uint(gu) % 32))
an:
	iL = base.F64_reinterpret_i64(base.I64_extend_i32_u(dv|1072693248)<<32 | base.I64_extend_i32_u(du))
	ky = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dw = (ky-kz)<<5 + (kA - kB)
	if dw < 1 {
		goto dD
	}
	i2 = base.I64_reinterpret_f64(iK)
	i3 = 32
	iM = base.F64_reinterpret_i64(base.I64_extend_i32_u(dw<<20+base.I32_wrap_i64(int64(uint64(i2)>>(uint(i3)%64))))<<(uint(i3)%64) | i2&4294967295)
	iN = iL
dE:
	iO = base.F64_div(iM, iN)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = iO
	if base.F64_le(iO, float64(2)) == 0 {
		goto dF
	}
	if l == 0 {
		goto dG
	}
	i6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i6
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i6
x:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = gB & 2146435072
	if ae != 2145386496 {
		goto dH
	}
	ms = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gB + -55574528
	mf = *(*float64)(unsafe.Add(a, uint32(c)+64))
	mg = *(*float64)(unsafe.Add(a, uint32(c)+56))
	iQ = base.F64_add(mg, base.F64_mul(mf, float64(2.2158278651204453e+276)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iQ
	i7 = base.I64_reinterpret_f64(iQ)
	gC = base.I32_wrap_i64(int64(uint64(i7) >> 32))
	if uint32(gC&2145386496) < 2090860544 {
		goto dI
	}
	if ms == 9218868437227405311 {
		aQ = i
		aR = e
		aS = n
		aT = h
		aU = d
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405311
	w = d
	goto d
y:
	if aG == 0 {
		goto dJ
	}
	if aa&aG == 0 {
		br = l
		bs = d
		goto l
	}
dK:
	gk = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	d9 = base.F64_reinterpret_i64(base.I64_extend_i32_u(gk&2146435072+-54525952) << 32)
	kr = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if kr == 0 {
		cb = d9
		goto ao
	}
	gl = int32(uint32(gk)>>20) & 2047
	if 106 < uint32(gl) {
		cb = d9
		goto ao
	}
	cb = base.F64_mul(d9, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-gl<<20)<<32))
ao:
	iI = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		goto dL
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(cb, iI)
	goto af
ap:
	dh = gg & 2146435072
	if p == 0 {
		goto aq
	}
	if 112197632 < uint32(dh) {
		goto aq
	}
	gh = 0
	if 57671680 < uint32(dh) {
		br = gh
		bs = ab
		goto l
	}
	if u <= v {
		b4 = i
		b5 = e
		b6 = n
		b7 = h
		b8 = ab
		goto j
	}
	gi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gi
	q = gh
	g = ab
	r = gi
	goto b
dM:
	if bm != 0 {
		goto dy
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gc = aa & 1048575
	if l == 0 {
		goto dN
	}
	if gc != 1048575 {
		goto y
	}
	gd = -1
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if p == 0 {
		df = gd
		goto ar
	}
	gf = aa & 2146435072
	if 111149056 < uint32(gf) {
		df = gd
		goto ar
	}
	df = int32(-1) << (uint(107-int32(uint32(gf)>>20)) % 32)
ar:
	if ge != df {
		goto y
	}
	if aa != 2146435071 {
		goto dO
	}
	if ge == -1 {
		aQ = i
		aR = e
		aS = n
		aT = h
		aU = d
		goto i
	}
dO:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dg
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa&2146435072 + 1048576
	br = dg
	bs = d
	goto l
W:
	bn = 1
	kk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l|kk != 0 {
		q = l
		g = d
		r = bn
		goto b
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if de&1048575 != 0 {
		q = dd
		g = d
		r = bn
		goto b
	}
	if uint32(de&2146435072) < 112197633 {
		q = dd
		g = d
		r = bn
		goto b
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if kl != 0 {
		goto dP
	}
	km = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if km < 2 {
		q = dd
		g = d
		r = bn
		goto b
	}
dP:
	f4 = 1
	m.StepsLeft = b - 1
	bo = Fn151(m, d, f4)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f6 = ko - f5
	if f6 != 0 {
		ga = f6
		goto as
	}
	aI = f5<<2 + 16
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bo+aI)))
	f8 = *(*int32)(unsafe.Add(a, uint32(e+aI)))
	if f7 == f8 {
		goto dR
	}
	if uint32(f7) < uint32(f8) {
		goto dS
	}
	f9 = 1
dT:
	gb = f9
dU:
	if 0 < gb {
		gg = de
		ab = bo
		goto ap
	}
	q = 0
	g = bo
	r = f4
	goto b
V:
	if -1 < bm {
		goto dM
	}
	goto W
as:
	gb = ga
	goto dU
dV:
	ga = 0
	goto as
dR:
	if 24 < aI+4 {
		aI = aI + -4
		goto dQ
	}
	goto dV
dS:
	f9 = -1
	goto dT
dN:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gc|kp != 0 {
		goto y
	}
	gg = aa
	ab = d
	goto ap
aq:
	gj = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gj
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh + gj
	if v < u {
		w = ab
		goto d
	}
	gT = ab
	goto ae
dJ:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kq&bk == 0 {
		br = l
		bs = d
		goto l
	}
	goto dK
dL:
	iJ = base.F64_sub(iI, cb)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iJ
	if base.F64_ne(iJ, float64(0)) != 0 {
		goto af
	}
	goto ag
dz:
	if gm < 2 {
		bp = 0
		dl = dk
		goto dW
	}
	gq = dj + -8
	kt = *(*int32)(unsafe.Add(a, uint32(gq)))
	bp = kt
	dl = gq
dW:
	dm = ac + -11
	if dm == 0 {
		dn = bp
		do = aJ
		goto am
	}
	gr = 43 - ac
	if uint32(dl) <= uint32(di) {
		gs = 0
		goto dX
	}
	ku = *(*int32)(unsafe.Add(a, uint32(dl+-4)))
	gs = ku
dX:
	dn = int32(int64(int32(uint32(gs)>>(uint(gr)%32))) | int64(bp<<(uint(dm)%32)))
	do = int32(int64(aJ<<(uint(dm)%32)) | int64(int32(uint32(bp)>>(uint(gr)%32))))
	goto am
dB:
	if gt < 2 {
		bq = 0
		ds = dr
		goto dY
	}
	gw = dq + -8
	kw = *(*int32)(unsafe.Add(a, uint32(gw)))
	bq = kw
	ds = gw
dY:
	dt = ad + -11
	if dt == 0 {
		du = bq
		dv = aK
		goto an
	}
	gx = 43 - ad
	if uint32(ds) <= uint32(dp) {
		gy = 0
		goto dZ
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ds+-4)))
	gy = kx
dZ:
	du = int32(int64(int32(uint32(gy)>>(uint(gx)%32))) | int64(bq<<(uint(dt)%32)))
	dv = int32(int64(aK<<(uint(dt)%32)) | int64(int32(uint32(bq)>>(uint(gx)%32))))
	goto an
dD:
	i4 = base.I64_reinterpret_f64(iL)
	i5 = 32
	iM = iK
	iN = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(i4)>>(uint(i5)%64)))-dw<<20)<<(uint(i5)%64) | i4&4294967295)
	goto dE
z:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -4616189618054758400
	goto x
dF:
	me = *(*float64)(unsafe.Add(a, uint32(c)+72))
	eb = base.F64_mul(me, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = eb
	if l != 0 {
		goto d0
	}
	iP = base.F64_neg(eb)
d1:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = iP
	goto x
dG:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gA != 0 {
		goto d2
	}
	if gz&1048575 != 0 {
		goto z
	}
	mc = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_lt(mc, float64(1)) != 0 {
		ea = float64(0.5)
		goto d3
	}
	md = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ea = base.F64_mul(md, float64(0.5))
d3:
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ea
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_neg(ea)
	goto x
d2:
	if gA != 1 {
		goto z
	}
	if gz == 0 {
		goto ag
	}
	goto z
d0:
	iP = eb
	goto d1
at:
	if base.B2i32(p != fH)|base.B2i32(u != v)|base.B2i32(ae != dx&2146435072) != 0 {
		w = d
		goto d
	}
	iV = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ed = base.F64_sub(iV, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(iV)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ed
	if dx&1048575|l != 0 {
		goto d4
	}
	if jb&4294967295 == 0 {
		goto d5
	}
d4:
	gH = 1
	if base.F64_lt(ed, float64(0.4999999)) != 0 {
		q = l
		g = d
		r = gH
		goto b
	}
	mn = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_gt(mn, float64(0.5000001)) == 0 {
		w = d
		goto d
	}
	q = l
	g = d
	r = gH
	goto b
dH:
	if p == 0 {
		goto au
	}
	if 111149056 < uint32(ae) {
		goto au
	}
	mh = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_le(mh, float64(2.147483647e+09)) == 0 {
		goto d6
	}
	mi = *(*float64)(unsafe.Add(a, uint32(c)+72))
	gE = base.I32_trunc_sat_f64_u(mi)
	gF = 1
	if uint32(gF) < uint32(gE) {
		goto d7
	}
	gG = gF
d8:
	ec = base.F64_convert_i32_u(gG)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ec
	if l != 0 {
		goto d9
	}
	iR = base.F64_neg(ec)
ea:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = iR
d6:
	mj = *(*float64)(unsafe.Add(a, uint32(c)+64))
	i8 = base.I64_reinterpret_f64(mj)
	ej = 32
	iS = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(i8)>>(uint(ej)%64)))-ae+112197632)<<(uint(ej)%64) | i8&4294967295)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = iS
	mk = *(*float64)(unsafe.Add(a, uint32(c)+56))
	iT = base.F64_add(mk, base.F64_mul(iS, base.F64_reinterpret_i64(base.I64_extend_i32_u(ae+-54525952)<<(uint(ej)%64))))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iT
	if base.F64_eq(iT, float64(0)) != 0 {
		goto cZ
	}
	w = d
	goto d
dI:
	gD = gC + 55574528
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gD
	dx = gD
	jb = i7
	goto at
au:
	ml = *(*float64)(unsafe.Add(a, uint32(c)+64))
	mm = *(*float64)(unsafe.Add(a, uint32(c)+56))
	i9 = 32
	iU = base.F64_add(mm, base.F64_mul(ml, base.F64_reinterpret_i64(base.I64_extend_i32_u(ae+-54525952)<<(uint(i9)%64))))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iU
	ja = base.I64_reinterpret_f64(iU)
	dx = base.I32_wrap_i64(int64(uint64(ja) >> (uint(i9) % 64)))
	jb = ja
	goto at
d7:
	gG = gE
	goto d8
d9:
	iR = ec
	goto ea
d5:
	if base.F64_lt(ed, float64(0.24999995)) != 0 {
		gT = d
		goto ae
	}
	w = d
	goto d
ai:
	goto dr
dq:
	gJ = gI << 2
	kC = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(h))) = kC
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[2]))) = h
	goto ai
aj:
	goto dt
ds:
	gL = gK << 2
	kD = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(i))) = kD
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[2]))) = i
	goto aj
ak:
	goto dv
du:
	gN = gM << 2
	kE = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(e))) = kE
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[2]))) = e
	goto ak
al:
	goto dx
dw:
	gP = gO << 2
	kF = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(w))) = kF
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[2]))) = w
	goto al
X:
	goto c1
c0:
	gV = gU << 2
	kJ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(h))) = kJ
	*(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[2]))) = h
	goto X
Y:
	goto c3
c2:
	gX = gW << 2
	kK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(i))) = kK
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2]))) = i
	goto Y
Z:
	goto c5
c4:
	gZ = gY << 2
	kL = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(e))) = kL
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2]))) = e
	goto Z
aa:
	goto c7
c6:
	g1 = g0 << 2
	kM = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(n))) = kM
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[2]))) = n
	goto aa
ab:
	goto c9
c8:
	g3 = g2 << 2
	kN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(g))) = kN
	*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[2]))) = g
	goto ab
v:
	if p == 0 {
		goto c
	}
	mr = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(mr, float64(1.232595164407831e-32))
	goto c
da:
	m.StepsLeft = b - 1
	kQ = Fn146(m, c+56, c+88, c+92)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)+92))
	g5 = 53 - kS
	kT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g6 = kT - p
	g7 = g6 + 1074
	if g5 < g7 {
		goto eb
	}
	dy = g7
ec:
	m.StepsLeft = b - 1
	dz = Fn151(m, kQ, dy+1)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	*(*int32)(unsafe.Add(a, uint32(dz)+20)) = kV | 1
	g8 = dy ^ -1
	bt = dz
	bu = base.B2i32(q == 0)
	g9 = g6
	goto db
eb:
	dy = g5
	goto ec
dc:
	if aL == 1 {
		bv = bt
		af = dA
		goto ac
	}
	m.StepsLeft = b - 1
	kZ = Fn148(m, bt, 1-aL)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	bv = kZ
	af = dA
	goto ac
dd:
	bw = aN
	goto de
df:
	hc = bw
	goto dg
dh:
	he = aM
	goto di
av:
	hJ = 0
	if hJ < G {
		goto ed
	}
	dP = hJ
ee:
	aP = 0
	S = hH
	dQ = hI
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP != aP {
		goto eg
	}
	bU = dP
	dY = D + au
	z = S
	dZ = dQ
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u <= bU {
		goto ei
	}
	lz = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	hY = lz - dZ + -48
	if hY != 0 {
		B = z
		J = hY
		goto e
	}
	lA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if lA != 0 {
		goto ej
	}
	lB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if lB == 1 {
		goto ek
	}
ej:
	hZ = 1
	m.StepsLeft = b - 1
	A = Fn145(m, z, 10, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if lD < h0 {
		b2 = 0
		goto m
	}
	bV = h0 + -1
	h1 = bV << 2
	d0 = 20
	h2 = h1 + d0
	h3 = A + h2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	d1 = j + d0
	d2 = d1 + h1
	lE = *(*int32)(unsafe.Add(a, uint32(d2)))
	h5 = lE + 1
	d3 = base.I32_div_u_s(h4, h5)
	h6 = A + d0
	if uint32(h4) < uint32(h5) {
		bZ = bV
		goto A
	}
	jA = 0
	bW = h6
	d4 = d1
	jB = jA
	jC = jA
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(d4))))
	jD = mG*base.I64_extend_i32_u(d3) + jC
	jE = mF - (jB + jD&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bW))) = uint32(jE)
	h7 = 4
	jF = 32
	h8 = d4 + h7
	if uint32(h8) <= uint32(d2) {
		bW = bW + h7
		d4 = h8
		jB = int64(uint64(jE)>>(uint(jF)%64)) & 1
		jC = int64(uint64(jD) >> (uint(jF) % 64))
		goto el
	}
	lF = *(*int32)(unsafe.Add(a, uint32(h3)))
	if lF != 0 {
		bZ = bV
		goto A
	}
	bX = bV
	bY = h2
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY < 25 {
		goto aw
	}
	lG = *(*int32)(unsafe.Add(a, uint32(A+bY+-4)))
	if lG != 0 {
		goto aw
	}
	bX = bX + -1
	bY = bY + -4
	goto em
en:
	if aO != 0 {
		hH = s
		hI = aO
		goto av
	}
	m.StepsLeft = b - 1
	x = Fn145(m, s, 10, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if lh < hu {
		bL = 0
		goto n
	}
	bE = hu + -1
	hv = bE << 2
	dI = 20
	hw = hv + dI
	hx = x + hw
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dJ = j + dI
	dK = dJ + hv
	li = *(*int32)(unsafe.Add(a, uint32(dK)))
	hz = li + 1
	dL = base.I32_div_u_s(hy, hz)
	hA = x + dI
	if uint32(hy) < uint32(hz) {
		bI = bE
		goto B
	}
	jk = 0
	bF = hA
	dM = dJ
	jl = jk
	jm = jk
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = int64(*(*uint32)(unsafe.Add(a, uint32(bF))))
	my = int64(*(*uint32)(unsafe.Add(a, uint32(dM))))
	jn = my*base.I64_extend_i32_u(dL) + jm
	jo = mx - (jl + jn&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bF))) = uint32(jo)
	hB = 4
	jp = 32
	hC = dM + hB
	if uint32(hC) <= uint32(dK) {
		bF = bF + hB
		dM = hC
		jl = int64(uint64(jo)>>(uint(jp)%64)) & 1
		jm = int64(uint64(jn) >> (uint(jp) % 64))
		goto eo
	}
	lj = *(*int32)(unsafe.Add(a, uint32(hx)))
	if lj != 0 {
		bI = bE
		goto B
	}
	bG = bE
	bH = hw
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH < 25 {
		goto ax
	}
	lk = *(*int32)(unsafe.Add(a, uint32(x+bH+-4)))
	if lk != 0 {
		goto ax
	}
	bG = bG + -1
	bH = bH + -4
	goto ep
k:
	goto en
w:
	m.StepsLeft = b - 1
	ld = Fn153(m, s, j)
	a = m.M
	b = m.StepsLeft
	if ld < 0 {
		aO = dE
		goto k
	}
	bC = hn
	dG = dC
	ji = 0
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = int64(*(*uint32)(unsafe.Add(a, uint32(bC))))
	mw = int64(*(*uint32)(unsafe.Add(a, uint32(dG))))
	jj = mv - (ji + mw)
	*(*uint32)(unsafe.Add(a, uint32(bC))) = uint32(jj)
	hq = 4
	hr = dG + hq
	if uint32(hr) <= uint32(dD) {
		bC = bC + hq
		dG = hr
		ji = int64(uint64(jj)>>32) & 1
		goto eq
	}
	hs = dE + 1
	ht = bB<<2 + 20
	le = *(*int32)(unsafe.Add(a, uint32(s+ht)))
	if le != 0 {
		aO = hs
		goto k
	}
	bD = ht
	dH = bB
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bD < 25 {
		goto ay
	}
	lf = *(*int32)(unsafe.Add(a, uint32(s+bD+-4)))
	if lf != 0 {
		goto ay
	}
	bD = bD + -4
	dH = dH + -1
	goto er
ad:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bz
	bB = bz
	goto w
ay:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dH
	aO = hs
	goto k
es:
	hH = x
	hI = bL
	goto av
n:
	goto es
B:
	m.StepsLeft = b - 1
	ll = Fn153(m, x, j)
	a = m.M
	b = m.StepsLeft
	if ll < 0 {
		bL = dL
		goto n
	}
	bJ = hA
	dN = dJ
	jq = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = int64(*(*uint32)(unsafe.Add(a, uint32(bJ))))
	mA = int64(*(*uint32)(unsafe.Add(a, uint32(dN))))
	jr = mz - (jq + mA)
	*(*uint32)(unsafe.Add(a, uint32(bJ))) = uint32(jr)
	hD = 4
	hE = dN + hD
	if uint32(hE) <= uint32(dK) {
		bJ = bJ + hD
		dN = hE
		jq = int64(uint64(jr)>>32) & 1
		goto et
	}
	hF = dL + 1
	hG = bI<<2 + 20
	lm = *(*int32)(unsafe.Add(a, uint32(x+hG)))
	if lm != 0 {
		bL = hF
		goto n
	}
	bK = hG
	dO = bI
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK < 25 {
		goto az
	}
	ln = *(*int32)(unsafe.Add(a, uint32(x+bK+-4)))
	if ln != 0 {
		goto az
	}
	bK = bK + -4
	dO = dO + -1
	goto eu
ax:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bG
	bI = bG
	goto B
az:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dO
	bL = hF
	goto n
ed:
	dP = G
	goto ee
e:
	if B == 0 {
		goto aA
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if id < 8 {
		goto ev
	}
	m.StepsLeft = b - 1
	Fn7238(m, B)
	a = m.M
	b = m.StepsLeft
ew:
	if j == 0 {
		goto aB
	}
	ig = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ig < 8 {
		goto ex
	}
	m.StepsLeft = b - 1
	Fn7238(m, j)
	a = m.M
	b = m.StepsLeft
ey:
	iX = float64(0)
	if base.F64_ne(iW, iX) != 0 {
		goto ez
	}
	if 1 <= J {
		goto f
	}
	ei = iX
aC:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ei
f:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	io = 2146435072
	ip = lS & io
	if ip == io {
		aQ = i
		aR = e
		aS = 0
		aT = h
		aU = g
		goto i
	}
	if ip != 0 {
		goto v
	}
	mq = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(mq, float64(0)) != 0 {
		b4 = i
		b5 = e
		b6 = 0
		b7 = h
		b8 = g
		goto j
	}
	goto v
eg:
	lo = int32(*(*int8)(unsafe.Add(a, uint32(D+aP))))
	hK = lo - dQ + -48
	if hK != 0 {
		B = S
		J = hK
		goto e
	}
	lp = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if lp != 0 {
		goto eA
	}
	lq = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if lq == 1 {
		B = S
		J = base.B2i32(aP+1 < u)
		goto e
	}
eA:
	m.StepsLeft = b - 1
	y = Fn145(m, S, 10, 0)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	ls = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ls < hL {
		bT = 0
		goto o
	}
	bM = hL + -1
	hM = bM << 2
	dR = 20
	hN = hM + dR
	hO = y + hN
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dS = j + dR
	dT = dS + hM
	lt = *(*int32)(unsafe.Add(a, uint32(dT)))
	hQ = lt + 1
	dU = base.I32_div_u_s(hP, hQ)
	hR = y + dR
	if uint32(hP) < uint32(hQ) {
		bQ = bM
		goto C
	}
	js = 0
	bN = hR
	dV = dS
	jt = js
	ju = js
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = int64(*(*uint32)(unsafe.Add(a, uint32(bN))))
	mC = int64(*(*uint32)(unsafe.Add(a, uint32(dV))))
	jv = mC*base.I64_extend_i32_u(dU) + ju
	jw = mB - (jt + jv&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bN))) = uint32(jw)
	hS = 4
	jx = 32
	hT = dV + hS
	if uint32(hT) <= uint32(dT) {
		bN = bN + hS
		dV = hT
		jt = int64(uint64(jw)>>(uint(jx)%64)) & 1
		ju = int64(uint64(jv) >> (uint(jx) % 64))
		goto eB
	}
	lu = *(*int32)(unsafe.Add(a, uint32(hO)))
	if lu != 0 {
		bQ = bM
		goto C
	}
	bO = bM
	bP = hN
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP < 25 {
		goto aD
	}
	lv = *(*int32)(unsafe.Add(a, uint32(y+bP+-4)))
	if lv != 0 {
		goto aD
	}
	bO = bO + -1
	bP = bP + -4
	goto eC
eD:
	aP = aP + 1
	S = y
	dQ = bT
	goto ef
o:
	goto eD
C:
	m.StepsLeft = b - 1
	lw = Fn153(m, y, j)
	a = m.M
	b = m.StepsLeft
	if lw < 0 {
		bT = dU
		goto o
	}
	bR = hR
	dW = dS
	jy = 0
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = int64(*(*uint32)(unsafe.Add(a, uint32(bR))))
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(dW))))
	jz = mD - (jy + mE)
	*(*uint32)(unsafe.Add(a, uint32(bR))) = uint32(jz)
	hU = 4
	hV = dW + hU
	if uint32(hV) <= uint32(dT) {
		bR = bR + hU
		dW = hV
		jy = int64(uint64(jz)>>32) & 1
		goto eE
	}
	hW = dU + 1
	hX = bQ<<2 + 20
	lx = *(*int32)(unsafe.Add(a, uint32(y+hX)))
	if lx != 0 {
		bT = hW
		goto o
	}
	bS = hX
	dX = bQ
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS < 25 {
		goto aE
	}
	ly = *(*int32)(unsafe.Add(a, uint32(y+bS+-4)))
	if ly != 0 {
		goto aE
	}
	bS = bS + -4
	dX = dX + -1
	goto eF
aD:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bO
	bQ = bO
	goto C
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dX
	bT = hW
	goto o
ei:
	if 0 < dZ {
		goto aF
	}
	lK = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if lK != 0 {
		goto aF
	}
	lL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if lL < 2 {
		B = z
		J = 0
		goto e
	}
aF:
	B = z
	J = -1
	goto e
ek:
	B = z
	J = base.B2i32(bU+1 < u)
	goto e
eG:
	bU = bU + hZ
	dY = dY + hZ
	z = A
	dZ = b2
	goto eh
m:
	goto eG
A:
	m.StepsLeft = b - 1
	lH = Fn153(m, A, j)
	a = m.M
	b = m.StepsLeft
	if lH < 0 {
		b2 = d3
		goto m
	}
	b0 = h6
	d5 = d1
	jG = 0
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(b0))))
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(d5))))
	jH = mH - (jG + mI)
	*(*uint32)(unsafe.Add(a, uint32(b0))) = uint32(jH)
	h9 = 4
	ia = d5 + h9
	if uint32(ia) <= uint32(d2) {
		b0 = b0 + h9
		d5 = ia
		jG = int64(uint64(jH)>>32) & 1
		goto eH
	}
	ib = d3 + 1
	ic = bZ<<2 + 20
	lI = *(*int32)(unsafe.Add(a, uint32(A+ic)))
	if lI != 0 {
		b2 = ib
		goto m
	}
	b1 = ic
	d6 = bZ
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b1 < 25 {
		goto aG
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(A+b1+-4)))
	if lJ != 0 {
		goto aG
	}
	b1 = b1 + -4
	d6 = d6 + -1
	goto eI
aw:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bX
	bZ = bX
	goto A
aG:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d6
	b2 = ib
	goto m
aA:
	goto ew
ev:
	ie = id << 2
	lM = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(B))) = lM
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[2]))) = B
	goto aA
aB:
	goto ey
ex:
	ih = ig << 2
	lN = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(j))) = lN
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[2]))) = j
	goto aB
ez:
	if -1 < J {
		goto eJ
	}
	if bu == 0 {
		goto f
	}
eK:
	mp = *(*float64)(unsafe.Add(a, uint32(c)+56))
	im = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	eg = base.F64_reinterpret_i64(base.I64_extend_i32_u(im&2146435072+-54525952) << 32)
	lR = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if lR == 0 {
		eh = eg
		goto aH
	}
	in = int32(uint32(im)>>20) & 2047
	if 106 < uint32(in) {
		eh = eg
		goto aH
	}
	eh = base.F64_mul(eg, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-in<<20)<<32))
aH:
	ei = base.F64_sub(mp, eh)
	goto aC
eJ:
	if J == 0 {
		goto eL
	}
	if bu != 0 {
		goto f
	}
eM:
	ik = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	ee = base.F64_reinterpret_i64(base.I64_extend_i32_u(ik&2146435072+-54525952) << 32)
	lQ = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if lQ == 0 {
		ef = ee
		goto aI
	}
	il = int32(uint32(ik)>>20) & 2047
	if 106 < uint32(il) {
		ef = ee
		goto aI
	}
	ef = base.F64_mul(ee, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-il<<20)<<32))
aI:
	mo = *(*float64)(unsafe.Add(a, uint32(c)+56))
	ei = base.F64_add(ef, mo)
	goto aC
eL:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b3 = int32(uint32(ii)>>20)&2047 - p
	if 0 < b3 {
		goto eN
	}
	if b3 < -30 {
		goto eO
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ij = 1
	if int32(uint32(lO)>>(uint(ij-b3)%32))&ij == 0 {
		goto f
	}
aJ:
	if bu != 0 {
		goto eK
	}
	goto eM
eN:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if lP&1 == 0 {
		goto f
	}
	goto aJ
eO:
	if int32(uint32(ii)>>(uint(-31-b3)%32))&1 != 0 {
		goto aJ
	}
	goto f
M:
	goto bO
bN:
	ir = iq << 2
	lT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ai))) = lT
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[2]))) = ai
	goto M
N:
	goto bQ
bP:
	it = is << 2
	lU = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ag))) = lU
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[2]))) = ag
	goto N
O:
	goto bS
bR:
	iv = iu << 2
	lV = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ah))) = lV
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[2]))) = ah
	goto O
P:
	goto bU
bT:
	ix = iw << 2
	lW = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(T))) = lW
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[2]))) = T
	goto P
Q:
	goto bW
bV:
	iz = iy << 2
	lX = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(aj))) = lX
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[2]))) = aj
	goto Q
aV:
	iZ = base.F64_neg(iY)
	goto aW
}
func Fn538(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dY, i2, c, B, i3, i4, i5, i6, bU, i7, i8, i9, ja, bV, jb, dZ int32
	var d0, jc, d1, an, jd, d2, aT, C, je, jf, jg, jh, ji, jj, jk, jl int32
	var bW, jm, jn, jo, jp, jq, d3, d4, bX, ao, n, bY, bZ, d5, jr, d6 int32
	var d7, d8, b0, d9, ea, eb, ec, ed, ee, ef, js, eg, eh, jt, ei, ej int32
	var ek, b1, el, em, en, eo, ep, eq, ju, jv, jw, jx, ap, x, jy, aU int32
	var jz, aV, jA, er, aW, jB, b2, O, es, et, eu, ev, b3, ew, ex, ey int32
	var b4, ez, eA, jC, aq, b5, P, jD, ar, jE, jF, eB, eC, b6, as, o int32
	var b7, b8, eD, jG, eE, eF, eG, b9, eH, eI, eJ, eK, eL, eM, eN, jH int32
	var eO, eP, jI, eQ, eR, eS, ca, eT, eU, eV, eW, eX, eY, jJ, jK, jL int32
	var jM, at, y, jN, eZ, e0, e1, jO, z, e2, jP, jQ, jR, e3, jS, jT int32
	var e4, e5, e6, jU, cb, e7, jV, jW, jX, e8, jY, s, jZ, aX, j0, aY int32
	var j1, aZ, j2, cc, Q, e9, fa, fb, fc, cd, fd, fe, ff, ce, fg, fh int32
	var j3, au, fi, j4, fj, j5, cf, cg, ch, j6, a0, ci, j7, j8, e, j9 int32
	var fk, cj, ka, kb, ck, kc, kd, fl, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, cl, kn, fm, ko, kp, kq, kr, ks, fn, kt, fo, ku, a1, kv, kw int32
	var fp, cm, fq, cn, co, a2, D, R, cp, p, l, j, I, av, S, a3 int32
	var J, kx, ky, kz, cq, kA, fr, cr, kB, cs, a4, fs, ct, cu, cv, a5 int32
	var ft, a6, a7, T, f, kC, kD, kE, kF, kG, kH, a8, kI, a9, kJ, fu int32
	var ba, kK, cw, U, fv, fw, fx, fy, cx, fz, fA, fB, cy, fC, fD, kL int32
	var aw, fE, kM, kN, kO, kP, fF, fG, fH, kQ, bb, fI, kR, kS, kT, kU int32
	var kV, K, t, fJ, kW, kX, kY, bc, kZ, bd, k0, be, k1, cz, V, fK int32
	var fL, fM, fN, cA, fO, fP, fQ, cB, fR, fS, k2, ax, W, fT, k3, fU int32
	var k4, k5, k6, cC, fV, fW, k7, bf, k8, bg, k9, fX, bh, la, cD, X int32
	var fY, fZ, f0, f1, cE, f2, f3, f4, cF, f5, f6, lb, ay, Y, lc, f7 int32
	var ld, le, lf, f8, cG, f9, ga, gb, lg, lh, li, lj, lk, gc, ll, bi int32
	var lm, ln, lo, lp, bj, gd, cH, cI, ge, g, lq, bk, lr, ls, cJ, gf int32
	var gg, gh, gi, lt, gj, lu, Z, lv, gk, cK, gl, cL, az, cM, cN, cO int32
	var lw, lx, gm, gn, gp, bl, bm, ly, lz, lA, lB, lC, lD, k, lE, gq int32
	var lF, bn, lG, bo, lH, gr, bp, lI, cP, aa, gs, gt, gu, gv, cQ, gw int32
	var gx, gy, cR, gz, gA, lJ, aA, gB, lK, lL, lM, lN, gC, cS, gD, cT int32
	var aB, cU, cV, cW, lO, lP, gE, gF, gG, bq, br, lQ, lR, lS, gH, lT int32
	var lU, lV, r, lW, gI, lX, bs, lY, bt, lZ, gJ, bu, l2, cX, ab, gK int32
	var gL, gM, gN, cY, gO, gP, gQ, cZ, gR, gS, l3, aC, gT, l4, l5, l6 int32
	var l7, l8, u, l9, c0, ma, mb, mc, gU, gV, ac, ad, bv, md, c1, c2 int32
	var me, mf, gW, mg, mh, c3, aD, gX, mi, mj, mk, ml, mm, mn, aE, gY int32
	var mo, mp, mq, c4, mr, gZ, ms, mt, mu, mv, mw, g0, g1, mx, my, mz int32
	var mA, mB, mC, mD, mE, g2, mF, mG, g3, c5, g4, c6, aF, c7, c8, c9 int32
	var mH, mI, g5, g6, g7, bw, bx, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var g8, mS, mT, mU, mV, g9, mW, mX, da, ha, mY, mZ, m0, aG, hb, hc int32
	var m1, m2, m3, d, hd, he, m4, L, by, hf, hg, hh, bz, hi, hj, db int32
	var hk, m5, hl, m6, m7, hm, m8, m9, na, nb, nc, nd, hn, ne, nf, ng int32
	var nh, ho, ni, hp, nj, hq, nk, nl, nm, hr, nn, dc, dd, aH, aI, ae int32
	var hs, no, ht, np, nq, nr, de, hu, ns, N, df, hv, nt, aJ, nu, hw int32
	var hx, bA, bB, nv, nw, hy, nx, af, ny, hz, hA, hB, nz, nA, dg, hC int32
	var nB, hD, nC, nD, hE, hF, hG, hH, hI, nE, dh, hJ, nF, nG, nH, hK int32
	var aK, nI, nJ, hL, nK, di, hM, hN, dj, dk, hO, hP, nL, q, nM, bC int32
	var nN, bD, nO, hQ, bE, nP, dl, ag, hR, hS, hT, hU, dm, hV, hW, hX int32
	var dn, hY, hZ, nQ, aL, h0, nR, nS, bF, nT, bG, nU, h1, bH, nV, do int32
	var ah, h2, h3, h4, h5, dp, h6, h7, h8, dq, h9, ia, nW, aM, dr, nX int32
	var ib, nY, nZ, A, v, bI, n0, bJ, n1, bK, n2, ic, bL, n3, ds, ai int32
	var id, ie, ig, ih, dt, ii, ij, ik, du, il, im, n4, aN, dv, in, n5 int32
	var n6, h, i, n7, n8, bM, n9, bN, oa, io, bO, ob, dw, aj, ip, iq int32
	var ir, is, dx, it, iu, iv, dy, iw, ix, oc, aO, iy, iz, od, oe, of int32
	var og, oh, E, oi, iA, oj, ok, iB, ol, om, on, oo, op, oq, or, os int32
	var ot, ou, ov, ow, ox, oy, iC, oz, bP, oA, oB, oC, oD, bQ, iD, iE int32
	var oE, bR, oF, dz, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int32
	var oS, aP, oT, oU, oV, dA, oW, iF, iG, oX, oY, oZ, bS, o0, o1, o2 int32
	var o3, o4, o5, o6, o7, o8, aQ, o9, dB, pa, dC, pb, dD, pc, dE, ak int32
	var iH, iI, iJ, iK, dF, iL, iM, iN, dG, iO, iP, pd, aR, al, aS, pe int32
	var iQ, iR, pf, pg, ph, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, iS, pi, pj, pk, pl, pm, F, G, H, pn, iT int32
	var po, pp, pq, pr, ps, pt, pu, iU, pv, iV, pw, iW, px, py, iX, iY int32
	var am, iZ, pz, pA, pB, pC, pD, pE, i0, pF, w, pG, i1, bT, pH, pI int64
	var pJ, pK, dX, pL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ji, jo, jQ, jW, kc, mB, mF, mT, mZ, m2, nl, nC, nG, oe, og, ol
	_, _, _, _, _, _, _, _, _, _, _, _, _ = on, oq, os, oG, oI, oO, oQ, o0, o2, o5, o7, pk, po
	dY = 0
	i2 = m.G0
	c = i2 - 10784
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = dY
	B = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = dY
	i3 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if i3 != 1 {
		goto aA
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[7]))
	bU = i4
aB:
	i7 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if i7 != 1 {
		goto aC
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[9]))
	bV = i8
aD:
	jb = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jb != 0 {
		goto aE
	}
	dZ = 11257108
aF:
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if jc != 0 {
		goto aG
	}
	d1 = 11257388
aH:
	an = *(*int32)(unsafe.Add(a, uint32(d1)))
	jd = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if jd != 0 {
		goto aI
	}
	d2 = 300
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	C = Fn521(m)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	jg = m.T0[jf].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[15]))
	jk = *(*int32)(unsafe.Add(a, _consts[16]))
	jl = *(*int32)(unsafe.Add(a, _consts[17]))
	if aT < 1 {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[18]))
	if bW <= aT {
		goto R
	}
	if B&1 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	jo = Fn3405(m, jn, jm, 8422339, c)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
c:
	m.G0 = c + 10784
	m.StepsLeft = b
	return
aA:
	m.StepsLeft = b - 1
	i5 = Fn182(m, 8425531, 16, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 == 0 {
		bU = i5
		goto aB
	}
a:
	m.StepsLeft = b
	return
aC:
	m.StepsLeft = b - 1
	i9 = Fn182(m, 8413076, 24, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	bV = i9
	goto aD
aE:
	dZ = 11249172
	goto aF
aG:
	d1 = 11249148
	goto aH
aI:
	d2 = 436
	goto aJ
R:
	d3 = 8391302
	d4 = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	bX = d4 & 255
	if bX != 0 {
		goto aL
	}
	x = l0
d:
	if x != 0 {
		eZ = x
		goto S
	}
	if l0&3 == 0 {
		O = l0
		goto g
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if jy != 0 {
		goto aM
	}
	b5 = l0 - l0
aN:
	m.StepsLeft = b - 1
	P = Fn5426(m, l0, b5)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	ar = P
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P+b5) <= uint32(ar) {
		goto aP
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(jF)
	ar = ar + 1
	goto aO
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bW
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8422339, c+16)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto c
aQ:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if jT != 34 {
		goto aR
	}
	e4 = z + 2
	e5 = 34
	m.StepsLeft = b - 1
	e6 = Fn7212(m, e4, e5)
	a = m.M
	b = m.StepsLeft
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if jU == e5 {
		goto aS
	}
	cb = 0
aT:
	if cb != 0 {
		cg = e4
		ch = cb
		goto T
	}
	if B&1 == 0 {
		goto aU
	}
	e7 = 0
	jV = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	jW = Fn3405(m, jV, e7, 8516688, e7)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto c
U:
	if B&1 == 0 {
		goto aV
	}
	e2 = 0
	jP = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	jQ = Fn3405(m, jP, e2, 8516638, e2)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto c
S:
	e0 = 61
	m.StepsLeft = b - 1
	e1 = Fn7212(m, eZ, e0)
	a = m.M
	b = m.StepsLeft
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if jO == e0 {
		goto aW
	}
	z = 0
aX:
	if z != 0 {
		goto aQ
	}
	goto U
aL:
	ao = 0
	m.StepsLeft = b - 1
	n = Fn7211(m, l0, d4)
	a = m.M
	b = m.StepsLeft
	if n == ao {
		ap = ao
		goto h
	}
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if bY != 0 {
		goto aY
	}
	x = n
	goto d
h:
	x = ap
	goto d
aY:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bZ == 0 {
		ap = ao
		goto h
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if d5 != 0 {
		goto aZ
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	d6 = 8
	d7 = jr<<(uint(d6)%32) | bZ
	d8 = bX<<(uint(d6)%32) | bY
	if d7 != d8 {
		goto a0
	}
	x = n
	goto d
aZ:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if ef == 0 {
		ap = ao
		goto h
	}
	js = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if js != 0 {
		goto a1
	}
	eg = 8
	eh = 16
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ei = 24
	ej = ef<<(uint(eg)%32) | bZ<<(uint(eh)%32) | jt<<(uint(ei)%32)
	ek = bY<<(uint(eh)%32) | bX<<(uint(ei)%32) | d5<<(uint(eg)%32)
	if ej != ek {
		goto a2
	}
	x = n
	goto d
a0:
	b0 = n
	d9 = d7
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = b0 + 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b0+2))))
	ec = eb & 255
	if ec == 0 {
		goto a4
	}
	ed = d9<<8&65280 | ec
	if ed != d8 {
		b0 = ea
		d9 = ed
		goto a3
	}
a4:
	if eb&255 != 0 {
		goto a5
	}
	ee = 0
a6:
	x = ee
	goto d
a5:
	ee = ea
	goto a6
a1:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if ju == 0 {
		ap = ao
		goto h
	}
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if jv != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	jw = Fn7231(m, n, d3)
	a = m.M
	b = m.StepsLeft
	x = jw
	goto d
a2:
	b1 = n
	el = ej
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = b1 + 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b1+3))))
	eo = en & 255
	if eo == 0 {
		goto a9
	}
	ep = (el | eo) << 8
	if ep != ek {
		b1 = em
		el = ep
		goto a8
	}
a9:
	if en&255 != 0 {
		goto ba
	}
	eq = 0
bb:
	x = eq
	goto d
ba:
	eq = em
	goto bb
a7:
	m.StepsLeft = b - 1
	jx = Fn7232(m, n, d3)
	a = m.M
	b = m.StepsLeft
	ap = jx
	goto h
i:
	b5 = aq - l0
	goto aN
g:
	es = O + -5
	et = O + -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = 4
	ev = es + eu
	b3 = et + eu
	ew = *(*int32)(unsafe.Add(a, uint32(b3)))
	ex = -2139062144
	if (16843008-ew|ew)&ex == ex {
		es = ev
		et = b3
		goto bc
	}
	ey = ev
	b4 = b3
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = 1
	eA = ey + ez
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if jC != 0 {
		ey = eA
		b4 = b4 + ez
		goto bd
	}
	aq = eA
	goto i
aM:
	aU = l0 + 1
	if aU&3 == 0 {
		O = aU
		goto g
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if jz == 0 {
		aq = aU
		goto i
	}
	aV = l0 + 2
	if aV&3 == 0 {
		O = aV
		goto g
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if jA == 0 {
		aq = aV
		goto i
	}
	er = 3
	aW = l0 + er
	if aW&er == 0 {
		O = aW
		goto g
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if jB == 0 {
		aq = aW
		goto i
	}
	b2 = l0 + 4
	if b2&3 != 0 {
		aq = b2
		goto i
	}
	O = b2
	goto g
aP:
	eB = 8391302
	eC = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	b6 = eC & 255
	if b6 != 0 {
		goto be
	}
	y = P
e:
	m.StepsLeft = b - 1
	Fn5416(m, P)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if y == 0 {
		goto U
	}
	eZ = l0 + (y - P)
	goto S
be:
	as = 0
	m.StepsLeft = b - 1
	o = Fn7211(m, P, eC)
	a = m.M
	b = m.StepsLeft
	if o == as {
		at = as
		goto j
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if b7 != 0 {
		goto bf
	}
	y = o
	goto e
j:
	y = at
	goto e
bf:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if b8 == 0 {
		at = as
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if eD != 0 {
		goto bg
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	eE = 8
	eF = jG<<(uint(eE)%32) | b8
	eG = b6<<(uint(eE)%32) | b7
	if eF != eG {
		goto bh
	}
	y = o
	goto e
bg:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if eN == 0 {
		at = as
		goto j
	}
	jH = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if jH != 0 {
		goto bi
	}
	eO = 8
	eP = 16
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	eQ = 24
	eR = eN<<(uint(eO)%32) | b8<<(uint(eP)%32) | jI<<(uint(eQ)%32)
	eS = b7<<(uint(eP)%32) | b6<<(uint(eQ)%32) | eD<<(uint(eO)%32)
	if eR != eS {
		goto bj
	}
	y = o
	goto e
bh:
	b9 = o
	eH = eF
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = b9 + 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b9+2))))
	eK = eJ & 255
	if eK == 0 {
		goto bl
	}
	eL = eH<<8&65280 | eK
	if eL != eG {
		b9 = eI
		eH = eL
		goto bk
	}
bl:
	if eJ&255 != 0 {
		goto bm
	}
	eM = 0
bn:
	y = eM
	goto e
bm:
	eM = eI
	goto bn
bi:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if jJ == 0 {
		at = as
		goto j
	}
	jK = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if jK != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	jL = Fn7231(m, o, eB)
	a = m.M
	b = m.StepsLeft
	y = jL
	goto e
bj:
	ca = o
	eT = eR
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = ca + 1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ca+3))))
	eW = eV & 255
	if eW == 0 {
		goto bq
	}
	eX = (eT | eW) << 8
	if eX != eS {
		ca = eU
		eT = eX
		goto bp
	}
bq:
	if eV&255 != 0 {
		goto br
	}
	eY = 0
bs:
	y = eY
	goto e
br:
	eY = eU
	goto bs
bo:
	m.StepsLeft = b - 1
	jM = Fn7232(m, o, eB)
	a = m.M
	b = m.StepsLeft
	at = jM
	goto j
aW:
	z = e1
	goto aX
aV:
	e3 = 0
	m.StepsLeft = b - 1
	Fn6840(m, e3, 2, 8516638, e3)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto c
V:
	if uint32(a0) < 5117 {
		goto bt
	}
	j7 = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[j7].(func(*base.Module, int32, int32, int32))(m, 2, 8516738, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto c
T:
	j6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(j6)
	a0 = ch - cg
	ci = cg
	goto V
aR:
	s = z + 1
	if s&3 == 0 {
		Q = s
		goto k
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if jZ != 0 {
		goto bu
	}
	fi = s - s
bv:
	m.StepsLeft = b - 1
	j4 = Fn7216(m, s, 8550228)
	a = m.M
	b = m.StepsLeft
	fj = s + j4
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if j5 != 0 {
		goto bw
	}
	cf = 0
bx:
	if cf == 0 {
		a0 = fi
		ci = s
		goto V
	}
	cg = s
	ch = cf
	goto T
aS:
	cb = e6
	goto aT
aU:
	e8 = 0
	m.StepsLeft = b - 1
	Fn6840(m, e8, 2, 8516688, e8)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto c
l:
	fi = au - s
	goto bv
k:
	e9 = Q + -5
	fa = Q + -4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = 4
	fc = e9 + fb
	cd = fa + fb
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	fe = -2139062144
	if (16843008-fd|fd)&fe == fe {
		e9 = fc
		fa = cd
		goto by
	}
	ff = fc
	ce = cd
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = 1
	fh = ff + fg
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if j3 != 0 {
		ff = fh
		ce = ce + fg
		goto bz
	}
	au = fh
	goto l
bu:
	aX = z + 2
	if aX&3 == 0 {
		Q = aX
		goto k
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if j0 == 0 {
		au = aX
		goto l
	}
	iX = 3
	aY = z + iX
	if aY&iX == 0 {
		Q = aY
		goto k
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if j1 == 0 {
		au = aY
		goto l
	}
	aZ = z + 4
	if aZ&3 == 0 {
		Q = aZ
		goto k
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if j2 == 0 {
		au = aZ
		goto l
	}
	cc = z + 5
	if cc&3 != 0 {
		au = cc
		goto l
	}
	Q = cc
	goto k
bw:
	cf = fj
	goto bx
bt:
	m.StepsLeft = b - 1
	e = Fn5424(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	fk = 5114
	if uint32(fk) < uint32(a0) {
		goto bA
	}
	cj = fk
bB:
	m.StepsLeft = b - 1
	ka = Fn5424(m, 1, cj+7)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cj + 6
	*(*int32)(unsafe.Add(a, uint32(e))) = ka
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = ci
	ck = e + 16
	m.StepsLeft = b - 1
	kc = Fn5312(m, ck, 0, 8427441, c+432)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = ci
	fl = e + 20
	m.StepsLeft = b - 1
	ke = Fn5312(m, fl, 0, 8427440, c+416)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ke
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = kh
	ki = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	kj = m.T0[ki].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj == 0 {
		goto bC
	}
	kl = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[kl].(func(*base.Module, int32, int32))(m, e+32, e+36)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
bD:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cl
	m.StepsLeft = b - 1
	Fn5199(m, 11257152, 8, cl, cl)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fm = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5199(m, fm, 8, 101, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = fm
	kq = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if kq == 7 {
		goto bE
	}
	m.StepsLeft = b - 1
	kr = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 775
	*(*int32)(unsafe.Add(a, _consts[30])) = kr
bE:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = 102
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = fn
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 0
	kt = 0
	fo = *(*int32)(unsafe.Add(a, _consts[36]))
	if fo == kt {
		goto bF
	}
	ku = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = ku
	a1 = 0
	m.StepsLeft = b - 1
	kv = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, a1, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv == -1 {
		F = a1
		G = a1
		H = a1
		goto f
	}
bF:
	fp = 0
	cm = base.B2i32(jg != fp) & base.B2i32(C != fp)
	if cm != 0 {
		goto bG
	}
	fq = 103
bH:
	if cm != 0 {
		goto bI
	}
	cn = 104
bJ:
	if cm != 0 {
		goto bK
	}
	co = 105
bL:
	if bV < 0 {
		goto bM
	}
	a2 = bV
bN:
	D = 0
	R = bU
	cp = a2
	p = D
	l = D
	j = D
	I = D
	av = D
	S = D
	a3 = D
	am = 0
	J = D
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if kx != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	ky = Fn544(m, e)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky == 0 {
		F = p
		G = l
		H = j
		goto f
	}
bO:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = cq
	m.StepsLeft = b - 1
	Fn135(m, c+5632)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	iZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = iZ
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = iZ
	fr = *(*int32)(unsafe.Add(a, uint32(ck)))
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cr = Fn545(m, e)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if cr == 0 {
		F = p
		G = l
		H = j
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if a4 == 0 {
		a6 = cs
		a7 = a4
		goto H
	}
	if a4 != cs&255 {
		a6 = cs
		a7 = a4
		goto H
	}
	fs = 1
	ct = cr + fs
	cu = fr + fs
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if a5 == 0 {
		a6 = cv
		a7 = a5
		goto H
	}
	ft = 1
	if a5 == cv&255 {
		ct = ct + ft
		cu = cu + ft
		goto bQ
	}
	a6 = cv
	a7 = a5
H:
	if a7-a6&255 != 0 {
		goto bP
	}
	T = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = Fn545(m, e)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if f == 0 {
		goto Y
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kD == 0 {
		goto Y
	}
	kE = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	kF = m.T0[kE].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF == 0 {
		goto bR
	}
	if f&3 == 0 {
		U = f
		goto m
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kH != 0 {
		goto bS
	}
	fE = f - f
bT:
	kM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	kN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	kO = Fn519(m, f, fE, kM, kN)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kO
bR:
	fF = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if fF == 32 {
		goto I
	}
	if 4294967290 < uint32(fF+-14) {
		goto I
	}
	fG = 58
	m.StepsLeft = b - 1
	fH = Fn7212(m, f, fG)
	a = m.M
	b = m.StepsLeft
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if kQ == fG {
		goto bU
	}
	bb = 0
bV:
	if bb == 0 {
		goto I
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if fI == 0 {
		goto Z
	}
	if T == 0 {
		goto Z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(fI+kR))) = uint8(kS)
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = T
	kT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = kT
	m.StepsLeft = b - 1
	Fn132(m, c+5632, c+456)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 0
Z:
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(kV)
	K = bb
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = K + 1
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if fJ == 32 {
		K = t
		goto aa
	}
	if 4294967290 < uint32(fJ+-14) {
		K = t
		goto aa
	}
	m.StepsLeft = b - 1
	kW = Fn5425(m, f)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if t&3 == 0 {
		V = t
		goto n
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if kY != 0 {
		goto bW
	}
	W = t - t
bX:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if fT == 0 {
		goto bY
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if uint32(W) < uint32(k3-fU) {
		cC = fU
		fV = fT
		goto bZ
	}
bY:
	m.StepsLeft = b - 1
	Fn5451(m, c+5664, W)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	cC = k6
	fV = k5
bZ:
	if W == 0 {
		goto b0
	}
	base.MemoryCopy(m, fV+cC, t, W)
b0:
	f9 = kW
	ga = cC + W
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = ga
	T = f9
	goto X
bA:
	cj = a0
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	goto bD
f:
	pn = 0
	iT = *(*int32)(unsafe.Add(a, _consts[36]))
	if iT == pn {
		goto b2
	}
	pL = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint32(pL)
	m.StepsLeft = b - 1
	po = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, 5, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
b2:
	if F == 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
b3:
	if G == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn5416(m, G)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
b4:
	if H == 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn5416(m, H)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
b5:
	m.StepsLeft = b - 1
	Fn5251(m, 11257152)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn134(m, c+5632)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(fl)))
	if iU == 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn5416(m, iU)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
b6:
	iV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if iV == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn5416(m, iV)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
b7:
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	if iW == 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn5416(m, iW)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
b8:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto c
bG:
	fq = jj
	goto bH
bI:
	cn = jk
	goto bJ
bK:
	co = jl
	goto bL
bM:
	a2 = an + bU
	goto bN
b9:
	if B&1 == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	pi = 0
	pj = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	pk = Fn3405(m, pj, pi, 8556909, c+32)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	F = p
	G = l
	H = j
	goto f
Y:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if gb == 0 {
		goto ab
	}
	if T == 0 {
		goto ab
	}
	lg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	lh = 0
	*(*uint8)(unsafe.Add(a, uint32(gb+lg))) = uint8(lh)
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = T
	li = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = li
	m.StepsLeft = b - 1
	Fn132(m, c+5632, c+456)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
ab:
	pz = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = pB
	lk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = lk
	gc = c + 384
	m.StepsLeft = b - 1
	ll = Fn140(m, gc, 0)
	a = m.M
	b = m.StepsLeft
	bi = ll
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		bj = 0
		goto cc
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	ln = Fn7209(m, lm, 8452249)
	a = m.M
	b = m.StepsLeft
	if ln != 0 {
		goto cd
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = lo
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bj
	if bj == 0 {
		goto W
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = gd
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = gd
	if cp < 1 {
		goto b9
	}
	cH = bj
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if cI == 32 {
		goto ac
	}
	if 4294967290 < uint32(base.I32_extend8_s(cI)+-14) {
		goto ac
	}
	ge = cI
	g = 0
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ge&255 == 0 {
		goto ad
	}
	lq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	bk = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, lq, c+492, 59)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = bk
	if bk == 0 {
		goto ad
	}
	ls = *(*int32)(unsafe.Add(a, uint32(c)+492))
	cJ = ls
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	if gf == 32 {
		goto ch
	}
	if uint32(gf+-14) < 4294967291 {
		goto ci
	}
ch:
	gg = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = gg
	cJ = gg
	goto cg
o:
	fE = aw - f
	goto bT
m:
	fv = U + -5
	fw = U + -4
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 4
	fy = fv + fx
	cx = fw + fx
	fz = *(*int32)(unsafe.Add(a, uint32(cx)))
	fA = -2139062144
	if (16843008-fz|fz)&fA == fA {
		fv = fy
		fw = cx
		goto cj
	}
	fB = fy
	cy = cx
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = 1
	fD = fB + fC
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if kL != 0 {
		fB = fD
		cy = cy + fC
		goto ck
	}
	aw = fD
	goto o
bS:
	a8 = f + 1
	if a8&3 == 0 {
		U = a8
		goto m
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if kI == 0 {
		aw = a8
		goto o
	}
	a9 = f + 2
	if a9&3 == 0 {
		U = a9
		goto m
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if kJ == 0 {
		aw = a9
		goto o
	}
	fu = 3
	ba = f + fu
	if ba&fu == 0 {
		U = ba
		goto m
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if kK == 0 {
		aw = ba
		goto o
	}
	cw = f + 4
	if cw&3 != 0 {
		aw = cw
		goto o
	}
	U = cw
	goto m
I:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if fW == 0 {
		goto X
	}
	if f&3 == 0 {
		X = f
		goto p
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k7 != 0 {
		goto cl
	}
	Y = f - f
cm:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if uint32(Y) < uint32(lc-f7) {
		f8 = fW
		cG = f7
		goto cn
	}
	m.StepsLeft = b - 1
	Fn5451(m, c+5664, Y)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	f8 = le
	cG = lf
cn:
	if Y == 0 {
		goto co
	}
	base.MemoryCopy(m, f8+cG, f, Y)
co:
	f9 = T
	ga = cG + Y
	goto b1
bU:
	bb = fH
	goto bV
q:
	W = ax - t
	goto bX
n:
	fK = V + -5
	fL = V + -4
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 4
	fN = fK + fM
	cA = fL + fM
	fO = *(*int32)(unsafe.Add(a, uint32(cA)))
	fP = -2139062144
	if (16843008-fO|fO)&fP == fP {
		fK = fN
		fL = cA
		goto cp
	}
	fQ = fN
	cB = cA
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 1
	fS = fQ + fR
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if k2 != 0 {
		fQ = fS
		cB = cB + fR
		goto cq
	}
	ax = fS
	goto q
bW:
	bc = K + 2
	if bc&3 == 0 {
		V = bc
		goto n
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if kZ == 0 {
		ax = bc
		goto q
	}
	iY = 3
	bd = K + iY
	if bd&iY == 0 {
		V = bd
		goto n
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if k0 == 0 {
		ax = bd
		goto q
	}
	be = K + 4
	if be&3 == 0 {
		V = be
		goto n
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if k1 == 0 {
		ax = be
		goto q
	}
	cz = K + 5
	if cz&3 != 0 {
		ax = cz
		goto q
	}
	V = cz
	goto n
r:
	Y = ay - f
	goto cm
p:
	fY = X + -5
	fZ = X + -4
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 4
	f1 = fY + f0
	cE = fZ + f0
	f2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	f3 = -2139062144
	if (16843008-f2|f2)&f3 == f3 {
		fY = f1
		fZ = cE
		goto cr
	}
	f4 = f1
	cF = cE
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = 1
	f6 = f4 + f5
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if lb != 0 {
		f4 = f6
		cF = cF + f5
		goto cs
	}
	ay = f6
	goto r
cl:
	bf = f + 1
	if bf&3 == 0 {
		X = bf
		goto p
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if k8 == 0 {
		ay = bf
		goto r
	}
	bg = f + 2
	if bg&3 == 0 {
		X = bg
		goto p
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if k9 == 0 {
		ay = bg
		goto r
	}
	fX = 3
	bh = f + fX
	if bh&fX == 0 {
		X = bh
		goto p
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if la == 0 {
		ay = bh
		goto r
	}
	cD = f + 4
	if cD&3 != 0 {
		ay = cD
		goto r
	}
	X = cD
	goto p
cd:
	m.StepsLeft = b - 1
	lp = Fn141(m, gc, 0)
	a = m.M
	b = m.StepsLeft
	bi = lp
	goto cb
ac:
	iS = cH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = iS
	cH = iS
	goto ce
ad:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if gU != 0 {
		goto ae
	}
	if g == 0 {
		goto ae
	}
	gV = 0
	ac = gV
	ad = gV
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bv = Fn547(m, e, c+5664, 0)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	if bv == 0 {
		goto ct
	}
	c1 = bv + ad
	m.StepsLeft = b - 1
	c2 = Fn5417(m, ac, c1+1)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if bv == 0 {
		ac = c2
		ad = c1
		goto af
	}
	base.MemoryCopy(m, c2+ad, c+5664, bv)
	ac = c2
	ad = c1
	goto af
ci:
	gh = 61
	m.StepsLeft = b - 1
	gi = Fn7212(m, bk, gh)
	a = m.M
	b = m.StepsLeft
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if lt == gh {
		goto cu
	}
	gj = 0
cv:
	if gj == 0 {
		c0 = g
		goto ag
	}
	lu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	Z = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, lu, c+480, 61)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	gk = 8487576
	cK = 0
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if gl == cK {
		bl = gk
		bm = cK
		goto J
	}
	cL = Z + 1
	az = gk
	cM = gl
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM & 255
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cO != 0 {
		goto cx
	}
	bl = az
	bm = cN
J:
	m.StepsLeft = b - 1
	ly = Fn7086(m, bm)
	a = m.M
	b = m.StepsLeft
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	m.StepsLeft = b - 1
	lA = Fn7086(m, lz)
	a = m.M
	b = m.StepsLeft
	if ly-lA != 0 {
		goto cy
	}
	if g == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
cz:
	lC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+480))
	m.StepsLeft = b - 1
	k = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, lC, lD)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if gq == 0 {
		u = k
		goto b
	}
	if C == 0 {
		u = k
		goto b
	}
	if k&3 == 0 {
		aa = k
		goto s
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if lF != 0 {
		goto cA
	}
	gB = k - k
cB:
	m.StepsLeft = b - 1
	lK = Fn520(m, c+5664, c+456, k, gB, C, gq)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK == -1 {
		u = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	u = lN
b:
	if Z == 0 {
		c0 = u
		goto ag
	}
	m.StepsLeft = b - 1
	Fn5416(m, Z)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	c0 = u
ag:
	m.StepsLeft = b - 1
	Fn5416(m, bk)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+492))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	ge = mc
	g = c0
	goto cf
cu:
	gj = gi
	goto cv
cy:
	gC = 8486586
	cS = 0
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if gD == cS {
		bq = gC
		br = cS
		goto K
	}
	cT = Z + 1
	aB = gC
	cU = gD
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = cU & 255
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cW != 0 {
		goto cD
	}
	bq = aB
	br = cV
K:
	m.StepsLeft = b - 1
	lQ = Fn7086(m, br)
	a = m.M
	b = m.StepsLeft
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	m.StepsLeft = b - 1
	lS = Fn7086(m, lR)
	a = m.M
	b = m.StepsLeft
	if lQ-lS != 0 {
		u = g
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if gH == 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn5416(m, gH)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
cE:
	lU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+480))
	m.StepsLeft = b - 1
	r = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, lU, lV)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = r
	gI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if gI == 0 {
		u = g
		goto b
	}
	if C == 0 {
		u = g
		goto b
	}
	if r&3 == 0 {
		ab = r
		goto t
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if lX != 0 {
		goto cF
	}
	gT = r - r
cG:
	m.StepsLeft = b - 1
	l4 = Fn520(m, c+5664, c+456, r, gT, C, gI)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if l4 == -1 {
		u = g
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn5416(m, l6)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = l8
	u = g
	goto b
cH:
	bl = gn
	bm = cK
	goto J
cx:
	if cM&255 == cO {
		goto cI
	}
	m.StepsLeft = b - 1
	lw = Fn7086(m, cN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lx = Fn7086(m, cO)
	a = m.M
	b = m.StepsLeft
	if lw != lx {
		bl = az
		bm = cN
		goto J
	}
cI:
	gm = 1
	gn = az + gm
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if gp != 0 {
		cL = cL + gm
		az = gn
		cM = gp
		goto cw
	}
	goto cH
u:
	gB = aA - k
	goto cB
s:
	gs = aa + -5
	gt = aa + -4
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = 4
	gv = gs + gu
	cQ = gt + gu
	gw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	gx = -2139062144
	if (16843008-gw|gw)&gx == gx {
		gs = gv
		gt = cQ
		goto cJ
	}
	gy = gv
	cR = cQ
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = 1
	gA = gy + gz
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if lJ != 0 {
		gy = gA
		cR = cR + gz
		goto cK
	}
	aA = gA
	goto u
cA:
	bn = k + 1
	if bn&3 == 0 {
		aa = bn
		goto s
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if lG == 0 {
		aA = bn
		goto u
	}
	bo = k + 2
	if bo&3 == 0 {
		aa = bo
		goto s
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if lH == 0 {
		aA = bo
		goto u
	}
	gr = 3
	bp = k + gr
	if bp&gr == 0 {
		aa = bp
		goto s
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if lI == 0 {
		aA = bp
		goto u
	}
	cP = k + 4
	if cP&3 != 0 {
		aA = cP
		goto u
	}
	aa = cP
	goto s
cL:
	bq = gF
	br = cS
	goto K
cD:
	if cU&255 == cW {
		goto cM
	}
	m.StepsLeft = b - 1
	lO = Fn7086(m, cV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lP = Fn7086(m, cW)
	a = m.M
	b = m.StepsLeft
	if lO != lP {
		bq = aB
		br = cV
		goto K
	}
cM:
	gE = 1
	gF = aB + gE
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if gG != 0 {
		cT = cT + gE
		aB = gF
		cU = gG
		goto cC
	}
	goto cL
v:
	gT = aC - r
	goto cG
t:
	gK = ab + -5
	gL = ab + -4
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = 4
	gN = gK + gM
	cY = gL + gM
	gO = *(*int32)(unsafe.Add(a, uint32(cY)))
	gP = -2139062144
	if (16843008-gO|gO)&gP == gP {
		gK = gN
		gL = cY
		goto cN
	}
	gQ = gN
	cZ = cY
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = 1
	gS = gQ + gR
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if l3 != 0 {
		gQ = gS
		cZ = cZ + gR
		goto cO
	}
	aC = gS
	goto v
cF:
	bs = r + 1
	if bs&3 == 0 {
		ab = bs
		goto t
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if lY == 0 {
		aC = bs
		goto v
	}
	bt = r + 2
	if bt&3 == 0 {
		ab = bt
		goto t
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if lZ == 0 {
		aC = bt
		goto v
	}
	gJ = 3
	bu = r + gJ
	if bu&gJ == 0 {
		ab = bu
		goto t
	}
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if l2 == 0 {
		aC = bu
		goto v
	}
	cX = r + 4
	if cX&3 != 0 {
		aC = cX
		goto v
	}
	ab = cX
	goto t
L:
	R = dO
	cp = cp + -1
	p = dQ
	l = dR
	j = dS
	I = dT
	av = dP
	S = dU
	a3 = dV
	am = dX
	J = dW
	goto W
ae:
	mR = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if mR == 1 {
		goto cP
	}
	da = 1
ah:
	if g|gU != 0 {
		aG = R
		hb = da
		goto ai
	}
	if B&1 == 0 {
		goto aj
	}
cQ:
	ha = 0
	mY = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	mZ = Fn3405(m, mY, ha, 8507444, ha)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	F = p
	G = l
	H = j
	goto f
ct:
	if ac == 0 {
		goto cR
	}
	mf = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+ad))) = uint8(mf)
	c3 = ac
	aD = ad
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = c3
	gX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if gX == 0 {
		aE = aD
		goto M
	}
	if C == 0 {
		aE = aD
		goto M
	}
	m.StepsLeft = b - 1
	mi = Fn520(m, c+5664, c+472, c3, aD, C, gX)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if mi == -1 {
		aE = aD
		goto M
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn5416(m, mk)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(c)+472))
	aE = mn
M:
	gY = av + 1
	if an <= av {
		goto ak
	}
	mo = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	mp = m.T0[mo].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 0, g, c+456, aE, c+440)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp == 0 {
		goto ak
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	mr = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[36]))
	if gZ == mr {
		g1 = c4
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = c4
	pC = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint32(pC)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = c + 472
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = c + 456
	m.StepsLeft = b - 1
	ms = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, 1, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if ms != -1 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn5416(m, mv)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	dO = R
	dP = gY
	dQ = p
	dR = l
	dS = j
	dT = I
	dU = S
	dV = a3
	dX = am
	dW = J
	goto L
cR:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = gW
	m.StepsLeft = b - 1
	mg = Fn5425(m, 8581403)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	c3 = mg
	aD = gW
	goto cS
N:
	g3 = 8530743
	c5 = 0
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if g4 == c5 {
		bw = g3
		bx = c5
		goto O
	}
	c6 = g + 1
	aF = g3
	c7 = g4
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = c7 & 255
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if c9 != 0 {
		goto cV
	}
	bw = aF
	bx = c8
O:
	m.StepsLeft = b - 1
	mJ = Fn7086(m, bx)
	a = m.M
	b = m.StepsLeft
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	m.StepsLeft = b - 1
	mL = Fn7086(m, mK)
	a = m.M
	b = m.StepsLeft
	if mJ-mL != 0 {
		i0 = am
		goto cW
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	pE = Fn7202(m, mM, 0, 10)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	i0 = pE
cW:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn5416(m, mP)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	dO = R
	dP = gY
	dQ = p
	dR = l
	dS = j
	dT = I
	dU = S
	dV = a3
	dX = i0
	dW = J
	goto L
ak:
	if av != an {
		goto am
	}
	if B&1 == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = an
	mz = 0
	mA = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	mB = Fn3405(m, mA, mz, 8557102, c+64)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
am:
	mE = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[36]))
	if g2 == mE {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = g
	pD = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint32(pD)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = c + 456
	m.StepsLeft = b - 1
	mF = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, 1, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto N
al:
	mx = *(*int32)(unsafe.Add(a, uint32(c)+456))
	m.StepsLeft = b - 1
	Fn548(m, g, mx, g1, l1)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto N
cT:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+472))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = g0
	g1 = g0
	goto al
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8557102, c+80)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto am
cY:
	bw = g6
	bx = c5
	goto O
cV:
	if c7&255 == c9 {
		goto cZ
	}
	m.StepsLeft = b - 1
	mH = Fn7086(m, c8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mI = Fn7086(m, c9)
	a = m.M
	b = m.StepsLeft
	if mH != mI {
		bw = aF
		bx = c8
		goto O
	}
cZ:
	g5 = 1
	g6 = aF + g5
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if g7 != 0 {
		c6 = c6 + g5
		aF = g6
		c7 = g7
		goto cU
	}
	goto cY
an:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = hk
	if db == hk {
		goto P
	}
	m5 = 0
	hl = *(*int32)(unsafe.Add(a, _consts[36]))
	if hl == m5 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = d
	pF = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint32(pF)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = c + 488
	m.StepsLeft = b - 1
	m6 = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, 2, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 != -1 {
		goto P
	}
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = hm
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn5416(m, m9)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	dH = aG
	dI = p
	dJ = l
	dK = j
	dL = I
	dM = hm
	dN = J
ao:
	dO = dH
	dP = av
	dQ = dI
	dR = dJ
	dS = dK
	dT = dL
	dU = hd
	dV = dM
	dX = am
	dW = dN
	goto L
ap:
	db = 0
	goto an
c0:
	L = 0
	by = d
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	switch hf + -91 {
	case 0:
		goto c2
	case 1:
		bz = L
		goto G
	case 2:
		goto c3
	default:
	}
	if hf != 0 {
		bz = L
		goto G
	}
	hi = L
	hj = 1
c4:
	db = hj & base.B2i32(hi == 0)
	goto an
aj:
	he = 0
	m.StepsLeft = b - 1
	Fn6840(m, he, 2, 8507444, he)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	F = p
	G = l
	H = j
	goto f
ai:
	if g != 0 {
		d = g
		hd = S
		goto c5
	}
	m.StepsLeft = b - 1
	hc = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = S
	m.StepsLeft = b - 1
	m2 = Fn536(m, hc, 33, 8397432, c+368)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	d = hc
	hd = S + 1
c5:
	if hb == 0 {
		goto c0
	}
	goto ap
cP:
	if 0 < R {
		da = a3
		goto ah
	}
	if R != 0 {
		da = 1
		goto ah
	}
	if B&1 == 0 {
		goto c6
	}
	g8 = 0
	mS = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	mT = Fn3405(m, mS, g8, 8508843, g8)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if g|mV == 0 {
		goto cQ
	}
c7:
	aG = -1
	hb = 1
	goto ai
c6:
	g9 = 0
	m.StepsLeft = b - 1
	Fn6840(m, g9, 2, 8508843, g9)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if g|mX == 0 {
		goto aj
	}
	goto c7
G:
	L = bz
	by = by + 1
	goto c1
c2:
	bz = L + 1
	goto G
c3:
	hg = L + -1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(by+1))))
	if hh == 91 {
		goto c8
	}
	if hh != 0 {
		hi = hg
		hj = 0
		goto c4
	}
c8:
	if L < 1 {
		goto ap
	}
	bz = hg
	goto G
P:
	if db != 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn5416(m, nc)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	dH = aG
	dI = p
	dJ = l
	dK = j
	dL = I
	dM = 1
	dN = J
	goto ao
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 0
	hn = -1
	ne = *(*int32)(unsafe.Add(a, uint32(c)+488))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	if nf != 0 {
		goto da
	}
	dc = aG
	dd = 4
	aH = hn
aq:
	aI = dd
	ae = 0
	w = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != 0 {
		goto as
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if hs == 0 {
		goto as
	}
	no = 0
	ht = *(*int32)(unsafe.Add(a, _consts[36]))
	if ht == no {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = hs
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = ae
	pG = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint32(pG)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = c + 484
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = c + 496
	m.StepsLeft = b - 1
	np = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, 3, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if np == -1 {
		aI = 8
		goto ar
	}
db:
	if d0 < 1 {
		goto at
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if nr+base.I32_wrap_i64(w) <= d0 {
		goto at
	}
	bA = 1
	bB = ae
	bT = w
Q:
	m.StepsLeft = b - 1
	nv = Fn547(m, e, c+496, c+476)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = nv
	aI = bA
	ae = bB
	w = bT
	goto ar
da:
	m.StepsLeft = b - 1
	ng = Fn547(m, e, c+496, c+476)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = ng
	ho = aG + -1
	ni = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	hp = Fn2821(m, ni, 8447549, c+5660, 1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if hp != -1 {
		dc = ho
		dd = 0
		aH = hp
		goto aq
	}
	if B&1 == 0 {
		goto dc
	}
	hq = 0
	nk = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	nl = Fn3405(m, nk, hq, 8488255, hq)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
dd:
	dc = ho
	dd = 6
	aH = hn
	goto aq
dc:
	hr = 0
	m.StepsLeft = b - 1
	Fn6840(m, hr, 2, 8488255, hr)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto dd
as:
	if aH == -1 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn7026(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hy = Fn6950(m, aH)
	a = m.M
	b = m.StepsLeft
	if hy != 0 {
		goto de
	}
au:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+476))
	if aI|nx != 0 {
		goto df
	}
	af = 3
dg:
	ny = 0
	hz = *(*int32)(unsafe.Add(a, _consts[36]))
	if hz == ny {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = af
	pH = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint32(pH)
	hA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if hA != 0 {
		goto di
	}
	hB = 0
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = hB
	m.StepsLeft = b - 1
	nz = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, 4, c+5664, c+5628)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	if nz == -1 {
		goto dk
	}
dh:
	if af == 0 {
		goto dl
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if dg == 0 {
		di = af
		goto av
	}
	hC = 6
	if af == hC {
		hK = hC
		aK = dg
		goto dm
	}
	hG = af
	hH = dg
dn:
	hI = 16
	nE = m.G0
	dh = nE - hI
	m.G0 = dh
	m.StepsLeft = b - 1
	hJ = Fn7001(m, hH+hI, dh+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	if hJ != -1 {
		goto do
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 44
dp:
	m.G0 = dh + 16
	nH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	hK = hG
	aK = nH
dm:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if nI&64 != 0 {
		goto aw
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	hL = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hL
	if hL != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn5416(m, aK)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
aw:
	di = hK
av:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = hM
	hN = di
	dj = hM
dq:
	dk = 0
	hO = 91
	m.StepsLeft = b - 1
	hP = Fn7212(m, d, hO)
	a = m.M
	b = m.StepsLeft
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	if nL == hO {
		goto dr
	}
	q = dk
ds:
	if q == 0 {
		A = dk
		v = j
		bI = J
		goto ax
	}
	if d&3 == 0 {
		ag = d
		goto w
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if nM != 0 {
		goto dt
	}
	h0 = d - d
du:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(d+h0+-1))))
	if nR != 93 {
		A = dk
		v = j
		bI = J
		goto ax
	}
	if q&3 == 0 {
		ah = q
		goto x
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if nS != 0 {
		goto dv
	}
	dr = q - q
dw:
	if j == 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
dx:
	ib = 1
	m.StepsLeft = b - 1
	nY = Fn5426(m, q+ib, dr+-2)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	A = ib
	v = nY
	bI = dr
ax:
	if d&3 == 0 {
		ai = d
		goto y
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n0 != 0 {
		goto dy
	}
	dv = d - d
dz:
	in = dv + 13
	if uint32(in) <= uint32(I) {
		h = p
		i = I
		goto dA
	}
	m.StepsLeft = b - 1
	n5 = Fn5421(m, p, dv, 1, 13)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	h = n5
	i = in
dA:
	if A == 0 {
		goto dB
	}
	if l == 0 {
		goto dC
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
dC:
	if d&3 == 0 {
		aj = d
		goto z
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n8 != 0 {
		goto dD
	}
	iy = d - d
dE:
	m.StepsLeft = b - 1
	iz = Fn5426(m, d, iy-bI)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = iz
	m.StepsLeft = b - 1
	oe = Fn536(m, h, i, 8518903, c+336)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	E = iz
dF:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	iA = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, C, oi)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if iA != 0 {
		goto dG
	}
	iB = ok
dH:
	if A == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = E
	m.StepsLeft = b - 1
	ol = Fn536(m, h, i, 8518990, c+304)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
dJ:
	m.StepsLeft = b - 1
	Fn549(m, h, iB)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	if A == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = E
	m.StepsLeft = b - 1
	oq = Fn536(m, h, i, 8518929, c+272)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
dL:
	ou = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn549(m, h, ou)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c)+488))
	m.StepsLeft = b - 1
	Fn5416(m, ow)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if dj == 0 {
		goto dM
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = oy
	pI = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = pK
	iC = c + 240
	m.StepsLeft = b - 1
	oz = Fn140(m, iC, 0)
	a = m.M
	b = m.StepsLeft
	bP = oz
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 0 {
		bQ = 0
		goto dO
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.StepsLeft = b - 1
	oB = Fn7209(m, oA, 8484412)
	a = m.M
	b = m.StepsLeft
	if oB != 0 {
		goto dP
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = oC
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bQ
	if bQ != 0 {
		goto dQ
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 8581403
dR:
	dz = 0
dS:
	if A == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = E
	m.StepsLeft = b - 1
	oG = Fn536(m, h, i, 8518960, c+208)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
dU:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	Fn549(m, h, oK)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if dz == 0 {
		goto dV
	}
	oM = 59
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(oM)
dV:
	m.StepsLeft = b - 1
	Fn550(m, d)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if A == 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = E
	m.StepsLeft = b - 1
	oO = Fn536(m, h, i, 8518973, c+176)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
dX:
	m.StepsLeft = b - 1
	Fn550(m, h)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if aP == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = aP
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if oT&64 != 0 {
		dA = 6
		goto ay
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = oU + 1
	dA = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = dA
	m.StepsLeft = b - 1
	Fn294(m, h, c+5664, 11257312)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = hN
	if dj != 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = iF
	bS = iF
az:
	if A == 0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = E
	m.StepsLeft = b - 1
	o0 = Fn536(m, h, i, 8518915, c+128)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
d1:
	m.StepsLeft = b - 1
	Fn551(m, h, c+440, 0)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if A == 0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = E
	m.StepsLeft = b - 1
	o5 = Fn536(m, h, i, 8518947, c+96)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
d3:
	if bS == 0 {
		goto d4
	}
	aQ = c + 5664
	if aQ&3 == 0 {
		ak = aQ
		goto A
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	if o9 != 0 {
		goto d5
	}
	al = aQ - aQ
d6:
	m.StepsLeft = b - 1
	aS = Fn5415(m, al&-8+24)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = al
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	iR = aS + 16
	if al == iQ {
		goto d7
	}
	base.MemoryCopy(m, iR, c+5664, al)
d7:
	pf = 0
	*(*uint8)(unsafe.Add(a, uint32(iR+al))) = uint8(pf)
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = aS
d4:
	m.StepsLeft = b - 1
	Fn551(m, h, c+456, bS)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	dH = dc
	dI = h
	dJ = E
	dK = v
	dL = i
	dM = 0
	dN = bI
	goto ao
at:
	de = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if am == 0 {
		goto d8
	}
	if !(base.I64_extend_i32_s(de+base.I32_wrap_i64(w)) <= am) {
		bA = 2
		bB = ae
		bT = w
		goto Q
	}
d8:
	if de == 0 {
		bA = 0
		bB = ae
		bT = w
		goto Q
	}
	hu = 0
	ns = m.G0
	N = ns - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c + 496
	m.StepsLeft = b - 1
	df = Fn6964(m, aH, N+8, 1, N+4)
	a = m.M
	b = m.StepsLeft
	if df == hu {
		goto d9
	}
	if df == 76 {
		goto ea
	}
	hv = df
eb:
	*(*int32)(unsafe.Add(a, _consts[47])) = hv
	aJ = -1
ec:
	m.G0 = N + 16
	nu = *(*int32)(unsafe.Add(a, uint32(c)+484))
	hw = base.B2i32(aJ == -1) | base.B2i32(uint32(aJ) < uint32(nu))
	if hw != 0 {
		goto ed
	}
	hx = hu
ee:
	if hw != 0 {
		goto ef
	}
	i1 = base.I64_extend_i32_u(aJ)
eg:
	bA = hx
	bB = aJ + ae
	bT = i1 + w
	goto Q
d9:
	nt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aJ = nt
	goto ec
ea:
	hv = 8
	goto eb
ed:
	hx = 7
	goto ee
ef:
	i1 = 0
	goto eg
de:
	*(*int32)(unsafe.Add(a, _consts[47])) = hy
	goto au
df:
	af = aI
	goto dg
dk:
	hE = 8
	hF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if hF == 0 {
		di = hE
		goto av
	}
	hG = hE
	hH = hF
	goto dn
di:
	hB = hA + 16
	goto dj
dl:
	nB = *(*int32)(unsafe.Add(a, _consts[28]))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = hD
	m.StepsLeft = b - 1
	nC = Fn5225(m, nB, hD, c+5664)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	hN = 0
	dj = 1
	goto dq
do:
	nF = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	nG = Fn6996(m, hJ, nF)
	a = m.M
	b = m.StepsLeft
	goto dp
dr:
	q = hP
	goto ds
B:
	h0 = aL - d
	goto du
w:
	hR = ag + -5
	hS = ag + -4
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = 4
	hU = hR + hT
	dm = hS + hT
	hV = *(*int32)(unsafe.Add(a, uint32(dm)))
	hW = -2139062144
	if (16843008-hV|hV)&hW == hW {
		hR = hU
		hS = dm
		goto eh
	}
	hX = hU
	dn = dm
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = 1
	hZ = hX + hY
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if nQ != 0 {
		hX = hZ
		dn = dn + hY
		goto ei
	}
	aL = hZ
	goto B
dt:
	bC = d + 1
	if bC&3 == 0 {
		ag = bC
		goto w
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if nN == 0 {
		aL = bC
		goto B
	}
	bD = d + 2
	if bD&3 == 0 {
		ag = bD
		goto w
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if nO == 0 {
		aL = bD
		goto B
	}
	hQ = 3
	bE = d + hQ
	if bE&hQ == 0 {
		ag = bE
		goto w
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if nP == 0 {
		aL = bE
		goto B
	}
	dl = d + 4
	if dl&3 != 0 {
		aL = dl
		goto B
	}
	ag = dl
	goto w
C:
	dr = aM - q
	goto dw
x:
	h2 = ah + -5
	h3 = ah + -4
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = 4
	h5 = h2 + h4
	dp = h3 + h4
	h6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	h7 = -2139062144
	if (16843008-h6|h6)&h7 == h7 {
		h2 = h5
		h3 = dp
		goto ej
	}
	h8 = h5
	dq = dp
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = 1
	ia = h8 + h9
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if nW != 0 {
		h8 = ia
		dq = dq + h9
		goto ek
	}
	aM = ia
	goto C
dv:
	bF = q + 1
	if bF&3 == 0 {
		ah = bF
		goto x
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if nT == 0 {
		aM = bF
		goto C
	}
	bG = q + 2
	if bG&3 == 0 {
		ah = bG
		goto x
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if nU == 0 {
		aM = bG
		goto C
	}
	h1 = 3
	bH = q + h1
	if bH&h1 == 0 {
		ah = bH
		goto x
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if nV == 0 {
		aM = bH
		goto C
	}
	do = q + 4
	if do&3 != 0 {
		aM = do
		goto C
	}
	ah = do
	goto x
D:
	dv = aN - d
	goto dz
y:
	id = ai + -5
	ie = ai + -4
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = 4
	ih = id + ig
	dt = ie + ig
	ii = *(*int32)(unsafe.Add(a, uint32(dt)))
	ij = -2139062144
	if (16843008-ii|ii)&ij == ij {
		id = ih
		ie = dt
		goto el
	}
	ik = ih
	du = dt
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = 1
	im = ik + il
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if n4 != 0 {
		ik = im
		du = du + il
		goto em
	}
	aN = im
	goto D
dy:
	bJ = d + 1
	if bJ&3 == 0 {
		ai = bJ
		goto y
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if n1 == 0 {
		aN = bJ
		goto D
	}
	bK = d + 2
	if bK&3 == 0 {
		ai = bK
		goto y
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if n2 == 0 {
		aN = bK
		goto D
	}
	ic = 3
	bL = d + ic
	if bL&ic == 0 {
		ai = bL
		goto y
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if n3 == 0 {
		aN = bL
		goto D
	}
	ds = d + 4
	if ds&3 != 0 {
		aN = ds
		goto D
	}
	ai = ds
	goto y
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	m.StepsLeft = b - 1
	og = Fn536(m, h, i, 8486714, c+352)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	E = l
	goto dF
E:
	iy = aO - d
	goto dE
z:
	ip = aj + -5
	iq = aj + -4
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = 4
	is = ip + ir
	dx = iq + ir
	it = *(*int32)(unsafe.Add(a, uint32(dx)))
	iu = -2139062144
	if (16843008-it|it)&iu == iu {
		ip = is
		iq = dx
		goto en
	}
	iv = is
	dy = dx
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = 1
	ix = iv + iw
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if oc != 0 {
		iv = ix
		dy = dy + iw
		goto eo
	}
	aO = ix
	goto E
dD:
	bM = d + 1
	if bM&3 == 0 {
		aj = bM
		goto z
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if n9 == 0 {
		aO = bM
		goto E
	}
	bN = d + 2
	if bN&3 == 0 {
		aj = bN
		goto z
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if oa == 0 {
		aO = bN
		goto E
	}
	io = 3
	bO = d + io
	if bO&io == 0 {
		aj = bO
		goto z
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if ob == 0 {
		aO = bO
		goto E
	}
	dw = d + 4
	if dw&3 != 0 {
		aO = dw
		goto E
	}
	aj = dw
	goto z
dG:
	iB = iA
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d
	m.StepsLeft = b - 1
	on = Fn536(m, h, i, 8519136, c+320)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = d
	m.StepsLeft = b - 1
	os = Fn536(m, h, i, 8519091, c+288)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	goto dL
ep:
	oF = 0
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(oF)
	dz = bR
	goto dS
dQ:
	iD = 59
	m.StepsLeft = b - 1
	iE = Fn7212(m, bQ, iD)
	a = m.M
	b = m.StepsLeft
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if oE == iD {
		goto eq
	}
	bR = 0
er:
	if bR != 0 {
		goto ep
	}
	goto dR
dP:
	m.StepsLeft = b - 1
	oD = Fn141(m, iC, 0)
	a = m.M
	b = m.StepsLeft
	bP = oD
	goto dN
eq:
	bR = iE
	goto er
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = d
	m.StepsLeft = b - 1
	oI = Fn536(m, h, i, 8519114, c+224)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto dU
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	m.StepsLeft = b - 1
	oQ = Fn536(m, h, i, 8519123, c+192)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto dX
dY:
	oV = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = oV
	dA = 6
	goto ay
dZ:
	if w < 2147483648 {
		goto es
	}
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = w
	iG = c + 5664
	m.StepsLeft = b - 1
	oX = Fn536(m, iG, 65, 8498667, c+160)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	oZ = 0
	*(*uint8)(unsafe.Add(a, uint32(iG+oX))) = uint8(oZ)
	bS = 1
	goto az
es:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*uint32)(unsafe.Add(a, uint32(c)+456)) = uint32(w)
	bS = 0
	goto az
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = d
	m.StepsLeft = b - 1
	o2 = Fn536(m, h, i, 8519049, c+144)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	m.StepsLeft = b - 1
	o7 = Fn536(m, h, i, 8519105, c+112)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto d3
F:
	al = aR - aQ
	goto d6
A:
	iH = ak + -5
	iI = ak + -4
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = 4
	iK = iH + iJ
	dF = iI + iJ
	iL = *(*int32)(unsafe.Add(a, uint32(dF)))
	iM = -2139062144
	if (16843008-iL|iL)&iM == iM {
		iH = iK
		iI = dF
		goto et
	}
	iN = iK
	dG = dF
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = 1
	iP = iN + iO
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if pd != 0 {
		iN = iP
		dG = dG + iO
		goto eu
	}
	aR = iP
	goto F
d5:
	dB = c + 5665
	if dB&3 == 0 {
		ak = dB
		goto A
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	if pa == 0 {
		aR = dB
		goto F
	}
	dC = c + 5666
	if dC&3 == 0 {
		ak = dC
		goto A
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	if pb == 0 {
		aR = dC
		goto F
	}
	dD = c + 5667
	if dD&3 == 0 {
		ak = dD
		goto A
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	if pc == 0 {
		aR = dD
		goto F
	}
	dE = c + 5668
	if dE&3 != 0 {
		aR = dE
		goto F
	}
	ak = dE
	goto A
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8556909, c+48)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	F = p
	G = l
	H = j
	goto f
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cf, aw, ee, jB, jC, bm, bn, jD, jE, cg, ef, jF, bo, ax, eg, eh int64
	var jG, jH, jI, jJ, ei, ej, bp, X, Y, bq, Z, aa, ek, ay, br, el int64
	var ch, jK, ci, cj, ck, jL, cl, cm, r, cn, co, F, cp, cq, jM, jN int64
	var bs, bt, bu, jO, jP, em, en, jQ, eo, jR, ep, eq, er, jS, jT, es int64
	var et, jU, jV, jW, jX, jY, jZ, eu, ev, j0, ew, j1, ex, ey, j2, j3 int64
	var ez, eA, j4, j5, j6, j7, eB, eC, j8, eD, j9, eE, eF, ka, kb, eG int64
	var eH, kc, kd, ke, kf, eI, eJ, kg, eK, kh, eL, eM, eN, ki, kj, eO int64
	var eP, kk, kl, km, kn, ko, kp, eQ, eR, kq, eS, kr, eT, eU, eV, ks int64
	var kt, eW, eX, ku, kv, kw, kx, eY, eZ, ky, e0, kz, e1, e2, kA, kB int64
	var kC, kD, kE, kF, e3, e4, kG, e5, kH, e6, e7, e8, kI, kJ, e9, fa int64
	var kK, kL, kM, kN, fb, fc, kO, fd, kP, fe, ff, kQ, kR, kS, kT, kU int64
	var kV, kW, bv, fg, fh, cr, fi, kX, kY, fj, fk, kZ, k0, fl, k1, k2 int64
	var fm, fn, k3, k4, k5, k6, k7, k8, fo, k9, la, fp, fq, lb, lc, ld int64
	var le, lf, lg, fr, lh, li, fs, ft, fu, lj, lk, ll, lm, fv, fw, ln int64
	var fx, lo, fy, fz, lp, lq, lr, ls, bw, cs, ct, cu, G, cv, cw, lt int64
	var lu, bx, by, bz, cx, H, cy, cz, lv, lw, bA, bB, bC, lx, ly, fA int64
	var fB, lz, lA, fC, lB, fD, lC, lD, lE, lF, I, J, fE, fF, fG, fH int64
	var cA, K, cB, cC, lG, lH, bD, bE, bF, lI, lJ, lK, lL, cD, L, cE int64
	var cF, lM, lN, bG, bH, bI, lO, lP, lQ, lR, cG, N, cH, cI, lS, lT int64
	var bJ, bK, bL, lU, lV, lW, lX, cJ, O, cK, cL, lY, lZ, bM, bN, bO int64
	var l4, l5, l6, l7, x, y, i, fI, l8, ab, z, cM, fJ, fK, fL, l9 int64
	var fM, fN, A, q, ma, mb, mc, md, bP, s, j, cN, fO, fP, B, ac int64
	var P, cO, fQ, me, cP, mf, cQ, az, aA, fR, fS, mg, mh, fT, fU, mi int64
	var mj, aB, aC, mk, ml, mm, mn, Q, f, g int64
	var mo, c, fV, fW, ad, t, fX, cR, mp, mq, mr, ms, aD, cS, cT, mt int32
	var mu, mv, mw, ae, d, fY, cU, mx, my, mz, mA, fZ, cV, mB, mC, mD int32
	var mE, f0, cW, mF, mG, mH, mI, f1, f2, cX, mJ, mK, mL, mM, f3, cY int32
	var mN, mO, mP, mQ, f4, cZ, mR, mS, mT, mU, f5, c0, mV, mW, mX, mY int32
	var f6, bQ, bR, mZ, m0, f7, m1, m2, m3, m4, aE, c1, aF, f8, f9, ga int32
	var bS, c2, m5, m6, m7, m8, gb, c3, m9, na, nb, nc, gc, c4, nd, ne int32
	var nf, ng, gd, ge, nh, R, c5, c6, ni, nj, nk, nl, af, gf, nm, gg int32
	var nn, c7, gh, gi, no, np, nq, gj, nr, c8, ns, nt, nu, nv, gk, nw int32
	var gl, gm, bT, c9, nx, ny, da, db, gn, nz, nA, gp, gq, aG, dc, nB int32
	var nC, nD, nE, dd, gr, de, df, nF, nG, nH, nI, dg, dh, nJ, nK, nL int32
	var nM, di, gs, gt, gu, gv, gw, gx, S, dj, bU, bV, bW, gy, gz, nN int32
	var gA, dk, aH, dl, dm, u, ag, ah, ai, C, gB, nO, gC, gD, gE, dn int32
	var nP, gF, nQ, aj, ak, al, am, an, do, nR, nS, nT, nU, T, dp, gG int32
	var dq, bX, dr, gH, bY, bZ, nV, nW, gI, gJ, ds, dt, du, dv, nX, dw int32
	var dx, dy, dz, b0, dA, U, aI, gK, nY, aJ, gL, gM, nZ, aK, gN, gO int32
	var gP, gQ, n0, aL, gR, gS, n1, aM, gT, gU, gV, gW, n2, aN, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, dB, g9, ha, hb, hc, hd int32
	var he, dC, D, hf, n3, aO, hg, hh, hi, hj, dD, n4, aP, hk, hl, n5 int32
	var aQ, hm, hn, ho, hp, dE, n6, aR, hq, hr, b1, n7, aS, hs, ht, hu int32
	var b2, hv, hw, n8, aT, hx, hy, hz, hA, n9, aU, hB, hC, b3, oa, aV int32
	var hD, hE, hF, dF, dG, aW, hG, ob, dH, dI, hH, dJ, oc, dK, b4, dL int32
	var dM, b5, hI, hJ, hK, hL, hM, b6, b7, dN, hN, dO, dP, dQ, hO, hP int32
	var hQ, aX, ao, hR, hS, b8, dR, od, v, hT, hU, ap, hV, b9, hW, hX int32
	var dS, hY, hZ, dT, h0, h1, h2, oe, of, h3, h4, h5, e, h6, aY, aZ int32
	var aq, h7, dU, w, l, V, h8, dV, h9, ia, ib, ic, id, og, W, dW int32
	var ie, ca, ig, dX, cb, ih, ii, ij, ik, ar, a0, dY, il, im, oh, cc int32
	var dZ, in, io, oi, ip, iq, ir, is, it, iu, oj, as, a1, n, at, iv int32
	var ok, a2, iw, ix, iy, iz, d0, iA, d1, ol, a3, iB, iC, iD, d2, iE int32
	var d3, om, a4, iF, iG, iH, cd, iI, d4, on, a5, iJ, iK, oo, a6, iL int32
	var iM, iN, iO, a7, iP, iQ, op, E, iR, o, iS, iT, iU, iV, a8, oq int32
	var a9, iW, iX, p, iY, iZ, i0, i1, ba, or, bb, i2, i3, os, i4, bc int32
	var i5, d5, i6, ot, bd, i7, i8, ou, be, i9, ja, ov, bf, jb, jc, ow int32
	var bg, jd, je, jf, jg, jh, au, ox, ji, oy, jj, bh, jk, jl, jm, jn int32
	var bi, d6, jo, jp, jq, ce, av, oz, d7, d8, k, jr, oA, h, js, jt int32
	var ju, jv, bj, oB, d9, ea, eb int32
	var ec, jw, jx, bk, ed, jy, jz, bl, jA float64
	_, _ = no, ox
	cf = 0
	mo = m.G0
	c = mo - 9088
	m.G0 = c
	switch l2 {
	case 0:
		ad = -149
		t = 24
		fX = 0
		goto h
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		f = cf
		g = cf
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	m.G0 = c + 9088
	m.StepsLeft = b
	return
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cR == mp {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cR + 1
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	aD = mq
af:
	if uint32(aD+-9) < 5 {
		goto h
	}
	switch aD + -32 {
	case 0:
		goto h
	default:
	case 11, 13:
		goto ag
	}
	ae = aD
	d = 1
H:
	fY = ae & -33
	if fY != 73 {
		goto ah
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cU == mx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cU + 1
	my = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	fZ = my
aj:
	if fZ&-33 != 78 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cV == mB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cV + 1
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	f0 = mC
al:
	if f0&-33 != 70 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cW == mF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cW + 1
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	f1 = mG
an:
	f2 = f1 & -33
	if f2 != 73 {
		bR = 3
		goto ao
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cX == mJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cX + 1
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	f3 = mK
aq:
	if f3&-33 == 78 {
		goto ar
	}
	bQ = 4
q:
	if l3 == 0 {
		goto g
	}
	bR = bQ
ao:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if aw < 0 {
		goto as
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = mZ + -1
as:
	if l3 == 0 {
		goto c
	}
	if f2 != 73 {
		goto c
	}
	if aw < 0 {
		goto at
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = m0 + -1
at:
	f7 = -5
	if uint32(f7) < uint32(bR+f7) {
		goto c
	}
	if aw < 0 {
		goto au
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = m1 + -1
au:
	if 4294967291 < uint32(bR+-6) {
		goto c
	}
	if aw < 0 {
		goto av
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = m2 + -1
av:
	if 4294967291 < uint32(bR+-7) {
		goto c
	}
	if aw < 0 {
		goto c
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = m3 + -1
c:
	m4 = m.G0
	aE = m4 - 16
	m.G0 = aE
	c1 = base.I32_reinterpret_f32(base.F32_mul(base.F32_convert_i32_s(d), math.Float32frombits(uint32(0x7f800000))))
	aF = c1 & 8388607
	f8 = int32(uint32(c1) >> 23)
	f9 = f8 & 255
	if f9 == 0 {
		goto aw
	}
	if f9 == 255 {
		goto ax
	}
	bS = f8&255 + 16256
	bm = base.I64_extend_i32_u(aF) << 25
	bn = 0
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(bS)<<48 | base.I64_extend_i32_u(int32(uint32(c1)>>31))<<63 | bm
	m.G0 = aE + 16
	jD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	jE = *(*int64)(unsafe.Add(a, uint32(c)))
	f = jE
	g = jD
	goto b
I:
	ad = fV
	t = fW
	fX = 1
	goto h
ad:
	fV = -16494
	fW = 113
	goto I
ac:
	fV = -1074
	fW = 53
	goto I
ag:
	if aD == 45 {
		goto ay
	}
	cS = 1
az:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cT == mt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cT + 1
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	ae = mu
	d = cS
	goto H
ae:
	m.StepsLeft = b - 1
	mr = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms == 0 {
		aD = mr
		goto af
	}
a:
	m.StepsLeft = b
	return
ay:
	cS = -1
	goto az
aA:
	m.StepsLeft = b - 1
	mv = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	ae = mv
	d = cS
	goto H
s:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = Q
	oB = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(oB - d9)
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		eb = ea
		goto J
	}
	if base.I64_extend_i32_s(ea-d9) <= Q {
		eb = ea
		goto J
	}
	eb = d9 + base.I32_wrap_i64(Q)
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eb
	f = Q
	g = 0
	goto b
t:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = gy
	gz = S + -48
	nN = base.B2i32(S == 46)
	if S == 46 {
		goto K
	}
	if uint32(gz) <= 9 {
		goto K
	}
	gA = 0
	dq = S
	ek = bp
	ay = 0
	bX = gy
	dr = bU
	gH = bW
	bY = gA
	bZ = gA
aB:
	if gH != 0 {
		goto aC
	}
	br = ay
aD:
	if dr == 0 {
		goto L
	}
	if dq&-33 != 69 {
		goto L
	}
	m.StepsLeft = b - 1
	el = Fn781(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if el != int64(-9223372036854775807-1) {
		ci = el
		goto M
	}
	if l3 == 0 {
		goto N
	}
	ch = 0
	jK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if jK < ch {
		ci = ch
		goto M
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nW + -1
	ci = ch
M:
	r = ci + br
	cn = ay
	b0 = bX
	dA = bY
	U = bZ
aE:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+896))
	if aI != 0 {
		goto aF
	}
	gK = c + 32
	nY = m.G0
	aJ = nY - 16
	m.G0 = aJ
	co = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(d)))
	F = co & 4503599627370495
	cp = int64(uint64(co)>>52) & 2047
	if cp == 0 {
		goto aG
	}
	if cp == 2047 {
		goto aH
	}
	bs = F << 60
	bt = cp + 15360
	bu = int64(uint64(F) >> 4)
u:
	*(*int64)(unsafe.Add(a, uint32(gK))) = bs
	*(*int64)(unsafe.Add(a, uint32(gK)+8)) = bt<<48 | co&int64(-9223372036854775807-1) | bu
	m.G0 = aJ + 16
	jO = *(*int64)(unsafe.Add(a, uint32(c)+40))
	jP = *(*int64)(unsafe.Add(a, uint32(c)+32))
	f = jP
	g = jO
	goto b
O:
	S = gt
	bp = 0
	dj = gu
	bU = gv
	bV = gw
	bW = gx
	goto t
P:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if df == nF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = df + 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	dg = nG
aJ:
	if dg == 48 {
		goto aK
	}
	gt = dg
	gu = dd
	gv = gr
	gw = de
	gx = 1
	goto O
aL:
	*(*int32)(unsafe.Add(a, _consts[47])) = 28
	Q = 0
	goto s
aM:
	if ae != 48 {
		goto aN
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c8 == ns {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c8 + 1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	gk = nt
aP:
	if gk&-33 != 88 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn780(m, c+16, l1, t, ad, d, l3)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	jI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	f = jI
	g = jH
	goto b
g:
	eh = 0
	jG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if jG < eh {
		goto aR
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nr + -1
aR:
	*(*int32)(unsafe.Add(a, _consts[47])) = 28
	Q = eh
	goto s
ah:
	if fY != 78 {
		goto aM
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c2 == m5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c2 + 1
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	gb = m6
aT:
	if gb&-33 != 65 {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c3 == m9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c3 + 1
	na = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	gc = na
aV:
	if gc&-33 != 78 {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c4 == nd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c4 + 1
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	gd = ne
aX:
	if gd != 40 {
		goto aY
	}
	ge = 1
	R = ge
	c5 = ge
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c6 == ni {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c6 + 1
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	af = nj
a1:
	if uint32(af+-48) < 10 {
		goto v
	}
	if uint32(af+-65) < 26 {
		goto v
	}
	if af == 95 {
		goto v
	}
	if 26 <= uint32(af+-97) {
		goto a2
	}
v:
	gf = 1
	R = R + gf
	c5 = c5 + gf
	goto aZ
ai:
	m.StepsLeft = b - 1
	mz = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	fZ = mz
	goto aj
ak:
	m.StepsLeft = b - 1
	mD = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	f0 = mD
	goto al
am:
	m.StepsLeft = b - 1
	mH = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	f1 = mH
	goto an
ap:
	m.StepsLeft = b - 1
	mL = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	f3 = mL
	goto aq
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cY == mN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cY + 1
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	f4 = mO
a4:
	if f4&-33 == 73 {
		goto a5
	}
	bQ = 5
	goto q
a3:
	m.StepsLeft = b - 1
	mP = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	f4 = mP
	goto a4
a5:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cZ == mR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cZ + 1
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	f5 = mS
a7:
	if f5&-33 == 84 {
		goto a8
	}
	bQ = 6
	goto q
a6:
	m.StepsLeft = b - 1
	mT = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	f5 = mT
	goto a7
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c0 == mV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c0 + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	f6 = mW
ba:
	if f6&-33 == 89 {
		goto c
	}
	bQ = 7
	goto q
a9:
	m.StepsLeft = b - 1
	mX = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	f6 = mX
	goto ba
aw:
	if aF != 0 {
		goto bb
	}
	ee = 0
	bS = 0
	bm = ee
	bn = ee
	goto r
ax:
	bS = 32767
	bm = base.I64_extend_i32_u(aF) << 25
	bn = 0
	goto r
bb:
	ga = base.I32_clz(aF)
	m.StepsLeft = b - 1
	Fn7260(m, aE, base.I64_extend_i32_u(aF), 0, ga+81)
	a = m.M
	b = m.StepsLeft
	jB = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	jC = *(*int64)(unsafe.Add(a, uint32(aE)))
	bS = 16265 - ga
	bm = jB ^ 281474976710656
	bn = jC
	goto r
aS:
	m.StepsLeft = b - 1
	m7 = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	gb = m7
	goto aT
aU:
	m.StepsLeft = b - 1
	nb = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	gc = nb
	goto aV
aW:
	m.StepsLeft = b - 1
	nf = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	gd = nf
	goto aX
aY:
	cg = 0
	ef = 9223231299366420480
	jF = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if jF < cg {
		f = cg
		g = ef
		goto b
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nh + -1
	f = cg
	g = ef
	goto b
a2:
	bo = 9223231299366420480
	if af == 41 {
		f = cf
		g = bo
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ax < 0 {
		goto bc
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nm + -1
bc:
	if l3 == 0 {
		goto aL
	}
	eg = 0
	if R == 0 {
		f = eg
		g = bo
		goto b
	}
	if R&3 == 0 {
		gh = R
		goto bd
	}
	gg = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax < 0 {
		goto bf
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nn + -1
bf:
	c7 = gg + 1
	if c5&3 != c7 {
		gg = c7
		goto be
	}
	gh = R - c7
bd:
	if uint32(R) < 4 {
		f = eg
		g = bo
		goto b
	}
	gi = gh
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = base.B2i32(ax < 0)
	if ax < 0 {
		goto bh
	}
	np = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = np + -3
bh:
	if ax < 0 {
		goto bi
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nq + -1
bi:
	gj = gi + -4
	if gj != 0 {
		gi = gj
		goto bg
	}
	f = 0
	g = bo
	goto b
a0:
	m.StepsLeft = b - 1
	nk = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	af = nk
	goto a1
Q:
	gq = c9 - t
	aG = gp
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 48 {
		goto bj
	}
	if aG != 46 {
		goto bk
	}
	dd = c9
	gr = 1
	de = gq
	goto P
bl:
	m.StepsLeft = b - 1
	nz = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	gp = nz
	goto Q
aN:
	da = 0
	db = da - ad
	gn = db - t
	if ae == 46 {
		dd = db
		gr = da
		de = gn
		goto P
	}
	S = ae
	bp = 0
	dj = db
	bU = da
	bV = gn
	bW = 0
	goto t
aO:
	m.StepsLeft = b - 1
	nu = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	gk = nu
	goto aP
aQ:
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if jJ < 0 {
		bT = gl
		goto bm
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gm
	bT = gm
bm:
	c9 = 0 - ad
	nx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bT == nx {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bT + 1
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	gp = ny
	goto Q
bk:
	gt = aG
	gu = c9
	gv = 1
	gw = gq
	gx = 0
	goto O
bj:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dc != nB {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dc + 1
		nC = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
		aG = nC
		goto R
	}
	m.StepsLeft = b - 1
	nD = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	aG = nD
	goto R
aI:
	m.StepsLeft = b - 1
	nH = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	dg = nH
	goto aJ
aK:
	ei = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dh == nJ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dh + 1
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	di = nK
bp:
	ej = ei + -1
	if di == 48 {
		ei = ej
		goto bn
	}
	gs = 1
	S = di
	bp = ej
	dj = dd
	bU = gs
	bV = de
	bW = gs
	goto t
bo:
	m.StepsLeft = b - 1
	nL = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	di = nL
	goto bp
N:
	Q = 0
	goto s
w:
	if dw == 0 {
		r = cl
		cn = cm
		b0 = dx
		dA = dy
		U = dz
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 28
	goto N
S:
	jL = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if jL < 0 {
		cl = cj
		cm = ck
		dw = ds
		dx = dt
		dy = du
		dz = dv
		goto w
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = nX + -1
	cl = cj
	cm = ck
	dw = ds
	dx = dt
	dy = du
	dz = dv
	goto w
K:
	dk = 0
	aH = S
	X = bp
	Y = 0
	dl = nN
	dm = gz
	u = dk
	ag = bU
	ah = bW
	ai = dk
	C = dk
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl&1 == 0 {
		goto bq
	}
	if ah != 0 {
		goto br
	}
	Z = Y
	aa = Y
	aj = u
	ak = ag
	al = 1
	am = ai
	an = C
x:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if do == nR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = do + 1
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	T = nS
bt:
	dp = T + -48
	gG = base.B2i32(T == 46)
	if T == 46 {
		aH = T
		X = Z
		Y = aa
		dl = gG
		dm = dp
		u = aj
		ag = ak
		ah = al
		ai = am
		C = an
		goto T
	}
	if uint32(dp) < 10 {
		aH = T
		X = Z
		Y = aa
		dl = gG
		dm = dp
		u = aj
		ag = ak
		ah = al
		ai = am
		C = an
		goto T
	}
	dq = T
	ek = Z
	ay = aa
	bX = aj
	dr = ak
	gH = al
	bY = am
	bZ = an
	goto aB
bq:
	bq = Y + 1
	if 2044 < u {
		goto bu
	}
	gB = c + 896 + u<<2
	if C == 0 {
		gC = dm
		goto bv
	}
	nO = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = aH + nO*10 + -48
bv:
	if aH == 48 {
		goto bw
	}
	gD = base.I32_wrap_i64(bq)
bx:
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	gE = 1
	dn = C + gE
	nP = base.B2i32(dn == 9)
	if dn == 9 {
		goto by
	}
	gF = dn
bz:
	Z = X
	aa = bq
	aj = u + nP
	ak = gE
	al = ah
	am = gD
	an = gF
	goto x
br:
	cj = X
	ck = Y
	ds = base.B2i32(ag == 0)
	dt = u
	du = ai
	dv = C
	goto S
bu:
	if aH == 48 {
		Z = X
		aa = bq
		aj = u
		ak = ag
		al = ah
		am = ai
		an = C
		goto x
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = nQ | 1
	Z = X
	aa = bq
	aj = u
	ak = ag
	al = ah
	am = 18396
	an = C
	goto x
bw:
	gD = ai
	goto bx
by:
	gF = 0
	goto bz
bs:
	m.StepsLeft = b - 1
	nT = Fn7047(m, l1)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	T = nT
	goto bt
aC:
	br = ek
	goto aD
L:
	gI = 0
	gJ = base.B2i32(dr == gI)
	if dq < gI {
		cl = br
		cm = ay
		dw = gJ
		dx = bX
		dy = bY
		dz = bZ
		goto w
	}
	cj = br
	ck = ay
	ds = gJ
	dt = bX
	du = bY
	dv = bZ
	goto S
aF:
	if 9 < cn {
		goto y
	}
	if r != cn {
		goto y
	}
	if fX|base.B2i32(int32(uint32(aI)>>(uint(t)%32)) == 0) != 1 {
		goto y
	}
	gM = c + 80
	nZ = m.G0
	aK = nZ - 16
	m.G0 = aK
	if d != 0 {
		goto bA
	}
	em = 0
	ep = em
	eq = em
bB:
	*(*int64)(unsafe.Add(a, uint32(gM))) = ep
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = eq
	m.G0 = aK + 16
	gQ = c + 64
	n0 = m.G0
	aL = n0 - 16
	m.G0 = aL
	if aI != 0 {
		goto bC
	}
	er = 0
	es = er
	et = er
bD:
	*(*int64)(unsafe.Add(a, uint32(gQ))) = es
	*(*int64)(unsafe.Add(a, uint32(gQ)+8)) = et
	m.G0 = aL + 16
	jU = *(*int64)(unsafe.Add(a, uint32(c)+80))
	jV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	jW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	jX = *(*int64)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn7256(m, c+48, jU, jV, jW, jX)
	a = m.M
	b = m.StepsLeft
	jY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	jZ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	f = jZ
	g = jY
	goto b
aG:
	if base.B2i32(F == 0) == 0 {
		goto bE
	}
	cq = 0
	bs = cq
	bt = cq
	bu = cq
	goto u
aH:
	bs = F << 60
	bt = 32767
	bu = int64(uint64(F) >> 4)
	goto u
bE:
	gL = base.I32_wrap_i64(base.I64_clz(F))
	m.StepsLeft = b - 1
	Fn7260(m, aJ, F, 0, gL+49)
	a = m.M
	b = m.StepsLeft
	jM = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	jN = *(*int64)(unsafe.Add(a, uint32(aJ)))
	bs = jN
	bt = base.I64_extend_i32_u(15372 - gL)
	bu = jM ^ 281474976710656
	goto u
y:
	if r <= base.I64_extend_i32_u(int32(uint32(dj)>>1)) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 68
	gS = c + 128
	n1 = m.G0
	aM = n1 - 16
	m.G0 = aM
	if d != 0 {
		goto bG
	}
	eu = 0
	ex = eu
	ey = eu
bH:
	*(*int64)(unsafe.Add(a, uint32(gS))) = ex
	*(*int64)(unsafe.Add(a, uint32(gS)+8)) = ey
	m.G0 = aM + 16
	j2 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	ez = -1
	eA = 9223090561878065151
	m.StepsLeft = b - 1
	Fn7256(m, c+112, j2, j3, ez, eA)
	a = m.M
	b = m.StepsLeft
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	j5 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn7256(m, c+96, j4, j5, ez, eA)
	a = m.M
	b = m.StepsLeft
	j6 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	j7 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	f = j7
	g = j6
	goto b
bA:
	gN = d >> 31
	gO = d ^ gN - gN
	en = 0
	gP = base.I32_clz(gO)
	m.StepsLeft = b - 1
	Fn7260(m, aK, base.I64_extend_i32_u(gO), en, gP+81)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if d < 0 {
		goto bI
	}
	eo = en
bJ:
	jR = *(*int64)(unsafe.Add(a, uint32(aK)))
	ep = jR
	eq = jQ ^ 281474976710656 + base.I64_extend_i32_u(16414-gP)<<48 | eo
	goto bB
bI:
	eo = int64(-9223372036854775807 - 1)
	goto bJ
bC:
	gR = base.I32_clz(aI)
	m.StepsLeft = b - 1
	Fn7260(m, aL, base.I64_extend_i32_u(aI), 0, 112-(gR^31))
	a = m.M
	b = m.StepsLeft
	jS = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	jT = *(*int64)(unsafe.Add(a, uint32(aL)))
	es = jT
	et = jS ^ 281474976710656 + base.I64_extend_i32_u(16414-gR)<<48
	goto bD
bF:
	if base.I64_extend_i32_s(ad+-226) <= r {
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 68
	gW = c + 176
	n2 = m.G0
	aN = n2 - 16
	m.G0 = aN
	if d != 0 {
		goto bL
	}
	eB = 0
	eE = eB
	eF = eB
bM:
	*(*int64)(unsafe.Add(a, uint32(gW))) = eE
	*(*int64)(unsafe.Add(a, uint32(gW)+8)) = eF
	m.G0 = aN + 16
	ka = *(*int64)(unsafe.Add(a, uint32(c)+176))
	kb = *(*int64)(unsafe.Add(a, uint32(c)+184))
	eG = 0
	eH = 281474976710656
	m.StepsLeft = b - 1
	Fn7256(m, c+160, ka, kb, eG, eH)
	a = m.M
	b = m.StepsLeft
	kc = *(*int64)(unsafe.Add(a, uint32(c)+160))
	kd = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn7256(m, c+144, kc, kd, eG, eH)
	a = m.M
	b = m.StepsLeft
	ke = *(*int64)(unsafe.Add(a, uint32(c)+152))
	kf = *(*int64)(unsafe.Add(a, uint32(c)+144))
	f = kf
	g = ke
	goto b
bG:
	gT = d >> 31
	gU = d ^ gT - gT
	ev = 0
	gV = base.I32_clz(gU)
	m.StepsLeft = b - 1
	Fn7260(m, aM, base.I64_extend_i32_u(gU), ev, gV+81)
	a = m.M
	b = m.StepsLeft
	j0 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if d < 0 {
		goto bN
	}
	ew = ev
bO:
	j1 = *(*int64)(unsafe.Add(a, uint32(aM)))
	ex = j1
	ey = j0 ^ 281474976710656 + base.I64_extend_i32_u(16414-gV)<<48 | ew
	goto bH
bN:
	ew = int64(-9223372036854775807 - 1)
	goto bO
bK:
	if U == 0 {
		dC = b0
		goto bP
	}
	if 8 < U {
		goto bQ
	}
	g0 = c + 896 + b0<<2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = (1 - U) & 7
	if g2 != 0 {
		goto bR
	}
	dB = g1
	g9 = U
bS:
	if uint32(U+-2) < 7 {
		he = dB
		goto bT
	}
	ha = dB
	hb = g9 + -9
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = ha * 100000000
	hd = hb + 8
	if hd != 0 {
		ha = hc
		hb = hd
		goto bU
	}
	he = hc
bT:
	*(*int32)(unsafe.Add(a, uint32(g0))) = he
bQ:
	dC = b0 + 1
bP:
	D = base.I32_wrap_i64(r)
	if 9 <= dA {
		goto i
	}
	if 17 < r {
		goto i
	}
	if D < dA {
		goto i
	}
	if r != 9 {
		goto bV
	}
	hf = c + 224
	n3 = m.G0
	aO = n3 - 16
	m.G0 = aO
	if d != 0 {
		goto bW
	}
	eI = 0
	eL = eI
	eM = eI
bX:
	*(*int64)(unsafe.Add(a, uint32(hf))) = eL
	*(*int64)(unsafe.Add(a, uint32(hf)+8)) = eM
	m.G0 = aO + 16
	hj = c + 208
	dD = *(*int32)(unsafe.Add(a, uint32(c)+896))
	n4 = m.G0
	aP = n4 - 16
	m.G0 = aP
	if dD != 0 {
		goto bY
	}
	eN = 0
	eO = eN
	eP = eN
bZ:
	*(*int64)(unsafe.Add(a, uint32(hj))) = eO
	*(*int64)(unsafe.Add(a, uint32(hj)+8)) = eP
	m.G0 = aP + 16
	kk = *(*int64)(unsafe.Add(a, uint32(c)+224))
	kl = *(*int64)(unsafe.Add(a, uint32(c)+232))
	km = *(*int64)(unsafe.Add(a, uint32(c)+208))
	kn = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn7256(m, c+192, kk, kl, km, kn)
	a = m.M
	b = m.StepsLeft
	ko = *(*int64)(unsafe.Add(a, uint32(c)+200))
	kp = *(*int64)(unsafe.Add(a, uint32(c)+192))
	f = kp
	g = ko
	goto b
bL:
	gX = d >> 31
	gY = d ^ gX - gX
	eC = 0
	gZ = base.I32_clz(gY)
	m.StepsLeft = b - 1
	Fn7260(m, aN, base.I64_extend_i32_u(gY), eC, gZ+81)
	a = m.M
	b = m.StepsLeft
	j8 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if d < 0 {
		goto b0
	}
	eD = eC
b1:
	j9 = *(*int64)(unsafe.Add(a, uint32(aN)))
	eE = j9
	eF = j8 ^ 281474976710656 + base.I64_extend_i32_u(16414-gZ)<<48 | eD
	goto bM
b0:
	eD = int64(-9223372036854775807 - 1)
	goto b1
bR:
	g3 = g1
	g4 = U
	g5 = g2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = g4 + 1
	g7 = g3 * 10
	g8 = g5 + -1
	if g8 != 0 {
		g3 = g7
		g4 = g6
		g5 = g8
		goto b2
	}
	dB = g7
	g9 = g6
	goto bS
i:
	dF = dC<<2 + (c + 896) + 4
	dG = dC + 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = dG + -1
	hG = dF + -4
	ob = *(*int32)(unsafe.Add(a, uint32(dF+-8)))
	if ob == 0 {
		dF = hG
		dG = aW
		goto b3
	}
	dH = base.I32_rem_s(D, int32(9))
	if dH != 0 {
		goto b4
	}
	hO = D
	hP = 0
	hQ = aW
b5:
	aX = hO
	ao = hP
	hR = hQ
	hS = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = hR
	dR = hS
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX < 36 {
		goto b8
	}
	if aX != 36 {
		goto U
	}
	od = *(*int32)(unsafe.Add(a, uint32(c+896+ao<<2)))
	if 10384592 < uint32(od) {
		goto U
	}
b8:
	v = b8
	hT = 0
	hU = b8 + 2047
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = hU & 2047
	hV = c + 896 + ap<<2
	kW = int64(*(*uint32)(unsafe.Add(a, uint32(hV))))
	bv = kW<<29 + base.I64_extend_i32_u(hT)
	if 1000000001 <= uint64(bv) {
		goto ca
	}
	cr = bv
	b9 = 0
cb:
	*(*uint32)(unsafe.Add(a, uint32(hV))) = uint32(cr)
	if cr == 0 {
		goto cc
	}
	hW = v
cd:
	if ap == ao {
		goto ce
	}
	hX = hW
cf:
	dS = (v + -1) & 2047
	if ap != dS {
		goto cg
	}
	hY = hX
ch:
	if ap != ao {
		v = hY
		hT = b9
		hU = ap + -1
		goto b9
	}
	hZ = dR + -29
	if b9 == 0 {
		b8 = v
		dR = hZ
		goto b7
	}
	dT = (ao + -1) & 2047
	if dT == v {
		goto ci
	}
	h3 = v
cj:
	*(*int32)(unsafe.Add(a, uint32(c+896+dT<<2))) = b9
	aX = aX + 9
	ao = dT
	hR = h3
	hS = hZ
	goto b6
bV:
	if 8 < r {
		goto ck
	}
	hl = c + 304
	n5 = m.G0
	aQ = n5 - 16
	m.G0 = aQ
	if d != 0 {
		goto cl
	}
	eQ = 0
	eT = eQ
	eU = eQ
cm:
	*(*int64)(unsafe.Add(a, uint32(hl))) = eT
	*(*int64)(unsafe.Add(a, uint32(hl)+8)) = eU
	m.G0 = aQ + 16
	hp = c + 288
	dE = *(*int32)(unsafe.Add(a, uint32(c)+896))
	n6 = m.G0
	aR = n6 - 16
	m.G0 = aR
	if dE != 0 {
		goto cn
	}
	eV = 0
	eW = eV
	eX = eV
co:
	*(*int64)(unsafe.Add(a, uint32(hp))) = eW
	*(*int64)(unsafe.Add(a, uint32(hp)+8)) = eX
	m.G0 = aR + 16
	ku = *(*int64)(unsafe.Add(a, uint32(c)+304))
	kv = *(*int64)(unsafe.Add(a, uint32(c)+312))
	kw = *(*int64)(unsafe.Add(a, uint32(c)+288))
	kx = *(*int64)(unsafe.Add(a, uint32(c)+296))
	m.StepsLeft = b - 1
	Fn7256(m, c+272, ku, kv, kw, kx)
	a = m.M
	b = m.StepsLeft
	hr = c + 256
	b1 = *(*int32)(unsafe.Add(a, uint32((8-D)<<2)+uint32(_consts[54])))
	n7 = m.G0
	aS = n7 - 16
	m.G0 = aS
	if b1 != 0 {
		goto cp
	}
	eY = 0
	e1 = eY
	e2 = eY
cq:
	*(*int64)(unsafe.Add(a, uint32(hr))) = e1
	*(*int64)(unsafe.Add(a, uint32(hr)+8)) = e2
	m.G0 = aS + 16
	kA = *(*int64)(unsafe.Add(a, uint32(c)+272))
	kB = *(*int64)(unsafe.Add(a, uint32(c)+280))
	kC = *(*int64)(unsafe.Add(a, uint32(c)+256))
	kD = *(*int64)(unsafe.Add(a, uint32(c)+264))
	m.StepsLeft = b - 1
	Fn7249(m, c+240, kA, kB, kC, kD)
	a = m.M
	b = m.StepsLeft
	kE = *(*int64)(unsafe.Add(a, uint32(c)+248))
	kF = *(*int64)(unsafe.Add(a, uint32(c)+240))
	f = kF
	g = kE
	goto b
bW:
	hg = d >> 31
	hh = d ^ hg - hg
	eJ = 0
	hi = base.I32_clz(hh)
	m.StepsLeft = b - 1
	Fn7260(m, aO, base.I64_extend_i32_u(hh), eJ, hi+81)
	a = m.M
	b = m.StepsLeft
	kg = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if d < 0 {
		goto cr
	}
	eK = eJ
cs:
	kh = *(*int64)(unsafe.Add(a, uint32(aO)))
	eL = kh
	eM = kg ^ 281474976710656 + base.I64_extend_i32_u(16414-hi)<<48 | eK
	goto bX
cr:
	eK = int64(-9223372036854775807 - 1)
	goto cs
bY:
	hk = base.I32_clz(dD)
	m.StepsLeft = b - 1
	Fn7260(m, aP, base.I64_extend_i32_u(dD), 0, 112-(hk^31))
	a = m.M
	b = m.StepsLeft
	ki = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	kj = *(*int64)(unsafe.Add(a, uint32(aP)))
	eO = kj
	eP = ki ^ 281474976710656 + base.I64_extend_i32_u(16414-hk)<<48
	goto bZ
ck:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+896))
	hv = t + D*-3 + 27
	if 30 < hv {
		goto ct
	}
	if int32(uint32(b2)>>(uint(hv)%32)) != 0 {
		goto i
	}
ct:
	hw = c + 384
	n8 = m.G0
	aT = n8 - 16
	m.G0 = aT
	if d != 0 {
		goto cu
	}
	e3 = 0
	e6 = e3
	e7 = e3
cv:
	*(*int64)(unsafe.Add(a, uint32(hw))) = e6
	*(*int64)(unsafe.Add(a, uint32(hw)+8)) = e7
	m.G0 = aT + 16
	hA = c + 368
	n9 = m.G0
	aU = n9 - 16
	m.G0 = aU
	if b2 != 0 {
		goto cw
	}
	e8 = 0
	e9 = e8
	fa = e8
cx:
	*(*int64)(unsafe.Add(a, uint32(hA))) = e9
	*(*int64)(unsafe.Add(a, uint32(hA)+8)) = fa
	m.G0 = aU + 16
	kK = *(*int64)(unsafe.Add(a, uint32(c)+384))
	kL = *(*int64)(unsafe.Add(a, uint32(c)+392))
	kM = *(*int64)(unsafe.Add(a, uint32(c)+368))
	kN = *(*int64)(unsafe.Add(a, uint32(c)+376))
	m.StepsLeft = b - 1
	Fn7256(m, c+352, kK, kL, kM, kN)
	a = m.M
	b = m.StepsLeft
	hC = c + 336
	b3 = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[55])))
	oa = m.G0
	aV = oa - 16
	m.G0 = aV
	if b3 != 0 {
		goto cy
	}
	fb = 0
	fe = fb
	ff = fb
cz:
	*(*int64)(unsafe.Add(a, uint32(hC))) = fe
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = ff
	m.G0 = aV + 16
	kQ = *(*int64)(unsafe.Add(a, uint32(c)+352))
	kR = *(*int64)(unsafe.Add(a, uint32(c)+360))
	kS = *(*int64)(unsafe.Add(a, uint32(c)+336))
	kT = *(*int64)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn7256(m, c+320, kQ, kR, kS, kT)
	a = m.M
	b = m.StepsLeft
	kU = *(*int64)(unsafe.Add(a, uint32(c)+328))
	kV = *(*int64)(unsafe.Add(a, uint32(c)+320))
	f = kV
	g = kU
	goto b
cl:
	hm = d >> 31
	hn = d ^ hm - hm
	eR = 0
	ho = base.I32_clz(hn)
	m.StepsLeft = b - 1
	Fn7260(m, aQ, base.I64_extend_i32_u(hn), eR, ho+81)
	a = m.M
	b = m.StepsLeft
	kq = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if d < 0 {
		goto cA
	}
	eS = eR
cB:
	kr = *(*int64)(unsafe.Add(a, uint32(aQ)))
	eT = kr
	eU = kq ^ 281474976710656 + base.I64_extend_i32_u(16414-ho)<<48 | eS
	goto cm
cA:
	eS = int64(-9223372036854775807 - 1)
	goto cB
cn:
	hq = base.I32_clz(dE)
	m.StepsLeft = b - 1
	Fn7260(m, aR, base.I64_extend_i32_u(dE), 0, 112-(hq^31))
	a = m.M
	b = m.StepsLeft
	ks = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	kt = *(*int64)(unsafe.Add(a, uint32(aR)))
	eW = kt
	eX = ks ^ 281474976710656 + base.I64_extend_i32_u(16414-hq)<<48
	goto co
cp:
	hs = b1 >> 31
	ht = b1 ^ hs - hs
	eZ = 0
	hu = base.I32_clz(ht)
	m.StepsLeft = b - 1
	Fn7260(m, aS, base.I64_extend_i32_u(ht), eZ, hu+81)
	a = m.M
	b = m.StepsLeft
	ky = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if b1 < 0 {
		goto cC
	}
	e0 = eZ
cD:
	kz = *(*int64)(unsafe.Add(a, uint32(aS)))
	e1 = kz
	e2 = ky ^ 281474976710656 + base.I64_extend_i32_u(16414-hu)<<48 | e0
	goto cq
cC:
	e0 = int64(-9223372036854775807 - 1)
	goto cD
cu:
	hx = d >> 31
	hy = d ^ hx - hx
	e4 = 0
	hz = base.I32_clz(hy)
	m.StepsLeft = b - 1
	Fn7260(m, aT, base.I64_extend_i32_u(hy), e4, hz+81)
	a = m.M
	b = m.StepsLeft
	kG = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	if d < 0 {
		goto cE
	}
	e5 = e4
cF:
	kH = *(*int64)(unsafe.Add(a, uint32(aT)))
	e6 = kH
	e7 = kG ^ 281474976710656 + base.I64_extend_i32_u(16414-hz)<<48 | e5
	goto cv
cE:
	e5 = int64(-9223372036854775807 - 1)
	goto cF
cw:
	hB = base.I32_clz(b2)
	m.StepsLeft = b - 1
	Fn7260(m, aU, base.I64_extend_i32_u(b2), 0, 112-(hB^31))
	a = m.M
	b = m.StepsLeft
	kI = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	kJ = *(*int64)(unsafe.Add(a, uint32(aU)))
	e9 = kJ
	fa = kI ^ 281474976710656 + base.I64_extend_i32_u(16414-hB)<<48
	goto cx
cy:
	hD = b3 >> 31
	hE = b3 ^ hD - hD
	fc = 0
	hF = base.I32_clz(hE)
	m.StepsLeft = b - 1
	Fn7260(m, aV, base.I64_extend_i32_u(hE), fc, hF+81)
	a = m.M
	b = m.StepsLeft
	kO = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if b3 < 0 {
		goto cG
	}
	fd = fc
cH:
	kP = *(*int64)(unsafe.Add(a, uint32(aV)))
	fe = kP
	ff = kO ^ 281474976710656 + base.I64_extend_i32_u(16414-hF)<<48 | fd
	goto cz
cG:
	fd = int64(-9223372036854775807 - 1)
	goto cH
b4:
	if r < 0 {
		goto cI
	}
	dI = dH
cJ:
	if aW != 0 {
		goto cK
	}
	hH = 0
	dO = D
	dP = hH
	dQ = hH
V:
	hO = dO - dI + 9
	hP = dP
	hQ = dQ
	goto b5
cI:
	dI = dH + 9
	goto cJ
cK:
	dJ = *(*int32)(unsafe.Add(a, uint32((8-dI)<<2)+uint32(_consts[54])))
	oc = base.I32_div_s(int32(1000000000), dJ)
	dK = 0
	b4 = c + 896
	dL = dK
	dM = D
	b5 = dK
	hI = dK
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	hK = base.I32_div_u_s(hJ, dJ)
	hL = hK + hI
	*(*int32)(unsafe.Add(a, uint32(b4))) = hL
	hM = base.B2i32(dL == b5) & base.B2i32(hL == 0)
	if hM != 0 {
		goto cM
	}
	b6 = b5
cN:
	if hM != 0 {
		goto cO
	}
	b7 = dM
cP:
	dN = (hJ - hK*dJ) * oc
	hN = dL + 1
	if aW != hN {
		b4 = b4 + 4
		dL = hN
		dM = b7
		b5 = b6
		hI = dN
		goto cL
	}
	if dN == 0 {
		dO = b7
		dP = b6
		dQ = aW
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = dN
	dO = b7
	dP = b6
	dQ = dG + 0
	goto V
cM:
	b6 = (b5 + 1) & 2047
	goto cN
cO:
	b7 = dM + -9
	goto cP
cQ:
	h4 = aX
	h5 = ao
	e = b8
	h6 = dR
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = c + 896
	aZ = 2047
	aq = 2
	h7 = aY + (e+-1)&aZ<<(uint(aq)%32)
	dU = (e + 1) & aZ
	w = h4
	l = h5
	V = h6
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = l & 2047
	if h8 == e {
		goto cS
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+896+h8<<2)))
	if uint32(dV) < 10384593 {
		goto f
	}
	if dV != 10384593 {
		goto d
	}
	h9 = (l + 1) & 2047
	if h9 == e {
		goto f
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c+896+h9<<2)))
	if uint32(ia) < 717069655 {
		goto f
	}
	if ia != 717069655 {
		goto d
	}
	ib = (l + 2) & 2047
	if ib == e {
		goto f
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c+896+ib<<2)))
	if uint32(ic) < 257060992 {
		goto f
	}
	if ic != 257060992 {
		goto d
	}
	id = (l + 3) & 2047
	if id == e {
		goto f
	}
	og = *(*int32)(unsafe.Add(a, uint32(c+896+id<<2)))
	if 658440191 < uint32(og) {
		goto d
	}
	if w != 36 {
		goto d
	}
	as = 10384593
	a1 = e
	n = l
	at = V
z:
	iv = c + 880
	ok = m.G0
	a2 = ok - 16
	m.G0 = a2
	if as != 0 {
		goto cT
	}
	fi = 0
	fj = fi
	fk = fi
cU:
	*(*int64)(unsafe.Add(a, uint32(iv))) = fj
	*(*int64)(unsafe.Add(a, uint32(iv)+8)) = fk
	m.G0 = a2 + 16
	kZ = *(*int64)(unsafe.Add(a, uint32(c)+888))
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+880))
	ix = (n + 1) & 2047
	if ix != a1 {
		d0 = a1
		goto cV
	}
	iy = 2
	iz = (n + iy) & 2047
	*(*int32)(unsafe.Add(a, uint32(c+896+iz<<(uint(iy)%32)+-4))) = 0
	d0 = iz
cV:
	iA = c + 864
	d1 = *(*int32)(unsafe.Add(a, uint32(c+896+ix<<2)))
	ol = m.G0
	a3 = ol - 16
	m.G0 = a3
	if d1 != 0 {
		goto cW
	}
	fl = 0
	fm = fl
	fn = fl
cX:
	*(*int64)(unsafe.Add(a, uint32(iA))) = fm
	*(*int64)(unsafe.Add(a, uint32(iA)+8)) = fn
	m.G0 = a3 + 16
	m.StepsLeft = b - 1
	Fn7256(m, c+848, k0, kZ, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int64)(unsafe.Add(a, uint32(c)+848))
	k4 = *(*int64)(unsafe.Add(a, uint32(c)+856))
	k5 = *(*int64)(unsafe.Add(a, uint32(c)+864))
	k6 = *(*int64)(unsafe.Add(a, uint32(c)+872))
	m.StepsLeft = b - 1
	Fn7245(m, c+832, k3, k4, k5, k6)
	a = m.M
	b = m.StepsLeft
	k7 = *(*int64)(unsafe.Add(a, uint32(c)+840))
	k8 = *(*int64)(unsafe.Add(a, uint32(c)+832))
	iC = (n + 2) & 2047
	if iC != d0 {
		d2 = d0
		goto cY
	}
	iD = (n + 3) & 2047
	*(*int32)(unsafe.Add(a, uint32(c+896+iD<<2+-4))) = 0
	d2 = iD
cY:
	iE = c + 816
	d3 = *(*int32)(unsafe.Add(a, uint32(c+896+iC<<2)))
	om = m.G0
	a4 = om - 16
	m.G0 = a4
	if d3 != 0 {
		goto cZ
	}
	fo = 0
	fp = fo
	fq = fo
c0:
	*(*int64)(unsafe.Add(a, uint32(iE))) = fp
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = fq
	m.G0 = a4 + 16
	m.StepsLeft = b - 1
	Fn7256(m, c+800, k8, k7, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	lb = *(*int64)(unsafe.Add(a, uint32(c)+800))
	lc = *(*int64)(unsafe.Add(a, uint32(c)+808))
	ld = *(*int64)(unsafe.Add(a, uint32(c)+816))
	le = *(*int64)(unsafe.Add(a, uint32(c)+824))
	m.StepsLeft = b - 1
	Fn7245(m, c+784, lb, lc, ld, le)
	a = m.M
	b = m.StepsLeft
	lf = *(*int64)(unsafe.Add(a, uint32(c)+792))
	lg = *(*int64)(unsafe.Add(a, uint32(c)+784))
	iG = (n + 3) & 2047
	if iG != d2 {
		cd = d2
		goto c1
	}
	iH = (n + 4) & 2047
	*(*int32)(unsafe.Add(a, uint32(c+896+iH<<2+-4))) = 0
	cd = iH
c1:
	iI = c + 768
	d4 = *(*int32)(unsafe.Add(a, uint32(c+896+iG<<2)))
	on = m.G0
	a5 = on - 16
	m.G0 = a5
	if d4 != 0 {
		goto c2
	}
	fr = 0
	fs = fr
	ft = fr
c3:
	*(*int64)(unsafe.Add(a, uint32(iI))) = fs
	*(*int64)(unsafe.Add(a, uint32(iI)+8)) = ft
	m.G0 = a5 + 16
	fu = 0
	m.StepsLeft = b - 1
	Fn7256(m, c+752, lg, lf, fu, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	lj = *(*int64)(unsafe.Add(a, uint32(c)+752))
	lk = *(*int64)(unsafe.Add(a, uint32(c)+760))
	ll = *(*int64)(unsafe.Add(a, uint32(c)+768))
	lm = *(*int64)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn7245(m, c+736, lj, lk, ll, lm)
	a = m.M
	b = m.StepsLeft
	iK = c + 720
	oo = m.G0
	a6 = oo - 16
	m.G0 = a6
	if d != 0 {
		goto c4
	}
	fv = 0
	fy = fv
	fz = fv
c5:
	*(*int64)(unsafe.Add(a, uint32(iK))) = fy
	*(*int64)(unsafe.Add(a, uint32(iK)+8)) = fz
	m.G0 = a6 + 16
	lp = *(*int64)(unsafe.Add(a, uint32(c)+736))
	lq = *(*int64)(unsafe.Add(a, uint32(c)+744))
	lr = *(*int64)(unsafe.Add(a, uint32(c)+720))
	ls = *(*int64)(unsafe.Add(a, uint32(c)+728))
	m.StepsLeft = b - 1
	Fn7256(m, c+704, lp, lq, lr, ls)
	a = m.M
	b = m.StepsLeft
	bw = *(*int64)(unsafe.Add(a, uint32(c)+712))
	cs = *(*int64)(unsafe.Add(a, uint32(c)+704))
	iO = at + 113
	a7 = iO - ad
	iP = 0
	if iP < a7 {
		goto c6
	}
	iQ = iP
c7:
	op = base.B2i32(a7 < t)
	if a7 < t {
		goto c8
	}
	E = t
c9:
	if uint32(E) <= 112 {
		goto da
	}
	ct = 0
	I = fu
	J = ct
	fE = bw
	fF = cs
	fG = ct
	fH = ct
db:
	i5 = (n + 4) & 2047
	if i5 == cd {
		A = I
		q = J
		goto dc
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+896+i5<<2)))
	if 499999999 < uint32(d5) {
		goto dd
	}
	if d5 != 0 {
		goto de
	}
	if (n+5)&2047 == cd {
		x = I
		y = J
		goto j
	}
de:
	i6 = c + 512
	ot = m.G0
	bd = ot - 16
	m.G0 = bd
	cA = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(d), float64(0.25)))
	K = cA & 4503599627370495
	cB = int64(uint64(cA)>>52) & 2047
	if cB == 0 {
		goto df
	}
	if cB == 2047 {
		goto dg
	}
	bD = K << 60
	bE = cB + 15360
	bF = int64(uint64(K) >> 4)
A:
	*(*int64)(unsafe.Add(a, uint32(i6))) = bD
	*(*int64)(unsafe.Add(a, uint32(i6)+8)) = bE<<48 | cA&int64(-9223372036854775807-1) | bF
	m.G0 = bd + 16
	lI = *(*int64)(unsafe.Add(a, uint32(c)+512))
	lJ = *(*int64)(unsafe.Add(a, uint32(c)+520))
	m.StepsLeft = b - 1
	Fn7245(m, c+496, I, J, lI, lJ)
	a = m.M
	b = m.StepsLeft
	lK = *(*int64)(unsafe.Add(a, uint32(c)+504))
	lL = *(*int64)(unsafe.Add(a, uint32(c)+496))
	x = lL
	y = lK
j:
	i = 0
	fI = 4611404543450677248
	m.StepsLeft = b - 1
	Fn7119(m, c+480, x, y, i, fI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7245(m, c+464, x, y, i, fI)
	a = m.M
	b = m.StepsLeft
	l8 = *(*int64)(unsafe.Add(a, uint32(c)+472))
	ab = *(*int64)(unsafe.Add(a, uint32(c)+480))
	z = *(*int64)(unsafe.Add(a, uint32(c)+488))
	cM = z & 9223372036854775807
	fJ = 9223090561878065152
	if cM == fJ {
		goto dh
	}
	je = base.B2i32(uint64(fJ) < uint64(cM))
di:
	if je != 0 {
		jh = 1
		goto X
	}
	if base.B2i32(i|ab|(0|cM) == 0) == 0 {
		goto dj
	}
	au = 0
k:
	if au != 0 {
		goto dk
	}
	fK = l8
dl:
	ox = base.B2i32(111 < uint32(E))
	if 111 < uint32(E) {
		goto dm
	}
	fL = fK
dn:
	l9 = *(*int64)(unsafe.Add(a, uint32(c)+464))
	if au != 0 {
		goto do
	}
	fM = l9
dp:
	if 111 < uint32(E) {
		goto dq
	}
	fN = fM
dr:
	A = fN
	q = fL
dc:
	m.StepsLeft = b - 1
	Fn7245(m, c+448, fF, fE, A, q)
	a = m.M
	b = m.StepsLeft
	ji = c + 432
	ma = *(*int64)(unsafe.Add(a, uint32(c)+448))
	mb = *(*int64)(unsafe.Add(a, uint32(c)+456))
	oy = m.G0
	jj = 16
	bh = oy - jj
	m.G0 = bh
	m.StepsLeft = b - 1
	Fn7245(m, bh, ma, mb, fG, fH^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	mc = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	md = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(ji))) = md
	*(*int64)(unsafe.Add(a, uint32(ji)+8)) = mc
	m.G0 = bh + jj
	bP = *(*int64)(unsafe.Add(a, uint32(c)+440))
	s = *(*int64)(unsafe.Add(a, uint32(c)+432))
	if iO&2147483647 <= bV+-2 {
		az = bP
		k = at
		aA = s
		goto Y
	}
	j = 0
	m.StepsLeft = b - 1
	Fn7256(m, c+416, s, bP, j, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	cN = q & 9223372036854775807
	fO = 9223090561878065152
	if cN == fO {
		goto ds
	}
	jk = base.B2i32(uint64(fO) < uint64(cN))
dt:
	if jk != 0 {
		jn = 1
		goto Z
	}
	if base.B2i32(j|A|(0|cN) == 0) == 0 {
		goto du
	}
	bi = 0
l:
	fP = 9223372036854775807
	B = bP & fP
	ac = 0
	P = 4643211215818981376
	d6 = -1
	cO = B & fP
	fQ = 9223090561878065152
	if cO == fQ {
		goto dv
	}
	jo = base.B2i32(uint64(fQ) < uint64(cO))
dw:
	if jo != 0 {
		ce = d6
		goto m
	}
	if base.B2i32(ac|s|(4643211215818981376|cO) == 0) == 0 {
		goto dx
	}
	av = 0
aa:
	me = *(*int64)(unsafe.Add(a, uint32(c)+424))
	oz = base.B2i32(-1 < av)
	if -1 < av {
		goto dy
	}
	cP = bP
dz:
	mf = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if -1 < av {
		goto dA
	}
	cQ = s
dB:
	d7 = at + oz
	if bV < d7+110 {
		goto dC
	}
	d8 = 0
	if op&(base.B2i32(E != a7)|base.B2i32(av < d8))&base.B2i32(bi != d8) == d8 {
		az = cP
		k = d7
		aA = cQ
		goto Y
	}
dC:
	*(*int32)(unsafe.Add(a, _consts[47])) = 68
	az = cP
	k = d7
	aA = cQ
Y:
	jr = c + 400
	oA = m.G0
	h = oA - 80
	m.G0 = h
	if k < 16384 {
		goto dD
	}
	m.StepsLeft = b - 1
	Fn7256(m, h+32, aA, az, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	fR = *(*int64)(unsafe.Add(a, uint32(h)+40))
	fS = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if 32767 <= uint32(k) {
		goto dE
	}
	aB = fS
	aC = fR
	bj = k + -16383
n:
	m.StepsLeft = b - 1
	Fn7256(m, h, aB, aC, 0, base.I64_extend_i32_u(bj+16383)<<48)
	a = m.M
	b = m.StepsLeft
	mk = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(jr)+8)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(jr))) = ml
	m.G0 = h + 80
	mm = *(*int64)(unsafe.Add(a, uint32(c)+408))
	mn = *(*int64)(unsafe.Add(a, uint32(c)+400))
	f = mn
	g = mm
	goto b
U:
	goto cQ
ca:
	fg = 1000000000
	fh = base.I64_div_u_s(bv, fg)
	cr = bv - fh*fg
	b9 = base.I32_wrap_i64(fh)
	goto cb
cc:
	hW = ap
	goto cd
ce:
	hX = v
	goto cf
cg:
	hY = v
	goto ch
ci:
	h0 = c + 896
	h1 = 2
	h2 = h0 + (v+2046)&2047<<(uint(h1)%32)
	oe = *(*int32)(unsafe.Add(a, uint32(h2)))
	of = *(*int32)(unsafe.Add(a, uint32(h0+dS<<(uint(h1)%32))))
	*(*int32)(unsafe.Add(a, uint32(h2))) = oe | of
	h3 = dS
	goto cj
ab:
	is = c + 896
	it = (e + 1) & 2047
	iu = 2
	*(*int32)(unsafe.Add(a, uint32(is+it<<(uint(iu)%32)+-4))) = 0
	oj = *(*int32)(unsafe.Add(a, uint32(is+e<<(uint(iu)%32))))
	as = oj
	a1 = it
	n = iq
	at = ir
	goto z
dF:
	cc = W + V
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < 2048 {
		goto dH
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aY+e&aZ<<(uint(aq)%32))))
	if uint32(dZ) < 10384593 {
		goto B
	}
	if dZ != 10384593 {
		goto e
	}
	in = *(*int32)(unsafe.Add(a, uint32(aY+dU<<(uint(aq)%32))))
	if uint32(in) < 717069655 {
		goto B
	}
	if in != 717069655 {
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(aY+(e+aq)&aZ<<(uint(aq)%32))))
	if uint32(io) < 257060992 {
		goto B
	}
	if io != 257060992 {
		goto e
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aY+(e+3)&aZ<<(uint(aq)%32))))
	if 658440191 < uint32(oi) {
		goto e
	}
	if im == 0 {
		goto e
	}
	ip = 10384593
dI:
	as = ip
	a1 = e
	n = e
	at = cc
	goto z
d:
	if 45 < w {
		goto dJ
	}
	W = 1
dK:
	if l == e {
		goto dL
	}
	dW = W + V
	ie = -1
	ca = l
	ig = 0
	dX = w
	cb = l
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = c + 896 + ca<<2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = int32(uint32(ii)>>(uint(W)%32)) + ig
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij
	ik = base.B2i32(ca == cb) & base.B2i32(ij == 0)
	if ik != 0 {
		goto dN
	}
	ar = cb
dO:
	if ik != 0 {
		goto dP
	}
	a0 = dX
dQ:
	dY = ii & int32(int64(ie<<(uint(W)%32))^int64(ie)) * int32(base.Ui32(int32(1000000000))>>(uint(W)%32))
	il = (ca + 1) & 2047
	if il != e {
		ca = il
		ig = dY
		dX = a0
		cb = ar
		goto dM
	}
	if dY != 0 {
		goto dR
	}
	w = a0
	l = ar
	V = dW
	goto W
cS:
	if w == 36 {
		iq = l
		ir = V
		goto ab
	}
	goto d
f:
	if w != 36 {
		goto d
	}
	as = dV
	a1 = e
	n = l
	at = V
	goto z
dJ:
	W = 9
	goto dK
dR:
	if dU == ar {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c+896+e<<2))) = dY
	h4 = a0
	h5 = ar
	e = dU
	h6 = dW
	goto cR
dL:
	im = base.B2i32(w == 36)
	goto dF
dN:
	ar = (cb + 1) & 2047
	goto dO
dP:
	a0 = dX + -9
	goto dQ
dS:
	oh = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = oh | 1
	w = a0
	l = ar
	V = dW
	goto W
dT:
	iq = e
	ir = cc
	goto ab
e:
	cc = cc + W
	goto dG
dH:
	if w == 36 {
		goto dT
	}
	goto e
B:
	if im == 0 {
		goto e
	}
	ip = dZ
	goto dI
cT:
	iw = base.I32_clz(as)
	m.StepsLeft = b - 1
	Fn7260(m, a2, base.I64_extend_i32_u(as), 0, 112-(iw^31))
	a = m.M
	b = m.StepsLeft
	kX = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	kY = *(*int64)(unsafe.Add(a, uint32(a2)))
	fj = kY
	fk = kX ^ 281474976710656 + base.I64_extend_i32_u(16414-iw)<<48
	goto cU
cW:
	iB = base.I32_clz(d1)
	m.StepsLeft = b - 1
	Fn7260(m, a3, base.I64_extend_i32_u(d1), 0, 112-(iB^31))
	a = m.M
	b = m.StepsLeft
	k1 = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	k2 = *(*int64)(unsafe.Add(a, uint32(a3)))
	fm = k2
	fn = k1 ^ 281474976710656 + base.I64_extend_i32_u(16414-iB)<<48
	goto cX
cZ:
	iF = base.I32_clz(d3)
	m.StepsLeft = b - 1
	Fn7260(m, a4, base.I64_extend_i32_u(d3), 0, 112-(iF^31))
	a = m.M
	b = m.StepsLeft
	k9 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	la = *(*int64)(unsafe.Add(a, uint32(a4)))
	fp = la
	fq = k9 ^ 281474976710656 + base.I64_extend_i32_u(16414-iF)<<48
	goto c0
c2:
	iJ = base.I32_clz(d4)
	m.StepsLeft = b - 1
	Fn7260(m, a5, base.I64_extend_i32_u(d4), 0, 112-(iJ^31))
	a = m.M
	b = m.StepsLeft
	lh = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	li = *(*int64)(unsafe.Add(a, uint32(a5)))
	fs = li
	ft = lh ^ 281474976710656 + base.I64_extend_i32_u(16414-iJ)<<48
	goto c3
c4:
	iL = d >> 31
	iM = d ^ iL - iL
	fw = 0
	iN = base.I32_clz(iM)
	m.StepsLeft = b - 1
	Fn7260(m, a6, base.I64_extend_i32_u(iM), fw, iN+81)
	a = m.M
	b = m.StepsLeft
	ln = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if d < 0 {
		goto dU
	}
	fx = fw
dV:
	lo = *(*int64)(unsafe.Add(a, uint32(a6)))
	fy = lo
	fz = ln ^ 281474976710656 + base.I64_extend_i32_u(16414-iN)<<48 | fx
	goto c5
dU:
	fx = int64(-9223372036854775807 - 1)
	goto dV
da:
	iR = c + 688
	ec = float64(1)
	o = 225 - E
	if o < 1024 {
		goto dW
	}
	jw = base.F64_mul(ec, float64(8.98846567431158e+307))
	if 2047 <= uint32(o) {
		goto dX
	}
	bk = jw
	a8 = o + -1023
o:
	oq = m.G0
	a9 = oq - 16
	m.G0 = a9
	cu = base.I64_reinterpret_f64(base.F64_mul(bk, base.F64_reinterpret_i64(base.I64_extend_i32_u(a8+1023)<<52)))
	G = cu & 4503599627370495
	cv = int64(uint64(cu)>>52) & 2047
	if cv == 0 {
		goto dY
	}
	if cv == 2047 {
		goto dZ
	}
	bx = G << 60
	by = cv + 15360
	bz = int64(uint64(G) >> 4)
C:
	*(*int64)(unsafe.Add(a, uint32(iR))) = bx
	*(*int64)(unsafe.Add(a, uint32(iR)+8)) = by<<48 | cu&int64(-9223372036854775807-1) | bz
	m.G0 = a9 + 16
	iX = c + 672
	ed = float64(1)
	p = 113 - E
	if p < 1024 {
		goto d0
	}
	jy = base.F64_mul(ed, float64(8.98846567431158e+307))
	if 2047 <= uint32(p) {
		goto d1
	}
	bl = jy
	ba = p + -1023
p:
	or = m.G0
	bb = or - 16
	m.G0 = bb
	cx = base.I64_reinterpret_f64(base.F64_mul(bl, base.F64_reinterpret_i64(base.I64_extend_i32_u(ba+1023)<<52)))
	H = cx & 4503599627370495
	cy = int64(uint64(cx)>>52) & 2047
	if cy == 0 {
		goto d2
	}
	if cy == 2047 {
		goto d3
	}
	bA = H << 60
	bB = cy + 15360
	bC = int64(uint64(H) >> 4)
D:
	*(*int64)(unsafe.Add(a, uint32(iX))) = bA
	*(*int64)(unsafe.Add(a, uint32(iX)+8)) = bB<<48 | cx&int64(-9223372036854775807-1) | bC
	m.G0 = bb + 16
	lx = *(*int64)(unsafe.Add(a, uint32(c)+672))
	ly = *(*int64)(unsafe.Add(a, uint32(c)+680))
	m.StepsLeft = b - 1
	Fn7119(m, c+656, cs, bw, lx, ly)
	a = m.M
	b = m.StepsLeft
	i3 = c + 640
	fA = *(*int64)(unsafe.Add(a, uint32(c)+656))
	fB = *(*int64)(unsafe.Add(a, uint32(c)+664))
	os = m.G0
	i4 = 16
	bc = os - i4
	m.G0 = bc
	m.StepsLeft = b - 1
	Fn7245(m, bc, cs, bw, fA, fB^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	lz = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	lA = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(i3))) = lA
	*(*int64)(unsafe.Add(a, uint32(i3)+8)) = lz
	m.G0 = bc + i4
	fC = *(*int64)(unsafe.Add(a, uint32(c)+688))
	lB = *(*int64)(unsafe.Add(a, uint32(c)+696))
	fD = lB&9223372036854775807 | bw&int64(-9223372036854775807-1)
	lC = *(*int64)(unsafe.Add(a, uint32(c)+640))
	lD = *(*int64)(unsafe.Add(a, uint32(c)+648))
	m.StepsLeft = b - 1
	Fn7245(m, c+624, fC, fD, lC, lD)
	a = m.M
	b = m.StepsLeft
	lE = *(*int64)(unsafe.Add(a, uint32(c)+632))
	lF = *(*int64)(unsafe.Add(a, uint32(c)+624))
	I = fA
	J = fB
	fE = lE
	fF = lF
	fG = fC
	fH = fD
	goto db
c6:
	iQ = a7
	goto c7
c8:
	E = iQ
	goto c9
dW:
	if -1023 < o {
		bk = ec
		a8 = o
		goto o
	}
	jx = base.F64_mul(ec, float64(2.004168360008973e-292))
	if uint32(o) <= 4294965304 {
		goto d4
	}
	bk = jx
	a8 = o + 969
	goto o
dX:
	iS = 3069
	if uint32(o) < uint32(iS) {
		goto d5
	}
	iT = iS
d6:
	bk = base.F64_mul(jw, float64(8.98846567431158e+307))
	a8 = iT + -2046
	goto o
d5:
	iT = o
	goto d6
d4:
	iU = -2960
	if uint32(iU) < uint32(o) {
		goto d7
	}
	iV = iU
d8:
	bk = base.F64_mul(jx, float64(2.004168360008973e-292))
	a8 = iV + 1938
	goto o
d7:
	iV = o
	goto d8
dY:
	if base.B2i32(G == 0) == 0 {
		goto d9
	}
	cw = 0
	bx = cw
	by = cw
	bz = cw
	goto C
dZ:
	bx = G << 60
	by = 32767
	bz = int64(uint64(G) >> 4)
	goto C
d9:
	iW = base.I32_wrap_i64(base.I64_clz(G))
	m.StepsLeft = b - 1
	Fn7260(m, a9, G, 0, iW+49)
	a = m.M
	b = m.StepsLeft
	lt = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	lu = *(*int64)(unsafe.Add(a, uint32(a9)))
	bx = lu
	by = base.I64_extend_i32_u(15372 - iW)
	bz = lt ^ 281474976710656
	goto C
d0:
	if -1023 < p {
		bl = ed
		ba = p
		goto p
	}
	jz = base.F64_mul(ed, float64(2.004168360008973e-292))
	if uint32(p) <= 4294965304 {
		goto ea
	}
	bl = jz
	ba = p + 969
	goto p
d1:
	iY = 3069
	if uint32(p) < uint32(iY) {
		goto eb
	}
	iZ = iY
ec:
	bl = base.F64_mul(jy, float64(8.98846567431158e+307))
	ba = iZ + -2046
	goto p
eb:
	iZ = p
	goto ec
ea:
	i0 = -2960
	if uint32(i0) < uint32(p) {
		goto ed
	}
	i1 = i0
ee:
	bl = base.F64_mul(jz, float64(2.004168360008973e-292))
	ba = i1 + 1938
	goto p
ed:
	i1 = p
	goto ee
d2:
	if base.B2i32(H == 0) == 0 {
		goto ef
	}
	cz = 0
	bA = cz
	bB = cz
	bC = cz
	goto D
d3:
	bA = H << 60
	bB = 32767
	bC = int64(uint64(H) >> 4)
	goto D
ef:
	i2 = base.I32_wrap_i64(base.I64_clz(H))
	m.StepsLeft = b - 1
	Fn7260(m, bb, H, 0, i2+49)
	a = m.M
	b = m.StepsLeft
	lv = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	lw = *(*int64)(unsafe.Add(a, uint32(bb)))
	bA = lw
	bB = base.I64_extend_i32_u(15372 - i2)
	bC = lv ^ 281474976710656
	goto D
dd:
	if d5 == 500000000 {
		goto eg
	}
	i8 = c + 608
	ou = m.G0
	be = ou - 16
	m.G0 = be
	cD = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(d), float64(0.75)))
	L = cD & 4503599627370495
	cE = int64(uint64(cD)>>52) & 2047
	if cE == 0 {
		goto eh
	}
	if cE == 2047 {
		goto ei
	}
	bG = L << 60
	bH = cE + 15360
	bI = int64(uint64(L) >> 4)
E:
	*(*int64)(unsafe.Add(a, uint32(i8))) = bG
	*(*int64)(unsafe.Add(a, uint32(i8)+8)) = bH<<48 | cD&int64(-9223372036854775807-1) | bI
	m.G0 = be + 16
	lO = *(*int64)(unsafe.Add(a, uint32(c)+608))
	lP = *(*int64)(unsafe.Add(a, uint32(c)+616))
	m.StepsLeft = b - 1
	Fn7245(m, c+592, I, J, lO, lP)
	a = m.M
	b = m.StepsLeft
	lQ = *(*int64)(unsafe.Add(a, uint32(c)+600))
	lR = *(*int64)(unsafe.Add(a, uint32(c)+592))
	x = lR
	y = lQ
	goto j
df:
	if base.B2i32(K == 0) == 0 {
		goto ej
	}
	cC = 0
	bD = cC
	bE = cC
	bF = cC
	goto A
dg:
	bD = K << 60
	bE = 32767
	bF = int64(uint64(K) >> 4)
	goto A
ej:
	i7 = base.I32_wrap_i64(base.I64_clz(K))
	m.StepsLeft = b - 1
	Fn7260(m, bd, K, 0, i7+49)
	a = m.M
	b = m.StepsLeft
	lG = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	lH = *(*int64)(unsafe.Add(a, uint32(bd)))
	bD = lH
	bE = base.I64_extend_i32_u(15372 - i7)
	bF = lG ^ 281474976710656
	goto A
eg:
	jA = base.F64_convert_i32_s(d)
	if (n+5)&2047 != cd {
		goto ek
	}
	ja = c + 544
	ov = m.G0
	bf = ov - 16
	m.G0 = bf
	cG = base.I64_reinterpret_f64(base.F64_mul(jA, float64(0.5)))
	N = cG & 4503599627370495
	cH = int64(uint64(cG)>>52) & 2047
	if cH == 0 {
		goto el
	}
	if cH == 2047 {
		goto em
	}
	bJ = N << 60
	bK = cH + 15360
	bL = int64(uint64(N) >> 4)
F:
	*(*int64)(unsafe.Add(a, uint32(ja))) = bJ
	*(*int64)(unsafe.Add(a, uint32(ja)+8)) = bK<<48 | cG&int64(-9223372036854775807-1) | bL
	m.G0 = bf + 16
	lU = *(*int64)(unsafe.Add(a, uint32(c)+544))
	lV = *(*int64)(unsafe.Add(a, uint32(c)+552))
	m.StepsLeft = b - 1
	Fn7245(m, c+528, I, J, lU, lV)
	a = m.M
	b = m.StepsLeft
	lW = *(*int64)(unsafe.Add(a, uint32(c)+536))
	lX = *(*int64)(unsafe.Add(a, uint32(c)+528))
	x = lX
	y = lW
	goto j
eh:
	if base.B2i32(L == 0) == 0 {
		goto en
	}
	cF = 0
	bG = cF
	bH = cF
	bI = cF
	goto E
ei:
	bG = L << 60
	bH = 32767
	bI = int64(uint64(L) >> 4)
	goto E
en:
	i9 = base.I32_wrap_i64(base.I64_clz(L))
	m.StepsLeft = b - 1
	Fn7260(m, be, L, 0, i9+49)
	a = m.M
	b = m.StepsLeft
	lM = *(*int64)(unsafe.Add(a, uint32(be)+8))
	lN = *(*int64)(unsafe.Add(a, uint32(be)))
	bG = lN
	bH = base.I64_extend_i32_u(15372 - i9)
	bI = lM ^ 281474976710656
	goto E
ek:
	jc = c + 576
	ow = m.G0
	bg = ow - 16
	m.G0 = bg
	cJ = base.I64_reinterpret_f64(base.F64_mul(jA, float64(0.75)))
	O = cJ & 4503599627370495
	cK = int64(uint64(cJ)>>52) & 2047
	if cK == 0 {
		goto eo
	}
	if cK == 2047 {
		goto ep
	}
	bM = O << 60
	bN = cK + 15360
	bO = int64(uint64(O) >> 4)
G:
	*(*int64)(unsafe.Add(a, uint32(jc))) = bM
	*(*int64)(unsafe.Add(a, uint32(jc)+8)) = bN<<48 | cJ&int64(-9223372036854775807-1) | bO
	m.G0 = bg + 16
	l4 = *(*int64)(unsafe.Add(a, uint32(c)+576))
	l5 = *(*int64)(unsafe.Add(a, uint32(c)+584))
	m.StepsLeft = b - 1
	Fn7245(m, c+560, I, J, l4, l5)
	a = m.M
	b = m.StepsLeft
	l6 = *(*int64)(unsafe.Add(a, uint32(c)+568))
	l7 = *(*int64)(unsafe.Add(a, uint32(c)+560))
	x = l7
	y = l6
	goto j
el:
	if base.B2i32(N == 0) == 0 {
		goto eq
	}
	cI = 0
	bJ = cI
	bK = cI
	bL = cI
	goto F
em:
	bJ = N << 60
	bK = 32767
	bL = int64(uint64(N) >> 4)
	goto F
eq:
	jb = base.I32_wrap_i64(base.I64_clz(N))
	m.StepsLeft = b - 1
	Fn7260(m, bf, N, 0, jb+49)
	a = m.M
	b = m.StepsLeft
	lS = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	lT = *(*int64)(unsafe.Add(a, uint32(bf)))
	bJ = lT
	bK = base.I64_extend_i32_u(15372 - jb)
	bL = lS ^ 281474976710656
	goto F
eo:
	if base.B2i32(O == 0) == 0 {
		goto er
	}
	cL = 0
	bM = cL
	bN = cL
	bO = cL
	goto G
ep:
	bM = O << 60
	bN = 32767
	bO = int64(uint64(O) >> 4)
	goto G
er:
	jd = base.I32_wrap_i64(base.I64_clz(O))
	m.StepsLeft = b - 1
	Fn7260(m, bg, O, 0, jd+49)
	a = m.M
	b = m.StepsLeft
	lY = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	lZ = *(*int64)(unsafe.Add(a, uint32(bg)))
	bM = lZ
	bN = base.I64_extend_i32_u(15372 - jd)
	bO = lY ^ 281474976710656
	goto G
X:
	au = jh
	goto k
dh:
	je = base.B2i32(ab != i)
	goto di
dj:
	if i&z < 0 {
		goto es
	}
	if z == i {
		goto et
	}
	jf = base.B2i32(z < i)
eu:
	if jf == 0 {
		goto ev
	}
	au = -1
	goto k
es:
	if z == i {
		goto ew
	}
	jg = base.B2i32(i < z)
ex:
	if jg == 0 {
		goto ey
	}
	au = -1
	goto k
ev:
	au = base.B2i32(ab^i|(z^i) != 0)
	goto k
et:
	jf = base.B2i32(uint64(ab) < uint64(i))
	goto eu
ey:
	jh = base.B2i32(ab^i|(z^i) != 0)
	goto X
ew:
	jg = base.B2i32(uint64(i) < uint64(ab))
	goto ex
dk:
	fK = y
	goto dl
dm:
	fL = y
	goto dn
do:
	fM = x
	goto dp
dq:
	fN = x
	goto dr
Z:
	bi = jn
	goto l
ds:
	jk = base.B2i32(A != j)
	goto dt
du:
	if j&q < 0 {
		goto ez
	}
	if q == j {
		goto eA
	}
	jl = base.B2i32(q < j)
eB:
	if jl == 0 {
		goto eC
	}
	bi = -1
	goto l
ez:
	if q == j {
		goto eD
	}
	jm = base.B2i32(j < q)
eE:
	if jm == 0 {
		goto eF
	}
	bi = -1
	goto l
eC:
	bi = base.B2i32(A^j|(q^j) != 0)
	goto l
eA:
	jl = base.B2i32(uint64(A) < uint64(j))
	goto eB
eF:
	jn = base.B2i32(A^j|(q^j) != 0)
	goto Z
eD:
	jm = base.B2i32(uint64(j) < uint64(A))
	goto eE
m:
	av = ce
	goto aa
dv:
	jo = base.B2i32(s != ac)
	goto dw
dx:
	if P&B < 0 {
		goto eG
	}
	if B == P {
		goto eH
	}
	jp = base.B2i32(B < P)
eI:
	if jp != 0 {
		ce = d6
		goto m
	}
	av = base.B2i32(s^ac|(B^P) != 0)
	goto aa
eG:
	if B == P {
		goto eJ
	}
	jq = base.B2i32(P < B)
eK:
	if jq != 0 {
		ce = d6
		goto m
	}
	ce = base.B2i32(s^ac|(B^P) != 0)
	goto m
eH:
	jp = base.B2i32(uint64(s) < uint64(ac))
	goto eI
eJ:
	jq = base.B2i32(uint64(ac) < uint64(s))
	goto eK
dy:
	cP = me
	goto dz
dA:
	cQ = mf
	goto dB
dD:
	if -16383 < k {
		aB = aA
		aC = az
		bj = k
		goto n
	}
	m.StepsLeft = b - 1
	Fn7256(m, h+64, aA, az, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	fT = *(*int64)(unsafe.Add(a, uint32(h)+72))
	fU = *(*int64)(unsafe.Add(a, uint32(h)+64))
	if uint32(k) <= 4294934644 {
		goto eL
	}
	aB = fU
	aC = fT
	bj = k + 16269
	goto n
dE:
	m.StepsLeft = b - 1
	Fn7256(m, h+16, fS, fR, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	js = 49149
	if uint32(k) < uint32(js) {
		goto eM
	}
	jt = js
eN:
	mg = *(*int64)(unsafe.Add(a, uint32(h)+24))
	mh = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aB = mh
	aC = mg
	bj = jt + -32766
	goto n
eM:
	jt = k
	goto eN
eL:
	m.StepsLeft = b - 1
	Fn7256(m, h+48, fU, fT, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	ju = -48920
	if uint32(ju) < uint32(k) {
		goto eO
	}
	jv = ju
eP:
	mi = *(*int64)(unsafe.Add(a, uint32(h)+56))
	mj = *(*int64)(unsafe.Add(a, uint32(h)+48))
	aB = mj
	aC = mi
	bj = jv + 32538
	goto n
eO:
	jv = k
	goto eP
}
func Fn1522(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, n, F, f, g, G, H, o, I, J, h, K, p, q int32
	var L, N, O, i, r, P, s, j, t, k, u, l, d, e, Q, v int32
	var w, R, x, y, z, A, B, C, S int32
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == 2 {
		goto d
	}
	n = 2
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	z = 1
	A = f
	B = f
	C = f
e:
	m.StepsLeft = b - 1
	Fn3421(m, z, B, 0, A, C)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
g:
	h = l0 + 64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K != 6 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	i = p
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if r != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8471865, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	z = 9
	A = 4
	B = x
	C = y
	goto e
f:
	o = 1
	m.StepsLeft = b - 1
	I = Fn3453(m, g, c+12, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		x = o
		y = g
		goto c
	}
	goto g
h:
	q = 2
	m.StepsLeft = b - 1
	L = Fn3453(m, h, c+8, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		x = q
		y = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = 16
	k = s + t
	u = i + t
	m.StepsLeft = b - 1
	l = Fn1442(m, k, u, k+j, u+r, 0)
	a = m.M
	b = m.StepsLeft
	if uint32(j) <= uint32(l) {
		goto k
	}
	d = j - l
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = e + 16
	if d == v {
		goto l
	}
	base.MemoryCopy(m, w, k+l, d)
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(w+d))) = uint8(R)
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g5, c, g, g6, ak, c6, al, g7, am, g8, c7, g9, c8, c9, da, ha int32
	var db, hb, hc, hd, an, dc, ao, he, ap, hf, dd, hg, de, df, dg, hh int32
	var aq, dh, ar, hi, as, hj, di, hk, dj, dk, dl, hl, B, dm, C, at int32
	var dn, do, hm, D, dp, hn, au, av, dq, aw, ho, ax, hp, dr, hq, ds int32
	var dt, du, hr, ay, dv, az, hs, aA, ht, dw, hu, dx, dy, dz, hv, hw int32
	var dA, dB, E, aB, dC, dD, hx, aC, hy, hz, F, dE, aD, dF, dG, hA int32
	var aE, G, aF, dH, aG, hB, aH, hC, dI, hD, dJ, dK, dL, hE, hF, hG int32
	var hH, s, hI, hJ, t, hK, aI, hL, aJ, hM, aK, hN, hO, aL, dM, hP int32
	var hQ, H, aM, dN, aN, hR, aO, hS, dO, hT, dP, dQ, dR, dS, hU, aP int32
	var hV, aQ, hW, aR, hX, hY, aS, dT, hZ, h0, dU, h1, aT, dV, h2, d int32
	var aU, aV, dW, aW, h3, aX, h4, dX, h5, dY, dZ, d0, h6, d1, h7, h8 int32
	var aY, h9, aZ, ia, a0, ib, ic, a1, d2, id, ie, I, ig, ih, a2, d3 int32
	var a3, ii, a4, ij, d4, ik, d5, d6, d7, il, im, in, a5, d8, a6, io int32
	var a7, ip, d9, iq, ea, eb, ec, ir, ed, ee, is, it, ef, J, n, a8 int32
	var eg, iu, iv, iw, K, L, eh, ei, ix, N, iy, iz, a9, ej, ba, iA int32
	var bb, iB, ek, iC, el, em, en, iD, iE, iF, eo, O, bc, ep, eq, iG int32
	var bd, iH, iI, P, er, be, es, et, iJ, bf, Q, bg, eu, bh, iK, bi int32
	var iL, ev, iM, ew, ex, ey, iN, bj, ez, bk, iO, bl, iP, eA, iQ, eB int32
	var eC, eD, iR, u, iS, iT, v, iU, eE, R, iV, iW, bm, eF, bn, iX int32
	var bo, iY, eG, iZ, eH, eI, eJ, i0, i1, i2, bp, i3, bq, i4, br, i5 int32
	var i6, bs, eK, i7, i8, S, bt, eL, bu, i9, bv, ja, eM, jb, eN, eO int32
	var eP, eQ, jc, bw, eR, bx, jd, by, je, eS, jf, eT, eU, eV, eW, jg int32
	var jh, ji, jj, eX, jk, eY, jl, jm, jn, bz, jo, bA, jp, bB, jq, jr int32
	var bC, eZ, js, jt, bD, ju, bE, jv, bF, jw, jx, bG, e0, jy, jz, e1 int32
	var e2, jA, e3, jB, T, jC, jD, bH, e4, bI, jE, bJ, jF, e5, jG, e6 int32
	var e7, e8, jH, jI, jJ, bK, jK, bL, jL, bM, jM, jN, bN, e9, jO, jP int32
	var j, fa, fb, jQ, jR, i, fc, fd, bO, fe, bP, jS, bQ, jT, ff, jU int32
	var fg, fh, fi, jV, fj, jW, e, jX, bR, jY, bS, jZ, bT, j0, j1, bU int32
	var fk, j2, j3, U, j4, j5, bV, fl, bW, j6, bX, j7, fm, j8, fn, fo int32
	var fp, j9, ka, kb, kc, V, kd, W, o, ke, fq, bY, kf, bZ, kg, fr int32
	var kh, fs, ft, fu, fv, ki, kj, kk, b0, kl, b1, km, kn, fw, b2, ko int32
	var kp, fx, X, b3, fy, b4, kq, b5, kr, fz, ks, fA, fB, fC, fD, kt int32
	var ku, b6, fE, b7, kv, b8, kw, fF, kx, fG, fH, fI, ky, kz, fJ, Y int32
	var b9, fK, ca, kA, cb, kB, fL, kC, fM, fN, fO, fP, kD, cc, fQ, cd int32
	var kE, ce, kF, fR, kG, fS, fT, fU, cf, kH, kI, fV, fW, kJ, kK, fX int32
	var k, cg, fY, w, kL, fZ, f0, f1, kM, kN, x, y, z, ch, ci, f2 int32
	var Z, kO, kP, kQ, kR, kS, kT, h, kU, aa, kV, ab, kW, f3, ac, kX int32
	var cj, p, f4, f5, f6, f7, ck, f8, f9, ga, cl, gb, gc, kY, A, q int32
	var l, kZ, gd, ge, k0, k1, k2, k3, k4, k5, gf, k6, k7, k8, k9, la int32
	var lb, gg, lc, ad, ae, ld, le, cm, gh, cn, lf, co, lg, gi, lh, gj int32
	var gk, gl, li, lj, lk, ll, lm, ln, lo, r, lp, cp, lq, cq, lr, cr int32
	var ls, lt, cs, gm, lu, lv, af, ct, gn, cu, lw, cv, lx, gp, ly, gq int32
	var gr, gs, gt, lz, cw, lA, cx, lB, cy, lC, lD, cz, gu, lE, lF, lG int32
	var lH, gv, lI, gw, ag, cA, gx, gy, lJ, cB, lK, lL, ah, gz, cC, gA int32
	var gB, lM, cD, ai, cE, gC, cF, lN, cG, lO, gD, lP, gE, gF, gG, lQ int32
	var cH, gH, cI, lR, cJ, lS, gI, lT, gJ, gK, gL, lU, lV, lW, cK, lX int32
	var cL, lY, cM, lZ, l3, cN, gM, l4, l5, cO, l6, cP, l7, cQ, l8, l9 int32
	var cR, gN, ma, mb, mc, md, cS, gO, cT, me, cU, mf, gP, mg, gQ, gR int32
	var gS, mh, mi, mj, gT, mk, ml, mm, aj, mn, mo, cV, gU, cW, mp, cX int32
	var mq, gV, mr, gW, gX, gY, ms, mt, mu, cY, mv, cZ, mw, c0, mx, c1 int32
	var my, mz, c2, gZ, mA, mB, c3, g0, c4, mC, c5, mD, g1, mE, g2, g3 int32
	var g4, mF, mG, f int32
	var mH float64
	var mI, mJ, mK, mL, mM int64
	_, _, _, _ = jg, kS, ll, lV
	g5 = m.G0
	c = g5 - 160
	m.G0 = c
	g = l0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch g6 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
	case 9:
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cS != 0 {
		goto F
	}
	cU = 4
G:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cU)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l2)))
	mg = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	gQ = gP
	gR = cU
	gS = mg
H:
	*(*int32)(unsafe.Add(a, uint32(gQ+gS)+16)) = 1280070990
	mh = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mh)+12)) = gR
c:
	f = 0
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return f
d:
	if i == 0 {
		goto I
	}
	ml = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ml & -65
J:
	if l1 < 2 {
		goto k
	}
	if W != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 + -1
	m.StepsLeft = b - 1
	aj = Fn5312(m, c+128, 0, 8515465, c+64)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cV == 0 {
		cX = aj
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	cW = gU + aj
	mp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cW) < uint32(mp) {
		gW = cW
		gX = cV
		gY = gU
		goto L
	}
	cX = cW
K:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cX)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l2)))
	mr = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	gW = cX
	gX = gV
	gY = mr
L:
	if aj == 0 {
		goto M
	}
	base.MemoryCopy(m, gX+gY+16, mo, aj)
M:
	ms = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ms)+12)) = gW
	mt = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn5416(m, mt)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
k:
	cY = 0
	mv = *(*int32)(unsafe.Add(a, _consts[56]))
	if V != mv {
		goto N
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cZ != 0 {
		goto O
	}
	c1 = 1
P:
	m.StepsLeft = b - 1
	Fn5447(m, l2, c1)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l2)))
	c2 = c1
	gZ = mz
Q:
	mA = 41
	*(*uint8)(unsafe.Add(a, uint32(gZ+c2+15))) = uint8(mA)
	mB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mB)+12)) = c2
	f = cY
	goto b
h:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if mi&64 != 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(a, uint32(e)))
	gT = mj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	if gT != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto d
E:
	md = *(*int32)(unsafe.Add(a, uint32(g)))
	g = md + 8
	goto v
D:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	fa = 0
	fb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+19)))
	if jQ&64 == fa {
		i = fa
		goto R
	}
	jR = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	i = j + jR<<4 + 44
R:
	if i == 0 {
		goto S
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if fc&64 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fc | 64
T:
	m.StepsLeft = b - 1
	e = Fn3173(m, g, 3)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if l1 < 2 {
		goto U
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bR != 0 {
		goto V
	}
	bT = 1
W:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bT)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = bT
	fk = j1
X:
	j2 = 10
	*(*uint8)(unsafe.Add(a, uint32(fk+bU+15))) = uint8(j2)
	j3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(j3)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 32
	m.StepsLeft = b - 1
	U = Fn5312(m, c+128, 0, 8515465, c+96)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bV == 0 {
		bX = U
		goto Y
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = fl + U
	j6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bW) < uint32(j6) {
		fn = bW
		fo = bV
		fp = fl
		goto Z
	}
	bX = bW
Y:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bX)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	j8 = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	fn = bX
	fo = fm
	fp = j8
Z:
	if U == 0 {
		goto aa
	}
	base.MemoryCopy(m, fo+fp+16, j5, U)
aa:
	j9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(j9)+12)) = fn
	ka = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn5416(m, ka)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
U:
	kc = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(kc)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(V)+16))
	W = kd & 268435456
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	ke = *(*int32)(unsafe.Add(a, _consts[56]))
	if V != ke {
		goto ab
	}
	if o != 0 {
		goto ac
	}
	bZ = 16
ad:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bZ)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	kh = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = bZ
	ft = fr
	fu = kh
ae:
	fv = ft + fu
	ki = 0
	mI = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(fv)+24)) = mI
	mJ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(fv)+16)) = mJ
	kj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kj)+12)) = fs
	if e == ki {
		goto d
	}
	if W == 0 {
		goto m
	}
	goto h
C:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU&64 != 0 {
		goto n
	}
	if aU&32 == 0 {
		goto af
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aV != 0 {
		goto ag
	}
	aX = 4
ah:
	m.StepsLeft = b - 1
	Fn5447(m, l2, aX)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l2)))
	h5 = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	dY = dX
	dZ = aX
	d0 = h5
ai:
	*(*int32)(unsafe.Add(a, uint32(dY+d0)+16)) = 1280070990
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = dZ
	d1 = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8425050, d1)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	f = d1
	goto b
B:
	hH = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	s = Fn1493(m, hH, 8519237, 2)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	t = Fn1474(m, s+16, hJ, 9196284, 1, 8564914, 12)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI == 0 {
		aK = 1
		goto aj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = hL + 1
	hM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aJ) < uint32(hM) {
		aL = aJ
		dM = aI
		goto ak
	}
	aK = aJ
aj:
	m.StepsLeft = b - 1
	Fn5447(m, l2, aK)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = aK
	dM = hO
ak:
	hP = 39
	*(*uint8)(unsafe.Add(a, uint32(dM+aL+15))) = uint8(hP)
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = aL
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aM == 0 {
		aO = H
		goto al
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = dN + H
	hR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aN) < uint32(hR) {
		dP = aN
		dQ = aM
		dR = dN
		goto am
	}
	aO = aN
al:
	m.StepsLeft = b - 1
	Fn5447(m, l2, aO)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l2)))
	hT = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = aO
	dQ = dO
	dR = hT
am:
	if H == 0 {
		goto an
	}
	dS = 16
	base.MemoryCopy(m, dQ+dR+dS, t+dS, H)
an:
	hU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hU)+12)) = dP
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aP != 0 {
		goto ao
	}
	aR = 1
ap:
	m.StepsLeft = b - 1
	Fn5447(m, l2, aR)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = aR
	dT = hY
aq:
	hZ = 39
	*(*uint8)(unsafe.Add(a, uint32(dT+aS+15))) = uint8(hZ)
	h0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h0)+12)) = aS
	dU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dU&64 != 0 {
		goto o
	}
	if dU&128 == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn7239(m, s)
	a = m.M
	b = m.StepsLeft
o:
	aT = 0
	dV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dV&64 != 0 {
		f = aT
		goto b
	}
	if dV&128 == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn7239(m, t)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto b
A:
	mH = *(*float64)(unsafe.Add(a, uint32(g)))
	hF = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn5449(m, l2, mH, hF, 1)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto c
z:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != -2147483648 {
		goto at
	}
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(dm)
	C = 2147483647
	at = dm
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 10
	do = base.I32_div_u_s(C, dn)
	hm = C - do*dn | 48
	*(*uint8)(unsafe.Add(a, uint32(c+158+at))) = uint8(hm)
	D = at + -1
	if 9 < uint32(C) {
		C = do
		at = D
		goto au
	}
	dp = c + 128 + D + 30
	hn = 45
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(hn)
	au = 1 - D
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if av != 0 {
		goto av
	}
	ax = au
aw:
	m.StepsLeft = b - 1
	Fn5447(m, l2, ax)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	hq = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = ax
	dt = dr
	du = hq
ax:
	if au == 0 {
		goto ay
	}
	base.MemoryCopy(m, dt+du+16, dp, au)
ay:
	hr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = ds
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay != 0 {
		goto az
	}
	aA = 2
aA:
	m.StepsLeft = b - 1
	Fn5447(m, l2, aA)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)))
	hu = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dx = dw
	dy = aA
	dz = hu
aB:
	hv = 12589
	*(*uint16)(unsafe.Add(a, uint32(dx+dz)+16)) = uint16(hv)
	hw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hw)+12)) = dy
	goto c
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq != 0 {
		goto aC
	}
	as = 4
aD:
	m.StepsLeft = b - 1
	Fn5447(m, l2, as)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	hk = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = di
	dk = as
	dl = hk
aE:
	*(*int32)(unsafe.Add(a, uint32(dj+dl)+16)) = 1280070990
	hl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hl)+12)) = dk
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an != 0 {
		goto aF
	}
	ap = 4
aG:
	m.StepsLeft = b - 1
	Fn5447(m, l2, ap)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	hg = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = ap
	dg = hg
aH:
	*(*int32)(unsafe.Add(a, uint32(de+dg)+16)) = 1702195828
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = df
	goto c
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak != 0 {
		goto aI
	}
	am = 5
aJ:
	m.StepsLeft = b - 1
	Fn5447(m, l2, am)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = c7
	c9 = am
	da = g9
aK:
	ha = 0
	db = c8 + da
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(db)+20)) = uint8(hb)
	hc = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hd)+12)) = c9
	f = ha
	goto b
aI:
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = c6 + 5
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(al) < uint32(g7) {
		c8 = ak
		c9 = al
		da = c6
		goto aK
	}
	am = al
	goto aJ
a:
	m.StepsLeft = b
	return 0
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = dc + 4
	he = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ao) < uint32(he) {
		de = an
		df = ao
		dg = dc
		goto aH
	}
	ap = ao
	goto aG
aC:
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = dh + 4
	hi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ar) < uint32(hi) {
		dj = aq
		dk = ar
		dl = dh
		goto aE
	}
	as = ar
	goto aD
at:
	dA = c + 159
	if -1 < B {
		goto aL
	}
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(dB)
	E = dB - B
	aB = c + 158
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 10
	dD = base.I32_div_u_s(E, dC)
	hx = E - dD*dC | 48
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(hx)
	aC = aB + -1
	if 9 < uint32(E) {
		E = dD
		aB = aC
		goto aM
	}
	hy = 45
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(hy)
	aE = aC
aN:
	G = dA - aE
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF == 0 {
		aH = G
		goto aO
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = dH + G
	hB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aG) < uint32(hB) {
		dJ = aG
		dK = aF
		dL = dH
		goto aP
	}
	aH = aG
aO:
	m.StepsLeft = b - 1
	Fn5447(m, l2, aH)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l2)))
	hD = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	dJ = aH
	dK = dI
	dL = hD
aP:
	if G == 0 {
		goto aQ
	}
	base.MemoryCopy(m, dK+dL+16, aE, G)
aQ:
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hE)+12)) = dJ
	goto c
av:
	dq = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = dq - D + 1
	ho = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aw) < uint32(ho) {
		ds = aw
		dt = av
		du = dq
		goto ax
	}
	ax = aw
	goto aw
az:
	dv = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = dv + 2
	hs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(az) < uint32(hs) {
		dx = ay
		dy = az
		dz = dv
		goto aB
	}
	aA = az
	goto aA
aL:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(hz)
	F = B
	dE = dA
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = dE + -1
	dF = 10
	dG = base.I32_div_u_s(F, dF)
	hA = F - dG*dF | 48
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(hA)
	if 9 < uint32(F) {
		F = dG
		dE = aD
		goto aR
	}
	aE = aD
	goto aN
ao:
	hV = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = hV + 1
	hW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aQ) < uint32(hW) {
		aS = aQ
		dT = aP
		goto aq
	}
	aR = aQ
	goto ap
ar:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto o
as:
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	f = aT
	goto b
n:
	if l1 < 2 {
		goto aS
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY != 0 {
		goto aT
	}
	a0 = 1
aU:
	m.StepsLeft = b - 1
	Fn5447(m, l2, a0)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = a0
	d2 = ic
aV:
	id = 10
	*(*uint8)(unsafe.Add(a, uint32(d2+a1+15))) = uint8(id)
	ie = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ie)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 32
	m.StepsLeft = b - 1
	I = Fn5312(m, c+128, 0, 8515465, c+48)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a2 == 0 {
		a4 = I
		goto aW
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = d3 + I
	ii = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a3) < uint32(ii) {
		d5 = a3
		d6 = a2
		d7 = d3
		goto aX
	}
	a4 = a3
aW:
	m.StepsLeft = b - 1
	Fn5447(m, l2, a4)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ik = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = a4
	d6 = d4
	d7 = ik
aX:
	if I == 0 {
		goto aY
	}
	base.MemoryCopy(m, d6+d7+16, ih, I)
aY:
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = d5
	im = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn5416(m, im)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a5 != 0 {
		goto aZ
	}
	a7 = 8
a0:
	m.StepsLeft = b - 1
	Fn5447(m, l2, a7)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	iq = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ea = d9
	eb = a7
	ec = iq
a1:
	*(*int64)(unsafe.Add(a, uint32(ea+ec)+16)) = 731870645145727585
	ir = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ir)+12)) = eb
	ed = l1 + 1
	ee = c + 159
	is = *(*int32)(unsafe.Add(a, uint32(d)+20))
	it = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ef = 0
	J = ef
	n = it
	a8 = is
	eg = ef
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 0 {
		goto a3
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iu&4 == 0 {
		goto a4
	}
	K = J
	L = eg
	eh = J + 1
	ei = n + 16
a5:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ix == 0 {
		goto p
	}
	if L != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 32
	m.StepsLeft = b - 1
	N = Fn5312(m, c+128, 0, 8515465, c+16)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a9 == 0 {
		bb = N
		goto a7
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = ej + N
	iA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ba) < uint32(iA) {
		el = ba
		em = a9
		en = ej
		goto a8
	}
	bb = ba
a7:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bb)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l2)))
	iC = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = bb
	em = ek
	en = iC
a8:
	if N == 0 {
		goto a9
	}
	base.MemoryCopy(m, em+en+16, iz, N)
a9:
	iD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iD)+12)) = el
	iE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn5416(m, iE)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if -1 < K {
		goto ba
	}
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(eo)
	O = eo - K
	bc = c + 158
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = 10
	eq = base.I32_div_u_s(O, ep)
	iG = O - eq*ep | 48
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(iG)
	bd = bc + -1
	if 9 < uint32(O) {
		O = eq
		bc = bd
		goto bb
	}
	iH = 45
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(iH)
	bf = bd
bc:
	Q = ee - bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bg == 0 {
		bi = Q
		goto bd
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = eu + Q
	iK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bh) < uint32(iK) {
		ew = bh
		ex = bg
		ey = eu
		goto be
	}
	bi = bh
bd:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bi)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l2)))
	iM = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	ew = bi
	ex = ev
	ey = iM
be:
	if Q == 0 {
		goto bf
	}
	base.MemoryCopy(m, ex+ey+16, bf, Q)
bf:
	iN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iN)+12)) = ew
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bj != 0 {
		goto bg
	}
	bl = 4
bh:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bl)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	eB = eA
	eC = bl
	eD = iQ
bi:
	*(*int32)(unsafe.Add(a, uint32(eB+eD)+16)) = 540949792
	iR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iR)+12)) = eC
i:
	m.StepsLeft = b - 1
	jm = Fn1552(m, n, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz != 0 {
		goto bj
	}
	bB = 1
bk:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bB)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = bB
	eZ = jr
bl:
	js = 44
	*(*uint8)(unsafe.Add(a, uint32(eZ+bC+15))) = uint8(js)
	jt = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jt)+12)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bD != 0 {
		goto bm
	}
	bF = 1
bn:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bF)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l2)))
	bG = bF
	e0 = jx
bo:
	jy = 10
	*(*uint8)(unsafe.Add(a, uint32(e0+bG+15))) = uint8(jy)
	jz = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jz)+12)) = bG
	if jm != -1 {
		goto p
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e1&64 != 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e1 & -97
	e2 = -1
	jA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jA + e2
	f = e2
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU | 32
	h8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h8 + 1
	goto n
ag:
	dW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = dW + 4
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aW) < uint32(h3) {
		dY = aV
		dZ = aW
		d0 = dW
		goto ai
	}
	aX = aW
	goto ah
aT:
	h9 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = h9 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aZ) < uint32(ia) {
		a1 = aZ
		d2 = aY
		goto aV
	}
	a0 = aZ
	goto aU
aZ:
	d8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = d8 + 8
	io = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a6) < uint32(io) {
		ea = a5
		eb = a6
		ec = d8
		goto a1
	}
	a7 = a6
	goto a0
a3:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e3&64 != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e3 & -97
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jB + -1
bp:
	if l1 < 2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + -1
	m.StepsLeft = b - 1
	T = Fn5312(m, c+128, 0, 8515465, c)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH == 0 {
		bJ = T
		goto br
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = e4 + T
	jE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bI) < uint32(jE) {
		e6 = bI
		e7 = bH
		e8 = e4
		goto bs
	}
	bJ = bI
br:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bJ)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	jG = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = bJ
	e7 = e5
	e8 = jG
bs:
	if T == 0 {
		goto bt
	}
	base.MemoryCopy(m, e7+e8+16, jD, T)
bt:
	jH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jH)+12)) = e6
	jI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn5416(m, jI)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
bq:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bK != 0 {
		goto bu
	}
	bM = 1
bv:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bM)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l2)))
	bN = bM
	e9 = jN
bw:
	jO = 41
	*(*uint8)(unsafe.Add(a, uint32(e9+bN+15))) = uint8(jO)
	jP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jP)+12)) = bN
	goto c
a4:
	iv = *(*int32)(unsafe.Add(a, uint32(n)+20))
	iw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	K = iw
	L = iv
	eh = J
	ei = n + 24
	goto a5
p:
	J = eh
	n = ei
	a8 = a8 + -1
	eg = L
	goto a2
a6:
	m.StepsLeft = b - 1
	u = Fn1493(m, L, 8519237, 2)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	v = Fn1474(m, u+16, iT, 9196284, 1, 8564914, 12)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ed
	eE = 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eE
	m.StepsLeft = b - 1
	R = Fn5312(m, c+128, 0, 8515465, c+eE)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bm == 0 {
		bo = R
		goto bx
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = eF + R
	iX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bn) < uint32(iX) {
		eH = bn
		eI = eF
		eJ = bm
		goto by
	}
	bo = bn
bx:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bo)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	iZ = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	eH = bo
	eI = iZ
	eJ = eG
by:
	if R == 0 {
		goto bz
	}
	base.MemoryCopy(m, eJ+eI+16, iW, R)
bz:
	i0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i0)+12)) = eH
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn5416(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bp != 0 {
		goto bA
	}
	br = 1
bB:
	m.StepsLeft = b - 1
	Fn5447(m, l2, br)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bs = br
	eK = i6
bC:
	i7 = 39
	*(*uint8)(unsafe.Add(a, uint32(eK+bs+15))) = uint8(i7)
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i8)+12)) = bs
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bt == 0 {
		bv = S
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = eL + S
	i9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bu) < uint32(i9) {
		eN = bu
		eO = eL
		eP = bt
		goto bE
	}
	bv = bu
bD:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bv)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l2)))
	jb = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = bv
	eO = jb
	eP = eM
bE:
	if S == 0 {
		goto bF
	}
	eQ = 16
	base.MemoryCopy(m, eP+eO+eQ, v+eQ, S)
bF:
	jc = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jc)+12)) = eN
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bw != 0 {
		goto bG
	}
	by = 5
bH:
	m.StepsLeft = b - 1
	Fn5447(m, l2, by)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l2)))
	jf = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	eT = eS
	eU = by
	eV = jf
bI:
	eW = eT + eV
	jg = 0
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(eW)+20)) = uint8(jh)
	ji = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(eW)+16)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jj)+12)) = eU
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eX&64 != 0 {
		goto q
	}
	if eX&128 == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn7239(m, u)
	a = m.M
	b = m.StepsLeft
q:
	eY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eY&64 != 0 {
		goto i
	}
	if eY&128 == 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
	goto i
ba:
	iI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(iI)
	P = K
	er = ee
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = er + -1
	es = 10
	et = base.I32_div_u_s(P, es)
	iJ = P - et*es | 48
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(iJ)
	if 9 < uint32(P) {
		P = et
		er = be
		goto bL
	}
	bf = be
	goto bc
bg:
	ez = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = ez + 4
	iO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bk) < uint32(iO) {
		eB = bj
		eC = bk
		eD = ez
		goto bi
	}
	bl = bk
	goto bh
bA:
	i3 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = i3 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bq) < uint32(i4) {
		bs = bq
		eK = bp
		goto bC
	}
	br = bq
	goto bB
bG:
	eR = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = eR + 5
	jd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bx) < uint32(jd) {
		eT = bw
		eU = bx
		eV = eR
		goto bI
	}
	by = bx
	goto bH
bJ:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto q
bK:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto i
bj:
	jo = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = jo + 1
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bA) < uint32(jp) {
		bC = bA
		eZ = bz
		goto bl
	}
	bB = bA
	goto bk
bm:
	ju = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = ju + 1
	jv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bE) < uint32(jv) {
		bG = bE
		e0 = bD
		goto bo
	}
	bF = bE
	goto bn
bu:
	jK = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = jK + 1
	jL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bL) < uint32(jL) {
		bN = bL
		e9 = bK
		goto bw
	}
	bM = bL
	goto bv
bM:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fd | 32
	goto T
l:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bO != 0 {
		goto bN
	}
	bQ = 4
bO:
	m.StepsLeft = b - 1
	Fn5447(m, l2, bQ)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l2)))
	jU = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	fg = ff
	fh = bQ
	fi = jU
bP:
	*(*int32)(unsafe.Add(a, uint32(fg+fi)+16)) = 1280070990
	jV = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jV)+12)) = fh
	fj = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8425050, fj)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	f = fj
	goto b
S:
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fd&32 == 0 {
		goto bM
	}
	goto l
bN:
	fe = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = fe + 4
	jS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bP) < uint32(jS) {
		fg = bO
		fh = bP
		fi = fe
		goto bP
	}
	bQ = bP
	goto bO
V:
	jY = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = jY + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bS) < uint32(jZ) {
		bU = bS
		fk = bR
		goto X
	}
	bT = bS
	goto W
m:
	fV = l1 + 2
	fW = c + 159
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fX = 0
	k = kK
	cg = kJ
	fY = fX
	w = fX
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		goto h
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if kL&4 == 0 {
		goto bR
	}
	x = w
	y = k
	z = fY
	ch = k + 16
	ci = w + 1
r:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if f2 == 0 {
		goto g
	}
	if f2 != 13 {
		ad = y
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if kO&2 == 0 {
		goto bS
	}
	kP = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	if kQ == 0 {
		goto g
	}
bS:
	kR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	kS = Fn4906(m, kR, c+128, c+124, 0)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if h&3 == 0 {
		p = h
		goto e
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if kU != 0 {
		goto bT
	}
	q = h - h
bU:
	m.StepsLeft = b - 1
	l = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ge = l + 16
	if q == gd {
		goto bV
	}
	base.MemoryCopy(m, ge, h, q)
bV:
	k0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ge+q))) = uint8(k0)
	k1 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.StepsLeft = b - 1
	k2 = Fn3563(m, k1, j, l, 1, c+104)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if k4&64 != 0 {
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l)))
	gf = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gf
	if gf != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
t:
	k7 = *(*int32)(unsafe.Add(a, _consts[64]))
	if k7 == 0 {
		ad = k2
		goto s
	}
	if i == 0 {
		goto bW
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k8 & -65
bX:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if la&64 != 0 {
		goto u
	}
	lb = *(*int32)(unsafe.Add(a, uint32(e)))
	gg = lb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gg
	if gg != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
u:
	f = -1
	goto b
ab:
	if o != 0 {
		goto bY
	}
	b1 = 1
bZ:
	m.StepsLeft = b - 1
	Fn5447(m, l2, b1)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l2)))
	fw = kn
	b2 = b1
b0:
	ko = 92
	*(*uint8)(unsafe.Add(a, uint32(fw+b2+15))) = uint8(ko)
	kp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kp)+12)) = b2
	fx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	X = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b3 == 0 {
		b5 = X
		goto b1
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = fy + X
	kq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b4) < uint32(kq) {
		fA = b4
		fB = b3
		fC = fy
		goto b2
	}
	b5 = b4
b1:
	m.StepsLeft = b - 1
	Fn5447(m, l2, b5)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l2)))
	ks = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	fA = b5
	fB = fz
	fC = ks
b2:
	if X == 0 {
		goto b3
	}
	fD = 16
	base.MemoryCopy(m, fB+fC+fD, fx+fD, X)
b3:
	kt = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kt)+12)) = fA
	if W == 0 {
		goto b4
	}
	ku = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b6 != 0 {
		goto b5
	}
	b8 = 2
b6:
	m.StepsLeft = b - 1
	Fn5447(m, l2, b8)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	kx = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fG = fF
	fH = b8
	fI = kx
b7:
	ky = 14906
	*(*uint16)(unsafe.Add(a, uint32(fG+fI)+16)) = uint16(ky)
	kz = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kz)+12)) = fH
	fJ = *(*int32)(unsafe.Add(a, uint32(ku)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b9 == 0 {
		cb = Y
		goto b8
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = fK + Y
	kA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ca) < uint32(kA) {
		fM = ca
		fN = b9
		fO = fK
		goto b9
	}
	cb = ca
b8:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cb)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l2)))
	kC = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	fM = cb
	fN = fL
	fO = kC
b9:
	if Y == 0 {
		goto ca
	}
	fP = 16
	base.MemoryCopy(m, fN+fO+fP, fJ+fP, Y)
ca:
	kD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kD)+12)) = fM
	if e != 0 {
		goto h
	}
	goto d
ac:
	fq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bY = fq + 16
	kf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bY) < uint32(kf) {
		fs = bY
		ft = o
		fu = fq
		goto ae
	}
	bZ = bY
	goto ad
bY:
	kk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b0 = kk + 1
	kl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b0) < uint32(kl) {
		fw = o
		b2 = b0
		goto b0
	}
	b1 = b0
	goto bZ
b4:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cc != 0 {
		goto cb
	}
	ce = 21
cc:
	m.StepsLeft = b - 1
	Fn5447(m, l2, ce)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l2)))
	kG = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	fS = fR
	fT = ce
	fU = kG
cd:
	cf = fS + fU
	kH = 0
	mK = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(cf)+29)) = mK
	mL = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(cf)+24)) = mL
	mM = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(cf)+16)) = mM
	kI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kI)+12)) = fT
	if e == kH {
		goto d
	}
	goto m
b5:
	fE = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b7 = fE + 2
	kv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b7) < uint32(kv) {
		fG = b6
		fH = b7
		fI = fE
		goto b7
	}
	b8 = b7
	goto b6
cb:
	fQ = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = fQ + 21
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cd) < uint32(kE) {
		fS = cc
		fT = cd
		fU = fQ
		goto cd
	}
	ce = cd
	goto cc
bR:
	fZ = k + 24
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if kM != 12 {
		x = f1
		y = k
		z = f0
		ch = fZ
		ci = w
		goto r
	}
	kN = *(*int32)(unsafe.Add(a, uint32(k)))
	x = f1
	y = kN
	z = f0
	ch = fZ
	ci = w
	goto r
g:
	k = ch
	cg = cg + -1
	fY = z
	w = ci
	goto bQ
s:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fV
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 32
	m.StepsLeft = b - 1
	ae = Fn5312(m, c+128, 0, 8515465, c+80)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cm == 0 {
		co = ae
		goto ce
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = gh + ae
	lf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cn) < uint32(lf) {
		gj = cn
		gk = cm
		gl = gh
		goto cf
	}
	co = cn
ce:
	m.StepsLeft = b - 1
	Fn5447(m, l2, co)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	lh = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	gj = co
	gk = gi
	gl = lh
cf:
	if ae == 0 {
		goto cg
	}
	base.MemoryCopy(m, gk+gl+16, le, ae)
cg:
	li = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(li)+12)) = gj
	lj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn5416(m, lj)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if z == 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	ll = Fn4906(m, z, c+128, c+124, c+120)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c)+124))
	lo = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	r = Fn1486(m, ln, lo, 8519237, 2)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cp != 0 {
		goto ci
	}
	cr = 1
cj:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cr)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l2)))
	cs = cr
	gm = lt
ck:
	lu = 39
	*(*uint8)(unsafe.Add(a, uint32(gm+cs+15))) = uint8(lu)
	lv = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lv)+12)) = cs
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ct == 0 {
		cv = af
		goto cl
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = gn + af
	lw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cu) < uint32(lw) {
		gq = cu
		gr = ct
		gs = gn
		goto cm
	}
	cv = cu
cl:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cv)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	ly = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	gq = cv
	gr = gp
	gs = ly
cm:
	if af == 0 {
		goto cn
	}
	gt = 16
	base.MemoryCopy(m, gr+gs+gt, r+gt, af)
cn:
	lz = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lz)+12)) = gq
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cw != 0 {
		goto co
	}
	cy = 1
cp:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cy)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cz = cy
	gu = lD
cq:
	lE = 39
	*(*uint8)(unsafe.Add(a, uint32(gu+cz+15))) = uint8(lE)
	lF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lF)+12)) = cz
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if lG&64 != 0 {
		goto j
	}
	lH = *(*int32)(unsafe.Add(a, uint32(r)))
	gv = lH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gv
	if gv != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
j:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cH != 0 {
		goto cr
	}
	cJ = 4
cs:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cJ)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l2)))
	lT = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = gI
	gK = cJ
	gL = lT
ct:
	*(*int32)(unsafe.Add(a, uint32(gJ+gL)+16)) = 540949792
	lU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lU)+12)) = gK
	m.StepsLeft = b - 1
	lV = Fn1552(m, ad, fV, l2)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cK != 0 {
		goto cu
	}
	cM = 1
cv:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cM)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cN = cM
	gM = l3
cw:
	l4 = 44
	*(*uint8)(unsafe.Add(a, uint32(gM+cN+15))) = uint8(l4)
	l5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cO != 0 {
		goto cx
	}
	cQ = 1
cy:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cQ)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cR = cQ
	gN = l9
cz:
	ma = 10
	*(*uint8)(unsafe.Add(a, uint32(gN+cR+15))) = uint8(ma)
	mb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mb)+12)) = cR
	if ad != c+104 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5095(m, ad)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto g
f:
	q = A - h
	goto bU
e:
	f4 = p + -5
	f5 = p + -4
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = 4
	f7 = f4 + f6
	ck = f5 + f6
	f8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	f9 = -2139062144
	if (16843008-f8|f8)&f9 == f9 {
		f4 = f7
		f5 = ck
		goto cA
	}
	ga = f7
	cl = ck
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = 1
	gc = ga + gb
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if kY != 0 {
		ga = gc
		cl = cl + gb
		goto cB
	}
	A = gc
	goto f
bT:
	aa = h + 1
	if aa&3 == 0 {
		p = aa
		goto e
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if kV == 0 {
		A = aa
		goto f
	}
	ab = h + 2
	if ab&3 == 0 {
		p = ab
		goto e
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if kW == 0 {
		A = ab
		goto f
	}
	f3 = 3
	ac = h + f3
	if ac&f3 == 0 {
		p = ac
		goto e
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if kX == 0 {
		A = ac
		goto f
	}
	cj = h + 4
	if cj&3 != 0 {
		A = cj
		goto f
	}
	p = cj
	goto e
bW:
	k9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k9 & -33
	goto bX
ch:
	if -1 < x {
		goto cC
	}
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(gw)
	ag = gw - x
	cA = c + 158
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 10
	gy = base.I32_div_u_s(ag, gx)
	lJ = ag - gy*gx | 48
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(lJ)
	cB = cA + -1
	if 9 < uint32(ag) {
		ag = gy
		cA = cB
		goto cD
	}
	lK = 45
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(lK)
	cD = cB
cE:
	ai = fW - cD
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cE == 0 {
		cG = ai
		goto cF
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = gC + ai
	lN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cF) < uint32(lN) {
		gE = cF
		gF = cE
		gG = gC
		goto cG
	}
	cG = cF
cF:
	m.StepsLeft = b - 1
	Fn5447(m, l2, cG)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l2)))
	lP = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	gE = cG
	gF = gD
	gG = lP
cG:
	if ai == 0 {
		goto cH
	}
	base.MemoryCopy(m, gF+gG+16, cD, ai)
cH:
	lQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lQ)+12)) = gE
	goto j
ci:
	lq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = lq + 1
	lr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cq) < uint32(lr) {
		cs = cq
		gm = cp
		goto ck
	}
	cr = cq
	goto cj
co:
	lA = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = lA + 1
	lB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cx) < uint32(lB) {
		cz = cx
		gu = cw
		goto cq
	}
	cy = cx
	goto cp
cC:
	lL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(lL)
	ah = x
	gz = fW
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = gz + -1
	gA = 10
	gB = base.I32_div_u_s(ah, gA)
	lM = ah - gB*gA | 48
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(lM)
	if 9 < uint32(ah) {
		ah = gB
		gz = cC
		goto cI
	}
	cD = cC
	goto cE
cr:
	gH = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = gH + 4
	lR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cI) < uint32(lR) {
		gJ = cH
		gK = cI
		gL = gH
		goto ct
	}
	cJ = cI
	goto cs
cu:
	lX = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = lX + 1
	lY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cL) < uint32(lY) {
		cN = cL
		gM = cK
		goto cw
	}
	cM = cL
	goto cv
cx:
	l6 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = l6 + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cP) < uint32(l7) {
		cR = cP
		gN = cO
		goto cz
	}
	cQ = cP
	goto cy
F:
	gO = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = gO + 4
	me = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cT) < uint32(me) {
		gQ = cS
		gR = cT
		gS = gO
		goto H
	}
	cU = cT
	goto G
I:
	mm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = mm & -33
	goto J
N:
	if W != 0 {
		f = cY
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c3 != 0 {
		goto cJ
	}
	c5 = 2
cK:
	m.StepsLeft = b - 1
	Fn5447(m, l2, c5)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	mE = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	g2 = g1
	g3 = c5
	g4 = mE
cL:
	mF = 10537
	*(*uint16)(unsafe.Add(a, uint32(g2+g4)+16)) = uint16(mF)
	mG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mG)+12)) = g3
	f = cY
	goto b
O:
	mw = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = mw + 1
	mx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(c0) < uint32(mx) {
		c2 = c0
		gZ = cZ
		goto Q
	}
	c1 = c0
	goto P
cJ:
	g0 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = g0 + 2
	mC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(c4) < uint32(mC) {
		g2 = c3
		g3 = c4
		g4 = g0
		goto cL
	}
	c5 = c4
	goto cK
}
func Fn2628(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eZ, e0, bH, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, bI, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, bJ, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, bK, fx, fy, fz, fA, bL, fB, fC, bM, fD, fE int32
	var fF, fG, bN, fH, bO, fI, bP, fJ, bQ, fK, bR, bS, fL, bT, fM, fN int32
	var fO, fP, fQ, fR, bU, fS, fT, fU, fV, fW, fX, bV, fY, fZ, f0, f1 int32
	var bW, f2, f3, f4, f5, f6, f7, bX, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, bY, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, bZ, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, b0, hd, he, b1 int32
	var hf, hg, b2, hh, hi, b3, hj, hk, b4, hl, hm, b5, hn, ho, hp, hq int32
	var b6, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, b7, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var is, it, iu, iv, b8, iw, ix, iy, iz, iA, iB, iC, iD, b9, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, ca, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, cb, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, cc, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, cd int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, ce, j8 int32
	var j9, ka, kb, cf, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var ko, kp, cg, kq, kr, ks, kt, ku, kv, kw, kx, ch, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int32
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8, l9, ma int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, ms, ci, aq, ar, cj, l, d, W, ck, v, mt, mu, mv, mw, mx int32
	var my, mz, mA, E, mB, cl, as, mC, cm, at, mD, cn, au, mE, co, av int32
	var mF, cp, aw, mG, cq, cr, mH, ax, cs, mI, ct, cu, af, mJ, ay, mK int32
	var mL, cv, cw, cx, mM, mN, mO, mP, mQ, cy, az, aA, cz, n, e, X int32
	var cA, w, mR, mS, mT, mU, mV, mW, mX, mY, F, mZ, cB, aB, m0, cC int32
	var aC, m1, cD, aD, m2, cE, aE, m3, cF, aF, m4, cG, cH, m5, aG, cI int32
	var m6, cJ, cK, ag, m7, aH, m8, m9, cL, cM, cN, na, nb, cO, nc, G int32
	var nd, cP, cQ, ne, cR, nf, Y, ng, aI, nh, ni, cS, aJ, aK, o, f int32
	var Z, cT, x, nj, nk, nl, nm, nn, no, np, nq, H, nr, cU, aL, ns int32
	var cV, aM, nt, cW, aN, nu, cX, aO, nv, cY, aP, nw, cZ, c0, nx, aQ int32
	var c1, ny, c2, c3, ah, nz, aR, nA, nB, c4, c5, c6, nC, nD, nE, aS int32
	var nF, c7, c8, nG, c9, nH, da, aT, aU, db, p, g, aa, dc, y, nI int32
	var nJ, nK, nL, nM, nN, nO, nP, I, nQ, dd, aV, nR, de, aW, nS, df int32
	var aX, nT, dg, aY, nU, dh, aZ, nV, di, dj, nW, a0, dk, nX, dl, dm int32
	var ai, nY, a1, nZ, n0, dn, do, dp, n1, n2, dq, n3, J, n4, dr, ds int32
	var n5, dt, n6, u, n7, a2, n8, n9, du, a3, a4, q, h, ab, dv, z int32
	var oa, ob, oc, od, oe, of, og, oh, K, oi, dw, a5, oj, dx, a6, ok int32
	var dy, a7, ol, dz, a8, om, dA, a9, on, dB, dC, oo, ba, dD, op, dE int32
	var dF, aj, oq, bb, or, os, dG, dH, dI, ot, ou, dJ, ov, L, ow, bc int32
	var dK, ox, dL, oy, oz, oA, dM, oB, dN, bd, be, dO, r, i, ac, dP int32
	var A, oC, oD, oE, oF, oG, oH, oI, oJ, N, oK, dQ, bf, oL, dR, bg int32
	var oM, dS, bh, oN, dT, bi, oO, dU, bj, oP, dV, dW, oQ, bk, dX, oR int32
	var dY, dZ, ak, oS, bl, oT, oU, d0, d1, d2, oV, oW, oX, oY, oZ, d3 int32
	var bm, bn, d4, s, j, ad, d5, B, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var O, o8, d6, bo, o9, d7, bp, pa, d8, bq, pb, d9, br, pc, ea, bs int32
	var pd, eb, ec, pe, bt, ed, pf, ee, ef, al, pg, bu, ph, pi, eg, eh int32
	var ei, pj, pk, pl, pm, pn, ej, bv, bw, ek, t, k, ae, el, C, po int32
	var pp, pq, pr, ps, pt, pu, pv, P, pw, em, bx, px, en, by, py, eo int32
	var bz, pz, ep, bA, pA, eq, bB, pB, er, es, pC, bC, et, pD, eu, ev int32
	var am, pE, bD, pF, pG, ew, ex, ey, pH, pI, ez, pJ, Q, pK, eA, eB int32
	var pL, eC, pM, D, pN, bE, eD, pO, pP, pQ, R, pR, eE, eF, pS, eG int32
	var pT, c, pU, bF, eH, pV, pW, pX, S, pY, an, eI, pZ, eJ, p0, p1 int32
	var p2, eK, p3, p4, p5, eL, T, p6, ao, eM, eN, p7, eO, p8, p9, qa int32
	var eP, qb, qc, qd, eQ, U, qe, ap, eR, qf, eS, qg, qh, qi, eT, qj int32
	var qk, ql, eU, V, qm, bG, eV, eW, qn, eX, qo, qp, qq, eY, qr int32
	var qs, qt, qu, qv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eZ, e1, e3, e5, e7, e9, fb, fd, ff, fh, fj, fl, fn, fp, fr, ft
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fv, fx, fz, fB, fD, fF, fM, fO, fQ, fS, fU, fW, fY, f0, f2, f4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f6, f8, ga, gc, ge, gg, gi, gk, gm, gp, gr, gt, gv, gx, gz, gB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gD, gF, gH, gJ, gL, gN, gP, gR, gT, gV, gX, gZ, g1, g3, g5, g7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g9, hb, hd, hf, hh, hj, hl, hn, hp, hr, ht, hv, hx, hz, hB, hD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hF, hH, hJ, hL, hN, hP, hR, hT, hV, hX, hZ, h1, h3, h5, h7, h9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ib, id, ig, ii, ik, im, io, iq, is, iu, iw, iy, iA, iC, iE, iG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iI, iK, iM, iO, iQ, iS, iU, iW, iY, i0, i2, i4, i6, i8, ja, jc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = je, jg, ji, jk, jm, jo, jq, js, ju, jw, jy, jA, jC, jE, jG, jI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jK, jM, jO, jQ, jS, jU, jW, jY, j0, j2, j4, j6, j8, ka, kc, ke
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kg, ki, kk, km, ko, kq, ks, ku, kw, ky, kA, kC, kE, kG, kI, kK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kM, kO, kQ, kS, kU, kW, kY, k0, k2, k4, k6, k8, la, lc, le, lg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = li, lk, lm, lo, lq, ls, lu, lw, ly, lA, lC, lE, lG, lI, lK, lM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lO, lQ, lS, lU, lW, lY, l1, l3, l5, l7, l9, mb, md, mf, mh, mj
	_, _, _, _, _, _, _ = ml, mn, mp, mr, mP, oY, pm
	m.StepsLeft = b - 1
	eZ = Fn238(m, 8531071, 14, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bH = 1
	m.StepsLeft = b - 1
	e1 = Fn238(m, 8525788, 9, bH, bH, l0)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e3 = Fn238(m, 8531714, 16, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e5 = Fn238(m, 8528048, 15, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e7 = Fn238(m, 8532936, 19, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e9 = Fn238(m, 8522132, 21, 5, 1, l0)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bI = 6
	m.StepsLeft = b - 1
	fb = Fn238(m, 8522154, 14, bI, 1, l0)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fd = Fn238(m, 8522803, 9, 256, 1, l0)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ff = Fn238(m, 8533590, 8, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fh = Fn238(m, 8533580, 9, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fj = Fn238(m, 8525478, 12, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bJ = 1
	m.StepsLeft = b - 1
	fl = Fn238(m, 8533789, 12, bJ, bJ, l0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fn = Fn238(m, 8529848, 11, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fp = Fn238(m, 8529915, 18, 5, 1, l0)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fr = Fn238(m, 8528502, 12, 6, 1, l0)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ft = Fn238(m, 8531279, 14, 8, 1, l0)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fv = Fn238(m, 8524726, 10, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	bK = 1
	m.StepsLeft = b - 1
	fx = Fn238(m, 8525126, 10, bK, bK, l0)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fz = Fn238(m, 8528586, 12, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	bL = 1
	m.StepsLeft = b - 1
	fB = Fn238(m, 8530888, 15, bL, bL, l0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bM = 1
	m.StepsLeft = b - 1
	fD = Fn238(m, 8529255, 21, bM, bM, l0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fF = Fn238(m, 8519685, 20, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bN = Fn238(m, 8530827, 13, 1, 5, l0)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn238(m, 8528885, 15, 2, 5, l0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bP = Fn238(m, 8528208, 11, 3, 5, l0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bQ = Fn238(m, 8530028, 14, 4, 5, l0)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bR = 5
	m.StepsLeft = b - 1
	bS = Fn238(m, 8526980, 16, bR, bR, l0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bT = 1
	m.StepsLeft = b - 1
	fM = Fn238(m, 8532980, 18, bT, bT, l0)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fO = Fn238(m, 8528618, 17, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fQ = Fn238(m, 8520219, 18, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bU = 1
	m.StepsLeft = b - 1
	fS = Fn238(m, 8525094, 8, bU, bU, l0)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fU = Fn238(m, 8524618, 10, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fW = Fn238(m, 8527564, 10, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bV = 7
	m.StepsLeft = b - 1
	fY = Fn238(m, 8528129, bV, bV, 1, l0)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f0 = Fn238(m, 8528599, 18, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	bW = 1
	m.StepsLeft = b - 1
	f2 = Fn238(m, 8520025, 15, bW, bW, l0)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f4 = Fn238(m, 8533265, 17, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f6 = Fn238(m, 8531699, 14, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	bX = 1
	m.StepsLeft = b - 1
	f8 = Fn238(m, 8520334, 12, bX, bX, l0)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ga = Fn238(m, 8520591, 12, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gc = Fn238(m, 8525081, 12, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ge = Fn238(m, 8522414, 12, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gg = Fn238(m, 8529352, 12, 5, 1, l0)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gi = Fn238(m, 8519464, 13, 6, 1, l0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gk = Fn238(m, 8520871, 16, 7, 1, l0)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	bY = 1
	m.StepsLeft = b - 1
	gm = Fn238(m, 8551321, 17, bY, bY, l0)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gp = Fn238(m, 8551903, 17, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gr = Fn244(m, 8530681, 3, float64(2.718281828459045), 1, l0)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gt = Fn244(m, 8532652, 7, float64(1.4426950408889634), 1, l0)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gv = Fn244(m, 8532663, 8, float64(0.4342944819032518), 1, l0)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gx = Fn244(m, 8553736, 5, float64(0.6931471805599453), 1, l0)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gz = Fn244(m, 8555044, 6, float64(2.302585092994046), 1, l0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gB = Fn244(m, 8529021, 4, float64(3.141592653589793), 1, l0)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gD = Fn244(m, 8553669, 6, float64(1.5707963267948966), 1, l0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gF = Fn244(m, 8552674, 6, float64(0.7853981633974483), 1, l0)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gH = Fn244(m, 8529033, 6, float64(0.3183098861837907), 1, l0)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gJ = Fn244(m, 8529026, 6, float64(0.6366197723675814), 1, l0)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gL = Fn244(m, 8529040, 8, float64(1.772453850905516), 1, l0)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gN = Fn244(m, 8529049, 10, float64(1.1283791670955126), 1, l0)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gP = Fn244(m, 8529060, 6, float64(1.1447298858494002), 1, l0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gR = Fn244(m, 8525325, 7, float64(0.5772156649015329), 1, l0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gT = Fn244(m, 8553714, 7, float64(1.4142135623730951), 1, l0)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gV = Fn244(m, 8553704, 9, float64(0.7071067811865476), 1, l0)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gX = Fn244(m, 8553195, 7, float64(1.7320508075688772), 1, l0)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gZ = Fn244(m, 8530353, 3, math.Float64frombits(uint64(0x7ff0000000000000)), 1, l0)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g1 = Fn244(m, 8527406, 3, math.Float64frombits(uint64(0x7ff8000000000000)), 1, l0)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	bZ = 1
	m.StepsLeft = b - 1
	g3 = Fn238(m, 8525587, 17, bZ, bZ, l0)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g5 = Fn238(m, 8526793, 19, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g7 = Fn238(m, 8527298, 19, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g9 = Fn238(m, 8533413, 18, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hb = Fn238(m, 8529330, 17, 123, 1, l0)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	b0 = 1
	m.StepsLeft = b - 1
	hd = Fn238(m, 8523033, 13, b0, b0, l0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	b1 = 1
	m.StepsLeft = b - 1
	hf = Fn238(m, 8523019, 13, b1, b1, l0)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	b2 = 1
	m.StepsLeft = b - 1
	hh = Fn238(m, 8552354, 9, b2, b2, l0)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	b3 = 1
	m.StepsLeft = b - 1
	hj = Fn238(m, 8529478, 14, b3, b3, l0)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	b4 = 1
	m.StepsLeft = b - 1
	hl = Fn238(m, 8551978, 12, b4, b4, l0)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	b5 = 1
	m.StepsLeft = b - 1
	hn = Fn238(m, 8553958, 12, b5, b5, l0)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hp = Fn238(m, 8522493, 17, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	b6 = 1
	m.StepsLeft = b - 1
	hr = Fn238(m, 8522932, 13, b6, b6, l0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ht = Fn238(m, 8522020, 10, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hv = Fn238(m, 8522813, 10, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hx = Fn238(m, 8522824, 12, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hz = Fn238(m, 8531387, 10, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hB = Fn238(m, 8530948, 14, 8, 1, l0)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hD = Fn238(m, 8532965, 14, 128, 1, l0)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hF = Fn238(m, 8554383, 11, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hH = Fn238(m, 8554190, 8, 16, 1, l0)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hJ = Fn238(m, 8527904, 9, 32, 1, l0)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hL = Fn238(m, 8552322, 9, 48, 1, l0)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	b7 = 1
	m.StepsLeft = b - 1
	hN = Fn238(m, 8530407, 13, b7, b7, l0)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hP = Fn238(m, 8530200, 14, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hR = Fn238(m, 8529834, 13, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hT = Fn238(m, 8530251, 13, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hV = Fn238(m, 8532708, 13, 5, 1, l0)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hX = Fn238(m, 8525680, 13, 6, 1, l0)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hZ = Fn238(m, 8529133, 17, 7, 1, l0)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h1 = Fn238(m, 8527514, 17, 8, 1, l0)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h3 = Fn238(m, 8533605, 13, 9, 1, l0)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h5 = Fn238(m, 8553722, 13, 10, 1, l0)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h7 = Fn238(m, 8519826, 13, 11, 1, l0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h9 = Fn238(m, 8553765, 13, 12, 1, l0)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ib = Fn238(m, 8530453, 13, 14, 1, l0)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	id = Fn238(m, 8525694, 14, 15, 1, l0)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ig = Fn238(m, 8555109, 18, 9, 1, l0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ii = Fn238(m, 8527575, 13, 16, 1, l0)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ik = Fn238(m, 8526723, 13, 17, 1, l0)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	im = Fn238(m, 8526372, 14, 18, 1, l0)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	io = Fn238(m, 8530392, 14, 19, 1, l0)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iq = Fn238(m, 8530430, 14, 20, 1, l0)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	is = Fn238(m, 8526775, 17, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iu = Fn238(m, 8520703, 15, 21, 1, l0)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	b8 = 1
	m.StepsLeft = b - 1
	iw = Fn238(m, 8528531, 12, b8, b8, l0)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iy = Fn238(m, 8522336, 12, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iA = Fn238(m, 8527072, 18, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iC = Fn238(m, 8522897, 12, 8, 1, l0)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	b9 = 16
	m.StepsLeft = b - 1
	iE = Fn238(m, 8520830, b9, b9, 1, l0)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iG = Fn238(m, 8522917, 14, 32, 1, l0)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iI = Fn238(m, 8531232, 12, 64, 1, l0)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iK = Fn238(m, 8528120, 8, -1, 1, l0)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	ca = 1
	m.StepsLeft = b - 1
	iM = Fn238(m, 8525605, 13, ca, ca, l0)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iO = Fn238(m, 8528515, 15, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iQ = Fn238(m, 8529067, 12, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iS = Fn238(m, 8522881, 15, 8, 1, l0)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iU = Fn238(m, 8523101, 12, 16, 1, l0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iW = Fn238(m, 8532235, 16, 32, 1, l0)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iY = Fn238(m, 8534104, 10, 64, 1, l0)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i0 = Fn238(m, 8528086, 11, -1, 1, l0)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn238(m, 8529733, 9, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	cb = 1
	m.StepsLeft = b - 1
	i4 = Fn238(m, 8520638, 9, cb, cb, l0)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i6 = Fn238(m, 8521494, 8, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i8 = Fn238(m, 8523893, 7, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ja = Fn238(m, 8530058, 11, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jc = Fn238(m, 8532366, 10, 5, 1, l0)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	je = Fn238(m, 8526488, 8, 6, 1, l0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jg = Fn238(m, 8529723, 9, 7, 1, l0)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ji = Fn238(m, 8526872, 8, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	cc = 8
	m.StepsLeft = b - 1
	jk = Fn238(m, 8525117, cc, cc, 1, l0)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jm = Fn238(m, 8528199, 8, 16, 1, l0)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jo = Fn238(m, 8526936, 10, 24, 1, l0)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jq = Fn238(m, 8529219, 8, 32, 1, l0)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	js = Fn238(m, 8529823, 10, 40, 1, l0)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ju = Fn238(m, 8523932, 7, 48, 1, l0)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jw = Fn238(m, 8522115, 8, 56, 1, l0)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jy = Fn238(m, 8526344, 8, 64, 1, l0)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jA = Fn238(m, 8526927, 8, 72, 1, l0)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jC = Fn238(m, 8520086, 12, 80, 1, l0)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jE = Fn238(m, 8554709, 10, 128, 1, l0)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jG = Fn238(m, 8554199, 10, 136, 1, l0)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jI = Fn238(m, 8553742, 10, 144, 1, l0)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jK = Fn238(m, 8553203, 10, 152, 1, l0)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jM = Fn238(m, 8552681, 10, 160, 1, l0)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jO = Fn238(m, 8552332, 10, 168, 1, l0)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jQ = Fn238(m, 8551866, 10, 176, 1, l0)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jS = Fn238(m, 8551507, 10, 184, 1, l0)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	cd = 1
	m.StepsLeft = b - 1
	jU = Fn238(m, 8532928, 7, cd, cd, l0)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jW = Fn238(m, 8522547, 8, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jY = Fn238(m, 8519772, 10, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j0 = Fn238(m, 8519783, 10, 8, 1, l0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j2 = Fn238(m, 8521509, 10, 16, 1, l0)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j4 = Fn238(m, 8524401, 10, 32, 1, l0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j6 = Fn238(m, 8521570, 12, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	ce = 1
	m.StepsLeft = b - 1
	j8 = Fn238(m, 8521541, 13, ce, ce, l0)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ka = Fn238(m, 8529317, 12, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	cf = 1
	m.StepsLeft = b - 1
	kc = Fn238(m, 8531810, 16, cf, cf, l0)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ke = Fn238(m, 8531891, 17, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kg = Fn238(m, 8527232, 18, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ki = Fn238(m, 8531925, 17, 8, 1, l0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kk = Fn238(m, 8528116, 12, 15, 1, l0)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	km = Fn238(m, 8519941, 8, 127, 1, l0)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ko = Fn238(m, 8531498, 8, 0, 1, l0)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	cg = 1
	m.StepsLeft = b - 1
	kq = Fn238(m, 8533870, 10, cg, cg, l0)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ks = Fn238(m, 8531691, 7, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ku = Fn238(m, 8531122, 10, 3, 1, l0)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kw = Fn238(m, 8519478, 11, 4, 1, l0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ch = 6
	m.StepsLeft = b - 1
	ky = Fn238(m, 8528156, ch, ch, 1, l0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kA = Fn238(m, 8522981, 11, 5, 1, l0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kC = Fn238(m, 8554146, 7, 131072, 1, l0)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kE = Fn238(m, 8553653, 7, 131073, 1, l0)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kG = Fn238(m, 8553151, 7, 131074, 1, l0)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kI = Fn238(m, 8552658, 7, 131075, 1, l0)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kK = Fn238(m, 8552306, 7, 131076, 1, l0)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kM = Fn238(m, 8551834, 7, 131077, 1, l0)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kO = Fn238(m, 8551491, 7, 131078, 1, l0)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kQ = Fn238(m, 8554148, 5, 131079, 1, l0)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kS = Fn238(m, 8553655, 5, 131080, 1, l0)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kU = Fn238(m, 8553153, 5, 131081, 1, l0)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kW = Fn238(m, 8552660, 5, 131082, 1, l0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kY = Fn238(m, 8552308, 5, 131083, 1, l0)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k0 = Fn238(m, 8551836, 5, 131084, 1, l0)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k2 = Fn238(m, 8551493, 5, 131085, 1, l0)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k4 = Fn238(m, 8554154, 7, 131086, 1, l0)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k6 = Fn238(m, 8553661, 7, 131087, 1, l0)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k8 = Fn238(m, 8553159, 7, 131088, 1, l0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	la = Fn238(m, 8552666, 7, 131089, 1, l0)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lc = Fn238(m, 8552314, 7, 131090, 1, l0)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	le = Fn238(m, 8551842, 7, 131091, 1, l0)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lg = Fn238(m, 8551499, 7, 131092, 1, l0)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	li = Fn238(m, 8551225, 7, 131093, 1, l0)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lk = Fn238(m, 8550486, 7, 131094, 1, l0)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lm = Fn238(m, 8555035, 8, 131095, 1, l0)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lo = Fn238(m, 8554305, 8, 131096, 1, l0)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lq = Fn238(m, 8553942, 8, 131097, 1, l0)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ls = Fn238(m, 8554156, 5, 131098, 1, l0)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lu = Fn238(m, 8553663, 5, 131099, 1, l0)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lw = Fn238(m, 8553161, 5, 131100, 1, l0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ly = Fn238(m, 8552668, 5, 131101, 1, l0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lA = Fn238(m, 8552316, 5, 131102, 1, l0)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lC = Fn238(m, 8551844, 5, 131103, 1, l0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lE = Fn238(m, 8551501, 5, 131104, 1, l0)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lG = Fn238(m, 8551227, 5, 131105, 1, l0)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lI = Fn238(m, 8550488, 5, 131106, 1, l0)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lK = Fn238(m, 8555037, 6, 131107, 1, l0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lM = Fn238(m, 8554307, 6, 131108, 1, l0)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lO = Fn238(m, 8553944, 6, 131109, 1, l0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lQ = Fn238(m, 8523827, 6, 131110, 1, l0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lS = Fn238(m, 8523820, 6, 131111, 1, l0)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lU = Fn238(m, 8521344, 7, 131112, 1, l0)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lW = Fn238(m, 8521428, 5, 131113, 1, l0)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lY = Fn238(m, 8521356, 5, 131114, 1, l0)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l1 = Fn238(m, 8527476, 10, 131115, 1, l0)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l3 = Fn238(m, 8534100, 3, 131116, 1, l0)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l5 = Fn238(m, 8521340, 11, 131120, 1, l0)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l7 = Fn238(m, 8521424, 9, 131118, 1, l0)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn238(m, 8521352, 9, 131121, 1, l0)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mb = Fn238(m, 8522325, 10, 131119, 1, l0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	md = Fn238(m, 8523834, 8, 262159, 1, l0)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mf = Fn238(m, 8525512, 9, 65536, 1, l0)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mh = Fn238(m, 8526304, 7, 65537, 1, l0)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mj = Fn238(m, 8523917, 7, 327680, 1, l0)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn238(m, 8523925, 6, 327681, 1, l0)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mn = Fn238(m, 8523843, 6, 327682, 1, l0)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mp = Fn238(m, 8523850, 5, 327683, 1, l0)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mr = Fn238(m, 8521697, 7, 14, 1, l0)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[68]))
	aq = 8401801
	ar = 5
	cj = 0
	l = 5381
	d = cj
	W = cj
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = ar + W
	if uint32(ck) < 8 {
		goto ag
	}
	v = 33
	mt = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	mu = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))))
	mv = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))))
	mw = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	mx = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))))
	my = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))))
	mz = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))))
	mA = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))))
	l = (((((((l*v+mt)*v+mu)*v+mv)*v+mw)*v+mx)*v+my)*v+mz)*v + mA
	d = d + 8
	W = W + -8
	goto af
a:
	m.StepsLeft = b
	return
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = 0
	mM = *(*int32)(unsafe.Add(a, _consts[77]))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+304))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	m.StepsLeft = b - 1
	mP = Fn222(m, cw+32, mN, cx, base.B2i32(mO != 2), 1, cx)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[68]))
	az = 8485762
	aA = 8
	cz = 0
	n = 5381
	e = cz
	X = cz
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = aA + X
	if uint32(cA) < 8 {
		goto aj
	}
	w = 33
	mR = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))))
	mS = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
	mT = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	mU = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))))
	mV = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))))
	mW = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))))
	mX = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))))
	mY = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[85]))))
	n = (((((((n*w+mR)*w+mS)*w+mT)*w+mU)*w+mV)*w+mW)*w+mX)*w + mY
	e = e + 8
	X = X + -8
	goto ai
ag:
	E = aq - W
	switch ck {
	default:
		ax = l
	case 1:
		goto ak
	case 2:
		cp = l
		aw = E
		goto j
	case 3:
		goto al
	case 4:
		cn = l
		au = E
		goto k
	case 5:
		goto am
	case 6:
		cl = l
		as = E
		goto l
	case 7:
		goto an
	}
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	mI = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ct = cs + (mI|ax)<<2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu != -1 {
		goto aq
	}
	cv = 0
ar:
	goto ah
m:
	mH = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	ax = cq*33 + mH
	goto ao
j:
	mG = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	cq = cp*33 + mG
	cr = aw + 1
	goto m
n:
	mF = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	cp = co*33 + mF
	aw = av + 1
	goto j
k:
	mE = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	co = cn*33 + mE
	av = au + 1
	goto n
o:
	mD = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	cn = cm*33 + mD
	au = at + 1
	goto k
l:
	mC = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	cm = cl*33 + mC
	at = as + 1
	goto o
an:
	mB = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	cl = l*33 + mB
	as = aq - W + 1
	goto l
ak:
	cq = l
	cr = E
	goto m
al:
	co = l
	av = E
	goto n
am:
	cm = l
	at = E
	goto o
aq:
	af = cs + cu
	mJ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if mJ != ax|-2147483648 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ay == 0 {
		goto b
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if mK != ar {
		goto b
	}
	m.StepsLeft = b - 1
	mL = Fn7207(m, ay+16, aq, ar)
	a = m.M
	b = m.StepsLeft
	if mL == 0 {
		cv = af
		goto ar
	}
b:
	ct = af + 12
	goto ap
as:
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = 0
	na = *(*int32)(unsafe.Add(a, _consts[77]))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+312))
	cO = 2
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	m.StepsLeft = b - 1
	G = Fn222(m, cM+32, nb, cO, base.B2i32(nc != cO), cN, cN)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[77]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+336))
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = cQ
	ne = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if ne&64 != 0 {
		goto at
	}
	cR = 262
au:
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = cR
	nf = *(*int32)(unsafe.Add(a, uint32(cP)+316))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = nf
	m.StepsLeft = b - 1
	Y = Fn5420(m, 152)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 562640715776
	*(*int64)(unsafe.Add(a, uint32(Y))) = 644245094401
	base.MemoryCopy(m, Y+16, int32(8510695), int32(131))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+147)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = Y
	nh = *(*int32)(unsafe.Add(a, _consts[77]))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+108))
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = ni
	cS = *(*int32)(unsafe.Add(a, _consts[68]))
	aJ = 8418858
	aK = 14
	o = 5381
	f = aI
	Z = aI
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = aK + Z
	if uint32(cT) < 8 {
		goto aw
	}
	x = 33
	nj = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	nk = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
	nl = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	nm = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))))
	nn = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
	no = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))))
	np = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))))
	nq = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))))
	o = (((((((o*x+nj)*x+nk)*x+nl)*x+nm)*x+nn)*x+no)*x+np)*x + nq
	f = f + 8
	Z = Z + -8
	goto av
aj:
	F = az - X
	switch cA {
	default:
		aG = n
	case 1:
		goto ax
	case 2:
		cF = n
		aF = F
		goto p
	case 3:
		goto ay
	case 4:
		cD = n
		aD = F
		goto q
	case 5:
		goto az
	case 6:
		cB = n
		aB = F
		goto r
	case 7:
		goto aA
	}
aB:
	cI = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cJ = cI + (m6|aG)<<2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK != -1 {
		goto aD
	}
	cL = 0
aE:
	goto as
s:
	m5 = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	aG = cG*33 + m5
	goto aB
p:
	m4 = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	cG = cF*33 + m4
	cH = aF + 1
	goto s
t:
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	cF = cE*33 + m3
	aF = aE + 1
	goto p
q:
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	cE = cD*33 + m2
	aE = aD + 1
	goto t
u:
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	cD = cC*33 + m1
	aD = aC + 1
	goto q
r:
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	cC = cB*33 + m0
	aC = aB + 1
	goto u
aA:
	mZ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))))
	cB = n*33 + mZ
	aB = az - X + 1
	goto r
ax:
	cG = n
	cH = F
	goto s
ay:
	cE = n
	aE = F
	goto t
az:
	cC = n
	aC = F
	goto u
aD:
	ag = cI + cK
	m7 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if m7 != aG|-2147483648 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if aH == 0 {
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if m8 != aA {
		goto c
	}
	m.StepsLeft = b - 1
	m9 = Fn7207(m, aH+16, az, aA)
	a = m.M
	b = m.StepsLeft
	if m9 == 0 {
		cL = ag
		goto aE
	}
c:
	cJ = ag + 12
	goto aC
at:
	cR = 6
	goto au
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = 0
	nC = *(*int32)(unsafe.Add(a, _consts[77]))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+312))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	m.StepsLeft = b - 1
	aS = Fn222(m, c5+32, nD, 1, base.B2i32(nE != 2), c6, c6)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[77]))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+340))
	*(*int32)(unsafe.Add(a, uint32(aS)+40)) = c8
	nG = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if nG&64 != 0 {
		goto aG
	}
	c9 = 262
aH:
	*(*int32)(unsafe.Add(a, uint32(aS)+48)) = c9
	nH = *(*int32)(unsafe.Add(a, uint32(c7)+316))
	*(*int32)(unsafe.Add(a, uint32(aS)+32)) = nH
	da = *(*int32)(unsafe.Add(a, _consts[68]))
	aT = 8492125
	aU = 11
	db = 0
	p = 5381
	g = db
	aa = db
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = aU + aa
	if uint32(dc) < 8 {
		goto aJ
	}
	y = 33
	nI = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
	nJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[95]))))
	nK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))))
	nL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))))
	nM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))))
	nN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))))
	nO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[100]))))
	nP = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))))
	p = (((((((p*y+nI)*y+nJ)*y+nK)*y+nL)*y+nM)*y+nN)*y+nO)*y + nP
	g = g + 8
	aa = aa + -8
	goto aI
aw:
	H = aJ - Z
	switch cT {
	default:
		aQ = o
	case 1:
		goto aK
	case 2:
		cY = o
		aP = H
		goto v
	case 3:
		goto aL
	case 4:
		cW = o
		aN = H
		goto w
	case 5:
		goto aM
	case 6:
		cU = o
		aL = H
		goto x
	case 7:
		goto aN
	}
aO:
	c1 = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	ny = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	c2 = c1 + (ny|aQ)<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 != -1 {
		goto aQ
	}
	c4 = 0
aR:
	goto aF
y:
	nx = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	aQ = cZ*33 + nx
	goto aO
v:
	nw = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	cZ = cY*33 + nw
	c0 = aP + 1
	goto y
z:
	nv = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	cY = cX*33 + nv
	aP = aO + 1
	goto v
w:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	cX = cW*33 + nu
	aO = aN + 1
	goto z
A:
	nt = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	cW = cV*33 + nt
	aN = aM + 1
	goto w
x:
	ns = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	cV = cU*33 + ns
	aM = aL + 1
	goto A
aN:
	nr = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	cU = o*33 + nr
	aL = aJ - Z + 1
	goto x
aK:
	cZ = o
	c0 = H
	goto y
aL:
	cX = o
	aO = H
	goto z
aM:
	cV = o
	aM = H
	goto A
aQ:
	ah = c1 + c3
	nz = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if nz != aQ|-2147483648 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if aR == 0 {
		goto d
	}
	nA = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if nA != aK {
		goto d
	}
	m.StepsLeft = b - 1
	nB = Fn7207(m, aR+16, aJ, aK)
	a = m.M
	b = m.StepsLeft
	if nB == 0 {
		c4 = ah
		goto aR
	}
d:
	c2 = ah + 12
	goto aP
aG:
	c9 = 6
	goto aH
aS:
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[77]))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+312))
	dq = 2
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	m.StepsLeft = b - 1
	J = Fn222(m, do+32, n2, dq, base.B2i32(n3 != dq), dp, dp)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, _consts[77]))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+336))
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = ds
	n5 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if n5&64 != 0 {
		goto aT
	}
	dt = 262
aU:
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = dt
	n6 = *(*int32)(unsafe.Add(a, uint32(dr)+316))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n6
	m.StepsLeft = b - 1
	u = Fn5420(m, 80)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 240518168576
	*(*int64)(unsafe.Add(a, uint32(u))) = 644245094401
	base.MemoryCopy(m, u+16, int32(8421613), int32(56))
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+72)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = u
	n8 = *(*int32)(unsafe.Add(a, _consts[77]))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+108))
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = n9
	du = *(*int32)(unsafe.Add(a, _consts[68]))
	a3 = 8492385
	a4 = 11
	q = 5381
	h = a2
	ab = a2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = a4 + ab
	if uint32(dv) < 8 {
		goto aW
	}
	z = 33
	oa = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))))
	ob = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))))
	oc = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[104]))))
	od = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[105]))))
	oe = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[106]))))
	of = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))))
	og = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))))
	oh = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[109]))))
	q = (((((((q*z+oa)*z+ob)*z+oc)*z+od)*z+oe)*z+of)*z+og)*z + oh
	h = h + 8
	ab = ab + -8
	goto aV
aJ:
	I = aT - aa
	switch dc {
	default:
		a0 = p
	case 1:
		goto aX
	case 2:
		dh = p
		aZ = I
		goto B
	case 3:
		goto aY
	case 4:
		df = p
		aX = I
		goto C
	case 5:
		goto aZ
	case 6:
		dd = p
		aV = I
		goto D
	case 7:
		goto a0
	}
a1:
	dk = *(*int32)(unsafe.Add(a, uint32(da)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dl = dk + (nX|a0)<<2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm != -1 {
		goto a3
	}
	dn = 0
a4:
	goto aS
E:
	nW = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	a0 = di*33 + nW
	goto a1
B:
	nV = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	di = dh*33 + nV
	dj = aZ + 1
	goto E
F:
	nU = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	dh = dg*33 + nU
	aZ = aY + 1
	goto B
C:
	nT = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	dg = df*33 + nT
	aY = aX + 1
	goto F
G:
	nS = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	df = de*33 + nS
	aX = aW + 1
	goto C
D:
	nR = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	de = dd*33 + nR
	aW = aV + 1
	goto G
a0:
	nQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
	dd = p*33 + nQ
	aV = aT - aa + 1
	goto D
aX:
	di = p
	dj = I
	goto E
aY:
	dg = p
	aY = I
	goto F
aZ:
	de = p
	aW = I
	goto G
a3:
	ai = dk + dm
	nY = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if nY != a0|-2147483648 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if a1 == 0 {
		goto e
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if nZ != aU {
		goto e
	}
	m.StepsLeft = b - 1
	n0 = Fn7207(m, a1+16, aT, aU)
	a = m.M
	b = m.StepsLeft
	if n0 == 0 {
		dn = ai
		goto a4
	}
e:
	dl = ai + 12
	goto a2
aT:
	dt = 6
	goto aU
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = 0
	ot = *(*int32)(unsafe.Add(a, _consts[77]))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+312))
	dJ = 2
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	m.StepsLeft = b - 1
	L = Fn222(m, dH+32, ou, dJ, base.B2i32(ov != dJ), dI, dI)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[77]))
	dK = *(*int32)(unsafe.Add(a, uint32(bc)+336))
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = dK
	ox = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if ox&64 != 0 {
		goto a6
	}
	dL = 262
a7:
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = dL
	oy = *(*int32)(unsafe.Add(a, uint32(bc)+316))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = oy
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = u
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if oz&64 != 0 {
		dM = 6
		goto a8
	}
	oA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = oA + 1
	dM = 262
a8:
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = dM
	oB = *(*int32)(unsafe.Add(a, uint32(bc)+108))
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = oB
	dN = *(*int32)(unsafe.Add(a, _consts[68]))
	bd = 8469996
	be = 13
	dO = 0
	r = 5381
	i = dO
	ac = dO
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = be + ac
	if uint32(dP) < 8 {
		goto ba
	}
	A = 33
	oC = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[110]))))
	oD = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[111]))))
	oE = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[112]))))
	oF = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[113]))))
	oG = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[114]))))
	oH = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[115]))))
	oI = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[116]))))
	oJ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[117]))))
	r = (((((((r*A+oC)*A+oD)*A+oE)*A+oF)*A+oG)*A+oH)*A+oI)*A + oJ
	i = i + 8
	ac = ac + -8
	goto a9
aW:
	K = a3 - ab
	switch dv {
	default:
		ba = q
	case 1:
		goto bb
	case 2:
		dA = q
		a9 = K
		goto H
	case 3:
		goto bc
	case 4:
		dy = q
		a7 = K
		goto I
	case 5:
		goto bd
	case 6:
		dw = q
		a5 = K
		goto J
	case 7:
		goto be
	}
bf:
	dD = *(*int32)(unsafe.Add(a, uint32(du)+16))
	op = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dE = dD + (op|ba)<<2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF != -1 {
		goto bh
	}
	dG = 0
bi:
	goto a5
K:
	oo = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	ba = dB*33 + oo
	goto bf
H:
	on = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	dB = dA*33 + on
	dC = a9 + 1
	goto K
L:
	om = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	dA = dz*33 + om
	a9 = a8 + 1
	goto H
I:
	ol = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	dz = dy*33 + ol
	a8 = a7 + 1
	goto L
M:
	ok = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	dy = dx*33 + ok
	a7 = a6 + 1
	goto I
J:
	oj = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	dx = dw*33 + oj
	a6 = a5 + 1
	goto M
be:
	oi = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))))
	dw = q*33 + oi
	a5 = a3 - ab + 1
	goto J
bb:
	dB = q
	dC = K
	goto K
bc:
	dz = q
	a8 = K
	goto L
bd:
	dx = q
	a6 = K
	goto M
bh:
	aj = dD + dF
	oq = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if oq != ba|-2147483648 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bb == 0 {
		goto f
	}
	or = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if or != a4 {
		goto f
	}
	m.StepsLeft = b - 1
	os = Fn7207(m, bb+16, a3, a4)
	a = m.M
	b = m.StepsLeft
	if os == 0 {
		dG = aj
		goto bi
	}
f:
	dE = aj + 12
	goto bg
a6:
	dL = 6
	goto a7
bj:
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = 0
	oV = *(*int32)(unsafe.Add(a, _consts[77]))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+304))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	m.StepsLeft = b - 1
	oY = Fn222(m, d1+32, oW, d2, base.B2i32(oX != 2), 1, d2)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[68]))
	bm = 8392334
	bn = 15
	d4 = 0
	s = 5381
	j = d4
	ad = d4
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = bn + ad
	if uint32(d5) < 8 {
		goto bl
	}
	B = 33
	o0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))))
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[119]))))
	o2 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))))
	o3 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[121]))))
	o4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))))
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))))
	o6 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))))
	o7 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[125]))))
	s = (((((((s*B+o0)*B+o1)*B+o2)*B+o3)*B+o4)*B+o5)*B+o6)*B + o7
	j = j + 8
	ad = ad + -8
	goto bk
ba:
	N = bd - ac
	switch dP {
	default:
		bk = r
	case 1:
		goto bm
	case 2:
		dU = r
		bj = N
		goto N
	case 3:
		goto bn
	case 4:
		dS = r
		bh = N
		goto O
	case 5:
		goto bo
	case 6:
		dQ = r
		bf = N
		goto P
	case 7:
		goto bp
	}
bq:
	dX = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dY = dX + (oR|bk)<<2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ != -1 {
		goto bs
	}
	d0 = 0
bt:
	goto bj
Q:
	oQ = int32(*(*int8)(unsafe.Add(a, uint32(dW))))
	bk = dV*33 + oQ
	goto bq
N:
	oP = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	dV = dU*33 + oP
	dW = bj + 1
	goto Q
R:
	oO = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	dU = dT*33 + oO
	bj = bi + 1
	goto N
O:
	oN = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	dT = dS*33 + oN
	bi = bh + 1
	goto R
S:
	oM = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dS = dR*33 + oM
	bh = bg + 1
	goto O
P:
	oL = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	dR = dQ*33 + oL
	bg = bf + 1
	goto S
bp:
	oK = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[110]))))
	dQ = r*33 + oK
	bf = bd - ac + 1
	goto P
bm:
	dV = r
	dW = N
	goto Q
bn:
	dT = r
	bi = N
	goto R
bo:
	dR = r
	bg = N
	goto S
bs:
	ak = dX + dZ
	oS = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if oS != bk|-2147483648 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bl == 0 {
		goto g
	}
	oT = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if oT != be {
		goto g
	}
	m.StepsLeft = b - 1
	oU = Fn7207(m, bl+16, bd, be)
	a = m.M
	b = m.StepsLeft
	if oU == 0 {
		d0 = ak
		goto bt
	}
g:
	dY = ak + 12
	goto br
bu:
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = 0
	pj = *(*int32)(unsafe.Add(a, _consts[77]))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+304))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	m.StepsLeft = b - 1
	pm = Fn222(m, eh+32, pk, ei, base.B2i32(pl != 2), 1, ei)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, _consts[68]))
	bv = 8398355
	bw = 18
	ek = 0
	t = 5381
	k = ek
	ae = ek
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = bw + ae
	if uint32(el) < 8 {
		goto bw
	}
	C = 33
	po = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))))
	pp = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[127]))))
	pq = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[128]))))
	pr = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))))
	ps = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[130]))))
	pt = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))))
	pu = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))))
	pv = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[133]))))
	t = (((((((t*C+po)*C+pp)*C+pq)*C+pr)*C+ps)*C+pt)*C+pu)*C + pv
	k = k + 8
	ae = ae + -8
	goto bv
bl:
	O = bm - ad
	switch d5 {
	default:
		bt = s
	case 1:
		goto bx
	case 2:
		ea = s
		bs = O
		goto T
	case 3:
		goto by
	case 4:
		d8 = s
		bq = O
		goto U
	case 5:
		goto bz
	case 6:
		d6 = s
		bo = O
		goto V
	case 7:
		goto bA
	}
bB:
	ed = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	pf = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	ee = ed + (pf|bt)<<2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	if ef != -1 {
		goto bD
	}
	eg = 0
bE:
	goto bu
W:
	pe = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	bt = eb*33 + pe
	goto bB
T:
	pd = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	eb = ea*33 + pd
	ec = bs + 1
	goto W
X:
	pc = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	ea = d9*33 + pc
	bs = br + 1
	goto T
U:
	pb = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	d9 = d8*33 + pb
	br = bq + 1
	goto X
Y:
	pa = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	d8 = d7*33 + pa
	bq = bp + 1
	goto U
V:
	o9 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	d7 = d6*33 + o9
	bp = bo + 1
	goto Y
bA:
	o8 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))))
	d6 = s*33 + o8
	bo = bm - ad + 1
	goto V
bx:
	eb = s
	ec = O
	goto W
by:
	d9 = s
	br = O
	goto X
bz:
	d7 = s
	bp = O
	goto Y
bD:
	al = ed + ef
	pg = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if pg != bt|-2147483648 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bu == 0 {
		goto h
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if ph != bn {
		goto h
	}
	m.StepsLeft = b - 1
	pi = Fn7207(m, bu+16, bm, bn)
	a = m.M
	b = m.StepsLeft
	if pi == 0 {
		eg = al
		goto bE
	}
h:
	ee = al + 12
	goto bC
bF:
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = 0
	pH = *(*int32)(unsafe.Add(a, _consts[77]))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+312))
	ez = 2
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	m.StepsLeft = b - 1
	Q = Fn222(m, ex+32, pI, ez, base.B2i32(pJ != ez), ey, ey)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, _consts[77]))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+348))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = eB
	pL = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if pL&64 != 0 {
		goto bG
	}
	eC = 262
bH:
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = eC
	pM = *(*int32)(unsafe.Add(a, uint32(eA)+316))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = pM
	m.StepsLeft = b - 1
	D = Fn5420(m, 56)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(D))) = 644245094401
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+48)) = uint8(bE)
	qs = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = qs
	qt = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = qt
	qu = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = qu
	qv = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = qv
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = 262
	eD = *(*int32)(unsafe.Add(a, _consts[77]))
	pO = *(*int32)(unsafe.Add(a, uint32(eD)+108))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(eD)+312))
	pQ = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	m.StepsLeft = b - 1
	R = Fn222(m, bN+24, pP, 2, base.B2i32(pQ&-256 != 2147483392), bE, bE)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, _consts[77]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+340))
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = eF
	pS = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if pS&64 != 0 {
		goto bI
	}
	eG = 262
bJ:
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = eG
	pT = *(*int32)(unsafe.Add(a, uint32(eE)+316))
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = pT
	m.StepsLeft = b - 1
	c = Fn5420(m, 56)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	base.MemoryCopy(m, c+16, int32(8504326), int32(33))
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = c
	eH = *(*int32)(unsafe.Add(a, _consts[77]))
	pV = *(*int32)(unsafe.Add(a, uint32(eH)+108))
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(eH)+312))
	pX = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	m.StepsLeft = b - 1
	S = Fn222(m, bO+24, pW, 2, base.B2i32(pX&-256 != 2147483392), bF, bF)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[77]))
	eI = *(*int32)(unsafe.Add(a, uint32(an)+340))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = eI
	pZ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if pZ&64 != 0 {
		goto bK
	}
	eJ = 262
bL:
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = eJ
	p0 = *(*int32)(unsafe.Add(a, uint32(an)+316))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = p0
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = c
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p1&64 != 0 {
		eK = bI
		goto bM
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p2 + 1
	eK = 262
bM:
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = eK
	p3 = *(*int32)(unsafe.Add(a, uint32(an)+108))
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(an)+312))
	p5 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	eL = 0
	m.StepsLeft = b - 1
	T = Fn222(m, bP+24, p4, 2, base.B2i32(p5&-256 != 2147483392), eL, eL)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[77]))
	eM = *(*int32)(unsafe.Add(a, uint32(ao)+340))
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = eM
	eN = 6
	p7 = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if p7&64 != 0 {
		goto bN
	}
	eO = 262
bO:
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = eO
	p8 = *(*int32)(unsafe.Add(a, uint32(ao)+316))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = p8
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = c
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p9&64 != 0 {
		eP = 6
		goto bP
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = qa + 1
	eP = 262
bP:
	*(*int32)(unsafe.Add(a, uint32(T)+72)) = eP
	qb = *(*int32)(unsafe.Add(a, uint32(ao)+108))
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(ao)+312))
	qd = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	eQ = 0
	m.StepsLeft = b - 1
	U = Fn222(m, bQ+24, qc, 2, base.B2i32(qd&-256 != 2147483392), eQ, eQ)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[77]))
	eR = *(*int32)(unsafe.Add(a, uint32(ap)+340))
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = eR
	qf = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if qf&64 != 0 {
		goto bQ
	}
	eS = 262
bR:
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = eS
	qg = *(*int32)(unsafe.Add(a, uint32(ap)+316))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = qg
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = c
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if qh&64 != 0 {
		eT = eN
		goto bS
	}
	qi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = qi + 1
	eT = 262
bS:
	*(*int32)(unsafe.Add(a, uint32(U)+72)) = eT
	qj = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = qj
	qk = *(*int32)(unsafe.Add(a, uint32(ap)+312))
	ql = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	eU = 0
	m.StepsLeft = b - 1
	V = Fn222(m, bS+24, qk, 2, base.B2i32(ql&-256 != 2147483392), eU, eU)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[77]))
	eV = *(*int32)(unsafe.Add(a, uint32(bG)+340))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = eV
	eW = 6
	qn = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	if qn&64 != 0 {
		goto bT
	}
	eX = 262
bU:
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = eX
	qo = *(*int32)(unsafe.Add(a, uint32(bG)+316))
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = qo
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = c
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if qp&64 != 0 {
		eY = eW
		goto bV
	}
	qq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = qq + 1
	eY = 262
bV:
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = eY
	qr = *(*int32)(unsafe.Add(a, uint32(bG)+108))
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = qr
	m.StepsLeft = b
	return
bw:
	P = bv - ae
	switch el {
	default:
		bC = t
	case 1:
		goto bW
	case 2:
		eq = t
		bB = P
		goto Z
	case 3:
		goto bX
	case 4:
		eo = t
		bz = P
		goto aa
	case 5:
		goto bY
	case 6:
		em = t
		bx = P
		goto ab
	case 7:
		goto bZ
	}
b0:
	et = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	eu = et + (pD|bC)<<2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev != -1 {
		goto b2
	}
	ew = 0
b3:
	goto bF
ac:
	pC = int32(*(*int8)(unsafe.Add(a, uint32(es))))
	bC = er*33 + pC
	goto b0
Z:
	pB = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	er = eq*33 + pB
	es = bB + 1
	goto ac
ad:
	pA = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	eq = ep*33 + pA
	bB = bA + 1
	goto Z
aa:
	pz = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	ep = eo*33 + pz
	bA = bz + 1
	goto ad
ae:
	py = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	eo = en*33 + py
	bz = by + 1
	goto aa
ab:
	px = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	en = em*33 + px
	by = bx + 1
	goto ae
bZ:
	pw = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))))
	em = t*33 + pw
	bx = bv - ae + 1
	goto ab
bW:
	er = t
	es = P
	goto ac
bX:
	ep = t
	bA = P
	goto ad
bY:
	en = t
	by = P
	goto ae
b2:
	am = et + ev
	pE = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if pE != bC|-2147483648 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bD == 0 {
		goto i
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if pF != bw {
		goto i
	}
	m.StepsLeft = b - 1
	pG = Fn7207(m, bD+16, bv, bw)
	a = m.M
	b = m.StepsLeft
	if pG == 0 {
		ew = am
		goto b3
	}
i:
	eu = am + 12
	goto b1
bG:
	eC = 6
	goto bH
bI:
	eG = 6
	goto bJ
bK:
	eJ = 6
	goto bL
bN:
	eO = eN
	goto bO
bQ:
	eS = 6
	goto bR
bT:
	eX = eW
	goto bU
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, cM, b, bb, bc, bd, j, w, E, e, f, i, g, h, s, n int32
	var be, aq, bf, bg, cN, cO, cP, cQ, bh, cR, cS, cT, cU, bi, bj, bk int32
	var bl, bm, cV, cW, ar, as, cX, bn, at, bo, W, X, cY, bp, cZ, c0 int32
	var bq, au, br, av, bs, c1, c2, bt, c3, c4, c5, c6, c7, bu, c8, c9 int32
	var da, bv, db, dc, bw, aw, dd, bx, de, df, by, H, I, J, dg, bz int32
	var dh, di, dj, dk, dl, bA, bB, dm, dn, ax, ay, do, bC, az, bD, Y int32
	var Z, dp, bE, dq, dr, bF, aA, bG, aB, bH, ds, dt, du, dv, dw, dx int32
	var bI, o, k, dy, bJ, bK, dz, K, y, P, dA, bL, bM, Q, aC, dB int32
	var bN, bO, aD, bP, aa, ab, dC, bQ, dD, dE, bR, aE, bS, aF, aG, bT int32
	var dF, dG, R, dH, ac, ad, bU, dI, L, dJ, S, dK, dL, T, aH, aI int32
	var dM, bV, bW, aJ, bX, ae, af, dN, bY, dO, dP, bZ, aK, b0, aL, aM int32
	var b1, dQ, dR, aN, dS, dT, aO, b2, b3, dU, b4, b5, dV, N, dW, aP int32
	var dX, dY, U, b6, aQ, dZ, b7, b8, aR, b9, ag, ah, d0, ca, d1, d2 int32
	var cb, aS, cc, aT, aU, cd, d3, ce, d4, ai, aV, C, D, cf, d5, cg int32
	var d6, d7, aj, d8, d9, z, F, G, ch, ea, eb, ec, ed, ee, ef, eg int32
	var ci, cj, ck, eh, ei, aW, aX, ej, cl, aY, cm, ak, al, ek, cn, el int32
	var em, co, aZ, cp, a0, cq, en, eo, ep, eq, er, es, cr, et, eu, cs int32
	var ev, ew, ex, ct, cu, p, q, V, l, r, d, t, u, v, a1, cv int32
	var ey, x, cw, ez, A, eA, eB, eC, eD, eE, eF, eG, eH, am, cx, eI int32
	var a2, eJ, cy, a3, eK, cz, cA, a4, cB, an, ao, eL, cC, eM, eN, cD int32
	var a5, cE, a6, cF, a7, eO, eP, O, eQ, eR, cG, eS, cH, eT, eU, eV int32
	var a8, eW, eX, eY, eZ, e0, e1, cI, cJ, a9, cK, cL, e2, ba, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, ap int32
	var fe int64
	_, _, _, _, _, _ = cV, dm, dy, eh, et, ev
	B = 0
	cM = m.G0
	b = cM - 320
	m.G0 = b
	bb = l0 + 40
	bc = l0 + 84
	bd = -1
	j = B
	w = B
	E = B
	e = B
	f = B
	i = B
	g = B
	h = B
	s = B
	n = B
	be = B
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bd != 1 {
		goto Q
	}
	p = w
	q = j
	V = E
	l = e
	r = f
	d = i
	t = g
	u = h
	v = s
	a1 = n
	cv = be
R:
	if cv != 0 {
		goto S
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, _consts[138])) = ey
	x = a1 & 1
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
		*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
		cw = 1
		ez = V & cw
		*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(ez)
		*(*int64)(unsafe.Add(a, _consts[139])) = 0
		*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(cw)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	A = V & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	m.StepsLeft = c - 1
	Fn3071(m, d, l1, base.B2i32(q == 2))
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if eB == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn3075(m, d, l1)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn3066(m, d)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if eE&83 != 16 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn3088(m, d)
	a = m.M
	c = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn3087(m, d)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eH | 8
	*(*int32)(unsafe.Add(a, _consts[141])) = l
	*(*int32)(unsafe.Add(a, _consts[142])) = r
	if A != 0 {
		O = d
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+176))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	eI = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = c - 1
	a2 = m.T0[eI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, p, l1, cx, am)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if a2 == 0 {
		a7 = d
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	cy = *(*int32)(unsafe.Add(a, _consts[144]))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(a3+(eK|cz)<<2)))
	if cA == -1 {
		goto p
	}
	a4 = a3 + cA
	cB = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if cB == l2 {
		a6 = a4
		goto q
	}
	an = a4
	ao = cB
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if eL != cz {
		goto f
	}
	if ao == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cC != eM {
		goto f
	}
	m.StepsLeft = c - 1
	eN = Fn7207(m, ao+16, l2+16, cC)
	a = m.M
	c = m.StepsLeft
	if eN == 0 {
		a6 = an
		goto q
	}
f:
	cD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if cD == -1 {
		goto p
	}
	a5 = a3 + cD
	cE = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if cE != l2 {
		an = a5
		ao = cE
		goto W
	}
	a6 = a5
q:
	cF = a6
X:
	*(*int32)(unsafe.Add(a, uint32(cF))) = a2
	a7 = a2
V:
	if am == 0 {
		O = a7
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn5251(m, am)
	a = m.M
	c = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn5411(m, am)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	O = a7
o:
	if x != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn5349(m)
	a = m.M
	c = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn5350(m)
	a = m.M
	c = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+4)))
	if eS&32 == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	eT = *(*int32)(unsafe.Add(a, _consts[145]))
	if uint32(eT) <= uint32(int32(uint32(cH+-1)>>2)) {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(eU+cH))) = O
r:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(A)
	m.StepsLeft = c - 1
	Fn3105(m, O, l2)
	a = m.M
	c = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ap = O
g:
	m.G0 = b + 320
	m.StepsLeft = c
	return ap
b:
	ap = 0
	goto g
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto Z
a:
	e1 = int32(m.ExcTag)
	fe = int64(m.ExcVals[0])
	m.ExcPending = 0
	if e1 == 0 {
		goto ab
	}
	m.ExcPending = 1
ac:
	m.StepsLeft = c
	return 0
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq&8 == 0 {
		goto ad
	}
	if l3 == 0 {
		goto ae
	}
	bf = *(*int32)(unsafe.Add(a, _consts[147]))
	if aq&1024 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	bg = 1
	cN = n & bg
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cN)
	cO = E & bg
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(cO)
	m.StepsLeft = c - 1
	cP = Fn5244(m, bf, l3, l2)
	a = m.M
	c = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	bu = 1
	c8 = n & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(c8)
	c9 = E & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(c9)
	m.StepsLeft = c - 1
	Fn3105(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ap = l0
	goto g
ad:
	bv = aq & 128
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if db != 2 {
		bw = bv
		goto ag
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = dc & bv
ag:
	aw = 1
	if bw != 0 {
		goto ah
	}
	o = 0
	k = aw
u:
	dy = 344
	bJ = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	K = bK
	y = s
	P = 2
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if K == bK+dz*24 {
		goto aj
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if dA == 0 {
		ac = y
		ad = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	bL = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	Q = *(*int32)(unsafe.Add(a, uint32(K)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aC+(dB|bN)<<2)))
	if bO == -1 {
		goto v
	}
	aD = aC + bO
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bP == Q {
		aF = aD
		goto w
	}
	aa = aD
	ab = bP
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if dC != bN {
		goto h
	}
	if ab == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bQ != dD {
		goto h
	}
	m.StepsLeft = c - 1
	dE = Fn7207(m, ab+16, Q+16, bQ)
	a = m.M
	c = m.StepsLeft
	if dE == 0 {
		aF = aa
		goto w
	}
h:
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bR == -1 {
		goto v
	}
	aE = aC + bR
	bS = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bS != Q {
		aa = aE
		ab = bS
		goto ak
	}
	aF = aE
w:
	aG = aF
al:
	if aG == 0 {
		ac = y
		ad = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(bL)
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	dF = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	m.StepsLeft = c - 1
	R = Fn3077(m, bT, dF, bM, dG, l0, 0, 14)
	a = m.M
	c = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	switch R + -1 {
	case 0:
		goto am
	case 1:
		ac = R
		ad = P
		goto e
	default:
	}
	ai = R
	aV = R
x:
	*(*int32)(unsafe.Add(a, _consts[142])) = bJ
	if ai == -1 {
		goto b
	}
	C = ai
	D = aV
an:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cf&128 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	d5 = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(d5)
	m.StepsLeft = c - 1
	cg = Fn3091(m, l0)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	z = cg
	F = g
	G = cg
y:
	if l3 == 0 {
		goto ap
	}
	ch = *(*int32)(unsafe.Add(a, _consts[147]))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if ea&4 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	eb = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(eb)
	m.StepsLeft = c - 1
	ec = Fn5244(m, ch, l3, l2)
	a = m.M
	c = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
A:
	cr = 0
	et = 344
	eu = *(*int32)(unsafe.Add(a, _consts[142]))
	if k != 0 {
		goto ar
	}
	cs = z
as:
	*(*int32)(unsafe.Add(a, _consts[142])) = cs
	ev = 256
	ew = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = b + 16
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	ct = b + 16
	cu = b + 12
	if cu == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	p = o
	q = C
	V = k
	l = ew
	r = eu
	d = z
	t = F
	u = G
	v = D
	a1 = ex
	cv = cr
	goto R
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	bt = 1
	c3 = n & bt
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(c3)
	c4 = E & bt
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0
	m.StepsLeft = c - 1
	c6 = Fn5225(m, c5, l2, b+184)
	a = m.M
	c = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto b
	}
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	bi = 1
	bj = n & bi
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(bj)
	bk = E & bi
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, _consts[147]))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm != 0 {
		ar = bm
		goto au
	}
	m.StepsLeft = c - 1
	cV = Fn5285(m, l2)
	a = m.M
	c = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ar = cW
au:
	as = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(as+(cX|ar)<<2)))
	if bn == -1 {
		goto B
	}
	at = as + bn
	bo = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bo == l2 {
		av = at
		goto C
	}
	W = at
	X = bo
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cY != ar {
		goto i
	}
	if X == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bp != cZ {
		goto i
	}
	m.StepsLeft = c - 1
	c0 = Fn7207(m, X+16, l2+16, bp)
	a = m.M
	c = m.StepsLeft
	if c0 == 0 {
		av = W
		goto C
	}
i:
	bq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bq == -1 {
		goto B
	}
	au = as + bq
	br = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if br != l2 {
		W = au
		X = br
		goto av
	}
	av = au
C:
	bs = av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(bk)
	c1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = c - 1
	Fn3439(m, 64, c1)
	a = m.M
	c = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	bh = 1
	cR = n & bh
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cR)
	cS = E & bh
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(cS)
	m.StepsLeft = c - 1
	cT = Fn5225(m, bf, l2, b+200)
	a = m.M
	c = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		goto t
	}
	goto s
B:
	bs = 0
	goto aw
ah:
	dd = 0
	bx = *(*int32)(unsafe.Add(a, _consts[148]))
	if bx == dd {
		bI = aw
		goto ax
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[143]))
	if df == de {
		o = l0
		k = aw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	by = 1
	H = n & by
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(H)
	I = E & by
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(I)
	m.StepsLeft = c - 1
	J = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	c = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if J != 0 {
		goto ay
	}
	bI = 0
ax:
	o = l0
	k = bI
	goto u
ay:
	if l3 == 0 {
		goto az
	}
	bz = *(*int32)(unsafe.Add(a, _consts[147]))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if dh&4 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(I)
	m.StepsLeft = c - 1
	di = Fn5244(m, bz, l3, l2)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
E:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(I)
	m.StepsLeft = c - 1
	Fn3105(m, J, l2)
	a = m.M
	c = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ap = J
	goto g
az:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(I)
	du = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = J
	m.StepsLeft = c - 1
	dv = Fn5225(m, du, l2, b+216)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto b
	}
	goto E
D:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(I)
	bA = *(*int32)(unsafe.Add(a, _consts[147]))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB != 0 {
		ax = bB
		goto aB
	}
	m.StepsLeft = c - 1
	dm = Fn5285(m, l2)
	a = m.M
	c = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = dn
aB:
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	do = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ay+(do|ax)<<2)))
	if bC == -1 {
		goto F
	}
	az = ay + bC
	bD = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bD == l2 {
		aB = az
		goto G
	}
	Y = az
	Z = bD
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if dp != ax {
		goto j
	}
	if Z == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bE != dq {
		goto j
	}
	m.StepsLeft = c - 1
	dr = Fn7207(m, Z+16, l2+16, bE)
	a = m.M
	c = m.StepsLeft
	if dr == 0 {
		aB = Y
		goto G
	}
j:
	bF = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bF == -1 {
		goto F
	}
	aA = ay + bF
	bG = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if bG != l2 {
		Y = aA
		Z = bG
		goto aC
	}
	aB = aA
G:
	bH = aB
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(I)
	ds = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = c - 1
	Fn3439(m, 64, ds)
	a = m.M
	c = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(I)
	m.StepsLeft = c - 1
	dk = Fn5225(m, bz, l2, b+232)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 0 {
		goto E
	}
	goto D
F:
	bH = 0
	goto aD
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	L = bU
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if L == bU+dI*24 {
		goto aF
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if dJ == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(L)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if dK&4 != 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if dL&33554431 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(L)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	aH = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(aI+(dM|bV)<<2)))
	if bW == -1 {
		goto H
	}
	aJ = aI + bW
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bX == T {
		aL = aJ
		goto I
	}
	ae = aJ
	af = bX
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if dN != bV {
		goto k
	}
	if af == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bY != dO {
		goto k
	}
	m.StepsLeft = c - 1
	dP = Fn7207(m, af+16, T+16, bY)
	a = m.M
	c = m.StepsLeft
	if dP == 0 {
		aL = ae
		goto I
	}
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if bZ == -1 {
		goto H
	}
	aK = aI + bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if b0 != T {
		ae = aK
		af = b0
		goto aG
	}
	aL = aK
I:
	aM = aL
aH:
	if aM == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b1)+28))
	if dQ&33554431 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aH)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if dR&2 == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if aN == 0 {
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if dS != 0 {
		goto aI
	}
	aO = 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aH)
	b2 = 0
	m.StepsLeft = c - 1
	b3 = Fn3080(m, S, b1, aO, b2, b2)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if b3 != 2 {
		ai = b3
		aV = y
		goto x
	}
c:
	L = L + 24
	goto aE
e:
	K = K + 24
	y = ac
	P = ad
	goto ai
v:
	aG = 0
	goto al
am:
	ac = R
	ad = 1
	goto e
aF:
	b4 = l0 + 128
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	N = b5
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if N != b5+dV*24 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = bJ
	C = P
	D = y
	goto an
H:
	aM = 0
	goto aH
l:
	aO = 0
	goto J
aI:
	dT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if dT != 0 {
		goto l
	}
	aO = 2
	goto J
aK:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if dW == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+12)))
	if dX&4 != 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if dY&33554431 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	b6 = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(b6)
	aQ = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ+(dZ|b7)<<2)))
	if b8 == -1 {
		goto K
	}
	aR = aQ + b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if b9 == U {
		aT = aR
		goto L
	}
	ag = aR
	ah = b9
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if d0 != b7 {
		goto m
	}
	if ah == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ca != d1 {
		goto m
	}
	m.StepsLeft = c - 1
	d2 = Fn7207(m, ah+16, U+16, ca)
	a = m.M
	c = m.StepsLeft
	if d2 == 0 {
		aT = ag
		goto L
	}
m:
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cb == -1 {
		goto K
	}
	aS = aQ + cb
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if cc != U {
		ag = aS
		ah = cc
		goto aL
	}
	aT = aS
L:
	aU = aT
aM:
	if aU == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	if d3&33554431 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(b6)
	m.StepsLeft = c - 1
	ce = Fn3085(m, aP, cd)
	a = m.M
	c = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if ce != 2 {
		ai = ce
		aV = y
		goto x
	}
d:
	N = N + 24
	goto aJ
K:
	aU = 0
	goto aM
ao:
	if cf&134217728 == 0 {
		z = l0
		F = g
		G = h
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	d7 = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(d7)
	m.StepsLeft = c - 1
	aj = Fn3091(m, l0)
	a = m.M
	c = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = d9 & -134217729
	z = aj
	F = aj
	G = h
	goto y
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	ep = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = z
	m.StepsLeft = c - 1
	er = Fn5225(m, eq, l2, b+248)
	a = m.M
	c = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto b
	}
	goto A
z:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	ci = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, _consts[147]))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ck != 0 {
		aW = ck
		goto aN
	}
	m.StepsLeft = c - 1
	eh = Fn5285(m, l2)
	a = m.M
	c = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aW = ei
aN:
	aX = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aX+(ej|aW)<<2)))
	if cl == -1 {
		goto M
	}
	aY = aX + cl
	cm = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if cm == l2 {
		a0 = aY
		goto N
	}
	ak = aY
	al = cm
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ek != aW {
		goto n
	}
	if al == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	el = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cn != el {
		goto n
	}
	m.StepsLeft = c - 1
	em = Fn7207(m, al+16, l2+16, cn)
	a = m.M
	c = m.StepsLeft
	if em == 0 {
		a0 = ak
		goto N
	}
n:
	co = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if co == -1 {
		goto M
	}
	aZ = aX + co
	cp = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if cp != l2 {
		ak = aZ
		al = cp
		goto aO
	}
	a0 = aZ
N:
	cq = a0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(ci)
	en = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.StepsLeft = c - 1
	Fn3439(m, 64, en)
	a = m.M
	c = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(k)
	ee = n & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(ee)
	m.StepsLeft = c - 1
	ef = Fn5225(m, ch, l2, b+264)
	a = m.M
	c = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != 0 {
		goto A
	}
	goto z
M:
	cq = 0
	goto aP
ar:
	cs = cr
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[141])) = l
	a8 = a1 & 1
	if a8 != 0 {
		goto aQ
	}
	eW = 0
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(a8)
	eX = V & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(eX)
	m.StepsLeft = c - 1
	Fn5350(m)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(a8)
	eZ = V & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(eZ)
	m.StepsLeft = c - 1
	Fn5330(m, 8515375, 3981)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto aa
p:
	cF = 0
	goto X
ab:
	cI = int32(fe)
	m.G0 = b
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = b + 12
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cL == 0 {
		goto O
	}
	if cK == 0 {
		goto O
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if e2 == cK {
		goto aR
	}
	ba = 0
aS:
	if ba != 0 {
		e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+319)))
		e4 = *(*int32)(unsafe.Add(a, uint32(b)+312))
		e5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
		e6 = *(*int32)(unsafe.Add(a, uint32(b)+304))
		e7 = *(*int32)(unsafe.Add(a, uint32(b)+300))
		e8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+288))
		fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+287)))
		fc = *(*int32)(unsafe.Add(a, uint32(b)+280))
		bd = ba
		j = e6
		w = e4
		E = e3
		e = fc
		f = fa
		i = e9
		g = e8
		h = e7
		s = e5
		n = fb
		be = cJ
		goto P
	}
	m.StepsLeft = c - 1
	Fn6904(m, a9, cJ)
	a = m.M
	c = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	ba = cL
	goto aS
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gk, c, gl, gm, aw, ae, bV, gn, bW, bX, a4, a5, gp, gq, bY, k int32
	var bZ, b0, ax, a6, gr, ay, gs, gt, gu, gv, b1, a7, gw, b2, az, a8 int32
	var gx, b3, a9, ba, bb, b4, b5, b6, b7, b8, bc, b9, g, gy, gz, gA int32
	var gB, gC, gD, ca, bd, cb, gE, gF, cc, cd, aA, gG, ce, cf, A, cg int32
	var gH, gI, ch, ci, gJ, gK, gL, cj, gM, ck, cl, gN, gO, cm, B, cn int32
	var gP, gQ, co, gR, gS, gT, cp, af, gU, gV, gW, gX, cq, be, cr, cs int32
	var ct, cu, gY, gZ, cv, C, cw, g0, g1, cx, g2, g3, g4, g5, g6, g7 int32
	var g8, cy, cz, cA, bf, r, D, E, l, F, j, aB, ag, bg, cB, cC int32
	var g9, ha, cD, hb, hc, cE, bh, s, bi, cF, hd, he, hf, hg, hh, hi int32
	var ah, hj, e, bj, cG, n, hk, hl, cH, hm, hn, cI, bk, t, bl, cJ int32
	var ho, hp, hq, hr, hs, ht, aC, hu, bm, h, hv, i, G, cK, hw, cL int32
	var cM, cN, hx, hy, bn, cO, hz, cP, cQ, cR, hA, hB, bo, cS, hC, cT int32
	var cU, cV, hD, hE, bp, cW, hF, cX, cY, cZ, hG, hH, hI, c0, hJ, f int32
	var hK, hL, ai, hM, c1, hN, c2, hO, c3, c4, hP, hQ, c5, c6, c7, hR int32
	var hS, c8, H, c9, hT, hU, da, hV, hW, hX, aD, hY, aj, db, hZ, dc int32
	var bq, dd, h0, h1, h2, br, de, h3, h4, df, dg, aE, h5, h6, dh, di int32
	var I, dj, h7, h8, dk, dl, h9, ia, ib, dm, ic, dn, do, id, ie, dp int32
	var J, dq, ig, ih, dr, ii, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var K, it, iu, ds, dt, du, iv, iw, bs, aF, ix, dv, iy, iz, iA, dw int32
	var dx, dy, iB, iC, bt, aG, iD, dz, iE, iF, iG, dA, dB, dC, iH, iI int32
	var bu, aH, iJ, dD, iK, iL, iM, iN, dE, dF, dG, dH, iO, iP, dI, L int32
	var dJ, iQ, iR, dK, iS, iT, iU, iV, iW, iX, d, iY, iZ, aI, i0, N int32
	var dL, i1, dM, bv, dN, i2, dO, i3, dP, i4, dQ, dR, i5, i6, dS, dT int32
	var aJ, i7, i8, dU, dV, O, dW, i9, ja, dX, dY, jb, jc, jd, dZ, je int32
	var d0, d1, jf, jg, d2, P, d3, jh, ji, d4, jj, jk, jl, Q, bw, bx int32
	var jm, jn, R, by, jo, ak, jp, d5, jq, d6, jr, d7, d8, js, jt, d9 int32
	var ea, aK, ju, jv, eb, ec, S, ed, jw, jx, ee, ef, jy, jz, jA, jB int32
	var eg, jC, eh, ei, ej, jD, jE, ek, T, el, jF, jG, em, jH, jI, jJ int32
	var o, aL, U, jK, en, jL, eo, jM, ep, eq, jN, er, es, et, jO, jP int32
	var eu, V, ev, jQ, jR, ew, jS, jT, jU, jV, u, ex, aM, jW, jX, jY int32
	var ey, jZ, aN, j0, j1, ez, j2, j3, eA, eB, al, eC, eD, j4, j5, j6 int32
	var am, eE, j7, eF, j8, j9, W, eG, eH, ka, aO, kb, eI, eJ, eK, kc int32
	var kd, ke, eL, kf, kg, kh, ki, eM, eN, eO, kj, eP, an, eQ, kk, kl int32
	var eR, km, kn, ko, kp, aP, bz, eS, eT, eU, eV, kq, kr, eW, X, eX int32
	var ks, kt, eY, ku, kv, kw, kx, ao, ky, kz, eZ, e0, e1, e2, kA, e3 int32
	var ap, e4, kB, kC, e5, kD, kE, kF, kG, bA, bB, aQ, bC, kH, e6, e7 int32
	var e8, kI, kJ, e9, Y, fa, kK, kL, fb, kM, kN, kO, fc, fd, fe, ff int32
	var fg, fh, fi, kP, kQ, fj, Z, fk, kR, kS, fl, kT, kU, kV, kW, v int32
	var fm, kX, kY, p, kZ, bD, bE, fn, k0, fo, aq, k1, fp, aR, aS, aa int32
	var k2, k3, fq, fr, bF, fs, ft, k4, aT, bG, aU, k5, k6, k7, fu, k8 int32
	var fv, fw, k9, la, lb, lc, fx, fy, ld, fz, le, lf, fA, fB, bH, aV int32
	var q, fC, lg, lh, ar, bI, li, fD, fE, bJ, fF, aW, aX, lj, fG, lk int32
	var ll, fH, bK, fI, bL, as, lm, fJ, ln, fK, ab, lo, lp, fL, lq, lr int32
	var aY, aZ, ls, bM, lt, lu, fM, lv, fN, fO, lw, lx, ly, lz, fP, fQ int32
	var lA, fR, lB, lC, fS, fT, lD, fU, lE, a0, fV, bN, fW, w, ac, at int32
	var bO, au, lF, lG, lH, fX, fY, fZ, f0, bP, lI, lJ, f1, f2, bQ, f3 int32
	var f4, lK, bR, a1, a2, lL, lM, lN, lO, f5, f6, lP, f7, lQ, lR, lS int32
	var lT, f8, lU, bS, bT, lV, x, lW, lX, lY, lZ, l4, l5, f9, l6, l7 int32
	var ad, bU, ga, l8, a3, l9, ma, gb, mb, mc, md, me, mf, gc, mg, gd int32
	var ge, gf, mh, gg, av, gh, mi, mj, gi, mk, ml, mm, mn, mo, mp, y int32
	var z, mq, gj, mr, ms, mt int32
	var mu, mv, mw, mx, my int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gn, gE, g6, hw, in, ir, iz, iF, iL, iW, i5, kf, kh, lb, ly, lF
	_, _, _ = lN, md, mo
	gk = m.G0
	c = gk - 48
	m.G0 = c
	m.StepsLeft = b - 1
	gl = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = gl
	aw = *(*int32)(unsafe.Add(a, _consts[149]))
	if aw == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[150]))
	if ae == 0 {
		goto aa
	}
	bV = *(*int32)(unsafe.Add(a, _consts[151]))
	gn = 1224
	*(*int64)(unsafe.Add(a, _consts[150])) = -4294967296
	bW = *(*int32)(unsafe.Add(a, _consts[150]))
	if bW != 0 {
		bY = bW
		goto r
	}
	bX = 11252760
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if a4 != 0 {
		goto ac
	}
	k = 0
ad:
	bZ = *(*int32)(unsafe.Add(a, _consts[151]))
	if bZ != -1 {
		b2 = bZ
		goto s
	}
	b0 = 11252760
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ax != 0 {
		goto af
	}
	az = 0
ag:
	if k == 0 {
		goto t
	}
	if k != ae {
		goto ah
	}
	b9 = 1
ai:
	if b9 == 0 {
		goto u
	}
	if az == bV {
		goto t
	}
u:
	m.StepsLeft = b - 1
	g = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, g)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if gA&64 == 0 {
		goto aj
	}
	ca = k
	bd = 6
	cb = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[77]))
	cc = *(*int32)(unsafe.Add(a, uint32(gF)))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cd + aA
	gG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ce = 24
	cf = cd * ce
	A = gG + cf
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	cg = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cg
	gH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ch = 2
	ci = (cg | gI) << (uint(ch) % 32)
	gJ = *(*int32)(unsafe.Add(a, uint32(gH+ci)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(gK+ci))) = cf
	gL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = gL + aA
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cj
	gM = *(*int32)(unsafe.Add(a, _consts[77]))
	ck = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cl + aA
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	gN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cm = cl * ce
	B = gO + cm
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = gN
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	cn = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cn
	gP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	co = (cn | gQ) << (uint(ch) % 32)
	gR = *(*int32)(unsafe.Add(a, uint32(gP+co)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(gS+co))) = cm
	gT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = gT + aA
	cp = *(*int32)(unsafe.Add(a, _consts[77]))
	af = *(*int32)(unsafe.Add(a, uint32(cp)+308))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if gU&64 != 0 {
		cq = cp
		be = 6
		cr = af
		goto al
	}
	gV = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = gV + 1
	gW = *(*int32)(unsafe.Add(a, _consts[77]))
	gX = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = gW
	be = 262
	cr = gX
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ct + cu
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cv = ct * 24
	C = gZ + cv
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	cw = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cw
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = (cw | g1) << 2
	g2 = *(*int32)(unsafe.Add(a, uint32(g0+cx)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g3+cx))) = cv
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g4 + cu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g6 = Fn5241(m, g5, c)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, _consts[151])) = bV
	*(*int32)(unsafe.Add(a, _consts[150])) = ae
aa:
	if l1 != 0 {
		goto am
	}
	cy = 0
	cz = aw
an:
	cA = l2 & 2
	bf = 0
	r = cy
	D = bf
	E = cz
	l = bf
	F = bf
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = E
	aB = F
	ag = D
	bg = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto d
	}
	cB = 0
	if base.B2i32(l3 == cB)|base.B2i32(aB < l3) == cB {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cC != 0 {
		e = j
		bj = cC
		goto v
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g9 != 0 {
		ah = j
		goto e
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ha != 8 {
		ah = j
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	hc = *(*int32)(unsafe.Add(a, _consts[152]))
	if hb != hc {
		ah = j
		goto e
	}
	bh = j + 32
	bi = cD
	cE = bh
	s = bi
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	hd = *(*int32)(unsafe.Add(a, uint32(s)+128))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+128))
	if he == 0 {
		goto aq
	}
	hf = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hf)+32)) = cF
	hg = *(*int32)(unsafe.Add(a, uint32(s)+128))
	bh = s + 48
	bi = hg
	cE = bh
	s = bi
	goto ap
a:
	m.StepsLeft = b
	return
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
r:
	k = bY
	goto ad
ar:
	gq = *(*int32)(unsafe.Add(a, uint32(a5)+100))
	bY = gq
	goto r
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if a5 == 0 {
		goto as
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gp != 1 {
		goto ar
	}
as:
	bX = a4 + 32
	goto ab
s:
	az = b2
	goto ag
at:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		goto au
	}
	gs = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	a7 = gs
w:
	gw = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	b2 = gw
	goto s
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if a6 == 0 {
		goto av
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gr != 1 {
		goto at
	}
av:
	b0 = ax + 32
	goto ae
au:
	gt = *(*int32)(unsafe.Add(a, _consts[64]))
	if gt == 0 {
		goto j
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+24)))
	if gu != 149 {
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if gv != 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[153]))
	if b1 != 0 {
		a7 = b1
		goto w
	}
j:
	a7 = ay
	goto w
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if a8 != gx {
		goto u
	}
	b3 = 16
	a9 = 0
	if a8 == a9 {
		bc = a9
		goto x
	}
	ba = k + b3
	bb = ae + b3
	b4 = a8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if b5 != b6 {
		goto ax
	}
	b7 = 1
	b8 = b4 + -1
	if b8 != 0 {
		ba = ba + b7
		bb = bb + b7
		b4 = b8
		goto aw
	}
	bc = a9
x:
	b9 = base.B2i32(bc == 0)
	goto ai
ax:
	bc = b5 - b6
	goto x
aj:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gB + 1
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = gD
	bd = 262
	cb = gC
	goto ak
am:
	g8 = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	cy = aw
	cz = g8
	goto an
v:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	n = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if n != 0 {
		goto ay
	}
	if cG&131072 == 0 {
		goto d
	}
	bm = bj
	h = 0
y:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if hv == 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if G&252 != 204 {
		goto b
	}
	cK = 0
	hw = base.B2i32(G == 204)
	if G == 204 {
		goto z
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	cM = i + 4
	cN = 0
	if base.I32_popcnt(cL) != 1 {
		bn = cN
		goto A
	}
	switch base.I32_ctz(cL) {
	case 0:
		goto az
	case 1, 2, 3:
		goto aA
	default:
		bn = cN
	}
A:
	cO = bn
aB:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+8)))
	if hz == 0 {
		goto b
	}
	if uint32(G) < 206 {
		goto z
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	cQ = i + 8
	cR = 0
	if base.I32_popcnt(cP) != 1 {
		bo = cR
		goto B
	}
	switch base.I32_ctz(cP) {
	case 0:
		goto aC
	case 1, 2, 3:
		goto aD
	default:
		bo = cR
	}
B:
	cS = bo
aE:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+8)))
	if hC == 0 {
		goto b
	}
	if G != 207 {
		cX = cK
		goto aF
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+53)))
	cU = i + 32
	cV = 0
	if base.I32_popcnt(cT) != 1 {
		bp = cV
		goto C
	}
	switch base.I32_ctz(cT) {
	case 0:
		goto aG
	case 1, 2, 3:
		goto aH
	default:
		bp = cV
	}
C:
	cW = bp
aI:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+8)))
	if hF == 0 {
		goto b
	}
	cX = 1
aF:
	cY = cX
	cZ = 1
aJ:
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[154]))
	hI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(hH+hI<<2)))
	if r == hG {
		goto aK
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if hJ == c0 {
		goto b
	}
aK:
	m.StepsLeft = b - 1
	f = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, f)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if hM&64 == 0 {
		goto aL
	}
	c1 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	c3 = ai
	c4 = c1
aM:
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[77]))
	c5 = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c6 + c7
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c8 = c6 * 24
	H = hS + c8
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	c9 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = c9
	hT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	da = (c9 | hU) << 2
	hV = *(*int32)(unsafe.Add(a, uint32(hT+da)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(hW+da))) = c8
	hX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = hX + c7
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aD == hP {
		goto k
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if hY == 1 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aD)+100))
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(db)+24)))
	if hZ != 149 {
		goto aN
	}
	dc = *(*int32)(unsafe.Add(a, _consts[153]))
	if dc == 0 {
		goto aO
	}
	bq = dc + 20
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	dd = *(*int32)(unsafe.Add(a, uint32(bq)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if h0&64 != 0 {
		br = 6
		de = aj
		goto aP
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = h1 + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)))
	br = 262
	de = h2
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	h3 = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[77]))
	df = *(*int32)(unsafe.Add(a, uint32(h4)))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dg + aE
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dh = 24
	di = dg * dh
	I = h6 + di
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = df
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	dj = *(*int32)(unsafe.Add(a, uint32(df)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = dj
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dk = 2
	dl = (dj | h8) << (uint(dk) % 32)
	h9 = *(*int32)(unsafe.Add(a, uint32(h7+dl)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ia+dl))) = di
	ib = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ib + aE
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dm
	ic = *(*int32)(unsafe.Add(a, _consts[77]))
	dn = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	do = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = do + aE
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dp = do * dh
	J = ie + dp
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(J))) = dd
	dq = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = dq
	ig = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dr = (dq | ih) << (uint(dk) % 32)
	ii = *(*int32)(unsafe.Add(a, uint32(ig+dr)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ij+dr))) = dp
	ik = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ik + aE
	if ag == h3 {
		goto k
	}
	il = *(*int32)(unsafe.Add(a, _consts[77]))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.StepsLeft = b - 1
	in = Fn5247(m, ag, im)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, _consts[77]))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	m.StepsLeft = b - 1
	ir = Fn5247(m, ag, iq)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
k:
	if cA != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	K = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, K)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if G == 204 {
		goto aR
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	dt = i + 4
	du = 0
	if base.I32_popcnt(ds) != 1 {
		bs = du
		goto E
	}
	switch base.I32_ctz(ds) {
	case 0:
		goto aS
	case 1, 2, 3:
		goto aT
	default:
		bs = du
	}
E:
	aF = bs
aU:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+9)))
	if ix == 0 {
		goto aV
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	iy = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = iy + 1
aV:
	m.StepsLeft = b - 1
	iz = Fn5241(m, K, aF)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
aR:
	if cZ == 0 {
		goto aW
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	dx = i + 8
	dy = 0
	if base.I32_popcnt(dw) != 1 {
		bt = dy
		goto F
	}
	switch base.I32_ctz(dw) {
	case 0:
		goto aX
	case 1, 2, 3:
		goto aY
	default:
		bt = dy
	}
F:
	aG = bt
aZ:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	if iD == 0 {
		goto a0
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	iE = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = iE + 1
a0:
	m.StepsLeft = b - 1
	iF = Fn5241(m, K, aG)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
aW:
	if cY == 0 {
		goto a1
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+53)))
	dB = i + 32
	dC = 0
	if base.I32_popcnt(dA) != 1 {
		bu = dC
		goto G
	}
	switch base.I32_ctz(dA) {
	case 0:
		goto a2
	case 1, 2, 3:
		goto a3
	default:
		bu = dC
	}
G:
	aH = bu
a4:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+9)))
	if iJ == 0 {
		goto a5
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aH)))
	iK = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = iK + 1
a5:
	m.StepsLeft = b - 1
	iL = Fn5241(m, K, aH)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
a1:
	iN = *(*int32)(unsafe.Add(a, _consts[77]))
	dE = *(*int32)(unsafe.Add(a, uint32(iN)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dF + dG
	dH = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	iO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dI = dF * 24
	L = iP + dI
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	dJ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = dJ
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dK = (dJ | iR) << 2
	iS = *(*int32)(unsafe.Add(a, uint32(iQ+dK)))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(iT+dK))) = dI
	iU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = iU + dG
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	iW = Fn5241(m, iV, c)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	d = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, d)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aI == 0 {
		goto l
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if i0 == 1 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(aI)+100))
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+24)))
	if i1 != 149 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, _consts[153]))
	if dM == 0 {
		goto a7
	}
	bv = dM + 20
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	dN = *(*int32)(unsafe.Add(a, uint32(bv)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if i2&64 == 0 {
		goto a8
	}
	dO = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dO
	dQ = dO
	dR = N
a9:
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[77]))
	dS = *(*int32)(unsafe.Add(a, uint32(i6)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dT + aJ
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dU = 24
	dV = dT * dU
	O = i8 + dV
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(O))) = dR
	dW = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = dW
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = 2
	dY = (dW | ja) << (uint(dX) % 32)
	jb = *(*int32)(unsafe.Add(a, uint32(i9+dY)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jc+dY))) = dV
	jd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jd + aJ
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dZ
	je = *(*int32)(unsafe.Add(a, _consts[77]))
	d0 = *(*int32)(unsafe.Add(a, uint32(je)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d1 + aJ
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d2 = d1 * dU
	P = jg + d2
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = d0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(P))) = dN
	d3 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = d3
	jh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = (d3 | ji) << (uint(dX) % 32)
	jj = *(*int32)(unsafe.Add(a, uint32(jh+d4)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jk+d4))) = d2
	jl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jl + aJ
	o = N
m:
	if bg&1 != 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if U == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if jK&64 == 0 {
		goto ba
	}
	en = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	ep = U
	eq = en
bb:
	jN = *(*int32)(unsafe.Add(a, _consts[77]))
	er = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	es = *(*int32)(unsafe.Add(a, uint32(d)+20))
	et = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = es + et
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eu = es * 24
	V = jP + eu
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = er
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = jO
	*(*int32)(unsafe.Add(a, uint32(V))) = ep
	ev = *(*int32)(unsafe.Add(a, uint32(er)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ev
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ew = (ev | jR) << 2
	jS = *(*int32)(unsafe.Add(a, uint32(jQ+ew)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jT+ew))) = eu
	jU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jU + et
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if jV != 8 {
		goto bc
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if ex == 0 {
		goto bd
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if jW&64 != 0 {
		goto J
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = jX + 1
	ao = 262
n:
	ky = 0
	kz = *(*int32)(unsafe.Add(a, _consts[77]))
	eZ = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e0 + e1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	e2 = 24
	mu = *(*int64)(unsafe.Add(a, uint32(c)))
	kA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e3 = e0 * e2
	ap = kA + e3
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = eZ
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(ap))) = mu
	e4 = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = e4
	kB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e5 = (e4 | kC) << 2
	kD = *(*int32)(unsafe.Add(a, uint32(kB+e5)))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kE+e5))) = e3
	kF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kF + e1
	if l2&1 == ky {
		fc = e2
		goto be
	}
	kG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = kG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	bA = u
	bB = 16
	aQ = 776
	bC = 24
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	kH = *(*int32)(unsafe.Add(a, _consts[77]))
	e6 = *(*int32)(unsafe.Add(a, uint32(kH+bB)))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e8 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e7 + e8
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e9 = e7 * 24
	Y = kJ + e9
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = e6
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = kI
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	fa = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = fa
	kK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fb = (fa | kL) << 2
	kM = *(*int32)(unsafe.Add(a, uint32(kK+fb)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kN+fb))) = e9
	kO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kO + e8
	fc = bC
be:
	fd = *(*int32)(unsafe.Add(a, _consts[77]))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+fc)))
	ff = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fh = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fg + fh
	fi = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	kP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fj = fg * 24
	Z = kQ + fj
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = ff
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = kP
	*(*int32)(unsafe.Add(a, uint32(Z))) = fe
	fk = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = fk
	kR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fl = (fk | kS) << 2
	kT = *(*int32)(unsafe.Add(a, uint32(kR+fl)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kU+fl))) = fj
	kV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kV + fh
bf:
	if cA != 0 {
		goto f
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if kW == 4 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if v == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	fm = Fn5201(m, v)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	m.StepsLeft = b - 1
	Fn5205(m, fm)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	kZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bE = kZ + bD<<4
	fn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if k0 == 2 {
		goto bh
	}
	a0 = e + 48
	fV = bE
	bN = 0
	fW = bD
bi:
	w = bN
	ac = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == w {
		goto bk
	}
	at = fV + ac
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	lF = base.B2i32(uint32(w) < uint32(au))
	if uint32(w) < uint32(au) {
		goto bl
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+5)))
	if lG&64 == 0 {
		goto bm
	}
bl:
	lH = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	if uint32(w) < uint32(au) {
		goto bn
	}
	fX = au
bo:
	m.StepsLeft = b - 1
	fY = Fn217(m, lH, 8441386, 18, fX+1)
	a = m.M
	b = m.StepsLeft
	fZ = *(*int32)(unsafe.Add(a, uint32(a0+ac+8)))
	if fZ == 0 {
		goto bp
	}
	f2 = base.B2i32(fY != 0)
	bQ = fZ
bq:
	f3 = a0 + ac
	if bQ&255 != 10 {
		bR = f3
		a1 = bQ
		goto br
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	lK = *(*int32)(unsafe.Add(a, uint32(f4)+16))
	bR = f4 + 8
	a1 = lK
br:
	a2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	lL = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	if f2 == 0 {
		goto bs
	}
bt:
	lM = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	lN = Fn3473(m, c+16, lM)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	lP = *(*int32)(unsafe.Add(a, uint32(f6)+184))
	f7 = 0
	m.StepsLeft = b - 1
	Fn4818(m, lP, f5, f6, f7, 1, c+32, f7)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(at+4))) = mx
	*(*int32)(unsafe.Add(a, uint32(at))) = lR
bu:
	w = w + 1
	ac = ac + 16
	goto bj
bv:
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	e = ah
	bj = hj
	goto v
e:
	goto bv
aq:
	hh = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hh)+32)) = cF
	hi = *(*int32)(unsafe.Add(a, uint32(s)+48))
	ah = hi
	goto e
ay:
	if cG&16777216 == 0 {
		bm = bj
		h = n
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if hk != 0 {
		aC = n
		goto g
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if hl != 8 {
		aC = n
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	hn = *(*int32)(unsafe.Add(a, _consts[152]))
	if hm != hn {
		aC = n
		goto g
	}
	bk = n + 32
	bl = cH
	cI = bk
	t = bl
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ho = *(*int32)(unsafe.Add(a, uint32(t)+128))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+128))
	if hp == 0 {
		goto bx
	}
	hq = *(*int32)(unsafe.Add(a, uint32(t)+48))
	*(*int32)(unsafe.Add(a, uint32(hq)+32)) = cJ
	hr = *(*int32)(unsafe.Add(a, uint32(t)+128))
	bk = t + 48
	bl = hr
	cI = bk
	t = bl
	goto bw
by:
	hu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = hu
	h = aC
	goto y
g:
	goto by
bx:
	hs = *(*int32)(unsafe.Add(a, uint32(t)+48))
	*(*int32)(unsafe.Add(a, uint32(hs)+32)) = cJ
	ht = *(*int32)(unsafe.Add(a, uint32(t)+48))
	aC = ht
	goto g
z:
	cY = cK
	cZ = 0
	goto aJ
aA:
	hy = *(*int32)(unsafe.Add(a, uint32(cM)))
	bn = e + hy
	goto A
az:
	hx = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = hx
	goto aB
aD:
	hB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bo = e + hB
	goto B
aC:
	hA = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = hA
	goto aE
aH:
	hE = *(*int32)(unsafe.Add(a, uint32(cU)))
	bp = e + hE
	goto C
aG:
	hD = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = hD
	goto aI
aL:
	hN = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hN + 1
	c2 = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c2
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = hO
	c4 = c2
	goto aM
aN:
	bq = db + 20
	goto D
aO:
	bq = aD + 108
	goto D
aT:
	iw = *(*int32)(unsafe.Add(a, uint32(dt)))
	bs = e + iw
	goto E
aS:
	iv = *(*int32)(unsafe.Add(a, uint32(dt)))
	aF = iv
	goto aU
aY:
	iC = *(*int32)(unsafe.Add(a, uint32(dx)))
	bt = e + iC
	goto F
aX:
	iB = *(*int32)(unsafe.Add(a, uint32(dx)))
	aG = iB
	goto aZ
a3:
	iI = *(*int32)(unsafe.Add(a, uint32(dB)))
	bu = e + iI
	goto G
a2:
	iH = *(*int32)(unsafe.Add(a, uint32(dB)))
	aH = iH
	goto a4
l:
	Q = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 0
	if Q == bw {
		o = bw
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bx == 0 {
		goto L
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if jm != 1 {
		goto L
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+6)))
	if jn&4 == 0 {
		o = bw
		goto m
	}
L:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if R == 0 {
		Q = R
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if by == 0 {
		Q = R
		goto o
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if jo == 1 {
		Q = R
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(by)+100))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if jp&64 == 0 {
		goto bz
	}
	d5 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5
	d7 = ak
	d8 = d5
bA:
	js = 0
	jt = *(*int32)(unsafe.Add(a, _consts[77]))
	d9 = *(*int32)(unsafe.Add(a, uint32(jt)))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ea + aK
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eb = 24
	ec = ea * eb
	S = jv + ec
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ju
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	ed = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ed
	jw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ee = 2
	ef = (ed | jx) << (uint(ee) % 32)
	jy = *(*int32)(unsafe.Add(a, uint32(jw+ef)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jz+ef))) = ec
	jA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jA + aK
	jB = *(*int32)(unsafe.Add(a, uint32(R)))
	eg = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eg
	jC = *(*int32)(unsafe.Add(a, _consts[77]))
	eh = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jB)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ej + aK
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ek = ej * eb
	T = jE + ek
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = eh
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	el = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = el
	jF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	em = (el | jG) << (uint(ee) % 32)
	jH = *(*int32)(unsafe.Add(a, uint32(jF+em)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jI+em))) = ek
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jJ + aK
	o = js
	goto m
a6:
	bv = dL + 20
	goto H
a7:
	bv = aI + 108
	goto H
a8:
	i3 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i3 + 1
	dP = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dP
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = dP
	dR = i4
	goto a9
bz:
	jq = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = jq + 1
	d6 = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d6
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	d7 = jr
	d8 = d6
	goto bA
M:
	mq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if mq&196608 != 131072 {
		r = e
		D = y
		E = h
		l = o
		F = z
		goto c
	}
	if (bg|base.B2i32(h == 0))&1 != 0 {
		r = e
		D = y
		E = h
		l = o
		F = z
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gj == 0 {
		r = e
		D = y
		E = h
		l = o
		F = z
		goto c
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if mr == 1 {
		r = e
		D = y
		E = h
		l = o
		F = z
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(h)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(ms)+24)))
	if mt != 73 {
		r = e
		D = y
		E = h
		l = o
		F = z
		goto c
	}
	j = e
	aB = z
	ag = y
	bg = 1
	goto ao
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	mn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	mo = Fn5241(m, mn, c)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	y = d
	z = aB + 1
	goto M
J:
	ao = 6
	goto n
I:
	am = 0
	if h == am {
		W = am
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eE == 0 {
		W = am
		goto h
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if j7 == 1 {
		W = am
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+24)))
	if j8 != 73 {
		W = am
		goto h
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	W = j9
h:
	if base.I32_popcnt(W) != 1 {
		goto bB
	}
	switch base.I32_ctz(W) {
	case 0:
		eG = 52
		goto bC
	case 1:
		aO = 56
		goto i
	case 2:
		goto bD
	case 3:
		goto bE
	case 4:
		goto bF
	default:
	}
bB:
	if o == 0 {
		goto bG
	}
	eG = 36
bC:
	eH = *(*int32)(unsafe.Add(a, _consts[77]))
	ka = *(*int32)(unsafe.Add(a, uint32(eH+eG)))
	aP = ka
	bz = eH
N:
	eS = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eV = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eU + eV
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eW = eU * 24
	X = kr + eW
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = eT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = kq
	*(*int32)(unsafe.Add(a, uint32(X))) = aP
	eX = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = eX
	ks = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eY = (eX | kt) << 2
	ku = *(*int32)(unsafe.Add(a, uint32(ks+eY)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kv+eY))) = eW
	kw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kw + eV
	goto f
ba:
	jL = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = jL + 1
	eo = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eo
	jM = *(*int32)(unsafe.Add(a, uint32(c)))
	ep = jM
	eq = eo
	goto bb
bc:
	eB = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if eB == 0 {
		goto bf
	}
	al = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	eC = 28
	eD = 12
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if j4&64 != 0 {
		bA = al
		bB = eD
		aQ = 6
		bC = eC
		goto K
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = j5 + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = j6
	bB = eD
	aQ = 262
	bC = eC
	goto K
bd:
	jY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(jY)+68))
	if ey != 1491 {
		goto bH
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if j0&64 != 0 {
		goto J
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = j1 + 1
	ao = 262
	goto n
bH:
	m.StepsLeft = b - 1
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+4)))
	if j3&64 != 0 {
		goto bI
	}
	eA = 262
bJ:
	ao = eA
	goto n
bI:
	eA = 6
	goto bJ
bG:
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	y = ag
	z = aB
	goto M
i:
	kb = 0
	eI = *(*int32)(unsafe.Add(a, _consts[77]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+aO)))
	if l == kb {
		aP = eJ
		bz = eI
		goto N
	}
	m.StepsLeft = b - 1
	eK = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if kd&64 != 0 {
		eL = 6
		goto bK
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ke + 1
	eL = 262
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eL
	m.StepsLeft = b - 1
	kf = Fn5241(m, eK, c)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[77]))
	eM = *(*int32)(unsafe.Add(a, uint32(ki)+32))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eN + eO
	kj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eP = eN * 24
	an = kj + eP
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(an))) = eK
	eQ = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = eQ
	kk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eR = (eQ | kl) << 2
	km = *(*int32)(unsafe.Add(a, uint32(kk+eR)))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kn+eR))) = eP
	ko = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ko + eO
	kp = *(*int32)(unsafe.Add(a, _consts[77]))
	aP = eJ
	bz = kp
	goto N
bE:
	aO = 60
	goto i
bF:
	aO = 68
	goto i
bD:
	aO = 64
	goto i
O:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if lW&8 == 0 {
		gc = x
		goto P
	}
	lX = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(lX) < 2 {
		goto Q
	}
	m.StepsLeft = b - 1
	lY = Fn5221(m, x)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = lY
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if l4&64 != 0 {
		goto Q
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l5 + -1
Q:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	l6 = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	l7 = *(*int32)(unsafe.Add(a, uint32(f9)+16))
	ad = l7
	bU = l6 * 24
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU == 0 {
		goto bM
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	if ga == 0 {
		goto bN
	}
	if ga != 10 {
		a3 = ad
		goto bO
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a3 = l8 + 8
bO:
	l9 = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+9)))
	if ma == 0 {
		goto bP
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a3)))
	mb = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = mb + 1
bP:
	mc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	md = Fn5228(m, mc, l9, a3)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
bN:
	ad = ad + 24
	bU = bU + -24
	goto bL
R:
	fT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(fT)+56))
	fU = 4
	lE = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	a0 = e + lD<<(uint(fU)%32) + lE<<(uint(fU)%32) + 48
	fV = fS
	bN = aq
	fW = aq + bD
	goto bi
bQ:
	fB = 0
	bH = fB
	aV = fB
	q = bE
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == aV {
		fS = q
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	lg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(lh+bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	li = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(bI+(li|fD)<<2)))
	if fE == -1 {
		goto S
	}
	bJ = bI + fE
	fF = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if fF == ar {
		bL = bJ
		goto T
	}
	aW = bJ
	aX = fF
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if lj != fD {
		goto p
	}
	if aX == 0 {
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if fG != lk {
		goto p
	}
	m.StepsLeft = b - 1
	ll = Fn7207(m, aX+16, ar+16, fG)
	a = m.M
	b = m.StepsLeft
	if ll == 0 {
		bL = aW
		goto T
	}
p:
	fH = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if fH == -1 {
		goto S
	}
	bK = bI + fH
	fI = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if fI != ar {
		aW = bK
		aX = fI
		goto bS
	}
	bL = bK
T:
	as = bL
bT:
	if as != 0 {
		goto bU
	}
	ab = 0
U:
	lo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+32))
	m.StepsLeft = b - 1
	fL = Fn217(m, lp, 8441386, 18, aV+1)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto bV
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if lq != 10 {
		aY = ab
		goto bW
	}
	lr = *(*int32)(unsafe.Add(a, uint32(ab)))
	aY = lr + 8
bW:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	ls = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ls
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aZ
	if fL == 0 {
		goto bX
	}
bY:
	lx = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	ly = Fn3473(m, c+16, lx)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(fQ)+184))
	fR = 0
	m.StepsLeft = b - 1
	Fn4818(m, lA, fP, fQ, fR, 1, c+32, fR)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = lC
	*(*int64)(unsafe.Add(a, uint32(q))) = mw
bZ:
	bH = bH + 4
	aV = aV + 1
	q = q + 16
	goto bR
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	fA = 10170688
	*(*int32)(unsafe.Add(a, uint32(c))) = fA
	x = fA
	goto O
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	if uint32(v) < uint32(fo) {
		goto b0
	}
	aq = fo
b1:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if k1&16 != 0 {
		goto bQ
	}
	fp = 0
	aR = fp
	aS = fp
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bE + aR
	if aq == aS {
		goto b3
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+32))
	m.StepsLeft = b - 1
	fq = Fn217(m, k3, 8441386, 18, aS+1)
	a = m.M
	b = m.StepsLeft
	fr = e + aR
	bF = *(*int32)(unsafe.Add(a, uint32(fr+56)))
	if bF == 0 {
		goto b4
	}
	fs = fr + 48
	if bF&255 != 10 {
		aT = bF
		bG = fs
		goto b5
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	k4 = *(*int32)(unsafe.Add(a, uint32(ft)+16))
	aT = k4
	bG = ft + 8
b5:
	aU = *(*int32)(unsafe.Add(a, uint32(bG)))
	k5 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU
	if fq == 0 {
		goto b6
	}
b7:
	la = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	lb = Fn3473(m, c+16, la)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+16))
	ld = *(*int32)(unsafe.Add(a, uint32(fy)+184))
	fz = 0
	m.StepsLeft = b - 1
	Fn4818(m, ld, fx, fy, fz, 1, c+32, fz)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mv = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(aa+4))) = mv
	*(*int32)(unsafe.Add(a, uint32(aa))) = lf
b8:
	aR = aR + 16
	aS = aS + 1
	goto b2
b0:
	aq = v
	goto b1
b3:
	fS = aa
	goto R
V:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aa))) = fw
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = fv
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = k9
	goto b8
W:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fv = fu
	fw = k8
	goto V
b6:
	if aT&65280 == 0 {
		fv = aT
		fw = aU
		goto V
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = k6 + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fu = k7
	goto W
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if fq != 0 {
		goto b7
	}
	fu = 1
	goto W
bU:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if lm != 12 {
		ab = as
		goto U
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(as)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+8)))
	if ln != 0 {
		goto b9
	}
	fK = 0
ca:
	ab = fK
	goto U
S:
	as = 0
	goto bT
b9:
	fK = fJ
	goto ca
X:
	lw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(q))) = fO
	*(*int32)(unsafe.Add(a, uint32(q+8))) = fN
	*(*int32)(unsafe.Add(a, uint32(q+4))) = lw
	goto bZ
Y:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fN = fM
	fO = lv
	goto X
bX:
	if bM&65280 == 0 {
		fN = bM
		fO = aZ
		goto X
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lt + 1
	lu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fM = lu
	goto Y
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if fL != 0 {
		goto bY
	}
	fM = 1
	goto Y
q:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(at))) = bS
	*(*int32)(unsafe.Add(a, uint32(at+8))) = bT
	*(*int32)(unsafe.Add(a, uint32(at+4))) = lV
	goto bu
Z:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bS = lU
	bT = f8
	goto q
bs:
	if a1&65280 == 0 {
		bS = a2
		bT = a1
		goto q
	}
	lS = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = lS + 1
	lT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f8 = lT
	goto Z
bk:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	bP = fW + v - bN
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = bP
	lI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bP
	lJ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bP - lI + lJ
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f1)+24)) = v
	x = f1
	goto O
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if fY != 0 {
		goto bt
	}
	f8 = 1
	goto Z
bm:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0+ac+8)))
	if f0 != 0 {
		f2 = 0
		bQ = f0
		goto bq
	}
	bS = au
	bT = 1
	goto q
bn:
	fX = w
	goto bo
P:
	mg = *(*int32)(unsafe.Add(a, _consts[77]))
	gd = *(*int32)(unsafe.Add(a, uint32(mg)+32))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gf = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ge + gf
	my = *(*int64)(unsafe.Add(a, uint32(c)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gg = ge * 24
	av = mh + gg
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = gd
	*(*int64)(unsafe.Add(a, uint32(av)+4)) = my
	*(*int32)(unsafe.Add(a, uint32(av))) = gc
	gh = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = gh
	mi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gi = (gh | mj) << 2
	mk = *(*int32)(unsafe.Add(a, uint32(mi+gi)))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ml+gi))) = gg
	mm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mm + gf
	goto f
bM:
	mf = *(*int32)(unsafe.Add(a, uint32(c)))
	gc = mf
	goto P
}
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e5, c, b1, e6, Y, ay, o, t, p, H, b2, az, b3, b4, aA, u int32
	var e7, d, e8, b5, e9, b6, b7, fa, b8, fb, fc, fd, I, fe, ff, fg int32
	var fh, b9, fi, Z, fj, fk, f, fl, i, J, fm, ca, fn, cb, fo, cc int32
	var fp, aB, fq, cd, fr, aC, fs, ft, ce, aD, fu, fv, fw, fx, fy, fz int32
	var fA, l, fB, fC, fD, fE, aE, aF, cf, cg, ch, ci, cj, ck, fF, cl int32
	var aG, aH, fG, cm, fH, aI, aJ, cn, co, cp, cq, cr, cs, fI, fJ, ct int32
	var fK, fL, cu, aK, K, fM, aL, cv, cw, fN, fO, cx, fP, fQ, cy, fR int32
	var fS, fT, x, fU, fV, fW, fX, fY, y, fZ, f0, f1, f2, f3, f4, aM int32
	var aa, f5, cz, f6, f7, cA, f8, f9, cB, ga, gb, cC, gc, gd, cD, ge int32
	var gf, cE, gg, gh, cF, gi, ab, ac, cG, cH, cI, cJ, cK, gj, ad, ae int32
	var j, gk, cL, aN, gl, z, gm, cM, cN, cO, aO, aP, aQ, gn, gp, cP int32
	var cQ, cR, aR, gq, aS, aT, cS, cT, cU, cV, cW, cX, gr, cY, cZ, aU int32
	var aV, aW, gs, gt, c0, c1, c2, aX, gu, gv, af, aY, c3, gw, c4, gx int32
	var gy, c5, gz, gA, aZ, gB, gC, gD, gE, c6, gF, gG, c7, gH, a0, gI int32
	var gJ, gK, a1, a2, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, c8 int32
	var a3, a4, a5, gW, gX, c9, gY, gZ, g0, g1, da, a6, g2, g3, g4, g5 int32
	var db, g6, g7, g8, g9, a7, a8, ha, ag, v, hb, hc, a9, hd, ba, he int32
	var dc, bb, bc, bd, dd, de, df, dg, dh, be, hf, hg, hh, di, hi, hj int32
	var dj, hk, dk, bf, hl, hm, hn, ho, hp, hq, h, dl, dm, hr, hs, dn int32
	var do, dp, dq, dr, ds, dt, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, du, hF, dv, bg, bh, dw, dx, dy, dz, dA, dB, dC, ah, bi int32
	var g, w, hG, dD, hH, hI, dE, A, hJ, B, hK, hL, dF, hM, dG, hN int32
	var hO, hP, q, dH, ai, C, aj, bj, bk, ak, k, D, bl, bm, r, dI int32
	var al, E, s, hQ, e, hR, am, hS, hT, hU, dJ, hV, hW, bn, an, hX int32
	var dK, bo, bp, bq, dL, dM, dN, dO, dP, br, bs, bt, dQ, dR, dS, dT int32
	var dU, dV, hY, dW, dX, ao, bu, dY, hZ, h0, h1, h2, dZ, d0, h3, h4 int32
	var L, N, h5, h6, ap, d1, d2, h7, bv, h8, h9, ia, O, d3, d4, ib int32
	var P, F, ic, d5, id, d6, ie, d7, ig, d8, ih, ii, Q, ij, G, ik int32
	var il, im, in, bw, io, d9, ip, ea, iq, ir, is, R, eb, aq, it, iu int32
	var ec, iv, ed, ee, ef, bx, n, eg, iw, eh, ix, ei, iy, iz, ej, ek int32
	var iA, iB, by, bz, iC, el, bA, em, ar, as, iD, en, iE, iF, eo, bB int32
	var ep, bC, eq, iG, iH, bD, iI, er, iJ, at, bE, bF, es, S, bG, bH int32
	var iK, et, iL, iM, eu, bI, bJ, iN, bK, bL, iO, au, ev, iP, iQ, iR int32
	var T, iS, iT, iU, ew, iV, iW, iX, ex, iY, iZ, ey, ez, i0, i1, i2 int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, eA, jc, jd, je, jf, jg, eB int32
	var eC, jh, ji, jj, jk, bM, jl, av, U, jm, jn, bN, jo, jp, eD, V int32
	var jq, jr, js, jt, ju, jv, jw, jx, bO, jy, eE, jz, eF, jA, eG, jB int32
	var jC, jD, jE, jF, eH, jG, jH, jI, jJ, jK, jL, jM, eI, bP, bQ, bR int32
	var jN, jO, jP, eJ, eK, aw, jQ, ax, W, bS, eL, eM, bT, bU, jR, bV int32
	var bW, jS, bX, bY, bZ, eN, eO, eP, eQ, eR, b0, jT, eS, jU, jV, eT int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, eU, j5, X, eV, j6, j7, eW int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, eX, ky, kz, kA, eY, kB int32
	var kC, eZ, kD, kE, kF int32
	var kG, kH, e0, e1, kI, kJ, e2, e3, e4, kK int64
	_, _, _, _, _, _, _, _ = gP, hr, hD, h2, iA, i0, kl, ku
	e5 = m.G0
	c = e5 - 592
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, _consts[156]))
	e6 = *(*int32)(unsafe.Add(a, _consts[157]))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, _consts[158]))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(b2-az) < 152 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 152
	d = az
U:
	base.MemoryFill(m, c+424, int32(0), int32(48))
	m.StepsLeft = b - 1
	Fn3005(m, d, 2, 64)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if e9&128 == 0 {
		b7 = b5
		goto V
	}
	b6 = b5 | 1024
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	b7 = b6
V:
	fa = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	b8 = b7 | fa&-2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b8
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fb | b8
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fd
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I == 0 {
		goto W
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if fe&64 != 0 {
		goto X
	}
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ff + 1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
W:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch fg + -69 {
	case 0, 3:
		goto Y
	default:
	}
Z:
	b9 = Y & 65535
	if b9 != 73 {
		goto aa
	}
	fi = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fi
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if fj&64 != 0 {
		goto ab
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fk + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	h = 0
b:
	*(*int32)(unsafe.Add(a, _consts[156])) = d
	dl = c + 472
	dm = 0
	base.MemoryCopy(m, dl, int32(11252160), int32(56))
	*(*int64)(unsafe.Add(a, _consts[160])) = -1
	*(*int64)(unsafe.Add(a, _consts[161])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[162])) = 64
	*(*uint16)(unsafe.Add(a, _consts[163])) = uint16(dm)
	e0 = 0
	*(*int64)(unsafe.Add(a, _consts[164])) = e0
	*(*int64)(unsafe.Add(a, _consts[165])) = e0
	*(*int32)(unsafe.Add(a, _consts[166])) = -1
	hr = 104
	hs = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = d
	if hs != 0 {
		goto ac
	}
	dn = dm
ad:
	*(*int32)(unsafe.Add(a, _consts[168])) = dn
	*(*int32)(unsafe.Add(a, _consts[166])) = l4
	*(*int32)(unsafe.Add(a, _consts[169])) = l3
	do = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if do == 0 {
		goto q
	}
	dp = d + 32
	dq = 4
	dr = Y & 65535
	if dr == 73 {
		goto ae
	}
	ds = 2
af:
	if dr == 70 {
		goto ag
	}
	dt = ds
ah:
	m.StepsLeft = b - 1
	Fn4954(m, dp, do, 0, dt, 0)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	hv = Fn217(m, hu, 8492943, 8, 0)
	a = m.M
	b = m.StepsLeft
	if hv == 0 {
		goto ai
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hw | 268435456
ai:
	hx = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.StepsLeft = b - 1
	hy = Fn217(m, hx, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hz | 2048
q:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if hA != 68 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = 0
aj:
	if l2 != 0 {
		goto ak
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hB | 512
ak:
	hC = 62
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(hC)
	m.StepsLeft = b - 1
	hD = Fn92(m, 11252060, c+568)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	du = 0
	if Y&65535 != 70 {
		ah = du
		goto r
	}
	hF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hF != 10 {
		ah = du
		goto r
	}
	dv = 0
	bg = h + 16
	bh = 8471418
	dw = 10
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dx != dy {
		goto am
	}
	dz = 1
	dA = dw + -1
	if dA != 0 {
		bg = bg + dz
		bh = bh + dz
		dw = dA
		goto al
	}
	dB = dv
an:
	if dB != 0 {
		goto ao
	}
	dC = 6
ap:
	ah = dC
r:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = *(*int32)(unsafe.Add(a, _consts[156]))
	if ay != 0 {
		goto aq
	}
	if ah == 0 {
		goto ar
	}
aq:
	m.StepsLeft = b - 1
	w = Fn5419(m, 16, bi+1, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = dD
	if ay == dD {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4955(m, c+568, ay)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = e1
	hI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = hI<<13&33554432 | base.I32_wrap_i64(int64(uint64(e1)>>32))
at:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dE | 8192
	A = w + 16
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if hJ&64 == 0 {
		q = A
		goto c
	}
	if dE&4096 == 0 {
		q = A
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn4806(m, g)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = B + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503659, c+208)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dF&64 != 0 {
		q = A
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(B)))
	dG = hM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dG
	if dG != 0 {
		q = A
		goto c
	}
	if dF&128 == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn7239(m, B)
	a = m.M
	b = m.StepsLeft
	q = A
c:
	dH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = p + 12
	C = -1
	aj = 0
	bj = ai
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dH != aj {
		goto aw
	}
	bk = c + 576
	ak = dH
	k = q + 4
	D = 1
	bl = ai
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = D + -1
	if uint32(ak) <= uint32(bm) {
		goto ay
	}
	r = *(*int32)(unsafe.Add(a, uint32(bl)))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+24))
	al = *(*int32)(unsafe.Add(a, uint32(r)+20))
	E = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	e = Fn4884(m, hQ+8)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	hS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, _consts[138])) = hS
	m.StepsLeft = b - 1
	hT = Fn4908(m, e)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	dJ = Fn4965(m, e)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if bm != int32(uint32(dJ)>>4)+-3 {
		goto aA
	}
	hW = *(*int32)(unsafe.Add(a, _consts[77]))
	bn = *(*int32)(unsafe.Add(a, uint32(hW)+84))
	if e == bn {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if an != hX {
		goto aB
	}
	dK = 16
	bo = 0
	if an == bo {
		br = bo
		goto t
	}
	bp = e + dK
	bq = bn + dK
	dL = an
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dM != dN {
		goto aD
	}
	dO = 1
	dP = dL + -1
	if dP != 0 {
		bp = bp + dO
		bq = bq + dO
		dL = dP
		goto aC
	}
	br = bo
t:
	if br == 0 {
		goto s
	}
aB:
	if an != 20 {
		goto u
	}
	bs = e + 16
	bt = 8443680
	dQ = 20
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if dR != dS {
		goto aF
	}
	dT = 1
	dU = dQ + -1
	if dU != 0 {
		bs = bs + dT
		bt = bt + dT
		dQ = dU
		goto aE
	}
	dV = 0
aG:
	if dV != 0 {
		goto u
	}
	hY = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(hY)
u:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dW&16384 != 0 {
		goto aH
	}
	dX = 16
	ao = r + dX
	bu = am & dX
	if bu == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dW | 16384
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(dY)
	hZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if hZ == dY {
		L = 164
		goto l
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8478335, 0)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b3 = b2 - H
	b4 = 168
	if uint32(b4) < uint32(b3) {
		goto aJ
	}
	aA = b4
aK:
	m.StepsLeft = b - 1
	u = Fn5415(m, aA)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, _consts[158])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + aA
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 168
	d = u + 16
	goto U
aJ:
	aA = b3
	goto aK
a:
	m.StepsLeft = b
	return 0
Y:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fh | 4194304
	goto Z
v:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+7)))
	if jG&1 == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn5013(m)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jI = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = 139
	*(*uint8)(unsafe.Add(a, uint32(jI)+24)) = uint8(jK)
aL:
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jL != 72 {
		goto aM
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+444))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+440))
	bP = jM * 24
	bQ = eI
	bR = eI + 20
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 0 {
		goto aO
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+8)))
	if jN == 0 {
		goto aP
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 1
	m.StepsLeft = b - 1
	Fn4964(m, jO, c+568, 2)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
aP:
	eJ = 24
	bP = bP + -24
	bQ = bQ + eJ
	bR = bR + eJ
	goto aN
w:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ae + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8558938, c+384)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8511791, 0)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8489919, 0)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8489956, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = v
	m.StepsLeft = b - 1
	Fn5346(m, 64, 8494765, c+368)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if b9 != 70 {
		goto aT
	}
	f = *(*int32)(unsafe.Add(a, _consts[157]))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&128 == 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn5342(m, 64, 8442808, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
aU:
	ca = 36
	if J&ca != ca {
		goto y
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fn != 11 {
		cc = 0
		goto aV
	}
	cb = 11
	m.StepsLeft = b - 1
	fo = Fn5150(m, i+16, cb, 8408287, cb)
	a = m.M
	b = m.StepsLeft
	cc = base.B2i32(fo == 0)
aV:
	if cc != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5342(m, 128, 8422820, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
y:
	if J&64 == 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aB&66 != 0 {
		goto z
	}
	if aB&4 != 0 {
		goto aW
	}
	if aB&268435457 != 0 {
		goto aX
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = 16
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = i + cd
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = fq + cd
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8410445, c+320)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	m.StepsLeft = b - 1
	j = Fn5184(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, _consts[171]))
	if cL == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aN = Fn5197(m, cL, ad)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if aN == 0 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if z != gm {
		goto w
	}
	cM = 16
	cN = j + cM
	cO = aN + cM
	if cN != cO {
		goto aY
	}
	aR = 0
C:
	if aR != 0 {
		goto w
	}
B:
	gq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gq != 10 {
		goto aZ
	}
	aS = j + 16
	aT = 8509280
	cS = 10
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cT != cU {
		goto a1
	}
	cV = 1
	cW = cS + -1
	if cW != 0 {
		aS = aS + cV
		aT = aT + cV
		cS = cW
		goto a0
	}
	cX = 0
a2:
	if cX == 0 {
		goto aQ
	}
aZ:
	gr = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if gr != 6 {
		goto D
	}
	cY = ad + 16
	cZ = 8401564
	if cY != cZ {
		goto a3
	}
	aX = 0
E:
	if aX != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn5342(m, 64, 8425568, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
D:
	m.StepsLeft = b - 1
	Fn4952(m, j, 2)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if l2 != 1 {
		goto a4
	}
	af = *(*int32)(unsafe.Add(a, _consts[156]))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+116))
	c3 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(af)+116)) = c3
	gw = *(*int32)(unsafe.Add(a, uint32(af)+124))
	m.StepsLeft = b - 1
	c4 = Fn5417(m, gw, c3<<2)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+124)) = c4
	*(*int32)(unsafe.Add(a, uint32(c4+aY<<2))) = d
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if gy&64 == 0 {
		goto a5
	}
	c5 = 0
	m.StepsLeft = b - 1
	gz = Fn4976(m, l0, 142, c5, c5)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c7 = gz
a6:
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = aY
a4:
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if gH != 72 {
		goto a7
	}
	a0 = 0
	gI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn5199(m, c+424, gI, a0, a0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5011(m, c+424, o)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	a1 = a0
	a2 = p + 12
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(gL) <= uint32(a1) {
		goto a9
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a2)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	m.StepsLeft = b - 1
	gP = Fn5247(m, c+424, gO)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	a1 = a1 + 1
	a2 = a2 + 4
	goto a8
F:
	*(*int32)(unsafe.Add(a, uint32(c+416))) = fK
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = cJ
	m.StepsLeft = b - 1
	cK = Fn5315(m, 0, 8388670, c+400)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ad = cK
	ae = cK
	goto A
e:
	cG = ct
	cH = ab
	cI = ac
	cJ = ct
	goto F
G:
	ab = fL
	ac = cu
	goto e
ba:
	gh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = i + cF
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = gh + cF
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8562984, c+240)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	gf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = i + cE
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = gf + cE
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8392816, c+224)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = i + 16
	if aC != 0 {
		goto bd
	}
	cD = 8410553
be:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gd + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8392863, c+256)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	gb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i + 16
	if aC != 0 {
		goto bg
	}
	cC = 8410553
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = gb + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8480884, c+272)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = 16
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = i + cB
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = f9 + cB
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8466156, c+304)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = 16
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = i + cA
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = f7 + cA
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8514796, c+288)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aM&2 == 0 {
		goto bk
	}
	aa = 8406510
m:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = 16
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = i + cz
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = f5 + cz
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8410308, c+336)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = i + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8410348, c+352)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	cy = cl + 1
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = cy
	fR = *(*int32)(unsafe.Add(a, uint32(f)+284))
	m.StepsLeft = b - 1
	fS = Fn5417(m, fR, cy<<3)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+284)) = fS
	m.StepsLeft = b - 1
	x = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+26)) = uint8(fV)
	kG = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = kG
	fW = int32(*(*uint16)(unsafe.Add(a, _consts[173])))
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(fW)
	fX = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+268))
	*(*int32)(unsafe.Add(a, uint32(fX+fY<<3+-8))) = x
	m.StepsLeft = b - 1
	y = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+26)) = uint8(f0)
	kH = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = kH
	f1 = int32(*(*uint16)(unsafe.Add(a, _consts[175])))
	*(*uint16)(unsafe.Add(a, uint32(y)+24)) = uint16(f1)
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+284))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+268))
	*(*int32)(unsafe.Add(a, uint32(f2+f3<<3+-4))) = y
	h = l
	goto b
aT:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if fI&64 == 0 {
		goto bm
	}
	fJ = 0
	ct = *(*int32)(unsafe.Add(a, _consts[49]))
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+100))
	cu = 8581403
	aK = *(*int32)(unsafe.Add(a, _consts[156]))
	if aK == fJ {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if K == 0 {
		goto G
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	if fM&64 != 0 {
		ab = K
		ac = cu
		goto e
	}
	aL = 8563721
	cv = *(*int32)(unsafe.Add(a, _consts[157]))
	if cv == 0 {
		ab = K
		ac = aL
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		ab = K
		ac = aL
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, _consts[77]))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+28))
	cG = fO
	cH = K
	cI = aL
	cJ = cw
	goto F
z:
	aC = fl & 1
	if aC != 0 {
		goto bn
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = fs
bo:
	if aD&64 == 0 {
		goto bp
	}
	if aD&4 == 0 {
		goto bq
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fu&2 == 0 {
		goto bf
	}
bq:
	if o != 0 {
		goto bc
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fv | 16
br:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if fw&64 != 0 {
		goto bs
	}
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fx + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	fy = Fn5184(m, i, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	l = m.T0[fA].(func(*base.Module, int32) int32)(m, fy)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = d
	m.StepsLeft = b - 1
	fC = Fn5225(m, f+40, l, c+472)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn3510(m, f, d, l)
	a = m.M
	b = m.StepsLeft
	fE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fE != 10 {
		h = l
		goto b
	}
	aE = l + 16
	aF = 8471418
	cf = 10
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cg != ch {
		goto bu
	}
	ci = 1
	cj = cf + -1
	if cj != 0 {
		aE = aE + ci
		aF = aF + ci
		cf = cj
		goto bt
	}
	ck = 0
bv:
	if ck != 0 {
		h = l
		goto b
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fF&2 != 0 {
		h = l
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+268))
	aG = cl
	aH = 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto bl
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cm = *(*int32)(unsafe.Add(a, uint32(fG+aH)))
	fH = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if fH != 10 {
		goto bx
	}
	aI = cm + 16
	aJ = 8490080
	cn = 10
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if co != cp {
		goto bz
	}
	cq = 1
	cr = cn + -1
	if cr != 0 {
		aI = aI + cq
		aJ = aJ + cq
		cn = cr
		goto by
	}
	cs = 0
bA:
	if cs == 0 {
		h = l
		goto b
	}
bx:
	aG = aG + -1
	aH = aH + 8
	goto bw
bn:
	if J&1 == 0 {
		goto bj
	}
	if J&32 != 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = ft | 64
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ce
	aD = ce
	goto bo
bp:
	if o == 0 {
		goto bb
	}
	goto br
bu:
	ck = cg - ch
	goto bv
bz:
	cs = co - cp
	goto bA
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	fP = Fn4951(m, cx)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ad = cx
	ae = fP
	goto A
bk:
	if aM&1 != 0 {
		aa = 8495796
		goto m
	}
	if aM&268435456 != 0 {
		aa = 8461127
		goto m
	}
	aa = 8416206
	goto m
bg:
	cC = 8495796
	goto bh
bd:
	cD = 8495796
	goto be
aY:
	aO = cN
	aP = cO
	aQ = z
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto bC
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cP = 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[21]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[21]))))
	if cQ == cR {
		aO = aO + cP
		aP = aP + cP
		aQ = aQ + -1
		goto bB
	}
	aR = cQ - cR
	goto C
bC:
	aR = base.B2i32(uint32(z) < uint32(z)) - base.B2i32(uint32(z) < uint32(z))
	goto C
a1:
	cX = cT - cU
	goto a2
a3:
	aU = cY
	aV = cZ
	aW = 6
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto bE
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	c0 = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[21]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+uint32(_consts[21]))))
	if c1 == c2 {
		aU = aU + c0
		aV = aV + c0
		aW = aW + -1
		goto bD
	}
	aX = c1 - c2
	goto E
bE:
	aX = 0
	goto E
a5:
	m.StepsLeft = b - 1
	aZ = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = 397
	*(*uint16)(unsafe.Add(a, uint32(aZ)+24)) = uint16(gC)
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if gD&64 != 0 {
		c6 = 6
		goto bF
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = gE + 1
	c6 = 262
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = j
	m.StepsLeft = b - 1
	gF = Fn4920(m, c+472)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gF
	c7 = aZ
	goto a6
a7:
	if t == 0 {
		h = j
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if g6 == 0 {
		h = j
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g7 != 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	g8 = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g8
bG:
	a7 = 0
	a8 = t + 12
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ha) <= uint32(a7) {
		h = j
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	v = Fn4884(m, ag+8)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, _consts[77]))
	a9 = *(*int32)(unsafe.Add(a, uint32(hc)+84))
	if v == a9 {
		goto x
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	he = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if ba != he {
		goto bI
	}
	dc = 16
	bb = 0
	if ba == bb {
		be = bb
		goto H
	}
	bc = v + dc
	bd = a9 + dc
	dd = ba
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if de != df {
		goto bK
	}
	dg = 1
	dh = dd + -1
	if dh != 0 {
		bc = bc + dg
		bd = bd + dg
		dd = dh
		goto bJ
	}
	be = bb
H:
	if be == 0 {
		goto x
	}
bI:
	m.StepsLeft = b - 1
	hf = Fn4908(m, v)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		goto aR
	}
	hh = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m.StepsLeft = b - 1
	di = Fn5225(m, hh, v, 11252440)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if di == 0 {
		goto aS
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if hj&65534 == 64 {
		goto bL
	}
	dj = 4
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(ag+dj)))
	*(*int32)(unsafe.Add(a, _consts[138])) = hk
	dk = 0
	m.StepsLeft = b - 1
	bf = Fn4918(m, dk, 182, l0, dk)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = 8
	*(*uint8)(unsafe.Add(a, uint32(bf)+26)) = uint8(hm)
	m.StepsLeft = b - 1
	hn = Fn4965(m, v)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = hn
	hp = *(*int32)(unsafe.Add(a, uint32(d)+72))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+16))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = di - hq | hd
	a7 = a7 + 1
	a8 = a8 + 4
	goto bH
a9:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if gR == 0 {
		h = j
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gS != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	gT = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gT
bN:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+444))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	a3 = gV * 24
	a4 = c8
	a5 = c8 + 20
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 0 {
		h = j
		goto b
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if gW == 0 {
		goto bP
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	gY = Fn5225(m, gX, c9, 11252440)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+16))
	da = 0
	m.StepsLeft = b - 1
	a6 = Fn4918(m, da, 182, l0, da)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = 8
	*(*uint8)(unsafe.Add(a, uint32(a6)+26)) = uint8(g3)
	m.StepsLeft = b - 1
	g4 = Fn4965(m, c9)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = gY - g1 | 2
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = g4
bP:
	db = 24
	a3 = a3 + -24
	a4 = a4 + db
	a5 = a5 + db
	goto bO
bK:
	be = de - df
	goto H
bL:
	dj = 20
	goto bM
ac:
	dn = dl
	goto ad
ae:
	ds = dq
	goto af
ag:
	dt = dq
	goto ah
am:
	dB = dx - dy
	goto an
ao:
	dC = dv
	goto ap
ar:
	if bi == 0 {
		eH = g
		goto v
	}
	m.StepsLeft = b - 1
	hO = Fn5419(m, 16, bi, 0)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	q = hO
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = int32(1) << (uint(ah) % 32)
	goto at
au:
	m.StepsLeft = b - 1
	Fn5416(m, B)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	q = A
	goto c
aw:
	eE = *(*int32)(unsafe.Add(a, uint32(bj)))
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(eE)+2)))
	if int32(uint32(jz&16)>>4) != 0 {
		goto bQ
	}
	eF = aj
bR:
	jA = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	if jA != 0 {
		goto bS
	}
	eG = eF
bT:
	C = eG
	aj = aj + 1
	bj = bj + 4
	goto av
bU:
	jx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bO = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + bO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jx + bO
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483811, c+bO)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = jw
	k = k + 16
	D = D + 1
	bl = bl + 4
	goto ax
g:
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = av
	if dI != 0 {
		goto bV
	}
	bN = 0
I:
	m.StepsLeft = b - 1
	jo = Fn5001(m, n, e, s)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kK
	if jo != 0 {
		goto bW
	}
	eD = 0
bX:
	m.StepsLeft = b - 1
	V = Fn3541(m, n, e, c+528, bD|eD|256, bN, c+8)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if s == 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn5002(m, V, e, E, s)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
bY:
	if al == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4954(m, V+16, al, 0, 8, 32)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(V)+16))
	m.StepsLeft = b - 1
	ju = Fn217(m, jt, 8492943, 8, 0)
	a = m.M
	b = m.StepsLeft
	if ju == 0 {
		goto f
	}
	jv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = jv | 268435456
	goto f
J:
	if bD&128 != 0 {
		goto bU
	}
	av = 1
	goto g
bZ:
	e4 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e4
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = e4
	m.StepsLeft = b - 1
	ji = Fn4900(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bM = 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ji + bM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + bM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jk + bM
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433034, c+32)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	jg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eB = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e + eB
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jg + eB
	eC = 64
	m.StepsLeft = b - 1
	Fn5345(m, eC, 8428766, c+eC)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8389266, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8436343, 0)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8436981, 0)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	e3 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e3
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = e3
	m.StepsLeft = b - 1
	i9 = Fn4900(m, c+112, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[177])))
	eA = 16
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i9 + eA
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e + eA
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jb
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8432932, c+96)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483569, 0)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8483610, 0)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8514960, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8441459, 0)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = e + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8428819, c+144)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433175, c)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if iJ&64 == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak + -1
b5:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(at)
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(at)
	bE = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bE == at {
		goto h
	}
	bF = 12
	es = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(es) < uint32(bF) {
		goto b6
	}
	S = bF
b7:
	bG = at
	bH = bE + 8
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S<<1 == bG {
		goto b9
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bH)))
	et = bG + 2
	iL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(int32(uint32(iK)>>19)&192<<(uint(et)%32)) | int64(iL))
	bG = et
	bH = bH + 16
	goto b8
aD:
	br = dM - dN
	goto t
aF:
	dV = dR - dS
	goto aG
l:
	N = am & 7335
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if h5&64 != 0 {
		goto ca
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h6 + 1
ca:
	ap = 0
	d1 = base.B2i32(N|s != ap)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+-4))) = e
	if al == ap {
		goto cb
	}
	if N|s != ap {
		goto cc
	}
	d2 = 0
cd:
	m.StepsLeft = b - 1
	Fn4954(m, g+32, al, D, 32, d2)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
cb:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+567)) = uint8(bv)
	if E == bv {
		Q = bv
		goto i
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	ia = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ia | 256
	if h8 != 0 {
		goto ce
	}
	O = 0
cf:
	d3 = 1
	d4 = base.B2i32(O == d3) & (d1 ^ d3)
	m.StepsLeft = b - 1
	Fn5012(m, c+528, E, d4, c+567)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(k))) = kI
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+567)))
	if P != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	F = Fn4806(m, g)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	d5 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = e + d5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = F + d5
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8510486, c+128)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if d6&64 != 0 {
		goto j
	}
	ie = *(*int32)(unsafe.Add(a, uint32(F)))
	d7 = ie + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto j
	}
	if d6&128 == 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn7239(m, F)
	a = m.M
	b = m.StepsLeft
j:
	d8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if d8&16384 != 0 {
		goto b4
	}
	if d8&131072 != 0 {
		goto b3
	}
	if d4 != 0 {
		Q = P
		goto i
	}
	if O == 0 {
		Q = P
		goto i
	}
	if O == 11 {
		Q = P
		goto i
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = kJ
	m.StepsLeft = b - 1
	ih = Fn5000(m, c+120, bk)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == 0 {
		goto b2
	}
	Q = P
i:
	if C == -1 {
		R = L
		goto n
	}
	if uint32(C) <= uint32(bm) {
		R = L
		goto n
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if ij&255 != 1 {
		R = L
		goto n
	}
	if Q != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn4806(m, g)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(ai+C<<2)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+12))
	in = *(*int32)(unsafe.Add(a, uint32(im)+8))
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e + bw
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = G + bw
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = in + bw
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8441561, c+80)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if d9&64 != 0 {
		goto k
	}
	ip = *(*int32)(unsafe.Add(a, uint32(G)))
	ea = ip + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ea
	if ea != 0 {
		goto k
	}
	if d9&128 == 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn7239(m, G)
	a = m.M
	b = m.StepsLeft
k:
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(ir)
	m.StepsLeft = b - 1
	Fn5095(m, bk)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	R = 63
n:
	eb = 0
	m.StepsLeft = b - 1
	aq = Fn4918(m, eb, R, eb, c+568)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dJ
	iu = 8
	*(*uint8)(unsafe.Add(a, uint32(aq)+27)) = uint8(iu)
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = D
	ec = k + 4
	iv = *(*int32)(unsafe.Add(a, uint32(ec)))
	if N|s != ap {
		goto ci
	}
	ed = 0
cj:
	ee = iv | (ed | (am<<22&33554432 | bu<<23))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee
	if R != 63 {
		goto ck
	}
	if E != 0 {
		goto cl
	}
	ef = 1022
cm:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ef
ck:
	if d1 == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, _consts[156]))
	n = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if n == 0 {
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	if iw != 11 {
		ei = 0
		goto cn
	}
	eh = 11
	m.StepsLeft = b - 1
	ix = Fn5150(m, eg+16, eh, 8408287, eh)
	a = m.M
	b = m.StepsLeft
	ei = base.B2i32(ix == 0)
cn:
	if ei == 0 {
		goto L
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	if iy&64 != 0 {
		goto K
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if iz&1 != 0 {
		goto K
	}
	if bu != 0 {
		goto b1
	}
	ej = n + 84
	ek = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ek != 0 {
		by = ek
		goto co
	}
	m.StepsLeft = b - 1
	iA = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	iB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = iB
co:
	bz = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bz+(iC|by)<<2)))
	if el == -1 {
		goto M
	}
	bA = bz + el
	em = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if em == e {
		bC = bA
		goto N
	}
	ar = bA
	as = em
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if iD != by {
		goto o
	}
	if as == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(as)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if en != iE {
		goto o
	}
	m.StepsLeft = b - 1
	iF = Fn7207(m, as+16, e+16, en)
	a = m.M
	b = m.StepsLeft
	if iF == 0 {
		bC = ar
		goto N
	}
o:
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if eo == -1 {
		goto M
	}
	bB = bz + eo
	ep = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if ep != e {
		ar = bB
		as = ep
		goto cp
	}
	bC = bB
N:
	eq = bC
cq:
	if eq != 0 {
		goto b0
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	if iG&16 != 0 {
		goto bZ
	}
	if am&128 != 0 {
		bD = N
		goto cr
	}
	iH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bD = int32(uint32(iH)>>9)&128 | N
cr:
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = 0
	if E == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	Fn4955(m, c+528, E)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = e2
	er = 0
	if e2&144115183780888576 != 0 {
		av = er
		goto g
	}
	if s != 0 {
		av = er
		goto g
	}
	goto J
aI:
	h1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if h1 == 0 {
		goto ct
	}
	h2 = 96
	dZ = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, _consts[178])) = dZ | 320
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(d0)
	m.StepsLeft = b - 1
	Fn4930(m, bk, ao, d0)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = dZ
	L = 64
	goto l
ct:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(h4)
	L = 63
	goto l
cc:
	d2 = 8
	goto cd
ce:
	O = h9
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto j
ch:
	m.StepsLeft = b - 1
	Fn5416(m, G)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto k
ci:
	ed = 268435456
	goto cj
cl:
	ef = ee
	goto cm
M:
	eq = 0
	goto cq
cs:
	if s == 0 {
		goto J
	}
	av = 0
	goto g
cu:
	bK = 0
	bL = ai
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(iO) <= uint32(bK) {
		goto cw
	}
	au = *(*int32)(unsafe.Add(a, uint32(bL)))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	if ev&7335 != 0 {
		goto cx
	}
	iP = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if iP == 0 {
		goto cy
	}
cx:
	iQ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, _consts[138])) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	T = *(*int32)(unsafe.Add(a, uint32(iR)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = T
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(iS)
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if iT&64 != 0 {
		ew = 6
		goto cz
	}
	iU = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = iU + 1
	ew = 262
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ew
	iV = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(iV)
	m.StepsLeft = b - 1
	iW = Fn4965(m, T)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = iW
	ex = 0
	m.StepsLeft = b - 1
	iY = Fn4918(m, ex, ev&8+24, ex, c+568)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[156]))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+52))
	*(*int32)(unsafe.Add(a, uint32(ey)+52)) = ez + 12
	*(*int32)(unsafe.Add(a, uint32(iY)+16)) = ez
	m.StepsLeft = b - 1
	i0 = Fn4996(m, c+528)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
cy:
	bK = bK + 1
	bL = bL + 4
	goto cv
h:
	goto cu
b6:
	S = es
	goto b7
b9:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if iM&64 == 0 {
		goto h
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bE+S<<4)+8))
	if eu&100663296 == 0 {
		goto h
	}
	bI = S<<1 + 2
	bJ = bF - S
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == 0 {
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(iN) | int64(int32(uint32(eu)>>19)&192<<(uint(bI)%32)))
	bI = bI + 2
	bJ = bJ + -1
	goto cA
cw:
	i2 = *(*int32)(unsafe.Add(a, _consts[156]))
	eH = i2
	goto v
bV:
	U = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if jm&64 != 0 {
		bN = U
		goto I
	}
	jn = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = jn + 1
	bN = U
	goto I
bW:
	eD = 512
	goto bX
bQ:
	eF = C
	goto bR
bS:
	eG = C
	goto bT
cB:
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[138])) = kE
	m.StepsLeft = b - 1
	Fn4896(m, h, d, 1)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	kC = *(*int32)(unsafe.Add(a, _consts[157]))
	if kC != 0 {
		goto cD
	}
	eZ = 8452849
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = eZ
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8478582, c+160)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	kA = *(*int32)(unsafe.Add(a, _consts[157]))
	if kA != 0 {
		goto cG
	}
	eY = 8452849
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eY
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8478670, c+176)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = W
	m.StepsLeft = b - 1
	Fn5346(m, 64, 8487275, c+192)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if eV&536870912 == 0 {
		goto P
	}
	if eV&8192 == 0 {
		goto P
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[156]))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(j7+-8)))
	if eW&16384 != 0 {
		goto cF
	}
	if eW&131072 != 0 {
		goto cC
	}
P:
	m.StepsLeft = b - 1
	Fn4949(m, X)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if Y&65535 != 70 {
		goto cI
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[138])) = j9
	ka = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	Fn3509(m, ka, d, h, 64)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
cJ:
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[138])) = kf
	m.StepsLeft = b - 1
	Fn4959(m, 0)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4916(m, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	Fn3020(m, ki)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c+472)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = 11252060
	km = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = km + -1
	if l2 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4895(m, d, h)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
Q:
	if h == 0 {
		goto p
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if kw&64 != 0 {
		goto p
	}
	kx = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = kx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[157])) = e6
	*(*int32)(unsafe.Add(a, _consts[156])) = b1
	m.G0 = c + 592
	m.StepsLeft = b
	return d
R:
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jY != 72 {
		X = o
		goto d
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(jZ))))
	if j0 == 278 {
		X = o
		goto d
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if j1&32 == 0 {
		goto cK
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[156]))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+28))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(j3+-6))))
	if j4&2 != 0 {
		X = o
		goto d
	}
cK:
	m.StepsLeft = b - 1
	eU = Fn427(m, 278, o)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = eU
	X = eU
	goto d
aO:
	m.StepsLeft = b - 1
	Fn5251(m, c+424)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto R
aM:
	if t == 0 {
		X = o
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, _consts[156]))
	aw = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(jQ) <= uint32(aw) {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t+12+aw<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 1
	bS = 0
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	if bS < eL {
		goto cM
	}
	eM = bS
cN:
	bT = eM
	bU = bS
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT == 0 {
		goto cP
	}
	jR = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	bV = *(*int32)(unsafe.Add(a, uint32(jR+bU)))
	if bV == W {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bW != jS {
		goto cQ
	}
	bX = 0
	if bW == bX {
		b0 = bX
		goto S
	}
	bY = bV + 16
	bZ = W + 16
	eN = bW
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if eO != eP {
		goto cS
	}
	eQ = 1
	eR = eN + -1
	if eR != 0 {
		bY = bY + eQ
		bZ = bZ + eQ
		eN = eR
		goto cR
	}
	b0 = bX
S:
	if b0 == 0 {
		goto O
	}
cQ:
	bT = bT + -1
	bU = bU + 4
	goto cO
cM:
	eM = eL
	goto cN
cP:
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if jT&65534 == 64 {
		goto cT
	}
	eS = 4
cU:
	jU = *(*int32)(unsafe.Add(a, uint32(ax+eS)))
	*(*int32)(unsafe.Add(a, _consts[138])) = jU
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+2)))
	if jV != 0 {
		goto cV
	}
	eT = 4
cW:
	m.StepsLeft = b - 1
	Fn4964(m, W, c+568, eT)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	aw = aw + 1
	goto cL
cS:
	b0 = eO - eP
	goto S
cT:
	eS = 20
	goto cU
cV:
	eT = 5
	goto cW
cX:
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[138])) = ko
	m.StepsLeft = b - 1
	Fn4959(m, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4916(m, 0)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	Fn3020(m, kr)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c+472)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = 11252060
	kv = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = kv + -1
	goto Q
cI:
	if l2 != 0 {
		goto cX
	}
	kc = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = d
	m.StepsLeft = b - 1
	kd = Fn5225(m, kc, h, c+568)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd == 0 {
		goto cB
	}
	goto cJ
cG:
	eY = 8496501
	goto cH
cD:
	eZ = 8496501
	goto cE
}
func Fn5077(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eN, eO, eP, eQ, iI, iJ, iK, eR, a9, eS, eT, eU, eV, iL, iM, iN int64
	var eW, ba, eX, eY, eZ, e0, iO, iP, iQ, e1, e2, e3, e4, e5, iR, iS int64
	var iT, iU, e6, e7, e8, e9, fa, iV, iW, iX, fb, fc, fd, fe, ff, fg int64
	var iY, iZ, i0, fh, fi, fj, fk, i1, i2, fl, i3, i4, fm, cu, fn, fo int64
	var fp, fq, fr, i5, i6, i7, i8, fs, ft, fu, i9 int64
	var ja, t, fv, cv, jb, bb, jc, fw, fx, fy, jd, je, jf, fz, ah, ai int32
	var jg, jh, ji, fA, fB, cw, cx, jj, jk, cy, jl, jm, fC, fD, jn, bc int32
	var jo, fE, fF, jp, jq, jr, cz, fG, js, jt, ju, fH, d, cA, cB, cC int32
	var jv, jw, jx, jy, bd, jz, fI, fJ, fK, jA, be, jB, cD, fL, fM, bf int32
	var fN, aj, bg, cE, fO, fP, fQ, ak, jC, bh, cF, cG, fR, cH, fS, fT int32
	var jD, jE, fU, jF, jG, fV, jH, al, u, cI, fW, jI, i, am, j, jJ int32
	var p, bi, jK, jL, jM, jN, J, K, cJ, cK, bj, jO, fX, an, jP, fY int32
	var jQ, jR, cL, cM, cN, cO, ao, ap, jS, fZ, jT, jU, jV, jW, L, cP int32
	var N, cQ, bk, jX, f0, aq, jY, f1, jZ, j0, cR, cS, cT, cU, O, j1 int32
	var cV, cW, j2, f2, P, Q, bl, cX, j3, ar, j4, f3, j5, j6, cY, cZ int32
	var c0, c1, bm, bn, bo, f4, f5, j7, R, bp, j8, j9, c2, ka, as, kb int32
	var f6, bq, br, at, bs, au, bt, kc, kd, c3, ke, av, kf, f7, kg, kh int32
	var c4, c5, ki, aw, kj, f8, f9, bu, bv, c6, c7, ax, bw, kk, ay, kl int32
	var ga, bx, by, az, bz, bA, bB, km, aA, kn, gb, ko, kp, c8, c9, n int32
	var q, da, gc, gd, ge, gf, gg, db, dc, dd, kq, de, aB, df, gh, gi int32
	var dg, gj, kr, ks, kt, dh, ku, gk, di, gl, kv, kw, kx, ky, kz, bC int32
	var aC, bD, gm, dj, gn, gp, kA, gq, gr, dk, dl, kB, gs, dm, gt, gu int32
	var bE, gv, aD, bF, dn, gw, gx, gy, aE, kC, bG, do, dp, gz, dq, gA int32
	var gB, kD, kE, gC, kF, gD, kG, c, gE, kH, gF, bH, aF, kI, bI, kJ int32
	var gG, gH, bJ, gI, gJ, gK, bK, v, w, g, x, y, dr, aG, kK, kL int32
	var bL, kM, kN, kO, kP, kQ, ds, S, kR, kS, kT, kU, dt, z, du, A int32
	var bM, kV, gL, aH, kW, gM, kX, kY, dv, dw, bN, bO, aI, aJ, kZ, gN int32
	var k0, k1, k2, k3, dx, B, dy, C, bP, k4, gO, aK, k5, gP, k6, k7 int32
	var dz, dA, bQ, bR, T, k8, dB, dC, k9, gQ, bS, U, dD, V, la, aL int32
	var lb, gR, lc, ld, dE, dF, dG, dH, gS, le, aM, aN, aO, aP, aQ, gT int32
	var gU, lf, W, bT, lg, lh, dI, li, aR, lj, gV, aS, bU, bV, bW, aT int32
	var bX, lk, ll, dJ, lm, aU, ln, gW, lo, lp, dK, dL, lq, lr, aV, ls int32
	var gX, gY, bY, dM, bZ, dN, b0, b1, aW, b2, lt, aX, lu, gZ, aY, b3 int32
	var b4, b5, b6, b7, lv, aZ, lw, g0, lx, ly, dO, dP, X, Y, D, Z int32
	var dQ, g1, g2, g3, g4, g5, dR, dS, b8, dT, dU, lz, g6, g7, lA, lB int32
	var lC, a0, g8, b9, dV, dW, ca, g9, ha, hb, hc, dX, aa, dY, k, h int32
	var l, dZ, hd, he, lD, lE, lF, d0, hf, lG, lH, lI, ab, d1, lJ, lK int32
	var lL, lM, lN, lO, d2, a1, d3, a2, hg, lP, lQ, lR, lS, d4, d5, hh int32
	var hi, d6, d7, lT, lU, r, lV, hj, hk, cb, E, d8, F, lW, lX, lY int32
	var lZ, d9, ea, hl, hm, hn, ho, hp, l0, l1, l2, eb, hq, l3, l4, l5 int32
	var ac, ad, ae, hr, hs, l6, af, cc, l7, l8, ec, l9, ma, ht, cd, hu int32
	var ce, ag, hv, ed, mb, mc, ee, md, me, mf, mg, ef, eg, hw, eh, hx int32
	var ei, a3, cf, mh, mi, cg, ch, ej, ci, ek, el, mj, mk, ml, mm, em int32
	var en, G, H, s, eo, hy, hz, hA, hB, hC, ep, eq, er, es, mn, cj int32
	var mo, hD, hE, hF, mp, et, eu, mq, hG, hH, hI, o, hJ, mr, ms, mt int32
	var mu, mv, mw, mx, ck, my, hK, hL, hM, mz, hN, mA, mB, mC, cl, mD int32
	var hO, hP, hQ, hR, ev, a4, hS, mE, mF, mG, mH, mI, hT, mJ, mK, f int32
	var hU, hV, ew, mL, mM, cm, mN, hW, hX, hY, ex, ey, mO, hZ, h0, h1 int32
	var e, h2, mP, mQ, h3, mR, mS, mT, h4, mU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, h5, m3, m4, h6, cn, ez, eA, h7, m5, m6, h8, m7, m8, m9 int32
	var h9, na, co, nb, ia, ib, ic, nc, nd, ne, eB, id, ie, eC, eD, nf int32
	var eE, ig, ih, cp, ii, a5, cq, eF, ij, ik, il, a6, ng, cr, eG, eH int32
	var im, eI, in, io, nh, ni, ip, nj, I, iq, nk, nl, ir, a7, a8, nm int32
	var nn, no, is, it, eJ, eK, np, nq, eL, nr, ns, iu, iv, nt, cs, iw int32
	var nu, ix, nv, iy, iz, nw, iA, iB, eM, nx, ct, ny, iC, iD, iE, nz int32
	var iF, nA, iG, iH int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jq, jA, jG, jK, jT, kx, kA, kB, kR, k0, lE, lL, l1, mz, m1, m5
	_, _, _ = nc, nf, nz
	eN = 0
	ja = m.G0
	t = ja - 4128
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eN
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eN
	fv = 8
	cv = t + fv
	jb = m.G0
	bb = jb - 16
	m.G0 = bb
	jc = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	fw = Fn6949(m, jc, 1, bb+fv)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = fw
	fy = -1
af:
	m.G0 = bb + 16
	iJ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	iK = int64(*(*int32)(unsafe.Add(a, uint32(t)+16)))
	jd = 0
	je = *(*int32)(unsafe.Add(a, _consts[181]))
	if je == jd {
		goto k
	}
	jf = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if jf&1 != 0 {
		goto k
	}
	fz = 11252760
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(fz)))
	if ah == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai == 0 {
		goto g
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if jg == 1 {
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ah)))
	ji = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	fA = base.I32_div_s(jh-ji, int32(28))
	fB = 0
	cw = fB
	cx = fB
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	if uint32(jj) <= uint32(cw) {
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	cy = jk + cx
	jl = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	if uint32(fA) < uint32(jl) {
		goto g
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	if uint32(jm) <= uint32(fA) {
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cy)))
	if fC&6 != 0 {
		goto c
	}
	fD = ah + fC&-8
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+9)))
	if jn&2 == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(fD)))
	jo = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if uint32(jo) < 1024 {
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = fE & 1023
	fF = int32(uint32(fE)>>10) & 1048575
	jp = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(jp) < 524288 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn5076(m, bc, fF)
	a = m.M
	b = m.StepsLeft
c:
	cw = cw + 1
	cx = cx + 12
	goto ah
ae:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = fx
	eO = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	eP = 1000000000
	eQ = base.I64_div_u_s(eO, eP)
	*(*int64)(unsafe.Add(a, uint32(cv))) = eQ
	iI = eO - eQ*eP
	*(*uint32)(unsafe.Add(a, uint32(cv)+8)) = uint32(iI)
	fy = fx
	goto af
k:
	if fy != 0 {
		goto aj
	}
	eR = iJ*-1000000000 - iK
ak:
	fH = 0
	d = t
	a9 = eR
	cA = 1
	cB = fH
	cC = fH
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[181]))
	if jw == jv {
		eB = d
		cu = a9
		id = cA
		ie = cB
		eC = cC
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	jx = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if jx != 1 {
		goto am
	}
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))) = eS
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))) = eS
	jy = m.G0
	bd = jy - 16
	m.G0 = bd
	jz = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	fI = Fn6949(m, jz, 1, bd+8)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = fI
	fK = -1
ao:
	m.G0 = bd + 16
	iM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	iN = int64(*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))))
	if fK != 0 {
		goto ap
	}
	eW = iM*1000000000 + iN
aq:
	iF = d
	ft = eW
	fu = a9
ar:
	nA = 0
	i9 = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, _consts[186])) = i9 + fu + ft
	iG = iF
	iH = nA
as:
	m.G0 = iG + 4128
	m.StepsLeft = b
	return iH
g:
	fz = ah + 32
	goto ag
ai:
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[187]))
	cz = 2
	fG = jr + fF<<(uint(cz)%32)
	js = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(fG))) = js<<(uint(cz)%32) | 1
	jt = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = jt + -1
	ju = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[188])) = (fG - ju) >> (uint(cz) % 32)
	goto c
aj:
	eR = 0
	goto ak
A:
	m.StepsLeft = b - 1
	Fn5083(m)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = 1
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(nl)
	ir = 11252760
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ir)))
	if a7 == 0 {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if a8 == 0 {
		goto h
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if nm == 1 {
		goto h
	}
	nn = *(*int32)(unsafe.Add(a, uint32(a7)))
	no = *(*int32)(unsafe.Add(a, uint32(a8)+64))
	is = base.I32_div_s(nn-no, int32(28))
	it = 0
	eJ = it
	eK = it
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	if uint32(np) <= uint32(eJ) {
		goto h
	}
	nq = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	eL = nq + eK
	nr = *(*int32)(unsafe.Add(a, uint32(eL+4)))
	if uint32(is) < uint32(nr) {
		goto h
	}
	ns = *(*int32)(unsafe.Add(a, uint32(eL+8)))
	if uint32(ns) <= uint32(is) {
		goto d
	}
	iu = *(*int32)(unsafe.Add(a, uint32(eL)))
	if iu&6 != 0 {
		goto d
	}
	iv = a7 + iu&-8
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+9)))
	if nt&2 == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if iw != 26 {
		iy = iw
		iz = cs
		goto aw
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+17)))
	if nu&2 == 0 {
		goto d
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	iy = nv
	iz = ix
aw:
	if iy&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, iz)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
d:
	eJ = eJ + 1
	eK = eK + 12
	goto av
ax:
	I = eB
	fn = cu
	iq = eC
	goto A
z:
	eD = 1
	nf = 0
	eE = *(*int32)(unsafe.Add(a, _consts[181]))
	ig = *(*int32)(unsafe.Add(a, _consts[183]))
	if eE+eD == ig {
		goto ay
	}
	if eE == 0 {
		ip = eD
		goto az
	}
	ih = -4
	cp = *(*int32)(unsafe.Add(a, _consts[187]))
	ii = 2
	a5 = cp + 4
	cq = cp + ig<<(uint(ii)%32) + ih
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cq) <= uint32(a5) {
		goto aA
	}
	eF = a5 + -4
	ij = ih - cp + a5
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = 4
	il = ij + ik
	a6 = eF + ik
	ng = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ng&3 != 1 {
		eF = a6
		ij = il
		goto aB
	}
	cr = cq
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = cr + -4
	eH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if eH&3 == 1 {
		cr = eG
		goto aC
	}
	im = cr + 0
	if uint32(im) <= uint32(a6) {
		a5 = a6
		cq = im
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eH
	eI = il >> 2
	if uint32(eI) < 524288 {
		in = eI
		goto aD
	}
	in = eI&524287 | 524288
aD:
	io = eH & -4
	nh = *(*int32)(unsafe.Add(a, uint32(io)+4))
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = nh&-1073740801 + in<<10
	if uint32(cp+eE<<(uint(ii)%32)) < uint32(eG) {
		a5 = eF + 8
		cq = eG
		goto B
	}
aA:
	ni = *(*int32)(unsafe.Add(a, _consts[181]))
	ip = ni + 1
az:
	nj = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = ip
	*(*int32)(unsafe.Add(a, _consts[188])) = nj
ay:
	if id&ie&1 != 0 {
		d = eB
		a9 = cu
		cA = 0
		cB = eD
		cC = eC
		goto al
	}
	goto ax
am:
	jA = 0
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(be)
	jB = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, _consts[189])) = jB + be
	cD = *(*int32)(unsafe.Add(a, _consts[181]))
	fL = *(*int32)(unsafe.Add(a, _consts[183]))
	if cD+be == fL {
		goto aE
	}
	if cD == 0 {
		fU = be
		goto aF
	}
	fM = -4
	bf = *(*int32)(unsafe.Add(a, _consts[187]))
	fN = 2
	aj = bf + 4
	bg = bf + fL<<(uint(fN)%32) + fM
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bg) <= uint32(aj) {
		goto aG
	}
	cE = aj + -4
	fO = fM - bf + aj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 4
	fQ = fO + fP
	ak = cE + fP
	jC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jC&3 != 1 {
		cE = ak
		fO = fQ
		goto aH
	}
	bh = bg
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = bh + -4
	cG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cG&3 == 1 {
		bh = cF
		goto aI
	}
	fR = bh + 0
	if uint32(fR) <= uint32(ak) {
		aj = ak
		bg = fR
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG
	cH = fQ >> 2
	if uint32(cH) < 524288 {
		fS = cH
		goto aJ
	}
	fS = cH&524287 | 524288
aJ:
	fT = cG & -4
	jD = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = jD&-1073740801 + fS<<10
	if uint32(bf+cD<<(uint(fN)%32)) < uint32(cF) {
		aj = cE + 8
		bg = cF
		goto C
	}
aG:
	jE = *(*int32)(unsafe.Add(a, _consts[181]))
	fU = jE + 1
aF:
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = fU
	*(*int32)(unsafe.Add(a, _consts[188])) = jF
aE:
	jG = 0
	fV = *(*int32)(unsafe.Add(a, _consts[187]))
	jH = *(*int32)(unsafe.Add(a, _consts[183]))
	al = fV
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = al + 4
	if u == fV+jH<<2 {
		goto aK
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if cI&3 != 0 {
		al = u
		goto i
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if uint32(fW) < 3221225472 {
		al = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = fW & -1073741825
	jI = *(*int32)(unsafe.Add(a, uint32(u)))
	i = d + 8
	am = jI
	j = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	p = am
	bi = jJ
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bi&15 + -7 {
	case 0:
		bm = i
		bn = p
		bo = j
		goto D
	case 1:
		goto aM
	default:
		n = i
		q = j
	case 3:
		goto aN
	}
b:
	if q != 0 {
		goto aO
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if da == 0 {
		al = u
		goto i
	}
	gd = da
	ge = da + 4092
	gf = 1021
aP:
	gg = *(*int32)(unsafe.Add(a, uint32(ge)))
	if gg == 0 {
		al = u
		goto i
	}
	i = gd
	am = gg
	j = gf
	goto l
an:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190]))) = fJ
	eT = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	eU = 1000000000
	eV = base.I64_div_u_s(eT, eU)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))) = eV
	iL = eT - eV*eU
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))) = uint32(iL)
	fK = fJ
	goto ao
ap:
	eW = 0
	goto aq
aK:
	db = *(*int32)(unsafe.Add(a, _consts[183]))
	dc = db + -1
	dd = 4
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc != 0 {
		goto aR
	}
	kq = *(*int32)(unsafe.Add(a, _consts[183]))
	de = db
	aB = kq
	df = db << 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = *(*int32)(unsafe.Add(a, _consts[187]))
	if de == aB {
		goto aT
	}
	gi = gh + df
	dg = *(*int32)(unsafe.Add(a, uint32(gi)))
	if dg&3 != 0 {
		dh = aB
		goto E
	}
	gj = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if -1073741825 < gj {
		dh = aB
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = gj&1073741823 | 1073741824
	kr = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.StepsLeft = b - 1
	Fn5080(m, kr, d+8)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, _consts[183]))
	dh = kt
E:
	de = de + 1
	aB = dh
	df = df + 4
	goto aS
m:
	ax = c6
	bw = c7
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 0 {
		n = bu
		q = bv
		goto b
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(ax+9))))
	if kk&2 == 0 {
		goto aV
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	kl = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = kl + -1
	ga = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if -1073741824 <= ga {
		goto aW
	}
aV:
	ax = ax + 16
	bw = bw + -1
	goto aU
aN:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if ki&2 == 0 {
		n = i
		q = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = kj + -1
	f8 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if f8 < -1073741824 {
		n = i
		q = j
		goto b
	}
	f9 = f8&1073741823 | -2147483648
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = f9
	p = aw
	bi = f9
	goto aL
D:
	f4 = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if j7&4 != 0 {
		bu = bm
		bv = bo
		c6 = f4
		c7 = f5
		goto m
	}
	R = f4
	bp = f5
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		n = bm
		q = bo
		goto b
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if j8 != 12 {
		c2 = R
		goto aY
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(R)))
	c2 = j9
aY:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+9)))
	if ka&2 == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(c2)))
	kb = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = kb + -1
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if f6 < -1073741824 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = f6&1073741823 | -2147483648
	bq = bm
	br = bo
	at = R
	bs = bp
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at + 24
	bt = bs + -1
	if bt == 0 {
		i = bq
		am = as
		j = br
		goto l
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(at+32))))
	if kc != 12 {
		c3 = au
		goto aZ
	}
	kd = *(*int32)(unsafe.Add(a, uint32(au)))
	c3 = kd
aZ:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+9)))
	if ke&2 == 0 {
		at = au
		bs = bt
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(c3)))
	kf = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = kf + -1
	f7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if f7 <= -1073741825 {
		at = au
		bs = bt
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = f7&1073741823 | -2147483648
	if br != 1022 {
		c4 = bq
		c5 = br
		goto a0
	}
	m.StepsLeft = b - 1
	kg = Fn5079(m, bq)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	c4 = kg
	c5 = 0
a0:
	*(*int32)(unsafe.Add(a, uint32(c4+c5<<2)+8)) = av
	bq = c4
	br = c5 + 1
	at = au
	bs = bt
	goto n
aM:
	if bi&512 != 0 {
		n = i
		q = j
		goto b
	}
	if bi&128 == 0 {
		ao = i
		ap = j
		goto G
	}
	m.StepsLeft = b - 1
	jK = Fn3187(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	jN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	J = i
	K = j
	cJ = jN
	cK = jM
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 0 {
		ao = J
		ap = K
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cK)))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+9)))
	if jO&2 == 0 {
		cN = J
		cO = K
		goto H
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = fX | 65536
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fX&131072 != 0 {
		goto a2
	}
	jP = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = jP + -1
a2:
	fY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if fY < -1073741824 {
		cN = J
		cO = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fY&1073741823 | -2147483648
	if K != 1022 {
		cL = J
		cM = K
		goto a3
	}
	m.StepsLeft = b - 1
	jQ = Fn5079(m, J)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	cL = jQ
	cM = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(cL+cM<<2)+8)) = an
	cN = cL
	cO = cM + 1
H:
	J = cN
	K = cO
	cJ = cJ + -2
	cK = cK + 32
	goto a1
G:
	jS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(jS)+88))
	if fZ != 1508 {
		goto a4
	}
	m.StepsLeft = b - 1
	jT = Fn3186(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	jW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	L = ao
	cP = jW
	N = ap
	cQ = jV
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP == 0 {
		n = L
		q = N
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+9)))
	if jX&2 == 0 {
		cT = L
		cU = N
		goto I
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = f0 | 131072
	aq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if f0&65536 != 0 {
		goto a6
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = jY + -1
a6:
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if f1 < -1073741824 {
		cT = L
		cU = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = f1&1073741823 | -2147483648
	if N != 1022 {
		cR = L
		cS = N
		goto a7
	}
	m.StepsLeft = b - 1
	jZ = Fn5079(m, L)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	cR = jZ
	cS = 0
a7:
	*(*int32)(unsafe.Add(a, uint32(cR+cS<<2)+8)) = aq
	cT = cR
	cU = cS + 1
I:
	L = cT
	cP = cP + -1
	N = cU
	cQ = cQ + 16
	goto a5
a:
	m.StepsLeft = b
	return 0
a4:
	m.StepsLeft = b - 1
	O = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	if O == 0 {
		bu = ao
		bv = ap
		c6 = cV
		c7 = cW
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j2 + -1
	f2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if f2 < -1073741824 {
		bu = ao
		bv = ap
		c6 = cV
		c7 = cW
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = f2&1073741823 | -2147483648
	P = ao
	Q = ap
	bl = cV
	cX = cW
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX == 0 {
		bm = P
		bn = O
		bo = Q
		goto D
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+9))))
	if j3&2 == 0 {
		c0 = P
		c1 = Q
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bl)))
	j4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = j4 + -1
	f3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if f3 < -1073741824 {
		c0 = P
		c1 = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = f3&1073741823 | -2147483648
	if Q != 1022 {
		cY = P
		cZ = Q
		goto a9
	}
	m.StepsLeft = b - 1
	j5 = Fn5079(m, P)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	cY = j5
	cZ = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(cY+cZ<<2)+8)) = ar
	c0 = cY
	c1 = cZ + 1
J:
	P = c0
	Q = c1
	bl = bl + 16
	cX = cX + -1
	goto a8
F:
	R = R + 24
	bp = bp + -1
	goto aX
aW:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ga&1073741823 | -2147483648
	bx = bu
	by = bv
	az = ax
	bz = bw
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = az + 16
	bB = bz + -1
	if bB == 0 {
		i = bx
		am = ay
		j = by
		goto l
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(az+25))))
	if km&2 == 0 {
		az = bA
		bz = bB
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bA)))
	kn = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = kn + -1
	gb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if gb <= -1073741825 {
		az = bA
		bz = bB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = gb&1073741823 | -2147483648
	if by != 1022 {
		c8 = bx
		c9 = by
		goto ba
	}
	m.StepsLeft = b - 1
	ko = Fn5079(m, bx)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	c8 = ko
	c9 = 0
ba:
	*(*int32)(unsafe.Add(a, uint32(c8+c9<<2)+8)) = aA
	bx = c8
	by = c9 + 1
	az = bA
	bz = bB
	goto o
aO:
	gc = q + -1
	gd = n
	ge = n + gc<<2 + 8
	gf = gc
	goto aP
aT:
	kx = 0
	ky = *(*int32)(unsafe.Add(a, _consts[181]))
	kz = *(*int32)(unsafe.Add(a, _consts[188]))
	bC = ky
	aC = 4
	bD = kz
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB<<2 == aC {
		goto bc
	}
	gm = gh + aC
	dj = *(*int32)(unsafe.Add(a, uint32(gm)))
	if dj&3 != 0 {
		dk = bC
		dl = bD
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if 1073741823 < uint32(gn) {
		dk = bC
		dl = bD
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = gn & 1023
	gp = 2
	*(*int32)(unsafe.Add(a, uint32(gm))) = bD<<(uint(gp)%32) | 1
	kA = 0
	gq = bC + -1
	*(*int32)(unsafe.Add(a, _consts[181])) = gq
	gr = aC >> (uint(gp) % 32)
	*(*int32)(unsafe.Add(a, _consts[188])) = gr
	dk = gq
	dl = gr
K:
	bC = dk
	aC = aC + 4
	bD = dl
	goto bb
aR:
	ku = *(*int32)(unsafe.Add(a, _consts[187]))
	gk = ku + dd
	di = *(*int32)(unsafe.Add(a, uint32(gk)))
	if di&3 != 0 {
		goto L
	}
	gl = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if -1073741825 < gl {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = gl&1073741823 | 1073741824
	kv = *(*int32)(unsafe.Add(a, uint32(gk)))
	m.StepsLeft = b - 1
	Fn5080(m, kv, d+8)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
L:
	dc = dc + -1
	dd = dd + 4
	goto aQ
bc:
	kB = 0
	gs = 1
	dm = *(*int32)(unsafe.Add(a, _consts[181]))
	gt = *(*int32)(unsafe.Add(a, _consts[183]))
	if dm+gs == gt {
		goto bd
	}
	if dm == 0 {
		gC = gs
		goto be
	}
	gu = -4
	bE = *(*int32)(unsafe.Add(a, _consts[187]))
	gv = 2
	aD = bE + 4
	bF = bE + gt<<(uint(gv)%32) + gu
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bF) <= uint32(aD) {
		goto bf
	}
	dn = aD + -4
	gw = gu - bE + aD
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 4
	gy = gw + gx
	aE = dn + gx
	kC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if kC&3 != 1 {
		dn = aE
		gw = gy
		goto bg
	}
	bG = bF
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = bG + -4
	dp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dp&3 == 1 {
		bG = do
		goto bh
	}
	gz = bG + 0
	if uint32(gz) <= uint32(aE) {
		aD = aE
		bF = gz
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dp
	dq = gy >> 2
	if uint32(dq) < 524288 {
		gA = dq
		goto bi
	}
	gA = dq&524287 | 524288
bi:
	gB = dp & -4
	kD = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = kD&-1073740801 + gA<<10
	if uint32(bE+dm<<(uint(gv)%32)) < uint32(do) {
		aD = dn + 8
		bF = do
		goto M
	}
bf:
	kE = *(*int32)(unsafe.Add(a, _consts[181]))
	gC = kE + 1
be:
	kF = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = gC
	*(*int32)(unsafe.Add(a, _consts[188])) = kF
bd:
	gD = 0
	kG = *(*int32)(unsafe.Add(a, _consts[183]))
	c = d
	ba = a9
	gE = cA
	kH = cB
	gF = cC
	bH = gD
	aF = gD
	kI = kG
	bI = 1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == kI {
		goto bk
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[187]))
	gG = 2
	gH = kJ + bI<<(uint(gG)%32)
	bJ = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = bJ | gG
	gI = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if gI&-1073741824 != 1073741824 {
		g6 = bH
		g7 = aF
		goto N
	}
	gJ = gI & 1073741823
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = gJ
	gK = 0
	bK = gK
	v = gJ
	w = gK
	g = bJ
	x = c + 8
	y = bH
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = v & 15
	switch dr + -7 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	lq = base.B2i32(dr != 10)
	if dr != 10 {
		goto p
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if lr&2 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ls + 1
	gX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if gX&-1073741824 != 1073741824 {
		goto p
	}
	gY = gX & 1073741823
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = gY
	v = gY
	g = aV
	goto O
bk:
	lA = 0
	lB = *(*int32)(unsafe.Add(a, _consts[181]))
	if lB == lA {
		goto bn
	}
	lC = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[183]))
	if bH == lC {
		f = c
		fc = ba
		hU = gE
		hV = kH
		ew = aF
		goto P
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[187]))
	b9 = g8 + 4
	dV = 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 != dV {
		goto bp
	}
	dW = 1
	ca = aF
	g9 = g8
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dW == a0 {
		goto br
	}
	ha = g9 + 4
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = 3
	if hb&hc != hc {
		hR = ca
		goto bs
	}
	dX = 0
	aa = dX
	dY = dX
	k = dX
	h = hb & -4
	l = c + 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dY&1 == 0 {
		goto R
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 1073741823 < uint32(dZ) {
		goto S
	}
	if dZ&1073740800 == 0 {
		goto S
	}
	hd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = hd & 1023
	he = int32(uint32(hd)>>10) & 1048575
	lD = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(lD) < 524288 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn5076(m, h, he)
	a = m.M
	b = m.StepsLeft
R:
	ab = aa + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch d1&15 + -7 {
	case 0:
		ac = k
		ad = h
		ae = l
		goto j
	case 1:
		goto bu
	default:
		G = ab
		H = k
		s = l
	}
e:
	if H != 0 {
		goto bv
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if eo == 0 {
		goto bw
	}
	hz = 1021
	hA = eo + 4092
	hB = eo
bx:
	hC = *(*int32)(unsafe.Add(a, uint32(hA)))
	if hC != 0 {
		aa = G
		dY = 1
		k = hz
		h = hC
		l = hB
		goto Q
	}
bw:
	hR = ca - G
bs:
	dW = dW + 1
	ca = hR
	g9 = ha
	goto bq
N:
	bH = g6
	aF = g7
	bI = bI + 1
	goto bj
T:
	g6 = Z
	g7 = X + aF
	goto N
q:
	lz = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	bK = dR
	v = lz
	w = dS
	g = b8
	x = dT
	y = dU
	goto O
f:
	if Y != 0 {
		goto by
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if dQ == 0 {
		goto T
	}
	g2 = dQ + 4092
	g3 = 1021
	g4 = dQ
bz:
	g5 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if g5 == 0 {
		goto T
	}
	dR = X
	dS = g3
	b8 = g5
	dT = g4
	dU = Z
	goto q
r:
	aW = dM
	b2 = dN
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == 0 {
		X = bY
		Y = bZ
		D = b0
		Z = b1
		goto f
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(aW+9))))
	if lt&2 == 0 {
		goto bB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	lu = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = lu + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if gZ&-1073741824 == 1073741824 {
		goto bC
	}
bB:
	aW = aW + 16
	b2 = b2 + -1
	goto bA
s:
	gT = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if lf&4 != 0 {
		bY = aM
		dM = gT
		bZ = aN
		dN = gU
		b0 = aP
		b1 = aQ
		goto r
	}
	W = gT
	bT = gU
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT == 0 {
		X = aM
		Y = aN
		D = aP
		Z = aQ
		goto f
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if lg != 12 {
		dI = W
		goto bE
	}
	lh = *(*int32)(unsafe.Add(a, uint32(W)))
	dI = lh
bE:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+9)))
	if li&2 == 0 {
		goto U
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dI)))
	lj = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = lj + 1
	gV = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if gV&-1073741824 != 1073741824 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gV & 1073741823
	aS = W
	bU = aN
	bV = bT
	bW = aP
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aS + 24
	bX = bV + -1
	if bX == 0 {
		dR = aM
		dS = bU
		b8 = aR
		dT = bW
		dU = aQ
		goto q
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(aS+32))))
	if lk != 12 {
		dJ = aT
		goto bF
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aT)))
	dJ = ll
bF:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+9)))
	if lm&2 == 0 {
		aS = aT
		bV = bX
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ln = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ln + 1
	gW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if gW&-1073741824 != 1073741824 {
		aS = aT
		bV = bX
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gW & 1073741823
	if bU != 1022 {
		dK = bU
		dL = bW
		goto bG
	}
	m.StepsLeft = b - 1
	lo = Fn5079(m, bW)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	dK = 0
	dL = lo
bG:
	*(*int32)(unsafe.Add(a, uint32(dL+dK<<2)+8)) = aU
	aS = aT
	bU = dK + 1
	bV = bX
	bW = dL
	goto t
bl:
	gS = bK + 1
	if 1023 < uint32(v) {
		aM = gS
		aN = w
		aO = g
		aP = x
		aQ = y
		goto s
	}
	m.StepsLeft = b - 1
	Fn5081(m, g)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	aM = gS
	aN = w
	aO = g
	aP = x
	aQ = y
	goto s
bm:
	aG = bK + 1
	if v&512 != 0 {
		X = aG
		Y = w
		D = x
		Z = y
		goto f
	}
	if 1023 < uint32(v) {
		bL = v
		goto bH
	}
	m.StepsLeft = b - 1
	Fn5081(m, g)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = kL
bH:
	if bL&256 != 0 {
		ds = bL
		S = y
		goto V
	}
	kM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+8))
	if kN != 2 {
		goto bI
	}
	kO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+188))
	if kP == 0 {
		ds = bL
		S = y
		goto V
	}
bI:
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ds = kQ
	S = 1
V:
	if ds&128 == 0 {
		aI = w
		aJ = x
		goto W
	}
	m.StepsLeft = b - 1
	kR = Fn3188(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	dt = kU
	z = w
	du = kT
	A = x
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 0 {
		aI = z
		aJ = A
		goto W
	}
	bM = *(*int32)(unsafe.Add(a, uint32(du)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+9)))
	if kV&2 == 0 {
		bN = z
		bO = A
		goto u
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if gL&65536 == 0 {
		bN = z
		bO = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = gL & -196609
	aH = *(*int32)(unsafe.Add(a, uint32(bM)))
	kW = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = kW + 1
	gM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gM&-1073741824 != 1073741824 {
		bN = z
		bO = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = gM & 1073741823
	if z != 1022 {
		dv = z
		dw = A
		goto bK
	}
	m.StepsLeft = b - 1
	kX = Fn5079(m, A)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	dv = 0
	dw = kX
bK:
	*(*int32)(unsafe.Add(a, uint32(dw+dv<<2)+8)) = aH
	bN = dv + 1
	bO = dw
u:
	dt = dt + -1
	z = bN
	du = du + 16
	A = bO
	goto bJ
W:
	kZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(kZ)+88))
	if gN != 1508 {
		goto bL
	}
	m.StepsLeft = b - 1
	k0 = Fn3186(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	dx = k3
	B = aI
	dy = k2
	C = aJ
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx == 0 {
		X = aG
		Y = B
		D = C
		Z = S
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dy)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+9)))
	if k4&2 == 0 {
		bQ = B
		bR = C
		goto v
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if gO&131072 == 0 {
		bQ = B
		bR = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = gO & -196609
	aK = *(*int32)(unsafe.Add(a, uint32(bP)))
	k5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = k5 + 1
	gP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if gP&-1073741824 != 1073741824 {
		bQ = B
		bR = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gP & 1073741823
	if B != 1022 {
		dz = B
		dA = C
		goto bN
	}
	m.StepsLeft = b - 1
	k6 = Fn5079(m, C)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	dz = 0
	dA = k6
bN:
	*(*int32)(unsafe.Add(a, uint32(dA+dz<<2)+8)) = aK
	bQ = dz + 1
	bR = dA
v:
	dx = dx + -1
	B = bQ
	dy = dy + 16
	C = bR
	goto bM
bL:
	m.StepsLeft = b - 1
	T = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	if T == 0 {
		bY = aG
		dM = dB
		bZ = aI
		dN = dC
		b0 = aJ
		b1 = S
		goto r
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k9 + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if gQ&-1073741824 != 1073741824 {
		bY = aG
		dM = dB
		bZ = aI
		dN = dC
		b0 = aJ
		b1 = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = gQ & 1073741823
	bS = dB
	U = aI
	dD = dC
	V = aJ
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dD == 0 {
		aM = aG
		aN = U
		aO = T
		aP = V
		aQ = S
		goto s
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bS+9))))
	if la&2 == 0 {
		dG = U
		dH = V
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bS)))
	lb = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = lb + 1
	gR = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if gR&-1073741824 != 1073741824 {
		dG = U
		dH = V
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = gR & 1073741823
	if U != 1022 {
		dE = U
		dF = V
		goto bP
	}
	m.StepsLeft = b - 1
	lc = Fn5079(m, V)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	dE = 0
	dF = lc
bP:
	*(*int32)(unsafe.Add(a, uint32(dF+dE<<2)+8)) = aL
	dG = dE + 1
	dH = dF
X:
	bS = bS + 16
	U = dG
	dD = dD + -1
	V = dH
	goto bO
U:
	W = W + 24
	bT = bT + -1
	goto bD
p:
	X = bK + lq
	Y = w
	D = x
	Z = y
	goto f
bC:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = gZ & 1073741823
	aY = aW
	b3 = bZ
	b4 = b2
	b5 = b0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = aY + 16
	b7 = b4 + -1
	if b7 == 0 {
		dR = bY
		dS = b3
		b8 = aX
		dT = b5
		dU = b1
		goto q
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(aY+25))))
	if lv&2 == 0 {
		aY = b6
		b4 = b7
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	lw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lw + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if g0&-1073741824 != 1073741824 {
		aY = b6
		b4 = b7
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = g0 & 1073741823
	if b3 != 1022 {
		dO = b3
		dP = b5
		goto bQ
	}
	m.StepsLeft = b - 1
	lx = Fn5079(m, b5)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	dO = 0
	dP = lx
bQ:
	*(*int32)(unsafe.Add(a, uint32(dP+dO<<2)+8)) = aZ
	aY = b6
	b3 = dO + 1
	b4 = b7
	b5 = dP
	goto w
by:
	g1 = Y + -1
	g2 = D + g1<<2 + 8
	g3 = g1
	g4 = D
	goto bz
P:
	m.StepsLeft = b - 1
	Fn5084(m, f+8)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))) = fd
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = fd
	mM = m.G0
	cm = mM - 16
	m.G0 = cm
	mN = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	hW = Fn6949(m, mN, 1, cm+8)
	a = m.M
	b = m.StepsLeft
	if hW == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = hW
	hY = -1
bS:
	m.G0 = cm + 16
	iZ = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))))
	i0 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	ex = a0 + -1
	ey = 4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[187]))
	if ex == mO {
		goto bU
	}
	h0 = hZ + ey
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if h1&3 != 2 {
		goto x
	}
	e = h1 & -4
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch h2&15 + -7 {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
x:
	ex = ex + -1
	ey = ey + 4
	goto bT
bn:
	m.StepsLeft = b - 1
	Fn5084(m, c+8)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = 0
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(mK)
	I = c
	fn = ba
	iq = gF
	goto A
bp:
	ev = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ev&3 != 2 {
		goto Y
	}
	a4 = ev & -4
	hS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if hS&271 != 8 {
		goto Y
	}
	mE = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+8))
	if mF != 2 {
		goto bX
	}
	mG = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+188))
	if mH == 0 {
		goto bY
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(b9))) = ev | 3
	mI = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	hT = mI | -1073741824
bZ:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = hT
Y:
	b9 = b9 + 4
	dV = dV + 1
	goto bo
br:
	eX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = eX
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = eX
	mn = m.G0
	cj = mn - 16
	m.G0 = cj
	mo = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	hD = Fn6949(m, mo, 1, cj+8)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = hD
	hF = -1
b1:
	m.G0 = cj + 16
	iP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	iQ = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))))
	if hF != 0 {
		goto b2
	}
	e1 = iP*-1000000000 - iQ
b3:
	mp = *(*int32)(unsafe.Add(a, _consts[192]))
	if mp != 0 {
		goto b4
	}
	et = a0 + -1
	eu = 4
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et == 0 {
		goto Z
	}
	mq = *(*int32)(unsafe.Add(a, _consts[187]))
	hG = mq + eu
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = 3
	if hH&hI != hI {
		goto aa
	}
	o = hH & -4
	*(*int32)(unsafe.Add(a, uint32(hG))) = o
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hJ&256 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hJ | 256
	mr = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mr + 1
	ms = *(*int32)(unsafe.Add(a, uint32(o)+20))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+8))
	m.StepsLeft = b - 1
	m.T0[mt].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mv + -1
aa:
	et = et + -1
	eu = eu + 4
	goto b5
y:
	aa = ep
	dY = 1
	k = eq
	h = er
	l = es
	goto Q
ab:
	a3 = hw
	cf = hx
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 0 {
		G = ab
		H = eh
		s = ei
		goto e
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(a3+9))))
	if mh&2 != 0 {
		goto b7
	}
	a3 = a3 + 16
	cf = cf + -1
	goto b6
j:
	hr = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hs = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if l6&4 != 0 {
		hw = hr
		eh = ac
		hx = hs
		ei = ae
		goto ab
	}
	af = hr
	cc = hs
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == 0 {
		G = ab
		H = ac
		s = ae
		goto e
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(af+8))))
	if l7 != 12 {
		ec = af
		goto b9
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(af)))
	ec = l8
b9:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+9)))
	if l9&2 == 0 {
		goto ca
	}
	ma = *(*int32)(unsafe.Add(a, uint32(ec)))
	ht = af
	cd = ac
	hu = cc
	ce = ae
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = ht + 24
	hv = hu
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = hv + -1
	if ed == 0 {
		ep = ab
		eq = cd
		er = ma
		es = ce
		goto y
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	if mb != 12 {
		ee = ag
		goto cd
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ag)))
	ee = mc
cd:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+9)))
	if md&2 == 0 {
		ag = ag + 24
		hv = ed
		goto cc
	}
	me = *(*int32)(unsafe.Add(a, uint32(ee)))
	if cd != 1022 {
		ef = cd
		eg = ce
		goto ce
	}
	m.StepsLeft = b - 1
	mf = Fn5079(m, ce)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	ef = 0
	eg = mf
ce:
	*(*int32)(unsafe.Add(a, uint32(eg+ef<<2)+8)) = me
	ht = ag + 0
	cd = ef + 1
	hu = ed
	ce = eg
	goto cb
bu:
	if d1&512 != 0 {
		G = ab
		H = k
		s = l
		goto e
	}
	if d1&128 == 0 {
		d6 = k
		d7 = l
		goto ac
	}
	m.StepsLeft = b - 1
	lL = Fn3188(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	d2 = lO
	a1 = k
	d3 = lN
	a2 = l
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d2 == 0 {
		d6 = a1
		d7 = a2
		goto ac
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d3)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+9)))
	if lP&2 == 0 {
		hh = a1
		hi = a2
		goto cg
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(hg)))
	if a1 != 1022 {
		d4 = a1
		d5 = a2
		goto ch
	}
	m.StepsLeft = b - 1
	lR = Fn5079(m, a2)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	d4 = 0
	d5 = lR
ch:
	*(*int32)(unsafe.Add(a, uint32(d5+d4<<2)+8)) = lQ
	hh = d4 + 1
	hi = d5
cg:
	d2 = d2 + -1
	a1 = hh
	d3 = d3 + 16
	a2 = hi
	goto cf
S:
	if dZ&15 != 10 {
		G = aa
		H = k
		s = l
		goto e
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if lJ&2 == 0 {
		G = aa
		H = k
		s = l
		goto e
	}
	lK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ep = aa
	eq = k
	er = lK
	es = l
	goto y
bt:
	lE = 0
	lF = *(*int32)(unsafe.Add(a, _consts[187]))
	d0 = 2
	hf = lF + he<<(uint(d0)%32)
	lG = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(hf))) = lG<<(uint(d0)%32) | 1
	lH = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = lH + -1
	lI = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[188])) = (hf - lI) >> (uint(d0) % 32)
	goto R
ac:
	lT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+88))
	m.StepsLeft = b - 1
	r = m.T0[lU].(func(*base.Module, int32, int32, int32) int32)(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	if r == 0 {
		hw = hj
		eh = d6
		hx = hk
		ei = d7
		goto ab
	}
	cb = hj
	E = d6
	d8 = hk
	F = d7
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8 == 0 {
		goto cj
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(cb+9))))
	if lW&2 == 0 {
		hl = E
		hm = F
		goto ck
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cb)))
	if E != 1022 {
		d9 = E
		ea = F
		goto cl
	}
	m.StepsLeft = b - 1
	lY = Fn5079(m, F)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	d9 = 0
	ea = lY
cl:
	*(*int32)(unsafe.Add(a, uint32(ea+d9<<2)+8)) = lX
	hl = d9 + 1
	hm = ea
ck:
	cb = cb + 16
	E = hl
	d8 = d8 + -1
	F = hm
	goto ci
cj:
	hn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 1073741823 < uint32(hn) {
		ac = E
		ad = r
		ae = F
		goto j
	}
	if hn&1073740800 == 0 {
		ac = E
		ad = r
		ae = F
		goto j
	}
	ho = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ho & 1023
	hp = int32(uint32(ho)>>10) & 1048575
	l0 = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(l0) < 524288 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn5076(m, r, hp)
	a = m.M
	b = m.StepsLeft
cn:
	ac = E
	ad = r
	ae = F
	goto j
cm:
	l1 = 0
	l2 = *(*int32)(unsafe.Add(a, _consts[187]))
	eb = 2
	hq = l2 + hp<<(uint(eb)%32)
	l3 = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(hq))) = l3<<(uint(eb)%32) | 1
	l4 = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = l4 + -1
	l5 = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[188])) = (hq - l5) >> (uint(eb) % 32)
	goto cn
ca:
	af = af + 24
	cc = cc + -1
	goto b8
b7:
	mi = *(*int32)(unsafe.Add(a, uint32(a3)))
	cg = a3
	ch = eh
	ej = cf
	ci = ei
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = ej + -1
	if ek == 0 {
		ep = ab
		eq = ch
		er = mi
		es = ci
		goto y
	}
	el = cg + 16
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cg+25))))
	if mj&2 == 0 {
		cg = el
		ej = ek
		goto ad
	}
	mk = *(*int32)(unsafe.Add(a, uint32(el)))
	if ch != 1022 {
		em = ch
		en = ci
		goto co
	}
	m.StepsLeft = b - 1
	ml = Fn5079(m, ci)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	em = 0
	en = ml
co:
	*(*int32)(unsafe.Add(a, uint32(en+em<<2)+8)) = mk
	cg = el
	ch = em + 1
	ej = ek
	ci = en
	goto ad
bv:
	hy = H + -1
	hz = hy
	hA = s + hy<<2 + 8
	hB = s
	goto bx
b0:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = hE
	eY = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	eZ = 1000000000
	e0 = base.I64_div_u_s(eY, eZ)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = e0
	iO = eY - e0*eZ
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = uint32(iO)
	hF = hE
	goto b1
b2:
	e1 = 0
	goto b3
Z:
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = e2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = e2
	mx = m.G0
	ck = mx - 16
	m.G0 = ck
	my = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	hK = Fn6949(m, my, 1, ck+8)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = hK
	hM = -1
cq:
	m.G0 = ck + 16
	mz = 0
	iS = *(*int64)(unsafe.Add(a, _consts[193]))
	iT = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	iU = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))))
	if hM != 0 {
		goto cr
	}
	e6 = iT*1000000000 + iU
cs:
	*(*int64)(unsafe.Add(a, _consts[193])) = iS + e1 + e6
	hN = 1
	mA = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	if mA != hN {
		f = c
		fc = ba
		hU = gE
		hV = hN
		ew = ca
		goto P
	}
	m.StepsLeft = b - 1
	Fn5083(m)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	e7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = e7
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = e7
	mC = m.G0
	cl = mC - 16
	m.G0 = cl
	mD = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	hO = Fn6949(m, mD, 1, cl+8)
	a = m.M
	b = m.StepsLeft
	if hO == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = hO
	hQ = -1
cu:
	m.G0 = cl + 16
	iW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	iX = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))))
	if hQ != 0 {
		goto cv
	}
	fb = iW*1000000000 + iX
cw:
	iF = c
	ft = fb
	fu = ba
	goto ar
b4:
	m.StepsLeft = b - 1
	Fn5082(m)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto Z
cp:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = hL
	e3 = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	e4 = 1000000000
	e5 = base.I64_div_u_s(e3, e4)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = e5
	iR = e3 - e5*e4
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = uint32(iR)
	hM = hL
	goto cq
cr:
	e6 = 0
	goto cs
ct:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = hP
	e8 = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	e9 = 1000000000
	fa = base.I64_div_u_s(e8, e9)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = fa
	iV = e8 - fa*e9
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = uint32(iV)
	hQ = hP
	goto cu
cv:
	fb = 0
	goto cw
bY:
	hT = hS | 256
	goto bZ
bR:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190]))) = hX
	fe = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	ff = 1000000000
	fg = base.I64_div_u_s(fe, ff)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = fg
	iY = fe - fg*ff
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))) = uint32(iY)
	hY = hX
	goto bS
bU:
	h6 = hZ + 4
	cn = h6
	ez = a0<<2 + -4
	eA = h6
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ez == 0 {
		goto cy
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if h7&3 != 2 {
		goto cz
	}
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[188]))
	h8 = 2
	*(*int32)(unsafe.Add(a, uint32(cn))) = m6<<(uint(h8)%32) | 1
	m7 = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[181])) = m7 + -1
	m8 = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[188])) = (eA - m8) >> (uint(h8) % 32)
	m.StepsLeft = b - 1
	Fn5416(m, h7&-4)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
cz:
	h9 = 4
	cn = cn + h9
	ez = ez + -4
	eA = eA + h9
	goto cx
bV:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h2&-32 | 17
	m.StepsLeft = b - 1
	Fn5251(m, e)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	goto x
bW:
	mP = *(*int32)(unsafe.Add(a, _consts[195]))
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h3 = 2
	*(*int32)(unsafe.Add(a, uint32(mP+mQ<<(uint(h3)%32)))) = e | 1
	mR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = mR&-32 | 17
	mS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = e - mT | h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h4&512 != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h4 | 512
	mU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = mU + 1
	mV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	m.StepsLeft = b - 1
	m.T0[mW].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = mY + -1
cA:
	mZ = *(*int32)(unsafe.Add(a, _consts[195]))
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m1 = 592
	m2 = *(*int32)(unsafe.Add(a, _consts[196]))
	h5 = 1
	*(*int32)(unsafe.Add(a, uint32(mZ+m0<<2))) = m2<<(uint(h5)%32) | h5
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[196])) = m3
	goto x
cy:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))) = fh
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = fh
	na = m.G0
	co = na - 16
	m.G0 = co
	nb = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	ia = Fn6949(m, nb, 1, co+8)
	a = m.M
	b = m.StepsLeft
	if ia == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = ia
	ic = -1
cC:
	m.G0 = co + 16
	nc = 0
	nd = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, _consts[197])) = nd + ew
	i2 = *(*int64)(unsafe.Add(a, _consts[198]))
	if hY != 0 {
		goto cD
	}
	fl = i0*-1000000000 - iZ
cE:
	i3 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	i4 = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))))
	if ic != 0 {
		goto cF
	}
	fm = i3*1000000000 + i4
cG:
	*(*int64)(unsafe.Add(a, _consts[198])) = i2 + fl + fm
	ne = 0
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(ne)
	eB = f
	cu = fc
	id = hU
	ie = hV
	eC = ew + gF
	goto z
cB:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190]))) = ib
	fi = *(*int64)(unsafe.Add(a, uint32(co)+8))
	fj = 1000000000
	fk = base.I64_div_u_s(fi, fj)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = fk
	i1 = fi - fk*fj
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))) = uint32(i1)
	ic = ib
	goto cC
cD:
	fl = 0
	goto cE
cF:
	fm = 0
	goto cG
au:
	iA = 0
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(iA)
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = fo
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = fo
	iB = 8
	eM = I + iB
	nx = m.G0
	ct = nx - 16
	m.G0 = ct
	ny = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	iC = Fn6949(m, ny, 1, ct+iB)
	a = m.M
	b = m.StepsLeft
	if iC == iA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = iC
	iE = -1
cI:
	m.G0 = ct + 16
	nz = 0
	i6 = *(*int64)(unsafe.Add(a, _consts[186]))
	i7 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	i8 = int64(*(*int32)(unsafe.Add(a, uint32(I)+16)))
	if iE != 0 {
		goto cJ
	}
	fs = i7*1000000000 + i8
cK:
	*(*int64)(unsafe.Add(a, _consts[186])) = i6 + fn + fs
	iG = I
	iH = iq
	goto as
h:
	ir = a7 + 32
	goto at
cH:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = iD
	fp = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	fq = 1000000000
	fr = base.I64_div_u_s(fp, fq)
	*(*int64)(unsafe.Add(a, uint32(eM))) = fr
	i5 = fp - fr*fq
	*(*uint32)(unsafe.Add(a, uint32(eM)+8)) = uint32(i5)
	iE = iD
	goto cI
cJ:
	fs = 0
	goto cK
}
func Fn5221(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, fO, bL, fP, ag, fQ, cW, fR, fS, bM, cX, cY, fT, fU, fV, cZ int32
	var fW, fX, c0, c1, fY, c2, fZ, f0, f1, c3, f2, f3, c4, c5, f4, f5 int32
	var f6, c6, f7, f8, f9, aP, c7, c8, bN, c9, da, ga, gb, aQ, bO, K int32
	var bP, aR, gc, bQ, gd, ge, gf, ah, db, gg, ai, gh, gi, gj, dc, dd int32
	var gk, de, gl, df, dg, gm, dh, di, gn, gp, dj, aj, dk, dl, d, f int32
	var aS, aT, dm, gq, gr, dn, ak, k, C, bR, do, dp, dq, L, bS, aU int32
	var gs, bT, gt, gu, gv, al, dr, gw, aV, gx, ds, dt, du, dv, gy, gz int32
	var gA, dw, gB, dx, dy, bU, gC, N, aW, l, bV, aX, dz, dA, dB, dC int32
	var O, bW, aY, gD, bX, gE, gF, gG, am, dD, gH, aZ, gI, dE, gJ, gK int32
	var gL, dF, gM, gN, gO, dG, dH, dI, gP, gQ, bY, P, a0, gR, bZ, dJ int32
	var dK, dL, n, D, o, an, ao, dM, dN, dO, Q, b0, a1, gS, b1, gT int32
	var gU, gV, ap, dP, gW, a2, gX, dQ, gY, gZ, g0, dR, g1, g2, g3, b2 int32
	var g4, g5, g6, b3, a3, g7, dS, g8, g9, ha, hb, b4, p, a4, hc, b5 int32
	var dT, dU, dV, dW, dX, dY, dZ, hd, d0, aq, q, b6, d1, d2, he, R int32
	var a5, E, a6, hf, b7, hg, hh, hi, ar, d3, hj, a7, hk, d4, d5, d6 int32
	var d7, hl, hm, hn, d8, ho, d9, ea, b8, hp, S, r, a8, b9, a9, eb int32
	var ec, ed, hq, T, ba, bb, hr, ca, hs, ht, hu, as, ee, hv, bc, hw int32
	var ef, hx, hy, hz, eg, hA, hB, hC, eh, ei, ej, hD, hE, cb, U, bd int32
	var hF, cc, ek, el, em, s, F, t, at, au, en, eo, hG, V, be, bf int32
	var hH, cd, hI, hJ, hK, av, ep, hL, bg, hM, eq, hN, hO, hP, er, hQ int32
	var hR, hS, ce, hT, hU, hV, cf, bh, hW, es, hX, hY, hZ, h0, cg, u int32
	var bi, h1, ch, et, eu, ev, ew, ex, ey, ez, h2, eA, aw, v, G, ci int32
	var eB, eC, eD, W, cj, bj, h3, ck, h4, h5, h6, ax, eE, h7, bk, h8 int32
	var eF, eG, eH, cl, eI, ay, h9, ia, ib, cm, ic, id, eJ, ie, eK, eL int32
	var cn, ig, X, bl, g, co, bm, eM, eN, eO, eP, Y, cp, bn, ih, cq int32
	var ii, ij, ik, az, eQ, il, bo, im, cr, aA, in, io, ip, cs, iq, ir int32
	var eR, is, it, iu, eS, eT, eU, iv, iw, ct, Z, bp, ix, cu, eV, eW int32
	var eX, w, H, h, aB, aC, eY, eZ, e0, aa, cv, bq, iy, cw, iz, iA int32
	var iB, aD, e1, iC, br, iD, cx, aE, iE, iF, iG, cy, iH, iI, e2, iJ int32
	var iK, iL, cz, iM, iN, iO, cA, bs, iP, e3, iQ, iR, iS, iT, cB, x int32
	var bt, iU, cC, e4, e5, e6, e7, e8, e9, fa, iV, fb, aF, y, cD, fc int32
	var fd, iW, ab, bu, I, bv, iX, cE, iY, iZ, i0, aG, fe, i1, bw, i2 int32
	var ff, fg, fh, cF, fi, aH, i3, i4, i5, cG, i6, i7, fj, i8, fk, fl int32
	var cH, i9, ac, i, bx, cI, by, fm, fn, fo, ja, ad, bz, bA, jb, cJ int32
	var jc, jd, je, aI, fp, jf, bB, jg, cK, aJ, jh, ji, jj, cL, jk, jl int32
	var fq, jm, jn, jo, fr, fs, ft, jp, jq, cM, ae, bC, jr, cN, fu, fv int32
	var fw, z, J, j, aK, aL, fx, fy, js, af, bD, bE, jt, cO, ju, jv int32
	var jw, aM, fz, jx, bF, jy, cP, aN, jz, jA, jB, cQ, jC, jD, fA, jE int32
	var jF, jG, cR, jH, jI, jJ, cS, bG, jK, fB, jL, jM, jN, jO, cT, A int32
	var bH, jP, cU, fC, fD, fE, fF, fG, fH, fI, e, bI, B, fJ, fK, bJ int32
	var jQ, cV, jR, jS, jT, aO, fL, jU, bK, jV, fM, fN, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int64
	m.StepsLeft = b - 1
	c = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 80
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bL != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10170688
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fP
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if fQ&64 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag & 223
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cW
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fS
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	cX = cW << 2
	if ag&4 == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cY = Fn5415(m, bM<<4-cX)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cY - fV<<(uint(cZ)%32)
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c0 = fX << (uint(cZ) % 32)
	c1 = fW<<4 - c0
	if c1 != 0 {
		fY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		base.MemoryCopy(m, cY, fY+c0, c1)
		m.StepsLeft = b
		return c
	}
c:
	m.StepsLeft = b
	return c
ad:
	if ag&4 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag & 223
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f6
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c6
	m.StepsLeft = b - 1
	f7 = Fn5415(m, c6<<4|8)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = f7 - f9<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c8) < uint32(bN) {
		goto ag
	}
	c9 = c7
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c9
	*(*int64)(unsafe.Add(a, uint32(aP+-8))) = -1
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ga == gb {
		goto ai
	}
	aQ = c7
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = aP + aQ
	K = da + aQ
	bP = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if bP != 0 {
		goto ak
	}
	dc = 0
al:
	*(*int32)(unsafe.Add(a, uint32(bO+8))) = dc
	dd = aQ + 16
	if bN<<4 != dd {
		aQ = dd
		goto aj
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if gk != 0 {
		goto r
	}
	goto c
ae:
	m.StepsLeft = b - 1
	c2 = Fn5415(m, bM*24-cX)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c3 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c2 - f1<<(uint(c3)%32)
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c4 = f3 << (uint(c3) % 32)
	c5 = f2*24 - c4
	if c5 == 0 {
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, c2, f4+c4, c5)
	m.StepsLeft = b
	return c
r:
	m.StepsLeft = b - 1
	Fn5222(m, l0, c)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto b
	}
	m.StepsLeft = b
	return c
ai:
	bI = aP
	B = da
	fJ = bN << 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fK&65280 == 0 {
		bK = B
		goto s
	}
	if fK&255 != 10 {
		aO = B
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if jQ != 1 {
		aO = B
		goto d
	}
	cV = bJ + 8
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+16)))
	if jR != 7 {
		goto an
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if jS == l0 {
		aO = B
		goto d
	}
an:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+17)))
	if jT == 0 {
		bK = cV
		goto s
	}
	aO = cV
d:
	fL = *(*int32)(unsafe.Add(a, uint32(aO)))
	jU = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = jU + 1
	bK = aO
s:
	ka = *(*int64)(unsafe.Add(a, uint32(bK)))
	jV = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(bI+8))) = jV
	*(*int64)(unsafe.Add(a, uint32(bI))) = ka
	fM = 16
	fN = fJ + -16
	if fN != 0 {
		bI = bI + fM
		B = B + fM
		fJ = fN
		goto am
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if jW == 0 {
		goto c
	}
	goto r
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag & 219
	de = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = de
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gl
	df = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dg) < uint32(gm) {
		goto ao
	}
	dh = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dh
	m.StepsLeft = b - 1
	di = Fn5415(m, df*24-de<<2)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = gp << 2
	aj = di - dj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	dk = 0
	dl = dk - dj
	if dl == dk {
		goto aq
	}
	base.MemoryFill(m, di, int32(255), dl)
aq:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = d + f*24
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gq&20 == 0 {
		goto ar
	}
	if f != dm {
		goto as
	}
	if aT&255 == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn5222(m, l0, c)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
at:
	dn = 0
	ak = dn
	k = dn
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aj + k
	bR = d + k
	do = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	if do != 12 {
		L = bR
		bS = do
		goto av
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bR)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if dq == 0 {
		goto aw
	}
	L = dp
	bS = dq
av:
	if bS&65280 == 0 {
		aV = L
		goto t
	}
	if bS&255 != 10 {
		al = L
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	gs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if gs != 1 {
		al = L
		goto e
	}
	bT = aU + 8
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	if gt != 7 {
		goto ax
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gu == l0 {
		al = L
		goto e
	}
ax:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+17)))
	if gv == 0 {
		aV = bT
		goto t
	}
	al = bT
e:
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	gw = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = gw + 1
	aV = al
t:
	jY = *(*int64)(unsafe.Add(a, uint32(aV)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(C))) = gx
	*(*int64)(unsafe.Add(a, uint32(C+4))) = jY
	ds = 16
	dt = d + k
	du = *(*int32)(unsafe.Add(a, uint32(dt+ds)))
	*(*int32)(unsafe.Add(a, uint32(C+ds))) = du
	dv = 20
	gy = *(*int32)(unsafe.Add(a, uint32(dt+dv)))
	*(*int32)(unsafe.Add(a, uint32(C+dv))) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dw = gz + (du|gA)<<2
	gB = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = gB
	*(*int32)(unsafe.Add(a, uint32(dw))) = k
	dx = ak + 1
	dy = k + 24
	if f*24 != dy {
		ak = dx
		k = dy
		goto au
	}
	e = dx
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	m.StepsLeft = b
	return c
ag:
	c9 = c8
	goto ah
ak:
	if bP&65280 == 0 {
		ai = K
		goto u
	}
	if bP&255 != 10 {
		ah = K
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	gc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if gc != 1 {
		ah = K
		goto f
	}
	bQ = aR + 8
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if gd != 7 {
		goto ay
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ge == l0 {
		ah = K
		goto f
	}
ay:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	if gf == 0 {
		ai = bQ
		goto u
	}
	ah = bQ
f:
	db = *(*int32)(unsafe.Add(a, uint32(ah)))
	gg = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = gg + 1
	ai = ah
u:
	gh = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = gj
	*(*int32)(unsafe.Add(a, uint32(bO+4))) = gi
	dc = gh
	goto al
ao:
	dh = dg
	goto ap
ar:
	if f != dm {
		goto az
	}
	if aT&255 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn5222(m, l0, c)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto b
	}
aA:
	eA = 0
	aw = eA
	v = eA
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aj + v
	ci = d + v
	eB = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	if eB != 12 {
		W = ci
		cj = eB
		goto aC
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ci)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	if eD == 0 {
		goto aD
	}
	W = eC
	cj = eD
aC:
	if cj&65280 == 0 {
		bk = W
		goto v
	}
	if cj&255 != 10 {
		ax = W
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if h3 != 1 {
		ax = W
		goto g
	}
	ck = bj + 8
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	if h4 != 7 {
		goto aE
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if h5 == l0 {
		ax = W
		goto g
	}
aE:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+17)))
	if h6 == 0 {
		bk = ck
		goto v
	}
	ax = ck
g:
	eE = *(*int32)(unsafe.Add(a, uint32(ax)))
	h7 = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = h7 + 1
	bk = ax
v:
	j4 = *(*int64)(unsafe.Add(a, uint32(bk)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h8
	*(*int64)(unsafe.Add(a, uint32(G+4))) = j4
	eF = 16
	eG = G + eF
	eH = d + v
	cl = *(*int32)(unsafe.Add(a, uint32(eH+eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cl
	eI = 20
	ay = *(*int32)(unsafe.Add(a, uint32(eH+eI)))
	*(*int32)(unsafe.Add(a, uint32(G+eI))) = ay
	if ay == 0 {
		cm = cl
		goto w
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if h9&64 != 0 {
		cm = cl
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ia + 1
	ib = *(*int32)(unsafe.Add(a, uint32(eG)))
	cm = ib
w:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+16))
	id = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eJ = ic + (id|cm)<<2
	ie = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = ie
	*(*int32)(unsafe.Add(a, uint32(eJ))) = v
	eK = aw + 1
	eL = v + 24
	if f*24 == eL {
		e = eK
		goto a
	}
	aw = eK
	v = eL
	goto aB
as:
	if aT&255 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn5222(m, l0, c)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto b
	}
aF:
	d0 = 0
	aq = d0
	q = d0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = d + q
	d1 = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	if d1 != 12 {
		R = b6
		a5 = d1
		goto aH
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	he = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	R = d2
	a5 = he
aH:
	E = aj + q
	if a5 == 0 {
		goto aI
	}
	if a5&65280 == 0 {
		a7 = R
		goto x
	}
	if a5&255 != 10 {
		ar = R
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	hf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hf != 1 {
		ar = R
		goto h
	}
	b7 = a6 + 8
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if hg != 7 {
		goto aJ
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if hh == l0 {
		ar = R
		goto h
	}
aJ:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+17)))
	if hi == 0 {
		a7 = b7
		goto x
	}
	ar = b7
h:
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	hj = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = hj + 1
	a7 = ar
x:
	j1 = *(*int64)(unsafe.Add(a, uint32(a7)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = hk
	*(*int64)(unsafe.Add(a, uint32(E+4))) = j1
	d4 = 16
	d5 = d + q
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+d4)))
	*(*int32)(unsafe.Add(a, uint32(E+d4))) = d6
	d7 = 20
	hl = *(*int32)(unsafe.Add(a, uint32(d5+d7)))
	*(*int32)(unsafe.Add(a, uint32(E+d7))) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d8 = hm + (d6|hn)<<2
	ho = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = ho
	*(*int32)(unsafe.Add(a, uint32(d8))) = q
	d9 = aq + 1
	ea = q + 24
	if f*24 != ea {
		aq = d9
		q = ea
		goto aG
	}
	e = d9
	goto a
aw:
	bU = ak + 1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if gC != 0 {
		goto aK
	}
	N = ak
	aW = k
	l = C
	bV = bU
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f*24+-24 == aW {
		e = N
		goto a
	}
	aX = d + aW
	dz = aX + 24
	dA = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	if dA != 12 {
		O = dz
		bW = dA
		goto aM
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dz)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if dC == 0 {
		dG = N
		dH = l
		goto aN
	}
	O = dB
	bW = dC
aM:
	if bW&65280 == 0 {
		aZ = O
		goto y
	}
	if bW&255 != 10 {
		am = O
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	gD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if gD != 1 {
		am = O
		goto i
	}
	bX = aY + 8
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	if gE != 7 {
		goto aO
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gF == l0 {
		am = O
		goto i
	}
aO:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+17)))
	if gG == 0 {
		aZ = bX
		goto y
	}
	am = bX
i:
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	gH = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gH + 1
	aZ = am
y:
	jZ = *(*int64)(unsafe.Add(a, uint32(aZ)))
	gI = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gI
	*(*int64)(unsafe.Add(a, uint32(l))) = jZ
	dE = *(*int32)(unsafe.Add(a, uint32(aX+40)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dE
	gJ = *(*int32)(unsafe.Add(a, uint32(aX+44)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dF = (dE | gL) << 2
	gM = *(*int32)(unsafe.Add(a, uint32(gK+dF)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(gN+dF))) = N * 24
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bV != gO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
aP:
	dG = N + 1
	dH = l + 24
aN:
	N = dG
	aW = aW + 24
	l = dH
	bV = bV + 1
	goto aL
aK:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dI
	gP = *(*int32)(unsafe.Add(a, _consts[199]))
	gQ = *(*int32)(unsafe.Add(a, _consts[200]))
	bY = gP * 12
	P = dI
	a0 = gQ
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY == 0 {
		goto aR
	}
	gR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gR != c {
		dL = P
		goto aS
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if uint32(bZ) < uint32(P) {
		goto aT
	}
	dJ = P
aU:
	if uint32(bZ) < uint32(bU) {
		goto aV
	}
	dK = dJ
aW:
	dL = dK
aS:
	bY = bY + -12
	P = dL
	a0 = a0 + 12
	goto aQ
aR:
	n = d + k + 24
	D = ak
	o = C
	an = bU
	ao = P
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == aS {
		e = D
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dM != 12 {
		Q = n
		b0 = dM
		goto aY
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	if dO == 0 {
		dX = D
		dY = o
		dZ = ao
		goto z
	}
	Q = dN
	b0 = dO
aY:
	if b0&65280 == 0 {
		a2 = Q
		goto A
	}
	if b0&255 != 10 {
		ap = Q
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	gS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if gS != 1 {
		ap = Q
		goto j
	}
	b1 = a1 + 8
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	if gT != 7 {
		goto aZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if gU == l0 {
		ap = Q
		goto j
	}
aZ:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+17)))
	if gV == 0 {
		a2 = b1
		goto A
	}
	ap = b1
j:
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	gW = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = gW + 1
	a2 = ap
A:
	j0 = *(*int64)(unsafe.Add(a, uint32(a2)))
	gX = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gX
	*(*int64)(unsafe.Add(a, uint32(o))) = j0
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dQ
	gY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dR = (dQ | g0) << 2
	g1 = *(*int32)(unsafe.Add(a, uint32(gZ+dR)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(g2+dR))) = D * 24
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g3 != an {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
a0:
	if uint32(an) < uint32(ao) {
		dW = ao
		goto B
	}
	b2 = ao
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if g4 == 0 {
		goto C
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[199]))
	g6 = *(*int32)(unsafe.Add(a, _consts[200]))
	b3 = g5 * 12
	a3 = g6
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		goto C
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if g7 != c {
		goto D
	}
	dS = a3 + 4
	g8 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if g8 != b2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = D
D:
	b3 = b3 + -12
	a3 = a3 + 12
	goto a2
aT:
	dJ = bZ
	goto aU
aV:
	dK = P
	goto aW
z:
	n = n + 24
	D = dX
	o = dY
	an = an + 1
	ao = dZ
	goto aX
B:
	dX = D + 1
	dY = o + 24
	dZ = dW
	goto z
a3:
	dW = p
	goto B
C:
	g9 = *(*int32)(unsafe.Add(a, _consts[199]))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hb = *(*int32)(unsafe.Add(a, _consts[200]))
	b4 = g9 * 12
	p = ha
	a4 = hb
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 0 {
		goto a5
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hc != c {
		dV = p
		goto a6
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	if uint32(b5) < uint32(p) {
		goto a7
	}
	dT = p
a8:
	if uint32(b5) < uint32(b2+1) {
		goto a9
	}
	dU = dT
ba:
	dV = dU
a6:
	b4 = b4 + -12
	p = dV
	a4 = a4 + 12
	goto a4
a5:
	if uint32(p) < uint32(an) {
		b2 = p
		goto a1
	}
	goto a3
a7:
	dT = b5
	goto a8
a9:
	dU = p
	goto ba
aI:
	b8 = aq + 1
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hp != 0 {
		goto bb
	}
	S = aq
	r = E
	a8 = q
	b9 = b8
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f*24+-24 == a8 {
		e = S
		goto a
	}
	a9 = d + a8
	eb = a9 + 24
	ec = *(*int32)(unsafe.Add(a, uint32(a9+32)))
	if ec != 12 {
		T = eb
		ba = ec
		goto bd
	}
	ed = *(*int32)(unsafe.Add(a, uint32(eb)))
	hq = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	T = ed
	ba = hq
bd:
	if ba == 0 {
		eh = S
		ei = r
		goto be
	}
	if ba&65280 == 0 {
		bc = T
		goto E
	}
	if ba&255 != 10 {
		as = T
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	hr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if hr != 1 {
		as = T
		goto k
	}
	ca = bb + 8
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+16)))
	if hs != 7 {
		goto bf
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ca)))
	if ht == l0 {
		as = T
		goto k
	}
bf:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+17)))
	if hu == 0 {
		bc = ca
		goto E
	}
	as = ca
k:
	ee = *(*int32)(unsafe.Add(a, uint32(as)))
	hv = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = hv + 1
	bc = as
E:
	j2 = *(*int64)(unsafe.Add(a, uint32(bc)))
	hw = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = hw
	*(*int64)(unsafe.Add(a, uint32(r))) = j2
	ef = *(*int32)(unsafe.Add(a, uint32(a9+40)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ef
	hx = *(*int32)(unsafe.Add(a, uint32(a9+44)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = (ef | hz) << 2
	hA = *(*int32)(unsafe.Add(a, uint32(hy+eg)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hB+eg))) = S * 24
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b9 != hC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
bg:
	eh = S + 1
	ei = r + 24
be:
	S = eh
	r = ei
	a8 = a8 + 24
	b9 = b9 + 1
	goto bc
bb:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ej
	hD = *(*int32)(unsafe.Add(a, _consts[199]))
	hE = *(*int32)(unsafe.Add(a, _consts[200]))
	cb = hD * 12
	U = ej
	bd = hE
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb == 0 {
		goto bi
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if hF != c {
		em = U
		goto bj
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if uint32(cc) < uint32(U) {
		goto bk
	}
	ek = U
bl:
	if uint32(cc) < uint32(b8) {
		goto bm
	}
	el = ek
bn:
	em = el
bj:
	cb = cb + -12
	U = em
	bd = bd + 12
	goto bh
bi:
	s = d + q + 24
	F = aq
	t = E
	at = b8
	au = U
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == aS {
		e = F
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if en != 12 {
		V = s
		be = en
		goto bp
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	hG = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	V = eo
	be = hG
bp:
	if be == 0 {
		ex = F
		ey = t
		ez = au
		goto F
	}
	if be&65280 == 0 {
		bg = V
		goto G
	}
	if be&255 != 10 {
		av = V
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	hH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hH != 1 {
		av = V
		goto l
	}
	cd = bf + 8
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	if hI != 7 {
		goto bq
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if hJ == l0 {
		av = V
		goto l
	}
bq:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+17)))
	if hK == 0 {
		bg = cd
		goto G
	}
	av = cd
l:
	ep = *(*int32)(unsafe.Add(a, uint32(av)))
	hL = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = hL + 1
	bg = av
G:
	j3 = *(*int64)(unsafe.Add(a, uint32(bg)))
	hM = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hM
	*(*int64)(unsafe.Add(a, uint32(t))) = j3
	eq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eq
	hN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = (eq | hP) << 2
	hQ = *(*int32)(unsafe.Add(a, uint32(hO+er)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hR+er))) = F * 24
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if hS != at {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
br:
	if uint32(at) < uint32(au) {
		ew = au
		goto H
	}
	ce = au
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hT == 0 {
		goto I
	}
	hU = *(*int32)(unsafe.Add(a, _consts[199]))
	hV = *(*int32)(unsafe.Add(a, _consts[200]))
	cf = hU * 12
	bh = hV
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 0 {
		goto I
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if hW != c {
		goto J
	}
	es = bh + 4
	hX = *(*int32)(unsafe.Add(a, uint32(es)))
	if hX != ce {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = F
J:
	cf = cf + -12
	bh = bh + 12
	goto bt
bk:
	ek = cc
	goto bl
bm:
	el = U
	goto bn
F:
	s = s + 24
	F = ex
	t = ey
	at = at + 1
	au = ez
	goto bo
H:
	ex = F + 1
	ey = t + 24
	ez = ew
	goto F
bu:
	ew = u
	goto H
I:
	hY = *(*int32)(unsafe.Add(a, _consts[199]))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h0 = *(*int32)(unsafe.Add(a, _consts[200]))
	cg = hY * 12
	u = hZ
	bi = h0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		goto bw
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if h1 != c {
		ev = u
		goto bx
	}
	ch = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	if uint32(ch) < uint32(u) {
		goto by
	}
	et = u
bz:
	if uint32(ch) < uint32(ce+1) {
		goto bA
	}
	eu = et
bB:
	ev = eu
bx:
	cg = cg + -12
	u = ev
	bi = bi + 12
	goto bv
bw:
	if uint32(u) < uint32(at) {
		ce = u
		goto bs
	}
	goto bu
by:
	et = ch
	goto bz
bA:
	eu = u
	goto bB
az:
	if aT&255 == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn5222(m, l0, c)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto b
	}
bC:
	fb = 0
	aF = fb
	y = fb
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = d + y
	fc = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if fc != 12 {
		ab = cD
		bu = fc
		goto bE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cD)))
	iW = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	ab = fd
	bu = iW
bE:
	I = aj + y
	if bu == 0 {
		goto bF
	}
	if bu&65280 == 0 {
		bw = ab
		goto K
	}
	if bu&255 != 10 {
		aG = ab
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	iX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if iX != 1 {
		aG = ab
		goto m
	}
	cE = bv + 8
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+16)))
	if iY != 7 {
		goto bG
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cE)))
	if iZ == l0 {
		aG = ab
		goto m
	}
bG:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+17)))
	if i0 == 0 {
		bw = cE
		goto K
	}
	aG = cE
m:
	fe = *(*int32)(unsafe.Add(a, uint32(aG)))
	i1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = i1 + 1
	bw = aG
K:
	j7 = *(*int64)(unsafe.Add(a, uint32(bw)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i2
	*(*int64)(unsafe.Add(a, uint32(I+4))) = j7
	ff = 16
	fg = I + ff
	fh = d + y
	cF = *(*int32)(unsafe.Add(a, uint32(fh+ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = cF
	fi = 20
	aH = *(*int32)(unsafe.Add(a, uint32(fh+fi)))
	*(*int32)(unsafe.Add(a, uint32(I+fi))) = aH
	if aH == 0 {
		cG = cF
		goto L
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if i3&64 != 0 {
		cG = cF
		goto L
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = i4 + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(fg)))
	cG = i5
L:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fj = i6 + (i7|cG)<<2
	i8 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = i8
	*(*int32)(unsafe.Add(a, uint32(fj))) = y
	fk = aF + 1
	fl = y + 24
	if f*24 == fl {
		e = fk
		goto a
	}
	aF = fk
	y = fl
	goto bD
aD:
	cn = aw + 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ig != 0 {
		goto bH
	}
	X = aw
	bl = v
	g = G
	co = cn
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f*24+-24 == bl {
		e = X
		goto a
	}
	bm = d + bl
	eM = bm + 24
	eN = *(*int32)(unsafe.Add(a, uint32(bm+32)))
	if eN != 12 {
		Y = eM
		cp = eN
		goto bJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eM)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if eP == 0 {
		eS = X
		eT = g
		goto bK
	}
	Y = eO
	cp = eP
bJ:
	if cp&65280 == 0 {
		bo = Y
		goto M
	}
	if cp&255 != 10 {
		az = Y
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	ih = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ih != 1 {
		az = Y
		goto n
	}
	cq = bn + 8
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+16)))
	if ii != 7 {
		goto bL
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ij == l0 {
		az = Y
		goto n
	}
bL:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+17)))
	if ik == 0 {
		bo = cq
		goto M
	}
	az = cq
n:
	eQ = *(*int32)(unsafe.Add(a, uint32(az)))
	il = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = il + 1
	bo = az
M:
	j5 = *(*int64)(unsafe.Add(a, uint32(bo)))
	im = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = im
	*(*int64)(unsafe.Add(a, uint32(g))) = j5
	cr = *(*int32)(unsafe.Add(a, uint32(bm+40)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cr
	aA = *(*int32)(unsafe.Add(a, uint32(bm+44)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aA
	if aA == 0 {
		cs = cr
		goto N
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if in&64 != 0 {
		cs = cr
		goto N
	}
	io = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = io + 1
	ip = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cs = ip
N:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eR = (ir | cs) << 2
	is = *(*int32)(unsafe.Add(a, uint32(iq+eR)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = is
	it = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(it+eR))) = X * 24
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if co != iu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
bM:
	eS = X + 1
	eT = g + 24
bK:
	X = eS
	bl = bl + 24
	g = eT
	co = co + 1
	goto bI
bH:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eU
	iv = *(*int32)(unsafe.Add(a, _consts[199]))
	iw = *(*int32)(unsafe.Add(a, _consts[200]))
	ct = iv * 12
	Z = eU
	bp = iw
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct == 0 {
		goto bO
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ix != c {
		eX = Z
		goto bP
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if uint32(cu) < uint32(Z) {
		goto bQ
	}
	eV = Z
bR:
	if uint32(cu) < uint32(cn) {
		goto bS
	}
	eW = eV
bT:
	eX = eW
bP:
	ct = ct + -12
	Z = eX
	bp = bp + 12
	goto bN
bO:
	w = d + v + 24
	H = aw
	h = G
	aB = cn
	aC = Z
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == aS {
		e = H
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if eY != 12 {
		aa = w
		cv = eY
		goto bV
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	if e0 == 0 {
		e8 = H
		e9 = h
		fa = aC
		goto O
	}
	aa = eZ
	cv = e0
bV:
	if cv&65280 == 0 {
		br = aa
		goto P
	}
	if cv&255 != 10 {
		aD = aa
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	iy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if iy != 1 {
		aD = aa
		goto o
	}
	cw = bq + 8
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if iz != 7 {
		goto bW
	}
	iA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if iA == l0 {
		aD = aa
		goto o
	}
bW:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+17)))
	if iB == 0 {
		br = cw
		goto P
	}
	aD = cw
o:
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	iC = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = iC + 1
	br = aD
P:
	j6 = *(*int64)(unsafe.Add(a, uint32(br)))
	iD = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = iD
	*(*int64)(unsafe.Add(a, uint32(h))) = j6
	cx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cx
	aE = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aE
	if aE == 0 {
		cy = cx
		goto Q
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if iE&64 != 0 {
		cy = cx
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = iF + 1
	iG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cy = iG
Q:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = (iI | cy) << 2
	iJ = *(*int32)(unsafe.Add(a, uint32(iH+e2)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(iK+e2))) = H * 24
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if iL != aB {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
bX:
	if uint32(aB) < uint32(aC) {
		e7 = aC
		goto R
	}
	cz = aC
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if iM == 0 {
		goto S
	}
	iN = *(*int32)(unsafe.Add(a, _consts[199]))
	iO = *(*int32)(unsafe.Add(a, _consts[200]))
	cA = iN * 12
	bs = iO
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cA == 0 {
		goto S
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if iP != c {
		goto T
	}
	e3 = bs + 4
	iQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	if iQ != cz {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = H
T:
	cA = cA + -12
	bs = bs + 12
	goto bZ
bQ:
	eV = cu
	goto bR
bS:
	eW = Z
	goto bT
O:
	w = w + 24
	H = e8
	h = e9
	aB = aB + 1
	aC = fa
	goto bU
R:
	e8 = H + 1
	e9 = h + 24
	fa = e7
	goto O
b0:
	e7 = x
	goto R
S:
	iR = *(*int32)(unsafe.Add(a, _consts[199]))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iT = *(*int32)(unsafe.Add(a, _consts[200]))
	cB = iR * 12
	x = iS
	bt = iT
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB == 0 {
		goto b2
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if iU != c {
		e6 = x
		goto b3
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if uint32(cC) < uint32(x) {
		goto b4
	}
	e4 = x
b5:
	if uint32(cC) < uint32(cz+1) {
		goto b6
	}
	e5 = e4
b7:
	e6 = e5
b3:
	cB = cB + -12
	x = e6
	bt = bt + 12
	goto b1
b2:
	if uint32(x) < uint32(aB) {
		cz = x
		goto bY
	}
	goto b0
b4:
	e4 = cC
	goto b5
b6:
	e5 = x
	goto b7
bF:
	cH = aF + 1
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if i9 != 0 {
		goto b8
	}
	ac = aF
	i = I
	bx = y
	cI = cH
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f*24+-24 == bx {
		e = ac
		goto a
	}
	by = d + bx
	fm = by + 24
	fn = *(*int32)(unsafe.Add(a, uint32(by+32)))
	if fn != 12 {
		ad = fm
		bz = fn
		goto ca
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fm)))
	ja = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	ad = fo
	bz = ja
ca:
	if bz == 0 {
		fr = ac
		fs = i
		goto cb
	}
	if bz&65280 == 0 {
		bB = ad
		goto U
	}
	if bz&255 != 10 {
		aI = ad
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ad)))
	jb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if jb != 1 {
		aI = ad
		goto p
	}
	cJ = bA + 8
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+16)))
	if jc != 7 {
		goto cc
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if jd == l0 {
		aI = ad
		goto p
	}
cc:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+17)))
	if je == 0 {
		bB = cJ
		goto U
	}
	aI = cJ
p:
	fp = *(*int32)(unsafe.Add(a, uint32(aI)))
	jf = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = jf + 1
	bB = aI
U:
	j8 = *(*int64)(unsafe.Add(a, uint32(bB)))
	jg = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jg
	*(*int64)(unsafe.Add(a, uint32(i))) = j8
	cK = *(*int32)(unsafe.Add(a, uint32(by+40)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cK
	aJ = *(*int32)(unsafe.Add(a, uint32(by+44)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aJ
	if aJ == 0 {
		cL = cK
		goto V
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if jh&64 != 0 {
		cL = cK
		goto V
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ji + 1
	jj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cL = jj
V:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = (jl | cL) << 2
	jm = *(*int32)(unsafe.Add(a, uint32(jk+fq)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jn+fq))) = ac * 24
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cI != jo {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac
cd:
	fr = ac + 1
	fs = i + 24
cb:
	ac = fr
	i = fs
	bx = bx + 24
	cI = cI + 1
	goto b9
b8:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ft
	jp = *(*int32)(unsafe.Add(a, _consts[199]))
	jq = *(*int32)(unsafe.Add(a, _consts[200]))
	cM = jp * 12
	ae = ft
	bC = jq
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 0 {
		goto cf
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if jr != c {
		fw = ae
		goto cg
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if uint32(cN) < uint32(ae) {
		goto ch
	}
	fu = ae
ci:
	if uint32(cN) < uint32(cH) {
		goto cj
	}
	fv = fu
ck:
	fw = fv
cg:
	cM = cM + -12
	ae = fw
	bC = bC + 12
	goto ce
cf:
	z = d + y + 24
	J = aF
	j = I
	aK = cH
	aL = ae
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == aS {
		e = J
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if fx != 12 {
		af = z
		bD = fx
		goto cm
	}
	fy = *(*int32)(unsafe.Add(a, uint32(z)))
	js = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	af = fy
	bD = js
cm:
	if bD == 0 {
		fG = J
		fH = j
		fI = aL
		goto W
	}
	if bD&65280 == 0 {
		bF = af
		goto X
	}
	if bD&255 != 10 {
		aM = af
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	jt = *(*int32)(unsafe.Add(a, uint32(bE)))
	if jt != 1 {
		aM = af
		goto q
	}
	cO = bE + 8
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+16)))
	if ju != 7 {
		goto cn
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if jv == l0 {
		aM = af
		goto q
	}
cn:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+17)))
	if jw == 0 {
		bF = cO
		goto X
	}
	aM = cO
q:
	fz = *(*int32)(unsafe.Add(a, uint32(aM)))
	jx = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jx + 1
	bF = aM
X:
	j9 = *(*int64)(unsafe.Add(a, uint32(bF)))
	jy = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jy
	*(*int64)(unsafe.Add(a, uint32(j))) = j9
	cP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cP
	aN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aN
	if aN == 0 {
		cQ = cP
		goto Y
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if jz&64 != 0 {
		cQ = cP
		goto Y
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = jA + 1
	jB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cQ = jB
Y:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fA = (jD | cQ) << 2
	jE = *(*int32)(unsafe.Add(a, uint32(jC+fA)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jF+fA))) = J * 24
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if jG != aK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
co:
	if uint32(aK) < uint32(aL) {
		fF = aL
		goto Z
	}
	cR = aL
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if jH == 0 {
		goto aa
	}
	jI = *(*int32)(unsafe.Add(a, _consts[199]))
	jJ = *(*int32)(unsafe.Add(a, _consts[200]))
	cS = jI * 12
	bG = jJ
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cS == 0 {
		goto aa
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if jK != c {
		goto ab
	}
	fB = bG + 4
	jL = *(*int32)(unsafe.Add(a, uint32(fB)))
	if jL != cR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = J
ab:
	cS = cS + -12
	bG = bG + 12
	goto cq
ch:
	fu = cN
	goto ci
cj:
	fv = ae
	goto ck
W:
	z = z + 24
	J = fG
	j = fH
	aK = aK + 1
	aL = fI
	goto cl
Z:
	fG = J + 1
	fH = j + 24
	fI = fF
	goto W
cr:
	fF = A
	goto Z
aa:
	jM = *(*int32)(unsafe.Add(a, _consts[199]))
	jN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jO = *(*int32)(unsafe.Add(a, _consts[200]))
	cT = jM * 12
	A = jN
	bH = jO
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT == 0 {
		goto ct
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bH)))
	if jP != c {
		fE = A
		goto cu
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if uint32(cU) < uint32(A) {
		goto cv
	}
	fC = A
cw:
	if uint32(cU) < uint32(cR+1) {
		goto cx
	}
	fD = fC
cy:
	fE = fD
cu:
	cT = cT + -12
	A = fE
	bH = bH + 12
	goto cs
ct:
	if uint32(A) < uint32(aK) {
		cR = A
		goto cp
	}
	goto cr
cv:
	fC = cU
	goto cw
cx:
	fD = A
	goto cy
}
