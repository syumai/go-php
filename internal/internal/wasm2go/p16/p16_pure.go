package p16

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p10"
	"unsafe"
)

func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c8, f, c9, hn, ho, c, hp, d, h, e, w, hq, bs, hr, da, hs int32
	var ht, db, dc, hu, I, hv, bt, hw, hx, x, hy, hz, hA, dd, hB, de int32
	var hC, df, dg, ax, hD, hE, J, aa, bu, hF, hG, hH, dh, hI, di, hJ int32
	var dj, dk, ay, hK, hL, K, dl, hM, hN, dm, dn, hO, bv, az, hP, hQ int32
	var do, dp, hR, dq, dr, hS, hT, ds, bw, hU, dt, du, hV, bx, dv, hW int32
	var hX, hY, hZ, h0, by, h1, dw, i, bz, bA, C, D, dx, bB, dy, dz int32
	var h2, bC, bD, h3, bE, h4, h5, bF, bG, dA, h6, q, h7, u, h8, h9 int32
	var ia, dB, ib, dC, bH, dD, bI, L, ic, id, bJ, ie, ig, ih, E, aA int32
	var ii, dE, dF, bK, bL, dG, dH, ij, ik, dI, aB, dJ, aC, dK, ab, il int32
	var dL, dM, bM, bN, dN, dO, im, in, dP, aD, dQ, aE, dR, dS, ac, io int32
	var ip, iq, ir, bO, is, it, dT, iu, iv, iw, dU, ix, iy, dV, iz, dW int32
	var dX, iA, iB, bP, iC, iD, iE, bQ, iF, iG, iH, iI, iJ, iK, dY, iL int32
	var N, iM, dZ, d0, bR, bS, d1, d2, iN, iO, d3, aF, d4, aG, d5, iP int32
	var iQ, iR, d6, d7, iS, iT, iU, iV, ad, ae, iW, d8, iX, iY, d9, aH int32
	var s, j, iZ, ea, i0, bT, bU, eb, ec, ed, bV, ee, ef, eg, eh, i1 int32
	var i2, bW, bX, i3, ei, bY, ej, aI, aJ, i4, ek, i5, i6, el, bZ, em int32
	var b0, b1, b2, en, i7, eo, y, aK, i8, ep, eq, b3, b4, er, es, i9 int32
	var ja, et, aL, eu, aM, ev, ew, ex, jb, jc, b5, b6, jd, ey, b7, ez int32
	var aN, aO, je, eA, jf, jg, eB, b8, eC, b9, ca, cb, jh, ji, O, aP int32
	var eD, cc, jj, jk, jl, eE, eF, eG, jm, af, jn, eH, eI, eJ, aQ, ag int32
	var eK, jo, eL, jp, cd, eM, ah, eN, jq, jr, js, jt, ai, ju, jv, P int32
	var jw, eO, eP, ce, cf, eQ, eR, jx, jy, eS, aR, eT, aS, eU, jz, cg int32
	var jA, eV, jB, jC, jD, jE, aT, jF, aU, jG, ch, Q, jH, jI, ci, jJ int32
	var jK, jL, R, aV, aj, jM, eW, eX, cj, ck, eY, eZ, jN, jO, e0, aW int32
	var e1, aX, e2, e3, z, aY, cl, S, aZ, jP, jQ, e4, e5, jR, jS, jT int32
	var jU, jV, e6, e7, jW, jX, cm, e8, jY, ak, jZ, e9, fa, fb, a0, al int32
	var fc, j0, fd, j1, fe, j2, j3, ff, fg, fh, j4, j5, j6, j7, fi, fj int32
	var j8, j9, ka, fk, kb, fl, fm, kc, kd, fn, ke, kf, o, kg, kh, fo int32
	var ki, kj, kk, fp, kl, fq, km, fr, kn, k, F, fs, G, ft, cn, fu int32
	var fv, ko, co, cp, kp, cq, kq, kr, cr, cs, fw, ks, r, fx, kt, v int32
	var ku, kv, kw, fy, kx, fz, ct, fA, cu, T, ky, kz, cv, kA, kB, kC int32
	var H, a1, kD, fB, fC, cw, cx, fD, fE, kE, kF, fF, a2, fG, a3, fH int32
	var am, kG, fI, fJ, cy, cz, fK, fL, kH, kI, fM, a4, fN, a5, fO, fP int32
	var an, kJ, kK, kL, kM, cA, kN, kO, fQ, kP, kQ, kR, fR, kS, kT, kU int32
	var kV, fS, kW, U, kX, fT, fU, cB, cC, fV, fW, kY, kZ, fX, a6, fY int32
	var a7, fZ, k0, k1, k2, f0, f1, k3, k4, k5, k6, ao, ap, k7, f2, k8 int32
	var k9, f3, t, a8, l, la, f4, lb, cD, cE, f5, f6, f7, cF, f8, f9 int32
	var ga, gb, lc, ld, cG, cH, le, gc, cI, gd, a9, ba, lf, ge, lg, lh int32
	var gf, cJ, gg, cK, cL, cM, gh, li, gi, A, bb, lj, gj, gk, cN, cO int32
	var gl, gm, lk, ll, gn, bc, gp, bd, gq, gr, gs, lm, ln, cP, cQ, lo int32
	var gt, cR, gu, be, bf, lp, gv, lq, lr, gw, cS, gx, cT, cU, cV, ls int32
	var lt, V, bg, gy, cW, lu, lv, lw, gz, gA, gB, lx, aq, ly, gC, gD int32
	var gE, bh, ar, gF, lz, gG, lA, cX, gH, as, gI, lB, lC, lD, lE, at int32
	var lF, lG, W, lH, gJ, gK, cY, cZ, gL, gM, lI, lJ, gN, bi, gO, bj int32
	var gP, lK, c0, lL, gQ, lM, lN, lO, lP, bk, lQ, bl, lR, c1, X, lS int32
	var lT, c2, lU, lV, lW, Y, bm, au, lX, gR, gS, c3, c4, gT, gU, lY int32
	var lZ, gV, bn, gW, bo, gX, gY, B, bp, c5, Z, bq, l6, l7, gZ, g0 int32
	var l8, l9, ma, mb, mc, g1, g2, md, me, c6, g3, mf, av, mg, g4, g5 int32
	var g6, br, aw, g7, mh, g8, mi, g9, mj, mk, ha, hb, hc, ml, mm, mn int32
	var mo, hd, he, mp, mq, mr, hf, ms, c7, hg, mt, mu, hh, mv, mw, p int32
	var mx, my, hi, mz, mA, mB, hj, mC, hk, mD, hl, mE, g, mF, n, mG int32
	var mH int32
	var hm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ix, iS, i1, jb, jR, jW, j8, kc, ke, kS, k3, lc, lm, l8, md, mp
	_, _ = mt, mv
	c8 = 12716208
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c8)))
	if f == 0 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c9 != 0 {
		goto aL
	}
aM:
	c8 = f + 32
	goto aK
aN:
	ho = m.G0
	c = ho - 272
	m.G0 = c
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+247)) = uint8(hp)
	if l5 != 0 {
		goto aO
	}
aP:
	if l4 != 0 {
		goto aQ
	}
	d = c + 248
aR:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = hm
	h = d + 12
	e = d + 4
	w = l0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	switch hq - 6 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	case 4:
		goto aW
	}
	bQ = 0
	if l5 == bQ {
		n = bQ
		goto c
	}
	m.StepsLeft = b - 1
	iF = Fn4987(m, 8499631)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = iF
	n = bQ
c:
	m.G0 = c + 272
	if l3 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return n
S:
	goto aN
aL:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if hn != 1 {
		goto S
	}
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto aP
aQ:
	d = l4
	goto aR
b:
	if d != c+248 {
		n = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn708(m, d)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	n = g
	goto c
T:
	m.StepsLeft = b - 1
	l = Fn4729(m, t, 0)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if a8&1 == 0 {
		goto u
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f4 == 0 {
		goto u
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if lb != 11 {
		goto u
	}
	cD = l + 16
	cE = 8424016
	f5 = 11
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if f6 == f7 {
		goto a0
	}
	f9 = f6 - f7
a1:
	if f9 == 0 {
		goto a2
	}
u:
	ga = f3 + 44
	gb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gb == 0 {
		goto a3
	}
	cG = gb
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(ga)+16))
	le = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(cH+(le|cG)<<2)))
	if gc == -1 {
		goto U
	}
	cI = gc + cH
	gd = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	if gd == l {
		cK = cI
		goto V
	}
	a9 = cI
	ba = gd
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if base.B2i32(ba == 0)|base.B2i32(lf != cG) != 0 {
		goto W
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ge != lg {
		goto W
	}
	m.StepsLeft = b - 1
	lh = Fn10583(m, ba+16, l+16, ge)
	a = m.M
	b = m.StepsLeft
	if lh == 0 {
		cK = a9
		goto V
	}
W:
	gf = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if gf == -1 {
		goto U
	}
	cJ = gf + cH
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if gg != l {
		a9 = cJ
		ba = gg
		goto a5
	}
	cK = cJ
V:
	cL = cK
a6:
	if cL == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	gh = 0
	li = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+4)))
	if (base.B2i32(f == gh)|base.B2i32(li&8 == gh)|a8)&1 != 0 {
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gi == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	if A == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if A != bb {
		goto a7
	}
a8:
	gr = A + 44
	gs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gs == 0 {
		goto a9
	}
	cP = gs
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	lo = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(cQ+(lo|cP)<<2)))
	if gt == -1 {
		goto Y
	}
	cR = gt + cQ
	gu = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	if gu == l {
		cT = cR
		goto Z
	}
	be = cR
	bf = gu
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(lp != cP) != 0 {
		goto aa
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gv != lq {
		goto aa
	}
	m.StepsLeft = b - 1
	lr = Fn10583(m, bf+16, l+16, gv)
	a = m.M
	b = m.StepsLeft
	if lr == 0 {
		cT = be
		goto Z
	}
aa:
	gw = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if gw == -1 {
		goto Y
	}
	cS = gw + cQ
	gx = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if gx != l {
		be = cS
		bf = gx
		goto bb
	}
	cT = cS
Z:
	cU = cT
bc:
	if cU == 0 {
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+4)))
	if ls&4 == 0 {
		goto h
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if lt != A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
h:
	V = 0
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	gy = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if gy&1 != 0 {
		B = V
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW == 0 {
		B = V
		goto f
	}
	lu = *(*int32)(unsafe.Add(a, uint32(h)))
	if lu != 0 {
		goto bd
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cW)+220))
	if lw == 0 {
		B = V
		goto f
	}
be:
	gz = 0
	if f == gz {
		aq = gz
		goto ab
	}
	gA = 0
	gB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gB == gA {
		aq = gA
		goto ab
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	aq = lx
ab:
	ly = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if aq == ly {
		B = V
		goto f
	}
	if gy&4 != 0 {
		goto X
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if gC != 0 {
		goto bf
	}
	gD = bg
bg:
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	bh = gE
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 0 {
		goto bi
	}
	if aq != bh {
		goto bj
	}
	gG = 1
bk:
	if gG != 0 {
		B = V
		goto f
	}
X:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	gH = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(gH == cX)|base.B2i32(as != k) == cX {
		goto bl
	}
	if as == 0 {
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(as)+260))
	if gQ != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	lO = Fn4429(m, as, t, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	bk = lO
bn:
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk == 0 {
		goto j
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	if lQ&4 == 0 {
		goto ac
	}
	bl = 1
	lR = *(*int32)(unsafe.Add(a, uint32(h)))
	if lR != 0 {
		p = bl
		goto d
	}
	c1 = 0
	X = f
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		Y = c1
		goto l
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	if lS == 8 {
		goto bp
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if c2 != 0 {
		goto bq
	}
br:
	lW = *(*int32)(unsafe.Add(a, uint32(X)+32))
	X = lW
	goto bo
v:
	ao = ft - cr - 2
	m.StepsLeft = b - 1
	ap = Fn4978(m, ao&-8+24)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = 94489280513
	f2 = ap + 16
	if ao != 0 {
		goto bs
	}
bt:
	k8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+f2))) = uint8(k8)
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	f3 = U
	t = ap
	a8 = k9
	goto T
ad:
	if fx != 0 {
		goto v
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k5
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586976, c+80)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto v
bu:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f0 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = k2 + f0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k1 + f0
	f1 = 0
	m.StepsLeft = b - 1
	k3 = Fn4445(m, l5, f1, 8457391, c+96)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	g = f1
	goto b
m:
	g = 0
	goto b
ae:
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(fs)
	G = F + 16
	ft = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cn = ft
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto bw
	}
	fu = cn - 1
	fv = fu + G
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if ko != 58 {
		cn = fu
		goto bv
	}
	co = fv
bx:
	if uint32(co) <= uint32(G) {
		goto af
	}
	cp = co - 1
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if kp != 58 {
		goto af
	}
	if cp == G {
		goto by
	}
	cr = cp - G
	if k != 0 {
		r = k
		goto w
	}
	cs = 0
	if f == cs {
		r = cs
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fw == 0 {
		r = cs
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	r = ks
w:
	fx = l2 & 2
	kt = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	v = m.T0[kt].(func(*base.Module, int32, int32, int32) int32)(m, G, cr, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kv&32 == 0 {
		goto x
	}
	kw = *(*int32)(unsafe.Add(a, _consts[1]))
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(kw) <= uint32(int32(uint32(fy-1)>>2)) {
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, _consts[2]))
	fz = *(*int32)(unsafe.Add(a, uint32(kx+fy)))
	if fz == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fz
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	fA = 0
	if ct|base.B2i32(r == fA) == fA {
		goto bz
	}
	if ct != 0 {
		goto bA
	}
	fP = e
bB:
	an = fP
n:
	kJ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kJ
	kK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(kK)
bC:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kU&64 != 0 {
		goto ag
	}
	kV = *(*int32)(unsafe.Add(a, uint32(v)))
	fS = kV - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fS
	if fS != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
ag:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto v
	}
	if U == k {
		goto ad
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if kX&1 != 0 {
		goto bD
	}
	fX = k
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	fY = base.B2i32(a6 == U)
	if a6 == U {
		a7 = fY
		goto y
	}
	if a6 != 0 {
		fX = a6
		goto bE
	}
	a7 = fY
y:
	fZ = a7
bF:
	if fZ != 0 {
		goto ad
	}
	if l5 != 0 {
		goto bu
	}
	goto m
ah:
	m.StepsLeft = b - 1
	j = Fn4729(m, s, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if aH&1 == 0 {
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if ea == 0 {
		goto z
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i0 != 11 {
		goto z
	}
	bT = j + 16
	bU = 8424016
	eb = 11
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ec == ed {
		goto bH
	}
	ef = ec - ed
bI:
	if ef == 0 {
		goto bJ
	}
z:
	eg = d9 + 44
	eh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eh == 0 {
		goto bK
	}
	bW = eh
bL:
	bX = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bX+(i3|bW)<<2)))
	if ei == -1 {
		goto ai
	}
	bY = ei + bX
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if ej == j {
		b0 = bY
		goto aj
	}
	aI = bY
	aJ = ej
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if base.B2i32(aJ == 0)|base.B2i32(i4 != bW) != 0 {
		goto ak
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ek != i5 {
		goto ak
	}
	m.StepsLeft = b - 1
	i6 = Fn10583(m, aJ+16, j+16, ek)
	a = m.M
	b = m.StepsLeft
	if i6 == 0 {
		b0 = aI
		goto aj
	}
ak:
	el = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if el == -1 {
		goto ai
	}
	bZ = el + bX
	em = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if em != j {
		aI = bZ
		aJ = em
		goto bM
	}
	b0 = bZ
aj:
	b1 = b0
bN:
	if b1 == 0 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	en = 0
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	if (base.B2i32(f == en)|base.B2i32(i7&8 == en)|aH)&1 != 0 {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eo == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if y == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if y != aK {
		goto bO
	}
bP:
	ew = y + 44
	ex = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ex == 0 {
		goto bQ
	}
	b5 = ex
bR:
	b6 = *(*int32)(unsafe.Add(a, uint32(ew)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b6+(jd|b5)<<2)))
	if ey == -1 {
		goto am
	}
	b7 = ey + b6
	ez = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if ez == j {
		b9 = b7
		goto an
	}
	aN = b7
	aO = ez
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if base.B2i32(aO == 0)|base.B2i32(je != b5) != 0 {
		goto ao
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eA != jf {
		goto ao
	}
	m.StepsLeft = b - 1
	jg = Fn10583(m, aO+16, j+16, eA)
	a = m.M
	b = m.StepsLeft
	if jg == 0 {
		b9 = aN
		goto an
	}
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if eB == -1 {
		goto am
	}
	b8 = eB + b6
	eC = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if eC != j {
		aN = b8
		aO = eC
		goto bS
	}
	b9 = b8
an:
	ca = b9
bT:
	if ca == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	if jh&4 == 0 {
		goto i
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if ji != y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
i:
	O = 0
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if eD&1 != 0 {
		z = O
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc == 0 {
		z = O
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(h)))
	if jj != 0 {
		goto bU
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cc)+220))
	if jl == 0 {
		z = O
		goto g
	}
bV:
	eE = 0
	if f == eE {
		af = eE
		goto ap
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eG == eF {
		af = eF
		goto ap
	}
	jm = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	af = jm
ap:
	jn = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if af == jn {
		z = O
		goto g
	}
	if eD&4 != 0 {
		goto al
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if eH != 0 {
		goto bW
	}
	eI = aP
bX:
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	aQ = eJ
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto bZ
	}
	if af != aQ {
		goto b0
	}
	eL = 1
b1:
	if eL != 0 {
		z = O
		goto g
	}
al:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(eM == cd)|base.B2i32(ah != i) == cd {
		goto b2
	}
	if ah == 0 {
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ah)+260))
	if eV != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	jD = Fn4429(m, ah, s, 0)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	aT = jD
b4:
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT == 0 {
		goto k
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+6)))
	if jF&4 == 0 {
		goto aq
	}
	aU = 1
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	if jG != 0 {
		o = aU
		goto e
	}
	ch = 0
	Q = f
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		R = ch
		goto o
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if jH == 8 {
		goto b6
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ci != 0 {
		goto b7
	}
b8:
	jL = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	Q = jL
	goto b5
ar:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if iJ&64 != 0 {
		goto as
	}
	iK = *(*int32)(unsafe.Add(a, uint32(u)))
	dY = iK - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4930(m, u)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
as:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto A
	}
	if i == N {
		goto at
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if iM&1 != 0 {
		goto b9
	}
	d3 = i
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	d4 = base.B2i32(aF == N)
	if aF == N {
		aG = d4
		goto B
	}
	if aF != 0 {
		d3 = aF
		goto ca
	}
	aG = d4
B:
	d5 = aG
cb:
	if d5 != 0 {
		goto at
	}
	if l5 == 0 {
		goto m
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = iR + d6
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = iQ + d6
	d7 = 0
	m.StepsLeft = b - 1
	iS = Fn4445(m, l5, d7, 8457391, c+224)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	g = d7
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	n = dw
	goto c
cd:
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iI
	g = dX
	goto b
aW:
	iE = *(*int32)(unsafe.Add(a, uint32(w)))
	w = iE + 8
	goto aS
aV:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	iz = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(iz)+84))
	if dW != 0 {
		goto ce
	}
cf:
	bP = 0
	if l5 == bP {
		n = bP
		goto c
	}
	m.StepsLeft = b - 1
	iC = Fn4987(m, 8499631)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = iC
	n = bP
	goto c
aU:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	hv = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if hv != 2 {
		goto cg
	}
	x = 0
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if hy&4 != 0 {
		goto ch
	}
	de = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	df = de + (hC|x)<<2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if dg == -1 {
		goto C
	}
	ax = dg + de
	hD = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if x == hD {
		goto cj
	}
ck:
	df = ax + 12
	goto ci
aT:
	if l1 == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	db = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	dc = 1
	if l2&dc == 0 {
		k = db
		goto ae
	}
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hu
	n = dc
	goto c
cl:
	bs = 1
	if l2&bs != 0 {
		n = bs
		goto c
	}
	hr = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	da = Fn3280(m, hr)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if da == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	n = bs
	goto c
a:
	m.StepsLeft = b
	return 0
cm:
	ht = *(*int32)(unsafe.Add(a, uint32(e)))
	k = ht
	goto ae
cg:
	bt = 0
	if l5 == bt {
		n = bt
		goto c
	}
	m.StepsLeft = b - 1
	hw = Fn4987(m, 8440099)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hw
	n = bt
	goto c
cn:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	bu = 1
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if hF&4 != 0 {
		goto co
	}
	di = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dj = di + (hJ|bu)<<2
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == -1 {
		goto D
	}
	ay = dk + di
	hK = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if bu == hK {
		goto cq
	}
cr:
	dj = ay + 12
	goto cp
E:
	goto cn
C:
	J = 0
	goto E
ch:
	hz = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(hz) <= uint32(x) {
		goto C
	}
	hA = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dd = hA + 0
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+8)))
	if hB != 0 {
		J = dd
		goto E
	}
	goto C
cj:
	hE = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if hE == 0 {
		J = ax
		goto E
	}
	goto ck
cs:
	if K != 0 {
		goto ct
	}
	dl = 0
cu:
	if dl == 0 {
		goto cv
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if dm == 10 {
		goto cw
	}
	bv = dm
	az = J
cx:
	switch bv&255 - 6 {
	case 0, 2:
		goto cy
	default:
	}
	if l5 == 0 {
		n = x
		goto c
	}
	m.StepsLeft = b - 1
	hP = Fn4987(m, 8424778)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hP
	n = x
	goto c
F:
	goto cs
D:
	K = 0
	goto F
co:
	hG = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if uint32(hG) <= uint32(bu) {
		goto D
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	dh = hH + 16
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+8)))
	if hI != 0 {
		K = dh
		goto F
	}
	goto D
cq:
	hL = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if hL == 0 {
		K = ay
		goto F
	}
	goto cr
ct:
	dl = J
	goto cu
cv:
	if l5 == 0 {
		n = x
		goto c
	}
	m.StepsLeft = b - 1
	hM = Fn4987(m, 8678163)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hM
	n = x
	goto c
cw:
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	bv = hO
	az = dn + 8
	goto cx
cy:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if do == 10 {
		goto cz
	}
	dq = K
	dr = do
cA:
	if dr != 6 {
		goto cB
	}
	if bv&255 == 6 {
		goto cC
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(az)))
	by = *(*int32)(unsafe.Add(a, uint32(h0)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h))) = h1
	dw = 1
	if l2&dw != 0 {
		goto cc
	}
	i = by
	bz = l2 & 2
	bA = 0
cD:
	C = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(bA)
	D = C + 16
	dx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bB = dx
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB == 0 {
		goto cF
	}
	dy = bB - 1
	dz = dy + D
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if h2 != 58 {
		bB = dy
		goto cE
	}
	bC = dz
cG:
	if uint32(bC) <= uint32(D) {
		goto au
	}
	bD = bC - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if h3 != 58 {
		goto au
	}
	if bD == D {
		goto cH
	}
	bF = bD - D
	if i != 0 {
		q = i
		goto G
	}
	bG = 0
	if f == bG {
		q = bG
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dA == 0 {
		q = bG
		goto G
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	q = h6
G:
	h7 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	u = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, D, bF, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if h9&32 == 0 {
		goto H
	}
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ia) <= uint32(int32(uint32(dB-1)>>2)) {
		goto H
	}
	ib = *(*int32)(unsafe.Add(a, _consts[2]))
	dC = *(*int32)(unsafe.Add(a, uint32(ib+dB)))
	if dC == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	dD = 0
	if bH|base.B2i32(q == dD) == dD {
		goto cI
	}
	if bH != 0 {
		goto cJ
	}
	dS = e
cK:
	ac = dS
p:
	io = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = io
	ip = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(ip)
	goto ar
cz:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+16)))
	dq = dp + 8
	dr = hR
	goto cA
cB:
	if l5 == 0 {
		n = x
		goto c
	}
	m.StepsLeft = b - 1
	hS = Fn4987(m, 8571661)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hS
	n = x
	goto c
cC:
	ds = 1
	if l2&ds != 0 {
		n = ds
		goto c
	}
	bw = 0
	hU = *(*int32)(unsafe.Add(a, uint32(az)))
	if f == bw {
		bx = bw
		goto av
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if du == dt {
		bx = dt
		goto av
	}
	hV = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bx = hV
av:
	dv = l2 & 2
	m.StepsLeft = b - 1
	hW = Fn768(m, hU, bx, f, d, c+247, l5, int32(uint32(dv)>>1))
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if hW == 0 {
		n = bw
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(e)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+247)))
	i = hY
	bz = dv
	bA = hZ
	goto cD
au:
	if i != 0 {
		goto cL
	}
	if l5 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = D
	dU = 0
	m.StepsLeft = b - 1
	ix = Fn4445(m, l5, dU, 8553508, c+240)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	g = dU
	goto b
cF:
	bC = 0
	goto cG
cH:
	bE = 0
	if l5 == bE {
		g = bE
		goto b
	}
	m.StepsLeft = b - 1
	h4 = Fn4987(m, 8553535)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h4
	g = bE
	goto b
H:
	m.StepsLeft = b - 1
	iq = Fn768(m, u, q, f, d, c+271, l5, base.B2i32(i|bz != 0))
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if iq != 0 {
		goto ar
	}
	bO = 0
	is = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if is&64 != 0 {
		g = bO
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(u)))
	dT = it - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		g = bO
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, u)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	g = bO
	goto b
cI:
	bI = 0
	L = f
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		E = bI
		goto q
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(L)+24)))
	if ic == 8 {
		goto cN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bJ != 0 {
		goto cO
	}
cP:
	ih = *(*int32)(unsafe.Add(a, uint32(L)+32))
	L = ih
	goto cM
cQ:
	if E == 0 {
		ac = e
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if q != aA {
		goto cR
	}
cS:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab != q {
		goto cT
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	ac = E + 16
	goto p
q:
	goto cQ
cN:
	id = *(*int32)(unsafe.Add(a, uint32(L)+16))
	E = id
	goto q
cO:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if ie != 1 {
		E = bI
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if ig != 0 {
		E = bI
		goto q
	}
	goto cP
cR:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ii&1 != 0 {
		goto cV
	}
	dI = aA
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	dJ = base.B2i32(aB == q)
	if aB == q {
		aC = dJ
		goto I
	}
	if aB != 0 {
		dI = aB
		goto cW
	}
	aC = dJ
I:
	dK = aC
cX:
	if dK == 0 {
		ac = e
		goto p
	}
	goto cS
cV:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+272))
	if dE == 0 {
		goto cY
	}
	dF = dE + 1
	bK = 0
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = dF - 1
	dG = 0
	dH = base.B2i32(bL != dG)
	if bL == dG {
		aC = dH
		goto I
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aA)+288))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+bK)))
	if ik != q {
		dF = bL
		bK = bK + 4
		goto cZ
	}
	aC = dH
	goto I
cY:
	dK = 0
	goto cX
cT:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if il&1 != 0 {
		goto c0
	}
	dP = q
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	dQ = base.B2i32(aD == ab)
	if aD == ab {
		aE = dQ
		goto J
	}
	if aD != 0 {
		dP = aD
		goto c1
	}
	aE = dQ
J:
	dR = aE
c2:
	if dR == 0 {
		ac = e
		goto p
	}
	goto cU
c0:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if dL == 0 {
		goto c3
	}
	dM = dL + 1
	bM = 0
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = dM - 1
	dN = 0
	dO = base.B2i32(bN != dN)
	if bN == dN {
		aE = dO
		goto J
	}
	im = *(*int32)(unsafe.Add(a, uint32(q)+288))
	in = *(*int32)(unsafe.Add(a, uint32(im+bM)))
	if in != ab {
		dM = bN
		bM = bM + 4
		goto c4
	}
	aE = dO
	goto J
c3:
	dR = 0
	goto c2
cJ:
	dS = bH + 16
	goto cK
cL:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if iv&64 == 0 {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	d9 = i
	aH = bA
	s = C
	goto ah
c5:
	iw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = iw + 1
	goto c6
ce:
	dX = 1
	m.StepsLeft = b - 1
	iA = m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, dV, e, d, h, dX)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA != -1 {
		goto cd
	}
	goto cf
A:
	ad = dx - bF - 2
	m.StepsLeft = b - 1
	ae = Fn4978(m, ad&-8+24)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	d8 = ae + 16
	if ad != 0 {
		goto c7
	}
c8:
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+d8))) = uint8(iX)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	d9 = N
	aH = iY
	s = ae
	goto ah
at:
	if bz != 0 {
		goto A
	}
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = iU
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586976, c+208)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto A
b9:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if dZ == 0 {
		goto c9
	}
	d0 = dZ + 1
	bR = 0
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = d0 - 1
	d1 = 0
	d2 = base.B2i32(bS != d1)
	if bS == d1 {
		aG = d2
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(i)+288))
	iO = *(*int32)(unsafe.Add(a, uint32(iN+bR)))
	if iO != N {
		d0 = bS
		bR = bR + 4
		goto da
	}
	aG = d2
	goto B
c9:
	d5 = 0
	goto cb
c7:
	base.MemoryCopy(m, d8, D+bF+2, ad)
	goto c8
e:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if kg&64 != 0 {
		goto aw
	}
	kh = *(*int32)(unsafe.Add(a, uint32(j)))
	fo = kh - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
aw:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if kj&64 != 0 {
		goto ax
	}
	kk = *(*int32)(unsafe.Add(a, uint32(s)))
	fp = kk - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fp
	if fp != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
ax:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if fq == 0 {
		g = o
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(fq)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = km
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if fr == 0 {
		g = o
		goto b
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+4)))
	if kn&16 == 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	g = o
	goto b
r:
	o = 0
	goto e
k:
	if l5 == 0 {
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if fk != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s + 16
	fn = 0
	m.StepsLeft = b - 1
	ke = Fn4445(m, l5, fn, 8406058, c+128)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	o = fn
	goto e
ay:
	m.StepsLeft = b - 1
	Fn708(m, d)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto k
g:
	aY = 1
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(cl == 0)|z != 0 {
		o = aY
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aZ&64 != 0 {
		goto dc
	}
	if aZ&16 != 0 {
		goto az
	}
	jT = *(*int32)(unsafe.Add(a, uint32(h)))
	if jT != 0 {
		goto az
	}
	if l5 == 0 {
		goto r
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e6 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = jV + e6
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = jU + e6
	e7 = 0
	m.StepsLeft = b - 1
	jW = Fn4445(m, l5, e7, 8395184, c+160)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	o = e7
	goto e
aq:
	z = 0
	goto g
bJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(ea)+188))
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	if e3 == 0 {
		goto k
	}
	goto aq
bH:
	bV = 1
	ee = eb - bV
	if ee != 0 {
		bT = bT + bV
		bU = bU + bV
		eb = ee
		goto bG
	}
	ef = 0
	goto bI
bK:
	m.StepsLeft = b - 1
	i1 = Fn4485(m, j)
	a = m.M
	b = m.StepsLeft
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bW = i2
	goto bL
ai:
	b1 = 0
	goto bN
bO:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if i8&1 != 0 {
		goto dd
	}
	et = aK
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(et)+8))
	eu = base.B2i32(aL == y)
	if aL == y {
		aM = eu
		goto K
	}
	if aL != 0 {
		et = aL
		goto de
	}
	aM = eu
K:
	ev = aM
df:
	if ev == 0 {
		goto i
	}
	goto bP
dd:
	ep = *(*int32)(unsafe.Add(a, uint32(aK)+272))
	if ep == 0 {
		goto dg
	}
	eq = ep + 1
	b3 = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = eq - 1
	er = 0
	es = base.B2i32(b4 != er)
	if b4 == er {
		aM = es
		goto K
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aK)+288))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+b3)))
	if ja != y {
		eq = b4
		b3 = b3 + 4
		goto dh
	}
	aM = es
	goto K
dg:
	ev = 0
	goto df
bQ:
	m.StepsLeft = b - 1
	jb = Fn4485(m, j)
	a = m.M
	b = m.StepsLeft
	jc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = jc
	goto bR
am:
	ca = 0
	goto bT
bU:
	jk = *(*int32)(unsafe.Add(a, uint32(cc)+216))
	if jk != 0 {
		goto bV
	}
	z = O
	goto g
bW:
	eI = eH
	goto bX
b0:
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aQ = jp
	goto bY
bZ:
	ag = af
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = 0
	if base.B2i32(ag == eK)|base.B2i32(eJ == ag) != 0 {
		eL = base.B2i32(ag != eK)
		goto b1
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ag = jo
	goto di
b2:
	if aH&1 == 0 {
		goto aA
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+216))
	if eN == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	jq = Fn4421(m, eN, s)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jq
	o = 1
	goto e
aA:
	js = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+60))
	m.StepsLeft = b - 1
	ai = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, h, s, 0)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai == 0 {
		goto k
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	if jv != 1 {
		cg = ai
		goto aB
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if P == 0 {
		goto ay
	}
	if i == P {
		cg = ai
		goto aB
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if jw&1 != 0 {
		goto dj
	}
	eS = i
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	eT = base.B2i32(aR == P)
	if aR == P {
		aS = eT
		goto L
	}
	if aR != 0 {
		eS = aR
		goto dk
	}
	aS = eT
L:
	eU = aS
dl:
	if eU == 0 {
		goto ay
	}
	jz = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = jz
aB:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+6)))
	z = int32(uint32(jA&4) >> 2)
	goto g
dj:
	eO = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if eO == 0 {
		goto dm
	}
	eP = eO + 1
	ce = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = eP - 1
	eQ = 0
	eR = base.B2i32(cf != eQ)
	if cf == eQ {
		aS = eR
		goto L
	}
	jx = *(*int32)(unsafe.Add(a, uint32(i)+288))
	jy = *(*int32)(unsafe.Add(a, uint32(jx+ce)))
	if jy != P {
		eP = cf
		ce = ce + 4
		goto dn
	}
	aS = eR
	goto L
dm:
	eU = 0
	goto dl
b3:
	m.StepsLeft = b - 1
	jB = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, ah, s)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	aT = jB
	goto b4
do:
	if R == 0 {
		o = aU
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV != aj {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	o = aU
	goto e
o:
	goto do
b6:
	jI = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = jI
	goto o
b7:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if jJ != 1 {
		R = ch
		goto o
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if jK != 0 {
		R = ch
		goto o
	}
	goto b8
dp:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if jM&1 != 0 {
		goto dr
	}
	e0 = aV
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	e1 = base.B2i32(aW == aj)
	if aW == aj {
		aX = e1
		goto M
	}
	if aW != 0 {
		e0 = aW
		goto ds
	}
	aX = e1
M:
	e2 = aX
dt:
	if e2 == 0 {
		o = aU
		goto e
	}
	goto dq
dr:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)+272))
	if eW == 0 {
		goto du
	}
	eX = eW + 1
	cj = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = eX - 1
	eY = 0
	eZ = base.B2i32(ck != eY)
	if ck == eY {
		aX = eZ
		goto M
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aV)+288))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+cj)))
	if jO != aj {
		eX = ck
		cj = cj + 4
		goto dv
	}
	aX = eZ
	goto M
du:
	e2 = 0
	goto dt
dc:
	if l5 == 0 {
		goto r
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e4 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = jQ + e4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = jP + e4
	e5 = 0
	m.StepsLeft = b - 1
	jR = Fn4445(m, l5, e5, 8698621, c+192)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	o = e5
	goto e
az:
	if aZ&1 != 0 {
		o = aY
		goto e
	}
	cm = 0
	if f == cm {
		ak = cm
		goto aC
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e8 == 0 {
		ak = cm
		goto aC
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	ak = jY
aC:
	jZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if jZ == ak {
		o = aY
		goto e
	}
	if aZ&4 == 0 {
		goto dw
	}
dx:
	if l5 == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fe != 0 {
		goto dy
	}
dz:
	j3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ff = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	if ff&4 != 0 {
		goto dA
	}
	fg = 8581714
dB:
	if ff&1 != 0 {
		goto dC
	}
	fh = fg
dD:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(d)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fh
	fi = 16
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = j7 + fi
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = j5 + fi
	fj = 0
	m.StepsLeft = b - 1
	j8 = Fn4445(m, l5, fj, 8698658, c+176)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	o = fj
	goto e
dw:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e9 != 0 {
		goto dE
	}
	fa = S
dF:
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	a0 = fb
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 == 0 {
		goto dH
	}
	if ak != a0 {
		goto dI
	}
	fd = 1
dJ:
	if fd != 0 {
		o = aY
		goto e
	}
	goto dx
dE:
	fa = e9
	goto dF
dI:
	j1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a0 = j1
	goto dG
dH:
	al = ak
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = 0
	if base.B2i32(al == fc)|base.B2i32(fb == al) != 0 {
		fd = base.B2i32(al != fc)
		goto dJ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	al = j0
	goto dK
dy:
	m.StepsLeft = b - 1
	Fn4930(m, fe)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto dz
dA:
	fg = 8540116
	goto dB
dC:
	fh = 8606182
	goto dD
db:
	kb = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = 16
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = s + fl
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kb + fl
	fm = 0
	m.StepsLeft = b - 1
	kc = Fn4445(m, l5, fm, 8714375, c+144)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	o = fm
	goto e
af:
	if k != 0 {
		goto dL
	}
	if l5 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = G
	fR = 0
	m.StepsLeft = b - 1
	kS = Fn4445(m, l5, fR, 8553508, c+112)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	g = fR
	goto b
bw:
	co = 0
	goto bx
by:
	cq = 0
	if l5 == cq {
		g = cq
		goto b
	}
	m.StepsLeft = b - 1
	kq = Fn4987(m, 8553535)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = kq
	g = cq
	goto b
x:
	m.StepsLeft = b - 1
	kL = Fn768(m, v, r, f, d, c+271, l5, base.B2i32(k|fx != 0))
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL != 0 {
		goto bC
	}
	cA = 0
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kN&64 != 0 {
		g = cA
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(v)))
	fQ = kO - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fQ
	if fQ != 0 {
		g = cA
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, v)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	g = cA
	goto b
bz:
	cu = 0
	T = f
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		H = cu
		goto s
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if ky == 8 {
		goto dN
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cv != 0 {
		goto dO
	}
dP:
	kC = *(*int32)(unsafe.Add(a, uint32(T)+32))
	T = kC
	goto dM
dQ:
	if H == 0 {
		an = e
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if r != a1 {
		goto dR
	}
dS:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am != r {
		goto dT
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	an = H + 16
	goto n
s:
	goto dQ
dN:
	kz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	H = kz
	goto s
dO:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if kA != 1 {
		H = cu
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if kB != 0 {
		H = cu
		goto s
	}
	goto dP
dR:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if kD&1 != 0 {
		goto dV
	}
	fF = a1
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	fG = base.B2i32(a2 == r)
	if a2 == r {
		a3 = fG
		goto N
	}
	if a2 != 0 {
		fF = a2
		goto dW
	}
	a3 = fG
N:
	fH = a3
dX:
	if fH == 0 {
		an = e
		goto n
	}
	goto dS
dV:
	fB = *(*int32)(unsafe.Add(a, uint32(a1)+272))
	if fB == 0 {
		goto dY
	}
	fC = fB + 1
	cw = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = fC - 1
	fD = 0
	fE = base.B2i32(cx != fD)
	if cx == fD {
		a3 = fE
		goto N
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a1)+288))
	kF = *(*int32)(unsafe.Add(a, uint32(kE+cw)))
	if kF != r {
		fC = cx
		cw = cw + 4
		goto dZ
	}
	a3 = fE
	goto N
dY:
	fH = 0
	goto dX
dT:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if kG&1 != 0 {
		goto d0
	}
	fM = r
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	fN = base.B2i32(a4 == am)
	if a4 == am {
		a5 = fN
		goto O
	}
	if a4 != 0 {
		fM = a4
		goto d1
	}
	a5 = fN
O:
	fO = a5
d2:
	if fO == 0 {
		an = e
		goto n
	}
	goto dU
d0:
	fI = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if fI == 0 {
		goto d3
	}
	fJ = fI + 1
	cy = 0
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = fJ - 1
	fK = 0
	fL = base.B2i32(cz != fK)
	if cz == fK {
		a5 = fL
		goto O
	}
	kH = *(*int32)(unsafe.Add(a, uint32(r)+288))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+cy)))
	if kI != am {
		fJ = cz
		cy = cy + 4
		goto d4
	}
	a5 = fL
	goto O
d3:
	fO = 0
	goto d2
bA:
	fP = ct + 16
	goto bB
dL:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if kQ&64 == 0 {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	f3 = k
	t = F
	a8 = 0
	goto T
d5:
	kR = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = kR + 1
	goto d6
bD:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if fT == 0 {
		goto d7
	}
	fU = fT + 1
	cB = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = fU - 1
	fV = 0
	fW = base.B2i32(cC != fV)
	if cC == fV {
		a7 = fW
		goto y
	}
	kY = *(*int32)(unsafe.Add(a, uint32(k)+288))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+cB)))
	if kZ != U {
		fU = cC
		cB = cB + 4
		goto d8
	}
	a7 = fW
	goto y
d7:
	fZ = 0
	goto bF
bs:
	base.MemoryCopy(m, f2, G+cr+2, ao)
	goto bt
d:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if mx&64 != 0 {
		goto aD
	}
	my = *(*int32)(unsafe.Add(a, uint32(l)))
	hi = my - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = hi
	if hi != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
aD:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if mA&64 != 0 {
		goto aE
	}
	mB = *(*int32)(unsafe.Add(a, uint32(t)))
	hj = mB - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
aE:
	hk = *(*int32)(unsafe.Add(a, uint32(h)))
	if hk == 0 {
		g = p
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mD
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	if hl == 0 {
		g = p
		goto b
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+4)))
	if mE&16 == 0 {
		g = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	g = p
	goto b
t:
	p = 0
	goto d
j:
	if l5 == 0 {
		goto t
	}
	hf = *(*int32)(unsafe.Add(a, uint32(e)))
	if hf != 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 16
	hh = 0
	m.StepsLeft = b - 1
	mv = Fn4445(m, l5, hh, 8406058, c)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	p = hh
	goto d
aF:
	m.StepsLeft = b - 1
	Fn708(m, d)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto j
f:
	bp = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(c5 == 0)|B != 0 {
		p = bp
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bq&64 != 0 {
		goto ea
	}
	if bq&16 != 0 {
		goto aG
	}
	ma = *(*int32)(unsafe.Add(a, uint32(h)))
	if ma != 0 {
		goto aG
	}
	if l5 == 0 {
		goto t
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g1 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mc + g1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mb + g1
	g2 = 0
	m.StepsLeft = b - 1
	md = Fn4445(m, l5, g2, 8395184, c+32)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	p = g2
	goto d
ac:
	B = 0
	goto f
a2:
	gY = *(*int32)(unsafe.Add(a, uint32(f4)+188))
	*(*int32)(unsafe.Add(a, uint32(d))) = gY
	if gY == 0 {
		goto j
	}
	goto ac
a0:
	cF = 1
	f8 = f5 - cF
	if f8 != 0 {
		cD = cD + cF
		cE = cE + cF
		f5 = f8
		goto aZ
	}
	f9 = 0
	goto a1
a3:
	m.StepsLeft = b - 1
	lc = Fn4485(m, l)
	a = m.M
	b = m.StepsLeft
	ld = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = ld
	goto a4
U:
	cL = 0
	goto a6
a7:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if lj&1 != 0 {
		goto eb
	}
	gn = bb
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	gp = base.B2i32(bc == A)
	if bc == A {
		bd = gp
		goto P
	}
	if bc != 0 {
		gn = bc
		goto ec
	}
	bd = gp
P:
	gq = bd
ed:
	if gq == 0 {
		goto h
	}
	goto a8
eb:
	gj = *(*int32)(unsafe.Add(a, uint32(bb)+272))
	if gj == 0 {
		goto ee
	}
	gk = gj + 1
	cN = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = gk - 1
	gl = 0
	gm = base.B2i32(cO != gl)
	if cO == gl {
		bd = gm
		goto P
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bb)+288))
	ll = *(*int32)(unsafe.Add(a, uint32(lk+cN)))
	if ll != A {
		gk = cO
		cN = cN + 4
		goto ef
	}
	bd = gm
	goto P
ee:
	gq = 0
	goto ed
a9:
	m.StepsLeft = b - 1
	lm = Fn4485(m, l)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = ln
	goto ba
Y:
	cU = 0
	goto bc
bd:
	lv = *(*int32)(unsafe.Add(a, uint32(cW)+216))
	if lv != 0 {
		goto be
	}
	B = V
	goto f
bf:
	gD = gC
	goto bg
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bh = lA
	goto bh
bi:
	ar = aq
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = 0
	if base.B2i32(ar == gF)|base.B2i32(gE == ar) != 0 {
		gG = base.B2i32(ar != gF)
		goto bk
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ar = lz
	goto eg
bl:
	if a8&1 == 0 {
		goto aH
	}
	gI = *(*int32)(unsafe.Add(a, uint32(k)+216))
	if gI == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	lB = Fn4421(m, gI, t)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lB
	p = 1
	goto d
aH:
	lD = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+60))
	m.StepsLeft = b - 1
	at = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, h, t, 0)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		goto j
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	if lG != 1 {
		c0 = at
		goto aI
	}
	W = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if W == 0 {
		goto aF
	}
	if W == k {
		c0 = at
		goto aI
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if lH&1 != 0 {
		goto eh
	}
	gN = k
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	gO = base.B2i32(bi == W)
	if bi == W {
		bj = gO
		goto Q
	}
	if bi != 0 {
		gN = bi
		goto ei
	}
	bj = gO
Q:
	gP = bj
ej:
	if gP == 0 {
		goto aF
	}
	lK = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = lK
aI:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+6)))
	B = int32(uint32(lL&4) >> 2)
	goto f
eh:
	gJ = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if gJ == 0 {
		goto ek
	}
	gK = gJ + 1
	cY = 0
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = gK - 1
	gL = 0
	gM = base.B2i32(cZ != gL)
	if cZ == gL {
		bj = gM
		goto Q
	}
	lI = *(*int32)(unsafe.Add(a, uint32(k)+288))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI+cY)))
	if lJ != W {
		gK = cZ
		cY = cY + 4
		goto el
	}
	bj = gM
	goto Q
ek:
	gP = 0
	goto ej
bm:
	m.StepsLeft = b - 1
	lM = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, t)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	bk = lM
	goto bn
em:
	if Y == 0 {
		p = bl
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm != au {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	p = bl
	goto d
l:
	goto em
bp:
	lT = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = lT
	goto l
bq:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if lU != 1 {
		Y = c1
		goto l
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if lV != 0 {
		Y = c1
		goto l
	}
	goto br
en:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if lX&1 != 0 {
		goto ep
	}
	gV = bm
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	gW = base.B2i32(bn == au)
	if bn == au {
		bo = gW
		goto R
	}
	if bn != 0 {
		gV = bn
		goto eq
	}
	bo = gW
R:
	gX = bo
er:
	if gX == 0 {
		p = bl
		goto d
	}
	goto eo
ep:
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+272))
	if gR == 0 {
		goto es
	}
	gS = gR + 1
	c3 = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = gS - 1
	gT = 0
	gU = base.B2i32(c4 != gT)
	if c4 == gT {
		bo = gU
		goto R
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bm)+288))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY+c3)))
	if lZ != au {
		gS = c4
		c3 = c3 + 4
		goto et
	}
	bo = gU
	goto R
es:
	gX = 0
	goto er
ea:
	if l5 == 0 {
		goto t
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l7 + gZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l6 + gZ
	g0 = 0
	m.StepsLeft = b - 1
	l8 = Fn4445(m, l5, g0, 8698621, c - -64)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	p = g0
	goto d
aG:
	if bq&1 != 0 {
		p = bp
		goto d
	}
	c6 = 0
	if f == c6 {
		av = c6
		goto aJ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g3 == 0 {
		av = c6
		goto aJ
	}
	mf = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	av = mf
aJ:
	mg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if mg == av {
		p = bp
		goto d
	}
	if bq&4 == 0 {
		goto eu
	}
ev:
	if l5 == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g9 != 0 {
		goto ew
	}
ex:
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	ha = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if ha&4 != 0 {
		goto ey
	}
	hb = 8581714
ez:
	if ha&1 != 0 {
		goto eA
	}
	hc = hb
eB:
	ml = *(*int32)(unsafe.Add(a, uint32(e)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(d)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hc
	hd = 16
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mo + hd
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mm + hd
	he = 0
	m.StepsLeft = b - 1
	mp = Fn4445(m, l5, he, 8698658, c+48)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	p = he
	goto d
eu:
	g4 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if g4 != 0 {
		goto eC
	}
	g5 = Z
eD:
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+12))
	br = g6
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 0 {
		goto eF
	}
	if av != br {
		goto eG
	}
	g8 = 1
eH:
	if g8 != 0 {
		p = bp
		goto d
	}
	goto ev
eC:
	g5 = g4
	goto eD
eG:
	mi = *(*int32)(unsafe.Add(a, uint32(br)+8))
	br = mi
	goto eE
eF:
	aw = av
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = 0
	if base.B2i32(aw == g7)|base.B2i32(g6 == aw) != 0 {
		g8 = base.B2i32(aw != g7)
		goto eH
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aw = mh
	goto eI
ew:
	m.StepsLeft = b - 1
	Fn4930(m, g9)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto ex
ey:
	hb = 8540116
	goto ez
eA:
	hc = 8606182
	goto eB
d9:
	ms = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	c7 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t + c7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ms + c7
	hg = 0
	m.StepsLeft = b - 1
	mt = Fn4445(m, l5, hg, 8714375, c+c7)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	p = hg
	goto d
aX:
	m.StepsLeft = b - 1
	mG = Fn766(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mG
	goto aY
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ci, d, c, aS, R, aT, g4, cj, g5, g6, g7, g8, g9, ha, E, S int32
	var aU, aV, aW, e, f, g, y, q, aX, aY, o, v, aZ, hb, hc, ck int32
	var n, h, F, cl, cm, hd, a0, cn, he, hf, T, a1, hg, co, cp, cq int32
	var hh, U, a2, hi, cr, cs, ct, cu, a3, cv, a4, cw, cx, V, cy, hj int32
	var cz, cA, cB, hk, hl, hm, hn, ho, z, cC, hp, cD, cE, hq, hr, hs int32
	var ht, hu, hv, hw, hx, cF, cG, cH, hy, W, a5, hz, cI, cJ, cK, cL int32
	var a6, cM, a7, cN, cO, X, cP, hA, cQ, cR, cS, hB, hC, hD, hE, hF int32
	var a8, hG, hH, cT, cU, cV, hI, Y, a9, hJ, cW, cX, cY, cZ, ba, c0 int32
	var bb, c1, c2, Z, c3, hK, c4, c5, c6, hL, hM, hN, hO, hP, c7, hQ int32
	var hR, c8, c9, da, db, hS, aa, bc, hT, dc, dd, de, df, bd, dg, be int32
	var dh, di, ab, dj, hU, dk, dl, dm, hV, hW, hX, hY, ac, hZ, dn, do int32
	var dp, h0, ad, bf, h1, dq, dr, ds, dt, bg, du, bh, dv, dw, ae, dx int32
	var h2, dy, dz, dA, h3, h4, h5, h6, h7, h8, h9, ia, ib, dB, dC, dD int32
	var ic, af, bi, id, dE, dF, dG, dH, bj, dI, bk, ag, ah, ai, dJ, ie int32
	var dK, dL, dM, ig, dN, ih, ii, ij, ik, dO, dP, dQ, il, aj, bl, im int32
	var dR, dS, dT, dU, bm, dV, bn, dW, dX, ak, dY, in, dZ, d0, d1, io int32
	var ip, iq, ir, d2, is, d3, d4, d5, it, al, bo, iu, d6, d7, d8, d9 int32
	var bp, ea, bq, eb, ec, am, ed, iv, ee, ef, eg, iw, ix, iy, iz, iA int32
	var eh, iB, ei, br, bs, G, bt, ej, ek, el, em, iC, an, bu, iD, en int32
	var eo, ep, eq, bv, er, bw, es, et, ao, eu, iE, ev, ew, ex, ey, ap int32
	var bx, ez, iF, by, iG, iH, eA, eB, eC, iI, aq, bz, iJ, eD, eE, eF int32
	var eG, bA, eH, bB, eI, eJ, ar, eK, iK, eL, eM, eN, iL, iM, iN, iO int32
	var eO, eP, eQ, eR, iP, as, bC, iQ, eS, eT, eU, eV, bD, eW, bE, eX int32
	var eY, at, eZ, iR, e0, e1, e2, iS, iT, iU, iV, e3, e4, e5, e6, iW int32
	var au, bF, iX, e7, e8, e9, fa, bG, fb, bH, fc, fd, av, fe, iY, ff int32
	var fg, fh, iZ, i0, i1, fi, i2, i3, fj, fk, fl, i4, aw, bI, i5, fm int32
	var fn, fo, fp, bJ, fq, bK, fr, fs, ax, ft, i6, fu, fv, fw, i7, i8 int32
	var i9, fx, ja, jb, fy, jc, A, ay, jd, je, jf, bL, fz, jg, jh, ji int32
	var jj, fA, fB, fC, jk, az, bM, jl, fD, fE, fF, fG, bN, fH, bO, aA int32
	var aB, aC, fI, jm, fJ, fK, fL, jn, jo, p, fM, H, jp, I, jq, bP int32
	var jr, js, fN, J, fO, fP, jt, bQ, ju, jv, t, r, fQ, jw, fR, jx int32
	var aD, bR, jy, jz, fS, fT, fU, jA, aE, bS, jB, fV, fW, fX, fY, bT int32
	var fZ, bU, bV, bW, aF, f0, jC, f1, f2, f3, jD, f4, jE, jF, jG, bX int32
	var jH, jI, jJ, jK, bY, jL, jM, jN, f5, jO, jP, jQ, f6, jR, jS, bZ int32
	var aG, jT, jU, f7, f8, jV, jW, f9, jX, jY, jZ, ga, gb, gc, b0, b1 int32
	var K, gd, ge, j0, L, gf, u, s, j1, aH, j2, w, j3, aI, j4, aJ int32
	var j5, N, b2, b3, j6, aK, j7, j8, B, gg, gh, gi, b4, gj, b5, gk int32
	var b6, b7, j9, b8, gl, ka, b9, kb, ca, gm, kc, gn, kd, ke, cb, gp int32
	var i, j, k, l, gq, gr, gs, gt, gu, kf, gv, gw int32
	var gx, x, gy, kg, gz, kh, gA, gB, gC, O, gD, gE, gF, ki, gG, gH int64
	var kj, P, gI, gJ, gK, gL, gM, gN, gO, gP, Q, kk, kl, gQ, aL, km int64
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, gR, aM, kw, kx, ky, kz, kA int64
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, C, gS, gT int64
	var cc, gU, kO, kP, gV, aN, aO, D, aP, cd, kQ, kR, ce, aQ, gW, aR int64
	var kS, gX, gY, cf, gZ, g0, g1, g2, g3, cg, ch, kT int64
	var kU, kV float64
	_ = js
	ci = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	base.MemoryFill(m, d+-52, ci, int32(48))
	m.StepsLeft = b - 1
	aT = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = gx
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	m.StepsLeft = b - 1
	cj = Fn972(m)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cj
	x = -9999999
	*(*int64)(unsafe.Add(a, uint32(cj))) = x
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g6)+16)) = x
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g7)+8)) = x
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g8)+24)) = x
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g9)+32)) = x
	ha = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ha)+40)) = x
	E = -9999999
	S = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(S)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	aU = ci
	aV = l1
	aW = l0
	e = E
	f = E
	g = E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aW
	q = aV
	aX = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	o = base.I32_extend8_s(aY)
	v = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if v != 0 {
		goto H
	}
	if o == 0 {
		goto f
	}
	if aU&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 538, 8609880, l1, q)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
J:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ga == 0 {
		goto f
	}
	gb = ga
K:
	gc = 0
	b0 = gb
	b1 = y + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gc|base.B2i32(b0&255 == 0) != 0 {
		goto f
	}
	K = aS
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = 15
	if K == 0 {
		L = gd
		goto o
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ge == 0 {
		L = gd
		goto o
	}
	if base.I32_extend8_s(b0)&255 != ge {
		goto N
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = j0
o:
	switch L - 23 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	if L == 0 {
		aH = L
		goto g
	}
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 539, 8427403, l1, q)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	aH = 1
g:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	gc = aH
	b0 = j2
	b1 = b1 + 1
	goto L
Q:
	m.StepsLeft = b
	return ke
a:
	m.StepsLeft = b
	return 0
p:
	y = y + 1
	q = gv
	aX = gw
	goto G
q:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aU = gq
	aV = kf
	aW = gr + 1
	e = gs
	f = gt
	g = gu
	goto F
b:
	gq = aU
	gr = i
	gs = j
	gt = k
	gu = l
	goto q
h:
	gp = 1
	*(*int32)(unsafe.Add(a, uint32(br)+184)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cb + gp
	if P == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(br)+24)) = P + gL
	i = h
	j = e
	k = f
	l = g
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kD = *(*int64)(unsafe.Add(a, uint32(w)+24))
	if kD == -9999999 {
		goto R
	}
	aI = w
S:
	kH = *(*int64)(unsafe.Add(a, uint32(aI)+32))
	if kH == -9999999 {
		goto T
	}
	aJ = aI
U:
	kI = *(*int64)(unsafe.Add(a, uint32(aJ)+40))
	if kI == -9999999 {
		goto V
	}
	N = aJ
W:
	kJ = *(*int64)(unsafe.Add(a, uint32(N)+48))
	if kJ != -9999999 {
		b2 = N
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(N)+48)) = 0
	b2 = N
r:
	kK = *(*int64)(unsafe.Add(a, uint32(b2)))
	if kK != -9999999 {
		goto X
	}
Y:
	if g == -9999999 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kL = *(*int64)(unsafe.Add(a, uint32(aK)))
	if kL != -9999999 {
		goto t
	}
	kM = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if kM != -9999999 {
		goto t
	}
	kN = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if kN == -9999999 {
		B = aK
		goto Z
	}
t:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 549, 8577464, l1, q)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	B = j8
Z:
	C = base.I64_extend_i32_s(g)
	if f == -9999999 {
		goto aa
	}
	gg = f
ab:
	if e == -9999999 {
		goto ac
	}
	gh = e
ad:
	gS = 7
	gT = 1
	m.StepsLeft = b - 1
	cc = Fn957(m, C, gT, gT)
	a = m.M
	b = m.StepsLeft
	if 4 < cc {
		goto ae
	}
	gU = cc
af:
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	gi = 0
	if base.B2i32(C&3 == 0) == gi {
		b4 = gi
		goto u
	}
	kO = base.I64_rem_s(C, int64(100))
	if base.B2i32(kO == 0) == 0 {
		b4 = 1
		goto u
	}
	kP = base.I64_rem_s(C, int64(400))
	b4 = base.B2i32(kP == 0)
u:
	gV = 1
	gj = b4
	aN = C + gV
	aO = base.I64_extend_i32_s(gg)*gS + base.I64_extend_i32_s(gh) - gU - 7 + gV
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aO {
		goto ah
	}
	aR = aN - 2
	*(*int64)(unsafe.Add(a, uint32(B))) = aR
	if base.B2i32(aR&3 == 0) == 0 {
		goto ai
	}
	kS = base.I64_rem_s(aR, int64(100))
	if base.B2i32(kS == 0) == 0 {
		goto aj
	}
	gX = base.I64_rem_s(aR, int64(400))
	j9 = base.B2i32(gX == 0)
	if gX == 0 {
		goto ak
	}
	gY = 365
al:
	b8 = j9
	cf = gY
v:
	gj = b8
	aN = aN - 1
	aO = cf + aO
	goto ag
H:
	if o == 0 {
		gb = v
		goto K
	}
	if R != 0 {
		goto am
	}
	n = aV
	h = aW
an:
	F = aS
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 15
	if F == 0 {
		a0 = cl
		goto w
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cm == 0 {
		a0 = cl
		goto w
	}
	if v&255 != cm {
		goto ap
	}
	hd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	a0 = hd
w:
	switch a0 {
	case 0:
		gq = 1
		gr = h
		gs = e
		gt = f
		gu = g
		goto q
	case 1:
		goto aq
	case 2, 3:
		goto ar
	case 4:
		goto as
	default:
	case 6:
		goto at
	case 7:
		goto au
	case 9:
		goto av
	case 10:
		goto aw
	case 11, 12:
		goto ax
	case 13, 14:
		goto ay
	case 16:
		goto az
	case 17:
		goto aA
	case 18:
		goto aB
	case 19:
		goto aC
	case 20, 21:
		goto aD
	case 22:
		goto aE
	case 23:
		goto aF
	case 24:
		goto aG
	case 25:
		goto aH
	case 26:
		goto aI
	case 27:
		goto aJ
	case 28, 29:
		goto aK
	case 30, 31:
		goto aL
	case 32:
		goto aM
	case 33:
		goto aN
	case 34:
		goto aO
	case 36:
		goto aP
	case 37:
		goto aQ
	case 38:
		goto aR
	case 39:
		goto aS
	case 40:
		goto aT
	}
	if v != o {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
am:
	aZ = v & 255
	hb = base.B2i32(aZ == R)
	if (aX|hb)&1 != 0 {
		goto aW
	}
aX:
	if v != o {
		goto aY
	}
aZ:
	ck = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ck
	gv = ck
	gw = 0
	goto p
x:
	n = q
	h = y
	goto an
a0:
	if aZ == R {
		gv = q
		gw = 1
		goto p
	}
	goto x
aW:
	if aX&1 == 0 {
		goto a0
	}
	if R != aZ {
		goto x
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 548, 8571976, l1, q)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto aZ
aN:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch aY - 43 {
	case 0, 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(bZ)+56)) = -9999999
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 547, 8448275, l1, n)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aM:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	jP = Fn1030(m, d+-4, f5+68, f5, d+-56, jO)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f6)+56)) = jP
	jR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jR != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+192)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
as:
	m.StepsLeft = b - 1
	kv = Fn1037(m, d+-4, 1)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	bY = base.I32_wrap_i64(kv)
	if bY == -9999999 {
		goto a4
	}
	if uint32(bY-8) <= 4294967288 {
		goto a5
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jN)+188)) = 1
a6:
	i = h
	j = bY
	k = f
	l = g
	goto b
aO:
	m.StepsLeft = b - 1
	ku = Fn1037(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	bX = base.I32_wrap_i64(ku)
	if bX == -9999999 {
		goto a7
	}
	if uint32(bX-54) <= 4294967242 {
		goto a8
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jJ)+188)) = 1
a9:
	i = h
	j = e
	k = bX
	l = g
	goto b
aT:
	m.StepsLeft = b - 1
	kt = Fn1037(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	f4 = base.I32_wrap_i64(kt)
	if f4 == -9999999 {
		goto ba
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jF)+188)) = 1
	i = h
	j = e
	k = f
	l = f4
	goto b
aJ:
	aD = n + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aD
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	jy = 8665255
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if jz == bR&255 {
		goto bc
	}
	fS = 18
	fT = 8665256
	fU = bR & 255
	jA = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if base.B2i32(fU == jA)|0 == 0 {
		goto bd
	}
	fZ = fT
	bU = fS
be:
	if bU == 0 {
		goto bf
	}
	bV = fZ
	bW = bU
y:
	aF = bV
	f0 = bW
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bR&255 == jC {
		goto bh
	}
	f1 = 1
	f2 = f0 - f1
	if f2 != 0 {
		aF = aF + f1
		f0 = f2
		goto bg
	}
bf:
	f3 = 0
bi:
	if f3 == 0 {
		aD = aD + 1
		goto bb
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aw:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fQ == 0 {
		goto bj
	}
	fR = h + 1
	if fQ != o&255 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = fR
	j = e
	k = f
	l = g
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aG:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	km = *(*int64)(unsafe.Add(a, uint32(r)))
	if km == -9999999 {
		goto bl
	}
bm:
	kn = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if kn == -9999999 {
		goto bn
	}
bo:
	ko = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if ko == -9999999 {
		goto bp
	}
bq:
	kp = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if kp == -9999999 {
		goto br
	}
bs:
	kq = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if kq == -9999999 {
		goto bt
	}
bu:
	kr = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if kr == -9999999 {
		goto bv
	}
bw:
	ks = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if ks == -9999999 {
		goto bx
	}
by:
	i = h
	j = e
	k = f
	l = g
	goto b
aF:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 0
	gQ = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t))) = 1970
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = aL
	i = h
	j = e
	k = f
	l = g
	goto b
aI:
	if v != o {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aq:
	J = aS
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 15
	if J == 0 {
		bQ = fO
		goto z
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fP == 0 {
		bQ = fO
		goto z
	}
	if o&255 != fP {
		goto bB
	}
	jt = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bQ = jt
z:
	if bQ != 26 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
av:
	jg = 8665274
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if jh == o&255 {
		goto bD
	}
	ji = 8665275
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if jj == o&255 {
		aA = ji
		aB = 12
		goto i
	}
	fA = 11
	fB = 8665276
	fC = o & 255
	jk = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(fC == jk)|0 == 0 {
		goto bE
	}
	fH = fB
	bO = fA
bF:
	if bO == 0 {
		goto bG
	}
	aA = fH
	aB = bO
i:
	aC = aA
	fI = aB
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if o&255 == jm {
		goto bI
	}
	fJ = 1
	fK = fI - fJ
	if fK != 0 {
		aC = aC + fJ
		fI = fK
		goto bH
	}
bG:
	fL = 0
bJ:
	if fL == 0 {
		goto bK
	}
bL:
	m.StepsLeft = b - 1
	Q = Fn1039(m, d+-52, d+-4, 24)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fM
	*(*int64)(unsafe.Add(a, uint32(p)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = Q
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = H
	jp = m.G0
	I = jp - 16
	m.G0 = I
	jq = *(*int32)(unsafe.Add(a, uint32(p)+216))
	switch jq - fM {
	case 0, 1:
		goto bM
	case 2:
		goto bN
	default:
	}
	m.StepsLeft = b - 1
	Fn952(m, p, Q)
	a = m.M
	b = m.StepsLeft
A:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(p)+212)) = fN
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fN
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = H
	m.G0 = I + 16
	i = h
	j = e
	k = f
	l = g
	goto b
aP:
	fy = d + -4
	jc = *(*int32)(unsafe.Add(a, uint32(fy)))
	A = jc
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(ay == 9)|base.B2i32(ay == 32) != 0 {
		bL = 1
		goto B
	}
	if ay != 194 {
		goto bP
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jf != 160 {
		goto c
	}
	bL = 2
B:
	fz = bL + A
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	A = fz
	goto bO
aB:
	fj = 8665276
	fk = 11
	fl = o & 255
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(fl == i4)|0 == 0 {
		goto bQ
	}
	fq = fj
	bK = fk
bR:
	if bK == 0 {
		goto bS
	}
	fr = fq
	fs = bK
bT:
	ax = fr
	ft = fs
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if o&255 == i6 {
		goto bV
	}
	fu = 1
	fv = ft - fu
	if fv != 0 {
		ax = ax + fu
		ft = fv
		goto bU
	}
bS:
	fw = 0
bW:
	if fw == 0 {
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	gP = Fn1037(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if gP != -9999999 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 540, 8573475, l1, n)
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
aA:
	e4 = 8665276
	e5 = 11
	e6 = o & 255
	iW = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(e6 == iW)|0 == 0 {
		goto b1
	}
	fb = e4
	bH = e5
b2:
	if bH == 0 {
		goto b3
	}
	fc = fb
	fd = bH
b4:
	av = fc
	fe = fd
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if o&255 == iY {
		goto b6
	}
	ff = 1
	fg = fe - ff
	if fg != 0 {
		av = av + ff
		fe = fg
		goto b5
	}
b3:
	fh = 0
b7:
	if fh == 0 {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	gO = Fn1037(m, d+-4, 6)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if gO != -9999999 {
		goto ca
	}
cb:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 533, 8573432, l1, n)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aH:
	eP = 8665276
	eQ = 11
	eR = o & 255
	iP = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(eR == iP)|0 == 0 {
		goto cc
	}
	eW = eP
	bE = eQ
cd:
	if bE == 0 {
		goto ce
	}
	eX = eW
	eY = bE
cf:
	at = eX
	eZ = eY
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if o&255 == iR {
		goto ch
	}
	e0 = 1
	e1 = eZ - e0
	if e1 != 0 {
		at = at + e0
		eZ = e1
		goto cg
	}
ce:
	e2 = 0
ci:
	if e2 == 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	gN = Fn1038(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if gN != -9999999 {
		goto cl
	}
cm:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 532, 8573520, l1, n)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aC:
	eA = 8665276
	eB = 11
	eC = o & 255
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(eC == iI)|0 == 0 {
		goto cn
	}
	eH = eA
	bB = eB
co:
	if bB == 0 {
		goto cp
	}
	eI = eH
	eJ = bB
cq:
	ar = eI
	eK = eJ
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if o&255 == iK {
		goto cs
	}
	eL = 1
	eM = eK - eL
	if eM != 0 {
		ar = ar + eL
		eK = eM
		goto cr
	}
cp:
	eN = 0
ct:
	if eN == 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	gM = Fn1038(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if gM != -9999999 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 531, 8573339, l1, n)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
az:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gH = *(*int64)(unsafe.Add(a, uint32(eh)+24))
	if gH == -9999999 {
		goto cy
	}
	br = eh
	P = gH
cz:
	bs = 0
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = n + bs
	bt = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ej = bt & 255
	if ej == 0 {
		goto j
	}
	ek = 8480812
	el = 5
	em = bt & 255
	iC = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if base.B2i32(em == iC)|0 == 0 {
		goto cB
	}
	er = ek
	bw = el
cC:
	if bw == 0 {
		goto cD
	}
	es = er
	et = bw
cE:
	ao = es
	eu = et
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bt&255 == iE {
		goto cG
	}
	ev = 1
	ew = eu - ev
	if ew != 0 {
		ao = ao + ev
		eu = ew
		goto cF
	}
cD:
	ex = 0
cH:
	if ex == 0 {
		goto cI
	}
	if P == 12 {
		goto cJ
	}
	gI = 0
cK:
	gJ = 12
	if P != gJ {
		goto cL
	}
	gK = 0
cM:
	if ej|32 == 97 {
		goto cN
	}
	gL = gK
cO:
	ap = G + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ap
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bx != 46 {
		goto cP
	}
	ez = G + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ez
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if iF|32 != 109 {
		goto j
	}
	by = G + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = by
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if iG == 46 {
		cb = by
		goto h
	}
j:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 530, 8573110, l1, n)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
ay:
	d3 = 8665276
	d4 = 11
	d5 = o & 255
	it = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(d5 == it)|0 == 0 {
		goto cQ
	}
	ea = d3
	bq = d4
cR:
	if bq == 0 {
		goto cS
	}
	eb = ea
	ec = bq
cT:
	am = eb
	ed = ec
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if o&255 == iv {
		goto cV
	}
	ee = 1
	ef = ed - ee
	if ef != 0 {
		am = am + ee
		ed = ef
		goto cU
	}
cS:
	eg = 0
cW:
	if eg == 0 {
		goto cX
	}
cY:
	m.StepsLeft = b - 1
	gG = Fn1037(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iy)+24)) = gG
	if gG == -9999999 {
		goto cZ
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iA)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
ax:
	dO = 8665276
	dP = 11
	dQ = o & 255
	il = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(dQ == il)|0 == 0 {
		goto c0
	}
	dV = dO
	bn = dP
c1:
	if bn == 0 {
		goto c2
	}
	dW = dV
	dX = bn
c3:
	ak = dW
	dY = dX
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if o&255 == in {
		goto c5
	}
	dZ = 1
	d0 = dY - dZ
	if d0 != 0 {
		ak = ak + dZ
		dY = d0
		goto c4
	}
c2:
	d1 = 0
c6:
	if d1 == 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	gF = Fn1037(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iq)+24)) = gF
	if gF == -9999999 {
		goto c9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ki = *(*int64)(unsafe.Add(a, uint32(d2)+24))
	if 13 <= ki {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(d2)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aS:
	h8 = 8665274
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if h9 == o&255 {
		goto db
	}
	ia = 8665275
	ib = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if ib == o&255 {
		ag = ia
		ah = 12
		goto k
	}
	dB = 11
	dC = 8665276
	dD = o & 255
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(dD == ic)|0 == 0 {
		goto dc
	}
	dI = dC
	bk = dB
dd:
	if bk == 0 {
		goto de
	}
	ag = dI
	ah = bk
k:
	ai = ag
	dJ = ah
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if o&255 == ie {
		goto dg
	}
	dK = 1
	dL = dJ - dK
	if dL != 0 {
		ai = ai + dK
		dJ = dL
		goto df
	}
de:
	dM = 0
dh:
	if dM == 0 {
		goto di
	}
dj:
	dN = d + -52
	m.StepsLeft = b - 1
	gE = Fn1039(m, dN, d+-4, 19)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ii))) = gE
	if gE == -9999999 {
		goto dk
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ik)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aR:
	dn = 8665276
	do = 11
	dp = o & 255
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(dp == h0)|0 == 0 {
		goto dl
	}
	du = dn
	bh = do
dm:
	if bh == 0 {
		goto dn
	}
	dv = du
	dw = bh
do:
	ae = dv
	dx = dw
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if o&255 == h2 {
		goto dq
	}
	dy = 1
	dz = dx - dy
	if dz != 0 {
		ae = ae + dy
		dx = dz
		goto dp
	}
dn:
	dA = 0
dr:
	if dA == 0 {
		goto ds
	}
dt:
	m.StepsLeft = b - 1
	gD = Fn1037(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(h5))) = gD
	if gD == -9999999 {
		goto du
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(h7)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	c9 = 8665276
	da = 11
	db = o & 255
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(db == hS)|0 == 0 {
		goto dv
	}
	dg = c9
	be = da
dw:
	if be == 0 {
		goto dx
	}
	dh = dg
	di = be
dy:
	ab = dh
	dj = di
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if o&255 == hU {
		goto dA
	}
	dk = 1
	dl = dj - dk
	if dl != 0 {
		ab = ab + dk
		dj = dl
		goto dz
	}
dx:
	dm = 0
dB:
	if dm == 0 {
		goto dC
	}
dD:
	m.StepsLeft = b - 1
	gC = Fn1038(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hX))) = gC
	if gC == -9999999 {
		goto dE
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ac)+188)) = 1
	O = *(*int64)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(99 < O)|base.B2i32(O == -9999999) != 0 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < hZ {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	if O <= 69 {
		goto dF
	}
	*(*int64)(unsafe.Add(a, uint32(ac))) = O + 1900
	i = h
	j = e
	k = f
	l = g
	goto b
aL:
	m.StepsLeft = b - 1
	c7 = Fn1046(m, d+-4)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if c7 == 0 {
		goto dG
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c8)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = base.I64_extend_i32_s(c7)
	i = h
	j = e
	k = f
	l = g
	goto b
aD:
	cT = 8665276
	cU = 11
	cV = o & 255
	hI = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(cV == hI)|0 == 0 {
		goto dH
	}
	c0 = cT
	bb = cU
dI:
	if bb == 0 {
		goto dJ
	}
	c1 = c0
	c2 = bb
dK:
	Z = c1
	c3 = c2
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if o&255 == hK {
		goto dM
	}
	c4 = 1
	c5 = c3 - c4
	if c5 != 0 {
		Z = Z + c4
		c3 = c5
		goto dL
	}
dJ:
	c6 = 0
dN:
	if c6 == 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	gB = Fn1037(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = gB
	if gB == -9999999 {
		goto dQ
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hP)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
at:
	cF = 8665276
	cG = 11
	cH = o & 255
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(cH == hy)|0 == 0 {
		goto dR
	}
	cM = cF
	a7 = cG
dS:
	if a7 == 0 {
		goto dT
	}
	cN = cM
	cO = a7
dU:
	X = cN
	cP = cO
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if o&255 == hA {
		goto dW
	}
	cQ = 1
	cR = cP - cQ
	if cR != 0 {
		X = X + cQ
		cP = cR
		goto dV
	}
dT:
	cS = 0
dX:
	if cS == 0 {
		goto dY
	}
dZ:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kg = *(*int64)(unsafe.Add(a, uint32(hC)))
	if kg == -9999999 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	gz = Fn1037(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if gz == -9999999 {
		goto d2
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kh = *(*int64)(unsafe.Add(a, uint32(a8)))
	if kh == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(a8)+188)) = 1
	hG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hG)+16)) = gz + gA
	hH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn968(m, hH)
	a = m.M
	b = m.StepsLeft
	i = h
	j = e
	k = f
	l = g
	goto b
au:
	z = d + -4
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	cD = hp - 9
	if int32(1)<<(uint(cD)%32)&8388639 != 0 {
		goto d3
	}
	cE = 0
d4:
	if cE != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	hq = Fn987(m, cC, 8574717)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hs = Fn987(m, hr, 8571180)
	a = m.M
	b = m.StepsLeft
	if hs == 0 {
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hu = Fn987(m, ht, 8408396)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hw = Fn987(m, hv, 8519678)
	a = m.M
	b = m.StepsLeft
	if hw != 0 {
		goto C
	}
l:
	hx = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hx + 2
C:
	i = h
	j = e
	k = f
	l = g
	goto b
ar:
	co = 8665276
	cp = 11
	cq = o & 255
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(cq == hh)|0 == 0 {
		goto d5
	}
	cv = co
	a4 = cp
d6:
	if a4 == 0 {
		goto d7
	}
	cw = cv
	cx = a4
d8:
	V = cw
	cy = cx
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if o&255 == hj {
		goto ea
	}
	cz = 1
	cA = cy - cz
	if cA != 0 {
		V = V + cz
		cy = cA
		goto d9
	}
d7:
	cB = 0
eb:
	if cB == 0 {
		goto ec
	}
ed:
	m.StepsLeft = b - 1
	gy = Fn1037(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hm)+16)) = gy
	if gy == -9999999 {
		goto ee
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ho)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aK:
	m.StepsLeft = b - 1
	cn = Fn1047(m, d+-4)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if cn == 0 {
		goto ef
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(T)+196)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+168)) = a1
	hg = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+128)) = hg
	*(*int32)(unsafe.Add(a, uint32(T)+132)) = a1
	i = h
	j = e
	k = f
	l = g
	goto b
ap:
	F = F + 8
	goto ao
ef:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 520, 8572742, l1, n)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
d5:
	U = co
	a2 = cp
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	cr = hi ^ cq*16843009
	cs = -2139062144
	if (16843008-cr|cr)&cs != cs {
		cw = U
		cx = a2
		goto d8
	}
	ct = 4
	cu = U + ct
	a3 = a2 - ct
	if 3 < uint32(a3) {
		U = cu
		a2 = a3
		goto eg
	}
	cv = cu
	a4 = a3
	goto d6
ea:
	cB = V
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 521, 8572707, l1, n)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
d3:
	cE = base.B2i32(uint32(cD) <= 23)
	goto d4
dR:
	W = cF
	a5 = cG
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(W)))
	cI = hz ^ cH*16843009
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		cN = W
		cO = a5
		goto dU
	}
	cK = 4
	cL = W + cK
	a6 = a5 - cK
	if 3 < uint32(a6) {
		W = cL
		a5 = a6
		goto eh
	}
	cM = cL
	a7 = a6
	goto dS
dW:
	cS = X
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 529, 8572405, l1, n)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 522, 8572909, l1, n)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dH:
	Y = cT
	a9 = cU
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	cW = hJ ^ cV*16843009
	cX = -2139062144
	if (16843008-cW|cW)&cX != cX {
		c1 = Y
		c2 = a9
		goto dK
	}
	cY = 4
	cZ = Y + cY
	ba = a9 - cY
	if 3 < uint32(ba) {
		Y = cZ
		a9 = ba
		goto ei
	}
	c0 = cZ
	bb = ba
	goto dI
dM:
	c6 = Z
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 523, 8573267, l1, n)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dG:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 524, 8573304, l1, n)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dv:
	aa = c9
	bc = da
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aa)))
	dc = hT ^ db*16843009
	dd = -2139062144
	if (16843008-dc|dc)&dd != dd {
		dh = aa
		di = bc
		goto dy
	}
	de = 4
	df = aa + de
	bd = bc - de
	if 3 < uint32(bd) {
		aa = df
		bc = bd
		goto ej
	}
	dg = df
	be = bd
	goto dw
dA:
	dm = ab
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 525, 8572991, l1, n)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dF:
	*(*int64)(unsafe.Add(a, uint32(ac))) = O + 2000
	i = h
	j = e
	k = f
	l = g
	goto b
dl:
	ad = dn
	bf = do
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	dq = h1 ^ dp*16843009
	dr = -2139062144
	if (16843008-dq|dq)&dr != dr {
		dv = ad
		dw = bf
		goto do
	}
	ds = 4
	dt = ad + ds
	bg = bf - ds
	if 3 < uint32(bg) {
		ad = dt
		bf = bg
		goto ek
	}
	du = dt
	bh = bg
	goto dm
dq:
	dA = ae
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto dt
du:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 526, 8572954, l1, n)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
db:
	ag = h8
	ah = 13
	goto k
dc:
	af = dC
	bi = dB
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(af)))
	dE = id ^ dD*16843009
	dF = -2139062144
	if (16843008-dE|dE)&dF != dF {
		ag = af
		ah = bi
		goto k
	}
	dG = 4
	dH = af + dG
	bj = bi - dG
	if 3 < uint32(bj) {
		af = dH
		bi = bj
		goto el
	}
	dI = dH
	bk = bj
	goto dd
dg:
	dM = ai
	goto dh
di:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1049(m, dN, 526, 8573027, l1, n)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
c0:
	aj = dO
	bl = dP
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(aj)))
	dR = im ^ dQ*16843009
	dS = -2139062144
	if (16843008-dR|dR)&dS != dS {
		dW = aj
		dX = bl
		goto c3
	}
	dT = 4
	dU = aj + dT
	bm = bl - dT
	if 3 < uint32(bm) {
		aj = dU
		bl = bm
		goto em
	}
	dV = dU
	bn = bm
	goto c1
c5:
	d1 = ak
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 527, 8572832, l1, n)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
da:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 528, 8673572, l1, n)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
cQ:
	al = d3
	bo = d4
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(al)))
	d6 = iu ^ d5*16843009
	d7 = -2139062144
	if (16843008-d6|d6)&d7 != d7 {
		eb = al
		ec = bo
		goto cT
	}
	d8 = 4
	d9 = al + d8
	bp = bo - d8
	if 3 < uint32(bp) {
		al = d9
		bo = bp
		goto en
	}
	ea = d9
	bq = bp
	goto cR
cV:
	eg = am
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 527, 8572832, l1, n)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
cy:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 529, 8572353, l1, n)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kj = *(*int64)(unsafe.Add(a, uint32(ei)+24))
	br = ei
	P = kj
	goto cz
cB:
	an = ek
	bu = el
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = *(*int32)(unsafe.Add(a, uint32(an)))
	en = iD ^ em*16843009
	eo = -2139062144
	if (16843008-en|en)&eo != eo {
		es = an
		et = bu
		goto cE
	}
	ep = 4
	eq = an + ep
	bv = bu - ep
	if 3 < uint32(bv) {
		an = eq
		bu = bv
		goto eo
	}
	er = eq
	bw = bv
	goto cC
cG:
	ex = ao
	goto cH
cI:
	ey = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G + ey
	bs = bs + ey
	goto cA
cJ:
	gI = -12
	goto cK
cL:
	gK = gJ
	goto cM
cN:
	gL = gI
	goto cO
cP:
	if bx == 109 {
		cb = ap
		goto h
	}
	if bx != 77 {
		goto j
	}
	cb = ap
	goto h
cn:
	aq = eA
	bz = eB
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	eD = iJ ^ eC*16843009
	eE = -2139062144
	if (16843008-eD|eD)&eE != eE {
		eI = aq
		eJ = bz
		goto cq
	}
	eF = 4
	eG = aq + eF
	bA = bz - eF
	if 3 < uint32(bA) {
		aq = eG
		bz = bA
		goto ep
	}
	eH = eG
	bB = bA
	goto co
cs:
	eN = ar
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto cv
eq:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eO)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(eO)+32)) = gM
	i = h
	j = e
	k = f
	l = g
	goto b
cw:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iN == 2 {
		goto eq
	}
	goto cx
cc:
	as = eP
	bC = eQ
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(as)))
	eS = iQ ^ eR*16843009
	eT = -2139062144
	if (16843008-eS|eS)&eT != eT {
		eX = as
		eY = bC
		goto cf
	}
	eU = 4
	eV = as + eU
	bD = bC - eU
	if 3 < uint32(bD) {
		as = eV
		bC = bD
		goto er
	}
	eW = eV
	bE = bD
	goto cd
ch:
	e2 = at
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto ck
es:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(e3)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(e3)+40)) = gN
	i = h
	j = e
	k = f
	l = g
	goto b
cl:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iU == 2 {
		goto es
	}
	goto cm
b1:
	au = e4
	bF = e5
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(au)))
	e7 = iX ^ e6*16843009
	e8 = -2139062144
	if (16843008-e7|e7)&e8 != e8 {
		fc = au
		fd = bF
		goto b4
	}
	e9 = 4
	fa = au + e9
	bG = bF - e9
	if 3 < uint32(bG) {
		au = fa
		bF = bG
		goto et
	}
	fb = fa
	bH = bG
	goto b2
b6:
	fh = av
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto b9
eu:
	m.StepsLeft = b - 1
	kU = Fn10526(m, float64(10), base.F64_convert_i32_s(6-fi))
	a = m.M
	b = m.StepsLeft
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(i3)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(kU, base.F64_convert_i64_s(gO)))
	i = h
	j = e
	k = f
	l = g
	goto b
ca:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fi = i1 - n
	if 0 < fi {
		goto eu
	}
	goto cb
bQ:
	aw = fj
	bI = fk
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	fm = i5 ^ fl*16843009
	fn = -2139062144
	if (16843008-fm|fm)&fn != fn {
		fr = aw
		fs = bI
		goto bT
	}
	fo = 4
	fp = aw + fo
	bJ = bI - fo
	if 3 < uint32(bJ) {
		aw = fp
		bI = bJ
		goto ev
	}
	fq = fp
	bK = bJ
	goto bR
bV:
	fw = ax
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto bY
ew:
	m.StepsLeft = b - 1
	kV = Fn10526(m, float64(10), base.F64_convert_i32_s(3-fx))
	a = m.M
	b = m.StepsLeft
	jb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jb)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(kV, base.F64_convert_i64_s(gP)), float64(1000)))
	i = h
	j = e
	k = f
	l = g
	goto b
bZ:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fx = i9 - n
	if 0 < fx {
		goto ew
	}
	goto b0
ex:
	i = h
	j = e
	k = f
	l = g
	goto b
c:
	goto ex
bP:
	if ay != 226 {
		goto c
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jd != 128 {
		goto c
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if je != 175 {
		goto c
	}
	bL = 3
	goto B
bD:
	aA = jg
	aB = 13
	goto i
bE:
	az = fB
	bM = fA
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = *(*int32)(unsafe.Add(a, uint32(az)))
	fD = jl ^ fC*16843009
	fE = -2139062144
	if (16843008-fD|fD)&fE != fE {
		aA = az
		aB = bM
		goto i
	}
	fF = 4
	fG = az + fF
	bN = bM - fF
	if 3 < uint32(bN) {
		az = fG
		bM = bN
		goto ey
	}
	fH = fG
	bO = bN
	goto bF
bI:
	fL = aC
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 519, 8685513, l1, n)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto bL
bN:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bP
	jr = *(*int32)(unsafe.Add(a, uint32(p)+64))
	m.StepsLeft = b - 1
	js = Fn949(m, Q, jr, I+12, bP, bP)
	a = m.M
	b = m.StepsLeft
	kk = *(*int64)(unsafe.Add(a, uint32(p)+176))
	kl = int64(*(*int32)(unsafe.Add(a, uint32(I)+12)))
	m.StepsLeft = b - 1
	Fn952(m, p, kk+kl)
	a = m.M
	b = m.StepsLeft
	goto A
bM:
	m.StepsLeft = b - 1
	Fn952(m, p, base.I64_extend_i32_s(int32(0))+(Q+base.I64_extend_i32_s(H)))
	a = m.M
	b = m.StepsLeft
	goto A
bB:
	J = J + 8
	goto bA
bC:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 534, 8573558, l1, n)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bz:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 534, 8573140, l1, n)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bl:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1970
	goto bm
bn:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
	goto bo
bp:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
	goto bq
br:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	goto bs
bt:
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	goto bu
bv:
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	goto by
bj:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 535, 8581937, l1, n)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bk:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 536, 8572868, l1, n)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	i = fR
	j = e
	k = f
	l = g
	goto b
bc:
	bV = jy
	bW = 19
	goto y
bd:
	aE = fT
	bS = fS
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aE)))
	fV = jB ^ fU*16843009
	fW = -2139062144
	if (16843008-fV|fV)&fW != fW {
		bV = aE
		bW = bS
		goto y
	}
	fX = 4
	fY = aE + fX
	bT = bS - fX
	if 3 < uint32(bT) {
		aE = fY
		bS = bT
		goto ez
	}
	fZ = fY
	bU = bT
	goto be
bh:
	f3 = aF
	goto bi
ba:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 541, 8573069, l1, n)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = -9999999
	goto b
a7:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 542, 8573227, l1, n)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	i = h
	j = e
	k = -9999999
	l = g
	goto b
a8:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 543, 8672054, l1, n)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto a9
a4:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 544, 8573181, l1, n)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	i = h
	j = -9999999
	k = f
	l = g
	goto b
a5:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 545, 8667458, l1, n)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto a6
a3:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 514, 8542909, l1, n)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
D:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(bZ)+68)) = f8
	*(*int64)(unsafe.Add(a, uint32(bZ)+212)) = 4294967297
	m.StepsLeft = b - 1
	jV = Fn10580(m, n+1, f8, 10)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f9)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(f9)+56)) = jV * f7
	i = h
	j = e
	k = f
	l = g
	goto b
eA:
	f7 = -60
	goto D
a1:
	aG = n + 1
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if uint32((jT-48)&255) < 10 {
		aG = aG + 1
		goto eB
	}
	switch aY - 43 {
	case 0:
		f7 = 60
		goto D
	default:
		goto a2
	case 2:
		goto eA
	}
aU:
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 537, 8520533, l1, n)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto aV
I:
	m.StepsLeft = b - 1
	Fn1052(m, d+-52, 282, 8609880, l1, q)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto J
P:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kw = *(*int64)(unsafe.Add(a, uint32(s)))
	if kw == -9999999 {
		goto eC
	}
eD:
	kx = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if kx == -9999999 {
		goto eE
	}
eF:
	ky = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if ky == -9999999 {
		goto eG
	}
eH:
	kz = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if kz == -9999999 {
		goto eI
	}
eJ:
	kA = *(*int64)(unsafe.Add(a, uint32(s)+32))
	if kA == -9999999 {
		goto eK
	}
eL:
	kB = *(*int64)(unsafe.Add(a, uint32(s)+40))
	if kB == -9999999 {
		goto eM
	}
eN:
	kC = *(*int64)(unsafe.Add(a, uint32(s)+48))
	if kC == -9999999 {
		goto eO
	}
eP:
	aH = 0
	goto g
O:
	gf = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = gf
	gR = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gR
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gR
	*(*int64)(unsafe.Add(a, uint32(u))) = 1970
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = aM
	aH = gf
	goto g
N:
	K = K + 8
	goto M
eC:
	*(*int64)(unsafe.Add(a, uint32(s))) = 1970
	goto eD
eE:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
	goto eF
eG:
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 1
	goto eH
eI:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	goto eJ
eK:
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 0
	goto eL
eM:
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	goto eN
eO:
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = 0
	goto eP
R:
	kE = *(*int64)(unsafe.Add(a, uint32(w)+32))
	if kE != -9999999 {
		goto E
	}
	kF = *(*int64)(unsafe.Add(a, uint32(w)+40))
	if kF != -9999999 {
		goto E
	}
	kG = *(*int64)(unsafe.Add(a, uint32(w)+48))
	if kG == -9999999 {
		b2 = w
		goto r
	}
E:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = j3
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(aI)+32)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aJ = j4
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(aJ)+40)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = j5
	goto W
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gZ = *(*int64)(unsafe.Add(a, uint32(b9)+24))
	if gZ == -9999999 {
		goto d
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b9)+32))
	if g0 == -9999999 {
		goto d
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b9)+40))
	if g1 == -9999999 {
		goto d
	}
	g2 = 60
	if base.B2i32(uint64(gZ) < 24)&base.B2i32(uint64(g0) < uint64(g2))&base.B2i32(uint64(g1) < uint64(g2)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1052(m, d+-52, 258, 8575898, l1, q)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
d:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g3 = *(*int64)(unsafe.Add(a, uint32(ca)))
	if g3 == -9999999 {
		goto e
	}
	cg = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	if cg == -9999999 {
		goto e
	}
	ch = *(*int64)(unsafe.Add(a, uint32(ca)+16))
	if ch == -9999999 {
		goto e
	}
	if base.B2i32(uint64(cg-13) < 18446744073709551604)|base.B2i32(ch <= 0) != 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	kT = Fn961(m, g3, cg)
	a = m.M
	b = m.StepsLeft
	gm = base.B2i32(ch <= kT)
eR:
	if gm != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1052(m, d+-52, 259, 8575870, l1, q)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
e:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto eS
	}
	m.StepsLeft = b - 1
	Fn982(m, gn)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
eT:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.G0 = c - -64
	goto Q
s:
	gl = -9999999
	if base.B2i32(f == gl)&base.B2i32(e == gl) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1052(m, d+-52, 259, 8575870, l1, q)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto m
X:
	b3 = -9999999
	if base.B2i32(base.B2i32(f != b3)|base.B2i32(g != b3) == 0)&base.B2i32(e == b3) != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1049(m, d+-52, 549, 8577464, l1, q)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto Y
aa:
	gg = 1
	goto ab
ac:
	gh = 1
	goto ad
ae:
	gU = cc - gS
	goto af
ah:
	b5 = gj
	D = aN
	aP = aO
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5&1 != 0 {
		goto eV
	}
	cd = 365
eW:
	if cd < aP {
		goto eX
	}
	if b5&1 != 0 {
		goto eY
	}
	gk = 9192708
eZ:
	b6 = gk
	ce = 1
	aQ = aP
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(B+8))) = ce
	gW = int64(*(*int32)(unsafe.Add(a, uint32(b6))))
	if gW < aQ {
		goto e1
	}
	*(*int64)(unsafe.Add(a, uint32(B+16))) = aQ
	goto m
n:
	b5 = b7
	D = D + 1
	aP = aP - cd
	goto eU
eV:
	cd = 366
	goto eW
eX:
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	if base.B2i32(D&3 == 0) == 0 {
		goto e2
	}
	kQ = base.I64_rem_s(D, int64(100))
	if base.B2i32(kQ == 0) == 0 {
		goto e3
	}
	kR = base.I64_rem_s(D, int64(400))
	b7 = base.B2i32(kR == 0)
	goto n
e2:
	b7 = 0
	goto n
e3:
	b7 = 1
	goto n
eY:
	gk = 9192644
	goto eZ
e1:
	b6 = b6 + 4
	ce = ce + 1
	aQ = aQ - gW
	goto e0
ai:
	b8 = 0
	cf = 365
	goto v
aj:
	b8 = 1
	cf = 366
	goto v
ak:
	gY = 366
	goto al
eQ:
	gm = 0
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn
	goto eT
}
func Fn1268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, u, g, v, h, w, i, x, c, d, e, y, q, j, k, l int32
	var n, z, A, r, s, o, t, B, C, f int32
	p = 0
	u = m.G0
	g = u - 16
	m.G0 = g
	if l0 != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[11]))
	if h != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(b, _consts[12]))
	if i == 0 {
		f = p
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if x == 0 {
		f = p
		goto a
	}
	c = i
b:
	m.StepsLeft = a - 1
	d = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	e = -396
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto i
	}
	t = 0
	if l1 != 0 {
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8666607, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	f = t
a:
	m.G0 = g + 16
	m.StepsLeft = a
	return f
d:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if v != 0 {
		c = l0
		goto b
	}
	goto e
f:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if w != 0 {
		c = h
		goto b
	}
	goto g
k:
	C = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[13])))
	f = C
	goto a
i:
	y = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[14])))
	if y == d {
		goto l
	}
m:
	e = e + 12
	goto h
l:
	q = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[15])))
	if c == q {
		goto n
	}
	j = c
	k = q
	l = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto p
	}
	n = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[16]))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[16]))))
	if r == s {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = r - s
c:
	if o == 0 {
		goto k
	}
	goto m
n:
	o = 0
	goto c
p:
	o = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
j:
	m.StepsLeft = a
	return 0
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dK, e, J, C, dL, bR, dM, bS, a1, dN, a2, aB, a3, a4, S int32
	var dO, a5, aC, ae, dP, dQ, bT, bU, af, bV, a6, ag, bW, bX, bY, aD int32
	var i, K, j, x, a7, c, k, t, T, aE, ah, bZ, a8, b0, aF, b1 int32
	var b2, a9, dR, aG, b3, b4, ai, b5, b6, b7, dS, aj, b8, b9, ca, ba int32
	var cb, bb, bc, cc, bd, cd, be, ak, ce, al, cf, bf, aH, cg, ch, bg int32
	var ci, am, cj, ck, bh, aI, cl, cm, L, U, bi, bj, cn, aJ, co, dT int32
	var bk, cp, cq, cr, dU, l, n, u, bl, cs, ct, cu, r, dV, dW, V int32
	var dX, cv, dY, W, dZ, aK, cw, cx, cy, cz, d0, d1, cA, d2, cB, d3 int32
	var g, s, d4, an, ao, ap, d5, cC, N, d6, d7, aq, d8, d9, ea, y int32
	var bm, d, o, v, X, aL, ar, cD, bn, cE, aM, cF, cG, bo, eb, aN int32
	var cH, cI, as, cJ, cK, cL, ec, at, cM, cN, cO, bp, cP, bq, br, cQ int32
	var bs, cR, bt, au, cS, av, cT, bu, aO, cU, cV, bv, cW, aw, cX, cY int32
	var bw, aP, cZ, c0, O, Y, bx, by, c1, aQ, c2, ed, bz, c3, c4, c5 int32
	var ee, p, q, w, bA, c6, c7, c8, bB, ef, bC, eg, aR, bD, eh, ei int32
	var ej, c9, ek, el, z, bE, em, en, f, da, aS, db, dc, dd, Z, bF int32
	var eo, A, aT, de, ep, df, B, bG, ax, D, dg, eq, er, es, et, eu int32
	var ev, ew, ex, F, dh, aa, ey, di, bH, ez, dj, bI, eA, dk, bJ, eB int32
	var dl, bK, eC, dm, bL, eD, dn, do, eE, dp, eF, eG, eH, eI, ab, dq int32
	var eJ, eK, eL, eM, dr, eN, eO, eP, G, aU, eQ, eR, ay, eS, ds, eT int32
	var az, eU, aV, dt, du, dv, dw, eV, eW, aW, bM, bN, eX, dx, eY, dy int32
	var eZ, e0, dz, dA, e1, e2, dB, e3, e4, dC, e5, e6, aA, aX, aY, bO int32
	var e7, dD, bP, dE, e8, H, e9, fa, h, aZ, dF, dG, dH, ac, a0, dI int32
	var dJ, ad, I, fb, P, Q, R, fc, fd, bQ int32
	E = 0
	dK = m.G0
	e = dK - 32
	m.G0 = e
	J = l3 & 48
	m.StepsLeft = b - 1
	C = Fn1268(m, l4, l6)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto g
	}
	if l2 == 0 {
		goto v
	}
	if l6|base.B2i32(uint32(C) < 9) == 0 {
		goto ai
	}
	if J == 16 {
		goto v
	}
	if uint32(C) < 9 {
		goto aj
	}
v:
	if J != 0 {
		goto ak
	}
	bS = 9377616
al:
	a2 = base.B2i32(uint32(C) < 2)
	aB = 1
	a3 = bS
	a4 = E
	S = 0
C:
	if l5 == 0 {
		goto am
	}
	a5 = E
an:
	if 64 <= uint32(l1) {
		goto ao
	}
	aC = 128
ap:
	m.StepsLeft = b - 1
	ae = Fn4990(m, aC&-8+24)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto g
	}
	if ae == 0 {
		goto aq
	}
	if C != 0 {
		goto ar
	}
	bT = 3
as:
	bU = l3 & 136
	if bU != 0 {
		goto at
	}
	af = 0
au:
	if C != 0 {
		goto av
	}
	bV = 8388622
aw:
	if bU != 0 {
		goto ax
	}
	a6 = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aC
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag
	bW = 1
	bX = 4
	bY = l3 & 128
	aD = ag
	i = ae
	K = aC
	j = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(l1) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j)+16)) = uint8(d3)
	bQ = i
D:
	m.G0 = e + 32
	m.StepsLeft = b
	return bQ
g:
	m.StepsLeft = b
	return 0
aj:
	if J == 48 {
		goto aB
	}
	a1 = 9315536
aC:
	if uint32(C) < 2 {
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[17])))
	a2 = E
	aB = E
	a3 = E
	a4 = a1
	S = dN
	goto C
ai:
	bR = 0
	m.StepsLeft = b - 1
	Fn10345(m, bR, 8, 8440326, bR)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto g
	}
	goto v
ak:
	bS = 9312368
	goto al
aB:
	a1 = 9315408
	goto aC
aD:
	a2 = 1
	aB = E
	a3 = E
	a4 = a1
	S = 0
	goto C
am:
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l3&48)>>2))+uint32(_consts[18])))
	a5 = dO
	goto an
aE:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8451212
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8687971, e)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if l1 < 0 {
		goto aE
	}
	aC = l1 << 1
	goto ap
aq:
	dQ = *(*int32)(unsafe.Add(a, _consts[19]))
	bQ = dQ
	goto D
ar:
	bT = 8
	goto as
at:
	af = bT
	goto au
av:
	bV = 8664664
	goto aw
ax:
	a6 = bV
	goto ay
m:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = fc
	i = P
	K = Q
	j = R
	goto az
n:
	if 2 <= uint32(I) {
		goto aF
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(g+j)+16)) = uint8(fb)
	P = g
	Q = s
	R = j + 1
	goto m
w:
	if bY == 0 {
		ad = ap
		I = ao
		goto n
	}
	if a2 != 0 {
		h = H
		goto x
	}
	if S != 0 {
		goto aG
	}
	if 125 < uint32(H) {
		ad = ap
		I = ao
		goto n
	}
	h = H
x:
	aZ = 1
	switch base.I32_rotl(J, int32(28)) {
	case 0:
		goto aH
	case 1, 2:
		goto aI
	case 3:
		goto aJ
	default:
		ac = aZ
	}
o:
	a0 = ac
E:
	if a0 != 0 {
		goto aK
	}
	dI = af
aL:
	if a0 != 0 {
		goto aM
	}
	dJ = a6
aN:
	ad = dJ
	I = dI
	goto n
s:
	if aA == 0 {
		H = aX
		goto w
	}
	bO = g + 16
	e7 = 38
	*(*uint8)(unsafe.Add(a, uint32(bO+j))) = uint8(e7)
	dD = j + 1
	bP = aY & 65535
	if bP != 0 {
		goto aO
	}
aP:
	dE = dD + bP
	e8 = 59
	*(*uint8)(unsafe.Add(a, uint32(bO+dE))) = uint8(e8)
	P = g
	Q = s
	R = dE + 1
	goto m
h:
	dC = g + j
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(dC)+20)) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(dC)+16)) = e6
	P = g
	Q = s
	R = j + 5
	goto m
y:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(dB)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(dB)+8)))
	aA = e3
	aX = N
	aY = e4
	goto s
t:
	e2 = *(*int32)(unsafe.Add(a, _consts[19]))
	bQ = e2
	goto D
F:
	m.StepsLeft = b - 1
	Fn4930(m, dA)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto g
	}
	goto t
z:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d4 == -1 {
		goto aQ
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if r != 38 {
		goto aR
	}
	if l5 != 0 {
		goto h
	}
	z = l0 + an
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bE == 35 {
		goto aS
	}
	A = 0
	aT = bE
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 255
	if base.B2i32(25 < uint32((aT&-33-65)&de))&base.B2i32(10 <= uint32((aT-48)&de)) == 0 {
		goto aU
	}
	if base.B2i32(A == 0)|base.B2i32(aT&255 != 59) != 0 {
		goto h
	}
	df = 0
	B = 5381
	bG = df
	ax = df
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = z + bG
	dg = A + ax
	if 8 <= uint32(dg) {
		goto aW
	}
	aa = z - ax
	switch dg - 1 {
	case 0:
		goto aX
	case 1:
		dm = B
		bL = aa
		goto G
	case 2:
		goto aY
	case 3:
		dk = B
		bJ = aa
		goto H
	case 4:
		goto aZ
	case 5:
		di = B
		bH = aa
		goto I
	case 6:
		goto a0
	default:
		dp = B
	}
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(a5)))
	eH = base.I32_rem_u_s(dp|-2147483648, eG)
	eI = *(*int32)(unsafe.Add(a, uint32(eF+eH<<2)))
	ab = eI
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dq == 0 {
		goto a3
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ab+4))))
	if A != eJ {
		goto J
	}
	m.StepsLeft = b - 1
	eK = Fn10583(m, z, dq, A)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = eM
	dr = 0
a4:
	if dr != -1 {
		G = A
		goto K
	}
	if base.B2i32(bE != 97)|base.B2i32(J != 32)|base.B2i32(A != 4) != 0 {
		goto h
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if eN != 112 {
		goto h
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if eO != 111 {
		goto h
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if eP != 115 {
		goto h
	}
	G = A
K:
	if uint32(G+2) <= uint32(s-j) {
		aW = g
		bM = s
		goto L
	}
	aU = G + 128
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eQ&64 != 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if eR != 1 {
		goto M
	}
	m.StepsLeft = b - 1
	ay = Fn4983(m, g, s, 1, aU&-8+24)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	ds = aU + s
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ds
	eT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = eT & -513
	aW = ay
	bM = ds
L:
	bN = aW + 16
	eX = 38
	*(*uint8)(unsafe.Add(a, uint32(bN+j))) = uint8(eX)
	dx = j + 1
	if G != 0 {
		goto a5
	}
a6:
	dy = G + dx
	eZ = 59
	*(*uint8)(unsafe.Add(a, uint32(bN+dy))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G + e0 + dz
	P = aW
	Q = bM
	R = dy + dz
	goto m
N:
	g = W
	s = aK
	goto z
aA:
	x = e + 24
	a7 = e + 20
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	if l1 == c {
		goto a7
	}
	k = l1 - c
	switch C {
	case 0:
		goto a8
	default:
	case 9:
		goto a9
	case 10:
		goto ba
	case 11:
		goto bb
	case 12:
		goto bc
	case 13:
		goto bd
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	l = c + 1
	n = dU
a:
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	r = n
O:
	if uint32(j) <= uint32(K-40) {
		g = i
		s = K
		goto z
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if dV&64 != 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if dW != 1 {
		goto P
	}
	m.StepsLeft = b - 1
	V = Fn4995(m, i, K, 1, 152)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto g
	}
	if V == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	cv = K + 128
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cv
	dY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dY & -513
	g = V
	s = cv
	goto z
i:
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	r = 0
	goto O
a7:
	*(*int32)(unsafe.Add(a, uint32(x))) = l1 + 1
	goto i
R:
	cs = 2
	if bl != 255 {
		goto be
	}
	ct = cs
bf:
	if bl == 160 {
		goto bg
	}
	cu = ct
bh:
	*(*int32)(unsafe.Add(a, uint32(x))) = cu + c
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 4
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 3
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 2
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 1
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	r = 0
	goto O
bi:
	if aH == 255 {
		goto T
	}
	u = bf
	goto c
bj:
	if al != 255 {
		l = bg
		n = al
		goto a
	}
	u = bg
	goto c
bd:
	L = l0 + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((U+95)&255) <= 93 {
		goto bk
	}
	switch U - 142 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	if base.B2i32(U == 160)|base.B2i32(U == 255) != 0 {
		goto d
	}
	l = c + 1
	n = U
	goto a
bc:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	cj = 255
	if base.B2i32(31 <= uint32((am+127)&cj))&base.B2i32(28 < uint32((am+32)&cj)) == 0 {
		goto bn
	}
	cl = c + 1
	cm = base.I32_extend8_s(am)
	if base.B2i32(0 <= cm)|base.B2i32(uint32((cm+95)&255) < 63) != 0 {
		l = cl
		n = am
		goto a
	}
	u = cl
	goto c
ba:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((al+95)&255) <= 93 {
		goto bo
	}
	ch = 1
	bg = c + ch
	ci = al - 142
	if base.B2i32(18 < uint32(ci))|base.B2i32(ch<<(uint(ci)%32)&262147 == 0) != 0 {
		goto bj
	}
	u = bg
	goto c
bb:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((bd+127)&255) <= 125 {
		goto bp
	}
	l = c + 1
	n = bd
	goto a
a9:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((ba+127)&255) <= 125 {
		goto bq
	}
	l = c + 1
	n = ba
	goto a
a8:
	t = l0 + c
	T = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aE = T & 255
	if 0 <= T {
		goto br
	}
	if uint32(T) <= 4294967233 {
		goto d
	}
	if uint32(T) <= 4294967263 {
		goto bs
	}
	if uint32(T) <= 4294967279 {
		goto bt
	}
	if uint32(T) <= 4294967284 {
		goto bu
	}
	goto d
br:
	l = c + 1
	n = aE
	goto a
bs:
	if uint32(k) <= 1 {
		goto d
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -64 <= ah {
		goto bv
	}
	b0 = aE << 6 & 1984
	if uint32(b0) <= 127 {
		goto j
	}
	l = c + 2
	n = b0 | ah&63
	goto a
bv:
	if 0 <= ah {
		a8 = 1
		goto U
	}
	if uint32(ah) < 4294967234 {
		a8 = 2
		goto U
	}
	if uint32(ah) < 4294967285 {
		goto bw
	}
	bZ = 2
bx:
	a8 = bZ
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = a8 + c
	goto i
bw:
	bZ = 1
	goto bx
bt:
	if 3 <= uint32(k) {
		goto by
	}
	if k != 2 {
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aG = dR
V:
	if base.B2i32(uint32((aG+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aG)) != 0 {
		goto d
	}
	if uint32(k) < 3 {
		goto j
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(0 <= b3)|base.B2i32(uint32((b3+62)&255) <= 50) != 0 {
		goto j
	}
	goto p
bz:
	b4 = c + 3
	if base.B2i32(uint32(a9) < 55296)|base.B2i32(57343 < uint32(b2)) != 0 {
		l = b4
		n = a9 | b1&63
		goto a
	}
	u = b4
	goto c
by:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -65 < aF {
		aG = aF
		goto V
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if -64 <= b1 {
		aG = aF
		goto V
	}
	b2 = aE << 12 & 61440
	a9 = b2 | aF&63<<6
	if 2047 < uint32(a9) {
		goto bz
	}
	goto p
bu:
	if 4 <= uint32(k) {
		goto bA
	}
	if uint32(k) < 2 {
		goto d
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aj = dS
A:
	if base.B2i32(uint32((aj+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aj)) != 0 {
		goto d
	}
	if k == 2 {
		goto j
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(0 <= b8)|base.B2i32(uint32((b8+62)&255) <= 50) != 0 {
		goto j
	}
	if uint32(k) < 4 {
		goto p
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	if base.B2i32(0 <= b9)|base.B2i32(uint32((b9+62)&255) <= 50) != 0 {
		goto p
	}
	goto S
bB:
	ca = 63
	l = c + 4
	n = b6&ca | b5&ca<<6 | b7
	goto a
bA:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -65 < ai {
		aj = ai
		goto A
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if -65 < b5 {
		aj = ai
		goto A
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	if -64 <= b6 {
		aj = ai
		goto A
	}
	b7 = aE<<18&1835008 | ai&63<<12
	if 4293918719 < uint32(b7-1114112) {
		goto bB
	}
	goto S
bq:
	cb = 1
	bb = c + cb
	if uint32(k) <= uint32(cb) {
		u = bb
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+l0))))
	cc = 255
	if base.B2i32(63 <= uint32((bc+-64)&cc))&base.B2i32(93 < uint32((bc+95)&cc)) != 0 {
		u = bb
		goto c
	}
	l = c + 2
	n = ba<<8 | bc
	goto a
bp:
	cd = 1
	be = c + cd
	if uint32(k) <= uint32(cd) {
		u = be
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(be+l0))))
	ce = 255
	if base.B2i32(63 <= uint32((ak+-64)&ce))&base.B2i32(93 < uint32((ak+95)&ce)) == 0 {
		goto bC
	}
	if base.B2i32(ak == 128)|base.B2i32(ak == 255) == 0 {
		u = be
		goto c
	}
	goto j
bC:
	l = c + 2
	n = bd<<8 | ak
	goto a
bo:
	cf = 1
	bf = c + cf
	if uint32(k) <= uint32(cf) {
		u = bf
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bf+l0))))
	if uint32((aH+95)&255) <= 93 {
		goto bD
	}
	cg = aH - 142
	if base.B2i32(18 < uint32(cg))|base.B2i32(int32(1)<<(uint(cg)%32)&262147 == 0) != 0 {
		goto bi
	}
	goto T
bD:
	l = c + 2
	n = al<<8 | aH
	goto a
bn:
	ck = 1
	bh = c + ck
	if uint32(k) <= uint32(ck) {
		u = bh
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bh+l0))))
	if base.B2i32(aI == 127)|base.B2i32(188 < uint32((aI+-64)&255)) == 0 {
		goto bE
	}
	if uint32(aI) <= 252 {
		u = bh
		goto c
	}
	goto j
bE:
	l = c + 2
	n = am<<8 | aI
	goto a
bk:
	if uint32(k) <= 1 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if 94 <= uint32((bi+95)&255) {
		bl = bi
		goto R
	}
	l = c + 2
	n = U<<8 | bi
	goto a
bm:
	if 3 <= uint32(k) {
		goto bF
	}
	if k != 2 {
		goto d
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	bk = dT
W:
	cp = 255
	cq = bk & cp
	if base.B2i32(cq == 160)|base.B2i32(cq == cp) == 0 {
		goto d
	}
	if 3 <= uint32(k) {
		goto bG
	}
bH:
	goto j
bl:
	if uint32(k) <= 1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if 63 <= uint32((bj+95)&255) {
		bl = bj
		goto R
	}
	l = c + 2
	n = bj | 36352
	goto a
bF:
	cn = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+cn))))
	if uint32((aJ+cn)&255) < 162 {
		bk = aJ
		goto W
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if uint32((co+1)&255) < 162 {
		bk = aJ
		goto W
	}
	l = c + 3
	n = aJ<<8 | co | 9371648
	goto a
bG:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if base.B2i32(cr == 160)|base.B2i32(cr == 255) != 0 {
		goto p
	}
	goto bH
be:
	ct = 1
	goto bf
bg:
	cu = cs
	goto bh
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cA&64 != 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto t
	}
	if cA&128 == 0 {
		dA = i
		goto F
	}
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto t
P:
	m.StepsLeft = b - 1
	W = Fn4992(m, K, 1, 152)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto g
	}
	if W == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	aK = K + 128
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aK
	cw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aK) < uint32(cw) {
		goto bI
	}
	cx = cw
bJ:
	cy = cx + 1
	if cy != 0 {
		goto bK
	}
bL:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if d0&64 != 0 {
		goto N
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d1 - 1
	goto N
bI:
	cx = aK
	goto bJ
bK:
	cz = 16
	base.MemoryCopy(m, W+cz, i+cz, cy)
	goto bL
aQ:
	if l3&bX != 0 {
		P = g
		Q = s
		R = j
		goto m
	}
	if l3&8 == 0 {
		dA = g
		goto F
	}
	if af != 0 {
		goto bM
	}
bN:
	P = g
	Q = s
	R = j + af
	goto m
bM:
	base.MemoryCopy(m, g+j+16, a6, af)
	goto bN
aR:
	ao = an - aD
	ap = l0 + aD
	if base.B2i32(l3&bW == ag)&base.B2i32(r == 39)|base.B2i32(l3&2 == ag)&base.B2i32(r == 34) != 0 {
		ad = ap
		I = ao
		goto n
	}
	if aB == 0 {
		goto bO
	}
	if 63 < uint32(r) {
		H = r
		goto w
	}
	c9 = a3 + r*12
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c9)+8)))
	el = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aA = el
	aX = r
	aY = ek
	goto s
bO:
	if S != 0 {
		goto bP
	}
	if 122879 < uint32(r) {
		H = r
		goto w
	}
	N = r
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(a4+int32(uint32(N)>>10)&16380)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+int32(uint32(N)>>4)&252)))
	aq = d7 + N&63*12
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d8 == 0 {
		goto bR
	}
	if uint32(l1) <= uint32(an) {
		goto y
	}
	y = e + 24
	bm = e + 28
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	if l1 == d {
		goto bS
	}
	o = l1 - d
	switch C {
	case 0:
		goto bT
	default:
	case 9:
		goto bU
	case 10:
		goto bV
	case 11:
		goto bW
	case 12:
		goto bX
	case 13:
		goto bY
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	p = d + 1
	q = ee
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	bB = q
X:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ef == -1 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aR = bC
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = aR + 12
	if uint32(bC+eg*12) < uint32(bD) {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	if eh != bB {
		aR = bD
		goto bZ
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aR+20))))
	ej = *(*int32)(unsafe.Add(a, uint32(bD)))
	aA = ej
	aX = N
	aY = ei
	goto s
bP:
	d5 = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(r)>>4)&12)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d5+r&63<<1))))
	if cC != 65535 {
		N = cC
		goto bQ
	}
	ad = ap
	I = ao
	goto n
bR:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+8)))
	ea = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aA = ea
	aX = N
	aY = d9
	goto s
k:
	*(*int32)(unsafe.Add(a, uint32(bm))) = -1
	bB = 0
	goto X
bS:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1 + 1
	goto k
Y:
	c6 = 2
	if bA != 255 {
		goto b0
	}
	c7 = c6
b1:
	if bA == 160 {
		goto b2
	}
	c8 = c7
b3:
	*(*int32)(unsafe.Add(a, uint32(y))) = c8 + d
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 4
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 3
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 2
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 1
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(bm))) = -1
	bB = 0
	goto X
b4:
	if aO == 255 {
		goto aa
	}
	w = bu
	goto e
b5:
	if av != 255 {
		p = bv
		q = av
		goto b
	}
	w = bv
	goto e
bY:
	O = l0 + d
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((Y+95)&255) <= 93 {
		goto b6
	}
	switch Y - 142 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	if base.B2i32(Y == 160)|base.B2i32(Y == 255) != 0 {
		goto f
	}
	p = d + 1
	q = Y
	goto b
bX:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	cX = 255
	if base.B2i32(31 <= uint32((aw+127)&cX))&base.B2i32(28 < uint32((aw+32)&cX)) == 0 {
		goto b9
	}
	cZ = d + 1
	c0 = base.I32_extend8_s(aw)
	if base.B2i32(0 <= c0)|base.B2i32(uint32((c0+95)&255) < 63) != 0 {
		p = cZ
		q = aw
		goto b
	}
	w = cZ
	goto e
bV:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((av+95)&255) <= 93 {
		goto ca
	}
	cV = 1
	bv = d + cV
	cW = av - 142
	if base.B2i32(18 < uint32(cW))|base.B2i32(cV<<(uint(cW)%32)&262147 == 0) != 0 {
		goto b5
	}
	w = bv
	goto e
bW:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bs+127)&255) <= 125 {
		goto cb
	}
	p = d + 1
	q = bs
	goto b
bU:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bp+127)&255) <= 125 {
		goto cc
	}
	p = d + 1
	q = bp
	goto b
bT:
	v = l0 + d
	X = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aL = X & 255
	if 0 <= X {
		goto cd
	}
	if uint32(X) <= 4294967233 {
		goto f
	}
	if uint32(X) <= 4294967263 {
		goto ce
	}
	if uint32(X) <= 4294967279 {
		goto cf
	}
	if uint32(X) <= 4294967284 {
		goto cg
	}
	goto f
cd:
	p = d + 1
	q = aL
	goto b
ce:
	if uint32(o) <= 1 {
		goto f
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -64 <= ar {
		goto ch
	}
	cE = aL << 6 & 1984
	if uint32(cE) <= 127 {
		goto l
	}
	p = d + 2
	q = cE | ar&63
	goto b
ch:
	if 0 <= ar {
		bn = 1
		goto ab
	}
	if uint32(ar) < 4294967234 {
		bn = 2
		goto ab
	}
	if uint32(ar) < 4294967285 {
		goto ci
	}
	cD = 2
cj:
	bn = cD
ab:
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + d
	goto k
ci:
	cD = 1
	goto cj
cf:
	if 3 <= uint32(o) {
		goto ck
	}
	if o != 2 {
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	aN = eb
ac:
	if base.B2i32(uint32((aN+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aN)) != 0 {
		goto f
	}
	if uint32(o) < 3 {
		goto l
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if base.B2i32(0 <= cH)|base.B2i32(uint32((cH+62)&255) <= 50) != 0 {
		goto l
	}
	goto q
cl:
	cI = d + 3
	if base.B2i32(uint32(bo) < 55296)|base.B2i32(57343 < uint32(cG)) != 0 {
		p = cI
		q = bo | cF&63
		goto b
	}
	w = cI
	goto e
ck:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -65 < aM {
		aN = aM
		goto ac
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if -64 <= cF {
		aN = aM
		goto ac
	}
	cG = aL << 12 & 61440
	bo = cG | aM&63<<6
	if 2047 < uint32(bo) {
		goto cl
	}
	goto q
cg:
	if 4 <= uint32(o) {
		goto cm
	}
	if uint32(o) < 2 {
		goto f
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	at = ec
B:
	if base.B2i32(uint32((at+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(at)) != 0 {
		goto f
	}
	if o == 2 {
		goto l
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if base.B2i32(0 <= cM)|base.B2i32(uint32((cM+62)&255) <= 50) != 0 {
		goto l
	}
	if uint32(o) < 4 {
		goto q
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if base.B2i32(0 <= cN)|base.B2i32(uint32((cN+62)&255) <= 50) != 0 {
		goto q
	}
	goto Z
cn:
	cO = 63
	p = d + 4
	q = cK&cO | cJ&cO<<6 | cL
	goto b
cm:
	as = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -65 < as {
		at = as
		goto B
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if -65 < cJ {
		at = as
		goto B
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if -64 <= cK {
		at = as
		goto B
	}
	cL = aL<<18&1835008 | as&63<<12
	if 4293918719 < uint32(cL-1114112) {
		goto cn
	}
	goto Z
cc:
	cP = 1
	bq = d + cP
	if uint32(o) <= uint32(cP) {
		w = bq
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+l0))))
	cQ = 255
	if base.B2i32(63 <= uint32((br+-64)&cQ))&base.B2i32(93 < uint32((br+95)&cQ)) != 0 {
		w = bq
		goto e
	}
	p = d + 2
	q = bp<<8 | br
	goto b
cb:
	cR = 1
	bt = d + cR
	if uint32(o) <= uint32(cR) {
		w = bt
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bt+l0))))
	cS = 255
	if base.B2i32(63 <= uint32((au+-64)&cS))&base.B2i32(93 < uint32((au+95)&cS)) == 0 {
		goto co
	}
	if base.B2i32(au == 128)|base.B2i32(au == 255) == 0 {
		w = bt
		goto e
	}
	goto l
co:
	p = d + 2
	q = bs<<8 | au
	goto b
ca:
	cT = 1
	bu = d + cT
	if uint32(o) <= uint32(cT) {
		w = bu
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bu+l0))))
	if uint32((aO+95)&255) <= 93 {
		goto cp
	}
	cU = aO - 142
	if base.B2i32(18 < uint32(cU))|base.B2i32(int32(1)<<(uint(cU)%32)&262147 == 0) != 0 {
		goto b4
	}
	goto aa
cp:
	p = d + 2
	q = av<<8 | aO
	goto b
b9:
	cY = 1
	bw = d + cY
	if uint32(o) <= uint32(cY) {
		w = bw
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bw+l0))))
	if base.B2i32(aP == 127)|base.B2i32(188 < uint32((aP+-64)&255)) == 0 {
		goto cq
	}
	if uint32(aP) <= 252 {
		w = bw
		goto e
	}
	goto l
cq:
	p = d + 2
	q = aw<<8 | aP
	goto b
b6:
	if uint32(o) <= 1 {
		goto f
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if 94 <= uint32((bx+95)&255) {
		bA = bx
		goto Y
	}
	p = d + 2
	q = Y<<8 | bx
	goto b
b8:
	if 3 <= uint32(o) {
		goto cr
	}
	if o != 2 {
		goto f
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	bz = ed
ad:
	c3 = 255
	c4 = bz & c3
	if base.B2i32(c4 == 160)|base.B2i32(c4 == c3) == 0 {
		goto f
	}
	if 3 <= uint32(o) {
		goto cs
	}
ct:
	goto l
b7:
	if uint32(o) <= 1 {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if 63 <= uint32((by+95)&255) {
		bA = by
		goto Y
	}
	p = d + 2
	q = by | 36352
	goto b
cr:
	c1 = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+c1))))
	if uint32((aQ+c1)&255) < 162 {
		bz = aQ
		goto ad
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if uint32((c2+1)&255) < 162 {
		bz = aQ
		goto ad
	}
	p = d + 3
	q = aQ<<8 | c2 | 9371648
	goto b
cs:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if base.B2i32(c5 == 160)|base.B2i32(c5 == 255) != 0 {
		goto q
	}
	goto ct
b0:
	c7 = 1
	goto b1
b2:
	c8 = c6
	goto b3
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z + 1
	m.StepsLeft = b - 1
	em = Fn1270(m, e+16, e+28)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto g
	}
	if em == -1 {
		goto h
	}
	if bY == 0 {
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	switch int32(uint32(J)>>(uint(bX)%32)) - 1 {
	case 0, 1:
		goto cu
	case 2:
		goto cv
	default:
	}
	if 1114112 <= uint32(f) {
		goto h
	}
u:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = eo - z
	goto K
cu:
	aS = 1
	switch base.I32_rotl(J, int32(28)) {
	case 0:
		goto cw
	case 1, 2:
		goto cx
	case 3:
		goto cy
	default:
		Z = aS
	}
r:
	bF = Z
ae:
	if bF == 0 {
		goto h
	}
	goto u
cv:
	if base.B2i32(f != 11)&base.B2i32(uint32(f-9) < 4)|base.B2i32(uint32(f-32) < 95) != 0 {
		goto u
	}
	da = 65534
	if base.B2i32(f&da == da)|base.B2i32(uint32(f-1114112) < 4293853344)|base.B2i32(uint32(f-64976) < 32) != 0 {
		goto h
	}
	goto u
cx:
	if int32(1)<<(uint(f)%32)&9728 != 0 {
		goto cz
	}
	dd = 0
cA:
	if base.B2i32(uint32(f-32) < 55264)|dd != 0 {
		Z = aS
		goto r
	}
	Z = base.B2i32(uint32(f-65536) < 4294967294) & base.B2i32(uint32(f-57344) < 1056768)
	goto r
cy:
	if base.B2i32(f != 11)&base.B2i32(uint32(f-9) < 5)|(base.B2i32(uint32(f-32) < 95)|base.B2i32(uint32(f-160) < 55136)) != 0 {
		Z = aS
		goto r
	}
	dc = 65534
	if base.B2i32(f&dc == dc)|base.B2i32(uint32(f-1114112) < 4293910528) != 0 {
		Z = 0
		goto r
	}
	bF = base.B2i32(uint32(f-65008) < 4294967264)
	goto ae
cw:
	if int32(1)<<(uint(f)%32)&9728 != 0 {
		goto cB
	}
	db = 0
cC:
	if base.B2i32(uint32(f-32) < 95)|db|base.B2i32(uint32(f-160) < 55136) != 0 {
		Z = aS
		goto r
	}
	bF = base.B2i32(uint32(f-57344) < 1056768)
	goto ae
cB:
	db = base.B2i32(uint32(f) <= 13)
	goto cC
cz:
	dd = base.B2i32(uint32(f) <= 13)
	goto cA
aU:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(A+(an+(l0+bW))))))
	A = A + 1
	aT = ep
	goto aT
aW:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(D+7))))
	er = int32(*(*int8)(unsafe.Add(a, uint32(D+6))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(D+5))))
	et = int32(*(*int8)(unsafe.Add(a, uint32(D+4))))
	eu = int32(*(*int8)(unsafe.Add(a, uint32(D+3))))
	ev = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	ew = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	ex = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	F = 33
	dh = 8
	B = eq + (er+(es+(et+(eu+(ev+(ew+(ex+B*F)*F)*F)*F)*F)*F)*F)*F
	bG = bG + dh
	ax = ax - dh
	goto aV
af:
	eE = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	dp = eE + dn*33
	goto a1
G:
	eD = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	dn = eD + dm*33
	do = bL + 1
	goto af
ag:
	eC = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	dm = eC + dl*33
	bL = bK + 1
	goto G
H:
	eB = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	dl = eB + dk*33
	bK = bJ + 1
	goto ag
ah:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	dk = eA + dj*33
	bJ = bI + 1
	goto H
I:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	dj = ez + di*33
	bI = bH + 1
	goto ah
a0:
	ey = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	di = ey + B*33
	bH = z - ax + 1
	goto I
aX:
	dn = B
	do = aa
	goto af
aY:
	dl = B
	bK = aa
	goto ag
aZ:
	dj = B
	bI = aa
	goto ah
a3:
	dr = -1
	goto a4
J:
	ab = ab + 16
	goto a2
M:
	m.StepsLeft = b - 1
	az = Fn4981(m, s, 1, aU&-8+24)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto g
	}
	aV = aU + s
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(az))) = 94489280513
	dt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aV) < uint32(dt) {
		goto cD
	}
	du = dt
cE:
	dv = du + 1
	if dv != 0 {
		goto cF
	}
cG:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eV&64 == 0 {
		goto cH
	}
cI:
	aW = az
	bM = aV
	goto L
cD:
	du = aV
	goto cE
cF:
	dw = 16
	base.MemoryCopy(m, az+dw, g+dw, dv)
	goto cG
cH:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eW - 1
	goto cI
a5:
	eY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	base.MemoryCopy(m, bN+dx, l0+eY, G)
	goto a6
aO:
	base.MemoryCopy(m, bO+dD, aA, bP)
	goto aP
aG:
	if aB == 0 {
		h = H
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(H)>>4)&12)))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e9+H&63<<1))))
	h = fa
	goto x
aI:
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto cJ
	}
	dH = 0
cK:
	if base.B2i32(uint32(h-32) < 55264)|dH != 0 {
		ac = aZ
		goto o
	}
	ac = base.B2i32(uint32(h-65536) < 4294967294) & base.B2i32(uint32(h-57344) < 1056768)
	goto o
aJ:
	if base.B2i32(h != 11)&base.B2i32(uint32(h-9) < 5)|(base.B2i32(uint32(h-32) < 95)|base.B2i32(uint32(h-160) < 55136)) != 0 {
		ac = aZ
		goto o
	}
	dG = 65534
	if base.B2i32(h&dG == dG)|base.B2i32(uint32(h-1114112) < 4293910528) != 0 {
		ac = 0
		goto o
	}
	a0 = base.B2i32(uint32(h-65008) < 4294967264)
	goto E
aH:
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto cL
	}
	dF = 0
cM:
	if base.B2i32(uint32(h-32) < 95)|dF|base.B2i32(uint32(h-160) < 55136) != 0 {
		ac = aZ
		goto o
	}
	a0 = base.B2i32(uint32(h-57344) < 1056768)
	goto E
cL:
	dF = base.B2i32(uint32(h) <= 13)
	goto cM
cJ:
	dH = base.B2i32(uint32(h) <= 13)
	goto cK
aK:
	dI = ao
	goto aL
aM:
	dJ = ap
	goto aN
aF:
	if I != 0 {
		goto cN
	}
cO:
	P = g
	Q = s
	R = j + I
	goto m
cN:
	base.MemoryCopy(m, g+j+16, ad, I)
	goto cO
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ex, c, cn, ey, e, aQ, x, co, u, ez, eA, bi, bj, bk, bl int32
	var D, L, N, aR, al, E, aS, cp, bm, aT, bn, cq, ab, eB, bo, eC int32
	var cr, cs, ct, cu, bp, cv, cw, aU, aV, am, T, ac, aW, aX, cx, eD int32
	var eE, bq, cy, eF, an, br, cz, cA, cB, O, bs, cC, ao, cD, cE, aY int32
	var cF, cG, bt, cH, cI, cJ, eG, eH, cK, eI, eJ, eK, cL, aZ, cM, cN int32
	var eL, ap, cO, cP, eM, cQ, cR, cS, eN, cT, ad, cU, eO, eP, cV, ae int32
	var cW, cX, eQ, aq, eR, eS, eT, bu, cY, bv, bw, cZ, c0, eU, bx, by int32
	var c1, c2, eV, c3, eW, eX, eY, eZ, e0, c4, c5, c6, c7, c8, e1, e2 int32
	var e3, e4, c9, da, af, ar, y, z, P, A, ag, as, bz, a0, e5, db int32
	var bA, a1, dc, dd, e6, e7, bB, e8, de, a2, bC, d, v, df, e9, fa int32
	var dg, dh, fb, a3, at, w, di, dj, fc, a4, ah, bD, dk, dl, au, fd int32
	var fe, ff, fg, dm, dn, do, dp, q, i, t, g, h, dq, dr, ds, a5 int32
	var dt, du, fh, f, bE, bF, bG, dv, dw, dx, dy, dz, av, dA, dB, aw int32
	var fi, fj, fk, ax, ay, fl, dC, fm, fn, dD, dE, dF, ai, B, bH, bI int32
	var a6, bJ, bK, az, aA, dG, dH, fo, aj, ak, U, dI, bL, fp, dJ, dK int32
	var bM, aB, dL, fq, dM, dN, aC, fr, fs, ft, fu, dO, dP, V, r, j int32
	var Q, I, bN, dQ, dR, a7, bO, dS, bP, R, S, bQ, bR, fv, J, F int32
	var G, s, bS, fw, dT, H, bT, bU, aD, fx, dU, fy, fz, dV, dW, bV int32
	var aE, fA, fB, fC, dX, aF, aG, fD, dY, fE, fF, dZ, d0, bW, aH, fG int32
	var fH, fI, fJ, d1, fK, bX, fL, W, a8, bY, d2, a9, fM, bZ, d3, b0 int32
	var b1, d4, b2, aI, b3, b4, b5, d5, d6, aJ, fN, d7, fO, fP, aK, ba int32
	var d8, d9, ea, eb, ec, K, b6, X, Y, Z, bb, bc, ed, fQ, b7, fR int32
	var ee, ef, eg, b8, b9, ca, bd, eh, ei, ej, ek, aL, el, be, cb, cc int32
	var bf, cd, fS, em, fT, ce, fU, en, eo, ep, eq, er, es, aa, fV, fW int32
	var et, eu, aM, fX, fY, fZ, aN, aO, f0, ev, f1, f2, bg, f3, k, l int32
	var n, o, p, ew, cf, cg, ch, ci, cj, ck, f4, bh, f5, cl, f6, aP int32
	var cm float64
	_, _, _, _ = eD, eY, fy, fM
	C = 0
	ex = m.G0
	c = ex - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	cn = c + 88
	ey = m.G0
	e = ey - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l1
	if l2 < C {
		goto S
	}
	aQ = C
T:
	x = l2 - aQ
	co = 0
	if co < x {
		goto U
	}
	u = co
V:
	if u < 17 {
		goto W
	}
	m.StepsLeft = b - 1
	ez = Fn4981(m, 4, u, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bi = ez
	bj = u
X:
	bk = bj
	bl = bi
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != 0 {
		goto Z
	}
	D = l1
	L = bi
	N = bj
	aR = C
	al = C
	E = C
	aS = C
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cp != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = D
	if E != 0 {
		goto ab
	}
	cE = al
ac:
	if u != 0 {
		goto ad
	}
	aY = cE
ae:
	if cn != 0 {
		goto af
	}
ag:
	cF = 0
	if cF < aY {
		goto ah
	}
	cG = cF
ai:
	bt = L
	cH = cG + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH - 1
	if cI == 0 {
		goto ak
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 2 <= cJ {
		goto al
	}
	if cJ|E != 0 {
		bt = bt + 4
		cH = cI
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4474(m, 8439671, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
e:
	cZ = -2
	if L == e - -64 {
		bx = cZ
		goto s
	}
	c0 = cZ
am:
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bx = c0
s:
	m.G0 = e + 144
	if bx != 0 {
		goto an
	}
	eY = base.B2i32(x <= 0)
	if x <= 0 {
		goto ao
	}
	c9 = aQ - 1
ap:
	if x <= 0 {
		goto aq
	}
	da = aQ
ar:
	af = l1
	ar = da
	y = l0
	z = C
	P = C
	A = C
	ag = C
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if as == 0 {
		goto i
	}
	bz = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bz
	if 5 <= uint32(as-9) {
		goto at
	}
au:
	a0 = y
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	db = e5 - 9
	if base.B2i32(23 < uint32(db))|base.B2i32(int32(1)<<(uint(db)%32)&8388639 == 0) != 0 {
		cf = ar
		cg = a0
		ch = z
		ci = P
		cj = A
		ck = ag
		goto m
	}
	a0 = a0 + 1
	goto av
g:
	m.G0 = c + 96
	m.StepsLeft = b
	return aP
S:
	aQ = 256
	goto T
U:
	u = x
	goto V
W:
	bi = e - -64
	bj = 16
	goto X
a:
	m.StepsLeft = b
	return 0
Z:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bk = bk - 1
	bl = bl + 4
	goto Y
t:
	c2 = by + T<<2
	eV = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = eV + c3
	eW = *(*int32)(unsafe.Add(a, uint32(e)+140))
	D = eW
	L = by
	N = c1
	aR = am
	al = T + c3
	E = ac
	aS = aW
	goto h
u:
	if aX != 0 {
		D = cV
		aR = am
		al = T
		E = ac
		aS = aW
		goto h
	}
	if T < N {
		by = L
		c1 = N
		goto t
	}
	if ac != 0 {
		goto aw
	}
	ae = N + 16
ax:
	if e - -64 == L {
		goto ay
	}
	m.StepsLeft = b - 1
	eS = Fn4979(m, L, ae<<2)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bu = eS
az:
	if N < ae {
		goto aA
	}
	cY = N
aB:
	bv = cY - N
	bw = bu + N<<2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv != 0 {
		goto aD
	}
	by = bu
	c1 = ae
	goto t
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	cV = ad
	goto u
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_extend8_s(ao)
	m.StepsLeft = b - 1
	Fn4474(m, 8715034, e+32)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn4474(m, 8525501, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto e
v:
	if cO&255 != 93 {
		goto aG
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eM == 0 {
		goto j
	}
	cQ = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cQ
	cR = ap
	cS = cQ
aH:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cT = eN
	ad = cS
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT&255 == 93 {
		goto aE
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cU != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	goto j
aK:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ap = aZ
	cO = eL
	cP = O
	goto v
w:
	cV = O
	goto u
aL:
	if base.B2i32(ao == 88)|base.B2i32(uint32(ao-68) < 2) != 0 {
		goto w
	}
	if ao != 91 {
		goto aF
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cL == 0 {
		goto j
	}
	aZ = O + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aZ
	if cL != 94 {
		goto aK
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cM == 0 {
		goto j
	}
	cN = O + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cN
	ap = cN
	cO = cM
	cP = aZ
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8439786
	m.StepsLeft = b - 1
	Fn4474(m, 8461360, e+48)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto e
aM:
	m.StepsLeft = b - 1
	Fn4474(m, 8439833, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8560407
	m.StepsLeft = b - 1
	Fn4474(m, 8461360, e+16)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto e
aN:
	if am == 0 {
		goto aM
	}
	goto n
aa:
	bm = D + 1
	if cp != 37 {
		D = bm
		goto h
	}
	aT = D + 2
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if bn == 37 {
		D = aT
		goto h
	}
	if bn == 42 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aT
	if 9 < uint32((bn-48)&255) {
		goto y
	}
	m.StepsLeft = b - 1
	ab = Fn10579(m, bm, e+136, 10)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+136))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if eC != 36 {
		goto y
	}
	cr = bo + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cr
	if aS != 0 {
		goto x
	}
	cs = 0
	if base.B2i32(u != cs)&base.B2i32(u < ab)|base.B2i32(ab <= cs) != 0 {
		goto n
	}
	if u == 0 {
		goto aP
	}
	cu = E
aQ:
	bp = 1
	cv = 0
	aU = cr
	aV = bo + bp
	am = bp
	T = ab - bp
	ac = cu
	aW = cv
	aX = cv
z:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((cx-48)&255) <= 9 {
		goto aR
	}
	an = aU
	br = aV
	cz = cx
aS:
	cA = cz & 255
	switch cA - 104 {
	case 0, 4:
		goto A
	case 1, 2, 3:
		O = an
		bs = br
		goto B
	default:
	}
	if cA == 76 {
		goto A
	}
	O = an
	bs = br
B:
	cC = 0
	if base.B2i32(base.B2i32(u == cC)|aX == cC)&base.B2i32(u <= T) != 0 {
		goto aN
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	cD = ao - 99
	if base.B2i32(21 < uint32(cD))|base.B2i32(int32(1)<<(uint(cD)%32)&2431071 == 0) != 0 {
		goto aL
	}
	goto w
aO:
	cq = D + 3
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cq
	aU = cq
	aV = aT
	am = aR
	T = al
	ac = E
	aW = aS
	aX = 1
	goto z
y:
	if aR != 0 {
		goto x
	}
	cw = 0
	aU = aT
	aV = bm
	am = cw
	T = al
	ac = E
	aW = 1
	aX = cw
	goto z
aP:
	if 255 < uint32(ab) {
		goto n
	}
	if ab < E {
		goto aT
	}
	ct = ab
aU:
	cu = ct
	goto aQ
aT:
	ct = E
	goto aU
aR:
	m.StepsLeft = b - 1
	eD = Fn10579(m, aU-1, e+140, 10)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+140))
	cy = bq + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cy
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	an = cy
	br = bq
	cz = eF
	goto aS
A:
	cB = an + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cB
	O = cB
	bs = an
	goto B
ab:
	cE = E
	goto ac
ad:
	aY = u
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(cn))) = aY
	goto ag
ah:
	cG = aY
	goto ai
ak:
	cK = 0
	if L != e - -64 {
		c0 = cK
		goto am
	}
	bx = cK
	goto s
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8439725
	m.StepsLeft = b - 1
	Fn4474(m, 8461360, e)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto e
aG:
	cR = cP
	cS = ap
	goto aH
aJ:
	cT = cU
	ad = ad + 1
	goto aI
aw:
	ae = ac
	goto ax
ay:
	cW = 0
	m.StepsLeft = b - 1
	cX = Fn4981(m, ae, 4, cW)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aq = cW
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 64 {
		bu = cX
		goto az
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e - -64 + aq)))
	*(*int32)(unsafe.Add(a, uint32(aq+cX))) = eR
	aq = aq + 4
	goto aV
aA:
	cY = ae
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bv = bv - 1
	bw = bw + 4
	goto aC
an:
	m.StepsLeft = b - 1
	Fn1557(m, u, l4)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aP = -2
	goto g
ao:
	m.StepsLeft = b - 1
	eZ = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4))) = eZ
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	c5 = 0
	if c5 < c4 {
		goto aW
	}
	c6 = c5
aX:
	c7 = c6 + 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = c7 - 1
	if c8 == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	e2 = Fn4551(m, e1, c+16)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		c7 = c8
		goto aY
	}
	m.StepsLeft = b - 1
	Fn4662(m, l4)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aP = -1
	goto g
aW:
	c6 = c4
	goto aX
aZ:
	c9 = -1
	goto ap
aq:
	da = 0
	goto ar
i:
	cl = 0
	if x <= cl {
		aP = cl
		goto g
	}
	m.StepsLeft = b - 1
	Fn4647(m, l4)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	aP = cl
	goto g
a0:
	if base.B2i32(bh == 0)|ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1557(m, u, l4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aP = -1
	goto g
k:
	goto a0
m:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = f4
	ar = cf
	y = cg
	z = ch
	P = ci
	A = cj
	ag = ck
	goto as
C:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ew == 0 {
		goto a1
	}
	if ew != as {
		goto i
	}
	cf = ar
	cg = y + 1
	ch = z
	ci = P
	cj = A
	ck = ag
	goto m
a2:
	bA = af + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if a1 == 37 {
		goto C
	}
	if a1 == 42 {
		goto a3
	}
	dd = 0
	if 9 < uint32((a1-48)&255) {
		goto D
	}
	m.StepsLeft = b - 1
	e6 = Fn10579(m, bz, c+84, 10)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if e8 != 36 {
		goto D
	}
	de = bB + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = de
	a2 = de
	bC = bB + 1
	d = e6 + c9
	v = dd
E:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if uint32((df-48)&255) <= 9 {
		goto a4
	}
	a3 = df
	at = a2
	w = 0
a5:
	di = a3 & 255
	switch di - 104 {
	case 0, 4:
		goto a6
	case 1, 2, 3:
		a4 = a3
		ah = at
		goto F
	default:
	}
	if di != 76 {
		a4 = a3
		ah = at
		goto F
	}
a6:
	dj = at + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dj
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a4 = fc
	ah = dj
F:
	bD = a4 & 255
	switch bD - 91 {
	case 0:
		goto a7
	case 1, 2, 3, 4, 5, 6, 7, 13, 15, 16, 17, 18, 21, 22, 23, 25, 27, 28:
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	case 8:
		goto a8
	case 9:
		goto G
	case 10, 11, 12:
		goto H
	case 14:
		goto a9
	case 19:
		goto ba
	case 20:
		goto bb
	case 24:
		dm = z
		dn = A
		goto I
	case 26:
		goto bc
	case 29:
		goto bd
	default:
	}
	switch bD - 68 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	if bD != 88 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
bd:
	q = w
	i = 16
	t = v
	g = 105
	h = 538
c:
	dq = 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dr == 0 {
		bh = dq
		goto k
	}
	if t&1 != 0 {
		f = y
		goto o
	}
	ds = dr
	a5 = y
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = ds & 255
	switch dt {
	case 0:
		bh = dq
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = a5
		goto o
	case 9, 10, 11, 12, 13:
		goto bf
	default:
	}
	if dt != 32 {
		f = a5
		goto o
	}
bf:
	du = a5 + 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	ds = fh
	a5 = du
	goto be
at:
	if as == 37 {
		goto a2
	}
	if as != 32 {
		goto C
	}
	goto au
a3:
	dc = af + 3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dc
	a2 = dc
	bC = bA
	d = ar
	v = 2
	goto E
D:
	a2 = bA
	bC = bz
	d = ar
	v = dd
	goto E
a4:
	m.StepsLeft = b - 1
	e9 = Fn10579(m, a2-1, c+92, 10)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dh
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	a3 = fb
	at = dh
	w = e9
	goto a5
b:
	cf = k
	cg = l
	ch = n
	ci = o
	cj = p
	ck = ag + 1
	goto m
a7:
	q = w
	i = z
	t = v | 1
	g = 91
	h = A
	goto c
a8:
	do = 1
	if uint32(w) <= uint32(do) {
		goto bg
	}
	dp = w
bh:
	q = dp
	i = z
	t = v | 1
	g = 115
	h = A
	goto c
I:
	q = w
	i = dm
	t = v
	g = a4
	h = dn
	goto c
a9:
	dm = 0
	dn = 538
	goto I
H:
	q = w
	i = z
	t = v
	g = 102
	h = A
	goto c
bc:
	q = w
	i = 10
	t = v | 4
	g = 105
	h = 539
	goto c
bb:
	q = w
	i = 8
	t = v
	g = 105
	h = 538
	goto c
G:
	q = w
	i = 10
	t = v
	g = 105
	h = 538
	goto c
ba:
	if a1 == 42 {
		k = d
		l = y
		n = z
		o = P
		p = A
		goto b
	}
	dk = 0
	dl = base.B2i32(x <= dk)
	if base.B2i32(dl == dk)&base.B2i32(l2 <= d) != 0 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
	if dl == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn729(m, l4, d, y-l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
J:
	k = d + 1
	l = y
	n = z
	o = P
	p = A
	goto b
bi:
	au = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fd = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if fd != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn4648(m, au+8)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = y - l0
	goto J
bj:
	m.StepsLeft = b - 1
	Fn774(m, au, y-l0)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto J
bg:
	dp = do
	goto bh
o:
	bE = g & 255
	switch bE - 99 {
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
	if bE == 91 {
		goto bn
	}
	if bE != 115 {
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
	bF = -1
bp:
	bG = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = bG + f
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	dx = dw - 9
	if int32(1)<<(uint(dx)%32)&8388639 != 0 {
		goto br
	}
	dy = 0
bs:
	if dy|base.B2i32(dw == 0) != 0 {
		av = dv
		goto bt
	}
	dz = bG + 1
	if bF != dz {
		bG = dz
		goto bq
	}
	av = f + bF
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	if t&2 != 0 {
		bg = d
		goto p
	}
	dA = 0
	dB = base.B2i32(x <= dA)
	if base.B2i32(dB == dA)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if dB == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn732(m, l4, d, f, av-f)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
K:
	bg = d + 1
p:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	k = bg
	l = f3
	n = i
	o = g
	p = h
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bX != 94 {
		goto bv
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	W = ah + 1
	a8 = fL
bw:
	if q != 0 {
		goto bx
	}
	bY = -1
by:
	d2 = W + 2
	a9 = W + 1
	fM = base.B2i32(a8&255 == 93)
	if a8&255 == 93 {
		goto bz
	}
	bZ = a9
bA:
	if a8&255 == 93 {
		goto bB
	}
	d3 = W
bC:
	b1 = bZ
	b2 = d3
	b3 = 0
	b5 = bZ + (W ^ -1)
	b0 = b1
	d4 = b2
	aI = b3
	b4 = b5
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d5 != 45 {
		goto bE
	}
	d8 = aI + 1
bF:
	d9 = 1
	b1 = b0 + d9
	b2 = b0
	b3 = d8
	b5 = b4 + d9
	b0 = b1
	d4 = b2
	aI = b3
	b4 = b5
	goto bD
L:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	bh = base.B2i32(fK == 0)
	goto k
bm:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dO)
	if uint32(q+-64) < 4294967233 {
		goto bG
	}
	dP = q
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 16
	V = dO
	r = t | 112
	j = i
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = f + V
	I = c + 16 + V
	if V == dP {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bN - 43 {
	case 0, 2:
		goto bJ
	case 1, 3, 4, 15, 16, 17, 18, 19, 20, 21, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		J = I
		F = r
		G = Q
		s = j
		goto d
	case 5:
		goto bK
	case 6, 7, 8, 9, 10, 11, 12:
		goto bL
	case 13, 14:
		goto bM
	case 22, 23, 24, 25, 26, 27, 54, 55, 56, 57, 58, 59:
		goto bN
	case 45:
		goto bO
	default:
	}
	if bN != 120 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
bO:
	if base.B2i32(r&128 == 0)|base.B2i32(V != 1) != 0 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = 16
	S = r & -129
f:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bN)
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I + bQ
	bR = V + bQ
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(V+f+bQ))))
	if fv != 0 {
		V = bR
		r = S
		j = R
		goto bI
	}
	J = c + 16 + bR
	F = S
	G = bR + f
	s = R
d:
	if F&32 != 0 {
		d1 = G
		goto L
	}
	bS = J - 1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fw|32 != 120 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bS
	dT = bS
	H = G - 1
bQ:
	if F&2 != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(bT)
	bU = c + 16
	m.StepsLeft = b - 1
	aD = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, bU, bT, s)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	dU = 0
	if base.B2i32(F&4 == bT)|base.B2i32(dU <= aD) == dU {
		goto bR
	}
	dZ = 0
	d0 = base.B2i32(x <= dZ)
	if base.B2i32(d0 == dZ)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bW = d + 1
	if d0 == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn729(m, l4, d, aD)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
bl:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dD)
	if uint32(q+-64) < 4294967233 {
		goto bT
	}
	dE = q
bU:
	dF = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dF
	ai = dD
	B = t | 816
	bH = dF
	bI = f
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE == ai {
		goto l
	}
	a6 = c + 16 + ai
	bJ = ai + f
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	switch bK - 43 {
	case 0, 2:
		goto bW
	case 1, 4, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		aj = a6
		ak = B
		U = bJ
		goto q
	case 3:
		goto bX
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bY
	case 26:
		goto bZ
	default:
	}
	if bK != 101 {
		aj = a6
		ak = B
		U = bJ
		goto q
	}
bZ:
	if B&544 != 512 {
		goto l
	}
	az = B&-817 | 48
r:
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(bK)
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a6 + aA
	dG = ai + aA
	dH = bI + aA
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ai+f+aA))))
	if fo != 0 {
		ai = dG
		B = az
		bH = bH + aA
		bI = dH
		goto bV
	}
	aj = c + 16 + dG
	ak = az
	U = dH
q:
	if ak&32 == 0 {
		goto b0
	}
	if ak&512 != 0 {
		d1 = U
		goto L
	}
	dI = 1
	bL = aj - dI
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bL
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if fp|32 == 101 {
		bM = bL
		aB = U - dI
		goto M
	}
	dJ = 2
	dK = aj - dJ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dK
	bM = dK
	aB = U - dJ
M:
	if ak&2 != 0 {
		k = d
		l = aB
		n = i
		o = g
		p = h
		goto b
	}
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dL)
	m.StepsLeft = b - 1
	cm = Fn288(m, c+16, dL)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dM = 0
	dN = base.B2i32(x <= dM)
	if base.B2i32(dN == dM)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = aB
		n = i
		o = g
		p = h
		goto b
	}
	if dN == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn730(m, l4, d, cm)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
N:
	k = d + 1
	l = aB
	n = i
	o = g
	p = h
	goto b
bo:
	bF = q
	goto bp
br:
	dy = base.B2i32(uint32(dx) <= 23)
	goto bs
bu:
	aw = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fi = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if fi != 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn4648(m, aw+8)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ax = av - f
	m.StepsLeft = b - 1
	ay = Fn4978(m, ax&-8+24)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 94489280513
	dC = ay + 16
	if ax != 0 {
		goto b3
	}
b4:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+dC))) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ay
	goto K
b2:
	m.StepsLeft = b - 1
	Fn779(m, aw, f, av-f)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto K
b3:
	base.MemoryCopy(m, dC, f, ax)
	goto b4
bT:
	dE = 63
	goto bU
l:
	aj = bH
	ak = B
	U = bI
	goto q
bX:
	if B&256 == 0 {
		goto l
	}
	az = B & -273
	goto r
bW:
	if B&16 == 0 {
		goto l
	}
	az = B & -17
	goto r
bY:
	az = B & -49
	goto r
b0:
	bM = aj
	aB = U
	goto M
b1:
	aC = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fr = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if fr != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn4648(m, aC+8)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(aC)+8)) = cm
	goto N
b5:
	m.StepsLeft = b - 1
	Fn775(m, aC, cm)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto N
bG:
	dP = 63
	goto bH
bJ:
	if r&16 == 0 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -17
	goto f
bN:
	if j < 11 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -177
	goto f
bM:
	if j != 0 {
		goto b6
	}
	bP = 10
b7:
	if bP < 9 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = bP
	S = r & -177
	goto f
bL:
	if j != 0 {
		goto b8
	}
	dS = 10
b9:
	R = dS
	S = r & -177
	goto f
bK:
	dQ = r | 128
	if j == 16 {
		goto ca
	}
	dR = r
cb:
	if j != 0 {
		goto cc
	}
	a7 = dQ
cd:
	if j != 0 {
		goto ce
	}
	bO = 8
cf:
	if a7&64 != 0 {
		R = bO
		S = a7 & -113
		goto f
	}
	R = bO
	S = a7 & -241
	goto f
ca:
	dR = dQ
	goto cb
cc:
	a7 = dR
	goto cd
ce:
	bO = j
	goto cf
b8:
	dS = j
	goto b9
b6:
	bP = j
	goto b7
bP:
	dT = J
	H = G
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	m.StepsLeft = b - 1
	fy = Fn880(m, bU, 64, 8402459, c)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	dV = 0
	dW = base.B2i32(x <= dV)
	if base.B2i32(dW == dV)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bV = d + 1
	if dW == 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn731(m, l4, d, c+16)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
cg:
	aE = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fA = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if fA != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn4648(m, aE+8)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dX = c + 16
	m.StepsLeft = b - 1
	aF = Fn10596(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn4978(m, aF&-8+24)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	dY = aG + 16
	if aF != 0 {
		goto ci
	}
cj:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+dY))) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aG
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
ch:
	m.StepsLeft = b - 1
	Fn778(m, aE, bU)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
ci:
	base.MemoryCopy(m, dY, dX, aF)
	goto cj
bS:
	aH = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fG = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if fG != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn4648(m, aH+8)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aD
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
ck:
	m.StepsLeft = b - 1
	Fn774(m, aH, aD)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
bv:
	W = ah
	a8 = bX
	goto bw
bx:
	bY = q
	goto by
bz:
	bZ = d2
	goto bA
bB:
	d3 = a9
	goto bC
O:
	K = ea
	b6 = eb
	X = 0
	Y = ec
	Z = ba
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if bb != 93 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Y
	eh = 0
	if eh < X {
		goto cn
	}
	ei = eh
co:
	ej = 0
	if ej < K {
		goto cp
	}
	ek = ej
cq:
	aL = f
	el = bY
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if be == 0 {
		aa = aL
		goto P
	}
	cb = ek
	cc = aJ
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb == 0 {
		goto ct
	}
	ce = 1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fU != be&255 {
		cb = cb - ce
		cc = cc + ce
		goto cs
	}
	en = ce
cu:
	eo = en
	ep = 0
cv:
	if bX == 94 {
		goto cw
	}
	eq = eo
cx:
	if eq == 0 {
		aa = aL
		goto P
	}
	er = 1
	es = el - er
	if es != 0 {
		aL = aL + er
		el = es
		goto cr
	}
	aa = f + bY
P:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	m.StepsLeft = b - 1
	Fn4930(m, aJ)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if aK != 0 {
		goto cy
	}
cz:
	if aa == f {
		goto i
	}
	if t&2 != 0 {
		bg = d
		goto p
	}
	et = 0
	eu = base.B2i32(x <= et)
	if base.B2i32(eu == et)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if eu == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn732(m, l4, d, f, aa-f)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
Q:
	bg = d + 1
	goto p
cB:
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(ba)
	ea = 1
	eb = a9
	ec = d2
	goto O
bE:
	if d5 != 93 {
		d8 = aI
		goto bF
	}
	d6 = 0
	m.StepsLeft = b - 1
	aJ = Fn4981(m, 1, b4, d6)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	d7 = 0
	if d7 < aI {
		goto cC
	}
	aK = d7
cD:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(ba == 93)|base.B2i32(ba == 45) != 0 {
		goto cB
	}
	ea = d6
	eb = W
	ec = a9
	goto O
cC:
	m.StepsLeft = b - 1
	fO = Fn4981(m, 2, aI, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aK = fO
	goto cD
cm:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if bc == 45 {
		goto cE
	}
	if bb == 45 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(K+aJ))) = uint8(bb)
	eg = K + 1
cG:
	b8 = eg
	b9 = X
	ca = Z
	bd = Y
R:
	K = b8
	b6 = bd
	X = b9
	Y = bd + 1
	Z = ca
	goto cl
cE:
	b8 = K
	b9 = X
	ca = bb
	bd = Y
	goto R
cF:
	if bc == 93 {
		goto cH
	}
	b7 = aK + X<<1
	if base.I32_extend8_s(Z) < bc {
		goto cI
	}
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(bc)
	ee = Z
cJ:
	*(*uint8)(unsafe.Add(a, uint32(b7)+1)) = uint8(ee)
	ef = 1
	b8 = K
	b9 = X + ef
	ca = Z
	bd = Y + ef
	goto R
cH:
	ed = K + aJ
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(Z)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint8)(unsafe.Add(a, uint32(ed+1))) = uint8(fQ)
	eg = K + 2
	goto cG
cI:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(Z)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ee = fR
	goto cJ
cn:
	ei = X
	goto co
cp:
	ek = K
	goto cq
ct:
	bf = aK
	cd = ei
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		goto cL
	}
	fS = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	if fS <= be {
		goto cM
	}
cN:
	bf = bf + 2
	cd = cd - 1
	goto cK
cL:
	eo = 0
	ep = 1
	goto cv
cM:
	em = 1
	fT = int32(*(*int8)(unsafe.Add(a, uint32(bf+em))))
	if be <= fT {
		en = em
		goto cu
	}
	goto cN
cw:
	eq = ep
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4930(m, aK)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto cz
cA:
	aM = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fX = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	if fX != 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn4648(m, aM+8)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aN = aa - f
	m.StepsLeft = b - 1
	aO = Fn4978(m, aN&-8+24)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	ev = aO + 16
	if aN != 0 {
		goto cP
	}
cQ:
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+ev))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aO
	goto Q
cO:
	m.StepsLeft = b - 1
	Fn779(m, aM, f, aa-f)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto Q
cP:
	base.MemoryCopy(m, ev, f, aN)
	goto cQ
a1:
	bh = 1
	goto k
}
func Fn3185(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, dv, bc, ax, e, bd, X, q, Y, dw, dx, dy, dz, dA, ay, dB int32
	var be, bf, bg, r, Z, dC, dD, K, az, dE, dF, dG, dH, C, bh, bi int32
	var bj, bk, dI, dJ, aa, bl, bm, bn, aA, L, aB, bo, bp, bq, br, aC int32
	var ab, dK, dL, bs, dM, bt, dN, dO, dP, bu, bv, aD, bw, aE, bx, dQ int32
	var aF, dR, by, bz, dS, j, dT, dU, dV, bA, s, D, bB, dW, dX, ac int32
	var t, dY, bC, dZ, bD, d0, d1, N, d2, d3, bE, d4, O, d5, d6, bF int32
	var d7, k, d8, d9, bG, ea, eb, ec, ed, ee, ef, bH, eg, eh, bI, bJ int32
	var bK, ei, ej, bL, bM, bN, bO, bP, ek, el, em, bQ, bR, bS, en, ad int32
	var aG, eo, ae, ep, af, eq, bT, bU, er, bV, es, bW, et, bX, aH, aI int32
	var bY, eu, f, ev, P, ew, bZ, aJ, ex, ey, ag, b0, l, ez, aK, aL int32
	var b1, b2, b3, eA, b4, b5, ah, aM, eB, eC, eD, eE, eF, u, eG, b6 int32
	var eH, b7, eI, b8, eJ, b9, ca, eK, cb, eL, eM, eN, eO, v, Q, cc int32
	var eP, eQ, ai, aN, eR, R, eS, eT, eU, cd, eV, ce, eW, eX, cf, eY int32
	var aj, eZ, e0, E, e1, cg, e2, ch, e3, e4, n, e5, e6, ci, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, ak, aO, fg, S, fh, fi, cj, fj, ck int32
	var fk, fl, cl, cm, fm, T, aP, fn, w, fo, cn, fp, co, fq, cp, fr int32
	var cq, cr, fs, cs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, o int32
	var fE, fF, ct, fG, fH, fI, fJ, fK, fL, al, aQ, fM, am, fN, an, fO int32
	var cu, cv, fP, cw, fQ, cx, fR, cy, fS, U, fT, aR, fU, fV, ao, fW int32
	var ap, aq, fX, cz, cA, fY, cB, fZ, aS, F, cC, f0, cD, cE, cF, cG int32
	var ar, aT, aU, f1, f2, f3, f4, f5, aV, cH, cI, cJ, aW, x, cK, f6 int32
	var f7, f8, f9, cL, aX, y, aY, cM, ga, gb, gc, gd, cN, V, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, aZ, cO, cP, cQ, c, h, g, a0 int32
	var gp, gq, i, G, cR, gr, cS, cT, cU, cV, as, a1, a2, gs, gt, gu int32
	var gv, gw, a3, H, cW, gx, cX, cY, cZ, c0, at, a4, a5, gy, gz, gA int32
	var gB, gC, a6, gD, au, gE, gF, a7, gG, gH, a8, gI, gJ, p, gK, gL int32
	var gM, gN, gO, c1, z, I, c2, gP, gQ, av, gR, gS, gT, gU, c3, gV int32
	var gW, c4, c5, c6, gX, gY, c7, c8, c9, da, db, gZ, g0, A, g1, dc int32
	var B, J, dd, g2, g3, aw, g4, g5, g6, de, g7, g8, df, dg, dh, g9 int32
	var ha, di, dj, dk, dl, dm, hb, hc, dn, do, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, dp, hq, hr, hs, dq, d, ht, dr, ds int32
	var a9, dt, ba, du, hu, bb, hv, hw, hx, hy int32
	var hz, hA int64
	_, _, _, _ = dz, dE, gk, gm
	W = 0
	dv = m.G0
	bc = dv - 368
	m.G0 = bc
	ax = W
	e = bc
	bd = -1
	X = W
	q = W
	Y = W
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bd - 1 {
	case 0:
		cQ = ax
		c = e
		h = X
		g = q
		a0 = Y
		goto u
	case 1:
		bg = ax
		r = X
		Z = Y
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	dw = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, _consts[22]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = 12716144
	dA = *(*int32)(unsafe.Add(a, _consts[23]))
	ay = e + 192
	*(*int32)(unsafe.Add(a, _consts[23])) = ay
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	be = e + 12
	bf = 0
	if 0|base.B2i32(be == bf) == bf {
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
	ht = int32(m.ExcTag)
	hA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ht == 0 {
		goto V
	}
	m.ExcPending = 1
W:
	m.StepsLeft = b
	return
u:
	if cQ == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[23])) = g
	i = a0 & 1
	if i != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	gD = *(*int32)(unsafe.Add(a, _consts[25]))
	au = gD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a7 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if a8 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	gK = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if gK == 1 {
		goto ag
	}
	gO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	z = gO + c1*24
	I = c1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto w
	}
	c2 = z - 24
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(z-16))))
	if gP == 0 {
		goto x
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[31]))
	if I == gQ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	av = *(*int32)(unsafe.Add(a, uint32(z-4)))
	gR = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.StepsLeft = b - 1
	Fn154(m, gR)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		d = c
		goto a
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if gT&64 != 0 {
		goto y
	}
	gU = *(*int32)(unsafe.Add(a, uint32(av)))
	c3 = gU - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4930(m, av)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		d = c
		goto a
	}
y:
	gW = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = gW - 1
	c4 = 24
	c5 = I*c4 - c4
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(z-8)))
	c7 = c6 + (gX|gY)<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c5 != c8 {
		goto ai
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(z-12)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = g0
x:
	z = c2
	I = I - 1
	goto ah
v:
	if bg == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[23])) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	K = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	az = 0
	dE = 12716665
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	dG = dF | 4
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(dG)
	dH = m.G0
	C = dH - 192
	m.G0 = C
	bh = az
	bi = -1
	bj = az
	bk = az
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 1 {
		goto am
	}
	aa = bj
	bl = bk
	bm = 1
an:
	bn = bh
	aA = bm
	L = bl
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto ao
	}
	if bn != 0 {
		goto ap
	}
	aC = L
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aC - 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != -1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = aa
	m.G0 = C + 192
	bz = 0
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(bz)
	if K == bz {
		goto at
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = aS
	*(*int32)(unsafe.Add(a, _consts[35])) = aS
	base.MemoryFill(m, int32(12716432), aS, int32(48))
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	cC = *(*int32)(unsafe.Add(a, _consts[37]))
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cC
	cD = 24
	cE = f0 * cD
	cF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cG = cF + cE
	ar = cG - 12
	aT = cC*cD - cE
	aU = cG
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT != 0 {
		goto av
	}
aw:
	cH = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(cH) < 2 {
		goto A
	}
	cI = cH << 2
	cJ = *(*int32)(unsafe.Add(a, _consts[39]))
	if K == 0 {
		goto ax
	}
	aX = cI - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aX+cJ)))
	if y&1 != 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aY&512 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aY | 512
	cM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aY&128 == 0 {
		goto az
	}
aA:
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gb + 1
	gc = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	m.StepsLeft = b - 1
	m.T0[gc].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		d = e
		goto a
	}
n:
	cN = aX - 4
	if cN != 0 {
		aX = cN
		goto ay
	}
A:
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[42])) = V
	*(*int32)(unsafe.Add(a, _consts[43])) = V
	*(*int32)(unsafe.Add(a, _consts[44])) = V
	*(*int32)(unsafe.Add(a, _consts[45])) = V
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	m.StepsLeft = b - 1
	Fn4563(m, 12717064)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	gf = *(*int32)(unsafe.Add(a, _consts[46]))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+16))
	m.StepsLeft = b - 1
	Fn4930(m, gg)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		d = e
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	Fn4930(m, gi)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		d = e
		goto a
	}
	gk = 12621512
	gl = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = gl + 1
	gm = 12716144
	gn = *(*int32)(unsafe.Add(a, _consts[23]))
	aZ = e + 16
	*(*int32)(unsafe.Add(a, _consts[23])) = aZ
	cO = e + 12
	cP = 0
	if 0|base.B2i32(cO == cP) == cP {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bg = 0
	r = dA
	Z = base.B2i32(dy == 0) & (dB ^ 1)
	goto v
T:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay))) = be
	goto aC
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	dC = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(dC)
	m.StepsLeft = b - 1
	Fn72(m, 12715500)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		d = e
		goto a
	}
	goto ak
am:
	dI = *(*int32)(unsafe.Add(a, _consts[23]))
	dJ = *(*int32)(unsafe.Add(a, _consts[48]))
	aa = dI
	bl = dJ
	bm = 0
	goto an
ao:
	aB = C + 16
	*(*int32)(unsafe.Add(a, _consts[23])) = aB
	bo = C + 12
	bp = 0
	if 0|base.B2i32(bo == bp) == bp {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bn = 0
	aA = 1
	goto z
aD:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	goto aE
ap:
	*(*int32)(unsafe.Add(a, _consts[23])) = aa
	bq = *(*int32)(unsafe.Add(a, _consts[48]))
	if L != bq {
		goto aF
	}
	br = L
aG:
	aA = 0
	L = br
	goto z
aF:
	br = bq
	goto aG
o:
	ab = ab - 1
	goto ar
aH:
	by = *(*int32)(unsafe.Add(a, _consts[48]))
	if by != aC {
		aC = by
		goto aq
	}
	goto o
as:
	dK = *(*int32)(unsafe.Add(a, _consts[49]))
	dL = *(*int32)(unsafe.Add(a, _consts[50]))
	bs = dK + (dL<<1&8^24)*ab
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if dM == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	dN = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if dN < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn81(m, bt)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO == 0 {
		goto aH
	}
	dP = int32(m.ExcTag)
	hz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dP != 0 {
		m.ExcPending = 1
		d = e
		goto a
	}
	bu = int32(hz)
	m.G0 = C
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = C + 12
	aE = 0
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if base.B2i32(bx == aE)|base.B2i32(bw == aE) == aE {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if aF == 0 {
		goto aK
	}
	bh = bv
	bi = aF
	bj = aa
	bk = L
	goto al
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dQ == bw {
		goto aL
	}
	aF = 0
aM:
	goto aJ
aL:
	aF = bx
	goto aM
aK:
	m.StepsLeft = b - 1
	Fn10404(m, aD, bv)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		d = e
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn4567(m, 12716056)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if dT == 1 {
		goto aN
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = dV + bA*24
	D = bA
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto B
	}
	bB = s - 24
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s-16))))
	if dW == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, _consts[37]))
	if D == dX {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s-4)))
	t = *(*int32)(unsafe.Add(a, uint32(bB)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if dY == 0 {
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto D
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, d0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		d = e
		goto a
	}
D:
	N = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if N == 0 {
		goto p
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if d2&64 != 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	bE = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bE
	if bE != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, N)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		d = e
		goto a
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == 0 {
		goto q
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if d5&64 != 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	bF = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		d = e
		goto a
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if k == 0 {
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if d8&64 != 0 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bG = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4563(m, k)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		d = e
		goto a
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if eb&128 != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		d = e
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		d = e
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ee&64 != 0 {
		goto E
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	bH = ef - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bH
	if bH != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4930(m, ac)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		d = e
		goto a
	}
E:
	eh = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = eh - 1
	bI = 24
	bJ = D*bI - bI
	bK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(s-8)))
	bL = bK + (ei|ej)<<2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bJ != bM {
		goto aQ
	}
	el = *(*int32)(unsafe.Add(a, uint32(s-12)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = el
C:
	s = bB
	D = D - 1
	goto aO
F:
	m.StepsLeft = b - 1
	Fn4647(m, 12716160)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[30]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	bS = 24
	en = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	ad = bR*bS + en - bS
	aG = bR
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto G
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	if eo == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ep == 1 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if af == 0 {
		goto e
	}
	if af&1 != 0 {
		goto aS
	}
	bU = af
aT:
	m.StepsLeft = b - 1
	Fn4565(m, bU)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		d = e
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if bV&1 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = 0
e:
	ad = ad - 24
	aG = aG - 1
	goto aR
aN:
	m.StepsLeft = b - 1
	Fn4570(m, j, 1728)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		d = e
		goto a
	}
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	goto F
B:
	goto aV
aP:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto d
aQ:
	bN = bM
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bN + bK
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if bP != bJ {
		bN = bP
		goto aW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s-12)))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = ek
	goto C
aX:
	bW = *(*int32)(unsafe.Add(a, _consts[51]))
	et = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	aH = et + bX*24
	aI = bX
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != 0 {
		goto aZ
	}
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ft != 0 {
		goto a0
	}
a1:
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if fv != 0 {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	Fn422(m, 12716432, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn422(m, 12716448, 131)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn422(m, 12716464, 131)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4566(m, 12717204)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4566(m, 12717248)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn422(m, 12717292, 1729)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		d = e
		goto a
	}
	goto aw
G:
	goto aX
aS:
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = *(*int32)(unsafe.Add(a, uint32(eq+af)))
	if bT == 0 {
		goto e
	}
	bU = bT
	goto aT
aU:
	es = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(es+bV))) = 0
	goto e
f:
	aH = bY
	aI = aI - 1
	goto aY
g:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if fJ&64 == 0 {
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+60))
	al = fL
	aQ = fK * 24
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 0 {
		goto a5
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f)+280))
	if fR == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+104))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+108))
	U = cy
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == cy+fS*24 {
		goto f
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if fT == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	fU = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if fU != f {
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	if fV == 0 {
		goto h
	}
	ao = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 8 {
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(fW+ao)))
	if ap == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if aq == 0 {
		goto i
	}
	if aq&1 != 0 {
		goto a8
	}
	cA = aq
a9:
	m.StepsLeft = b - 1
	Fn4565(m, cA)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		d = e
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if cB&1 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+72)) = 0
i:
	ao = ao + 4
	goto a7
b:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fD != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+312))
	if o == 0 {
		goto g
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fE&64 != 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(o)))
	ct = fF - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4563(m, o)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		d = e
		goto a
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fH&128 != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		d = e
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+312)) = 0
	goto g
aZ:
	bY = aH - 24
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aH-16))))
	if eu == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ev != 0 {
		goto bc
	}
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if cb != 0 {
		goto be
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fc != 2 {
		goto g
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fd&128 != 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+152))
	ff = *(*int32)(unsafe.Add(a, uint32(f)+148))
	ak = ff
	aO = fe * 24
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO != 0 {
		goto bg
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cm == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	T = cm
	aP = fm << 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto b
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	if fn == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	fo = *(*int32)(unsafe.Add(a, uint32(w)))
	cn = fo - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	if cn == 0 {
		goto bi
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if co == 26 {
		goto bj
	}
	cq = w
	cr = co
bk:
	if cr&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4630(m, cq)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		d = e
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 0
	cs = 16
	T = T + cs
	aP = aP - cs
	goto bh
bc:
	P = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if P == 0 {
		goto H
	}
	if P&1 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ag = P
	b0 = P + ey<<4
bm:
	l = ag
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != b0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn4930(m, ag)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		d = e
		goto a
	}
H:
	goto bd
bl:
	ew = *(*int32)(unsafe.Add(a, _consts[2]))
	bZ = ew + P
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if aJ == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	ag = aJ
	b0 = aJ + ex<<4
	goto bm
k:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if eF == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = eG - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 == 0 {
		goto bp
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b7 == 26 {
		goto bq
	}
	b9 = u
	ca = b7
br:
	if ca&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4630(m, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		d = e
		goto a
	}
l:
	l = l + 16
	goto bn
bo:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ez != 10 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL == 0 {
		goto k
	}
	b1 = aK + 24
	if aL&1 != 0 {
		goto bs
	}
	b4 = b1
	b5 = aK + 28
bt:
	ah = b4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b5) <= uint32(ah) {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	eB = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if eB != f {
		goto I
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if (l-ag)>>4 != eC {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3277(m, b1, aM)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		d = e
		goto a
	}
	goto k
bs:
	b2 = aL & -2
	b3 = b2 + 8
	eA = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = b3
	b5 = b3 + eA<<2
	goto bt
I:
	ah = ah + 4
	goto bu
bp:
	m.StepsLeft = b - 1
	Fn4646(m, u)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		d = e
		goto a
	}
	goto l
bq:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if eI&2 == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = b8
	ca = eJ
	goto br
be:
	eL = *(*int32)(unsafe.Add(a, _consts[2]))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+cb)))
	if eM == 0 {
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+176))
	v = *(*int32)(unsafe.Add(a, uint32(eN+eO)))
	if v != 0 {
		goto bv
	}
bw:
	goto b
bv:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cc = 0
	if base.B2i32(Q == cc)|base.B2i32(Q == f+132) == cc {
		goto bx
	}
by:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aj == eZ {
		goto J
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aj
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) < uint32(aj+e0<<4) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
J:
	n = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if n != 0 {
		goto bB
	}
bC:
	fa = *(*int32)(unsafe.Add(a, _consts[2]))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(fa+fb))) = 0
	goto bw
bx:
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	ai = eQ
	aN = eP * 24
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn4563(m, Q)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto by
bE:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	if eR == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(ai)))
	eS = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if f != eS {
		goto bF
	}
bG:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if eU == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	eV = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = eV - 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4646(m, eW)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		d = e
		goto a
	}
m:
	cf = 24
	ai = ai + cf
	aN = aN - cf
	goto bD
bF:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if eT&8 == 0 {
		goto m
	}
	goto bG
bA:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if e1 == 0 {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn4646(m, e3)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		d = e
		goto a
	}
K:
	E = E + 16
	goto bz
bB:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if e5&64 != 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ci = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4563(m, n)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		d = e
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if e8&128 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		d = e
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	goto bC
bH:
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
	goto s
bg:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if fg == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(ak)))
	fh = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if fh != f {
		goto L
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if fi == 0 {
		goto M
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	fj = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = fj - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		goto M
	}
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn4646(m, fk)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		d = e
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
L:
	cl = 24
	ak = ak + cl
	aO = aO - cl
	goto bf
bi:
	m.StepsLeft = b - 1
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		d = e
		goto a
	}
	goto j
bj:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if fq&2 == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = cp
	cr = fr
	goto bk
a0:
	m.StepsLeft = b - 1
	Fn4647(m, 12716400)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4647(m, 12716416)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	goto a3
bb:
	m.StepsLeft = b - 1
	Fn10608(m, o)
	a = m.M
	b = m.StepsLeft
	goto r
a5:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(al+8))))
	if fM == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fN != 2 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if an == 0 {
		goto c
	}
	if an&1 != 0 {
		goto bI
	}
	cv = an
bJ:
	m.StepsLeft = b - 1
	Fn4565(m, cv)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		d = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if cw&1 != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = 0
c:
	cx = 24
	al = al + cx
	aQ = aQ - cx
	goto a4
bI:
	fO = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = *(*int32)(unsafe.Add(a, uint32(fO+an)))
	if cu == 0 {
		goto c
	}
	cv = cu
	goto bJ
bK:
	fQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(fQ+cw))) = 0
	goto c
h:
	U = U + 24
	goto a6
a8:
	fX = *(*int32)(unsafe.Add(a, _consts[2]))
	cz = *(*int32)(unsafe.Add(a, uint32(fX+aq)))
	if cz == 0 {
		goto i
	}
	cA = cz
	goto a9
ba:
	fZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(fZ+cB))) = 0
	goto i
av:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU-16))))
	if f1 != 0 {
		goto bL
	}
bM:
	aV = 24
	ar = ar - aV
	aT = aT + aV
	aU = aU - aV
	goto au
bL:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f2 - 1
	f3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(cF+(f3|f4)<<2))) = f5
	goto bM
ax:
	aW = cI - 4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aW+cJ)))
	if x&1 != 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cK&512 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cK | 512
	f6 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f6 + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	m.StepsLeft = b - 1
	m.T0[f8].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		d = e
		goto a
	}
N:
	cL = aW - 4
	if cL != 0 {
		aW = cL
		goto bN
	}
	goto A
az:
	ga = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if ga == 2721 {
		goto n
	}
	goto aA
bO:
	cQ = 0
	c = e
	h = r
	g = gn
	a0 = Z
	goto u
aB:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cO
	goto bO
X:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	gp = a0 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(gp)
	m.StepsLeft = b - 1
	Fn73(m, 12712716, 1730)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		d = c
		goto a
	}
	goto Y
O:
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	*(*int32)(unsafe.Add(a, _consts[53])) = dq
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	cR = *(*int32)(unsafe.Add(a, _consts[31]))
	gr = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cR
	cS = 24
	cT = gr * cS
	cU = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cV = cU + cT
	as = cV - 12
	a1 = cR*cS - cT
	a2 = cV
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	H = *(*int32)(unsafe.Add(a, _consts[51]))
	cW = *(*int32)(unsafe.Add(a, _consts[54]))
	gx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cW
	cX = 24
	cY = gx * cX
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c0 = cZ + cY
	at = c0 - 12
	a4 = cW*cX - cY
	a5 = c0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 != 0 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[39])) = 4294967296
	goto O
bQ:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if gs != 0 {
		goto bT
	}
bU:
	a3 = 24
	as = as - a3
	a1 = a1 + a3
	a2 = a2 - a3
	goto bP
bT:
	gt = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = gt - 1
	gu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(as+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(cU+(gu|gv)<<2))) = gw
	goto bU
bS:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(a5-16))))
	if gy != 0 {
		goto bV
	}
bW:
	a6 = 24
	at = at - a6
	a4 = a4 + a6
	a5 = a5 - a6
	goto bR
bV:
	gz = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = gz - 1
	gA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(at+4)))
	gC = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(cZ+(gA|gB)<<2))) = gC
	goto bW
ab:
	gE = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	Fn4930(m, au)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		d = c
		goto a
	}
	au = gE
	goto aa
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, _consts[26])) = gG
	m.StepsLeft = b - 1
	Fn4930(m, a7)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		d = c
		goto a
	}
	goto ac
af:
	gI = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, _consts[28])) = gI
	m.StepsLeft = b - 1
	Fn4930(m, a8)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		d = c
		goto a
	}
	goto ae
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, _consts[55]))
	if 12715920 < uint32(dn) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4563(m, 12716100)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4563(m, 12716248)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn419(m, 12716432)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn419(m, 12716448)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn419(m, 12716464)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4563(m, 12716524)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	ho = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn4930(m, ho)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	dp = *(*int32)(unsafe.Add(a, _consts[56]))
	if dp != 12716684 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4563(m, 12717204)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4563(m, 12717248)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		d = c
		goto a
	}
	goto O
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4570(m, p, 1731)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	gM = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn4570(m, gM, 1732)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		d = c
		goto a
	}
	goto t
b0:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = I
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	g1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+20))
	B = g1 + dc*24
	J = dc
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto P
	}
	dd = B - 24
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(B-16))))
	if g2 == 0 {
		goto Q
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[54]))
	if J == g3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	aw = *(*int32)(unsafe.Add(a, uint32(B-4)))
	m.StepsLeft = b - 1
	Fn158(m, dd)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		d = c
		goto a
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if g5&64 != 0 {
		goto R
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	de = g6 - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = de
	if de != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4930(m, aw)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		d = c
		goto a
	}
R:
	g8 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = g8 - 1
	df = 24
	dg = J*df - df
	dh = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(B-8)))
	di = dh + (g9|ha)<<2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dg != dj {
		goto b2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(B-12)))
	*(*int32)(unsafe.Add(a, uint32(di))) = hc
Q:
	B = dd
	J = J - 1
	goto b1
w:
	goto b0
ai:
	c9 = c8
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = c9 + c6
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if db != c5 {
		c9 = db
		goto b3
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z-12)))
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = gZ
	goto x
b4:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = J
	goto t
P:
	goto b4
b2:
	dk = dj
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = dk + dh
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if dm != dg {
		dk = dm
		goto b5
	}
	hb = *(*int32)(unsafe.Add(a, uint32(B-12)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = hb
	goto Q
bX:
	do = dn - 4
	*(*int32)(unsafe.Add(a, _consts[55])) = do
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	hd = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	Fn4563(m, hd)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	hf = *(*int32)(unsafe.Add(a, _consts[55]))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.StepsLeft = b - 1
	Fn4975(m, hg)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		d = c
		goto a
	}
	goto t
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4930(m, dp)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		d = c
		goto a
	}
	goto bZ
V:
	dr = int32(hA)
	m.G0 = d
	ds = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = d + 12
	ba = 0
	du = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if base.B2i32(du == ba)|base.B2i32(dt == ba) == ba {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	if bb != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn10404(m, a9, ds)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	hu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if hu == dt {
		goto b9
	}
	bb = 0
ca:
	goto b7
b9:
	bb = du
	goto ca
b8:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+367)))
	hw = *(*int32)(unsafe.Add(a, uint32(d)+360))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+356))
	ax = ds
	e = d
	bd = bb
	X = hw
	q = hx
	Y = hv
	goto S
}
func Fn3190(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[57]))
	return base.B2i32(a != 0)
}
func Fn5689(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h8, d1, d, d2, c, x, y, d3, h9, ia, ib, ic, d4, aY, d5, aZ int32
	var a0, d6, id, d7, H, a1, ie, a2, d8, a3, a4, d9, ig, ea, I, ih int32
	var a5, eb, a6, a7, ec, ii, ed, J, ij, a8, ee, a9, ba, ef, ik, eg int32
	var K, il, im, in, eh, f, ei, ej, bb, ek, bc, bd, el, io, em, L int32
	var be, en, bf, bg, eo, ip, ep, N, bh, eq, bi, bj, er, iq, es, O int32
	var bk, et, bl, bm, eu, ir, ev, P, bn, ew, bo, bp, ex, is, ey, Q int32
	var bq, ez, br, bs, eA, it, eB, R, bt, eC, bu, bv, eD, iu, eE, S int32
	var bw, eF, bx, by, eG, iv, eH, T, iw, ix, iy, bz, eI, bA, bB, eJ int32
	var iz, eK, U, bC, eL, bD, bE, eM, iA, eN, V, bF, eO, bG, bH, eP int32
	var iB, eQ, W, iC, iD, iE, bI, eR, bJ, bK, eS, iF, eT, X, bL, eU int32
	var bM, bN, eV, iG, eW, Y, bO, eX, bP, bQ, eY, iH, eZ, Z, iI, iJ int32
	var iK, bR, e0, bS, bT, e1, iL, e2, aa, bU, e3, bV, bW, e4, iM, e5 int32
	var ab, bX, e6, bY, bZ, e7, iN, e8, ac, iO, iP, iQ, b0, e9, b1, b2 int32
	var fa, iR, fb, ad, iS, iT, t, iU, iV, ae, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, b3, fc, b4, b5, fd, i8, fe, af, i9, ja int32
	var jb, b6, ff, b7, b8, fg, jc, fh, ag, fi, jd, fj, b9, ah, je, fk int32
	var jf, g, o, jg, fl, jh, ji, jj, ai, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, z, jz, n, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, fm, ca, fn, jN, jO, cb, cc, cd int32
	var fo, jP, fp, A, fq, jQ, fr, jR, q, jS, fs, jT, jU, j, jV, ft int32
	var fu, jW, fv, jX, jY, jZ, j0, j1, j2, j3, fw, aj, j4, fx, ak, j5 int32
	var j6, j7, j8, fy, j9, ce, ka, fz, fA, kb, fB, kc, kd, ke, cf, fC int32
	var kf, fD, cg, kg, fE, fF, kh, fG, ki, kj, kk, kl, fH, ch, fI, al int32
	var km, fJ, ci, kn, ko, kp, am, fK, fL, fM, kq, fN, kr, ks, kt, ku int32
	var cj, fO, ck, cl, fP, kv, fQ, an, B, kw, fR, kx, ky, C, kz, i int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, fS, kK, fT, cm, ao, kL int32
	var fU, kM, u, kN, fV, cn, fW, kO, kP, co, cp, cq, fX, kQ, fY, D int32
	var fZ, kR, cr, kS, p, kT, f0, kU, kV, k, kW, cs, f1, kX, f2, kY int32
	var kZ, k0, k1, k2, k3, k4, f3, ap, k5, f4, aq, k6, k7, k8, k9, f5 int32
	var la, ct, lb, cu, f6, lc, f7, ld, le, lf, cv, cw, lg, cx, lh, li int32
	var lj, f8, cy, lk, cz, f9, ll, ga, lm, ln, lo, lp, gb, ar, cA, gc int32
	var as, lq, gd, cB, lr, ls, lt, at, ge, gf, gg, lu, gh, gi, au, lv int32
	var gj, r, gk, lw, lx, ly, cC, gl, cD, cE, gm, lz, gn, av, lA, cF int32
	var gp, cG, cH, gq, lB, gr, aw, gs, lC, gt, h, lD, lE, cI, gu, cJ int32
	var cK, gv, lF, gw, ax, gx, cL, gy, cM, cN, gz, lG, gA, ay, lH, gB int32
	var lI, cO, gC, cP, cQ, gD, lJ, gE, az, lK, cR, gF, cS, cT, gG, lL int32
	var gH, aA, s, lM, lN, lO, lP, lQ, lR, gI, aB, gJ, lS, gK, gL, v int32
	var gM, gN, cU, gO, lT, E, aC, cV, cW, cX, gP, lU, gQ, gR, gS, cY int32
	var lV, lW, lX, lY, lZ, l2, l3, l4, l5, cZ, gT, c0, c1, gU, l6, gV int32
	var aD, l7, c2, gW, c3, c4, gX, l8, gY, aE, gZ, c5, g0, g1, l, l9 int32
	var ma, mb, mc, md, me, mf, c6, g2, c7, c8, g3, mg, g4, aF, c9, g5 int32
	var da, db, g6, mh, g7, aG, F, mi, mj, mk, ml, G, mm, mn, mo, mp int32
	var mq, mr, ms, mt, mu, mv, g8, mw, g9, mx, aH, dc, my, mz, mA, dd int32
	var mB, mC, mD, mE, mF, de, ha, df, dg, hb, mG, hc, aI, mH, mI, dh int32
	var hd, di, dj, he, mJ, hf, aJ, dk, hg, dl, dm, hh, mK, hi, aK, dn int32
	var hj, do, dp, hk, mL, hl, aL, mM, mN, hm, aM, mO, dq, mP, mQ, mR int32
	var mS, mT, dr, hn, ds, dt, ho, mU, hp, aN, hq, hr, mV, du, hs, dv int32
	var dw, ht, mW, hu, aO, mX, hv, dx, hw, dy, dz, hx, mY, hy, aP, mZ int32
	var dA, hz, dB, dC, hA, m0, hB, aQ, hC, hD, m1, hE, m2, hF, dD, m3 int32
	var dE, m4, dF, hG, dG, dH, hH, m5, hI, aR, m6, dI, hJ, dJ, dK, hK int32
	var m7, hL, aS, hM, m8, m9, na, dL, hN, dM, dN, hO, nb, hP, aT, dO int32
	var nc, dP, nd, ne, hQ, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, dQ, hR, dR, dS, hS, nt, hT, aU, nu, hU, nv, dT, hV int32
	var dU, dV, hW, nw, hX, aV, aW, nx, hY, w, hZ, ny, nz, nA, nB, h0 int32
	var nC, nD, nE, nF, nG, h1, h2, dW, h3, aX, dX, h4, nH, nI, nJ, nK int32
	var nL, e, dY, h5, dZ, h6, nM, nN int32
	var d0, h7 int64
	_, _, _, _, _, _, _, _, _, _ = j7, k8, mo, mt, mC, mH, mQ, m8, nj, nA
	h8 = m.G0
	d1 = h8 - 16
	m.G0 = d1
	d = l0
	d2 = l1
	c = l1
	x = 0
	y = d1
	d3 = l0 + 120
	h9 = l0 + 104
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto aN
	}
aO:
	ic = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch ic - 1 {
	case 0:
		goto aP
	default:
		e = c
	case 2, 3:
		goto aQ
	}
b:
	dY = c
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h5 = *(*int32)(unsafe.Add(b, uint32(dY)+24))
	if h5 != 0 {
		c = h5
		x = e
		goto ap
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(dY)+20))
	if d2 != dZ {
		goto aS
	}
	h6 = 0
aT:
	if h6 != 0 {
		dY = dZ
		goto aR
	}
	if e != 0 {
		goto aU
	}
aq:
	m.G0 = y + 16
	m.StepsLeft = a
	return
aN:
	m.StepsLeft = a - 1
	Fn5434(m, x)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5395(m, x)
	b = m.M
	a = m.StepsLeft
	ib = m.ExcPending
	if ib == 0 {
		goto aO
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1032, 8734465, n, 0)
	b = m.M
	a = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if g != 0 {
		goto aV
	}
aW:
	nK = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[nK].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	e = c
	goto b
ar:
	dX = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if dX == 0 {
		e = aX
		goto b
	}
	h4 = *(*int32)(unsafe.Add(b, uint32(dX)+4))
	if base.B2i32(17 < uint32(h4))|base.B2i32(int32(1)<<(uint(h4)%32)&131168 == 0) != 0 {
		c = dX
		x = aX
		goto ap
	}
	e = aX
	goto b
k:
	aX = 0
	goto ar
d:
	dT = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hV = 8401444
	if dT == hV {
		goto aX
	}
	if dT == 0 {
		goto aY
	}
	dU = dT
	dV = hV
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hW = int32(*(*uint8)(unsafe.Add(b, uint32(dU))))
	nw = int32(*(*uint8)(unsafe.Add(b, uint32(dV))))
	if hW != nw {
		goto a0
	}
	hX = 1
	if hW != 0 {
		dU = dU + hX
		dV = dV + hX
		goto aZ
	}
	aV = 1
l:
	if aV == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aW = Fn5470(m, c, 8443297)
	b = m.M
	a = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if hY != 0 {
		goto a1
	}
a2:
	if aW != 0 {
		goto a3
	}
a4:
	h1 = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if h1 == 0 {
		e = c
		goto b
	}
	h2 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if h2 == 0 {
		e = c
		goto b
	}
	dW = h2 + 48
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h3 = *(*int32)(unsafe.Add(b, uint32(dW)))
	if h3 != 0 {
		dW = h3
		goto a5
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(dW))) = h1
	e = c
	goto b
m:
	dL = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hN = 8553823
	if dL == hN {
		goto a6
	}
	if dL == 0 {
		goto a7
	}
	dM = dL
	dN = hN
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hO = int32(*(*uint8)(unsafe.Add(b, uint32(dM))))
	nb = int32(*(*uint8)(unsafe.Add(b, uint32(dN))))
	if hO != nb {
		goto a9
	}
	hP = 1
	if hO != 0 {
		dM = dM + hP
		dN = dN + hP
		goto a8
	}
	aT = 1
n:
	if aT == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dO = Fn5441(m, c)
	b = m.M
	a = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if dO == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dP = Fn5383(m, dO, y+12)
	b = m.M
	a = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if dP != 0 {
		goto ba
	}
bb:
	nr = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[nr].(func(*base.Module, int32))(m, dO)
	b = m.M
	a = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
as:
	dQ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hR = 8553918
	if dQ == hR {
		goto bc
	}
	if dQ == 0 {
		goto bd
	}
	dR = dQ
	dS = hR
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hS = int32(*(*uint8)(unsafe.Add(b, uint32(dR))))
	nt = int32(*(*uint8)(unsafe.Add(b, uint32(dS))))
	if hS != nt {
		goto bf
	}
	hT = 1
	if hS != 0 {
		dR = dR + hT
		dS = dS + hT
		goto be
	}
	aU = 1
o:
	if aU == 0 {
		goto d
	}
	nu = int32(*(*uint8)(unsafe.Add(b, uint32(d)+33)))
	if nu&2 == 0 {
		goto d
	}
	hU = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1085, 8730257, hU, hU)
	b = m.M
	a = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto d
at:
	m.StepsLeft = a - 1
	Fn5689(m, d, c)
	b = m.M
	a = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mV
	e = 0
	goto b
au:
	m.StepsLeft = a - 1
	m8 = Fn5474(m, c, 8443297, 8762000)
	b = m.M
	a = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto m
aQ:
	hF = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if hF == 0 {
		goto av
	}
	dD = hF
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m3 = int32(*(*uint8)(unsafe.Add(b, uint32(dD))))
	switch m3 {
	case 0:
		goto av
	default:
		goto k
	case 9, 10, 13, 32:
		goto bh
	}
aP:
	d4 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if d4 != 0 {
		goto bi
	}
bj:
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if a1 == 0 {
		e = c
		goto b
	}
	ie = *(*int32)(unsafe.Add(b, uint32(a1)+4))
	if ie != 1 {
		e = c
		goto b
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	d8 = 8553823
	if a2 == d8 {
		goto bk
	}
	if a2 == 0 {
		goto bl
	}
	a3 = a2
	a4 = d8
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	ig = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if d9 != ig {
		goto bn
	}
	ea = 1
	if d9 != 0 {
		a3 = a3 + ea
		a4 = a4 + ea
		goto bm
	}
	I = 1
p:
	if I != 0 {
		goto aw
	}
	ih = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(b, uint32(ih)+8))
	eb = 8537581
	if a5 == eb {
		goto bo
	}
	if a5 == 0 {
		goto bp
	}
	a6 = a5
	a7 = eb
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	ii = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if ec != ii {
		goto br
	}
	ed = 1
	if ec != 0 {
		a6 = a6 + ed
		a7 = a7 + ed
		goto bq
	}
	J = 1
q:
	if J != 0 {
		goto aw
	}
	ij = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(b, uint32(ij)+8))
	ee = 8507108
	if a8 == ee {
		goto bs
	}
	if a8 == 0 {
		goto bt
	}
	a9 = a8
	ba = ee
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(a9))))
	ik = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if ef != ik {
		goto bv
	}
	eg = 1
	if ef != 0 {
		a9 = a9 + eg
		ba = ba + eg
		goto bu
	}
	K = 1
r:
	if K == 0 {
		e = c
		goto b
	}
aw:
	il = *(*int32)(unsafe.Add(b, uint32(c)+20))
	im = *(*int32)(unsafe.Add(b, uint32(il)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1035, 8730546, im, 0)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	e = c
	goto b
bw:
	eh = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if eh != 0 {
		goto bx
	}
by:
	b6 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ff = 8531964
	if b6 == ff {
		goto bz
	}
	if b6 == 0 {
		goto bA
	}
	b7 = b6
	b8 = ff
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	jc = int32(*(*uint8)(unsafe.Add(b, uint32(b8))))
	if fg != jc {
		goto bC
	}
	fh = 1
	if fg != 0 {
		b7 = b7 + fh
		b8 = b8 + fh
		goto bB
	}
	ag = 1
s:
	if ag != 0 {
		goto bD
	}
	cj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	fO = 8562020
	if cj == fO {
		goto bE
	}
	if cj == 0 {
		goto bF
	}
	ck = cj
	cl = fO
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	kv = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if fP != kv {
		goto bH
	}
	fQ = 1
	if fP != 0 {
		ck = ck + fQ
		cl = cl + fQ
		goto bG
	}
	an = 1
t:
	if an != 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g2 = 8418064
	if c6 == g2 {
		goto bJ
	}
	if c6 == 0 {
		goto bK
	}
	c7 = c6
	c8 = g2
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g3 = int32(*(*uint8)(unsafe.Add(b, uint32(c7))))
	mg = int32(*(*uint8)(unsafe.Add(b, uint32(c8))))
	if g3 != mg {
		goto bM
	}
	g4 = 1
	if g3 != 0 {
		c7 = c7 + g4
		c8 = c8 + g4
		goto bL
	}
	aF = 1
u:
	if aF == 0 {
		goto bN
	}
bO:
	m.StepsLeft = a - 1
	F = Fn5470(m, c, 8553823)
	b = m.M
	a = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if mj != 0 {
		goto bP
	}
	mv = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	g8 = Fn5426(m, c, mv, 8553823, F)
	b = m.M
	a = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if g8 != 0 {
		aH = g8
		dc = 0
		goto ax
	}
bQ:
	g9 = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1008, 8729099, F, g9)
	b = m.M
	a = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	aH = g9
	dc = 1
ax:
	m.StepsLeft = a - 1
	Fn5473(m, c, 8553823)
	b = m.M
	a = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[mz].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dd = Fn5470(m, c, 8443297)
	b = m.M
	a = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if dd != 0 {
		goto bR
	}
	de = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ha = 8538757
	if de == ha {
		goto bS
	}
	if de == 0 {
		goto bT
	}
	df = de
	dg = ha
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hb = int32(*(*uint8)(unsafe.Add(b, uint32(df))))
	mG = int32(*(*uint8)(unsafe.Add(b, uint32(dg))))
	if hb != mG {
		goto bV
	}
	hc = 1
	if hb != 0 {
		df = df + hc
		dg = dg + hc
		goto bU
	}
	aI = 1
v:
	if aI == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	mH = Fn5474(m, aH, 8443297, 8762000)
	b = m.M
	a = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto d
bi:
	aY = *(*int32)(unsafe.Add(b, uint32(d4)+8))
	d5 = 8679737
	if aY == d5 {
		goto bW
	}
	if aY == 0 {
		goto bX
	}
	aZ = aY
	a0 = d5
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	id = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if d6 != id {
		goto bZ
	}
	d7 = 1
	if d6 != 0 {
		aZ = aZ + d7
		a0 = a0 + d7
		goto bY
	}
	H = 1
w:
	if H != 0 {
		goto bw
	}
	goto bj
bW:
	H = 1
	goto w
bX:
	H = 0
	goto w
bZ:
	H = 0
	goto w
bk:
	I = 1
	goto p
bl:
	I = 0
	goto p
bn:
	I = 0
	goto p
bo:
	J = 1
	goto q
bp:
	J = 0
	goto q
br:
	J = 0
	goto q
bs:
	K = 1
	goto r
bt:
	K = 0
	goto r
bv:
	K = 0
	goto r
bx:
	f = eh
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ei = *(*int32)(unsafe.Add(b, uint32(f)+24))
	ej = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if ej != 0 {
		goto b1
	}
b2:
	be = *(*int32)(unsafe.Add(b, uint32(f)+8))
	en = 8553823
	if be == en {
		goto b3
	}
	if be == 0 {
		goto b4
	}
	bf = be
	bg = en
b5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eo = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	ip = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	if eo != ip {
		goto b6
	}
	ep = 1
	if eo != 0 {
		bf = bf + ep
		bg = bg + ep
		goto b5
	}
	N = 1
x:
	if N != 0 {
		goto b7
	}
	bz = *(*int32)(unsafe.Add(b, uint32(f)+8))
	eI = 8548588
	if bz == eI {
		goto b8
	}
	if bz == 0 {
		goto b9
	}
	bA = bz
	bB = eI
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	iz = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if eJ != iz {
		goto cb
	}
	eK = 1
	if eJ != 0 {
		bA = bA + eK
		bB = bB + eK
		goto ca
	}
	U = 1
y:
	if U != 0 {
		goto cc
	}
	bI = *(*int32)(unsafe.Add(b, uint32(f)+8))
	eR = 8531906
	if bI == eR {
		goto cd
	}
	if bI == 0 {
		goto ce
	}
	bJ = bI
	bK = eR
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	iF = int32(*(*uint8)(unsafe.Add(b, uint32(bK))))
	if eS != iF {
		goto cg
	}
	eT = 1
	if eS != 0 {
		bJ = bJ + eT
		bK = bK + eT
		goto cf
	}
	X = 1
z:
	if X != 0 {
		goto ch
	}
	bR = *(*int32)(unsafe.Add(b, uint32(f)+8))
	e0 = 8550752
	if bR == e0 {
		goto ci
	}
	if bR == 0 {
		goto cj
	}
	bS = bR
	bT = e0
ck:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	iL = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	if e1 != iL {
		goto cl
	}
	e2 = 1
	if e1 != 0 {
		bS = bS + e2
		bT = bT + e2
		goto ck
	}
	aa = 1
A:
	if aa != 0 {
		goto cm
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	e9 = 8393859
	if b0 == e9 {
		goto cn
	}
	if b0 == 0 {
		goto co
	}
	b1 = b0
	b2 = e9
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	iR = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if fa != iR {
		goto cq
	}
	fb = 1
	if fa != 0 {
		b1 = b1 + fb
		b2 = b2 + fb
		goto cp
	}
	ad = 1
B:
	if ad != 0 {
		goto cr
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	fc = 8443297
	if b3 == fc {
		goto cs
	}
	if b3 == 0 {
		goto ct
	}
	b4 = b3
	b5 = fc
cu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(b4))))
	i8 = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	if fd != i8 {
		goto cv
	}
	fe = 1
	if fd != 0 {
		b4 = b4 + fe
		b5 = b5 + fe
		goto cu
	}
	af = 1
C:
	if af != 0 {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ja = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1113, 8733695, i9, ja)
	b = m.M
	a = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
c:
	if ei != 0 {
		f = ei
		goto b0
	}
	goto by
b1:
	bb = *(*int32)(unsafe.Add(b, uint32(ej)+8))
	ek = 8679737
	if bb == ek {
		goto cw
	}
	if bb == 0 {
		goto cx
	}
	bc = bb
	bd = ek
cy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	el = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	io = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if el != io {
		goto cz
	}
	em = 1
	if el != 0 {
		bc = bc + em
		bd = bd + em
		goto cy
	}
	L = 1
D:
	if L == 0 {
		goto c
	}
	goto b2
cw:
	L = 1
	goto D
cx:
	L = 0
	goto D
cz:
	L = 0
	goto D
b3:
	N = 1
	goto x
b4:
	N = 0
	goto x
b6:
	N = 0
	goto x
b7:
	bh = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eq = 8418064
	if bh == eq {
		goto cA
	}
	if bh == 0 {
		goto cB
	}
	bi = bh
	bj = eq
cC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	iq = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if er != iq {
		goto cD
	}
	es = 1
	if er != 0 {
		bi = bi + es
		bj = bj + es
		goto cC
	}
	O = 1
E:
	if O != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(b, uint32(c)+8))
	et = 8538757
	if bk == et {
		goto cE
	}
	if bk == 0 {
		goto cF
	}
	bl = bk
	bm = et
cG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	ir = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if eu != ir {
		goto cH
	}
	ev = 1
	if eu != 0 {
		bl = bl + ev
		bm = bm + ev
		goto cG
	}
	P = 1
F:
	if P != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ew = 8531931
	if bn == ew {
		goto cI
	}
	if bn == 0 {
		goto cJ
	}
	bo = bn
	bp = ew
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	is = int32(*(*uint8)(unsafe.Add(b, uint32(bp))))
	if ex != is {
		goto cL
	}
	ey = 1
	if ex != 0 {
		bo = bo + ey
		bp = bp + ey
		goto cK
	}
	Q = 1
G:
	if Q != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ez = 8531954
	if bq == ez {
		goto cM
	}
	if bq == 0 {
		goto cN
	}
	br = bq
	bs = ez
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	it = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if eA != it {
		goto cP
	}
	eB = 1
	if eA != 0 {
		br = br + eB
		bs = bs + eB
		goto cO
	}
	R = 1
H:
	if R != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eC = 8507108
	if bt == eC {
		goto cQ
	}
	if bt == 0 {
		goto cR
	}
	bu = bt
	bv = eC
cS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	iu = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if eD != iu {
		goto cT
	}
	eE = 1
	if eD != 0 {
		bu = bu + eE
		bv = bv + eE
		goto cS
	}
	S = 1
I:
	if S != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eF = 8550739
	if bw == eF {
		goto cU
	}
	if bw == 0 {
		goto cV
	}
	bx = bw
	by = eF
cW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	iv = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if eG != iv {
		goto cX
	}
	eH = 1
	if eG != 0 {
		bx = bx + eH
		by = by + eH
		goto cW
	}
	T = 1
J:
	if T != 0 {
		goto c
	}
	iw = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ix = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1034, 8733723, iw, ix)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto c
cA:
	O = 1
	goto E
cB:
	O = 0
	goto E
cD:
	O = 0
	goto E
cE:
	P = 1
	goto F
cF:
	P = 0
	goto F
cH:
	P = 0
	goto F
cI:
	Q = 1
	goto G
cJ:
	Q = 0
	goto G
cL:
	Q = 0
	goto G
cM:
	R = 1
	goto H
cN:
	R = 0
	goto H
cP:
	R = 0
	goto H
cQ:
	S = 1
	goto I
cR:
	S = 0
	goto I
cT:
	S = 0
	goto I
cU:
	T = 1
	goto J
cV:
	T = 0
	goto J
cX:
	T = 0
	goto J
b8:
	U = 1
	goto y
b9:
	U = 0
	goto y
cb:
	U = 0
	goto y
cc:
	bC = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eL = 8537581
	if bC == eL {
		goto cY
	}
	if bC == 0 {
		goto cZ
	}
	bD = bC
	bE = eL
c0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	iA = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if eM != iA {
		goto c1
	}
	eN = 1
	if eM != 0 {
		bD = bD + eN
		bE = bE + eN
		goto c0
	}
	V = 1
K:
	if V != 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eO = 8610482
	if bF == eO {
		goto c2
	}
	if bF == 0 {
		goto c3
	}
	bG = bF
	bH = eO
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	iB = int32(*(*uint8)(unsafe.Add(b, uint32(bH))))
	if eP != iB {
		goto c5
	}
	eQ = 1
	if eP != 0 {
		bG = bG + eQ
		bH = bH + eQ
		goto c4
	}
	W = 1
L:
	if W != 0 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iD = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1034, 8733723, iC, iD)
	b = m.M
	a = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto c
cY:
	V = 1
	goto K
cZ:
	V = 0
	goto K
c1:
	V = 0
	goto K
c2:
	W = 1
	goto L
c3:
	W = 0
	goto L
c5:
	W = 0
	goto L
cd:
	X = 1
	goto z
ce:
	X = 0
	goto z
cg:
	X = 0
	goto z
ch:
	bL = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eU = 8531964
	if bL == eU {
		goto c6
	}
	if bL == 0 {
		goto c7
	}
	bM = bL
	bN = eU
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	iG = int32(*(*uint8)(unsafe.Add(b, uint32(bN))))
	if eV != iG {
		goto c9
	}
	eW = 1
	if eV != 0 {
		bM = bM + eW
		bN = bN + eW
		goto c8
	}
	Y = 1
M:
	if Y != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eX = 8562020
	if bO == eX {
		goto da
	}
	if bO == 0 {
		goto db
	}
	bP = bO
	bQ = eX
dc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	iH = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if eY != iH {
		goto dd
	}
	eZ = 1
	if eY != 0 {
		bP = bP + eZ
		bQ = bQ + eZ
		goto dc
	}
	Z = 1
N:
	if Z != 0 {
		goto c
	}
	iI = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iJ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1034, 8733723, iI, iJ)
	b = m.M
	a = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto c
c6:
	Y = 1
	goto M
c7:
	Y = 0
	goto M
c9:
	Y = 0
	goto M
da:
	Z = 1
	goto N
db:
	Z = 0
	goto N
dd:
	Z = 0
	goto N
ci:
	aa = 1
	goto A
cj:
	aa = 0
	goto A
cl:
	aa = 0
	goto A
cm:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e3 = 8409814
	if bU == e3 {
		goto de
	}
	if bU == 0 {
		goto df
	}
	bV = bU
	bW = e3
dg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	iM = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if e4 != iM {
		goto dh
	}
	e5 = 1
	if e4 != 0 {
		bV = bV + e5
		bW = bW + e5
		goto dg
	}
	ab = 1
O:
	if ab != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e6 = 8550739
	if bX == e6 {
		goto di
	}
	if bX == 0 {
		goto dj
	}
	bY = bX
	bZ = e6
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	iN = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if e7 != iN {
		goto dl
	}
	e8 = 1
	if e7 != 0 {
		bY = bY + e8
		bZ = bZ + e8
		goto dk
	}
	ac = 1
P:
	if ac != 0 {
		goto c
	}
	iO = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iP = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1034, 8733723, iO, iP)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto c
de:
	ab = 1
	goto O
df:
	ab = 0
	goto O
dh:
	ab = 0
	goto O
di:
	ac = 1
	goto P
dj:
	ac = 0
	goto P
dl:
	ac = 0
	goto P
cn:
	ad = 1
	goto B
co:
	ad = 0
	goto B
cq:
	ad = 0
	goto B
cr:
	iS = *(*int32)(unsafe.Add(b, uint32(c)+32))
	iT = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	t = Fn5407(m, iS, iT, 1)
	b = m.M
	a = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	iV = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if iV == 0 {
		goto ay
	}
	m.StepsLeft = a - 1
	ae = Fn5163(m, t)
	b = m.M
	a = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if ae == 0 {
		goto dm
	}
	iZ = *(*int32)(unsafe.Add(b, uint32(ae)))
	if iZ == 0 {
		goto dn
	}
do:
	i2 = *(*int32)(unsafe.Add(b, uint32(ae)+32))
	if i2 != 0 {
		goto dp
	}
dq:
	m.StepsLeft = a - 1
	Fn5152(m, ae)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
ay:
	i6 = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[i6].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto c
dm:
	iX = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1050, 8735411, iX, t)
	b = m.M
	a = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto ay
dn:
	i0 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1118, 8740111, i0, t)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto do
dp:
	i3 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1117, 8746776, i3, t)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto dq
cs:
	af = 1
	goto C
ct:
	af = 0
	goto C
cv:
	af = 0
	goto C
bz:
	ag = 1
	goto s
bA:
	ag = 0
	goto s
bC:
	ag = 0
	goto s
bD:
	m.StepsLeft = a - 1
	fi = Fn5470(m, c, 8443297)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if fi != 0 {
		g = fi
		goto Q
	}
	fj = c
dr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = 0
	ah = *(*int32)(unsafe.Add(b, uint32(fj)+20))
	if ah == b9 {
		g = b9
		goto Q
	}
	je = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	if je != 1 {
		g = b9
		goto Q
	}
	m.StepsLeft = a - 1
	fk = Fn5470(m, ah, 8443297)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if fk == 0 {
		fj = ah
		goto dr
	}
	g = fk
Q:
	m.StepsLeft = a - 1
	o = Fn5470(m, c, 8531906)
	b = m.M
	a = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if o == 0 {
		goto ds
	}
	m.StepsLeft = a - 1
	ai = Fn5163(m, o)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if ai == 0 {
		goto dt
	}
	jq = *(*int32)(unsafe.Add(b, uint32(ai)+32))
	if jq != 0 {
		goto du
	}
	m.StepsLeft = a - 1
	Fn5152(m, ai)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	z = Fn5457(m, jy, c)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5170(m, o, z)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if n == 0 {
		goto dv
	}
	jI = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jI].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if z != 0 {
		goto dw
	}
dx:
	jM = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if jM <= 0 {
		goto az
	}
	fm = 0
	ca = fm
	fn = fm
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jN = *(*int32)(unsafe.Add(b, uint32(d)+108))
	jO = *(*int32)(unsafe.Add(b, uint32(jN+ca)))
	cb = *(*int32)(unsafe.Add(b, uint32(jO)+4))
	if cb == n {
		goto dz
	}
	if cb == 0 {
		goto dA
	}
	if n == 0 {
		goto dB
	}
	cc = cb
	cd = n
dC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	jP = int32(*(*uint8)(unsafe.Add(b, uint32(cd))))
	if fo != jP {
		goto dD
	}
	fp = 1
	if fo != 0 {
		cc = cc + fp
		cd = cd + fp
		goto dC
	}
	A = 1
i:
	if A == 0 {
		goto dE
	}
	fr = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, fr, 1033, 8733469, n, fr)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto h
ds:
	fl = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1052, 8740640, fl, fl)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	ji = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[ji].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	e = c
	goto b
dt:
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1041, 8734385, o, 0)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if g != 0 {
		goto dF
	}
dG:
	jo = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jo].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e = c
	goto b
dF:
	jm = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jm].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto dG
du:
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1041, 8734419, o, 0)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if g != 0 {
		goto dH
	}
dI:
	m.StepsLeft = a - 1
	Fn5152(m, ai)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jv].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	e = c
	goto b
dH:
	js = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[js].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto dI
dv:
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1041, 8734343, o, 0)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if g != 0 {
		goto dJ
	}
dK:
	jE = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jE].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if z == 0 {
		e = c
		goto b
	}
	jG = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jG].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	e = c
	goto b
dJ:
	jC = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jC].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto dK
dw:
	jK = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[jK].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto dx
az:
	m.StepsLeft = a - 1
	q = Fn5688(m, d, n)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if q == 0 {
		goto dL
	}
	jU = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	j = m.T0[jU].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if j == 0 {
		goto dM
	}
	d0 = 0
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = d0
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = d0
	*(*int64)(unsafe.Add(b, uint32(j))) = d0
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = q
	m.StepsLeft = a - 1
	j1 = Fn5022(m, n)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = j1
	*(*int32)(unsafe.Add(b, uint32(j)+20)) = 1
	j3 = *(*int32)(unsafe.Add(b, uint32(d)+60))
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(j))) = j3
	if g == 0 {
		goto R
	}
	if q == 0 {
		goto aA
	}
	fw = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if fw == 0 {
		goto aA
	}
	aj = fw
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	if j4 == 1 {
		goto dO
	}
	fx = *(*int32)(unsafe.Add(b, uint32(aj)+24))
	if fx != 0 {
		aj = fx
		goto dN
	}
aA:
	ak = 0
dP:
	if ak == 0 {
		goto R
	}
	m.StepsLeft = a - 1
	j5 = Fn5468(m, ak, 8443297)
	b = m.M
	a = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 != 0 {
		goto R
	}
	m.StepsLeft = a - 1
	j7 = Fn5474(m, ak, 8443297, g)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
R:
	fy = *(*int32)(unsafe.Add(b, uint32(d)+108))
	if fy != 0 {
		cf = fy
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(d)+100)) = 17179869184
	j9 = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	ce = m.T0[j9].(func(*base.Module, int32) int32)(m, 16)
	b = m.M
	a = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+108)) = ce
	if ce != 0 {
		cf = ce
		goto aB
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fA == fz {
		goto dQ
	}
	fB = fz
dR:
	kc = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = kc + 1
	kd = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5484(m, fA, fB, kd, 18, 0)
	b = m.M
	a = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
aC:
	if q == 0 {
		goto aD
	}
	fI = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if fI == 0 {
		goto aD
	}
	al = fI
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	km = *(*int32)(unsafe.Add(b, uint32(al)+4))
	if km == 1 {
		goto dT
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(al)+24))
	if fJ != 0 {
		al = fJ
		goto dS
	}
aD:
	ci = 0
dU:
	if ci == 0 {
		goto dV
	}
	m.StepsLeft = a - 1
	Fn5689(m, d, ci)
	b = m.M
	a = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if 0 < am {
		goto dW
	}
dX:
	if g != 0 {
		goto dY
	}
dZ:
	kt = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[kt].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = j
	goto d
dz:
	A = 1
	goto i
dA:
	A = 0
	goto i
dB:
	A = 0
	goto i
dD:
	A = 0
	goto i
dE:
	fq = fn + 1
	jQ = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if fq < jQ {
		ca = ca + 4
		fn = fq
		goto dy
	}
	goto az
dL:
	fs = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, fs, 1065, 8735259, n, fs)
	b = m.M
	a = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto h
dM:
	ft = 0
	fu = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fu == ft {
		goto d0
	}
	fv = ft
d1:
	jX = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = jX + 1
	jY = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5484(m, fu, fv, jY, 18, 0)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5402(m, q)
	b = m.M
	a = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	goto h
d0:
	jW = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fv = jW
	goto d1
dO:
	ak = aj
	goto dP
aB:
	fC = *(*int32)(unsafe.Add(b, uint32(d)+100))
	kf = *(*int32)(unsafe.Add(b, uint32(d)+104))
	if kf <= fC {
		goto d2
	}
	fH = cf
	ch = fC
d3:
	*(*int32)(unsafe.Add(b, uint32(fH+ch<<2))) = j
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = ch + 1
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = j
	goto aC
dQ:
	kb = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fB = kb
	goto dR
d2:
	fD = 4
	m.StepsLeft = a - 1
	cg = Fn5513(m, cf, fD, h9, fD)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if cg != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+108)) = cg
		kl = *(*int32)(unsafe.Add(b, uint32(d)+100))
		fH = cg
		ch = kl
		goto d3
	}
	fE = 0
	fF = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fF == fE {
		goto d4
	}
	fG = fE
d5:
	ki = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = ki + 1
	kj = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5484(m, fF, fG, kj, 18, 0)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto aC
d4:
	kh = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fG = kh
	goto d5
dT:
	ci = al
	goto dU
dV:
	kn = *(*int32)(unsafe.Add(b, uint32(d)+68))
	m.StepsLeft = a - 1
	Fn5687(m, d, q, 1022, 8726456, kn, 0)
	b = m.M
	a = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = 0
	goto h
dW:
	fK = 1
	fL = am - fK
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = fL
	fM = *(*int32)(unsafe.Add(b, uint32(d)+108))
	if am != fK {
		goto d6
	}
	fN = 0
d7:
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = fN
	*(*int32)(unsafe.Add(b, uint32(fM+fL<<2))) = 0
	goto dX
d6:
	kq = *(*int32)(unsafe.Add(b, uint32(fM+am<<2-8)))
	fN = kq
	goto d7
dY:
	kr = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[kr].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto dZ
bE:
	an = 1
	goto t
bF:
	an = 0
	goto t
bH:
	an = 0
	goto t
bI:
	m.StepsLeft = a - 1
	B = Fn5470(m, c, 8531906)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if B == 0 {
		goto d8
	}
	ky = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	C = Fn5457(m, ky, c)
	b = m.M
	a = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5170(m, B, C)
	b = m.M
	a = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if i == 0 {
		goto d9
	}
	kG = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[kG].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if C != 0 {
		goto ea
	}
eb:
	m.StepsLeft = a - 1
	fS = Fn5470(m, c, 8443297)
	b = m.M
	a = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if fS != 0 {
		u = fS
		goto S
	}
	fT = c
ec:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = 0
	ao = *(*int32)(unsafe.Add(b, uint32(fT)+20))
	if ao == cm {
		u = cm
		goto S
	}
	kL = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	if kL != 1 {
		u = cm
		goto S
	}
	m.StepsLeft = a - 1
	fU = Fn5470(m, ao, 8443297)
	b = m.M
	a = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if fU == 0 {
		fT = ao
		goto ec
	}
	u = fU
S:
	kN = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if kN <= 0 {
		goto aE
	}
	fV = 0
	cn = fV
	fW = fV
ed:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kO = *(*int32)(unsafe.Add(b, uint32(d)+124))
	kP = *(*int32)(unsafe.Add(b, uint32(kO+cn)))
	co = *(*int32)(unsafe.Add(b, uint32(kP)+4))
	if co == i {
		goto ee
	}
	if co == 0 {
		goto ef
	}
	if i == 0 {
		goto eg
	}
	cp = co
	cq = i
eh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	kQ = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if fX != kQ {
		goto ei
	}
	fY = 1
	if fX != 0 {
		cp = cp + fY
		cq = cq + fY
		goto eh
	}
	D = 1
j:
	if D == 0 {
		goto ej
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, cr, 1044, 8733511, i, cr)
	b = m.M
	a = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	l = cr
e:
	if u != 0 {
		goto ek
	}
el:
	if l == 0 {
		goto em
	}
	me = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[me].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = l
	goto d
d8:
	fR = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1052, 8740692, fR, fR)
	b = m.M
	a = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	e = c
	goto b
d9:
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1041, 8734862, B, 0)
	b = m.M
	a = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[kC].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if C == 0 {
		e = c
		goto b
	}
	kE = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[kE].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	e = c
	goto b
ea:
	kI = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[kI].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto eb
aE:
	m.StepsLeft = a - 1
	p = Fn5688(m, d, i)
	b = m.M
	a = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if p == 0 {
		goto en
	}
	kV = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	k = m.T0[kV].(func(*base.Module, int32) int32)(m, 20)
	b = m.M
	a = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if k == 0 {
		goto eo
	}
	h7 = 0
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = h7
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = h7
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = p
	m.StepsLeft = a - 1
	k2 = Fn5022(m, i)
	b = m.M
	a = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = k2
	k4 = *(*int32)(unsafe.Add(b, uint32(d)+64))
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = k
	*(*int32)(unsafe.Add(b, uint32(k))) = k4
	if u == 0 {
		goto T
	}
	if p == 0 {
		goto aF
	}
	f3 = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if f3 == 0 {
		goto aF
	}
	ap = f3
ep:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k5 = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	if k5 == 1 {
		goto eq
	}
	f4 = *(*int32)(unsafe.Add(b, uint32(ap)+24))
	if f4 != 0 {
		ap = f4
		goto ep
	}
aF:
	aq = 0
er:
	if aq == 0 {
		goto T
	}
	m.StepsLeft = a - 1
	k6 = Fn5468(m, aq, 8443297)
	b = m.M
	a = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	k8 = Fn5474(m, aq, 8443297, u)
	b = m.M
	a = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
T:
	f5 = *(*int32)(unsafe.Add(b, uint32(d)+124))
	if f5 != 0 {
		cv = f5
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(d)+116)) = 17179869184
	la = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	ct = m.T0[la].(func(*base.Module, int32) int32)(m, 16)
	b = m.M
	a = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+124)) = ct
	if ct != 0 {
		cv = ct
		goto aG
	}
	cu = 0
	f6 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f6 == cu {
		goto es
	}
	f7 = cu
et:
	ld = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = ld + 1
	le = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5484(m, f6, f7, le, 18, 0)
	b = m.M
	a = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	l = cu
	goto e
ee:
	D = 1
	goto j
ef:
	D = 0
	goto j
eg:
	D = 0
	goto j
ei:
	D = 0
	goto j
ej:
	fZ = fW + 1
	kR = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if fZ < kR {
		cn = cn + 4
		fW = fZ
		goto ed
	}
	goto aE
en:
	f0 = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1065, 8735259, i, f0)
	b = m.M
	a = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	l = f0
	goto e
eo:
	cs = 0
	f1 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f1 == cs {
		goto eu
	}
	f2 = cs
ev:
	kY = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = kY + 1
	kZ = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5484(m, f1, f2, kZ, 18, 0)
	b = m.M
	a = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5402(m, p)
	b = m.M
	a = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	l = cs
	goto e
eu:
	kX = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f2 = kX
	goto ev
eq:
	aq = ap
	goto er
aG:
	cw = *(*int32)(unsafe.Add(b, uint32(d)+116))
	lg = *(*int32)(unsafe.Add(b, uint32(d)+128))
	if lg <= cw {
		goto ew
	}
	lj = *(*int32)(unsafe.Add(b, uint32(d3)))
	if lj <= cw {
		goto ex
	}
	gb = cv
	ar = cw
ey:
	*(*int32)(unsafe.Add(b, uint32(gb+ar<<2))) = k
	*(*int32)(unsafe.Add(b, uint32(d)+116)) = ar + 1
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = k
	cA = 0
	if ar < cA {
		l = cA
		goto e
	}
	if p == 0 {
		goto aH
	}
	gc = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if gc == 0 {
		goto aH
	}
	as = gc
ez:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lq = *(*int32)(unsafe.Add(b, uint32(as)+4))
	if lq == 1 {
		goto eA
	}
	gd = *(*int32)(unsafe.Add(b, uint32(as)+24))
	if gd != 0 {
		as = gd
		goto ez
	}
aH:
	cB = 0
eB:
	if cB == 0 {
		goto eC
	}
	m.StepsLeft = a - 1
	Fn5689(m, d, cB)
	b = m.M
	a = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if 0 < at {
		goto eD
	}
eE:
	if p == 0 {
		goto aI
	}
	gi = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if gi == 0 {
		goto aI
	}
	au = gi
eF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lv = *(*int32)(unsafe.Add(b, uint32(au)+4))
	if lv == 1 {
		goto eG
	}
	gj = *(*int32)(unsafe.Add(b, uint32(au)+24))
	if gj != 0 {
		au = gj
		goto eF
	}
aI:
	r = 0
eH:
	if r == 0 {
		goto eI
	}
	lx = *(*int32)(unsafe.Add(b, uint32(r)+36))
	if lx == 0 {
		goto U
	}
	ly = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if ly != 1 {
		goto U
	}
	cC = *(*int32)(unsafe.Add(b, uint32(r)+8))
	gl = 8476090
	if cC == gl {
		goto eJ
	}
	if cC == 0 {
		goto eK
	}
	cD = cC
	cE = gl
eL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gm = int32(*(*uint8)(unsafe.Add(b, uint32(cD))))
	lz = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	if gm != lz {
		goto eM
	}
	gn = 1
	if gm != 0 {
		cD = cD + gn
		cE = cE + gn
		goto eL
	}
	av = 1
V:
	if av == 0 {
		goto U
	}
	lA = *(*int32)(unsafe.Add(b, uint32(r)+36))
	cF = *(*int32)(unsafe.Add(b, uint32(lA)+8))
	gp = 8679737
	if cF == gp {
		goto eN
	}
	if cF == 0 {
		goto eO
	}
	cG = cF
	cH = gp
eP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(cG))))
	lB = int32(*(*uint8)(unsafe.Add(b, uint32(cH))))
	if gq != lB {
		goto eQ
	}
	gr = 1
	if gq != 0 {
		cG = cG + gr
		cH = cH + gr
		goto eP
	}
	aw = 1
W:
	if aw != 0 {
		goto eR
	}
U:
	gs = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1038, 8737002, i, gs)
	b = m.M
	a = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	l = gs
	goto e
es:
	lc = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f7 = lc
	goto et
ew:
	cx = 0
	lh = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	Fn5687(m, d, lh, 1065, 8744625, cx, cx)
	b = m.M
	a = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	l = cx
	goto e
ex:
	f8 = 4
	m.StepsLeft = a - 1
	cy = Fn5513(m, cv, f8, d3, f8)
	b = m.M
	a = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if cy != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+124)) = cy
		lp = *(*int32)(unsafe.Add(b, uint32(d)+116))
		gb = cy
		ar = lp
		goto ey
	}
	cz = 0
	f9 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f9 == cz {
		goto eS
	}
	ga = cz
eT:
	lm = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = lm + 1
	ln = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5484(m, f9, ga, ln, 18, 0)
	b = m.M
	a = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	l = cz
	goto e
eS:
	ll = *(*int32)(unsafe.Add(b, uint32(d)+4))
	ga = ll
	goto eT
eA:
	cB = as
	goto eB
eC:
	lr = *(*int32)(unsafe.Add(b, uint32(d)+68))
	m.StepsLeft = a - 1
	Fn5687(m, d, p, 1022, 8726456, lr, 0)
	b = m.M
	a = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 0
	l = cA
	goto e
eD:
	ge = 1
	gf = at - ge
	*(*int32)(unsafe.Add(b, uint32(d)+116)) = gf
	gg = *(*int32)(unsafe.Add(b, uint32(d)+124))
	if at != ge {
		goto eU
	}
	gh = 0
eV:
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = gh
	*(*int32)(unsafe.Add(b, uint32(gg+gf<<2))) = 0
	goto eE
eU:
	lu = *(*int32)(unsafe.Add(b, uint32(gg+at<<2-8)))
	gh = lu
	goto eV
eG:
	r = au
	goto eH
eI:
	gk = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1022, 8732430, i, gk)
	b = m.M
	a = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	l = gk
	goto e
eR:
	gt = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if gt != 0 {
		goto eW
	}
eX:
	l = k
	goto e
eJ:
	av = 1
	goto V
eK:
	av = 0
	goto V
eM:
	av = 0
	goto V
eN:
	aw = 1
	goto W
eO:
	aw = 0
	goto W
eQ:
	aw = 0
	goto W
eW:
	h = gt
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lD = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if lD == 0 {
		goto g
	}
	lE = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if lE != 1 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gu = 8409814
	if cI == gu {
		goto eY
	}
	if cI == 0 {
		goto eZ
	}
	cJ = cI
	cK = gu
e0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	lF = int32(*(*uint8)(unsafe.Add(b, uint32(cK))))
	if gv != lF {
		goto e1
	}
	gw = 1
	if gv != 0 {
		cJ = cJ + gw
		cK = cK + gw
		goto e0
	}
	ax = 1
X:
	gx = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if ax != 0 {
		goto e2
	}
	gB = gx
e3:
	if gB == 0 {
		goto g
	}
	lI = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if lI != 1 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gC = 8550739
	if cO == gC {
		goto e4
	}
	if cO == 0 {
		goto e5
	}
	cP = cO
	cQ = gC
e6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gD = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	lJ = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if gD != lJ {
		goto e7
	}
	gE = 1
	if gD != 0 {
		cP = cP + gE
		cQ = cQ + gE
		goto e6
	}
	az = 1
Y:
	if az == 0 {
		goto f
	}
	lK = *(*int32)(unsafe.Add(b, uint32(h)+36))
	cR = *(*int32)(unsafe.Add(b, uint32(lK)+8))
	gF = 8679737
	if cR == gF {
		goto e8
	}
	if cR == 0 {
		goto e9
	}
	cS = cR
	cT = gF
fa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gG = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	lL = int32(*(*uint8)(unsafe.Add(b, uint32(cT))))
	if gG != lL {
		goto fb
	}
	gH = 1
	if gG != 0 {
		cS = cS + gH
		cT = cT + gH
		goto fa
	}
	aA = 1
Z:
	if aA == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn5470(m, h, 8553823)
	b = m.M
	a = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if s != 0 {
		goto fc
	}
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1053, 8741504, i, 0)
	b = m.M
	a = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
f:
	l4 = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if l4 == 0 {
		goto g
	}
	l5 = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if l5 != 1 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gT = 8401444
	if cZ == gT {
		goto fd
	}
	if cZ == 0 {
		goto fe
	}
	c0 = cZ
	c1 = gT
ff:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gU = int32(*(*uint8)(unsafe.Add(b, uint32(c0))))
	l6 = int32(*(*uint8)(unsafe.Add(b, uint32(c1))))
	if gU != l6 {
		goto fg
	}
	gV = 1
	if gU != 0 {
		c0 = c0 + gV
		c1 = c1 + gV
		goto ff
	}
	aD = 1
aa:
	if aD == 0 {
		goto g
	}
	l7 = *(*int32)(unsafe.Add(b, uint32(h)+36))
	c2 = *(*int32)(unsafe.Add(b, uint32(l7)+8))
	gW = 8679737
	if c2 == gW {
		goto fh
	}
	if c2 == 0 {
		goto fi
	}
	c3 = c2
	c4 = gW
fj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gX = int32(*(*uint8)(unsafe.Add(b, uint32(c3))))
	l8 = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	if gX != l8 {
		goto fk
	}
	gY = 1
	if gX != 0 {
		c3 = c3 + gY
		c4 = c4 + gY
		goto fj
	}
	aE = 1
ab:
	if aE == 0 {
		goto g
	}
	gZ = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if gZ != 0 {
		h = gZ
		goto aJ
	}
g:
	c5 = h
fl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g0 = *(*int32)(unsafe.Add(b, uint32(c5)+24))
	if g0 != 0 {
		h = g0
		goto aJ
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(c5)+20))
	if g1 != c {
		c5 = g1
		goto fl
	}
	goto eX
eY:
	ax = 1
	goto X
eZ:
	ax = 0
	goto X
e1:
	ax = 0
	goto X
fc:
	gI = 0
	if s == gI {
		goto ac
	}
	aB = gI
fm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gJ = s + aB
	lS = int32(*(*uint8)(unsafe.Add(b, uint32(gJ))))
	gK = lS - 9
	gL = 0
	if base.B2i32(23 < uint32(gK))|base.B2i32(int32(1)<<(uint(gK)%32)&8388627 == gL) == gL {
		goto fn
	}
	if aB == 0 {
		goto fo
	}
	E = s
	aC = gJ
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	switch cV {
	case 0:
		cY = E
		goto ad
	default:
		gQ = cV
		gR = aC
	case 9, 10, 13, 32:
		goto fq
	}
fr:
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(gQ)
	gS = 1
	E = E + gS
	aC = gR + gS
	goto fp
fs:
	lO = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	lP = Fn5727(m, lO, 0)
	b = m.M
	a = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if lP != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1107, 8736828, i, 0)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto f
e2:
	cL = *(*int32)(unsafe.Add(b, uint32(gx)+8))
	gy = 8679737
	if cL == gy {
		goto ft
	}
	if cL == 0 {
		goto fu
	}
	cM = cL
	cN = gy
fv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gz = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	lG = int32(*(*uint8)(unsafe.Add(b, uint32(cN))))
	if gz != lG {
		goto fw
	}
	gA = 1
	if gz != 0 {
		cM = cM + gA
		cN = cN + gA
		goto fv
	}
	ay = 1
ae:
	if ay != 0 {
		goto fs
	}
	lH = *(*int32)(unsafe.Add(b, uint32(h)+36))
	gB = lH
	goto e3
ft:
	ay = 1
	goto ae
fu:
	ay = 0
	goto ae
fw:
	ay = 0
	goto ae
e4:
	az = 1
	goto Y
e5:
	az = 0
	goto Y
e7:
	az = 0
	goto Y
e8:
	aA = 1
	goto Z
e9:
	aA = 0
	goto Z
fb:
	aA = 0
	goto Z
fx:
	lW = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	lX = Fn5727(m, lW, s)
	b = m.M
	a = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		goto fy
	}
fz:
	l2 = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	goto f
ac:
	goto fx
fn:
	aB = aB + 1
	goto fm
ad:
	lV = 0
	*(*uint8)(unsafe.Add(b, uint32(cY))) = uint8(lV)
	goto ac
fo:
	v = s
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gM = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	switch gM {
	case 0:
		goto ac
	default:
	case 9, 10, 13, 32:
		goto fA
	}
	v = v + 1
	goto aK
fA:
	gN = gM
	cU = v
fB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch gN & 255 {
	case 0:
		cY = v
		goto ad
	default:
	case 9, 10, 13, 32:
		goto fC
	}
	v = cU
	goto aK
fC:
	gO = cU + 1
	lT = int32(*(*uint8)(unsafe.Add(b, uint32(gO))))
	gN = lT
	cU = gO
	goto fB
fq:
	cW = cV
	cX = aC
fD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch cW & 255 {
	case 0:
		cY = E
		goto ad
	default:
		gQ = cW
		gR = cX
		goto fr
	case 9, 10, 13, 32:
	}
	gP = cX + 1
	lU = int32(*(*uint8)(unsafe.Add(b, uint32(gP))))
	cW = lU
	cX = gP
	goto fD
fy:
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1013, 8736893, i, s)
	b = m.M
	a = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto fz
fd:
	aD = 1
	goto aa
fe:
	aD = 0
	goto aa
fg:
	aD = 0
	goto aa
fh:
	aE = 1
	goto ab
fi:
	aE = 0
	goto ab
fk:
	aE = 0
	goto ab
ek:
	l9 = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[l9].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto el
em:
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1043, 8734900, i, 0)
	b = m.M
	a = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[mc].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	e = c
	goto b
fE:
	dh = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hd = 8553823
	if dh == hd {
		goto fF
	}
	if dh == 0 {
		goto fG
	}
	di = dh
	dj = hd
fH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	he = int32(*(*uint8)(unsafe.Add(b, uint32(di))))
	mJ = int32(*(*uint8)(unsafe.Add(b, uint32(dj))))
	if he != mJ {
		goto fI
	}
	hf = 1
	if he != 0 {
		di = di + hf
		dj = dj + hf
		goto fH
	}
	aJ = 1
af:
	if aJ != 0 {
		goto aL
	}
	dk = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hg = 8553918
	if dk == hg {
		goto fJ
	}
	if dk == 0 {
		goto fK
	}
	dl = dk
	dm = hg
fL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hh = int32(*(*uint8)(unsafe.Add(b, uint32(dl))))
	mK = int32(*(*uint8)(unsafe.Add(b, uint32(dm))))
	if hh != mK {
		goto fM
	}
	hi = 1
	if hh != 0 {
		dl = dl + hi
		dm = dm + hi
		goto fL
	}
	aK = 1
ag:
	if aK != 0 {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hj = 8537581
	if dn == hj {
		goto fN
	}
	if dn == 0 {
		goto fO
	}
	do = dn
	dp = hj
fP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hk = int32(*(*uint8)(unsafe.Add(b, uint32(do))))
	mL = int32(*(*uint8)(unsafe.Add(b, uint32(dp))))
	if hk != mL {
		goto fQ
	}
	hl = 1
	if hk != 0 {
		do = do + hl
		dp = dp + hl
		goto fP
	}
	aL = 1
ah:
	if aL == 0 {
		goto fR
	}
aL:
	m.StepsLeft = a - 1
	mM = Fn5468(m, c, 8443297)
	b = m.M
	a = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if mM != 0 {
		goto m
	}
	hm = c
fS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = *(*int32)(unsafe.Add(b, uint32(hm)+20))
	if aM == 0 {
		goto au
	}
	mO = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	if mO != 1 {
		goto au
	}
	m.StepsLeft = a - 1
	dq = Fn5470(m, aM, 8443297)
	b = m.M
	a = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if dq == 0 {
		hm = aM
		goto fS
	}
	m.StepsLeft = a - 1
	mQ = Fn5474(m, c, 8443297, dq)
	b = m.M
	a = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[mS].(func(*base.Module, int32))(m, dq)
	b = m.M
	a = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto m
bJ:
	aF = 1
	goto u
bK:
	aF = 0
	goto u
bM:
	aF = 0
	goto u
bN:
	c9 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g5 = 8538757
	if c9 == g5 {
		goto fT
	}
	if c9 == 0 {
		goto fU
	}
	da = c9
	db = g5
fV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g6 = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	mh = int32(*(*uint8)(unsafe.Add(b, uint32(db))))
	if g6 != mh {
		goto fW
	}
	g7 = 1
	if g6 != 0 {
		da = da + g7
		db = db + g7
		goto fV
	}
	aG = 1
ai:
	if aG == 0 {
		goto fE
	}
	goto bO
fT:
	aG = 1
	goto ai
fU:
	aG = 0
	goto ai
fW:
	aG = 0
	goto ai
bP:
	mk = *(*int32)(unsafe.Add(b, uint32(c)+32))
	ml = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	G = Fn5414(m, mk, ml, 8553823, 0)
	b = m.M
	a = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if G == 0 {
		goto bQ
	}
	mn = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	mo = Fn5430(m, mn, G)
	b = m.M
	a = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(b, uint32(G)+32))
	m.StepsLeft = a - 1
	mr = Fn5404(m, mq, F)
	b = m.M
	a = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	mt = Fn5432(m, G, mr)
	b = m.M
	a = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	aH = G
	dc = 0
	goto ax
bR:
	if dc == 0 {
		goto fX
	}
fY:
	mE = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[mE].(func(*base.Module, int32))(m, dd)
	b = m.M
	a = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto d
fX:
	m.StepsLeft = a - 1
	mC = Fn5474(m, aH, 8443297, dd)
	b = m.M
	a = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto fY
bS:
	aI = 1
	goto v
bT:
	aI = 0
	goto v
bV:
	aI = 0
	goto v
fR:
	dr = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hn = 8410568
	if dr == hn {
		goto fZ
	}
	if dr == 0 {
		goto f0
	}
	ds = dr
	dt = hn
f1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ho = int32(*(*uint8)(unsafe.Add(b, uint32(ds))))
	mU = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	if ho != mU {
		goto f2
	}
	hp = 1
	if ho != 0 {
		ds = ds + hp
		dt = dt + hp
		goto f1
	}
	aN = 1
aj:
	hq = 0
	if base.B2i32(aN == hq)|base.B2i32(d2 == c) == hq {
		goto f3
	}
	dA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hz = 8553828
	if dA == hz {
		goto f4
	}
	if dA == 0 {
		goto f5
	}
	dB = dA
	dC = hz
f6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(dB))))
	m0 = int32(*(*uint8)(unsafe.Add(b, uint32(dC))))
	if hA != m0 {
		goto f7
	}
	hB = 1
	if hA != 0 {
		dB = dB + hB
		dC = dC + hB
		goto f6
	}
	aQ = 1
ak:
	if aQ == 0 {
		goto d
	}
	hC = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if hC&256 != 0 {
		goto f8
	}
	if hC&512 == 0 {
		goto d
	}
	hE = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1084, 8730207, hE, hE)
	b = m.M
	a = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto d
fF:
	aJ = 1
	goto af
fG:
	aJ = 0
	goto af
fI:
	aJ = 0
	goto af
fJ:
	aK = 1
	goto ag
fK:
	aK = 0
	goto ag
fM:
	aK = 0
	goto ag
fN:
	aL = 1
	goto ah
fO:
	aL = 0
	goto ah
fQ:
	aL = 0
	goto ah
fZ:
	aN = 1
	goto aj
f0:
	aN = 0
	goto aj
f2:
	aN = 0
	goto aj
f3:
	hr = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if hr == 0 {
		goto d
	}
	mV = *(*int32)(unsafe.Add(b, uint32(d)+32))
	du = *(*int32)(unsafe.Add(b, uint32(hr)+8))
	hs = 8553828
	if du == hs {
		goto f9
	}
	if du == 0 {
		goto ga
	}
	dv = du
	dw = hs
gb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ht = int32(*(*uint8)(unsafe.Add(b, uint32(dv))))
	mW = int32(*(*uint8)(unsafe.Add(b, uint32(dw))))
	if ht != mW {
		goto gc
	}
	hu = 1
	if ht != 0 {
		dv = dv + hu
		dw = dw + hu
		goto gb
	}
	aO = 1
al:
	if aO != 0 {
		goto gd
	}
	hv = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if hv == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(b, uint32(hv)+8))
	hw = 8553918
	if dx == hw {
		goto ge
	}
	if dx == 0 {
		goto gf
	}
	dy = dx
	dz = hw
gg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hx = int32(*(*uint8)(unsafe.Add(b, uint32(dy))))
	mY = int32(*(*uint8)(unsafe.Add(b, uint32(dz))))
	if hx != mY {
		goto gh
	}
	hy = 1
	if hx != 0 {
		dy = dy + hy
		dz = dz + hy
		goto gg
	}
	aP = 1
am:
	if aP == 0 {
		goto d
	}
	mZ = *(*int32)(unsafe.Add(b, uint32(d)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mZ | 512
	goto at
f9:
	aO = 1
	goto al
ga:
	aO = 0
	goto al
gc:
	aO = 0
	goto al
gd:
	mX = *(*int32)(unsafe.Add(b, uint32(d)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mX | 256
	goto at
ge:
	aP = 1
	goto am
gf:
	aP = 0
	goto am
gh:
	aP = 0
	goto am
f4:
	aQ = 1
	goto ak
f5:
	aQ = 0
	goto ak
f7:
	aQ = 0
	goto ak
f8:
	hD = 0
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1066, 8730156, hD, hD)
	b = m.M
	a = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto d
av:
	dE = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if dE == 0 {
		e = c
		goto b
	}
	m4 = *(*int32)(unsafe.Add(b, uint32(dE)+4))
	if m4 != 1 {
		e = c
		goto b
	}
	dF = *(*int32)(unsafe.Add(b, uint32(dE)+8))
	hG = 8537581
	if dF == hG {
		goto gi
	}
	if dF == 0 {
		goto gj
	}
	dG = dF
	dH = hG
gk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hH = int32(*(*uint8)(unsafe.Add(b, uint32(dG))))
	m5 = int32(*(*uint8)(unsafe.Add(b, uint32(dH))))
	if hH != m5 {
		goto gl
	}
	hI = 1
	if hH != 0 {
		dG = dG + hI
		dH = dH + hI
		goto gk
	}
	aR = 1
an:
	if aR != 0 {
		goto k
	}
	m6 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	dI = *(*int32)(unsafe.Add(b, uint32(m6)+8))
	hJ = 8507108
	if dI == hJ {
		goto gm
	}
	if dI == 0 {
		goto gn
	}
	dJ = dI
	dK = hJ
gp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(dJ))))
	m7 = int32(*(*uint8)(unsafe.Add(b, uint32(dK))))
	if hK != m7 {
		goto gq
	}
	hL = 1
	if hK != 0 {
		dJ = dJ + hL
		dK = dK + hL
		goto gp
	}
	aS = 1
ao:
	if aS != 0 {
		goto gr
	}
	hM = c
gs:
	aX = hM
	goto ar
bh:
	dD = dD + 1
	goto bg
gi:
	aR = 1
	goto an
gj:
	aR = 0
	goto an
gl:
	aR = 0
	goto an
gm:
	aS = 1
	goto ao
gn:
	aS = 0
	goto ao
gq:
	aS = 0
	goto ao
gr:
	hM = 0
	goto gs
a6:
	aT = 1
	goto n
a7:
	aT = 0
	goto n
a9:
	aT = 0
	goto n
ba:
	ne = *(*int32)(unsafe.Add(b, uint32(y)+12))
	m.StepsLeft = a - 1
	hQ = Fn5465(m, c, ne)
	b = m.M
	a = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if hQ == 0 {
		goto gt
	}
	ni = *(*int32)(unsafe.Add(b, uint32(hQ)+8))
	m.StepsLeft = a - 1
	nj = Fn5474(m, c, 8443297, ni)
	b = m.M
	a = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5458(m, c, dP)
	b = m.M
	a = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
gu:
	nm = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[nm].(func(*base.Module, int32))(m, dP)
	b = m.M
	a = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(b, uint32(y)+12))
	np = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[np].(func(*base.Module, int32))(m, no)
	b = m.M
	a = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto bb
gt:
	ng = *(*int32)(unsafe.Add(b, uint32(y)+12))
	m.StepsLeft = a - 1
	Fn5687(m, d, c, 1097, 8732666, ng, 0)
	b = m.M
	a = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto gu
bc:
	aU = 1
	goto o
bd:
	aU = 0
	goto o
bf:
	aU = 0
	goto o
aX:
	aV = 1
	goto l
aY:
	aV = 0
	goto l
a0:
	aV = 0
	goto l
a1:
	w = hY
	hZ = c
gv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aW == 0 {
		goto aM
	}
	m.StepsLeft = a - 1
	ny = Fn5468(m, w, 8443297)
	b = m.M
	a = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny != 0 {
		goto aM
	}
	m.StepsLeft = a - 1
	nA = Fn5474(m, w, 8443297, aW)
	b = m.M
	a = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
aM:
	h0 = *(*int32)(unsafe.Add(b, uint32(w)+24))
	m.StepsLeft = a - 1
	Fn5434(m, w)
	b = m.M
	a = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	nD = Fn5427(m, hZ, w)
	b = m.M
	a = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if h0 != 0 {
		w = h0
		hZ = nD
		goto gv
	}
	goto a2
a3:
	nF = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[nF].(func(*base.Module, int32))(m, aW)
	b = m.M
	a = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto a4
aV:
	nI = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	m.T0[nI].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto aW
aS:
	h6 = dZ
	goto aT
aU:
	m.StepsLeft = a - 1
	Fn5434(m, e)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5395(m, e)
	b = m.M
	a = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	goto aq
	goto aq
}
func Fn5754(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, ay, b8, eC, F, b9, ba, bb, ca, bc, eD, bd, az, eE, eF, N int32
	var O, eG, cb, eH, eI, eJ, aa, eK, eL, eM, cc, eN, cd, ce, cf, eO int32
	var cg, ch, eP, eQ, be, eR, ci, cj, ck, cl, cm, cn, c, aA, i, bf int32
	var C, j, w, eS, bg, eT, eU, eV, eW, eX, eY, eZ, bh, e0, co, bi int32
	var cp, bj, bk, cq, e1, cr, aB, e2, e3, bl, cs, bm, bn, ct, e4, cu int32
	var aC, e5, e6, cv, e7, T, e8, cw, cx, ab, e9, fa, cy, fb, fc, bo int32
	var cz, fd, bp, fe, ff, bq, br, aD, fg, fh, bs, fi, fj, cA, ac, cB int32
	var fk, ad, cC, cD, cE, fl, fm, x, fn, cF, fo, cG, r, cH, cI, aE int32
	var fp, aF, bt, fq, fr, bu, cJ, fs, ft, fu, fv, fw, cK, cL, cM, cN int32
	var cO, cP, cQ, bv, fx, fy, fz, cR, fA, fB, fC, fD, fE, fF, v, bw int32
	var fG, fH, cS, cT, cU, fI, fJ, U, fK, fL, fM, fN, cV, fO, fP, fQ int32
	var fR, fS, fT, fU, ae, bx, fV, cW, by, aG, fW, fX, fY, fZ, f0, cX int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, aH, ga, gb, gc, gd, y, z int32
	var A, cY, cZ, ge, bz, gf, gg, gh, gi, c0, gj, c1, gk, gl, V, B int32
	var gm, bA, gn, gp, gq, gr, gs, gt, aI, c2, c3, c4, c5, c6, bB, gu int32
	var gv, gw, c7, gx, gy, c8, c9, gz, gA, gB, gC, da, gD, gE, gF, bC int32
	var db, G, dc, gG, aJ, gH, gI, gJ, gK, gL, gM, dd, de, gN, aK, df int32
	var dg, dh, gO, di, dj, gP, P, gQ, gR, W, aL, gS, bD, e, D, H int32
	var I, J, K, gT, dk, gU, dl, aM, dm, dn, do, gV, dp, dq, gW, bE int32
	var gX, aN, af, gY, dr, gZ, g0, g1, aO, ds, dt, du, dv, dw, bF, g2 int32
	var g3, g4, dx, g5, g6, dy, dz, g7, g8, g9, ha, s, X, bG, hb, hc int32
	var dA, bH, dB, hd, dC, dD, dE, dF, Y, he, aP, f, g, d, l, h int32
	var dG, u, hf, hg, dH, hh, hi, ag, hj, aQ, hk, bI, bJ, dI, hl, dJ int32
	var ah, dK, hm, aR, aS, bK, bL, dL, hn, dM, ai, dN, ho, dO, aT, hp int32
	var aU, hq, aV, hr, bM, bN, dP, hs, dQ, aj, dR, ht, ak, hu, aW, hv int32
	var bO, bP, dS, hw, dT, al, am, dU, bQ, bR, bS, dV, hx, dW, an, dX int32
	var dY, Q, ao, hy, aX, hz, bT, bU, dZ, hA, d0, ap, d1, hB, aY, aZ int32
	var bV, bW, d2, hC, d3, aq, hD, d4, d5, bX, hE, hF, ar, E, d6, d7 int32
	var L, t, hG, a0, hH, a1, hI, bY, bZ, d8, hJ, d9, as, ea, hK, a2 int32
	var a3, b0, b1, eb, hL, ec, at, hM, ed, b2, hN, ee, hO, ef, eg, b3 int32
	var hP, eh, hQ, a4, au, a5, ei, hR, ej, hS, a6, a7, b4, b5, ek, hT int32
	var el, av, hU, k, n, o, p, q, em, hV, a8, en, eo, hW, ep, hX int32
	var eq, hY, hZ, h0, h1, er, a9, b6, es, h2, aw, h3, h4, h5, h6, et int32
	var ax, h7, h8, h9, eu, ia, ib, b7, ic, ev, ew, ex, ey, ez, eA, eB int32
	var R, S int32
	Z = 0
	if l0 == Z {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b8 != 0 {
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cb == 0 {
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eH == 0 {
		goto ap
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cb)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cj = ci
	ck = ci
	cl = eR
	cm = ay
	cn = 0
aq:
	c = l0
	aA = cj
	i = ck
	bf = cn
	C = cl
	j = cm
	w = Z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bg == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if eT != 0 {
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if 1 < uint32(eU-3) {
		goto s
	}
	m.StepsLeft = b - 1
	eV = Fn5756(m, c)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		goto s
	}
e:
	m.StepsLeft = b
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	goto e
i:
	m.StepsLeft = b
	return R
ao:
	if ay == 2 {
		R = Z
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = eC
	b9 = ay
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto at
	}
	if b9 == 4 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if int32(1)<<(uint(bb)%32)&540704 != 0 {
		goto au
	}
	ca = 0
av:
	if ca != 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bc != 0 {
		goto aw
	}
	if bb != 2 {
		goto M
	}
	N = F
	O = 4
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	eG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(eG-19) < 2 {
		F = N
		b9 = O
		goto as
	}
	m.StepsLeft = b
	return 1
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	m.StepsLeft = b
	return 0
at:
	ba = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if ba == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ba
	N = ba
	O = 0
	goto p
M:
	bd = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bd != 0 {
		goto ax
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if az == 0 {
		N = F
		O = 2
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)+4))
	switch eE - 9 {
	case 0, 4:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = az
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eF - 1
	N = az
	O = 4
	goto p
au:
	ca = base.B2i32(uint32(bb) <= 19)
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bc
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eD + 1
	N = bc
	O = 0
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bd
	N = bd
	O = 0
	goto p
ay:
	cj = Z
	ck = be
	cl = Z
	cm = be
	cn = 1
	goto aq
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eI = Fn5755(m, l0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI < 0 {
		S = l0
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if eK != 0 {
		goto aA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eL != 3 {
		goto aB
	}
aC:
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cc == 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cd
	ce = cd
aE:
	if ce == 0 {
		S = l0
		goto l
	}
Y:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+436)) = 5
	goto ay
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cf == 0 {
		goto aF
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cg
	ch = cg
aG:
	if ch != 0 {
		goto Y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = eQ
	goto Y
a:
	m.StepsLeft = b
	return 0
aB:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eM != 5 {
		goto az
	}
	goto aC
aD:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ce = eN
	goto aE
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ch = eO
	goto aG
Z:
	c = ew
	aA = ex
	i = ey
	bf = 0
	C = ez
	j = eA
	w = eB
	goto W
m:
	bG = 1
	hb = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if hb <= 0 {
		goto n
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	switch hc - 2 {
	case 0, 2:
		goto n
	default:
	}
	dA = 0
	bH = dA
	dB = dA
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(s)+176))
	dC = *(*int32)(unsafe.Add(a, uint32(hd+bH)))
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if base.B2i32(dC == dD)|base.B2i32(dE == dD) != 0 {
		a9 = -1
		goto t
	}
	dF = 1
	Y = dC
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if he <= 0 {
		a9 = dF
		goto t
	}
	aP = 0
	f = aP
	g = dE
	d = aP
	l = aP
	h = aP
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	u = dG + l*12
	hf = *(*int32)(unsafe.Add(a, uint32(u)))
	switch hf {
	case 0:
		a8 = f
		goto ab
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 8:
		goto aQ
	default:
		k = f
		n = g
		o = d
		p = l
		q = h
	}
c:
	em = p + 1
	hV = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if em < hV {
		f = k
		g = n
		d = o
		l = em
		h = q
		goto aa
	}
	a8 = k
ab:
	if a8 == 0 {
		a9 = dF
		goto t
	}
	eq = a8
aR:
	hY = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[hY].(func(*base.Module, int32))(m, eq)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	b6 = 1
ac:
	if b6 != 1 {
		goto aS
	}
	if s == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if aw == 0 {
		goto n
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	switch h3 - 9 {
	case 0, 5:
		goto aT
	default:
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+58)))
	h5 = h4 | 6
	*(*uint16)(unsafe.Add(a, uint32(aw)+58)) = uint16(h5)
aT:
	h6 = *(*int32)(unsafe.Add(a, uint32(s)+180))
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = h6 + 1
	et = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if et != 0 {
		goto aU
	}
n:
	ia = *(*int32)(unsafe.Add(a, uint32(X)))
	if ia != 4 {
		R = bG
		goto i
	}
	ib = *(*int32)(unsafe.Add(a, uint32(s)+148))
	if ib != 0 {
		R = bG
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+140))
	if b7 == 0 {
		R = bG
		goto i
	}
	if b7 != 0 {
		goto aV
	}
	ev = -1
aW:
	*(*int32)(unsafe.Add(a, uint32(s)+148)) = base.B2i32(ev == 0)
	m.StepsLeft = b
	return 1
N:
	af = e + 8
	gY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gY == 0 {
		s = e
		X = af
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dr == 1 {
		goto aX
	}
	if 1 < uint32(dr-3) {
		s = e
		X = af
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if aO == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	ds = Fn10596(m, aO)
	a = m.M
	b = m.StepsLeft
	dt = 0
	if dt < ds {
		goto aZ
	}
	du = dt
a0:
	dv = du
a1:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dw == 1 {
		goto a2
	}
	dy = dw
a3:
	if dy != 2 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if dz == 0 {
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if g7 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	g8 = Fn5718(m, dz, aO)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 1 {
		goto o
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ha + 1
o:
	s = e
	X = af
	goto m
O:
	s = aN
	X = aN + 8
	goto m
f:
	gT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if gT != 17 {
		goto N
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if dk == 0 {
		goto N
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if gU != D {
		goto N
	}
	dl = 0
	aM = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if dl < aM {
		goto a4
	}
	bE = dl
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bE
	gX = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = gX + 1
	ew = e
	ex = bE
	ey = H
	ez = I
	eA = J
	eB = K
	goto Z
a6:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cZ == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if ge == 1 {
		goto a7
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gk == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gl == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+64))
	B = V
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	switch gm - 1 {
	case 0:
		goto a9
	default:
	case 2, 3:
		goto ba
	case 4:
		goto bb
	}
g:
	da = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if da != 0 {
		W = da
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if gD != 1 {
		goto v
	}
	m.StepsLeft = b - 1
	gE = Fn5759(m, c)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if 0 <= gE {
		goto v
	}
	aL = -1
P:
	if aL < 0 {
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bD = gS
bc:
	if bD == 0 {
		aN = c
		goto O
	}
	e = c
	D = bD
	H = i
	I = C
	J = j
	K = w
	goto f
ad:
	r = cG
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cI = base.B2i32(cH == 0)
	if cH == 0 {
		goto be
	}
	if j == 4 {
		goto q
	}
bf:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cL == cK {
		cQ = cI
		bv = cK
		goto bg
	}
	cM = cL
	cN = cI
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 19 < uint32(cO) {
		goto ae
	}
	cP = 1
	if cP<<(uint(cO)%32)&540704 == 0 {
		goto ae
	}
	cQ = cN
	bv = cP
bg:
	if cQ != 0 {
		goto bi
	}
	if j != 1 {
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(fx != 1)|bv != 0 {
		goto q
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+58)))
	if fy&1 != 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if 0 < fz {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	y = r
	z = i
	A = 1
d:
	aA = y
	i = z
	bf = 1
	j = A
	goto W
ar:
	if aA != 0 {
		cG = aA
		goto ad
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if eS == 3 {
		R = w
		goto i
	}
	S = c
	goto l
s:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if eX == 0 {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if eY != 0 {
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eZ == 4 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bh == 0 {
		aN = c
		goto O
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if e0 != 1 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(bh)+36))
	if co == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cp = 8562028
	if bi == cp {
		goto bj
	}
	if bi == 0 {
		goto bk
	}
	bj = bi
	bk = cp
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if cq != e1 {
		goto bm
	}
	cr = 1
	if cq != 0 {
		bj = bj + cr
		bk = bk + cr
		goto bl
	}
	aB = 1
Q:
	if aB == 0 {
		goto bn
	}
bo:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if e5 != 0 {
		goto R
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if cv != 0 {
		goto bp
	}
	ab = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ab
	if ab == 0 {
		goto br
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if ab != 0 {
		goto bs
	}
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if cy != 0 {
		goto bu
	}
bv:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if fb == 0 {
		goto bw
	}
bx:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bo != 0 {
		goto by
	}
af:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if cz == 0 {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bp != 0 {
		goto bz
	}
R:
	m.StepsLeft = b - 1
	fe = Fn5756(m, c)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+160))
	br = -1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aD == 0 {
		ac = br
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if base.B2i32(bq == 0)|base.B2i32(fg == 18) != 0 {
		ac = br
		goto w
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	if fh == 0 {
		ac = br
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn5660(m, bq, aD)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if bs < 0 {
		ac = bs
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bq)+40))
	if 0 < fj {
		goto bA
	}
	cA = bs
bB:
	ac = cA
w:
	if 0 <= ac {
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if cB != 0 {
		goto bC
	}
	ad = 115
bD:
	cC = 1
	cD = 2
	if base.B2i32(uint32(ad-cC) < uint32(cD))|base.B2i32(uint32(ad-115) < uint32(cD)) != 0 {
		cE = cC
		goto bE
	}
	cE = base.B2i32(uint32(ad-1500) < 100)
bE:
	if cE == 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn6018(m, fl, ad, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	S = c
	goto l
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if x == 0 {
		aN = c
		goto O
	}
	fn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	switch fn - 5 {
	case 0:
		goto a6
	default:
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	case 14:
		cF = 1
		goto ag
	case 15:
		goto bF
	}
bj:
	aB = 1
	goto Q
bk:
	aB = 0
	goto Q
bm:
	aB = 0
	goto Q
bn:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	cs = 8562060
	if bl == cs {
		goto bG
	}
	if bl == 0 {
		goto bH
	}
	bm = bl
	bn = cs
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if ct != e4 {
		goto bJ
	}
	cu = 1
	if ct != 0 {
		bm = bm + cu
		bn = bn + cu
		goto bI
	}
	aC = 1
S:
	if aC == 0 {
		goto j
	}
	goto bo
bG:
	aC = 1
	goto S
bH:
	aC = 0
	goto S
bJ:
	aC = 0
	goto S
bp:
	e7 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	T = m.T0[e7].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if T != 0 {
		goto bK
	}
	cx = 0
bL:
	ab = cx
	goto bq
bK:
	cw = 0
	base.MemoryFill(m, T+16, cw, int32(76))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cw
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	cx = T
	goto bL
br:
	m.StepsLeft = b - 1
	Fn5757(m, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto e
bs:
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = fa & -32769
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(cy)+68)) = 1
	goto bv
bw:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if fc == 0 {
		goto af
	}
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(bo)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = 2971
	goto af
bz:
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = fd
	*(*int32)(unsafe.Add(a, uint32(bp)+84)) = cz
	goto R
bA:
	cA = -1
	goto bB
bC:
	fk = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	ad = fk
	goto bD
ag:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fo + cF
	cG = x
	goto ad
bF:
	cF = -1
	goto ag
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	R = w
	goto i
h:
	goto bM
bN:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cY != 0 {
		r = cY
		goto bd
	}
	goto h
x:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fQ == 0 {
		ae = r
		goto ah
	}
	fR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fR != 1 {
		ae = r
		goto ah
	}
	m.StepsLeft = b - 1
	fS = Fn5759(m, c)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS < 0 {
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ae = fU
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if bx <= 0 {
		goto bO
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+58)))
	if fV&4 == 0 {
		by = 1
		goto ai
	}
	cW = bx - 1
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cW
	by = cW
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aG
	if aG == 0 {
		goto aj
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	switch fW - 9 {
	case 0, 4:
		goto aj
	default:
	}
	if by != 0 {
		goto r
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if f8 != 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f9 != 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if aH == 0 {
		goto r
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+58)))
	if ga&2 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5434(m, aH)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5760(m, c, aH)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	gd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gd - 1
	y = ae
	z = i
	A = j
	goto d
bi:
	if j != 1 {
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(fO != 1)|bv != 0 {
		goto x
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+58)))
	if fP&1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	y = r
	z = i
	A = 1
	goto d
q:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fB == 0 {
		v = r
		goto ak
	}
	fC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fC != 1 {
		v = r
		goto ak
	}
	m.StepsLeft = b - 1
	fD = Fn5759(m, c)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD < 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	v = fF
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if 0 < bw {
		goto bP
	}
	cT = bw
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	cU = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cU
	if cT != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if fI != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if fJ != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(cU)+28))
	if U == 0 {
		y = v
		z = i
		A = j
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if fK == 14 {
		y = v
		z = i
		A = j
		goto d
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+58)))
	if fL&2 != 0 {
		y = v
		z = i
		A = j
		goto d
	}
	m.StepsLeft = b - 1
	Fn5434(m, U)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5760(m, c, U)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if U != i {
		goto bR
	}
	cV = 0
bS:
	y = v
	z = cV
	A = j
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cR
	fA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fA + cR
	y = r
	z = i
	A = j
	goto d
y:
	if j == 4 {
		goto x
	}
	goto bf
bT:
	cM = aF
	cN = 1
	goto bh
be:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if fp != C {
		goto y
	}
	if j == 4 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aF == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bt == 5 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if fq == 3 {
		goto bU
	}
bV:
	if base.B2i32(int32(1)<<(uint(bt)%32)&25088 == 0)|base.B2i32(14 < uint32(bt)) != 0 {
		goto bT
	}
z:
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	cJ = 0
	if base.B2i32(bu == cJ)|base.B2i32(bu == r) == cJ {
		goto bW
	}
bX:
	ft = *(*int32)(unsafe.Add(a, uint32(aE)+172))
	if ft == -1 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aE)+212))
	if 1 < fu {
		goto y
	}
	m.StepsLeft = b - 1
	fv = Fn5755(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if 0 <= fv {
		goto bN
	}
	S = c
	goto l
bU:
	fr = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if fr == 0 {
		goto z
	}
	goto bV
bW:
	fs = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bu != fs {
		goto y
	}
	goto bX
bP:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+58)))
	if fG&4 != 0 {
		cS = bw - 1
		*(*int32)(unsafe.Add(a, uint32(c)+180)) = cS
		cT = cS
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	fH = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fH
	y = v
	z = i
	A = j
	goto d
bR:
	cV = i
	goto bS
bO:
	by = bx
	goto ai
aj:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if fX == 3 {
		goto bY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	fZ = Fn6116(m, fY, 8762000, 0, 1)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	if fZ != 0 {
		S = c
		goto l
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cX
	if i == cX {
		goto h
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if f1 != 0 {
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if f2 != 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f3 != 0 {
		goto h
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f4 == 14 {
		goto h
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+58)))
	if f5&2 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5434(m, i)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5760(m, c, i)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto h
a7:
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bz == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if gf != 17 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if gg == 0 {
		e = c
		D = x
		H = i
		I = C
		J = j
		K = w
		goto f
	}
	m.StepsLeft = b - 1
	gh = Fn5761(m, c, x)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if gh < 0 {
		ew = c
		ex = c0
		ey = i
		ez = C
		eA = j
		eB = w
		goto Z
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c1
	bD = c1
	goto bc
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = V
	aL = 0
	goto P
A:
	goto bZ
u:
	if W == 0 {
		goto A
	}
	if W != V {
		B = W
		goto a8
	}
	goto A
b0:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	W = gR
	goto u
v:
	bC = B
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	if db != 0 {
		W = db
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dc == 1 {
		goto b2
	}
	dd = dc
b3:
	if dd != 17 {
		P = G
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if de == 0 {
		P = G
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if gN != G {
		P = G
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aK <= 0 {
		goto b4
	}
	df = 1
	dg = aK - df
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aK != df {
		goto b5
	}
	di = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = di
	dj = dh + dg<<2
	gP = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	P = gP
B:
	if P != V {
		bC = P
		goto b1
	}
	W = P
	goto u
T:
	if B == V {
		goto A
	}
	goto v
ba:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if aI == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	c2 = Fn10596(m, aI)
	a = m.M
	b = m.StepsLeft
	c3 = 0
	if c3 < c2 {
		goto b8
	}
	c4 = c3
b9:
	c5 = c4
ca:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c6 == 1 {
		goto cb
	}
	c8 = c6
cc:
	if c8 != 2 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if c9 == 0 {
		goto g
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if gz != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	gA = Fn5718(m, c9, aI)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 1 {
		goto g
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gC + 1
	goto g
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	m.StepsLeft = b - 1
	gs = Fn5762(m, c)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if 0 <= gs {
		goto g
	}
	aL = -1
	goto P
bb:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bA == 0 {
		goto T
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if gn != 17 {
		goto T
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if gp == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	gq = Fn5761(m, c, B)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if 0 <= gq {
		goto b0
	}
	if B != V {
		goto v
	}
	goto A
b7:
	c5 = 0
	goto ca
b8:
	c4 = c2
	goto b9
cb:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bB == 0 {
		goto g
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bB)+104))
	if gu != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	gv = Fn5371(m, bB+108, aI, c5)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(c7)+100))
	*(*int32)(unsafe.Add(a, uint32(c7)+100)) = gv & gx
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c8 = gy
	goto cc
b2:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if gG != 0 {
		goto U
	}
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if aJ == 0 {
		goto U
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+58)))
	if gH&2 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5434(m, aJ)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5760(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto cd
U:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	m.StepsLeft = b - 1
	gK = Fn5759(m, c)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK < 0 {
		aL = -1
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dd = gM
	goto b3
b4:
	P = 0
	goto B
b5:
	gO = *(*int32)(unsafe.Add(a, uint32(dh+aK<<2-8)))
	di = gO
	goto b6
a4:
	dm = 1
	dn = aM - dm
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if aM != dm {
		goto ce
	}
	dp = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = dp
	dq = do + dn<<2
	gW = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	bE = gW
	goto a5
ce:
	gV = *(*int32)(unsafe.Add(a, uint32(do+aM<<2-8)))
	dp = gV
	goto cf
aX:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	switch gZ - 2 {
	case 0, 2:
		s = e
		X = af
		goto m
	default:
	}
	m.StepsLeft = b - 1
	g0 = Fn5762(m, e)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if 0 <= g0 {
		s = e
		X = af
		goto m
	}
	R = -1
	goto i
aY:
	dv = 0
	goto a1
aZ:
	du = ds
	goto a0
a2:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bF == 0 {
		goto o
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)+104))
	if g2 != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	g3 = Fn5371(m, bF+108, aO, dv)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(dx)+100))
	*(*int32)(unsafe.Add(a, uint32(dx)+100)) = g3 & g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dy = g6
	goto a3
t:
	b6 = a9
	goto ac
cg:
	a9 = 0
	goto t
al:
	er = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if er != 0 {
		Y = er
		goto aI
	}
	goto cg
ch:
	h0 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[h0].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto al
b:
	if f == 0 {
		goto al
	}
	if h <= 0 {
		goto ch
	}
	en = h - 1
	eo = f + en<<3
	hW = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if ep < hX {
		g = hW
		l = ep
		h = en
		goto aa
	}
	eq = f
	goto aR
aQ:
	hU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hU != 1 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
aP:
	hR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hR != 1 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if ej == 0 {
		goto ci
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if a6 == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a7 == 0 {
		goto b
	}
	if a7 == a6 {
		goto cj
	}
	if a7 == 0 {
		goto ck
	}
	if a6 == 0 {
		goto cl
	}
	b4 = a7
	b5 = a6
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if ek != hT {
		goto cn
	}
	el = 1
	if ek != 0 {
		b4 = b4 + el
		b5 = b5 + el
		goto cm
	}
	av = 1
C:
	if av != 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	goto b
aO:
	hD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if hD != 0 {
		ar = u
		E = l
		goto am
	}
	d4 = 1
	d5 = l + d4
	bX = dG + d5*12
	hE = *(*int32)(unsafe.Add(a, uint32(bX)))
	switch hE - d4 {
	case 0:
		a8 = f
		goto ab
	case 1:
		goto co
	default:
		goto b
	}
aN:
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if int32(1)<<(uint(dX)%32)&270848 != 0 {
		goto cp
	}
	dY = 0
cq:
	if dY != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if Q == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ao == 0 {
		k = f
		n = Q
		o = d
		p = l
		q = h
		goto c
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if hy != hz {
		goto b
	}
	if ao == aX {
		goto cr
	}
	if ao == 0 {
		goto cs
	}
	if aX == 0 {
		goto ct
	}
	bT = ao
	bU = aX
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dZ != hA {
		goto cv
	}
	d0 = 1
	if dZ != 0 {
		bT = bT + d0
		bU = bU + d0
		goto cu
	}
	ap = 1
D:
	if ap == 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if d1 == 0 {
		goto cw
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if aY == 0 {
		k = f
		n = Q
		o = d
		p = l
		q = h
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aZ == 0 {
		goto b
	}
	if aZ == aY {
		goto cx
	}
	if aZ == 0 {
		goto cy
	}
	if aY == 0 {
		goto cz
	}
	bV = aZ
	bW = aY
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if d2 != hC {
		goto cB
	}
	d3 = 1
	if d2 != 0 {
		bV = bV + d3
		bW = bW + d3
		goto cA
	}
	aq = 1
E:
	if aq == 0 {
		goto b
	}
	k = f
	n = Q
	o = d
	p = l
	q = h
	goto c
aM:
	ht = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ht != 2 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ak != 0 {
		goto cC
	}
cD:
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if dU == 0 {
		goto cE
	}
	if am == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if am == bQ {
		goto cF
	}
	if am == 0 {
		goto cG
	}
	if bQ == 0 {
		goto cH
	}
	bR = am
	bS = bQ
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dV != hx {
		goto cJ
	}
	dW = 1
	if dV != 0 {
		bR = bR + dW
		bS = bS + dW
		goto cI
	}
	an = 1
F:
	if an == 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
aL:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(13 < uint32(dN))|base.B2i32(int32(1)<<(uint(dN)%32)&8706 == 0) != 0 {
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ho == 0 {
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dO == 0 {
		goto b
	}
	aT = dO
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if hp != 1 {
		goto an
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if hq != hr {
		goto an
	}
	if aU == aV {
		goto cL
	}
	if aU == 0 {
		goto cM
	}
	if aV == 0 {
		goto cN
	}
	bM = aU
	bN = aV
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dP != hs {
		goto cP
	}
	dQ = 1
	if dP != 0 {
		bM = bM + dQ
		bN = bN + dQ
		goto cO
	}
	aj = 1
G:
	if aj != 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
an:
	dR = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if dR != 0 {
		aT = dR
		goto cK
	}
	goto b
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hi != 1 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ag == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if hj != hk {
		goto b
	}
	if ag == aQ {
		goto cQ
	}
	if ag == 0 {
		goto cR
	}
	if aQ == 0 {
		goto cS
	}
	bI = ag
	bJ = aQ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dI != hl {
		goto cU
	}
	dJ = 1
	if dI != 0 {
		bI = bI + dJ
		bJ = bJ + dJ
		goto cT
	}
	ah = 1
H:
	if ah == 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if dK == 0 {
		goto cV
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if aR == 0 {
		k = f
		n = g
		o = d
		p = l
		q = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aS == 0 {
		goto b
	}
	if aS == aR {
		goto cW
	}
	if aS == 0 {
		goto cX
	}
	if aR == 0 {
		goto cY
	}
	bK = aS
	bL = aR
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dL != hn {
		goto c0
	}
	dM = 1
	if dL != 0 {
		bK = bK + dM
		bL = bL + dM
		goto cZ
	}
	ai = 1
I:
	if ai == 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
aJ:
	hg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hg == 18 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	switch hh - 9 {
	case 0, 4:
		k = f
		n = dH
		o = d
		p = l
		q = h
		goto c
	default:
		goto b
	}
cQ:
	ah = 1
	goto H
cR:
	ah = 0
	goto H
cS:
	ah = 0
	goto H
cU:
	ah = 0
	goto H
cV:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm != 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
cW:
	ai = 1
	goto I
cX:
	ai = 0
	goto I
cY:
	ai = 0
	goto I
c0:
	ai = 0
	goto I
cL:
	aj = 1
	goto G
cM:
	aj = 0
	goto G
cN:
	aj = 0
	goto G
cP:
	aj = 0
	goto G
cC:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hu != hv {
		goto b
	}
	if ak == aW {
		goto c1
	}
	if ak == 0 {
		goto c2
	}
	if aW == 0 {
		goto c3
	}
	bO = ak
	bP = aW
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if dS != hw {
		goto c5
	}
	dT = 1
	if dS != 0 {
		bO = bO + dT
		bP = bP + dT
		goto c4
	}
	al = 1
J:
	if al == 0 {
		goto b
	}
	goto cD
c1:
	al = 1
	goto J
c2:
	al = 0
	goto J
c3:
	al = 0
	goto J
c5:
	al = 0
	goto J
cE:
	if am != 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
cF:
	an = 1
	goto F
cG:
	an = 0
	goto F
cH:
	an = 0
	goto F
cJ:
	an = 0
	goto F
cp:
	dY = base.B2i32(uint32(dX) <= 18)
	goto cq
cr:
	ap = 1
	goto D
cs:
	ap = 0
	goto D
ct:
	ap = 0
	goto D
cv:
	ap = 0
	goto D
cw:
	hB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hB != 0 {
		goto b
	}
	k = f
	n = Q
	o = d
	p = l
	q = h
	goto c
cx:
	aq = 1
	goto E
cy:
	aq = 0
	goto E
cz:
	aq = 0
	goto E
cB:
	aq = 0
	goto E
am:
	if g == 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if int32(1)<<(uint(d6)%32)&270848 != 0 {
		goto c6
	}
	d7 = 0
c7:
	if d7 != 0 {
		goto b
	}
	L = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if t == 0 {
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hG != 1 {
		L = t
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if hH != hI {
		L = t
		goto k
	}
	if a0 == a1 {
		goto c8
	}
	if a0 == 0 {
		goto c9
	}
	if a1 == 0 {
		goto da
	}
	bY = a0
	bZ = a1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if d8 != hJ {
		goto dc
	}
	d9 = 1
	if d8 != 0 {
		bY = bY + d9
		bZ = bZ + d9
		goto db
	}
	as = 1
K:
	if as == 0 {
		L = t
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if ea == 0 {
		goto dd
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if a2 == 0 {
		L = t
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if a3 == 0 {
		L = t
		goto k
	}
	if a3 == a2 {
		goto de
	}
	if a3 == 0 {
		goto df
	}
	if a2 == 0 {
		goto dg
	}
	b0 = a3
	b1 = a2
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if eb != hL {
		goto di
	}
	ec = 1
	if eb != 0 {
		b0 = b0 + ec
		b1 = b1 + ec
		goto dh
	}
	at = 1
L:
	if at == 0 {
		L = t
		goto k
	}
dj:
	hM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if hM == 6 {
		goto dk
	}
	ef = E - 1
	if h < d {
		goto dl
	}
	if d <= 0 {
		goto dm
	}
	if 268435455 < uint32(d) {
		k = f
		n = t
		o = d
		p = E
		q = h
		goto c
	}
	eg = 1
	b3 = int32(uint32(d+eg)>>(uint(eg)%32)) + d
dn:
	hP = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	eh = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, f, b3<<3)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if eh == 0 {
		k = f
		n = t
		o = d
		p = E
		q = h
		goto c
	}
	a4 = b3
	au = eh
	a5 = ef
V:
	ei = au + h<<3
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ei))) = a5
	k = au
	n = t
	o = a4
	p = E
	q = h + 1
	goto c
co:
	hF = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if hF != 0 {
		ar = bX
		E = d5
		goto am
	}
	b6 = -1
	goto ac
c6:
	d7 = base.B2i32(uint32(d6) <= 18)
	goto c7
c8:
	as = 1
	goto K
c9:
	as = 0
	goto K
da:
	as = 0
	goto K
dc:
	as = 0
	goto K
dd:
	hK = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if hK != 0 {
		L = t
		goto k
	}
	goto dj
de:
	at = 1
	goto L
df:
	at = 0
	goto L
dg:
	at = 0
	goto L
di:
	at = 0
	goto L
dk:
	if h < d {
		goto do
	}
	if d <= 0 {
		goto dp
	}
	if 268435455 < uint32(d) {
		k = f
		n = t
		o = d
		p = E
		q = h
		goto c
	}
	ed = 1
	b2 = int32(uint32(d+ed)>>(uint(ed)%32)) + d
dq:
	hN = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	ee = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, f, b2<<3)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if ee != 0 {
		a4 = b2
		au = ee
		a5 = E
		goto V
	}
	k = f
	n = t
	o = d
	p = E
	q = h
	goto c
do:
	a4 = d
	au = f
	a5 = E
	goto V
dp:
	b2 = 4
	goto dq
dl:
	a4 = d
	au = f
	a5 = ef
	goto V
dm:
	b3 = 4
	goto dn
ci:
	hS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if hS != 0 {
		goto b
	}
	k = f
	n = g
	o = d
	p = l
	q = h
	goto c
cj:
	av = 1
	goto C
ck:
	av = 0
	goto C
cl:
	av = 0
	goto C
cn:
	av = 0
	goto C
aS:
	es = dB + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if es < h2 {
		bH = bH + 4
		dB = es
		goto aH
	}
	goto n
aU:
	ax = et
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if h7 == 1 {
		goto ds
	}
dt:
	eu = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if eu != 0 {
		ax = eu
		goto dr
	}
	goto n
ds:
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+58)))
	h9 = h8 | 2
	*(*uint16)(unsafe.Add(a, uint32(ax)+58)) = uint16(h9)
	goto dt
aV:
	ic = *(*int32)(unsafe.Add(a, uint32(b7)+52))
	ev = base.B2i32(ic == 0)
	goto aW
}
func Fn5831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, e, L, a0, a1, h, y, N, z, O, a2, a3, P, a4, a5, a6 int32
	var a7, Q, R, a8, A, S, B, T, a9, i, ba, U, bb, bc, V, bd int32
	var be, bf, bg, W, X, bh, Y, bi, j, bj, Z, bk, bl, aa, bm, bn int32
	var bo, C, bp, bq, ab, br, bs, bt, bu, ac, bv, ad, bw, bx, by, ae int32
	var bz, bA, bB, bC, af, bD, D, bE, k, ag, ah, bF, bG, bH, bI, bJ int32
	var ai, bK, bL, bM, aj, bN, ak, bO, l, al, am, bP, bQ, bR, bS, an int32
	var bT, bU, bV, E, ao, bW, bX, ap, bY, bZ, b0, b1, aq, b2, ar, as int32
	var b3, b4, b5, at, b6, au, b7, b8, b9, av, ca, cb, cc, aw, ax, cd int32
	var ce, ay, c, cf, cg, az, d, aA, ch, aB, ci, cj, ck, aC, cl, cm int32
	var cn, aD, co, cp, cq, cr, cs, ct, n, o, cu, aE, p, aF, cv, cw int32
	var cx, cy, cz, cA, aG, cB, cC, cD, cE, cF, cG, F, aH, cH, cI, q int32
	var aI, cJ, cK, cL, cM, G, cN, cO, aJ, cP, cQ, aK, cR, aL, aM, cS int32
	var cT, cU, aN, cV, cW, H, I, aO, aP, cX, cY, cZ, aQ, c0, c1, r int32
	var aR, c2, c3, c4, c5, J, c6, c7, s, f, c8, c9, t, da, aS, u int32
	var aT, db, dc, aU, dd, de, df, dg, dh, aV, di, dj, dk, dl, aW, dm int32
	var aX, dn, do, v, aY, dp, K, dq, dr, ds, w, x, dt, du, g, dv int32
	var dw, dx, dy int32
	_ = cq
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto y
	}
z:
	if l1 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch h - 1 {
	case 0:
		goto A
	case 1, 20:
		goto B
	case 2, 8, 9, 10, 11, 12, 18, 19:
		goto g
	case 3:
		goto C
	case 4:
		goto D
	case 5, 6, 7, 24:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	case 21:
		E = 8707847
		goto h
	case 22:
		goto K
	case 23:
		goto L
	case 25:
		goto M
	default:
	}
	if uint32(h-1000) < 12 {
		goto N
	}
g:
	if l2 == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cs == 2 {
		goto O
	}
	n = l2
P:
	m.StepsLeft = b - 1
	o = Fn5022(m, 8707770)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	aE = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if aE != 0 {
		goto Q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	cF = Fn5036(m, o, cE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	F = cF
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	G = F
m:
	m.StepsLeft = b - 1
	cN = Fn5036(m, G, 8707931)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cN
	f = 0
f:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c8 != 2 {
		g = f
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	t = Fn5036(m, c9, 8707856)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aS != 0 {
		goto S
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aW = Fn5036(m, t, dl)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	w = aW
	x = f
i:
	m.StepsLeft = b - 1
	dt = Fn5036(m, w, 8707931)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dt
	g = x
e:
	if g == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[dv].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	dx = Fn5042(m, l0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return dx
y:
	a0 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto z
	}
a:
	m.StepsLeft = b
	return 0
j:
	if l2 == 0 {
		g = s
		goto e
	}
	f = s
	goto f
d:
	s = 0
	goto j
k:
	m.StepsLeft = b - 1
	c6 = Fn5036(m, J, 8707931)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c6
	goto d
n:
	m.StepsLeft = b - 1
	aR = Fn5036(m, D, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR
	if r == 0 {
		J = aR
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = c5
	goto k
o:
	m.StepsLeft = b - 1
	c0 = Fn5036(m, aQ, 8695286)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	r = c0
	goto n
p:
	m.StepsLeft = b - 1
	aP = Fn5036(m, ak, aO)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	m.StepsLeft = b - 1
	cY = Fn5036(m, aP, 8707931)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY
	if l2 != 0 {
		f = I
		goto f
	}
	g = I
	goto e
q:
	I = H
	aO = H
	goto p
r:
	m.StepsLeft = b - 1
	cV = Fn5036(m, aN, 8695286)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	H = cV
	goto q
N:
	m.StepsLeft = b - 1
	aJ = Fn5022(m, 8707780)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = cQ - 1000
	if uint32(aK) <= 11 {
		goto T
	}
	aL = 8466954
U:
	m.StepsLeft = b - 1
	aM = Fn5036(m, aJ, aL)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	m.StepsLeft = b - 1
	cT = Fn5036(m, aM, 8707931)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cT
	goto d
H:
	m.StepsLeft = b - 1
	cq = Fn5864(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
J:
	switch int32(17) {
	case 0, 3:
		az = 8487532
		goto V
	case 1:
		goto W
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 13:
		goto ac
	case 14:
		goto ad
	case 15:
		goto ae
	case 16:
		goto af
	case 17:
		goto ag
	case 21:
		goto ah
	case 22:
		goto ai
	case 23:
		goto aj
	case 24:
		goto ak
	case 25:
		goto al
	default:
	}
	switch int32(-1982) {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
X:
	az = 8414850
V:
	d = az
b:
	m.StepsLeft = b - 1
	aA = Fn5022(m, d)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	m.StepsLeft = b - 1
	aB = Fn5036(m, aA, 8707930)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	m.StepsLeft = b - 1
	cj = Fn5874(m, e+12, l1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn5036(m, aB, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	m.StepsLeft = b - 1
	cm = Fn5036(m, aC, 8707931)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cm
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aD == 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto g
E:
	switch h - 1 {
	case 0, 3:
		ay = 8487532
		goto ao
	case 1:
		goto ap
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 13:
		goto av
	case 14:
		goto aw
	case 15:
		goto ax
	case 16:
		goto ay
	case 17:
		goto az
	case 21:
		goto aA
	case 22:
		goto aB
	case 23:
		goto aC
	case 24:
		goto aD
	case 25:
		goto aE
	default:
	}
	switch h - 2000 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
aq:
	ay = 8414850
ao:
	c = ay
c:
	m.StepsLeft = b - 1
	cf = Fn5022(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf
	goto d
I:
	m.StepsLeft = b - 1
	at = Fn5022(m, 8685006)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	m.StepsLeft = b - 1
	au = Fn5036(m, at, 8707930)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	m.StepsLeft = b - 1
	b8 = Fn5874(m, e+12, l1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn5036(m, au, b8)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	m.StepsLeft = b - 1
	cb = Fn5036(m, av, 8707931)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == 0 {
		goto d
	}
	ax = 0
	cd = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[cd].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if l2 != 0 {
		f = ax
		goto f
	}
	g = ax
	goto e
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = b1 - 1
	if uint32(aq) <= 2 {
		goto aH
	}
	ar = 8431636
aI:
	m.StepsLeft = b - 1
	as = Fn5022(m, ar)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	m.StepsLeft = b - 1
	b4 = Fn5036(m, as, 8571143)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b4
	goto d
h:
	m.StepsLeft = b - 1
	ao = Fn5022(m, E)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ap = Fn5036(m, ao, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	m.StepsLeft = b - 1
	bZ = Fn5036(m, ap, 8707931)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bZ
	goto d
L:
	E = 8707838
	goto h
K:
	E = 8707764
	goto h
F:
	m.StepsLeft = b - 1
	aj = Fn5022(m, 8684301)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	m.StepsLeft = b - 1
	ak = Fn5036(m, aj, 8707930)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if al == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	bP = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn5036(m, bP, al)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn5036(m, bR, 8388869)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if l == 0 {
		aN = an
		goto r
	}
	m.StepsLeft = b - 1
	bU = Fn5036(m, an, l)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	H = bU
	goto q
G:
	m.StepsLeft = b - 1
	af = Fn5022(m, 8684315)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	m.StepsLeft = b - 1
	D = Fn5036(m, af, 8707930)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ag == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	bG = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn5036(m, bG, ag)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn5036(m, bI, 8388869)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if k == 0 {
		aQ = ai
		goto o
	}
	m.StepsLeft = b - 1
	bL = Fn5036(m, ai, k)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	r = bL
	goto n
M:
	m.StepsLeft = b - 1
	C = Fn5022(m, 8721621)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bq != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	bB = Fn5036(m, C, 8690746)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	goto d
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bg&8 != 0 {
		goto aM
	}
	W = 8721184
aN:
	m.StepsLeft = b - 1
	X = Fn5022(m, W)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	m.StepsLeft = b - 1
	Y = Fn5036(m, X, 8545750)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	j = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if bj&8 == j {
		s = j
		goto j
	}
	m.StepsLeft = b - 1
	Z = Fn5036(m, Y, 8707930)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	aa = Fn5036(m, Z, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	bn = Fn5036(m, aa, 8707931)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	if l2 != 0 {
		f = j
		goto f
	}
	g = j
	goto e
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a7&8 != 0 {
		goto aO
	}
	Q = 8721184
aP:
	m.StepsLeft = b - 1
	R = Fn5022(m, Q)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A&256 != 0 {
		B = 8548443
		goto s
	}
	if A&64 != 0 {
		B = 8545851
		goto s
	}
	if A&128 != 0 {
		goto aQ
	}
	S = 8548261
aR:
	B = S
s:
	m.StepsLeft = b - 1
	T = Fn5036(m, R, B)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	i = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if ba&8 == i {
		s = i
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn5036(m, T, 8707930)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	V = Fn5036(m, U, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	m.StepsLeft = b - 1
	be = Fn5036(m, V, 8707931)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = be
	if l2 != 0 {
		f = i
		goto f
	}
	g = i
	goto e
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if y&256 != 0 {
		z = 8664794
		goto t
	}
	if y&64 != 0 {
		z = 8664746
		goto t
	}
	if y&128 != 0 {
		goto aS
	}
	N = 8664777
aT:
	z = N
t:
	m.StepsLeft = b - 1
	O = Fn5022(m, z)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	P = Fn5036(m, O, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	m.StepsLeft = b - 1
	a5 = Fn5036(m, P, 8707931)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	goto d
aS:
	N = 8664761
	goto aT
aO:
	Q = 8762000
	goto aP
aQ:
	S = 8546834
	goto aR
aM:
	W = 8762000
	goto aN
aL:
	m.StepsLeft = b - 1
	ab = Fn5036(m, C, 8707931)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	bt = Fn5874(m, e+12, bs)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn5036(m, ab, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad != 0 {
		goto aU
	}
	ae = ac
aV:
	m.StepsLeft = b - 1
	bz = Fn5036(m, ae, 8707931)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bz
	goto d
aU:
	bw = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = by
	goto aV
aK:
	if k == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	ah = Fn5036(m, D, k)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	J = ah
	goto k
aW:
	aQ = 0
	goto o
aJ:
	am = 0
	if l != 0 {
		I = am
		aO = l
		goto p
	}
	aN = am
	goto r
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[61])))
	ar = b2
	goto aI
aG:
	c = 8488396
	goto c
aF:
	c = 8567403
	goto c
ap:
	c = 8687351
	goto c
aC:
	c = 8412006
	goto c
aB:
	c = 8411982
	goto c
aA:
	c = 8412033
	goto c
aD:
	c = 8556792
	goto c
au:
	c = 8691244
	goto c
at:
	c = 8692077
	goto c
as:
	c = 8692054
	goto c
az:
	c = 8491537
	goto c
ax:
	c = 8487219
	goto c
ay:
	c = 8487196
	goto c
aw:
	c = 8491558
	goto c
aE:
	c = 8541725
	goto c
av:
	c = 8491517
	goto c
ar:
	c = 8487246
	goto c
an:
	d = 8488396
	goto b
am:
	d = 8567403
	goto b
W:
	d = 8687351
	goto b
aj:
	d = 8412006
	goto b
ai:
	d = 8411982
	goto b
ah:
	d = 8412033
	goto b
ak:
	d = 8556792
	goto b
ab:
	d = 8691244
	goto b
aa:
	d = 8692077
	goto b
Z:
	d = 8692054
	goto b
ag:
	d = 8491537
	goto b
ae:
	d = 8487219
	goto b
af:
	d = 8487196
	goto b
ad:
	d = 8491558
	goto b
al:
	d = 8541725
	goto b
ac:
	d = 8491517
	goto b
Y:
	d = 8487246
	goto b
O:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	n = ct
	goto P
u:
	m.StepsLeft = b - 1
	aI = Fn5036(m, o, q)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	if q == 0 {
		G = aI
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = cM
	goto m
v:
	m.StepsLeft = b - 1
	cH = Fn5036(m, aH, 8695286)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	q = cH
	goto u
Q:
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	cx = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cz = Fn5036(m, cx, aF)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn5036(m, cz, 8388869)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if p == 0 {
		aH = aG
		goto v
	}
	m.StepsLeft = b - 1
	cC = Fn5036(m, aG, p)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	q = cC
	goto u
aX:
	if p == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	cv = Fn5036(m, o, p)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	F = cv
	goto R
aY:
	aH = 0
	goto v
T:
	cR = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[62])))
	aL = cR
	goto U
w:
	m.StepsLeft = b - 1
	aY = Fn5036(m, t, v)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	K = 0
	if v == K {
		w = aY
		x = K
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = ds
	x = K
	goto i
x:
	m.StepsLeft = b - 1
	dn = Fn5036(m, aX, 8695286)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	v = dn
	goto w
S:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if f != 0 {
		goto aZ
	}
a0:
	if aT == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	de = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dg = Fn5036(m, de, aT)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn5036(m, dg, 8388869)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if u == 0 {
		aX = aV
		goto x
	}
	m.StepsLeft = b - 1
	dj = Fn5036(m, aV, u)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	v = dj
	goto w
aZ:
	db = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[db].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto a0
a1:
	if u == 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	aU = Fn5036(m, t, u)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	w = aU
	x = 0
	goto i
a2:
	aX = 0
	goto x
}
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, cP, a2, cQ, hZ, h0, y, h1, h2, af, cR, a3, ag, L, a4, cS int32
	var a5, cT, cU, cV, cW, h3, a6, h4, cX, cY, a7, v, cZ, h5, h6, h7 int32
	var c0, c1, h8, f, h9, c2, c3, c4, a8, k, c5, c6, ia, a9, ib, ic int32
	var id, ie, c7, c8, ig, ah, c9, ih, ii, ij, ik, da, db, il, dc, i int32
	var im, in, ai, dd, aj, de, ba, l, df, dg, io, bb, ip, iq, ir, is int32
	var dh, di, it, ak, dj, iu, iv, iw, ix, dk, dl, iy, dm, dn, do, dp int32
	var dq, iz, dr, ds, dt, du, dv, dw, iA, z, iB, al, dx, dy, bc, n int32
	var dz, dA, iC, bd, iD, iE, iF, iG, dB, dC, iH, am, dD, iI, iJ, iK int32
	var iL, dE, dF, iM, dG, dH, dI, dJ, dK, iN, dL, dM, dN, dO, dP, dQ int32
	var iO, dR, dS, dT, dU, iP, iQ, iR, g, iS, dV, dW, dX, be, o, dY int32
	var dZ, iT, bf, iU, iV, iW, iX, d0, d1, iY, an, d2, iZ, i0, i1, i2 int32
	var d3, d4, i3, d5, j, i4, d6, ao, d7, bg, ap, p, d8, d9, i5, bh int32
	var i6, i7, i8, i9, ea, eb, ja, aq, ec, jb, jc, jd, je, ed, ee, jf int32
	var ef, eg, eh, ei, jg, ej, ek, el, em, en, eo, ep, jh, A, ji, ar int32
	var eq, er, bi, q, es, et, jj, bj, jk, jl, jm, jn, eu, ev, jo, as int32
	var ew, jp, jq, jr, js, ex, ey, jt, ez, eA, eB, eC, ju, eD, eE, eF int32
	var eG, eH, eI, eJ, jv, eK, eL, eM, eN, jw, jx, jy, eO, eP, jz, jA int32
	var eQ, eR, t, jB, eS, eT, eU, bk, r, eV, eW, jC, bl, jD, jE, jF int32
	var jG, eX, eY, jH, at, eZ, jI, jJ, jK, jL, e0, e1, jM, e2, B, jN int32
	var jO, e3, au, e4, bm, e5, e6, s, e7, e8, jP, bn, jQ, jR, jS, jT int32
	var e9, fa, jU, av, fb, jV, jW, jX, jY, fc, fd, jZ, fe, ff, fg, fh int32
	var j0, fi, fj, fk, fl, fm, fn, fo, j1, fp, aw, j2, j3, fq, fr, j4 int32
	var ax, fs, j5, ay, bo, az, ft, fu, aA, j6, fv, fw, j7, fx, j8, fy int32
	var fz, fA, j9, fB, bp, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, ka int32
	var d, kb, e, bq, br, fM, kc, fN, N, fO, fP, bs, bt, O, bu, fQ int32
	var fR, fS, fT, kd, bv, P, bw, fU, fV, fW, bx, by, aB, aC, fX, aD int32
	var ke, fY, fZ, Q, f0, f1, f2, bz, bA, bB, f3, kf, bC, C, f4, bD int32
	var bE, R, bF, f5, f6, f7, f8, kg, bG, f9, bH, D, bI, bJ, aE, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, kh, gk, bK, aF, S, bL, gl int32
	var gm, gn, bM, bN, T, E, gp, gq, gr, aG, ki, gs, gt, gu, U, gv int32
	var gw, gx, bO, bP, bQ, gy, kj, aH, w, V, bR, gz, gA, gB, bS, bT int32
	var aI, aJ, gC, aK, kk, gD, gE, W, gF, gG, gH, bU, bV, bW, gI, kl int32
	var bX, F, X, bY, gJ, gK, gL, bZ, b0, Y, G, gM, gN, gO, aL, km int32
	var gP, gQ, gR, Z, gS, gT, gU, b1, b2, b3, gV, kn, aM, x, aa, aN int32
	var gW, gX, H, aO, gY, gZ, I, J, aP, b4, g0, g1, g2, g3, b5, b6 int32
	var g4, g5, g6, ko, g7, b7, g8, g9, kp, ha, kq, aQ, b8, ab, hb, hc int32
	var hd, he, hf, b9, kr, ca, ks, cb, hg, cc, hh, cd, kt, ce, aR, hi int32
	var cf, cg, ch, ci, hj, ku, hk, ac, cj, ck, cl, cm, hl, kv, hm, ad int32
	var hn, kw, kx, ho, hp, ky, hq, hr, hs, cn, co, cp, cq, kz, ht, hu int32
	var hv, hw, aS, hx, hy, cr, cs, ct, cu, kA, hz, hA, hB, hC, aT, hD int32
	var hE, c, hF, hG, kB, hH, kC, aU, aV, kD, kE, ae, aW, hI, cv, hJ int32
	var cw, cx, cy, aX, hK, cz, cA, cB, hL, cC, cD, cE, aY, hM, cF, cG int32
	var cH, hN, cI, hO, hP, cJ, hQ, cK, cL, cM, aZ, hR, cN, cO, a0, hS int32
	var hT int32
	var kF, kG, hU, hV, a1, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, hW float64
	var hX, hY, kR, K, kS, u float64
	var kT, kU float32
	h = -2
	switch l0 - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto ac
	case 2, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		goto ad
	case 3, 4, 5, 6, 7, 8, 9, 10:
		goto ae
	case 11:
		goto af
	case 12, 13:
		goto ag
	case 14:
		goto ah
	default:
		c = h
	case 20, 27:
		goto ai
	case 42:
		goto aj
	case 43:
		goto ak
	}
a:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 1
w:
	ae = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	aW = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	hI = aW + 1
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(hI))))
	hJ = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if base.B2i32(cv == 0)|base.B2i32(cv != hJ) != 0 {
		cz = cv
		cA = hJ
		goto x
	}
	cw = aW + 2
	cx = 8679801
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(cx))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(cw))))
	if aX == 0 {
		cz = aX
		cA = cy
		goto x
	}
	hK = 1
	if aX == cy {
		cw = cw + hK
		cx = cx + hK
		goto al
	}
	cz = aX
	cA = cy
x:
	if cz-cA != 0 {
		goto y
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ae+1))))
	hL = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if base.B2i32(cB == 0)|base.B2i32(cB != hL) != 0 {
		cF = cB
		cG = hL
		goto z
	}
	cC = ae + 2
	cD = 8679801
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(cD))))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(cC))))
	if aY == 0 {
		cF = aY
		cG = cE
		goto z
	}
	hM = 1
	if aY == cE {
		cC = cC + hM
		cD = cD + hM
		goto am
	}
	cF = aY
	cG = cE
z:
	if cF-cG != 0 {
		goto y
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -2
k:
	m.StepsLeft = a - 1
	Fn5987(m, aU)
	b = m.M
	a = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, aV)
	b = m.M
	a = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
A:
	m.StepsLeft = a - 1
	Fn5987(m, hH)
	b = m.M
	a = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto b
	}
	goto c
B:
	m.StepsLeft = a - 1
	Fn5987(m, hF)
	b = m.M
	a = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto b
	}
	hH = hG
	goto A
ak:
	if base.B2i32(l1 == 0)|base.B2i32(l4 != 44) != 0 {
		goto c
	}
	if l5 == 0 {
		c = h
		goto a
	}
	hx = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	hy = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	if hx == hy {
		goto an
	}
	if uint32(hy) < uint32(hx) {
		goto ao
	}
	hE = -1
ap:
	c = hE
	goto a
aj:
	if base.B2i32(l1 == 0)|base.B2i32(l4 != 43) != 0 {
		goto c
	}
	if l5 == 0 {
		c = h
		goto a
	}
	hr = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	hs = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	if hr == hs {
		goto aq
	}
	if uint32(hr) <= uint32(hs) {
		goto C
	}
	goto d
ah:
	if base.B2i32(l1 == 0)|base.B2i32(l4 != 15) != 0 {
		goto c
	}
	if l5 == 0 {
		c = h
		goto a
	}
	hp = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	ky = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if hp == ky {
		goto ar
	}
	if hp != 0 {
		goto as
	}
	hq = -1
at:
	m.StepsLeft = a
	return hq
ag:
	hn = 0
	if base.B2i32(l5 == hn)|(base.B2i32(l1 == hn)|base.B2i32(1 < uint32(l4-13))) != 0 {
		goto c
	}
	kw = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch kw - 13 {
	case 0:
		goto au
	case 1:
		goto av
	default:
		c = h
		goto a
	}
ai:
	hi = 0
	if base.B2i32(l1 == hi)|base.B2i32(l5 == hi) != 0 {
		goto c
	}
	switch l4 - 21 {
	case 0, 7:
		goto aw
	default:
		c = h
		goto a
	}
ac:
	if l1 != 0 {
		goto ax
	}
	d = l2
ay:
	if l5 != 0 {
		goto az
	}
	e = l6
aA:
	switch l4 - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto aB
	default:
		c = h
		goto a
	}
ae:
	cZ = 0
	if base.B2i32(l5 == cZ)|(base.B2i32(l1 == cZ)|base.B2i32(7 < uint32(l4-4))) != 0 {
		goto c
	}
	h5 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(h5-5867442) < 4283232413 {
		goto c
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if uint32(h6-5867442) < 4283232413 {
		goto c
	}
	h7 = int32(*(*uint16)(unsafe.Add(b, uint32(l5)+24)))
	c0 = 1
	c1 = h7 & c0
	h8 = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if h8&c0 != 0 {
		goto aC
	}
	if c1 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	g = Fn6003(m, l5, float64(0))
	b = m.M
	a = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	dV = 1
	dW = *(*int32)(unsafe.Add(b, uint32(g)+12))
	dX = dW & 15
	if uint32(dX) <= uint32(dV) {
		goto aD
	}
	be = dX
aE:
	o = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if o <= 0 {
		goto aF
	}
	an = o - 1
	d2 = 100
	iZ = base.I32_div_u_s(an, d2)
	i0 = base.I32_div_u_s(an, int32(400))
	i1 = base.I32_rem_u_s(o, d2)
	if o&3 == 0 {
		goto aG
	}
aH:
	i2 = base.I32_rem_u_s(o, int32(400))
	if i2 != 0 {
		goto aI
	}
	d3 = 10466528
aJ:
	d4 = d3
aK:
	i3 = *(*int32)(unsafe.Add(b, uint32(d4+be<<2-4)))
	d5 = int32(uint32(an)>>2) - iZ + i0 + an*365 + i3
aL:
	m.StepsLeft = a - 1
	j = Fn6003(m, l1, float64(-50400))
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto b
	}
	if j == 0 {
		hH = g
		goto A
	}
	d6 = 1
	ao = *(*int32)(unsafe.Add(b, uint32(j)+12))
	d7 = ao & 15
	if uint32(d7) <= uint32(d6) {
		goto aM
	}
	bg = d7
aN:
	ap = d5 + int32(uint32(dW)>>4)&31
	p = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if p <= 0 {
		goto aO
	}
	aq = p - 1
	ec = 100
	jb = base.I32_div_u_s(aq, ec)
	jc = base.I32_div_u_s(aq, int32(400))
	jd = base.I32_rem_u_s(p, ec)
	if p&3 == 0 {
		goto aP
	}
aQ:
	je = base.I32_rem_u_s(p, int32(400))
	if je != 0 {
		goto aR
	}
	ed = 10466528
aS:
	ee = ed
aT:
	jf = *(*int32)(unsafe.Add(b, uint32(ee+bg<<2-4)))
	ef = int32(uint32(aq)>>2) - jb + jc + aq*365 + jf
aU:
	eg = ef + int32(uint32(ao)>>4)&31
	if eg < ap {
		aU = j
		aV = g
		goto k
	}
	if eg != ap {
		eO = j
		eP = g
		goto D
	}
	kL = *(*float64)(unsafe.Add(b, uint32(j)+16))
	eh = 14
	ei = 63
	jg = int32(*(*uint16)(unsafe.Add(b, uint32(j)+24)))
	ej = 3
	ek = 4
	el = 60
	em = 9
	en = 31
	eo = 3600
	kM = *(*float64)(unsafe.Add(b, uint32(g)+16))
	ep = *(*int32)(unsafe.Add(b, uint32(g)+12))
	jh = int32(*(*uint16)(unsafe.Add(b, uint32(g)+24)))
	if base.F64_lt(base.F64_add(kL, base.F64_convert_i32_s((int32(uint32(ao)>>(uint(eh)%32))&ei+base.I32_extend16_s(jg<<(uint(ej)%32))>>(uint(ek)%32))*el+int32(uint32(ao)>>(uint(em)%32))&en*eo)), base.F64_add(kM, base.F64_convert_i32_s((int32(uint32(ep)>>(uint(eh)%32))&ei+base.I32_extend16_s(jh<<(uint(ej)%32))>>(uint(ek)%32))*el+int32(uint32(ep)>>(uint(em)%32))&en*eo))) != 0 {
		aU = j
		aV = g
		goto k
	}
	m.StepsLeft = a - 1
	A = Fn6003(m, l1, float64(50400))
	b = m.M
	a = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto b
	}
	if A == 0 {
		hF = j
		hG = g
		goto B
	}
	ar = *(*int32)(unsafe.Add(b, uint32(A)+12))
	eq = 1
	er = ar & 15
	if uint32(er) <= uint32(eq) {
		goto aV
	}
	bi = er
aW:
	q = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if q <= 0 {
		goto aX
	}
	as = q - 1
	ew = 100
	jp = base.I32_div_u_s(as, ew)
	jq = base.I32_div_u_s(as, int32(400))
	jr = base.I32_rem_u_s(q, ew)
	if q&3 == 0 {
		goto aY
	}
aZ:
	js = base.I32_rem_u_s(q, int32(400))
	if js != 0 {
		goto a0
	}
	ex = 10466528
a1:
	ey = ex
a2:
	jt = *(*int32)(unsafe.Add(b, uint32(ey+bi<<2-4)))
	ez = int32(uint32(as)>>2) - jp + jq + as*365 + jt
a3:
	eA = int32(uint32(ar)>>4)&31 + ez
	if ap < eA {
		goto a4
	}
	if ap != eA {
		goto a5
	}
	kN = *(*float64)(unsafe.Add(b, uint32(A)+16))
	eB = 14
	eC = 63
	ju = int32(*(*uint16)(unsafe.Add(b, uint32(A)+24)))
	eD = 3
	eE = 4
	eF = 60
	eG = 9
	eH = 31
	eI = 3600
	kO = *(*float64)(unsafe.Add(b, uint32(g)+16))
	eJ = *(*int32)(unsafe.Add(b, uint32(g)+12))
	jv = int32(*(*uint16)(unsafe.Add(b, uint32(g)+24)))
	if base.F64_gt(base.F64_add(kN, base.F64_convert_i32_s((int32(uint32(ar)>>(uint(eB)%32))&eC+base.I32_extend16_s(ju<<(uint(eD)%32))>>(uint(eE)%32))*eF+int32(uint32(ar)>>(uint(eG)%32))&eH*eI)), base.F64_add(kO, base.F64_convert_i32_s((int32(uint32(eJ)>>(uint(eB)%32))&eC+base.I32_extend16_s(jv<<(uint(eD)%32))>>(uint(eE)%32))*eF+int32(uint32(eJ)>>(uint(eG)%32))&eH*eI))) != 0 {
		goto a6
	}
	eK = 2
a7:
	eL = eK
a8:
	eM = eL
	eN = 0
a9:
	m.StepsLeft = a - 1
	Fn5987(m, j)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, g)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, A)
	b = m.M
	a = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto b
	}
	if eN != 0 {
		goto h
	}
	c = eM
	goto a
af:
	if base.B2i32(l1 == 0)|base.B2i32(l4 != 12) != 0 {
		goto c
	}
	if l5 == 0 {
		c = h
		goto a
	}
	a2 = 0
	kF = *(*float64)(unsafe.Add(b, uint32(l1)+16))
	kG = *(*float64)(unsafe.Add(b, uint32(l5)+16))
	hU = base.F64_sub(kF, kG)
	hV = float64(86400)
	cQ = base.I32_trunc_sat_f64_s(base.F64_div(hU, hV))
	hZ = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h0 = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	y = cQ + (hZ - h0)
	a1 = base.F64_sub(hU, base.F64_mul(base.F64_convert_i32_s(cQ), hV))
	h1 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h2 = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	af = h1 - h2
	if af == a2 {
		goto ba
	}
	if 0 < af {
		goto bb
	}
	a3 = 0
	if base.B2i32(base.F64_le(a1, float64(0)) == a3)|base.B2i32(a3 < y) == a3 {
		v = -1
		goto e
	}
	ag = y
	L = 0 - af
	a4 = -1
bc:
	cS = 12
	a5 = base.I32_div_u_s(L, cS)
	if uint32(cS) <= uint32(L) {
		goto bd
	}
	cU = a2
	cV = a2
be:
	cW = (L - a5*12) << 2
	h3 = *(*int32)(unsafe.Add(b, uint32(cW)+uint32(_consts[64])))
	a6 = h3 + cV
	h4 = *(*int32)(unsafe.Add(b, uint32(cW)+uint32(_consts[65])))
	cX = h4 + cU
	if base.B2i32(a6 == cX)&base.B2i32(ag == a6) != 0 {
		a7 = 0
		goto E
	}
	if a6 < ag {
		v = 0 - a4
		goto e
	}
	if cX <= ag {
		goto bf
	}
	cY = a4
bg:
	a7 = cY
E:
	v = a7
e:
	m.StepsLeft = a
	return v
ad:
	cP = 0
	if base.B2i32(l1 == cP)|base.B2i32(l5 == cP) != 0 {
		goto c
	}
	if l0 == l4 {
		goto w
	}
	if base.B2i32(l4 != 3)&base.B2i32(13 <= uint32(l4-30)) != 0 {
		c = h
		goto a
	}
	goto w
ba:
	if y != 0 {
		v = y>>31 | 1
		goto e
	}
	if base.F64_eq(a1, float64(0)) != 0 {
		v = 0
		goto e
	}
	if base.F64_lt(a1, float64(0)) != 0 {
		goto bh
	}
	cR = 1
bi:
	v = cR
	goto e
bh:
	cR = -1
	goto bi
bb:
	if base.B2i32(0 <= y)&base.F64_ge(a1, float64(0)) != 0 {
		a7 = 1
		goto E
	}
	ag = 0 - y
	L = af
	a4 = 1
	goto bc
bd:
	if 70409303 < uint32(L) {
		v = -2
		goto e
	}
	cT = a5*365 + int32(uint32(a5+3)>>2)
	cU = cT - 1
	cV = cT
	goto be
bf:
	cY = 2
	goto bg
h:
	eQ = *(*int32)(unsafe.Add(b, uint32(l1)))
	eR = *(*int32)(unsafe.Add(b, uint32(l5)))
	if eQ == eR {
		goto bj
	}
	fq = 0
	fr = eQ - 4
	if uint32(fr) <= 7 {
		goto bk
	}
	ax = fq
bl:
	fs = eR - 4
	if uint32(fs) <= 7 {
		goto bm
	}
	ay = fq
bn:
	bo = ay ^ ax
	if bo&1 != 0 {
		goto bo
	}
	az = ay & ax
	if az&1 == 0 {
		goto F
	}
	ft = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	fu = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if ft < fu {
		goto bp
	}
	if ft <= fu {
		goto F
	}
	goto d
D:
	m.StepsLeft = a - 1
	Fn5987(m, eO)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, eP)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto b
	}
	goto h
aC:
	if c1 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	f = Fn6003(m, l1, float64(0))
	b = m.M
	a = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	c2 = 1
	c3 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c4 = c3 & 15
	if uint32(c4) <= uint32(c2) {
		goto bq
	}
	a8 = c4
br:
	k = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if k <= 0 {
		goto bs
	}
	ah = k - 1
	c9 = 100
	ih = base.I32_div_u_s(ah, c9)
	ii = base.I32_div_u_s(ah, int32(400))
	ij = base.I32_rem_u_s(k, c9)
	if k&3 == 0 {
		goto bt
	}
bu:
	ik = base.I32_rem_u_s(k, int32(400))
	if ik != 0 {
		goto bv
	}
	da = 10466528
bw:
	db = da
bx:
	il = *(*int32)(unsafe.Add(b, uint32(db+a8<<2-4)))
	dc = int32(uint32(ah)>>2) - ih + ii + ah*365 + il
by:
	m.StepsLeft = a - 1
	i = Fn6003(m, l5, float64(50400))
	b = m.M
	a = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto b
	}
	if i == 0 {
		goto bz
	}
	ai = dc + int32(uint32(c3)>>4)&31
	dd = 1
	aj = *(*int32)(unsafe.Add(b, uint32(i)+12))
	de = aj & 15
	if uint32(de) <= uint32(dd) {
		goto bA
	}
	ba = de
bB:
	l = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if l <= 0 {
		goto bC
	}
	ak = l - 1
	dj = 100
	iu = base.I32_div_u_s(ak, dj)
	iv = base.I32_div_u_s(ak, int32(400))
	iw = base.I32_rem_u_s(l, dj)
	if l&3 == 0 {
		goto bD
	}
bE:
	ix = base.I32_rem_u_s(l, int32(400))
	if ix != 0 {
		goto bF
	}
	dk = 10466528
bG:
	dl = dk
bH:
	iy = *(*int32)(unsafe.Add(b, uint32(dl+ba<<2-4)))
	dm = int32(uint32(ak)>>2) - iu + iv + ak*365 + iy
bI:
	dn = dm + int32(uint32(aj)>>4)&31
	if ai < dn {
		aU = f
		aV = i
		goto k
	}
	if dn != ai {
		eO = f
		eP = i
		goto D
	}
	kH = *(*float64)(unsafe.Add(b, uint32(f)+16))
	do = *(*int32)(unsafe.Add(b, uint32(f)+12))
	dp = 14
	dq = 63
	iz = int32(*(*uint16)(unsafe.Add(b, uint32(f)+24)))
	dr = 3
	ds = 4
	dt = 60
	du = 9
	dv = 31
	dw = 3600
	kI = *(*float64)(unsafe.Add(b, uint32(i)+16))
	iA = int32(*(*uint16)(unsafe.Add(b, uint32(i)+24)))
	if base.F64_lt(base.F64_add(kH, base.F64_convert_i32_s((int32(uint32(do)>>(uint(dp)%32))&dq+base.I32_extend16_s(iz<<(uint(dr)%32))>>(uint(ds)%32))*dt+int32(uint32(do)>>(uint(du)%32))&dv*dw)), base.F64_add(kI, base.F64_convert_i32_s((int32(uint32(aj)>>(uint(dp)%32))&dq+base.I32_extend16_s(iA<<(uint(dr)%32))>>(uint(ds)%32))*dt+int32(uint32(aj)>>(uint(du)%32))&dv*dw))) != 0 {
		aU = f
		aV = i
		goto k
	}
	m.StepsLeft = a - 1
	z = Fn6003(m, l5, float64(-50400))
	b = m.M
	a = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto b
	}
	if z == 0 {
		hF = f
		hG = i
		goto B
	}
	al = *(*int32)(unsafe.Add(b, uint32(z)+12))
	dx = 1
	dy = al & 15
	if uint32(dy) <= uint32(dx) {
		goto bJ
	}
	bc = dy
bK:
	n = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if n <= 0 {
		goto bL
	}
	am = n - 1
	dD = 100
	iI = base.I32_div_u_s(am, dD)
	iJ = base.I32_div_u_s(am, int32(400))
	iK = base.I32_rem_u_s(n, dD)
	if n&3 == 0 {
		goto bM
	}
bN:
	iL = base.I32_rem_u_s(n, int32(400))
	if iL != 0 {
		goto bO
	}
	dE = 10466528
bP:
	dF = dE
bQ:
	iM = *(*int32)(unsafe.Add(b, uint32(dF+bc<<2-4)))
	dG = int32(uint32(am)>>2) - iI + iJ + am*365 + iM
bR:
	dH = int32(uint32(al)>>4)&31 + dG
	if dH < ai {
		goto bS
	}
	if ai != dH {
		goto bT
	}
	kJ = *(*float64)(unsafe.Add(b, uint32(f)+16))
	dI = *(*int32)(unsafe.Add(b, uint32(f)+12))
	dJ = 14
	dK = 63
	iN = int32(*(*uint16)(unsafe.Add(b, uint32(f)+24)))
	dL = 3
	dM = 4
	dN = 60
	dO = 9
	dP = 31
	dQ = 3600
	kK = *(*float64)(unsafe.Add(b, uint32(z)+16))
	iO = int32(*(*uint16)(unsafe.Add(b, uint32(z)+24)))
	if base.F64_gt(base.F64_add(kJ, base.F64_convert_i32_s((int32(uint32(dI)>>(uint(dJ)%32))&dK+base.I32_extend16_s(iN<<(uint(dL)%32))>>(uint(dM)%32))*dN+int32(uint32(dI)>>(uint(dO)%32))&dP*dQ)), base.F64_add(kK, base.F64_convert_i32_s((int32(uint32(al)>>(uint(dJ)%32))&dK+base.I32_extend16_s(iO<<(uint(dL)%32))>>(uint(dM)%32))*dN+int32(uint32(al)>>(uint(dO)%32))&dP*dQ))) != 0 {
		goto bU
	}
	dR = 2
bV:
	dS = dR
bW:
	dT = dS
	dU = 0
bX:
	m.StepsLeft = a - 1
	Fn5987(m, f)
	b = m.M
	a = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, i)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, z)
	b = m.M
	a = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto b
	}
	if dU != 0 {
		goto h
	}
	c = dT
	goto a
b:
	m.StepsLeft = a
	return 0
bq:
	a8 = c2
	goto br
bs:
	c5 = 0
	c6 = c5 - k
	ia = base.I32_rem_u_s(c6, int32(100))
	a9 = k + 1
	ib = base.I32_div_s(a9, int32(400))
	ic = base.I32_div_s(a9, int32(-100))
	id = base.I32_div_s(a9, int32(4))
	if k&3 == c5 {
		goto bY
	}
bZ:
	ie = base.I32_rem_u_s(c6, int32(400))
	if ie != 0 {
		goto b0
	}
	c7 = 10466528
b1:
	c8 = c7
b2:
	ig = *(*int32)(unsafe.Add(b, uint32(c8+a8<<2-4)))
	dc = ig + (id + k*365 + ic + ib)
	goto by
bY:
	if ia != 0 {
		c8 = 10466528
		goto b2
	}
	goto bZ
b0:
	c7 = 10466576
	goto b1
bt:
	if ij != 0 {
		db = 10466528
		goto bx
	}
	goto bu
bv:
	da = 10466576
	goto bw
bz:
	m.StepsLeft = a - 1
	Fn5987(m, f)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto b
	}
	goto c
bA:
	ba = dd
	goto bB
bC:
	df = 0
	dg = df - l
	io = base.I32_rem_u_s(dg, int32(100))
	bb = l + 1
	ip = base.I32_div_s(bb, int32(400))
	iq = base.I32_div_s(bb, int32(-100))
	ir = base.I32_div_s(bb, int32(4))
	if l&3 == df {
		goto b3
	}
b4:
	is = base.I32_rem_u_s(dg, int32(400))
	if is != 0 {
		goto b5
	}
	dh = 10466528
b6:
	di = dh
b7:
	it = *(*int32)(unsafe.Add(b, uint32(di+ba<<2-4)))
	dm = it + (ir + l*365 + iq + ip)
	goto bI
b3:
	if io != 0 {
		di = 10466528
		goto b7
	}
	goto b4
b5:
	dh = 10466576
	goto b6
bD:
	if iw != 0 {
		dl = 10466528
		goto bH
	}
	goto bE
bF:
	dk = 10466576
	goto bG
bJ:
	bc = dx
	goto bK
bL:
	dz = 0
	dA = dz - n
	iC = base.I32_rem_u_s(dA, int32(100))
	bd = n + 1
	iD = base.I32_div_s(bd, int32(400))
	iE = base.I32_div_s(bd, int32(-100))
	iF = base.I32_div_s(bd, int32(4))
	if n&3 == dz {
		goto b8
	}
b9:
	iG = base.I32_rem_u_s(dA, int32(400))
	if iG != 0 {
		goto ca
	}
	dB = 10466528
cb:
	dC = dB
cc:
	iH = *(*int32)(unsafe.Add(b, uint32(dC+bc<<2-4)))
	dG = iH + (iF + n*365 + iE + iD)
	goto bR
b8:
	if iC != 0 {
		dC = 10466528
		goto cc
	}
	goto b9
ca:
	dB = 10466576
	goto cb
bM:
	if iK != 0 {
		dF = 10466528
		goto bQ
	}
	goto bN
bO:
	dE = 10466576
	goto bP
bS:
	dS = 1
	goto bW
bT:
	dT = 0
	dU = 1
	goto bX
bU:
	dR = 1
	goto bV
aD:
	be = dV
	goto aE
aF:
	dY = 0
	dZ = dY - o
	iT = base.I32_rem_u_s(dZ, int32(100))
	bf = o + 1
	iU = base.I32_div_s(bf, int32(400))
	iV = base.I32_div_s(bf, int32(-100))
	iW = base.I32_div_s(bf, int32(4))
	if o&3 == dY {
		goto cd
	}
ce:
	iX = base.I32_rem_u_s(dZ, int32(400))
	if iX != 0 {
		goto cf
	}
	d0 = 10466528
cg:
	d1 = d0
ch:
	iY = *(*int32)(unsafe.Add(b, uint32(d1+be<<2-4)))
	d5 = iY + (iW + o*365 + iV + iU)
	goto aL
cd:
	if iT != 0 {
		d1 = 10466528
		goto ch
	}
	goto ce
cf:
	d0 = 10466576
	goto cg
aG:
	if i1 != 0 {
		d4 = 10466528
		goto aK
	}
	goto aH
aI:
	d3 = 10466576
	goto aJ
aM:
	bg = d6
	goto aN
aO:
	d8 = 0
	d9 = d8 - p
	i5 = base.I32_rem_u_s(d9, int32(100))
	bh = p + 1
	i6 = base.I32_div_s(bh, int32(400))
	i7 = base.I32_div_s(bh, int32(-100))
	i8 = base.I32_div_s(bh, int32(4))
	if p&3 == d8 {
		goto ci
	}
cj:
	i9 = base.I32_rem_u_s(d9, int32(400))
	if i9 != 0 {
		goto ck
	}
	ea = 10466528
cl:
	eb = ea
cm:
	ja = *(*int32)(unsafe.Add(b, uint32(eb+bg<<2-4)))
	ef = ja + (i8 + p*365 + i7 + i6)
	goto aU
ci:
	if i5 != 0 {
		eb = 10466528
		goto cm
	}
	goto cj
ck:
	ea = 10466576
	goto cl
aP:
	if jd != 0 {
		ee = 10466528
		goto aT
	}
	goto aQ
aR:
	ed = 10466576
	goto aS
aV:
	bi = eq
	goto aW
aX:
	es = 0
	et = es - q
	jj = base.I32_rem_u_s(et, int32(100))
	bj = q + 1
	jk = base.I32_div_s(bj, int32(400))
	jl = base.I32_div_s(bj, int32(-100))
	jm = base.I32_div_s(bj, int32(4))
	if q&3 == es {
		goto cn
	}
co:
	jn = base.I32_rem_u_s(et, int32(400))
	if jn != 0 {
		goto cp
	}
	eu = 10466528
cq:
	ev = eu
cr:
	jo = *(*int32)(unsafe.Add(b, uint32(ev+bi<<2-4)))
	ez = jo + (jm + q*365 + jl + jk)
	goto a3
cn:
	if jj != 0 {
		ev = 10466528
		goto cr
	}
	goto co
cp:
	eu = 10466576
	goto cq
aY:
	if jr != 0 {
		ey = 10466528
		goto a2
	}
	goto aZ
a0:
	ex = 10466576
	goto a1
a4:
	eL = 1
	goto a8
a5:
	eM = 0
	eN = 1
	goto a9
a6:
	eK = 1
	goto a7
bj:
	m.StepsLeft = a - 1
	t = Fn6003(m, l5, float64(0))
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto b
	}
	if t == 0 {
		goto c
	}
	eS = 1
	eT = *(*int32)(unsafe.Add(b, uint32(t)+12))
	eU = eT & 15
	if uint32(eU) <= uint32(eS) {
		goto cs
	}
	bk = eU
ct:
	r = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if r <= 0 {
		goto cu
	}
	at = r - 1
	eZ = 100
	jI = base.I32_div_u_s(at, eZ)
	jJ = base.I32_div_u_s(at, int32(400))
	jK = base.I32_rem_u_s(r, eZ)
	if r&3 == 0 {
		goto cv
	}
cw:
	jL = base.I32_rem_u_s(r, int32(400))
	if jL != 0 {
		goto cx
	}
	e0 = 10466528
cy:
	e1 = e0
cz:
	jM = *(*int32)(unsafe.Add(b, uint32(e1+bk<<2-4)))
	e2 = int32(uint32(at)>>2) - jI + jJ + at*365 + jM
cA:
	m.StepsLeft = a - 1
	B = Fn6003(m, l1, float64(0))
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto b
	}
	if B == 0 {
		goto cB
	}
	e3 = 1
	au = *(*int32)(unsafe.Add(b, uint32(B)+12))
	e4 = au & 15
	if uint32(e4) <= uint32(e3) {
		goto cC
	}
	bm = e4
cD:
	e5 = -1
	e6 = e2 + int32(uint32(eT)>>4)&31
	s = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if s <= 0 {
		goto cE
	}
	av = s - 1
	fb = 100
	jV = base.I32_div_u_s(av, fb)
	jW = base.I32_div_u_s(av, int32(400))
	jX = base.I32_rem_u_s(s, fb)
	if s&3 == 0 {
		goto cF
	}
cG:
	jY = base.I32_rem_u_s(s, int32(400))
	if jY != 0 {
		goto cH
	}
	fc = 10466528
cI:
	fd = fc
cJ:
	jZ = *(*int32)(unsafe.Add(b, uint32(fd+bm<<2-4)))
	fe = int32(uint32(av)>>2) - jV + jW + av*365 + jZ
cK:
	ff = fe + int32(uint32(au)>>4)&31
	if ff < e6 {
		aw = e5
		goto o
	}
	if ff <= e6 {
		goto cL
	}
cM:
	aw = 1
o:
	m.StepsLeft = a - 1
	Fn5987(m, B)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, t)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto b
	}
	m.StepsLeft = a
	return aw
cs:
	bk = eS
	goto ct
cu:
	eV = 0
	eW = eV - r
	jC = base.I32_rem_u_s(eW, int32(100))
	bl = r + 1
	jD = base.I32_div_s(bl, int32(400))
	jE = base.I32_div_s(bl, int32(-100))
	jF = base.I32_div_s(bl, int32(4))
	if r&3 == eV {
		goto cN
	}
cO:
	jG = base.I32_rem_u_s(eW, int32(400))
	if jG != 0 {
		goto cP
	}
	eX = 10466528
cQ:
	eY = eX
cR:
	jH = *(*int32)(unsafe.Add(b, uint32(eY+bk<<2-4)))
	e2 = jH + (jF + r*365 + jE + jD)
	goto cA
cN:
	if jC != 0 {
		eY = 10466528
		goto cR
	}
	goto cO
cP:
	eX = 10466576
	goto cQ
cv:
	if jK != 0 {
		e1 = 10466528
		goto cz
	}
	goto cw
cx:
	e0 = 10466576
	goto cy
cB:
	m.StepsLeft = a - 1
	Fn5987(m, t)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto b
	}
	goto c
cC:
	bm = e3
	goto cD
cE:
	e7 = 0
	e8 = e7 - s
	jP = base.I32_rem_u_s(e8, int32(100))
	bn = s + 1
	jQ = base.I32_div_s(bn, int32(400))
	jR = base.I32_div_s(bn, int32(-100))
	jS = base.I32_div_s(bn, int32(4))
	if s&3 == e7 {
		goto cS
	}
cT:
	jT = base.I32_rem_u_s(e8, int32(400))
	if jT != 0 {
		goto cU
	}
	e9 = 10466528
cV:
	fa = e9
cW:
	jU = *(*int32)(unsafe.Add(b, uint32(fa+bm<<2-4)))
	fe = jU + (jS + s*365 + jR + jQ)
	goto cK
cS:
	if jP != 0 {
		fa = 10466528
		goto cW
	}
	goto cT
cU:
	e9 = 10466576
	goto cV
cF:
	if jX != 0 {
		fd = 10466528
		goto cJ
	}
	goto cG
cH:
	fc = 10466576
	goto cI
cL:
	kP = *(*float64)(unsafe.Add(b, uint32(B)+16))
	fg = 14
	fh = 63
	j0 = int32(*(*uint16)(unsafe.Add(b, uint32(B)+24)))
	fi = 3
	fj = 4
	fk = 60
	fl = 9
	fm = 31
	fn = 3600
	kQ = *(*float64)(unsafe.Add(b, uint32(t)+16))
	fo = *(*int32)(unsafe.Add(b, uint32(t)+12))
	j1 = int32(*(*uint16)(unsafe.Add(b, uint32(t)+24)))
	hW = base.F64_sub(base.F64_add(kP, base.F64_convert_i32_s((int32(uint32(au)>>(uint(fg)%32))&fh+base.I32_extend16_s(j0<<(uint(fi)%32))>>(uint(fj)%32))*fk+int32(uint32(au)>>(uint(fl)%32))&fm*fn)), base.F64_add(kQ, base.F64_convert_i32_s((int32(uint32(fo)>>(uint(fg)%32))&fh+base.I32_extend16_s(j1<<(uint(fi)%32))>>(uint(fj)%32))*fk+int32(uint32(fo)>>(uint(fl)%32))&fm*fn)))
	if base.F64_lt(hW, float64(0)) != 0 {
		aw = e5
		goto o
	}
	fp = 0
	if base.F64_gt(hW, float64(0)) == fp {
		aw = fp
		goto o
	}
	goto cM
bk:
	j4 = *(*int32)(unsafe.Add(b, uint32(fr<<2)+uint32(_consts[66])))
	ax = j4
	goto bl
bm:
	j5 = *(*int32)(unsafe.Add(b, uint32(fs<<2)+uint32(_consts[66])))
	ay = j5
	goto bn
bo:
	m.StepsLeft = a
	return 2
F:
	aA = 2
	if bo&aA != 0 {
		c = aA
		goto a
	}
	if az&2 == 0 {
		goto G
	}
	j6 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	fv = 15
	fw = j6 & fv
	j7 = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	fx = j7 & fv
	if uint32(fw) < uint32(fx) {
		goto cX
	}
	if uint32(fw) <= uint32(fx) {
		goto G
	}
	goto d
bp:
	m.StepsLeft = a
	return -1
G:
	if bo&4 != 0 {
		c = aA
		goto a
	}
	if az&4 == 0 {
		goto H
	}
	j8 = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	fy = 4
	fz = 31
	fA = int32(uint32(j8)>>(uint(fy)%32)) & fz
	j9 = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	fB = int32(uint32(j9)>>(uint(fy)%32)) & fz
	if uint32(fA) < uint32(fB) {
		goto cY
	}
	if uint32(fA) <= uint32(fB) {
		goto H
	}
	goto d
cX:
	m.StepsLeft = a
	return -1
H:
	if ay != ax {
		c = aA
		goto a
	}
	if 8 <= uint32(az) {
		goto cZ
	}
c0:
	m.StepsLeft = a
	return 0
cY:
	m.StepsLeft = a
	return -1
cZ:
	bp = -1
	fC = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	fD = 9
	fE = 31
	fF = int32(uint32(fC)>>(uint(fD)%32)) & fE
	fG = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	fH = int32(uint32(fG)>>(uint(fD)%32)) & fE
	if uint32(fF) < uint32(fH) {
		c = bp
		goto a
	}
	if uint32(fH) < uint32(fF) {
		goto d
	}
	fI = 14
	fJ = 63
	fK = int32(uint32(fC)>>(uint(fI)%32)) & fJ
	fL = int32(uint32(fG)>>(uint(fI)%32)) & fJ
	if uint32(fK) < uint32(fL) {
		c = bp
		goto a
	}
	if uint32(fL) < uint32(fK) {
		goto d
	}
	hX = *(*float64)(unsafe.Add(b, uint32(l1)+16))
	hY = *(*float64)(unsafe.Add(b, uint32(l5)+16))
	if base.F64_lt(hX, hY) != 0 {
		c = bp
		goto a
	}
	if base.F64_gt(hX, hY) != 0 {
		c = 1
		goto a
	}
	goto c0
ax:
	ka = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = ka
	goto ay
az:
	kb = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	e = kb
	goto aA
aB:
	switch l3 - 1 {
	case 0:
		goto c1
	case 1:
		goto c2
	case 2:
	default:
		c = h
		goto a
	}
	switch l7 - 1 {
	case 0:
		goto c3
	case 1:
		goto c4
	case 2:
		goto c5
	default:
		c = h
		goto a
	}
c2:
	switch l7 - 1 {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2:
		goto c8
	default:
		c = h
		goto a
	}
c1:
	switch l7 - 1 {
	case 0:
		goto c9
	case 1:
		goto da
	case 2:
	default:
		c = h
		goto a
	}
	P = e
db:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	fU = bw - 9
	if int32(1)<<(uint(fU)%32)&8388627 != 0 {
		goto dc
	}
	fV = 0
dd:
	if fV != 0 {
		goto de
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if fW != 0 {
		goto df
	}
	f2 = P
	bz = bw
dg:
	bA = 0
	if bz == bA {
		bC = bA
		goto I
	}
	bB = f2 + 1
	f3 = bz
dh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch f3 {
	case 0:
		bC = bA
		goto I
	default:
	case 9, 10, 13, 32:
		goto di
	}
	bC = -1
I:
	C = bC
i:
	m.StepsLeft = a
	return C
da:
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if fP != 0 {
		goto dj
	}
	fT = e
dk:
	kd = int32(*(*uint8)(unsafe.Add(b, uint32(fT))))
	if kd == 0 {
		goto dl
	}
J:
	bv = -1
K:
	m.StepsLeft = a
	return bv
c9:
	if d == e {
		goto dm
	}
	if d == 0 {
		goto dn
	}
	if e == 0 {
		goto do
	}
	bq = d
	br = e
dp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	kc = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if fM != kc {
		goto dq
	}
	fN = 1
	if fM != 0 {
		bq = bq + fN
		br = br + fN
		goto dp
	}
	N = 1
l:
	if N != 0 {
		goto dr
	}
	fO = 2
ds:
	m.StepsLeft = a
	return fO
dm:
	N = 1
	goto l
dn:
	N = 0
	goto l
do:
	N = 0
	goto l
dq:
	N = 0
	goto l
dr:
	fO = 0
	goto ds
p:
	bv = 1
	goto K
dj:
	bs = d + 1
	bt = e
	O = fP
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	switch bu {
	case 0:
		goto p
	default:
	case 9, 10, 13:
		goto du
	}
	if uint32(O) < uint32(bu) {
		goto J
	}
	if O == bu {
		goto L
	}
	goto p
dv:
	fT = fR
	goto dk
L:
	fQ = 1
	fR = bt + fQ
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if fS != 0 {
		bs = bs + fQ
		bt = fR
		O = fS
		goto dt
	}
	goto dv
du:
	if O == 32 {
		goto L
	}
	if uint32(O) <= 31 {
		goto J
	}
	goto p
dl:
	bv = 0
	goto K
dw:
	C = 1
	goto i
dx:
	C = 1
	goto i
dc:
	fV = base.B2i32(uint32(fU) <= 23)
	goto dd
de:
	P = P + 1
	goto db
df:
	bx = d
	by = P
	aB = fW
	aC = bw
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aC {
	case 0:
		goto dx
	default:
	case 9, 10, 13, 32:
		goto dz
	}
	fZ = aB & 255
	if uint32(fZ) < uint32(aC) {
		goto dA
	}
	if fZ != aC {
		goto dw
	}
	Q = by + 1
M:
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(bx)+1)))
	if f1 != 0 {
		bx = bx + 1
		by = Q
		aB = f1
		aC = f0
		goto dy
	}
	f2 = Q
	bz = f0
	goto dg
dz:
	if aB&255 == 32 {
		goto dB
	}
	if uint32(aB&255) <= 31 {
		goto dC
	}
	C = 1
	goto i
dB:
	fX = by
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = fX + 1
	ke = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	fY = ke - 9
	if 23 < uint32(fY) {
		Q = aD
		goto M
	}
	if int32(1)<<(uint(fY)%32)&8388627 != 0 {
		fX = aD
		goto dD
	}
	Q = aD
	goto M
dC:
	C = -1
	goto i
dA:
	C = -1
	goto i
di:
	kf = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	bB = bB + 1
	f3 = kf
	goto dh
c8:
	S = e
dE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	gl = bL - 9
	if int32(1)<<(uint(gl)%32)&8388627 != 0 {
		goto dF
	}
	gm = 0
dG:
	if gm != 0 {
		goto dH
	}
	gn = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if gn != 0 {
		goto dI
	}
	gx = S
	bO = bL
dJ:
	bP = 0
	if bO == bP {
		aH = bP
		goto q
	}
	bQ = gx + 1
	gy = bO
dK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch gy {
	case 0:
		aH = bP
		goto q
	default:
	case 9, 10, 13, 32:
		goto dL
	}
	aH = -1
q:
	w = aH
f:
	m.StepsLeft = a
	return w
c7:
	f9 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f9 != 0 {
		goto dM
	}
	gj = e
dN:
	kh = int32(*(*uint8)(unsafe.Add(b, uint32(gj))))
	if kh != 0 {
		goto dO
	}
	gk = 0
dP:
	bK = gk
N:
	aF = bK
r:
	m.StepsLeft = a
	return aF
c6:
	f4 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if f4 != 0 {
		goto dQ
	}
	f8 = d
dR:
	kg = int32(*(*uint8)(unsafe.Add(b, uint32(f8))))
	if kg == 0 {
		goto dS
	}
O:
	bG = 1
P:
	m.StepsLeft = a
	return bG
s:
	bG = -1
	goto P
dQ:
	bD = e + 1
	bE = d
	R = f4
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	switch bF {
	case 0:
		goto s
	default:
	case 9, 10, 13:
		goto dU
	}
	if uint32(R) < uint32(bF) {
		goto O
	}
	if R == bF {
		goto Q
	}
	goto s
dV:
	f8 = f6
	goto dR
Q:
	f5 = 1
	f6 = bE + f5
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	if f7 != 0 {
		bD = bD + f5
		bE = f6
		R = f7
		goto dT
	}
	goto dV
dU:
	if R == 32 {
		goto Q
	}
	if uint32(R) <= 31 {
		goto O
	}
	goto s
dS:
	bG = 0
	goto P
dM:
	bH = 1
	D = f9
	bI = d + bH
	bJ = e
dW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	switch aE {
	case 0:
		bK = bH
		goto N
	default:
	case 9, 10, 13, 32:
		goto dX
	}
	if 32 < uint32(aE) {
		goto dY
	}
	gd = 1
dZ:
	ge = D - 9
	gf = 0
	if base.B2i32(23 < uint32(ge))|base.B2i32(int32(1)<<(uint(ge)%32)&8388627 == gf) == gf {
		aF = gd
		goto r
	}
	if uint32(D) < uint32(aE) {
		aF = -1
		goto r
	}
	if D != aE {
		bK = bH
		goto N
	}
d0:
	gg = 1
	gh = bJ + gg
	gi = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if gi != 0 {
		D = gi
		bI = bI + gg
		bJ = gh
		goto dW
	}
	gj = gh
	goto dN
dX:
	ga = D - 9
	if int32(1)<<(uint(ga)%32)&8388627 != 0 {
		goto d1
	}
	gb = 0
d2:
	if gb != 0 {
		goto d0
	}
	if uint32(D) < 32 {
		goto d3
	}
	gc = 1
d4:
	aF = gc
	goto r
d1:
	gb = base.B2i32(uint32(ga) <= 23)
	goto d2
d3:
	gc = -1
	goto d4
dY:
	gd = -1
	goto dZ
dO:
	gk = -1
	goto dP
d5:
	w = 1
	goto f
dF:
	gm = base.B2i32(uint32(gl) <= 23)
	goto dG
dH:
	S = S + 1
	goto dE
dI:
	bM = d
	bN = S
	T = bL
	E = gn
d6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch T {
	case 0:
		goto d5
	default:
	case 9, 10, 13, 32:
		goto d7
	}
	gt = E - 9
	gu = 0
	if base.B2i32(23 < uint32(gt))|base.B2i32(int32(1)<<(uint(gt)%32)&8388627 == gu) == gu {
		goto d8
	}
	if uint32(E) < uint32(T) {
		goto d9
	}
	if T != E {
		aH = 1
		goto q
	}
	U = bN + 1
R:
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	gw = int32(*(*uint8)(unsafe.Add(b, uint32(bM)+1)))
	if gw != 0 {
		bM = bM + 1
		bN = U
		T = gv
		E = gw
		goto d6
	}
	gx = U
	bO = gv
	goto dJ
d7:
	gp = E - 9
	gq = 0
	if base.B2i32(23 < uint32(gp))|base.B2i32(int32(1)<<(uint(gp)%32)&8388627 == gq) == gq {
		goto ea
	}
	if uint32(E) <= 31 {
		goto eb
	}
	w = 1
	goto f
ea:
	gr = bN
ec:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = gr + 1
	ki = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	gs = ki - 9
	if 23 < uint32(gs) {
		U = aG
		goto R
	}
	if int32(1)<<(uint(gs)%32)&8388627 != 0 {
		gr = aG
		goto ec
	}
	U = aG
	goto R
eb:
	w = -1
	goto f
d8:
	if !(33 <= uint32(T)) {
		w = 1
		goto f
	}
	w = -1
	goto f
d9:
	w = -1
	goto f
dL:
	kj = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	bQ = bQ + 1
	gy = kj
	goto dK
c5:
	aa = d
ed:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	gW = aN - 9
	gX = 0
	if base.B2i32(23 < uint32(gW))|base.B2i32(int32(1)<<(uint(gW)%32)&8388627 == gX) == gX {
		goto ee
	}
	H = e
ef:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	gY = aO - 9
	gZ = 0
	if base.B2i32(23 < uint32(gY))|base.B2i32(int32(1)<<(uint(gY)%32)&8388627 == gZ) == gZ {
		goto eg
	}
	if aN != 0 {
		goto eh
	}
	cb = aO
	hg = H
ei:
	cc = 0
	if cb == cc {
		ce = cc
		goto t
	}
	hh = cb
	cd = hg + 1
ej:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch hh {
	case 0:
		ce = cc
		goto t
	default:
	case 9, 10, 13, 32:
		goto ek
	}
	aR = -1
u:
	m.StepsLeft = a
	return aR
c4:
	X = d
el:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	gJ = bY - 9
	if int32(1)<<(uint(gJ)%32)&8388627 != 0 {
		goto em
	}
	gK = 0
en:
	if gK != 0 {
		goto eo
	}
	gL = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if gL != 0 {
		goto ep
	}
	gU = X
	b1 = bY
eq:
	b2 = 0
	if b1 == b2 {
		aM = b2
		goto v
	}
	b3 = gU + 1
	gV = b1
er:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch gV {
	case 0:
		aM = b2
		goto v
	default:
	case 9, 10, 13, 32:
		goto es
	}
	aM = 1
v:
	x = aM
g:
	m.StepsLeft = a
	return x
c3:
	V = d
et:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	gz = bR - 9
	if int32(1)<<(uint(gz)%32)&8388627 != 0 {
		goto eu
	}
	gA = 0
ev:
	if gA != 0 {
		goto ew
	}
	gB = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if gB != 0 {
		goto ex
	}
	gH = V
	bU = bR
ey:
	bV = 0
	if bU == bV {
		bX = bV
		goto S
	}
	bW = gH + 1
	gI = bU
ez:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch gI {
	case 0:
		bX = bV
		goto S
	default:
	case 9, 10, 13, 32:
		goto eA
	}
	bX = 1
S:
	F = bX
j:
	m.StepsLeft = a
	return F
eB:
	F = -1
	goto j
eC:
	F = -1
	goto j
eu:
	gA = base.B2i32(uint32(gz) <= 23)
	goto ev
ew:
	V = V + 1
	goto et
ex:
	bS = e
	bT = V
	aI = gB
	aJ = bR
eD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aJ {
	case 0:
		goto eC
	default:
	case 9, 10, 13, 32:
		goto eE
	}
	gE = aI & 255
	if uint32(gE) < uint32(aJ) {
		goto eF
	}
	if gE != aJ {
		goto eB
	}
	W = bT + 1
T:
	gF = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	gG = int32(*(*uint8)(unsafe.Add(b, uint32(bS)+1)))
	if gG != 0 {
		bS = bS + 1
		bT = W
		aI = gG
		aJ = gF
		goto eD
	}
	gH = W
	bU = gF
	goto ey
eE:
	if aI&255 == 32 {
		goto eG
	}
	if uint32(aI&255) <= 31 {
		goto eH
	}
	F = -1
	goto j
eG:
	gC = bT
eI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = gC + 1
	kk = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	gD = kk - 9
	if 23 < uint32(gD) {
		W = aK
		goto T
	}
	if int32(1)<<(uint(gD)%32)&8388627 != 0 {
		gC = aK
		goto eI
	}
	W = aK
	goto T
eH:
	F = 1
	goto j
eF:
	F = 1
	goto j
eA:
	kl = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	bW = bW + 1
	gI = kl
	goto ez
eJ:
	x = -1
	goto g
em:
	gK = base.B2i32(uint32(gJ) <= 23)
	goto en
eo:
	X = X + 1
	goto el
ep:
	bZ = e
	b0 = X
	Y = bY
	G = gL
eK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch Y {
	case 0:
		goto eJ
	default:
	case 9, 10, 13, 32:
		goto eL
	}
	gQ = G - 9
	gR = 0
	if base.B2i32(23 < uint32(gQ))|base.B2i32(int32(1)<<(uint(gQ)%32)&8388627 == gR) == gR {
		goto eM
	}
	if uint32(G) < uint32(Y) {
		goto eN
	}
	if Y != G {
		aM = 1
		goto v
	}
	Z = b0 + 1
U:
	gS = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	gT = int32(*(*uint8)(unsafe.Add(b, uint32(bZ)+1)))
	if gT != 0 {
		bZ = bZ + 1
		b0 = Z
		Y = gS
		G = gT
		goto eK
	}
	gU = Z
	b1 = gS
	goto eq
eL:
	gM = G - 9
	gN = 0
	if base.B2i32(23 < uint32(gM))|base.B2i32(int32(1)<<(uint(gM)%32)&8388627 == gN) == gN {
		goto eO
	}
	if uint32(G) <= 31 {
		goto eP
	}
	x = -1
	goto g
eO:
	gO = b0
eQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = gO + 1
	km = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	gP = km - 9
	if 23 < uint32(gP) {
		Z = aL
		goto U
	}
	if int32(1)<<(uint(gP)%32)&8388627 != 0 {
		gO = aL
		goto eQ
	}
	Z = aL
	goto U
eP:
	x = 1
	goto g
eM:
	if !(33 <= uint32(Y)) {
		x = -1
		goto g
	}
	x = 1
	goto g
eN:
	x = -1
	goto g
es:
	kn = int32(*(*uint8)(unsafe.Add(b, uint32(b3))))
	b3 = b3 + 1
	gV = kn
	goto er
ee:
	aa = aa + 1
	goto ed
eg:
	H = H + 1
	goto ef
t:
	aR = ce
	goto u
eh:
	if aO != 0 {
		goto eR
	}
	hc = aN
	hd = aa
	he = H
eS:
	hf = hc
	b9 = hd + 1
eT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch hf {
	case 0:
		ca = he
		goto V
	default:
	case 9, 10, 13, 32:
		goto eU
	}
eV:
	ce = 1
	goto t
V:
	ks = int32(*(*uint8)(unsafe.Add(b, uint32(ca))))
	cb = ks
	hg = ca
	goto ei
eR:
	I = aO
	J = aN
	aP = aa
	b4 = H
eW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g0 = J - 9
	g1 = 0
	if base.B2i32(23 < uint32(g0))|base.B2i32(int32(1)<<(uint(g0)%32)&8388627 == g1) == g1 {
		goto eX
	}
	if uint32(J) < uint32(I) {
		aR = -1
		goto u
	}
	if I != J {
		goto eV
	}
	ha = 1
	kq = int32(*(*uint8)(unsafe.Add(b, uint32(aP)+1)))
	aQ = kq
	b8 = aP + ha
	ab = b4 + ha
eY:
	if aQ == 0 {
		ca = ab
		goto V
	}
	hb = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if hb != 0 {
		I = hb
		J = aQ
		aP = b8
		b4 = ab
		goto eW
	}
	hc = aQ
	hd = b8
	he = ab
	goto eS
eX:
	g2 = I - 9
	if int32(1)<<(uint(g2)%32)&8388627 != 0 {
		goto eZ
	}
	g3 = 0
e0:
	if g3 == 0 {
		aR = J - I
		goto u
	}
	b5 = J
	b6 = aP
e1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g4 = b5 - 9
	g5 = 0
	if base.B2i32(23 < uint32(g4))|base.B2i32(int32(1)<<(uint(g4)%32)&8388627 == g5) == g5 {
		goto e2
	}
	g7 = I
	b7 = b4
e3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g8 = g7 - 9
	if base.B2i32(23 < uint32(g8))|base.B2i32(int32(1)<<(uint(g8)%32)&8388627 == 0) != 0 {
		aQ = b5
		b8 = b6
		ab = b7
		goto eY
	}
	g9 = b7 + 1
	kp = int32(*(*uint8)(unsafe.Add(b, uint32(g9))))
	g7 = kp
	b7 = g9
	goto e3
eZ:
	g3 = base.B2i32(uint32(g2) <= 23)
	goto e0
e2:
	g6 = b6 + 1
	ko = int32(*(*uint8)(unsafe.Add(b, uint32(g6))))
	b5 = ko
	b6 = g6
	goto e1
eU:
	kr = int32(*(*uint8)(unsafe.Add(b, uint32(b9))))
	hf = kr
	b9 = b9 + 1
	goto eT
ek:
	kt = int32(*(*uint8)(unsafe.Add(b, uint32(cd))))
	hh = kt
	cd = cd + 1
	goto ej
aw:
	cf = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if cf == cg {
		goto e4
	}
	if cf == 0 {
		goto e5
	}
	if cg == 0 {
		goto e6
	}
	ch = cf
	ci = cg
e7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	ku = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	if hj != ku {
		goto e8
	}
	hk = 1
	if hj != 0 {
		ch = ch + hk
		ci = ci + hk
		goto e7
	}
	ac = 1
m:
	if ac == 0 {
		goto e9
	}
	cj = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	if cj == ck {
		goto fa
	}
	if cj == 0 {
		goto fb
	}
	if ck == 0 {
		goto fc
	}
	cl = cj
	cm = ck
fd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hl = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	kv = int32(*(*uint8)(unsafe.Add(b, uint32(cm))))
	if hl != kv {
		goto fe
	}
	hm = 1
	if hl != 0 {
		cl = cl + hm
		cm = cm + hm
		goto fd
	}
	ad = 1
n:
	if ad != 0 {
		m.StepsLeft = a
		return 0
	}
e9:
	m.StepsLeft = a
	return 2
e4:
	ac = 1
	goto m
e5:
	ac = 0
	goto m
e6:
	ac = 0
	goto m
e8:
	ac = 0
	goto m
fa:
	ad = 1
	goto n
fb:
	ad = 0
	goto n
fc:
	ad = 0
	goto n
fe:
	ad = 0
	goto n
W:
	kx = *(*int32)(unsafe.Add(b, uint32(l5)))
	switch kx - 13 {
	case 0:
		goto ff
	case 1:
		goto fg
	default:
		c = h
		goto a
	}
au:
	kT = *(*float32)(unsafe.Add(b, uint32(l1)+8))
	K = base.F64_promote_f32(kT)
	goto W
av:
	kR = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	K = kR
	goto W
X:
	if base.F64_ne(K, K) != 0 {
		goto fh
	}
	if base.F64_ne(u, u)|base.F64_gt(u, K) != 0 {
		c = -1
		goto a
	}
	if base.F64_lt(u, K) != 0 {
		goto d
	}
	if base.F64_ne(u, K) != 0 {
		goto fi
	}
	ho = 0
fj:
	m.StepsLeft = a
	return ho
ff:
	kU = *(*float32)(unsafe.Add(b, uint32(l5)+8))
	u = base.F64_promote_f32(kU)
	goto X
fg:
	kS = *(*float64)(unsafe.Add(b, uint32(l5)+8))
	u = kS
	goto X
fh:
	m.StepsLeft = a
	return base.F64_eq(u, u)
fi:
	ho = 2
	goto fj
ar:
	m.StepsLeft = a
	return 0
as:
	hq = 1
	goto at
C:
	m.StepsLeft = a
	return -1
fk:
	if aS == 0 {
		c = 0
		goto a
	}
	goto C
aq:
	cn = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if cn != co {
		goto fl
	}
fm:
	hw = 0
fn:
	aS = hw
Y:
	if aS <= 0 {
		goto fk
	}
	goto d
fl:
	if cn == 0 {
		goto fo
	}
	if co == 0 {
		goto fp
	}
	cp = cn
	cq = co
fq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kz = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	ht = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	hu = kz - ht
	if hu != 0 {
		hw = hu
		goto fn
	}
	hv = 1
	if ht != 0 {
		cp = cp + hv
		cq = cq + hv
		goto fq
	}
	goto fm
fo:
	aS = -1
	goto Y
fp:
	aS = 1
	goto Y
an:
	cr = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if cr != cs {
		goto fr
	}
fs:
	hC = 0
ft:
	aT = hC
Z:
	hD = 0
	m.StepsLeft = a
	return base.B2i32(hD < aT) - base.B2i32(aT < hD)
fr:
	if cr == 0 {
		goto fu
	}
	if cs == 0 {
		goto fv
	}
	ct = cr
	cu = cs
fw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kA = int32(*(*uint8)(unsafe.Add(b, uint32(ct))))
	hz = int32(*(*uint8)(unsafe.Add(b, uint32(cu))))
	hA = kA - hz
	if hA != 0 {
		hC = hA
		goto ft
	}
	hB = 1
	if hz != 0 {
		ct = ct + hB
		cu = cu + hB
		goto fw
	}
	goto fs
fu:
	aT = -1
	goto Z
fv:
	aT = 1
	goto Z
ao:
	hE = 1
	goto ap
y:
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	hN = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if cH != hN {
		goto fx
	}
	if cH == 45 {
		goto fy
	}
	cI = 1
fz:
	hO = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	hP = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	if hO != hP {
		goto fA
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(hI))))
	hQ = int32(*(*uint8)(unsafe.Add(b, uint32(ae+1))))
	if base.B2i32(cJ == 0)|base.B2i32(cJ != hQ) != 0 {
		cN = cJ
		cO = hQ
		goto aa
	}
	hT = 2
	cK = aW + hT
	cL = ae + hT
fB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(cL))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(cK))))
	if aZ == 0 {
		cN = aZ
		cO = cM
		goto aa
	}
	hR = 1
	if aZ == cM {
		cK = cK + hR
		cL = cL + hR
		goto fB
	}
	cN = aZ
	cO = cM
aa:
	a0 = (cN - cO) * cI
ab:
	hS = 0
	m.StepsLeft = a
	return base.B2i32(hS < a0) - base.B2i32(a0 < hS)
fx:
	a0 = hN - cH
	goto ab
fy:
	cI = -1
	goto fz
fA:
	a0 = (hO - hP) * cI
	goto ab
}
func Fn7225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cF, gx, c, d, cG, gy, gz, gA, gB, f, r, cH, cI, al, cJ, cK int32
	var cL, cM, cN, gC, gD, gE, cO, cP, am, gF, gG, cQ, cR, cS, cT, cU int32
	var cV, cW, gH, gI, gJ, gK, cX, an, T, gL, cY, gM, gN, gO, cZ, c0 int32
	var c1, c2, gP, gQ, gR, c3, c4, c5, c6, c7, c8, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, a6, c9, g4, a7, g5, E, g6, ao, ap int32
	var g7, da, s, U, g8, g9, ha, a8, db, a9, ba, dc, hb, dd, aq, bb int32
	var de, bc, bd, df, hc, dg, ar, dh, hd, he, hf, hg, hh, hi, n, be int32
	var bf, di, V, dj, dk, bg, dl, hj, dm, hk, hl, hm, bh, hn, ho, hp int32
	var dn, bi, do, dp, hq, dq, dr, ds, dt, du, dv, W, dw, bj, dx, dy int32
	var hr, dz, hs, ht, hu, hv, hw, bk, hx, h, hy, as, hz, dA, dB, dC int32
	var dD, w, X, bl, dE, dF, bm, bn, dG, hA, dH, at, dI, bo, bp, dJ int32
	var hB, dK, au, dL, bq, x, hC, br, dM, bs, bt, dN, hD, dO, av, bu int32
	var dP, bv, bw, dQ, hE, dR, aw, dS, hF, hG, hH, hI, hJ, hK, o, bx int32
	var by, dT, Y, dU, dV, bz, dW, hL, dX, hM, hN, hO, bA, hP, hQ, hR int32
	var dY, dZ, bB, d0, hS, d1, d2, d3, d4, d5, d6, Z, hT, d7, d8, aa int32
	var hU, hV, hW, hX, hY, hZ, d9, ax, h0, ea, h1, h2, eb, h3, h4, h5 int32
	var h6, h7, h8, ec, h9, ia, ib, ic, id, bC, ie, ay, ig, ih, ii, ij int32
	var ik, il, ed, im, in, io, ip, iq, ir, is, it, ee, iu, iv, ef, bD int32
	var iw, az, ix, iy, iz, iA, iB, iC, eg, iD, iE, iF, iG, iH, eh, iI int32
	var iJ, ei, iK, ej, iL, ek, iM, el, iN, em, iO, aA, iP, en, aB, bE int32
	var eo, ep, eq, iQ, y, bF, bG, er, bH, bI, es, iR, et, aC, bJ, eu int32
	var bK, bL, ev, iS, ew, aD, ex, iT, iU, iV, iW, iX, iY, iZ, p, bM int32
	var bN, ey, ab, ez, eA, bO, eB, i0, eC, i1, i2, i3, bP, i4, i5, i6 int32
	var bQ, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aE, aF, eM, t, I, J int32
	var bR, bS, eN, bT, bU, eO, i7, eP, aG, bV, eQ, bW, bX, eR, i8, eS int32
	var aH, eT, i9, ja, jb, jc, jd, je, jf, aI, q, bY, bZ, eU, ac, eV int32
	var eW, b0, eX, jg, eY, jh, ji, jj, b1, jk, jl, jm, eZ, b2, e0, e1 int32
	var jn, ad, jo, jp, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, jq, ff, fg, fh, fi, fj, fk, K, L, fl, b3, fm, aJ, jr, fn int32
	var js, jt, ju, jv, jw, b4, jx, fo, jy, jz, jA, jB, jC, v, aK, jD int32
	var jE, aL, jF, aM, jG, ae, aN, jH, jI, jJ, jK, b5, jL, k, jM, aO int32
	var jN, j, jO, fp, aP, fq, jP, jQ, jR, jS, fr, b6, fs, jT, jU, jV int32
	var jW, ft, aQ, jX, fu, af, b7, b8, fv, b9, ca, fw, jY, fx, aR, cb int32
	var fy, cc, cd, fz, jZ, fA, aS, j0, j1, j2, fB, fC, fD, aT, fE, j3 int32
	var j4, j5, j6, fF, fG, ce, l, u, F, z, cf, cg, fH, ch, ci, fI int32
	var j7, fJ, aU, cj, fK, ck, cl, fL, j8, fM, aV, fN, j9, ka, kb, cm int32
	var fO, cn, co, fP, kc, fQ, aW, cp, fR, cq, cr, fS, kd, fT, N, fU int32
	var cs, ct, fV, cu, cv, fW, ke, fX, aX, ag, ah, fY, kf, kg, kh, aY int32
	var aZ, ki, A, B, C, fZ, f0, kj, kk, kl, O, P, f1, ai, f2, km int32
	var kn, ko, kp, f3, kq, f4, f5, f6, f7, kr, Q, R, ks, f8, kt, f9 int32
	var ku, kv, ga, kw, aj, kx, cw, ky, kz, kA, cx, kB, kC, gb, S, D int32
	var gc, kD, kE, kF, kG, gd, kH, kI, kJ, G, kK, kL, kM, ge, gf, gg int32
	var cy, kN, gh, kO, kP, kQ, a0, gi, kR, kS, kT, kU, kV, kW, kX, cz int32
	var gj, a1, H, gk, cA, cB, gl, kY, gm, a2, gn, kZ, k0, k1, a3, k2 int32
	var k3, k4, k5, a4, k6, i, k7, k8, k9, la, lb, lc, gp, ld, le, lf int32
	var lg, lh, gq, gr, gs, gt, gu, gv, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, lv, lw, a5, ak, lx, g, gw, e int32
	var cC, cD, cE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gQ, gV, gY, g2, hu, hW, h3, h7, ib, ii, in, ip, iu, iz, iE, iG
	_, _, _, _, _, _, _, _ = ju, jA, lb, lg, ll, lo, ls, lv
	cF = 0
	gx = m.G0
	c = gx - 256
	m.G0 = c
	if l1 == cF {
		e = cF
		goto b
	}
	d = l1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cG != 0 {
		goto ak
	}
	f = 1
al:
	r = 0
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch cH - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2, 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	case 7:
		goto as
	case 8, 10, 12:
		goto at
	case 9, 11, 13, 14, 15, 16, 18, 19:
		g = r
		goto c
	case 17:
		goto au
	default:
	}
	em = 8562208
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	m.StepsLeft = b - 1
	Fn7224(m, l0, 0, 1954, em, 8736317, c)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return e
av:
	e = g
	goto b
ak:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	gA = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, gy, d, gz)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB == 0 {
		f = gA
		goto al
	}
a:
	m.StepsLeft = b
	return 0
c:
	gw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if gw == 0 {
		e = g
		goto b
	}
	if 0 <= g {
		d = gw
		goto aj
	}
	goto av
p:
	jK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jK != 1 {
		goto aw
	}
	m.StepsLeft = b - 1
	k = Fn5314(m, 0, 3640)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	if k == 0 {
		goto ax
	}
	j = 0
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	switch jO {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
		i = j
	}
d:
	m.StepsLeft = b - 1
	Fn5325(m, k, 3641, l0)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, i)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5318(m, k)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if f == 0 {
		goto Q
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	lb = Fn5291(m, la, 8664280)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gp == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	ld = Fn7225(m, l0, gp)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if 0 <= ld {
		goto R
	}
	e = -1
	goto b
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae == 0 {
		goto aB
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = jJ
	goto p
i:
	m.StepsLeft = b - 1
	Fn5318(m, aM)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	goto S
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aL = 0
	m.StepsLeft = b - 1
	Fn5484(m, aL, aL, aL, 21, aL)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	aM = h
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aK = 0
	m.StepsLeft = b - 1
	Fn5484(m, aK, aK, aK, 21, aK)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5318(m, v)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto S
T:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if eo == 0 {
		goto aC
	}
	y = eo
	bF = dA
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	er = 8509289
	if bG == er {
		goto aE
	}
	if bG == 0 {
		goto aF
	}
	bH = bG
	bI = er
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if es != iR {
		goto aH
	}
	et = 1
	if es != 0 {
		bH = bH + et
		bI = bI + et
		goto aG
	}
	aC = 1
r:
	if aC != 0 {
		goto aI
	}
aJ:
	if f == 0 {
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ex != 0 {
		goto aK
	}
aL:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	iX = Fn7232(m, iW, y, l0)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if iX != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5317(m, h, y)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
U:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bN == 0 {
		goto aM
	}
	if bM == 0 {
		goto j
	}
	ey = bM
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if ab <= ez {
		goto aO
	}
	bQ = ez
	eD = ey
	eE = bN
aP:
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + 1
	eF = bQ << 2
	*(*int32)(unsafe.Add(a, uint32(eD+eF))) = d
	*(*int32)(unsafe.Add(a, uint32(eF+eE))) = y
j:
	eG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if eG == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	eH = Fn10596(m, eG)
	a = m.M
	b = m.StepsLeft
	eI = 0
	if eI < eH {
		goto aR
	}
	eJ = eI
aS:
	eK = eJ
aT:
	if eK != 0 {
		goto aU
	}
	eL = 1
aV:
	aE = eL
	aF = bF
V:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if eM != 0 {
		goto aW
	}
	b3 = aE
	fm = aF
aX:
	aJ = 0
	if bE|(base.B2i32(f == aJ)|base.B2i32(fm == aJ)|base.B2i32(b3 != aJ)) == aJ {
		goto aY
	}
	b4 = 0
	if base.B2i32(b3 == b4)&base.B2i32(f != b4)&bE == b4 {
		goto s
	}
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cE
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = cE
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = cE
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fo = c + 232
	m.StepsLeft = b - 1
	jy = Fn7228(m, jx, fo)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	jA = Fn7229(m, fo, l0)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	Fn5325(m, h, 3639, l0)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	aM = h
	goto i
W:
	en = 0
	aB = en
	bE = en
	goto T
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aA = 0
	m.StepsLeft = b - 1
	Fn5484(m, aA, aA, aA, 21, aA)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	e = -1
	goto b
aq:
	el = 8562208
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = el
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8644090
	m.StepsLeft = b - 1
	Fn7224(m, l0, 0, 1953, el, 8736243, c+224)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	e = -1
	goto b
ap:
	ek = 8562208
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 8644362
	m.StepsLeft = b - 1
	Fn7224(m, l0, 0, 1953, ek, 8736243, c+208)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	e = -1
	goto b
au:
	ej = 8562208
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8636048
	m.StepsLeft = b - 1
	Fn7224(m, l0, 0, 1953, ej, 8736243, c+192)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	e = -1
	goto b
an:
	ei = 8562208
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ei
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8644382
	m.StepsLeft = b - 1
	Fn7224(m, l0, 0, 1953, ei, 8736243, c+176)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	e = -1
	goto b
at:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eh == 0 {
		g = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 4294967296
	m.StepsLeft = b - 1
	iI = Fn7225(m, l0, eh)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	g = iI
	goto c
as:
	if f == 0 {
		g = r
		goto c
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ir == 0 {
		g = r
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	it = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if it == 2 {
		goto a0
	}
	ee = 8686453
a1:
	m.StepsLeft = b - 1
	iu = Fn5291(m, is, ee)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ef != 0 {
		goto a2
	}
a3:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if iD == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	iG = Fn5291(m, eg, 8664082)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	g = r
	goto c
ar:
	if f == 0 {
		g = r
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h2 == 2 {
		goto a5
	}
	eb = 8648525
a6:
	m.StepsLeft = b - 1
	h3 = Fn5291(m, h1, eb)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	h7 = Fn5291(m, h5, h6)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ec == 0 {
		goto X
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if h9 == 0 {
		goto X
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ib = Fn5291(m, ia, 8724185)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	bC = Fn7231(m, id, 2)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if bC == 0 {
		goto a7
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ii = Fn5291(m, ih, bC)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[ik].(func(*base.Module, int32))(m, bC)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
X:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	im = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if im == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	ip = Fn5291(m, ed, 8663987)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	g = r
	goto c
ao:
	if f == 0 {
		g = r
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if d8 == 0 {
		g = r
		goto c
	}
	m.StepsLeft = b - 1
	aa = Fn7231(m, d8, 3)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if aa != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	ax = 0
	m.StepsLeft = b - 1
	Fn5484(m, ax, ax, ax, 21, ax)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if aa != 0 {
		goto ba
	}
	ea = -1
bb:
	g = ea
	goto c
am:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cI != 0 {
		goto bc
	}
bd:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an == 0 {
		goto be
	}
	gM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(an)))
	gO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cZ = gN
	c0 = gM
	c1 = gO
bf:
	if f == 0 {
		goto bg
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c2 != 0 {
		goto bh
	}
bi:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	gQ = Fn5291(m, gP, 8664608)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c3 == 0 {
		goto Y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if c4 == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	c5 = Fn10596(m, c4)
	a = m.M
	b = m.StepsLeft
	c6 = 0
	if c6 < c5 {
		goto bk
	}
	c7 = c6
bl:
	c8 = c7
bm:
	if c8 <= 0 {
		goto Y
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+12))
	m.StepsLeft = b - 1
	gV = Fn5291(m, gS, gU)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	gY = Fn5291(m, gX, 8665135)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
Y:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	g2 = Fn5291(m, g0, g1)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	a6 = c2
bn:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g4 != 1 {
		goto bo
	}
	if c9 != 1 {
		goto bp
	}
	m.StepsLeft = b - 1
	h = Fn5314(m, 0, 3638)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if h == 0 {
		goto bq
	}
	dA = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dB == dA {
		goto W
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == 0 {
		goto W
	}
	dD = 0
	w = dC
	X = dD
	bl = 4
	dE = dD
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 8419573
	if w == dF {
		goto bs
	}
	if w == 0 {
		goto bt
	}
	bm = w
	bn = dF
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if dG != hA {
		goto bv
	}
	dH = 1
	if dG != 0 {
		bm = bm + dH
		bn = bn + dH
		goto bu
	}
	at = 1
t:
	if at == 0 {
		goto bw
	}
bx:
	dL = 0
	bq = 1
by:
	m.StepsLeft = b - 1
	x = Fn5465(m, d, dL)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if x == 0 {
		Z = X
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dM = 8509289
	if br == dM {
		goto bz
	}
	if br == 0 {
		goto bA
	}
	bs = br
	bt = dM
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if dN != hD {
		goto bC
	}
	dO = 1
	if dN != 0 {
		bs = bs + dO
		bt = bt + dO
		goto bB
	}
	av = 1
v:
	if av != 0 {
		goto bD
	}
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dS != 0 {
		goto bF
	}
bG:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	hJ = Fn7228(m, hI, x)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+20))
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if by == 0 {
		goto bH
	}
	if bx == 0 {
		goto k
	}
	dT = bx
bI:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if Y <= dU {
		goto bJ
	}
	dY = dT
	dZ = by
	bB = dU
bK:
	*(*int32)(unsafe.Add(a, uint32(o))) = bB + 1
	d0 = bB << 2
	*(*int32)(unsafe.Add(a, uint32(dY+d0))) = d
	*(*int32)(unsafe.Add(a, uint32(d0+dZ))) = x
k:
	if hJ == 0 {
		goto bL
	}
bM:
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if d1 == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	d2 = Fn10596(m, d1)
	a = m.M
	b = m.StepsLeft
	d3 = 0
	if d3 < d2 {
		goto bO
	}
	d4 = d3
bP:
	d5 = d4
bQ:
	if d5 != 0 {
		goto bR
	}
	d6 = 1
bS:
	Z = d6
u:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d7 = *(*int32)(unsafe.Add(a, uint32(hT+bl)))
	if d7 != 0 {
		w = d7
		X = Z
		bl = bl + 4
		dE = bq
		goto br
	}
	aB = Z
	bE = base.B2i32(bq != 0)
	goto T
bc:
	al = cI
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if cJ == 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	cK = Fn10596(m, cJ)
	a = m.M
	b = m.StepsLeft
	cL = 0
	if cL < cK {
		goto bV
	}
	cM = cL
bW:
	cN = cM
bX:
	if 0 < cN {
		goto bY
	}
bZ:
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if cX != 0 {
		al = cX
		goto bT
	}
	goto bd
bU:
	cN = 0
	goto bX
bV:
	cM = cK
	goto bW
bY:
	gC = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	gD = Fn5150(m, gC, c+232)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if cO == 0 {
		goto b0
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cQ == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	cR = Fn10596(m, cQ)
	a = m.M
	b = m.StepsLeft
	cS = 0
	if cS < cR {
		goto b2
	}
	cT = cS
b3:
	cU = cT
b4:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if cU == 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn5152(m, cV)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto bZ
b0:
	cP = -1
	if gD < 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8516003
	m.StepsLeft = b - 1
	Fn7224(m, l0, d, 91, 0, 8461360, c+144)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	e = cP
	goto b
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	am = 0
	m.StepsLeft = b - 1
	Fn5484(m, am, am, am, 21, am)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	e = cP
	goto b
b1:
	cU = 0
	goto b4
b2:
	cT = cR
	goto b3
b5:
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cW
	m.StepsLeft = b - 1
	Fn7224(m, l0, 0, 1955, cW, 8736273, c+160)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn5152(m, gI)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	e = -1
	goto b
be:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = T
	m.StepsLeft = b - 1
	Fn7224(m, T, T, 115, T, 8728909, c+128)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cY = 0
	cZ = T
	c0 = cY
	c1 = cY
	goto bf
bg:
	a6 = 0
	goto bn
bh:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 1
	goto bi
bj:
	c8 = 0
	goto bm
bk:
	c7 = c5
	goto bl
bo:
	if c9 != 1 {
		goto b7
	}
	m.StepsLeft = b - 1
	E = Fn5314(m, 0, 3638)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if E == 0 {
		goto aZ
	}
	ao = d
	ap = 0
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if g7 == 1 {
		goto b9
	}
	dy = ap
ca:
	if base.B2i32(f == 0)|dy != 0 {
		goto Z
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = cC
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dz = c + 232
	m.StepsLeft = b - 1
	hs = Fn7228(m, hr, dz)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	hu = Fn7229(m, dz, l0)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
Z:
	m.StepsLeft = b - 1
	Fn5325(m, E, 3639, l0)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	aM = E
	goto i
b7:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a7
	m.StepsLeft = b - 1
	Fn7224(m, l0, a7, 115, a7, 8728909, c+112)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	e = -1
	goto b
b9:
	da = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if da != 0 {
		goto cb
	}
	bj = ap
cc:
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if dx != 0 {
		ao = dx
		ap = bj
		goto b8
	}
	dy = bj
	goto ca
cb:
	s = da
	U = ap
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	g9 = Fn5465(m, d, g8)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 != s {
		W = U
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	db = 8509289
	if a8 == db {
		goto ce
	}
	if a8 == 0 {
		goto cf
	}
	a9 = a8
	ba = db
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if dc != hb {
		goto ch
	}
	dd = 1
	if dc != 0 {
		a9 = a9 + dd
		ba = ba + dd
		goto cg
	}
	aq = 1
x:
	if aq != 0 {
		goto ci
	}
cj:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dh != 0 {
		goto ck
	}
cl:
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	hh = Fn7228(m, hg, s)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bf == 0 {
		goto cm
	}
	if be == 0 {
		goto l
	}
	di = be
cn:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if V <= dj {
		goto co
	}
	dn = bf
	bi = dj
	do = di
cp:
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
	dp = bi << 2
	*(*int32)(unsafe.Add(a, uint32(do+dp))) = d
	*(*int32)(unsafe.Add(a, uint32(dp+dn))) = s
l:
	if hh == 0 {
		goto cq
	}
cr:
	dq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dq == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	dr = Fn10596(m, dq)
	a = m.M
	b = m.StepsLeft
	ds = 0
	if ds < dr {
		goto ct
	}
	dt = ds
cu:
	du = dt
cv:
	if du != 0 {
		goto cw
	}
	dv = 1
cx:
	W = dv
w:
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if dw != 0 {
		s = dw
		U = W
		goto cd
	}
	bj = W
	goto cc
ce:
	aq = 1
	goto x
cf:
	aq = 0
	goto x
ch:
	aq = 0
	goto x
ci:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	de = 8568525
	if bb == de {
		goto cy
	}
	if bb == 0 {
		goto cz
	}
	bc = bb
	bd = de
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if df != hc {
		goto cB
	}
	dg = 1
	if df != 0 {
		bc = bc + dg
		bd = bd + dg
		goto cA
	}
	ar = 1
y:
	if ar != 0 {
		W = U
		goto w
	}
	goto cj
cy:
	ar = 1
	goto y
cz:
	ar = 0
	goto y
cB:
	ar = 0
	goto y
ck:
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	he = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, hd, s, d)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he == 0 {
		W = U
		goto w
	}
	goto cl
cm:
	if be != 0 {
		goto l
	}
	di = 0
	goto cn
co:
	if V <= 0 {
		goto cC
	}
	if 268435455 < uint32(V) {
		v = E
		goto e
	}
	dk = 1
	bg = int32(uint32(V+dk)>>(uint(dk)%32)) + V
cD:
	dl = bg << 2
	hj = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	dm = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, bf, dl)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if dm == 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dm
	hl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	hm = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	bh = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, hl, dl)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if bh == 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bh
	ho = *(*int32)(unsafe.Add(a, uint32(n)))
	hp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dn = hp
	bi = ho
	do = bh
	goto cp
cC:
	bg = 16
	goto cD
cq:
	m.StepsLeft = b - 1
	Fn5317(m, E, s)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto cr
cs:
	du = 0
	goto cv
ct:
	dt = dr
	goto cu
cw:
	dv = U
	goto cx
bp:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bk
	m.StepsLeft = b - 1
	Fn7224(m, l0, bk, 115, bk, 8728909, c+96)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	e = -1
	goto b
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	as = 0
	m.StepsLeft = b - 1
	Fn5484(m, as, as, as, 21, as)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	e = -1
	goto b
bs:
	at = 1
	goto t
bt:
	at = 0
	goto t
bv:
	at = 0
	goto t
bw:
	dI = 8762000
	if w == dI {
		goto cE
	}
	if w == 0 {
		goto cF
	}
	bo = w
	bp = dI
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if dJ != hB {
		goto cH
	}
	dK = 1
	if dJ != 0 {
		bo = bo + dK
		bp = bp + dK
		goto cG
	}
	au = 1
z:
	if au == 0 {
		dL = w
		bq = dE
		goto by
	}
	goto bx
cE:
	au = 1
	goto z
cF:
	au = 0
	goto z
cH:
	au = 0
	goto z
bz:
	av = 1
	goto v
bA:
	av = 0
	goto v
bC:
	av = 0
	goto v
bD:
	bu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dP = 8568525
	if bu == dP {
		goto cI
	}
	if bu == 0 {
		goto cJ
	}
	bv = bu
	bw = dP
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if dQ != hE {
		goto cL
	}
	dR = 1
	if dQ != 0 {
		bv = bv + dR
		bw = bw + dR
		goto cK
	}
	aw = 1
A:
	if aw != 0 {
		Z = X
		goto u
	}
	goto bE
cI:
	aw = 1
	goto A
cJ:
	aw = 0
	goto A
cL:
	aw = 0
	goto A
bF:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	hG = m.T0[dS].(func(*base.Module, int32, int32, int32) int32)(m, hF, x, d)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if hG == 0 {
		Z = X
		goto u
	}
	goto bG
bH:
	if bx != 0 {
		goto k
	}
	dT = 0
	goto bI
bJ:
	if Y <= 0 {
		goto cM
	}
	if 268435455 < uint32(Y) {
		v = h
		goto e
	}
	dV = 1
	bz = int32(uint32(Y+dV)>>(uint(dV)%32)) + Y
cN:
	dW = bz << 2
	hL = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	dX = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, by, dW)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if dX == 0 {
		v = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dX
	hN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	hO = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	bA = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, hN, dW)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if bA == 0 {
		v = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bA
	hQ = *(*int32)(unsafe.Add(a, uint32(o)))
	hR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dY = bA
	dZ = hR
	bB = hQ
	goto bK
cM:
	bz = 16
	goto cN
bL:
	m.StepsLeft = b - 1
	Fn5317(m, h, x)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto bM
bN:
	d5 = 0
	goto bQ
bO:
	d4 = d2
	goto bP
bR:
	d6 = X
	goto bS
a9:
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	hW = Fn5291(m, hV, aa)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[hY].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if aa != 0 {
		goto cO
	}
	d9 = -1
cP:
	g = d9
	goto c
cO:
	d9 = 0
	goto cP
ba:
	ea = 0
	goto bb
a5:
	eb = 8648524
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	ay = 0
	m.StepsLeft = b - 1
	Fn5484(m, ay, ay, ay, 21, ay)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	e = -1
	goto b
a8:
	m.StepsLeft = b - 1
	in = Fn5291(m, ed, 8753521)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	g = r
	goto c
a0:
	ee = 8686452
	goto a1
a2:
	m.StepsLeft = b - 1
	bD = Fn7231(m, ef, 1)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if bD == 0 {
		goto cQ
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	iz = Fn5291(m, iy, bD)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[iB].(func(*base.Module, int32))(m, bD)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto a3
cQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	az = 0
	m.StepsLeft = b - 1
	Fn5484(m, az, az, az, 21, az)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	e = -1
	goto b
a4:
	m.StepsLeft = b - 1
	iE = Fn5291(m, eg, 8753808)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	g = r
	goto c
aC:
	ep = 1
	m.StepsLeft = b - 1
	eq = Fn5465(m, d, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if eq == 0 {
		aE = aB
		aF = ep
		goto V
	}
	y = eq
	bF = ep
	goto aD
aE:
	aC = 1
	goto r
aF:
	aC = 0
	goto r
aH:
	aC = 0
	goto r
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eu = 8568525
	if bJ == eu {
		goto cR
	}
	if bJ == 0 {
		goto cS
	}
	bK = bJ
	bL = eu
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if ev != iS {
		goto cU
	}
	ew = 1
	if ev != 0 {
		bK = bK + ew
		bL = bL + ew
		goto cT
	}
	aD = 1
B:
	if aD != 0 {
		aE = aB
		aF = bF
		goto V
	}
	goto aJ
cR:
	aD = 1
	goto B
cS:
	aD = 0
	goto B
cU:
	aD = 0
	goto B
aK:
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	iU = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, iT, y, d)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU == 0 {
		goto U
	}
	goto aL
aM:
	if bM != 0 {
		goto j
	}
	ey = 0
	goto aN
aO:
	if ab <= 0 {
		goto cV
	}
	if 268435455 < uint32(ab) {
		v = h
		goto e
	}
	eA = 1
	bO = int32(uint32(ab+eA)>>(uint(eA)%32)) + ab
cW:
	eB = bO << 2
	i0 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	eC = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, bN, eB)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if eC == 0 {
		v = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = eC
	i2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	i3 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	bP = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, i2, eB)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if bP == 0 {
		v = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bP
	i5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	bQ = i6
	eD = bP
	eE = i5
	goto aP
cV:
	bO = 16
	goto cW
aQ:
	eK = 0
	goto aT
aR:
	eJ = eH
	goto aS
aU:
	eL = aB
	goto aV
aW:
	t = eM
	I = aE
	J = aF
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if bR == 0 {
		K = I
		L = J
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	eN = 8509289
	if bS == eN {
		goto cY
	}
	if bS == 0 {
		goto cZ
	}
	bT = bS
	bU = eN
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if eO != i7 {
		goto c1
	}
	eP = 1
	if eO != 0 {
		bT = bT + eP
		bU = bU + eP
		goto c0
	}
	aG = 1
C:
	if aG != 0 {
		goto c2
	}
c3:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eT != 0 {
		goto c4
	}
c5:
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jd = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	je = Fn7232(m, jc, jd, l0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		ad = aI
		goto D
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bZ == 0 {
		goto c6
	}
	if bY == 0 {
		ad = aI
		goto D
	}
	eU = bY
c7:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if ac <= eV {
		goto c8
	}
	eZ = bZ
	b2 = eV
	e0 = eU
c9:
	e1 = b2 << 2
	*(*int32)(unsafe.Add(a, uint32(eZ+e1))) = aI
	*(*int32)(unsafe.Add(a, uint32(q))) = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(e0+e1))) = d
	jn = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ad = jn
D:
	if base.B2i32(f == 0)|je != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	Fn5317(m, h, ad)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(t)+36))
	e2 = jp
db:
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	if e3 == 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	e4 = Fn10596(m, e3)
	a = m.M
	b = m.StepsLeft
	e5 = 0
	if e5 < e4 {
		goto dd
	}
	e6 = e5
de:
	e7 = e6
df:
	if e7 != 0 {
		goto dg
	}
	e8 = 1
dh:
	K = e8
	L = J
m:
	fl = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if fl != 0 {
		t = fl
		I = K
		J = L
		goto cX
	}
	b3 = K
	fm = L
	goto aX
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if e9 == 0 {
		K = I
		L = J
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	if fa == 0 {
		goto di
	}
	m.StepsLeft = b - 1
	fb = Fn10596(m, fa)
	a = m.M
	b = m.StepsLeft
	fc = 0
	if fc < fb {
		goto dj
	}
	fd = fc
dk:
	fe = fd
dl:
	if fe != 0 {
		K = I
		L = J
		goto m
	}
	jq = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ff = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	if ff == 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	fg = Fn10596(m, ff)
	a = m.M
	b = m.StepsLeft
	fh = 0
	if fh < fg {
		goto dn
	}
	fi = fh
do:
	fj = fi
dp:
	if fj != 0 {
		goto dq
	}
	fk = 1
dr:
	K = I
	L = fk
	goto m
cY:
	aG = 1
	goto C
cZ:
	aG = 0
	goto C
c1:
	aG = 0
	goto C
c2:
	bV = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	eQ = 8568525
	if bV == eQ {
		goto ds
	}
	if bV == 0 {
		goto dt
	}
	bW = bV
	bX = eQ
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if eR != i8 {
		goto dv
	}
	eS = 1
	if eR != 0 {
		bW = bW + eS
		bX = bX + eS
		goto du
	}
	aH = 1
E:
	if aH != 0 {
		goto aa
	}
	goto c3
ds:
	aH = 1
	goto E
dt:
	aH = 0
	goto E
dv:
	aH = 0
	goto E
c4:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ja = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, i9, t, d)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja == 0 {
		goto aa
	}
	goto c5
c6:
	if bY != 0 {
		ad = aI
		goto D
	}
	eU = 0
	goto c7
c8:
	if ac <= 0 {
		goto dw
	}
	if 268435455 < uint32(ac) {
		goto q
	}
	eW = 1
	b0 = int32(uint32(ac+eW)>>(uint(eW)%32)) + ac
dx:
	eX = b0 << 2
	jg = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	eY = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, bZ, eX)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if eY == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = eY
	ji = *(*int32)(unsafe.Add(a, uint32(q)+20))
	jj = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	b1 = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, ji, eX)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if b1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = b1
	jl = *(*int32)(unsafe.Add(a, uint32(q)))
	jm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eZ = jm
	b2 = jl
	e0 = b1
	goto c9
dw:
	b0 = 16
	goto dx
da:
	e2 = ad
	goto db
dc:
	e7 = 0
	goto df
dd:
	e6 = e4
	goto de
dg:
	e8 = I
	goto dh
di:
	fe = 0
	goto dl
dj:
	fd = fb
	goto dk
dm:
	fj = 0
	goto dp
dn:
	fi = fg
	goto do
dq:
	fk = J
	goto dr
aY:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cD
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = cD
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = cD
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fn = c + 232
	m.StepsLeft = b - 1
	js = Fn7232(m, jr, fn, l0)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ju = Fn7229(m, fn, l0)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5325(m, h, 3639, l0)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	aM = h
	goto i
aB:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aN
	m.StepsLeft = b - 1
	Fn7224(m, aN, aN, 115, aN, 8728909, c+80)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto p
aw:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b5
	m.StepsLeft = b - 1
	Fn7224(m, l0, b5, 115, b5, 8728909, c - -64)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	e = -1
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	aO = 0
	m.StepsLeft = b - 1
	Fn5484(m, aO, aO, aO, 21, aO)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	e = -1
	goto b
f:
	if R == 0 {
		goto dy
	}
	f9 = R
dz:
	m.StepsLeft = b - 1
	Fn5317(m, k, f9)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
dA:
	if Q == 0 {
		goto dB
	}
	aj = Q
dC:
	kx = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if kx == 0 {
		goto dD
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l0)))
	kA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	m.StepsLeft = b - 1
	cx = Fn5407(m, kz, kA, 1)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if cx == 0 {
		goto g
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(kC)+20))
	if gb == 0 {
		H = cx
		goto ab
	}
	S = gb
	D = cx
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if gc == 0 {
		a1 = D
		goto ac
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	kF = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, kD, S, kE)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF != 0 {
		a1 = D
		goto ac
	}
	m.StepsLeft = b - 1
	gd = Fn5469(m, S, 8543029, 8568525)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if gd != 0 {
		goto dF
	}
	cz = D
dG:
	gj = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if gj != 0 {
		S = gj
		D = cz
		goto dE
	}
	a1 = cz
ac:
	if a1 != 0 {
		H = a1
		goto ab
	}
	gn = 0
dH:
	kZ = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[kZ].(func(*base.Module, int32))(m, gn)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	i = j
	goto d
ad:
	m.StepsLeft = b - 1
	Fn5317(m, k, f6)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	Q = f5
	R = f7
	goto f
ae:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f1 == 0 {
		Q = O
		R = P
		goto f
	}
	ai = f1
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f2 == 0 {
		Q = O
		R = P
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	m.StepsLeft = b - 1
	ko = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, km, ai, kn)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if ko != 0 {
		Q = O
		R = P
		goto f
	}
	m.StepsLeft = b - 1
	f3 = Fn5469(m, ai, 8529696, 8568525)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if f3 != 0 {
		f5 = O
		f6 = f3
		f7 = P
		goto ad
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if f4 != 0 {
		ai = f4
		goto dI
	}
	Q = O
	R = P
	goto f
F:
	m.StepsLeft = b - 1
	Fn5325(m, k, 3641, l0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5318(m, k)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto Q
aA:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fG != 0 {
		goto dJ
	}
	f0 = 0
	if f != 0 {
		O = f0
		P = f0
		goto ae
	}
	goto F
az:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fD == 0 {
		i = j
		goto d
	}
	aT = fD
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fE != 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	Fn5317(m, k, aT)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
dN:
	fF = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if fF != 0 {
		aT = fF
		goto dK
	}
	i = j
	goto d
ay:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fp != 0 {
		goto dO
	}
dP:
	if f == 0 {
		goto F
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b6 == 0 {
		i = j
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fs == 0 {
		i = j
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	m.StepsLeft = b - 1
	jV = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, jT, b6, jU)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV != 0 {
		i = j
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ft == 0 {
		i = j
		goto d
	}
	aQ = ft
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if jX != 1 {
		i = j
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	if fu != 0 {
		goto dR
	}
dS:
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if fC != 0 {
		aQ = fC
		goto dQ
	}
	i = j
	goto d
dO:
	aP = fp
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fq != 0 {
		goto dU
	}
dV:
	m.StepsLeft = b - 1
	Fn5317(m, k, aP)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
dW:
	fr = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if fr != 0 {
		aP = fr
		goto dT
	}
	goto dP
dU:
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	jQ = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, jP, aP, d)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ == 0 {
		goto dW
	}
	goto dV
dR:
	af = fu
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)+36))
	if b7 == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	fv = 8509289
	if b8 == fv {
		goto dY
	}
	if b8 == 0 {
		goto dZ
	}
	b9 = b8
	ca = fv
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fw != jY {
		goto d1
	}
	fx = 1
	if fw != 0 {
		b9 = b9 + fx
		ca = ca + fx
		goto d0
	}
	aR = 1
G:
	if aR == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	fy = 8568525
	if cb == fy {
		goto d2
	}
	if cb == 0 {
		goto d3
	}
	cc = cb
	cd = fy
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fz != jZ {
		goto d5
	}
	fA = 1
	if fz != 0 {
		cc = cc + fA
		cd = cd + fA
		goto d4
	}
	aS = 1
H:
	if aS == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	j0 = Fn5316(m, k, af)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5317(m, k, af)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
n:
	fB = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if fB != 0 {
		af = fB
		goto dX
	}
	goto dS
dY:
	aR = 1
	goto G
dZ:
	aR = 0
	goto G
d1:
	aR = 0
	goto G
d2:
	aS = 1
	goto H
d3:
	aS = 0
	goto H
d5:
	aS = 0
	goto H
dL:
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	j4 = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, j3, aT, d)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 == 0 {
		goto dN
	}
	goto dM
dJ:
	ce = 0
	l = fG
	u = ce
	F = ce
	z = ce
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cf == 0 {
		goto I
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	fH = 8509289
	if cg == fH {
		goto d7
	}
	if cg == 0 {
		goto d8
	}
	ch = cg
	ci = fH
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if fI != j7 {
		goto ea
	}
	fJ = 1
	if fI != 0 {
		ch = ch + fJ
		ci = ci + fJ
		goto d9
	}
	aU = 1
J:
	if aU == 0 {
		goto I
	}
	cj = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	fK = 8568525
	if cj == fK {
		goto eb
	}
	if cj == 0 {
		goto ec
	}
	ck = cj
	cl = fK
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if fL != j8 {
		goto ee
	}
	fM = 1
	if fL != 0 {
		ck = ck + fM
		cl = cl + fM
		goto ed
	}
	aV = 1
K:
	if aV != 0 {
		goto ef
	}
I:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fN == 0 {
		aY = u
		aZ = z
		goto o
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ka = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, j9, l, d)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka != 0 {
		aY = u
		aZ = z
		goto o
	}
	A = u
	B = F
	C = z
h:
	fZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if fZ != 0 {
		l = fZ
		u = A
		F = B
		z = C
		goto d6
	}
	if f == 0 {
		goto F
	}
	if B != 0 {
		f5 = A
		f6 = B
		f7 = C
		goto ad
	}
	O = A
	P = C
	goto ae
o:
	m.StepsLeft = b - 1
	Fn5317(m, k, l)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	A = aY
	B = F
	C = aZ
	goto h
ef:
	if F != 0 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fO = 8529696
	if cm == fO {
		goto eg
	}
	if cm == 0 {
		goto eh
	}
	cn = cm
	co = fO
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if fP != kc {
		goto ej
	}
	fQ = 1
	if fP != 0 {
		cn = cn + fQ
		co = co + fQ
		goto ei
	}
	aW = 1
L:
	if aW == 0 {
		goto af
	}
	A = u
	B = l
	C = z
	goto h
d7:
	aU = 1
	goto J
d8:
	aU = 0
	goto J
ea:
	aU = 0
	goto J
eb:
	aV = 1
	goto K
ec:
	aV = 0
	goto K
ee:
	aV = 0
	goto K
af:
	if z == 0 {
		goto ek
	}
	if u != 0 {
		ag = u
		ah = z
		goto ag
	}
	cs = z
el:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fV = 8543029
	if ct == fV {
		goto em
	}
	if ct == 0 {
		goto en
	}
	cu = ct
	cv = fV
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if fW != ke {
		goto ep
	}
	fX = 1
	if fW != 0 {
		cu = cu + fX
		cv = cv + fX
		goto eo
	}
	aX = 1
M:
	if aX != 0 {
		goto eq
	}
	ag = 0
	ah = cs
ag:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fY == 0 {
		aY = ag
		aZ = ah
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	kg = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, kf, l, d)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if kg == 0 {
		A = ag
		B = F
		C = ah
		goto h
	}
	aY = ag
	aZ = ah
	goto o
eg:
	aW = 1
	goto L
eh:
	aW = 0
	goto L
ej:
	aW = 0
	goto L
er:
	if N != 0 {
		goto es
	}
	ag = u
	ah = 0
	goto ag
ek:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fR = 8569230
	if cp == fR {
		goto et
	}
	if cp == 0 {
		goto eu
	}
	cq = cp
	cr = fR
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if fS != kd {
		goto ew
	}
	fT = 1
	if fS != 0 {
		cq = cq + fT
		cr = cr + fT
		goto ev
	}
	N = 1
N:
	if N|u != 0 {
		goto er
	}
	if N != 0 {
		goto ex
	}
	fU = 0
ey:
	cs = fU
	goto el
et:
	N = 1
	goto N
eu:
	N = 0
	goto N
ew:
	N = 0
	goto N
ex:
	fU = l
	goto ey
em:
	aX = 1
	goto M
en:
	aX = 0
	goto M
ep:
	aX = 0
	goto M
eq:
	A = l
	B = F
	C = cs
	goto h
es:
	A = u
	B = F
	C = l
	goto h
dy:
	ks = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	f8 = Fn7235(m, l0, ks, 8569230)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if f8 == 0 {
		goto dA
	}
	f9 = f8
	goto dz
dB:
	kv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	ga = Fn7235(m, l0, kv, 8543029)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if ga == 0 {
		i = j
		goto d
	}
	aj = ga
	goto dC
dD:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cw
	m.StepsLeft = b - 1
	Fn7224(m, l0, cw, 115, cw, 8728909, c+32)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	i = j
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	a4 = 0
	m.StepsLeft = b - 1
	Fn5484(m, a4, a4, a4, 21, a4)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	i = j
	goto d
ez:
	k1 = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	m.StepsLeft = b - 1
	a3 = Fn5410(m, 0, k1, 8543029, H)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[k3].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5317(m, k, a3)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+24)) = 0
	i = a3
	goto d
ab:
	gk = 8762000
	if H == gk {
		goto eA
	}
	if H == 0 {
		goto eB
	}
	cA = H
	cB = gk
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gl != kY {
		goto eD
	}
	gm = 1
	if gl != 0 {
		cA = cA + gm
		cB = cB + gm
		goto eC
	}
	a2 = 1
O:
	if a2 == 0 {
		goto ez
	}
	gn = H
	goto dH
dF:
	kI = *(*int32)(unsafe.Add(a, uint32(l0)))
	kJ = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	m.StepsLeft = b - 1
	G = Fn5407(m, kI, kJ, 1)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if G == 0 {
		goto eE
	}
	if G == 0 {
		goto eF
	}
	m.StepsLeft = b - 1
	ge = Fn10596(m, G)
	a = m.M
	b = m.StepsLeft
	gf = 0
	if gf < ge {
		goto eG
	}
	gg = gf
eH:
	cy = gg
eI:
	if cy < 2 {
		a0 = G
		goto P
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(G+cy-2))))
	if kN != 46 {
		a0 = G
		goto P
	}
	m.StepsLeft = b - 1
	gh = Fn5036(m, G, 8683458)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if gh != 0 {
		a0 = gh
		goto P
	}
	kP = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[kP].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto g
eE:
	kL = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[kL].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto g
P:
	m.StepsLeft = b - 1
	gi = Fn5169(m, D, a0, c+232)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[kS].(func(*base.Module, int32))(m, a0)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[kU].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if gi != 0 {
		goto eJ
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+232))
	cz = kX
	goto dG
eF:
	cy = 0
	goto eI
eG:
	gg = ge
	goto eH
eJ:
	if gi < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8515951
	m.StepsLeft = b - 1
	Fn7224(m, l0, S, 91, 0, 8461360, c+48)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	i = j
	goto d
eA:
	a2 = 1
	goto O
eB:
	a2 = 0
	goto O
eD:
	a2 = 0
	goto O
R:
	if f == 0 {
		goto ah
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	lg = Fn5291(m, lf, 8680981)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if gq == 0 {
		goto ai
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	if gr == 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	gs = Fn10596(m, gr)
	a = m.M
	b = m.StepsLeft
	gt = 0
	if gt < gs {
		goto eL
	}
	gu = gt
eM:
	gv = gu
eN:
	if gv <= 0 {
		goto ai
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	m.StepsLeft = b - 1
	ll = Fn5291(m, li, lk)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	lo = Fn5291(m, ln, 8665135)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
ai:
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ls = Fn5291(m, lq, lr)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	lv = Fn5291(m, lu, 8664280)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if a6 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a5 == 0 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ
	g = 0
	goto c
eK:
	gv = 0
	goto eN
eL:
	gu = gs
	goto eM
eO:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	m.StepsLeft = b - 1
	Fn7224(m, ak, ak, 115, ak, 8728909, c+16)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	g = ak
	goto c
}
func Fn8392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, d, j, aj, bp, f, bq, s, ak, t, br, u, bs, bt, al, bu int32
	var am, an, ao, bv, v, ap, w, bw, x, bx, by, aq, bz, ar, as, at int32
	var bA, y, au, z, bB, A, bC, bD, av, bE, aw, ax, ay, az, bF, bG int32
	var bH, aA, B, aB, k, C, aC, aD, bI, D, bJ, bK, l, aE, E, aF int32
	var aG, bL, F, n, G, aH, H, bM, I, bN, bO, aI, bP, aJ, aK, aL int32
	var bQ, bR, J, bS, K, bT, L, bU, bV, bW, N, aM, bX, bY, aN, bZ int32
	var b0, b1, aO, h, i, b2, aP, aQ, O, P, aR, aS, b3, b4, aT, o int32
	var aU, p, aV, Q, R, e, S, aW, b5, b6, g, aX, aY, T, aZ, U int32
	var b7, V, b8, b9, a0, ca, a1, a2, a3, cb, cc, cd, ce, q, cf, a4 int32
	var W, a5, X, cg, Y, ch, ci, a6, cj, a7, a8, a9, ck, cl, Z, cm int32
	var ba, cn, co, cp, cq, cr, cs, ct, cu, r, cv, cw, bb, cx, bc, cy int32
	var cz, cA, aa, cB, ab, cC, ac, cD, cE, cF, ad, bd, cG, cH, ae, cI int32
	var be, cJ, af, cK, cL, bf, cM, bg, cN, cO, cP, ag, bh, ah, cQ, ai int32
	var cR, cS, bi, cT, bj, bk, bl, cU, bm, cV, c int32
	var bn float64
	_, _, _, _, _, _, _, _, _ = bs, bx, bC, bN, bU, b8, ch, cD, cR
	bo = m.G0
	d = bo - 32
	m.G0 = d
	j = -1
	aj = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, _consts[67]))
	if bp != 0 {
		c = j
		goto a
	}
	f = aj
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch bq - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto d
	case 7:
		goto o
	default:
	case 9:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 8
	if l2&512 == 0 {
		c = j
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = bh + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) < uint32(cQ) {
		bj = ag
		bk = bh
		bl = ah
		goto r
	}
	ai = ah
s:
	m.StepsLeft = b - 1
	cR = Fn5011(m, l0, ai, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = bi
	bk = cT
	bl = ai
r:
	*(*int32)(unsafe.Add(a, uint32(bj+bk)+16)) = 1819047278
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = bl
	c = j
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	c = bm
	goto a
p:
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	f = cP + 8
	goto h
d:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if be&65280 != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	af = Fn8393(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cL == 0 {
		c = af
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cM - 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if bg != 0 {
		c = af
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, cN)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	c = af
	goto a
o:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	i = *(*int32)(unsafe.Add(a, _consts[68]))
	if h != i {
		goto v
	}
	e = aO
	S = h
w:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+19)))
	if b5&64 != 0 {
		goto x
	}
	g = 0
y:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX&128 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aX | 128
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cc + 1
	m.StepsLeft = b - 1
	cd = Fn4501(m, S+44, 8532481, 13)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	q = 0
	m.StepsLeft = b - 1
	Fn3205(m, ce, e, S, d, q, q, q, q)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a4 == 0 {
		goto A
	}
	if a4 != 8 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if co != e {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cp & -129
	m.StepsLeft = b - 1
	cq = Fn8393(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	r = cq
B:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = cw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb == 0 {
		bm = r
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cx&-1008 != 0 {
		c = r
		goto a
	}
	bc = r
C:
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	c = bc
	goto a
n:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.StepsLeft = b - 1
	b0 = Fn8390(m, l0, aN+16, bZ, l2, l3)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	c = b0
	goto a
m:
	bn = *(*float64)(unsafe.Add(a, uint32(f)))
	if uint64(base.I64_reinterpret_f64(bn)&9223372036854775807) <= 9218868437227405311 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 7
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bS + 1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bT) {
		N = K
		aM = J
		goto F
	}
	L = K
G:
	m.StepsLeft = b - 1
	bU = Fn5011(m, l0, L, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = L
	aM = bW
F:
	bX = 48
	*(*uint8)(unsafe.Add(a, uint32(N+aM+15))) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = N
	c = 0
	goto a
l:
	aA = d + 31
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B < 0 {
		goto H
	}
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(bK)
	l = B
	aE = aA
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aE - 1
	aF = 10
	aG = base.I32_div_u_s(l, aF)
	bL = l - aG*aF | 48
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bL)
	if 9 < uint32(l) {
		l = aG
		aE = E
		goto I
	}
	F = E
J:
	n = aA - F
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto K
	}
	I = n
L:
	m.StepsLeft = b - 1
	bN = Fn5011(m, l0, I, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = aI
	aK = I
	aL = bP
M:
	if n != 0 {
		goto N
	}
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aK
	c = 0
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = au + 5
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(bB) {
		aw = y
		ax = au
		ay = z
		goto Q
	}
	A = z
R:
	m.StepsLeft = b - 1
	bC = Fn5011(m, l0, A, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = av
	ax = bE
	ay = A
Q:
	az = aw + ax
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(az)+20)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = ay
	c = 0
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = ap + 4
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(bw) {
		ar = v
		as = ap
		at = w
		goto T
	}
	x = w
U:
	m.StepsLeft = b - 1
	bx = Fn5011(m, l0, x, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = bz
	at = x
T:
	*(*int32)(unsafe.Add(a, uint32(ar+as)+16)) = 1702195828
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = at
	c = 0
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = ak + 4
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(br) {
		am = s
		an = ak
		ao = t
		goto W
	}
	u = t
X:
	m.StepsLeft = b - 1
	bs = Fn5011(m, l0, u, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = al
	an = bu
	ao = u
W:
	*(*int32)(unsafe.Add(a, uint32(am+an)+16)) = 1819047278
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = ao
	c = 0
	goto a
V:
	u = 4
	goto X
b:
	m.StepsLeft = b
	return 0
S:
	x = 4
	goto U
P:
	A = 5
	goto R
H:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aB)
	k = aB - B
	C = d + 30
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 10
	aD = base.I32_div_u_s(k, aC)
	bI = k - aD*aC | 48
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bI)
	D = C - 1
	if 9 < uint32(k) {
		k = aD
		C = D
		goto Y
	}
	bJ = 45
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bJ)
	F = D
	goto J
K:
	aH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = aH + n
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(bM) {
		aJ = G
		aK = H
		aL = aH
		goto M
	}
	I = H
	goto L
N:
	base.MemoryCopy(m, aJ+aL+16, F, n)
	goto O
D:
	m.StepsLeft = b - 1
	Fn8391(m, l0, bn, l2)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	c = 0
	goto a
E:
	L = 1
	goto G
Z:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R)+19)))
	if cz&16 == 0 {
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)+308))
	if cA != 0 {
		aj = Q + 48
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 11
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa == 0 {
		goto aa
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = cB + 1
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(cC) {
		ad = ab
		bd = aa
		goto ab
	}
	ac = ab
ac:
	m.StepsLeft = b - 1
	cD = Fn5011(m, l0, ac, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = ac
	bd = cF
ab:
	cG = 48
	*(*uint8)(unsafe.Add(a, uint32(ad+bd+15))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ad
	c = j
	goto a
v:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if b2&1 != 0 {
		goto ad
	}
	aT = h
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(o == i)
	if o == i {
		p = aU
		goto c
	}
	if o != 0 {
		aT = o
		goto ae
	}
	p = aU
c:
	aV = p
af:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if aV == 0 {
		goto Z
	}
	e = Q
	S = R
	goto w
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if aP == 0 {
		goto ag
	}
	aQ = aP + 1
	O = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = aQ - 1
	aR = 0
	aS = base.B2i32(P != aR)
	if P == aR {
		p = aS
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+288))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+O)))
	if b4 != i {
		aQ = P
		O = O + 4
		goto ah
	}
	p = aS
	goto c
ag:
	aV = 0
	goto af
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	g = e + b6<<4 + 44
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	aY = -1
	if l2&512 == 0 {
		c = aY
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto ai
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aZ + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(b7) {
		a1 = T
		a2 = aZ
		a3 = U
		goto aj
	}
	V = U
ak:
	m.StepsLeft = b - 1
	b8 = Fn5011(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = a0
	a2 = ca
	a3 = V
aj:
	*(*int32)(unsafe.Add(a, uint32(a1+a2)+16)) = 1819047278
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = a3
	c = aY
	goto a
ai:
	V = 4
	goto ak
A:
	if l2&512 != 0 {
		goto al
	}
am:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cl & -129
	Z = -1
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = cm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba == 0 {
		bm = Z
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cn&-1008 == 0 {
		bc = Z
		goto C
	}
	c = Z
	goto a
al:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = a5 + 4
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(cg) {
		a7 = a5
		a8 = X
		a9 = W
		goto ao
	}
	Y = X
ap:
	m.StepsLeft = b - 1
	ch = Fn5011(m, l0, Y, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = cj
	a8 = Y
	a9 = a6
ao:
	*(*int32)(unsafe.Add(a, uint32(a7+a9)+16)) = 1819047278
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = a8
	goto am
an:
	Y = 4
	goto ap
f:
	m.StepsLeft = b - 1
	cs = Fn8392(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cu & -129
	r = cs
	goto B
aa:
	ac = 1
	goto ac
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ + 1
	goto u
q:
	ai = 4
	goto s
}
func Fn8393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dS, i, dT, l, cg, dU, ch, dV, X, aT, Y, aU, ci, cj, dW int32
	var ck, cl, dX, cm, Z, aa, ab, aV, cn, aW, dY, dZ, d0, co, aX, j int32
	var d1, cp, d2, d3, aY, d4, d5, aZ, a0, cq, a1, d6, a2, d7, d8, cr int32
	var d9, cs, ct, cu, ea, a3, eb, a4, ec, a5, ed, ee, ef, a6, cv, eg int32
	var eh, ei, a7, cw, a8, a9, ej, ek, ac, cx, el, em, en, cy, eo, ep int32
	var eq, cz, er, es, et, eu, cA, cB, ba, ev, bb, cC, bc, ew, bd, ex int32
	var ey, cD, ez, cE, cF, cG, eA, eB, be, eC, bf, eD, bg, cH, cI, cJ int32
	var cK, eE, eF, eG, bh, eH, bi, eI, bj, eJ, eK, eL, bk, cL, eM, eN int32
	var bl, eO, eP, eQ, bm, cM, eR, eS, eT, eU, eV, cN, cO, bn, eW, bo int32
	var eX, bp, eY, eZ, e0, cP, bq, e1, e2, cQ, ad, e3, e4, e5, w, x int32
	var y, br, bs, ae, cR, C, af, cS, bt, bu, cT, bv, e6, bw, e7, e8 int32
	var cU, e9, cV, cW, cX, fa, ag, fb, fc, cY, cZ, c0, ah, ai, G, aj int32
	var bx, c1, fd, by, fe, bz, c2, bA, c3, ff, bB, fg, Q, ak, al, fh int32
	var fi, fj, am, bC, bD, R, fk, an, fl, fm, fn, fo, c, D, k, p int32
	var v, e, n, H, d, E, c4, u, I, z, bE, J, F, K, S, fp int32
	var c5, c6, c7, fq, fr, T, A, L, q, N, fs, c8, ft, fu, fv, fw int32
	var fx, c9, ao, fy, fz, fA, fB, fC, fD, fE, fF, fG, da, fH, fI, db int32
	var ap, bF, fJ, fK, fL, fM, fN, fO, dc, fP, fQ, dd, bG, fR, bH, de int32
	var bI, fS, bJ, fT, fU, df, fV, dg, dh, di, fW, fX, fY, bK, fZ, bL int32
	var f0, bM, f1, f2, f3, bN, dj, f4, f5, dk, aq, bO, dl, dm, f6, bP int32
	var f7, f8, ar, dn, bQ, do, dp, f9, bR, as, bS, dq, bT, ga, bU, gb int32
	var gc, dr, gd, ds, dt, du, ge, bV, gf, bW, gg, bX, gh, gi, gj, dv int32
	var bY, gk, dw, dx, dy, gl, at, au, bZ, gm, b0, gn, b1, dz, gp, dA int32
	var dB, dC, b2, dD, gq, gr, gs, dE, b3, dF, dG, gt, gu, gv, dH, dI int32
	var gw, gx, dJ, gy, gz, dK, gA, b4, gB, b5, gC, b6, gD, gE, gF, b7 int32
	var dL, gG, gH, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, r, O, B, o, U, s, aN, aO, aP, dM, dN int32
	var gI, aQ, gJ, gK, dO, gL, gM, P, dP, gN, b8, gO, dQ, gP, b9, gQ int32
	var V, aR, gR, gS, gT, ca, aS, cb, gU, W, gV, gW, dR, cc, cd, ce int32
	var gX, cf, gY, t, gZ, g, h int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d7, ed, ex, eJ, eO, eY, e7, fh, fT, f1, gb, gh, gq, gD, gR
	f = 0
	dS = m.G0
	i = dS - 48
	m.G0 = i
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if dT == 7 {
		goto G
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if d1 != 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(cp)+100))
	if d2 != 0 {
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if d3 != 253 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(aY)+280))
	if d4 != 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1073741823 < uint32(d5) {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aZ&32 != 0 {
		goto H
	}
	if aZ&64 == 0 {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 == 0 {
		goto K
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = eb + 1
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a4) < uint32(ec) {
		a6 = a4
		cv = a3
		goto L
	}
	a5 = a4
M:
	m.StepsLeft = b - 1
	ed = Fn5011(m, l0, a5, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = a5
	cv = ef
L:
	eg = 123
	*(*uint8)(unsafe.Add(a, uint32(a6+cv+15))) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = a6
	ei = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ei + 1
	a7 = l2 & 512
	cw = 0
	a8 = cw
	a9 = cw
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	if a8 < ej {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bg+cH+15))))
	if cI == 44 {
		goto P
	}
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cJ&64 == 0 {
		goto R
	}
S:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eE < cK {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = cK - 1
	if cI == 44 {
		goto V
	}
W:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh == 0 {
		goto X
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = eH + 1
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) < uint32(eI) {
		bk = bi
		cL = bh
		goto Y
	}
	bj = bi
Z:
	m.StepsLeft = b - 1
	eJ = Fn5011(m, l0, bj, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = bj
	cL = eL
Y:
	eM = 125
	*(*uint8)(unsafe.Add(a, uint32(bk+cL+15))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = bk
	g = 0
	h = i
b:
	m.G0 = h + 48
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b - 1
	Fn4647(m, t)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g = -1
	h = t
	goto b
h:
	m.StepsLeft = b - 1
	Fn4565(m, e)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	t = cf
	goto c
i:
	m.StepsLeft = b - 1
	Fn4565(m, cd)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	g = cc
	h = ce
	goto b
n:
	if c0 == 0 {
		goto aa
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bz == 0 {
		goto ab
	}
	bA = 1
	c3 = 123
	ff = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = ff + bA
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bB) < uint32(fg) {
		am = bB
		bC = bz
		bD = c3
		R = bA
		goto o
	}
	Q = bB
	ak = c3
	al = bA
j:
	m.StepsLeft = b - 1
	fh = Fn5011(m, l0, Q, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = Q
	bC = fj
	bD = ak
	R = al
o:
	*(*uint8)(unsafe.Add(a, uint32(am+bC+15))) = uint8(bD)
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = am
	an = 1
	fl = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fl + an
	if G == 0 {
		r = l0
		O = l2
		B = l3
		o = ah
		U = ai
		s = i
		aN = aj
		aO = R
		aP = an
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if fm == 0 {
		r = l0
		O = l2
		B = l3
		o = ah
		U = ai
		s = i
		aN = aj
		aO = R
		aP = an
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c = l0
	D = l1
	k = l2
	p = l3
	v = fo
	e = ah
	n = ai
	H = G
	d = i
	E = i + 47
	c4 = f
	u = aj
	I = i + 46
	z = R
	bE = fn
	J = an
	F = l2 & 512
	K = l2 & -33
	S = f
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE != 0 {
		goto ad
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b1+dz+15))))
	if gp != 44 {
		r = c
		O = k
		B = p
		o = e
		U = n
		s = d
		aN = u
		aO = z
		aP = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dz - 1
	r = c
	O = k
	B = p
	o = e
	U = n
	s = d
	aN = u
	aO = z
	aP = 0
k:
	if aN != 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dM&64 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dM & -97
p:
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	gI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dN <= gI {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1
	if O&512 != 0 {
		goto q
	}
	aQ = -1
	if o == 0 {
		g = aQ
		h = s
		goto b
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gJ&64 != 0 {
		g = aQ
		h = s
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(o)))
	dO = gK - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO == 0 {
		cc = aQ
		cd = o
		ce = s
		goto i
	}
	g = aQ
	h = s
	goto b
ae:
	cZ = 0
	c0 = w
	ah = x
	ai = cZ
	G = cZ
	aj = 1
	goto n
r:
	bt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bt&32 != 0 {
		goto af
	}
	if bt&64 == 0 {
		goto ag
	}
ah:
	c0 = cR
	ah = C
	ai = af
	G = cS
	aj = 0
	goto n
l:
	cR = br
	C = bs
	af = ae
	cS = ae
	goto r
d:
	if y == 0 {
		goto ae
	}
	br = w
	bs = x
	ae = y
	goto l
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2&16 != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if cg == 0 {
		br = f
		bs = f
		ae = l
		goto l
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if dU&4 != 0 {
		goto aj
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Z = dX * 24
	aa = cm + 20
	ab = f
	aV = cm
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 0
	aW = base.B2i32(Z != cn)
	if Z == cn {
		w = aW
		x = f
		y = l
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if dY != 0 {
		goto al
	}
	co = ab
am:
	aX = 24
	Z = Z - aX
	aa = aa + aX
	ab = co
	aV = aV + aX
	goto ak
ai:
	w = 1
	x = f
	y = l
	goto d
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cg == ch {
		br = f
		bs = f
		ae = l
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	X = ch << 4
	aT = dV
	Y = f
	aU = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 0
	cj = base.B2i32(X != ci)
	if X == ci {
		w = cj
		x = f
		y = l
		goto d
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if dW != 0 {
		goto ao
	}
	ck = Y
ap:
	cl = 16
	X = X - cl
	aT = aT + cl
	Y = ck
	aU = aU + 1
	goto an
ao:
	if Y != aU {
		w = cj
		x = f
		y = l
		goto d
	}
	ck = Y + 1
	goto ap
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dZ != 0 {
		w = aW
		x = f
		y = l
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if d0 != ab {
		w = aW
		x = f
		y = l
		goto d
	}
	co = ab + 1
	goto am
e:
	cQ = 1
	m.StepsLeft = b - 1
	ad = Fn4440(m, l1, 4)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+280))
	if e5 != 0 {
		cR = cQ
		C = ad
		af = j
		cS = ad
		goto r
	}
	w = cQ
	x = ad
	y = ad
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 == 0 {
		goto aq
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = cq + 4
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(d6) {
		cs = a0
		ct = a1
		cu = cq
		goto ar
	}
	a2 = a1
as:
	m.StepsLeft = b - 1
	d7 = Fn5011(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = a2
	cu = d9
ar:
	*(*int32)(unsafe.Add(a, uint32(cs+cu)+16)) = 1819047278
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = ct
	g = -1
	h = i
	goto b
aq:
	a2 = 4
	goto as
a:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aZ | 32
	goto J
K:
	a5 = 1
	goto M
f:
	a8 = a8 + 1
	a9 = a9 + 4
	goto N
s:
	eR = 58
	*(*uint8)(unsafe.Add(a, uint32(bm+cM+15))) = uint8(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = bm
	m.StepsLeft = b - 1
	Fn8394(m, l0, l2, 32)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eU = Fn8392(m, l0, cy, l2, l3)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if a7|base.B2i32(eU != -1) == 0 {
		goto at
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn == 0 {
		goto au
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = eW + 1
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bo) < uint32(eX) {
		cP = bn
		bq = bo
		goto av
	}
	bp = bo
aw:
	m.StepsLeft = b - 1
	eY = Fn5011(m, l0, bp, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = e0
	bq = bp
av:
	e1 = 44
	*(*uint8)(unsafe.Add(a, uint32(cP+bq+15))) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = bq
	goto f
t:
	m.StepsLeft = b - 1
	eO = Fn5011(m, l0, bl, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = bl
	cM = eQ
	goto s
u:
	bl = 1
	goto t
O:
	ek = *(*int32)(unsafe.Add(a, uint32(aY)+184))
	ac = *(*int32)(unsafe.Add(a, uint32(ek+a9)))
	if ac == 0 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+16)))
	if el == 0 {
		goto ax
	}
ay:
	en = *(*int32)(unsafe.Add(a, uint32(ac)))
	cy = j + en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	if eo == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn8394(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8395(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	er = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	m.StepsLeft = b - 1
	es = Fn8390(m, l0, cz+16, er, l2&-33, l3)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == -1 {
		goto az
	}
aA:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = eC + 1
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bf) < uint32(eD) {
		bm = bf
		cM = be
		goto s
	}
	bl = bf
	goto t
ax:
	em = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if em != 0 {
		goto f
	}
	goto ay
az:
	if a7 != 0 {
		goto aB
	}
aC:
	cA = -1
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cB&64 != 0 {
		g = cA
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cB & -97
	g = cA
	h = i
	goto b
aD:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ev - 4
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bb == 0 {
		goto aE
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = cC + 2
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bc) < uint32(ew) {
		cE = bb
		cF = bc
		cG = cC
		goto aF
	}
	bd = bc
aG:
	m.StepsLeft = b - 1
	ex = Fn5011(m, l0, bd, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = cD
	cF = bd
	cG = ez
aF:
	eA = 8738
	*(*uint16)(unsafe.Add(a, uint32(cE+cG)+16)) = uint16(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = cF
	goto aA
aB:
	eu = *(*int32)(unsafe.Add(a, _consts[67]))
	if eu == 0 {
		goto aD
	}
	goto aC
aE:
	bd = 2
	goto aG
P:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cH - 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cJ & -97
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	if a7 == 0 {
		g = -1
		h = i
		goto b
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn8394(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8395(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto W
X:
	bj = 1
	goto Z
at:
	cN = -1
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cO&64 != 0 {
		g = cN
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cO & -97
	g = cN
	h = i
	goto b
au:
	bp = 1
	goto aw
af:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bu == 0 {
		goto aH
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = cT + 4
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bv) < uint32(e6) {
		cV = bu
		cW = bv
		cX = cT
		goto aI
	}
	bw = bv
aJ:
	m.StepsLeft = b - 1
	e7 = Fn5011(m, l0, bw, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = cU
	cW = bw
	cX = e9
aI:
	*(*int32)(unsafe.Add(a, uint32(cV+cX)+16)) = 1819047278
	fa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = cW
	ag = -1
	if C == 0 {
		g = ag
		h = i
		goto b
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if fb&64 != 0 {
		g = ag
		h = i
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	cY = fc - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	if cY == 0 {
		cc = ag
		cd = C
		ce = i
		goto i
	}
	g = ag
	h = i
	goto b
aH:
	bw = 4
	goto aJ
ag:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bt | 32
	goto ah
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx == 0 {
		goto aK
	}
	c1 = 91
	fd = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = fd + 1
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(fe) <= uint32(by) {
		Q = by
		ak = c1
		al = f
		goto j
	}
	am = by
	bC = bx
	bD = c1
	R = f
	goto o
aK:
	Q = 1
	ak = 91
	al = f
	goto j
ab:
	c2 = 1
	Q = c2
	ak = 123
	al = c2
	goto j
g:
	c = av
	D = aw
	k = ax
	p = ay
	v = aE
	e = az
	n = aA
	H = aB
	d = aC
	E = aD
	c4 = aF
	u = aG
	I = aH
	z = aI
	bE = bE - 1
	J = aJ
	F = aK
	K = aL
	S = aM
	goto ac
v:
	m.StepsLeft = b - 1
	gw = Fn8392(m, c, dI, k, p)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if F|base.B2i32(gw != -1) == 0 {
		goto aL
	}
	if dH != 0 {
		goto aM
	}
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4 == 0 {
		goto aO
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = gB + 1
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b5) < uint32(gC) {
		b7 = b5
		dL = b4
		goto aP
	}
	b6 = b5
aQ:
	m.StepsLeft = b - 1
	gD = Fn5011(m, c, b6, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6
	dL = gF
aP:
	gG = 44
	*(*uint8)(unsafe.Add(a, uint32(b7+dL+15))) = uint8(gG)
	gH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = b7
	av = c
	aw = D
	ax = k
	ay = p
	az = e
	aA = n
	aB = H
	aC = d
	aD = E
	aE = L
	aF = q
	aG = u
	aH = I
	aI = z
	aJ = J
	aK = F
	aL = K
	aM = N
	goto g
w:
	gt = 58
	*(*uint8)(unsafe.Add(a, uint32(b3+dF+15))) = uint8(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = b3
	m.StepsLeft = b - 1
	Fn8394(m, c, k, 32)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	dH = dE
	dI = dG
	goto v
x:
	m.StepsLeft = b - 1
	gq = Fn5011(m, c, b2, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	dE = dC
	b3 = b2
	dF = gs
	dG = dD
	goto w
y:
	dC = dA
	b2 = 1
	dD = dB
	goto x
ad:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if fp&4 != 0 {
		goto aR
	}
	c5 = v + 24
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if fq != 12 {
		T = c7
		A = v
		L = c5
		q = c6
		N = S
		goto z
	}
	fr = *(*int32)(unsafe.Add(a, uint32(v)))
	T = c7
	A = fr
	L = c5
	q = c6
	N = S
z:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if fs == 0 {
		av = c
		aw = D
		ax = k
		ay = p
		az = e
		aA = n
		aB = H
		aC = d
		aD = E
		aE = L
		aF = q
		aG = u
		aH = I
		aI = z
		aJ = J
		aK = F
		aL = K
		aM = N
		goto g
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c8
	if z == c8 {
		goto aS
	}
	if q != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn8394(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8395(m, c, k, p)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK == 0 {
		goto aU
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = fZ + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bL) < uint32(f0) {
		bN = bL
		dj = bK
		goto aV
	}
	bM = bL
aW:
	m.StepsLeft = b - 1
	f1 = Fn5011(m, c, bM, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = bM
	dj = f3
aV:
	f4 = 34
	*(*uint8)(unsafe.Add(a, uint32(bN+dj+15))) = uint8(f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = bN
	if T < 0 {
		goto aX
	}
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(f8)
	ar = T
	dn = E
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = dn - 1
	do = 10
	dp = base.I32_div_u_s(ar, do)
	f9 = ar - dp*do | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(f9)
	if 9 < uint32(ar) {
		ar = dp
		dn = bQ
		goto aY
	}
	bR = bQ
aZ:
	as = E - bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS != 0 {
		goto a0
	}
	bU = as
a1:
	m.StepsLeft = b - 1
	gb = Fn5011(m, c, bU, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	gd = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = bU
	dt = dr
	du = gd
a2:
	if as != 0 {
		goto a3
	}
a4:
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = ds
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV == 0 {
		goto a5
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = gf + 1
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bW) < uint32(gg) {
		dv = bV
		bY = bW
		goto a6
	}
	bX = bW
a7:
	m.StepsLeft = b - 1
	gh = Fn5011(m, c, bX, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = gj
	bY = bX
a6:
	gk = 34
	*(*uint8)(unsafe.Add(a, uint32(dv+bY+15))) = uint8(gk)
	dw = 0
	dx = bY
	dy = A
a8:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = dx
	at = dw
	au = dy
a9:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ == 0 {
		dA = at
		dB = au
		goto y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = gm + 1
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b0) < uint32(gn) {
		dE = at
		b3 = b0
		dF = bZ
		dG = au
		goto w
	}
	dC = at
	b2 = b0
	dD = au
	goto x
aR:
	T = S
	A = v
	L = v + 16
	q = c4
	N = S + 1
	goto z
aS:
	m.StepsLeft = b - 1
	Fn8394(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8395(m, c, k, p)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	dH = 0
	dI = A
	goto v
aT:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fv != 0 {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if fw == 0 {
		goto A
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if fx == 8 {
		av = c
		aw = D
		ax = k
		ay = p
		az = e
		aA = n
		aB = H
		aC = d
		aD = E
		aE = L
		aF = q
		aG = u
		aH = I
		aI = z
		aJ = J
		aK = F
		aL = K
		aM = N
		goto g
	}
A:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if c9 != 13 {
		ap = A
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+5)))
	if fy&2 != 0 {
		goto ba
	}
bb:
	fB = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(D)))
	fD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.StepsLeft = b - 1
	fE = Fn793(m, fB, fC, fD, 1, d)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, _consts[44]))
	if fG == 0 {
		ap = fE
		goto B
	}
	if u != 0 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if da&64 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = da & -97
C:
	if e == 0 {
		t = d
		goto c
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fH&64 != 0 {
		t = d
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	db = fI - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		t = d
		goto c
	}
	cf = d
	goto h
B:
	bF = base.B2i32(c9 == 13)
	m.StepsLeft = b - 1
	Fn8394(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8395(m, c, k, p)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	fM = Fn8390(m, c, q+16, fL, K, p)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != -1 {
		at = bF
		au = ap
		goto a9
	}
	if F != 0 {
		goto bc
	}
bd:
	if u != 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dc&64 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dc & -97
D:
	if e == 0 {
		t = d
		goto c
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fP&64 != 0 {
		t = d
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	dd = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd == 0 {
		cf = d
		goto h
	}
	t = d
	goto c
ba:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if fA == 0 {
		av = c
		aw = D
		ax = k
		ay = p
		az = e
		aA = n
		aB = H
		aC = d
		aD = E
		aE = L
		aF = q
		aG = u
		aH = I
		aI = z
		aJ = J
		aK = F
		aL = K
		aM = N
		goto g
	}
	goto bb
be:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG == 0 {
		dA = bF
		dB = ap
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = fR - 4
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH == 0 {
		goto bf
	}
	de = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = de + 2
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bI) < uint32(fS) {
		dg = bI
		dh = bH
		di = de
		goto bg
	}
	bJ = bI
bh:
	m.StepsLeft = b - 1
	fT = Fn5011(m, c, bJ, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	fV = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = bJ
	dh = df
	di = fV
bg:
	fW = 8738
	*(*uint16)(unsafe.Add(a, uint32(dh+di)+16)) = uint16(fW)
	dw = bF
	dx = dg
	dy = ap
	goto a8
bc:
	fO = *(*int32)(unsafe.Add(a, _consts[67]))
	if fO == 0 {
		goto be
	}
	goto bd
bf:
	bJ = 2
	goto bh
aU:
	bM = 1
	goto aW
aX:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dk)
	aq = dk - T
	bO = I
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 10
	dm = base.I32_div_u_s(aq, dl)
	f6 = aq - dm*dl | 48
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(f6)
	bP = bO - 1
	if 9 < uint32(aq) {
		aq = dm
		bO = bP
		goto bi
	}
	f7 = 45
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(f7)
	bR = bP
	goto aZ
a0:
	dq = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = dq + as
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bT) < uint32(ga) {
		ds = bT
		dt = bS
		du = dq
		goto a2
	}
	bU = bT
	goto a1
a3:
	base.MemoryCopy(m, dt+du+16, bR, as)
	goto a4
a5:
	bX = 1
	goto a7
aL:
	if u != 0 {
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dJ&64 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dJ & -97
E:
	if e == 0 {
		t = d
		goto c
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if gy&64 != 0 {
		t = d
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = gz - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK == 0 {
		cf = d
		goto h
	}
	t = d
	goto c
aM:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto aN
aO:
	b6 = 1
	goto aQ
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = dN - 1
	if aP == 0 {
		goto bj
	}
bk:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if aO == 0 {
		goto bl
	}
	if P == 0 {
		goto bm
	}
	dQ = 125
	gP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b9 = gP + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(b9) < uint32(gQ) {
		ca = P
		aS = b9
		cb = dQ
		goto F
	}
	V = b9
	aR = dQ
m:
	m.StepsLeft = b - 1
	gR = Fn5011(m, r, V, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = gT
	aS = V
	cb = aR
F:
	*(*uint8)(unsafe.Add(a, uint32(ca+aS+15))) = uint8(cb)
	gU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = aS
	W = 0
	if o == W {
		g = W
		h = s
		goto b
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gV&64 != 0 {
		g = W
		h = s
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(o)))
	dR = gW - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		g = W
		h = s
		goto b
	}
	cc = W
	cd = o
	ce = s
	goto i
bj:
	m.StepsLeft = b - 1
	Fn8394(m, r, O, 10)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8395(m, r, O, B)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto bk
bl:
	if P == 0 {
		goto bn
	}
	dP = 93
	gN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b8 = gN + 1
	gO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(gO) <= uint32(b8) {
		V = b8
		aR = dP
		goto m
	}
	ca = P
	aS = b8
	cb = dP
	goto F
bn:
	V = 1
	aR = 93
	goto m
bm:
	V = 1
	aR = 125
	goto m
}
func Fn9430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, bA, b, h, g, i, e, f, d, av, aw, ax, E, bB, ay, bC int32
	var bD, s, S, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, F, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, az, b3, b4 int32
	var b5, aA, b6, b7, b8, b9, ca, aB, cb, G, aC, cc, cd, T, aD, aE int32
	var ce, aF, aG, U, cf, cg, ch, aH, ci, n, cj, j, H, I, ck, aI int32
	var V, W, X, aJ, aK, aL, Y, aM, Z, cl, aN, t, cm, aO, cn, co int32
	var cp, J, cq, cr, aP, cs, aQ, ct, cu, aR, K, L, aS, aT, aa, ab int32
	var ac, aU, aV, aW, ad, aX, ae, cv, aY, u, v, cw, aZ, cx, cy, cz int32
	var cA, N, O, a0, a1, af, ag, ah, a2, a3, a4, ai, a5, aj, cB, a6 int32
	var w, x, cC, a7, cD, cE, cF, cG, P, a8, cH, a9, y, cI, ba, cJ int32
	var cK, cL, cM, Q, cN, cO, bb, cP, bc, cQ, cR, cS, bd, be, cT, cU int32
	var cV, cW, cX, cY, ak, bf, bg, cZ, z, c0, bh, c1, bi, bj, bk, c2 int32
	var bl, bm, c3, al, am, an, A, B, c4, C, c5, c6, c7, c8, c9, da int32
	var bn, bo, bp, ao, ap, aq, R, db, bq, dc, dd, ar, br, bs, k, l int32
	var o, p, q, bt, de, bu, df, dg, dh, di, dj, dk, dl, bv, dm, dn int32
	var do, dp, dq, bw, bx, as, by, at, bz, dr, au, ds, dt, du, dv, dw int32
	var dx, dy, D int32
	var dz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bK, bQ, bX, b7, cc, cg, co, ct, cy, cE, cK, cQ, c7, dc
	r = 0
	bA = m.G0
	b = bA - 8624
	m.G0 = b
	h = r
	g = r
	i = r
	e = r
	f = r
	d = r
	av = r
	aw = -1
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aw != 1 {
		goto o
	}
	k = h
	l = g
	o = i
	p = e
	q = f
	bt = av
p:
	if bt == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = l
	bv = *(*int32)(unsafe.Add(a, _consts[71]))
	if bv != 0 {
		goto r
	}
s:
	dn = 0
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(dn)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	do = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	Fn4930(m, do)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, _consts[23])) = l
f:
	D = 0
c:
	m.G0 = b + 8624
	m.StepsLeft = c
	return D
a:
	dq = int32(m.ExcTag)
	dz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dq == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	m.StepsLeft = c
	return 0
o:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
	E = 1
	switch l3 {
	case 0:
	case 1:
		goto w
	case 2:
		goto x
	default:
		D = E
		goto c
	}
	if l7 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	n = Fn10596(m, l7)
	a = m.M
	c = m.StepsLeft
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if cj == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = c - 1
	H = Fn4501(m, j, 8632889, 9)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(ck) <= uint32(l5) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	aI = I + 16
	V = 0
	if l5 == V {
		Z = V
		goto h
	}
	W = aI
	X = l4
	aJ = l5
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aK == aL {
		goto z
	}
	Z = aK - aL
h:
	if Z != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = I
	cl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if cl&64 != 0 {
		goto A
	}
	aN = 262
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aN
	m.StepsLeft = c - 1
	t = Fn4978(m, l8&-8+24)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aO = t + 16
	if l8 != 0 {
		goto C
	}
D:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(l8+aO))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	co = Fn4544(m, j, 8632884, 14, b+8584)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	J = Fn4501(m, j, 8645895, 15)
	a = m.M
	c = m.StepsLeft
	if J != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, _consts[84]))
	if aR == 0 {
		goto b
	}
	if aR&2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	K = Fn4501(m, j, 8637323, 11)
	a = m.M
	c = m.StepsLeft
	if K == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(aS) <= uint32(n) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	aT = L + 16
	aa = 0
	if n == aa {
		ae = aa
		goto i
	}
	ab = aT
	ac = l7
	aU = n
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aV == aW {
		goto H
	}
	ae = aV - aW
i:
	if ae != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = L
	cv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if cv&64 != 0 {
		goto I
	}
	aY = 262
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aY
	u = aS - n
	m.StepsLeft = c - 1
	v = Fn4978(m, u&-8+24)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aZ = v + 16
	if u != 0 {
		goto K
	}
L:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aZ))) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(K))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	cy = Fn4544(m, j, 8637318, 16, b+8584)
	a = m.M
	c = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
d:
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if cA&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	N = Fn4501(m, j, 8640249, 8)
	a = m.M
	c = m.StepsLeft
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(a0) <= uint32(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	a1 = O + 16
	af = 0
	if n == af {
		aj = af
		goto j
	}
	ag = a1
	ah = l7
	a2 = n
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a3 == a4 {
		goto N
	}
	aj = a3 - a4
j:
	if aj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = O
	cB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if cB&64 != 0 {
		goto O
	}
	a6 = 262
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = a6
	w = a0 - n
	m.StepsLeft = c - 1
	x = Fn4978(m, w&-8+24)
	a = m.M
	c = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	a7 = x + 16
	if w != 0 {
		goto Q
	}
R:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(w+a7))) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	cE = Fn4544(m, j, 8640244, 13, b+8584)
	a = m.M
	c = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
e:
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if cG&4 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	P = Fn4501(m, j, 8643102, 11)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = a8
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if cH&64 != 0 {
		goto S
	}
	a9 = 262
T:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = a9
	m.StepsLeft = c - 1
	y = Fn4978(m, l5&-8+24)
	a = m.M
	c = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	ba = y + 16
	if l5 != 0 {
		goto U
	}
V:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+ba))) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	cK = Fn4544(m, j, 8642536, 16, b+8584)
	a = m.M
	c = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
k:
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if cM&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Q = Fn4501(m, j, 8643311, 15)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	m.StepsLeft = c - 1
	cN = Fn4447(m, 4096, 8454560, b+80)
	a = m.M
	c = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cP&64 != 0 {
		goto W
	}
	bc = 262
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = bc
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bb
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	cQ = Fn4544(m, j, 8643306, 20, b+8584)
	a = m.M
	c = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l6
	if cS == 47 {
		goto Y
	}
	bd = 8454931
Z:
	m.StepsLeft = c - 1
	be = Fn4445(m, b+8580, 4096, bd, b - -64)
	a = m.M
	c = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	cU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	Fn547(m, b+296, cU)
	a = m.M
	c = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	cW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	cX = Fn4543(m, 12716100, cW, be, b+336)
	a = m.M
	c = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	Fn4930(m, c9)
	a = m.M
	c = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bn = i
	bo = e
	bp = f
ab:
	ao = bn
	ap = bo
	aq = bp
	R = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Fn555(m, b+296)
	a = m.M
	c = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if R == 0 {
		D = E
		goto c
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bq
	dc = 12716144
	dd = *(*int32)(unsafe.Add(a, _consts[23]))
	ar = b + 112
	*(*int32)(unsafe.Add(a, _consts[23])) = ar
	br = b + 108
	bs = 0
	if 0|base.B2i32(br == bs) == bs {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	F = b + 352
	m.StepsLeft = c - 1
	bO = Fn4445(m, F, 0, 8458983, b+48)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	bQ = Fn1360(m, 0, F)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	bS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.StepsLeft = c - 1
	Fn4930(m, bS)
	a = m.M
	c = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU
	m.StepsLeft = c - 1
	bV = Fn4445(m, F, 0, 8402443, b+32)
	a = m.M
	c = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	bX = Fn1360(m, 0, F)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.StepsLeft = c - 1
	Fn4930(m, bZ)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	b1 = Fn1364(m)
	a = m.M
	c = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	az = Fn9365(m, l1, 1)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if az == 0 {
		goto ae
	}
	G = d
	aC = az
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = G
	m.StepsLeft = c - 1
	cc = Fn9370(m, l1, 0, 1)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	T = 0
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = G
	aD = b + 384
	aE = 8192
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = ce - T
	if uint32(aE) <= uint32(aF) {
		goto ag
	}
	aG = aF
ah:
	m.StepsLeft = c - 1
	U = Fn3126(m, aC, aD, aG)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if U == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = G
	m.StepsLeft = c - 1
	cg = Fn1306(m, aD, U)
	a = m.M
	c = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aH = T + U
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH != ci {
		T = aH
		goto l
	}
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	if bB == 47 {
		goto ai
	}
	ay = 8454931
aj:
	m.StepsLeft = c - 1
	bC = Fn4445(m, b+8580, 4096, ay, b)
	a = m.M
	c = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	s = b + 364
	S = 17
	m.StepsLeft = c - 1
	bE = Fn324(m, 8416223, S)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bE
	m.StepsLeft = c - 1
	bF = Fn324(m, 8419540, S)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bF
	m.StepsLeft = c - 1
	bG = Fn324(m, 8509402, 14)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	m.StepsLeft = c - 1
	bH = Fn324(m, 8570549, S)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bH
	m.StepsLeft = c - 1
	bI = Fn324(m, 8525304, 16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	bK = Fn651(m, bJ, s)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	bM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	Fn4930(m, bM)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
ai:
	ay = 8454560
	goto aj
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	b4 = Fn9389(m, l0, l1, b+276)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	aB = Fn9365(m, l1, 1)
	a = m.M
	c = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	G = aB
	aC = aB
	goto af
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aA == 0 {
		D = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	b6 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	m.StepsLeft = c - 1
	b7 = Fn527(m, b6, 0, 8461360, b+16)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	m.StepsLeft = c - 1
	Fn4930(m, b9)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	D = E
	goto c
ag:
	aG = aE
	goto ah
z:
	Y = 1
	aM = aJ - Y
	if aM != 0 {
		W = W + Y
		X = X + Y
		aJ = aM
		goto y
	}
	Z = V
	goto h
A:
	aN = 6
	goto B
C:
	base.MemoryCopy(m, aO, l5+aI, l8)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l6
	m.StepsLeft = c - 1
	cq = Fn4447(m, 4096, 8454560, b+96)
	a = m.M
	c = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	cs = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if cs&64 != 0 {
		goto al
	}
	aQ = 262
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aP
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	ct = Fn4544(m, j, 8645890, 20, b+8584)
	a = m.M
	c = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto F
al:
	aQ = 6
	goto am
H:
	ad = 1
	aX = aU - ad
	if aX != 0 {
		ab = ab + ad
		ac = ac + ad
		aU = aX
		goto G
	}
	ae = aa
	goto i
I:
	aY = 6
	goto J
K:
	base.MemoryCopy(m, aZ, n+aT, u)
	goto L
N:
	ai = 1
	a5 = a2 - ai
	if a5 != 0 {
		ag = ag + ai
		ah = ah + ai
		a2 = a5
		goto M
	}
	aj = af
	goto j
O:
	a6 = 6
	goto P
Q:
	base.MemoryCopy(m, a7, n+a1, w)
	goto R
S:
	a9 = 6
	goto T
U:
	base.MemoryCopy(m, ba, l4, l5)
	goto V
W:
	bc = 6
	goto X
Y:
	bd = 8454560
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	ak = l5
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ak == 0 {
		goto ao
	}
	bf = ak - 1
	bg = bf + l4
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cZ != 47 {
		ak = bf
		goto an
	}
	z = bg
ap:
	if z != 0 {
		goto aq
	}
	A = e
	B = f
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	c4 = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = c - 1
	C = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, b+296, 8)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if C != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	c7 = Fn4561(m, 12716100, c6, be)
	a = m.M
	c = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bn = C
	bo = A
	bp = B
	goto ab
ao:
	z = 0
	goto ap
aq:
	c0 = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(c0)
	if l4 == z {
		goto at
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if c1 == 47 {
		goto au
	}
	bl = z - l4
	*(*int32)(unsafe.Add(a, _consts[87])) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	bm = Fn4988(m, l4, bl)
	a = m.M
	c = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	al = bm
	am = f
	an = bm
m:
	*(*int32)(unsafe.Add(a, _consts[71])) = an
	A = al
	B = am
	goto ar
at:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bh
	al = e
	am = f
	an = bh
	goto m
au:
	bi = l4 + 1
	bj = z - bi
	*(*int32)(unsafe.Add(a, _consts[87])) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	bk = Fn4988(m, bi, bj)
	a = m.M
	c = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	al = e
	am = bk
	an = bk
	goto m
as:
	ao = C
	ap = A
	aq = B
	R = C
	goto ac
av:
	k = R
	l = dd
	o = ao
	p = ap
	q = aq
	bt = bq
	goto p
ad:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = br
	goto av
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Fn3294(m, k, b+280)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[71]))
	if bu != 0 {
		goto aw
	}
ax:
	dg = 0
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	dh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	m.StepsLeft = c - 1
	Fn4930(m, dh)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Fn154(m, k)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Fn4930(m, k)
	a = m.M
	c = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Fn4647(m, b+280)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto t
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Fn4930(m, bu)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	goto ax
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
	m.StepsLeft = c - 1
	Fn4930(m, bv)
	a = m.M
	c = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	goto s
u:
	bw = int32(dz)
	m.G0 = b
	bx = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = b + 108
	at = 0
	bz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if base.B2i32(bz == at)|base.B2i32(by == at) == at {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if au != 0 {
		goto aA
	}
	m.StepsLeft = c - 1
	Fn10404(m, as, bx)
	a = m.M
	c = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if dr == by {
		goto aB
	}
	au = 0
aC:
	goto az
aB:
	au = bz
	goto aC
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	du = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	h = dw
	g = dx
	i = dv
	e = du
	f = dt
	d = ds
	av = bx
	aw = au
	goto n
}
func Fn9833(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e1, b, e2, e3, e4, e, bY, e5, e6, bZ, e7, b0, b1, e8, e9, t int32
	var fa, b2, fb, b3, b4, fc, fd, fe, b5, ff, K, b6, b7, fg, fh, b8 int32
	var ab, b9, ac, fi, fj, fk, ca, fl, ad, cb, cc, fm, cd, fn, fo, ce int32
	var fp, cf, ae, cg, af, fq, ag, fr, fs, ch, ft, ci, ah, L, ai, fu int32
	var n, aj, cj, ck, fv, d, fw, cl, ak, fx, al, fy, fz, cm, fA, cn int32
	var co, cp, cq, am, fB, an, fC, fD, cr, fE, cs, ct, cu, cv, fF, cw int32
	var ao, fG, ap, fH, fI, cx, fJ, cy, cz, cA, cB, aq, fK, ar, fL, fM int32
	var cC, fN, cD, cE, cF, cG, fO, fP, N, fQ, cH, fR, cI, fS, as, cJ int32
	var at, fT, au, fU, fV, cK, fW, cL, av, cM, cN, aw, fX, fY, fZ, cO int32
	var f0, cP, cQ, f1, cR, f2, f3, O, j, ax, f4, f5, f, f6, f7, f8 int32
	var ay, az, cS, aA, f9, aB, ga, gb, cT, gc, aC, cU, cV, cW, gd, ge int32
	var cX, aD, cY, aE, gf, aF, gg, gh, cZ, gi, c0, c1, c2, gj, gk, aG int32
	var aH, gl, gm, c3, c4, gn, aI, gp, aJ, c5, aK, gq, aL, gr, gs, c6 int32
	var gt, c7, c8, o, aM, aN, gu, u, gv, gw, gx, c9, gy, P, da, db int32
	var aO, gz, dc, aP, v, gA, gB, dd, gC, de, df, dg, dh, aQ, gD, gE int32
	var gF, di, gG, dj, dk, gH, gI, aR, gJ, gK, dl, gL, aS, dm, aT, gM int32
	var w, k, Q, gN, gO, x, gP, gQ, gR, dn, gS, R, do, dp, aU, gT int32
	var dq, aV, y, gU, gV, dr, gW, ds, dt, du, dv, aW, gX, gY, gZ, dw int32
	var g0, dx, dy, g1, g2, aX, g3, g4, dz, g5, aY, dA, aZ, g6, a0, a1 int32
	var g7, a2, dB, dC, a3, g8, g9, dD, ha, dE, dF, dG, hb, hc, dH, a4 int32
	var dI, hd, a5, dJ, a6, he, a7, hf, hg, dK, hh, hi, z, dL, S, A int32
	var dM, hj, T, U, hk, hl, hm, dN, hn, dO, dP, dQ, dR, dS, a8, a9 int32
	var ho, hp, hq, dT, hr, dU, dV, hs, dW, B, ht, hu, dX, hv, dY, hw int32
	var hx, V, ba, p, hy, hz, bb, hA, hB, hC, bc, dZ, hD, bd, C, be int32
	var d0, bf, hE, bg, hF, hG, d1, hH, bh, d2, d3, d4, d5, bi, hI, bj int32
	var d6, bk, hJ, bl, hK, hL, d7, hM, d8, d9, ea, hN, D, hO, hP, eb int32
	var hQ, ec, hR, hS, W, bm, q, hT, bn, hU, hV, bo, ed, bp, hW, bq int32
	var hX, hY, ee, hZ, br, ef, eg, bs, h0, eh, h1, X, ei, bt, ej, bu int32
	var h2, bv, h3, h4, ek, h5, el, em, en, h6, eo, h7, h8, E, bw, g int32
	var h9, Y, ia, ep, eq, er, es, bx, et, by, F, G, bz, ib, ic, eu int32
	var ev, ew, Z, aa, id, ie, ig, r, ex, ih, ey, ez, eA, bA, bB, bC int32
	var bD, ii, ij, eB, eC, bE, bF, ik, bG, il, bH, im, in, io, bI, eD int32
	var ip, iq, ir, l, eE, is, bJ, H, bK, eF, bL, it, bM, iu, iv, eG int32
	var iw, bN, eH, eI, eJ, eK, bO, ix, bP, eL, bQ, iy, bR, iz, iA, eM int32
	var iB, eN, eO, eP, iC, I, iD, iE, eQ, iF, bS, eR, bT, iG, bU, iH int32
	var iI, eS, iJ, bV, eT, eU, iK, eV, iL, h, i, iM, iN, iO, J, iP int32
	var iQ, s, iR, eW, eX, eY, eZ, iS, iT, bW, bX, iU, e0 int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fd, fj, fr, fy, fC, fH, fL, fU, fY, ga, gg, gr, gv, gA, gE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gJ, gP, gU, gY, g3, g8, hf, hl, hp, hF, hK, hX, h3, im, iu, iz
	_ = iH
	e1 = m.G0
	b = e1 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e2 != 0 {
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(e4-16)))
	if e == 0 {
		goto t
	}
	b0 = 12
	b1 = b + 144
	m.StepsLeft = c - 1
	e8 = Fn5011(m, b1, b0, 0)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 12
	b2 = t + fa
	fb = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = fb
	iV = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = iV
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if b3 == 1 {
		goto u
	}
	b8 = t
	ab = b0
	b9 = b3
v:
	if b9&255 == 2 {
		goto w
	}
x:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fn
	if cd != 0 {
		goto y
	}
	ce = 8648913
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	m.StepsLeft = c - 1
	Fn5014(m, b+144, 8726034, b+128)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cf != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cR = *(*int32)(unsafe.Add(a, _consts[90]))
	f2 = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	O = f3
	j = 0
	ax = f2 * 24
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ax != 0 {
		goto D
	}
	if j == 0 {
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hd != 0 {
		goto E
	}
	B = j
F:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ht&64 != 0 {
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)))
	dX = hu - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4930(m, B)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[36]))
	hw = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	V = hx
	ba = hw * 24
	p = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ba != 0 {
		goto H
	}
	if p != 0 {
		goto I
	}
J:
	D = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if D == 0 {
		goto d
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hO&64 != 0 {
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	eb = hP - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = eb
	if eb != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4930(m, D)
	a = m.M
	c = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
d:
	ec = *(*int32)(unsafe.Add(a, _consts[91]))
	hR = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	hS = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	W = hS
	bm = hR * 24
	q = 1
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bm != 0 {
		goto L
	}
	if q&1 == 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	eo = *(*int32)(unsafe.Add(a, _consts[51]))
	h7 = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	E = h8
	bw = h7 * 24
	g = 0
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bw != 0 {
		goto P
	}
	if g != 0 {
		goto Q
	}
R:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto e
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if iD&64 != 0 {
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(I)))
	eQ = iE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = eQ
	if eQ != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4930(m, I)
	a = m.M
	c = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
e:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bS == 0 {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = eR + 2
	iG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bT) < uint32(iG) {
		bV = bT
		eT = bS
		eU = eR
		goto T
	}
	bU = bT
U:
	m.StepsLeft = c - 1
	iH = Fn5011(m, b+144, bU, 0)
	a = m.M
	c = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bV = bU
	eT = eS
	eU = iJ
T:
	iK = 2685
	*(*uint16)(unsafe.Add(a, uint32(eT+eU)+16)) = uint16(iK)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(eV+bV)+16)) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = bV
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(iM) <= uint32(i) {
		goto V
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if iN&64 != 0 {
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(h)))
	if iO != 1 {
		goto j
	}
	m.StepsLeft = c - 1
	J = Fn4983(m, h, 1, i, 24)
	a = m.M
	c = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = iQ & -513
	bW = J
k:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	bX = bW
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	iU = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if iU&64 != 0 {
		goto X
	}
	e0 = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e0
f:
	m.G0 = b + 160
	m.StepsLeft = c
	return
s:
	m.StepsLeft = c - 1
	Fn670(m)
	a = m.M
	c = m.StepsLeft
	e3 = m.ExcPending
	if e3 == 0 {
		goto f
	}
a:
	m.StepsLeft = c
	return
t:
	bY = *(*int32)(unsafe.Add(a, _consts[44]))
	if bY != 0 {
		goto Z
	}
aa:
	bZ = 0
	m.StepsLeft = c - 1
	Fn4470(m, bZ, 8425164, bZ)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto f
Z:
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	e6 = *(*int32)(unsafe.Add(a, _consts[92]))
	if e5 == e6 {
		goto f
	}
	goto aa
u:
	b4 = 24
	fc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fc) <= uint32(b4) {
		goto ab
	}
	K = t
	b6 = 12
ac:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 24
	b7 = K + b6
	fg = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = fg
	iW = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = iW
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	b8 = K
	ab = b4
	b9 = fh
	goto v
ab:
	m.StepsLeft = c - 1
	fd = Fn5011(m, b1, 24, 0)
	a = m.M
	c = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ff = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	K = b5
	b6 = ff
	goto ac
w:
	ac = ab + 11
	fi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fi) <= uint32(ac) {
		goto ad
	}
	ad = b8
	cb = ab
ae:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	cc = ad + cb
	fm = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(cc)+23)) = fm
	iX = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(cc)+16)) = iX
	goto x
ad:
	m.StepsLeft = c - 1
	fj = Fn5011(m, b+144, ac, 0)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	ad = ca
	cb = fl
	goto ae
y:
	ce = cd
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = cg + 20
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(af) < uint32(fq) {
		ci = cg
		ah = af
		L = ae
		goto ag
	}
	ag = af
ah:
	m.StepsLeft = c - 1
	fr = Fn5011(m, b+144, ag, 0)
	a = m.M
	c = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ft
	ah = ag
	L = ch
ag:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	ai = ci + L
	fu = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = fu
	iY = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = iZ
	n = cf
	aj = ah
	cj = L
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck != 0 {
		goto aj
	}
	aw = aj + 4
	fX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fX) <= uint32(aw) {
		goto ak
	}
	cP = cj
	cQ = aj
al:
	*(*int32)(unsafe.Add(a, uint32(cQ+cP)+16)) = 175972384
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = aw
	goto B
af:
	ag = 20
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	m.StepsLeft = c - 1
	Fn5014(m, b+144, 8702488, b+112)
	a = m.M
	c = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(n+12))))
	switch fw - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	if d == 0 {
		goto ap
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = cB + 5
	fK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(aq) < uint32(fK) {
		cD = d
		cE = aq
		cF = cB
		goto aq
	}
	ar = aq
ar:
	m.StepsLeft = c - 1
	fL = Fn5011(m, b+144, ar, 0)
	a = m.M
	c = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fN = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cD = cC
	cE = ar
	cF = fN
aq:
	cG = cD + cF
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(cG)+20)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = fP
	N = cE
g:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = N
	cH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cH != 0 {
		goto as
	}
at:
	cI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cI != 0 {
		goto au
	}
av:
	as = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if as == 0 {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = cJ + 4
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(at) < uint32(fT) {
		cL = as
		av = at
		cM = cJ
		goto ax
	}
	au = at
ay:
	m.StepsLeft = c - 1
	fU = Fn5011(m, b+144, au, 0)
	a = m.M
	c = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fW = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = cK
	av = au
	cM = fW
ax:
	*(*int32)(unsafe.Add(a, uint32(cL+cM)+16)) = 173875241
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = av
	n = n + 16
	aj = av
	cj = cN
	goto ai
ao:
	if d == 0 {
		goto az
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = cw + 8
	fG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ao) < uint32(fG) {
		cy = d
		cz = ao
		cA = cw
		goto aA
	}
	ap = ao
aB:
	m.StepsLeft = c - 1
	fH = Fn5011(m, b+144, ap, 0)
	a = m.M
	c = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fJ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = ap
	cA = fJ
aA:
	*(*int64)(unsafe.Add(a, uint32(cy+cA)+16)) = 7809644653626814543
	N = cz
	goto g
an:
	if d == 0 {
		goto aC
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = cq + 9
	fB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(am) < uint32(fB) {
		cs = d
		ct = am
		cu = cq
		goto aD
	}
	an = am
aE:
	m.StepsLeft = c - 1
	fC = Fn5011(m, b+144, an, 0)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fE = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = an
	cu = fE
aD:
	cv = cs + cu
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	*(*uint8)(unsafe.Add(a, uint32(cv)+24)) = uint8(fF)
	i0 = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(cv)+16)) = i0
	N = ct
	goto g
am:
	if d == 0 {
		goto aF
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = cl + 8
	fx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ak) < uint32(fx) {
		cn = d
		co = ak
		cp = cl
		goto aG
	}
	al = ak
aH:
	m.StepsLeft = c - 1
	fy = Fn5011(m, b+144, al, 0)
	a = m.M
	c = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fA = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = cm
	co = al
	cp = fA
aG:
	*(*int64)(unsafe.Add(a, uint32(cn+cp)+16)) = 7234314173708068178
	N = co
	goto g
aF:
	al = 8
	goto aH
aC:
	an = 9
	goto aE
az:
	ap = 8
	goto aB
ap:
	ar = 5
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	m.StepsLeft = c - 1
	Fn5014(m, b+144, 8461192, b+96)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	m.StepsLeft = c - 1
	Fn5014(m, b+144, 8461192, b+80)
	a = m.M
	c = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto av
aw:
	au = 4
	goto ay
ak:
	m.StepsLeft = c - 1
	fY = Fn5011(m, b+144, aw, 0)
	a = m.M
	c = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f0 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = cO
	cQ = f0
	goto al
D:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if f4 == 0 {
		a4 = j
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if f5 != f6 {
		a4 = j
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	m.StepsLeft = c - 1
	Fn5014(m, b+152, 8664592, b - -64)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if ay == 7 {
		goto aI
	}
	if ay&1 != 0 {
		goto aJ
	}
	aG = ay
	aH = 8762000
aK:
	if aG&2 != 0 {
		goto aL
	}
	c3 = aH
	c4 = aG
aM:
	if c4&4 != 0 {
		goto aN
	}
aO:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto aP
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = gp
	c5 = aI
aQ:
	aK = aJ + 4
	gq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aK) < uint32(gq) {
		c7 = aJ
		c8 = c5
		o = aK
		goto aR
	}
	aL = aK
aS:
	m.StepsLeft = c - 1
	gr = Fn5011(m, b+152, aL, 0)
	a = m.M
	c = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gt = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = gt
	c8 = c6
	o = aL
aR:
	*(*int32)(unsafe.Add(a, uint32(c7+c8)+16)) = 173875262
	aM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if gu != 0 {
		goto aT
	}
	aR = o + 19
	if uint32(aN) <= uint32(aR) {
		goto aU
	}
	aS = aM
	dm = o
aV:
	aT = aS + dm
	gM = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(aT)+31)) = gM
	i3 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = i4
	w = aS
	k = aR
aW:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if gN != 1 {
		goto aX
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if gO != 0 {
		goto aY
	}
	aX = k + 19
	if uint32(Q) <= uint32(aX) {
		goto aZ
	}
	aY = w
	dA = k
a0:
	aZ = aY + dA
	g6 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+31)) = g6
	i7 = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = i8
	a0 = aX
	a1 = aY
a1:
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a2 = a0
	dB = a1
	dC = g7
a2:
	a3 = a2 + 6
	if uint32(dC) <= uint32(a3) {
		goto a3
	}
	dE = dB
	dF = a2
a4:
	dG = dF + dE
	hb = int32(*(*uint16)(unsafe.Add(a, _consts[110])))
	*(*uint16)(unsafe.Add(a, uint32(dG)+20)) = uint16(hb)
	hc = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(dG)+16)) = hc
	dH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = a3
	a4 = dH
l:
	dI = 24
	O = O + dI
	j = a4
	ax = ax - dI
	goto C
aI:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto a5
	}
	cS = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = cS + 3
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aA) < uint32(f9) {
		aC = aA
		cU = cS
		cV = az
		goto a6
	}
	aB = aA
a7:
	m.StepsLeft = c - 1
	ga = Fn5011(m, b+152, aB, 0)
	a = m.M
	c = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gc = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aC = aB
	cU = gc
	cV = cT
a6:
	cW = cU + cV
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	*(*uint8)(unsafe.Add(a, uint32(cW)+18)) = uint8(gd)
	ge = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(cW)+16)) = uint16(ge)
	cX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = aC
	aJ = aC
	c5 = cX
	goto aQ
a5:
	aB = 3
	goto a7
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aD == 0 {
		goto a8
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = cY + 4
	gf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aE) < uint32(gf) {
		c0 = aD
		c1 = cY
		c2 = aE
		goto a9
	}
	aF = aE
ba:
	m.StepsLeft = c - 1
	gg = Fn5011(m, b+152, aF, 0)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gi = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = gi
	c2 = aF
a9:
	*(*int32)(unsafe.Add(a, uint32(c0+c1)+16)) = 1380275029
	gj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = c2
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	aG = gk
	aH = 8686470
	goto aK
a8:
	aF = 4
	goto ba
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	m.StepsLeft = c - 1
	Fn5014(m, b+152, 8629784, b+48)
	a = m.M
	c = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	c3 = 8686470
	c4 = gm
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	m.StepsLeft = c - 1
	Fn5014(m, b+152, 8634789, b+32)
	a = m.M
	c = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto aO
aP:
	aL = 4
	goto aS
aT:
	u = o + 17
	if uint32(aN) <= uint32(u) {
		goto bb
	}
	P = aM
	da = o
	db = aN
bc:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = u
	aO = P + da
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+32)) = uint8(gz)
	i1 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = i2
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	v = aP + u
	if uint32(db) <= uint32(v) {
		goto bd
	}
	de = P
	df = u
be:
	if aP != 0 {
		goto bf
	}
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = v
	aQ = v + 2
	gD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(gD) <= uint32(aQ) {
		goto bh
	}
	dj = dh
	dk = v
bi:
	gH = 2599
	*(*uint16)(unsafe.Add(a, uint32(dj+dk)+16)) = uint16(gH)
	gI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = gI
	k = aQ
	goto aW
bb:
	m.StepsLeft = c - 1
	gv = Fn5011(m, b+152, u, 0)
	a = m.M
	c = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gy = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	P = c9
	da = gy
	db = gx
	goto bc
bd:
	m.StepsLeft = c - 1
	gA = Fn5011(m, b+152, v, 0)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gC = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = gC
	goto be
bf:
	dg = 16
	base.MemoryCopy(m, de+df+dg, dc+dg, aP)
	goto bg
bh:
	m.StepsLeft = c - 1
	gE = Fn5011(m, b+152, aQ, 0)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gG = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = di
	dk = gG
	goto bi
aU:
	m.StepsLeft = c - 1
	gJ = Fn5011(m, b+152, aR, 0)
	a = m.M
	c = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gL = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	aS = dl
	dm = gL
	goto aV
aX:
	a2 = k
	dB = w
	dC = Q
	goto a2
aY:
	x = k + 17
	if uint32(Q) <= uint32(x) {
		goto bj
	}
	R = w
	do = k
	dp = Q
bk:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = x
	aU = R + do
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(aU)+32)) = uint8(gT)
	i5 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = i6
	dq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	y = aV + x
	if uint32(dp) <= uint32(y) {
		goto bl
	}
	ds = R
	dt = x
bm:
	if aV != 0 {
		goto bn
	}
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = y
	aW = y + 2
	gX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(gX) <= uint32(aW) {
		goto bp
	}
	dx = dv
	dy = y
bq:
	g1 = 2599
	*(*uint16)(unsafe.Add(a, uint32(dx+dy)+16)) = uint16(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a0 = aW
	a1 = g2
	goto a1
bj:
	m.StepsLeft = c - 1
	gP = Fn5011(m, b+152, x, 0)
	a = m.M
	c = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gS = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	R = dn
	do = gS
	dp = gR
	goto bk
bl:
	m.StepsLeft = c - 1
	gU = Fn5011(m, b+152, y, 0)
	a = m.M
	c = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gW = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = dr
	dt = gW
	goto bm
bn:
	du = 16
	base.MemoryCopy(m, ds+dt+du, dq+du, aV)
	goto bo
bp:
	m.StepsLeft = c - 1
	gY = Fn5011(m, b+152, aW, 0)
	a = m.M
	c = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dx = dw
	dy = g0
	goto bq
aZ:
	m.StepsLeft = c - 1
	g3 = Fn5011(m, b+152, aX, 0)
	a = m.M
	c = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g5 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	aY = dz
	dA = g5
	goto a0
a3:
	m.StepsLeft = c - 1
	g8 = Fn5011(m, b+152, a3, 0)
	a = m.M
	c = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ha = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = dD
	dF = ha
	goto a4
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 == 0 {
		goto br
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = dJ + 11
	he = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(a6) < uint32(he) {
		z = a5
		dL = dJ
		S = j
		A = a6
		goto bs
	}
	a7 = a6
bt:
	m.StepsLeft = c - 1
	hf = Fn5011(m, b+144, a7, 0)
	a = m.M
	c = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hh = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = dK
	dL = hh
	S = hi
	A = a7
bs:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	dM = z + dL
	hj = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(dM)+23)) = hj
	i9 = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(dM)+16)) = i9
	if S == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 0 {
		goto m
	}
	U = A + T
	hk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(hk) <= uint32(U) {
		goto bu
	}
	dO = z
	dP = A
bv:
	if T != 0 {
		goto bw
	}
bx:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = U
	dS = dR
	a8 = U
by:
	a9 = a8 + 4
	ho = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ho) <= uint32(a9) {
		goto bz
	}
	dU = dS
	dV = a8
bA:
	*(*int32)(unsafe.Add(a, uint32(dU+dV)+16)) = 175972384
	hs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hs)+12)) = a9
	dW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dW == 0 {
		goto c
	}
	B = dW
	goto F
br:
	a7 = 11
	goto bt
m:
	dS = z
	a8 = A
	goto by
bu:
	m.StepsLeft = c - 1
	hl = Fn5011(m, b+144, U, 0)
	a = m.M
	c = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hn = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = dN
	dP = hn
	goto bv
bw:
	dQ = 16
	base.MemoryCopy(m, dO+dP+dQ, S+dQ, T)
	goto bx
bz:
	m.StepsLeft = c - 1
	hp = Fn5011(m, b+144, a9, 0)
	a = m.M
	c = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hr = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dU = dT
	dV = hr
	goto bA
H:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(V+8))))
	if hy == 0 {
		bc = p
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	hA = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if hz != int32(uint32(hA)>>8) {
		bc = p
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = c - 1
	Fn9834(m, b+152, hB, bb, 8724161)
	a = m.M
	c = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	bc = p + 1
n:
	dZ = 24
	V = V + dZ
	ba = ba - dZ
	p = bc
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	m.StepsLeft = c - 1
	Fn5014(m, b+144, 8725820, b+16)
	a = m.M
	c = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bd == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if C == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if be != 0 {
		goto bB
	}
	bg = C
bC:
	m.StepsLeft = c - 1
	hF = Fn5011(m, b+144, bg, 0)
	a = m.M
	c = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hH = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bh = bg
	d2 = d1
	d3 = hH
bD:
	if C != 0 {
		goto bE
	}
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = bh
	bj = bh
	d6 = d5
bG:
	bk = bj + 4
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bk) < uint32(hJ) {
		d8 = bj
		d9 = d6
		ea = bk
		goto bH
	}
	bl = bk
bI:
	m.StepsLeft = c - 1
	hK = Fn5011(m, b+144, bl, 0)
	a = m.M
	c = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hM = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = hM
	d9 = d7
	ea = bl
bH:
	*(*int32)(unsafe.Add(a, uint32(d8+d9)+16)) = 175972384
	hN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = ea
	goto J
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto bJ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = hI
	d6 = bi
	goto bG
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = d0 + C
	hE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bf) < uint32(hE) {
		bh = bf
		d2 = be
		d3 = d0
		goto bD
	}
	bg = bf
	goto bC
bE:
	d4 = 16
	base.MemoryCopy(m, d2+d3+d4, bd+d4, C)
	goto bF
bJ:
	bl = 4
	goto bI
L:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if hT == 0 {
		X = q
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if hU != 1 {
		X = q
		goto h
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bn)+60))
	if hV != e {
		X = q
		goto h
	}
	if q&1 != 0 {
		goto bK
	}
bL:
	eh = 0
	m.StepsLeft = c - 1
	Fn9586(m, b+144, bn, eh, 8724161)
	a = m.M
	c = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	X = eh
h:
	ei = 24
	W = W + ei
	bm = bm - ei
	q = X
	goto K
bK:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bo == 0 {
		goto bM
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = ed + 17
	hW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bp) < uint32(hW) {
		br = bo
		ef = ed
		eg = bp
		goto bN
	}
	bq = bp
bO:
	m.StepsLeft = c - 1
	hX = Fn5011(m, b+144, bq, 0)
	a = m.M
	c = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hZ = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	br = ee
	ef = hZ
	eg = bq
bN:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = eg
	bs = br + ef
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+32)) = uint8(h0)
	ja = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = jb
	goto bL
bM:
	bq = 17
	goto bO
M:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bt == 0 {
		goto bP
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = ej + 4
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bu) < uint32(h2) {
		el = bt
		em = bu
		en = ej
		goto bQ
	}
	bv = bu
bR:
	m.StepsLeft = c - 1
	h3 = Fn5011(m, b+144, bv, 0)
	a = m.M
	c = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h5 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = ek
	em = bv
	en = h5
bQ:
	*(*int32)(unsafe.Add(a, uint32(el+en)+16)) = 175972384
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = em
	goto N
bP:
	bv = 4
	goto bR
P:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if h9 == 0 {
		l = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ia != 1 {
		l = g
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+324))
	if ep == 0 {
		l = g
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E+20)))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	es = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bx = 0
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if et == bx {
		Z = es
		aa = bx
		goto i
	}
	by = er + 1
	F = es
	G = et
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz == 0 {
		goto bT
	}
	if G == bz {
		goto p
	}
	m.StepsLeft = c - 1
	ib = Fn10497(m, G)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ic = Fn10497(m, bz)
	a = m.M
	c = m.StepsLeft
	if ib == ic {
		goto p
	}
	Z = F
	aa = G
i:
	m.StepsLeft = c - 1
	id = Fn10497(m, aa)
	a = m.M
	c = m.StepsLeft
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	m.StepsLeft = c - 1
	ig = Fn10497(m, ie)
	a = m.M
	c = m.StepsLeft
	if id-ig != 0 {
		l = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	if r != ih {
		l = g
		goto b
	}
	ey = 16
	ez = ex + ey
	eA = eq + ey
	if ez == eA {
		goto bU
	}
	bA = ez
	bB = eA
	bC = r
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bC == 0 {
		goto bW
	}
	bD = 1
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[16]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[16]))))
	if eB == eC {
		bA = bA + bD
		bB = bB + bD
		bC = bC - bD
		goto bV
	}
	bE = eB - eC
q:
	if bE != 0 {
		l = g
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF == 0 {
		goto bX
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = ik + 1
	il = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(bG) < uint32(il) {
		bI = bG
		eD = bF
		goto bY
	}
	bH = bG
bZ:
	m.StepsLeft = c - 1
	im = Fn5011(m, b+152, bH, 0)
	a = m.M
	c = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bI = bH
	eD = io
bY:
	ip = 10
	*(*uint8)(unsafe.Add(a, uint32(bI+eD+15))) = uint8(ip)
	iq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(iq)+12)) = bI
	m.StepsLeft = c - 1
	Fn9723(m, b+152, Y, 0, 8724161)
	a = m.M
	c = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	l = g + 1
b:
	eE = 24
	E = E + eE
	bw = bw - eE
	g = l
	goto O
b0:
	Z = ev
	aa = bx
	goto i
bT:
	Z = F
	aa = G
	goto i
p:
	eu = 1
	ev = F + eu
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ew != 0 {
		by = by + eu
		F = ev
		G = ew
		goto bS
	}
	goto b0
bU:
	bE = 0
	goto q
bW:
	bE = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto q
bX:
	bH = 1
	goto bZ
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn5014(m, b+144, 8388873, b)
	a = m.M
	c = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bJ == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if H == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto b1
	}
	bM = H
b2:
	m.StepsLeft = c - 1
	iu = Fn5011(m, b+144, bM, 0)
	a = m.M
	c = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iw = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bN = bM
	eH = iw
	eI = eG
b3:
	if H != 0 {
		goto b4
	}
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = bN
	bP = bN
	eL = eK
b6:
	bQ = bP + 4
	iy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bQ) < uint32(iy) {
		eN = bP
		eO = eL
		eP = bQ
		goto b7
	}
	bR = bQ
b8:
	m.StepsLeft = c - 1
	iz = Fn5011(m, b+144, bR, 0)
	a = m.M
	c = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iB = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = iB
	eO = eM
	eP = bR
b7:
	*(*int32)(unsafe.Add(a, uint32(eN+eO)+16)) = 175972384
	iC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(iC)+12)) = eP
	goto R
r:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bO == 0 {
		goto b9
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = ix
	eL = bO
	goto b6
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = eF + H
	it = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bL) < uint32(it) {
		bN = bL
		eH = eF
		eI = bK
		goto b3
	}
	bM = bL
	goto b2
b4:
	eJ = 16
	base.MemoryCopy(m, eH+eI+eJ, bJ+eJ, H)
	goto b5
b9:
	bR = 4
	goto b8
S:
	bU = 2
	goto U
V:
	bX = h
	goto W
j:
	m.StepsLeft = c - 1
	s = Fn4978(m, i&-8+24)
	a = m.M
	c = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	eW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(i) < uint32(eW) {
		goto ca
	}
	eX = eW
cb:
	eY = eX + 1
	if eY != 0 {
		goto cc
	}
cd:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if iS&64 != 0 {
		bW = s
		goto k
	}
	iT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = iT - 1
	bW = s
	goto k
ca:
	eX = i
	goto cb
cc:
	eZ = 16
	base.MemoryCopy(m, s+eZ, h+eZ, eY)
	goto cd
X:
	e0 = 6
	goto Y
}
func Fn10167(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cJ, d, cK, cL, cM, cN, cO, e, cP, c, q, aB, r, aC, X, aD int32
	var cQ, f, cR, cS, cT, B, cU, aE, cV, cW, cX, cY, aF, L, cZ, aG int32
	var c0, c1, c2, aH, c3, c4, c5, c6, c7, aI, c8, aJ, c9, aK, da, aL int32
	var db, dc, aM, dd, aN, Y, de, Z, df, s, aO, aa, aP, dg, dh, g int32
	var di, dj, dk, C, dl, aQ, dm, dn, do, dp, aR, N, dq, aS, dr, ds int32
	var dt, aT, du, dv, dw, dx, dy, aU, dz, aV, dA, aW, dB, aX, dC, dD int32
	var aY, dE, aZ, ab, dF, ac, dG, t, a0, ad, a1, dH, dI, h, dJ, dK int32
	var dL, D, dM, a2, dN, dO, dP, dQ, a3, O, dR, a4, dS, dT, dU, a5 int32
	var dV, dW, dX, dY, dZ, a6, d0, a7, d1, a8, d2, a9, d3, d4, ba, d5 int32
	var bb, ae, d6, af, d7, u, bc, ag, bd, d8, d9, i, ea, eb, ec, E int32
	var ed, be, ee, ef, eg, eh, bf, P, ei, bg, ej, ek, el, bh, em, en int32
	var eo, ep, eq, bi, er, bj, es, bk, et, bl, eu, ev, bm, ew, bn, ah int32
	var ex, ai, ey, v, bo, aj, bp, ez, eA, j, eB, eC, eD, F, eE, bq int32
	var eF, eG, eH, eI, br, Q, eJ, bs, eK, eL, eM, bt, eN, eO, eP, eQ int32
	var eR, bu, eS, bv, eT, bw, eU, bx, eV, eW, by, eX, bz, ak, eY, al int32
	var eZ, w, bA, am, bB, e0, e1, k, e2, e3, e4, G, e5, bC, e6, e7 int32
	var e8, e9, bD, R, fa, bE, fb, fc, fd, bF, fe, ff, fg, fh, fi, bG int32
	var fj, bH, fk, bI, fl, bJ, fm, fn, bK, fo, bL, an, fp, ao, fq, x int32
	var bM, ap, bN, fr, fs, l, ft, fu, fv, H, fw, bO, fx, fy, fz, fA int32
	var bP, S, fB, bQ, fC, fD, fE, bR, fF, fG, fH, fI, fJ, bS, fK, bT int32
	var fL, bU, fM, bV, fN, fO, bW, fP, bX, aq, fQ, ar, fR, y, bY, as int32
	var bZ, fS, fT, n, fU, fV, fW, I, fX, b0, fY, fZ, f0, f1, b1, T int32
	var f2, b2, f3, f4, f5, b3, f6, f7, f8, f9, ga, b4, gb, b5, gc, b6 int32
	var gd, b7, ge, gf, b8, gg, b9, at, gh, au, gi, z, ca, av, cb, gj int32
	var gk, o, gl, gm, gn, J, gp, cc, gq, gr, gs, gt, cd, U, gu, ce int32
	var gv, gw, gx, cf, gy, gz, gA, gB, gC, cg, gD, ch, gE, ci, gF, cj int32
	var gG, gH, ck, gI, cl, aw, gJ, ax, gK, A, cm, ay, cn, gL, gM, p int32
	var gN, gO, gP, K, gQ, co, gR, gS, gT, gU, cp, V, gV, cq, gW, gX int32
	var gY, cr, gZ, g0, g1, g2, g3, cs, g4, ct, g5, cu, g6, cv, g7, g8 int32
	var cw, g9, cx, az, ha, aA, hb, W, hc, cy, hd, he, hf, hg int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	cJ = m.G0
	d = cJ - 192
	m.G0 = d
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cL = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d + 188
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = d + 184
	m.StepsLeft = b - 1
	cM = Fn709(m, cK, 8483167, d+160)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == -1 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+184))
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+188))
	c = *(*int32)(unsafe.Add(a, uint32(cP)))
	q = c - 272
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if aB == 0 {
		goto c
	}
	r = c - 268
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if aC == 0 {
		goto d
	}
	X = c - 256
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if aD != aB {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c-264)))
	if cQ != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cR&64 == 0 {
		goto R
	}
	B = aD
S:
	if B == 0 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = cU - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE == 0 {
		goto T
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cW&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4630(m, B)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	Fn708(m, r)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aF = c - 252
	L = *(*int32)(unsafe.Add(a, uint32(aF)))
	if L == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if aG == 0 {
		goto U
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if c1&-1008 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4630(m, L)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
o:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aH
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(r))) = cz
	m.StepsLeft = b - 1
	c3 = Fn10168(m, aH, e, f, r)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aK&64 != 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = da - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto p
	}
	if aK&128 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
p:
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if dc == 12716880 {
		goto X
	}
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto Z
	}
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(aF)))
	if Z == 0 {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = df + 1
d:
	s = c - 248
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if aO == 0 {
		goto e
	}
	aa = c - 236
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP != dg {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c-244)))
	if dh != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if di&64 == 0 {
		goto ab
	}
	C = aP
ac:
	if C == 0 {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = dl - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ == 0 {
		goto ad
	}
	dn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if dn&-1008 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4630(m, C)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn708(m, s)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aR = c - 232
	N = *(*int32)(unsafe.Add(a, uint32(aR)))
	if N == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = dq - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	if aS == 0 {
		goto ae
	}
	ds = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ds&-1008 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4630(m, N)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
r:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aT
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(s))) = cA
	m.StepsLeft = b - 1
	du = Fn10168(m, aT, e, g, s)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		goto af
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW&64 != 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = dB - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto s
	}
	if aW&128 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
s:
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if dD == 12716880 {
		goto ah
	}
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		goto aj
	}
ak:
	ac = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ac == 0 {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dG + 1
e:
	t = c - 228
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a0 == 0 {
		goto f
	}
	ad = c - 216
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 != dH {
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c-224)))
	if dI != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dJ&64 == 0 {
		goto al
	}
	D = a1
am:
	if D == 0 {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = dM - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 == 0 {
		goto an
	}
	dO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dO&-1008 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4630(m, D)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
t:
	m.StepsLeft = b - 1
	Fn708(m, t)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	a3 = c - 212
	O = *(*int32)(unsafe.Add(a, uint32(a3)))
	if O == 0 {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	a4 = dR - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = a4
	if a4 == 0 {
		goto ao
	}
	dT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if dT&-1008 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4630(m, O)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
u:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a5
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(t))) = cB
	m.StepsLeft = b - 1
	dV = Fn10168(m, a5, e, h, t)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a8&64 != 0 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto v
	}
	if a8&128 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if d4 == 12716880 {
		goto ar
	}
as:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		goto at
	}
au:
	af = *(*int32)(unsafe.Add(a, uint32(a3)))
	if af == 0 {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d7 + 1
f:
	u = c - 208
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if bc == 0 {
		goto g
	}
	ag = c - 196
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if bd != d8 {
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c-204)))
	if d9 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ea&64 == 0 {
		goto av
	}
	E = bd
aw:
	if E == 0 {
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	be = ed - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be == 0 {
		goto ax
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ef&-1008 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4630(m, E)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
w:
	m.StepsLeft = b - 1
	Fn708(m, u)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bf = c - 192
	P = *(*int32)(unsafe.Add(a, uint32(bf)))
	if P == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)))
	bg = ei - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg == 0 {
		goto ay
	}
	ek = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ek&-1008 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4630(m, P)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
x:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bh
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(u))) = cC
	m.StepsLeft = b - 1
	em = Fn10168(m, bh, e, i, u)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto az
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bk&64 != 0 {
		goto y
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = et - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto y
	}
	if bk&128 != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
y:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if ev == 12716880 {
		goto aB
	}
aC:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		goto aD
	}
aE:
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ai == 0 {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ey + 1
g:
	v = c - 188
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if bo == 0 {
		goto h
	}
	aj = c - 176
	bp = *(*int32)(unsafe.Add(a, uint32(aj)))
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	if bp != ez {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c-184)))
	if eA != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if eB&64 == 0 {
		goto aF
	}
	F = bp
aG:
	if F == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	bq = eE - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq == 0 {
		goto aH
	}
	eG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if eG&-1008 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4630(m, F)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn708(m, v)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	br = c - 172
	Q = *(*int32)(unsafe.Add(a, uint32(br)))
	if Q == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bs = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs == 0 {
		goto aI
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if eL&-1008 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4630(m, Q)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
A:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bt
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(v))) = cD
	m.StepsLeft = b - 1
	eN = Fn10168(m, bt, e, j, v)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bw&64 != 0 {
		goto B
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = eU - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto B
	}
	if bw&128 != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
B:
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if eW == 12716880 {
		goto aL
	}
aM:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		goto aN
	}
aO:
	al = *(*int32)(unsafe.Add(a, uint32(br)))
	if al == 0 {
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ + 1
h:
	w = c - 168
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if bA == 0 {
		goto i
	}
	am = c - 156
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if bB != e0 {
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c-164)))
	if e1 != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if e2&64 == 0 {
		goto aP
	}
	G = bB
aQ:
	if G == 0 {
		goto C
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(G)))
	bC = e5 - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC == 0 {
		goto aR
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if e7&-1008 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4630(m, G)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
C:
	m.StepsLeft = b - 1
	Fn708(m, w)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bD = c - 152
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	if R == 0 {
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = fa - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE == 0 {
		goto aS
	}
	fc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fc&-1008 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4630(m, R)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
D:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bF
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(w))) = cE
	m.StepsLeft = b - 1
	fe = Fn10168(m, bF, e, k, w)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto aT
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bI&64 != 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(k)))
	bJ = fl - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto E
	}
	if bI&128 != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
E:
	fn = *(*int32)(unsafe.Add(a, uint32(w)))
	if fn == 12716880 {
		goto aV
	}
aW:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto aX
	}
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ao == 0 {
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = fq + 1
i:
	x = c - 148
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if bM == 0 {
		goto j
	}
	ap = c - 136
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if bN != fr {
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c-144)))
	if fs != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ft&64 == 0 {
		goto aZ
	}
	H = bN
a0:
	if H == 0 {
		goto F
	}
	fw = *(*int32)(unsafe.Add(a, uint32(H)))
	bO = fw - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bO
	if bO == 0 {
		goto a1
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fy&-1008 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4630(m, H)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
F:
	m.StepsLeft = b - 1
	Fn708(m, x)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	bP = c - 132
	S = *(*int32)(unsafe.Add(a, uint32(bP)))
	if S == 0 {
		goto G
	}
	fB = *(*int32)(unsafe.Add(a, uint32(S)))
	bQ = fB - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ == 0 {
		goto a2
	}
	fD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if fD&-1008 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4630(m, S)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
G:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bR
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(x))) = cF
	m.StepsLeft = b - 1
	fF = Fn10168(m, bR, e, l, x)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF == 0 {
		goto a3
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bU&64 != 0 {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l)))
	bV = fM - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto H
	}
	if bU&128 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
H:
	fO = *(*int32)(unsafe.Add(a, uint32(x)))
	if fO == 12716880 {
		goto a5
	}
a6:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != 0 {
		goto a7
	}
a8:
	ar = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ar == 0 {
		goto j
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = fR + 1
j:
	y = c - 128
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if bY == 0 {
		goto k
	}
	as = c - 116
	bZ = *(*int32)(unsafe.Add(a, uint32(as)))
	fS = *(*int32)(unsafe.Add(a, uint32(q)))
	if bZ != fS {
		goto k
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c-124)))
	if fT != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if fU&64 == 0 {
		goto a9
	}
	I = bZ
ba:
	if I == 0 {
		goto I
	}
	fX = *(*int32)(unsafe.Add(a, uint32(I)))
	b0 = fX - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = b0
	if b0 == 0 {
		goto bb
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fZ&-1008 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4630(m, I)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
I:
	m.StepsLeft = b - 1
	Fn708(m, y)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	b1 = c - 112
	T = *(*int32)(unsafe.Add(a, uint32(b1)))
	if T == 0 {
		goto J
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(T)))
	b2 = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 == 0 {
		goto bc
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if f4&-1008 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4630(m, T)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
J:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b3
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(y))) = cG
	m.StepsLeft = b - 1
	f6 = Fn10168(m, b3, e, n, y)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		goto bd
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b6&64 != 0 {
		goto K
	}
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	b7 = gd - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto K
	}
	if b6&128 != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
K:
	gf = *(*int32)(unsafe.Add(a, uint32(y)))
	if gf == 12716880 {
		goto bf
	}
bg:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto bh
	}
bi:
	au = *(*int32)(unsafe.Add(a, uint32(b1)))
	if au == 0 {
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = gi + 1
k:
	z = c - 108
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if ca == 0 {
		goto l
	}
	av = c - 96
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	gj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cb != gj {
		goto l
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c-104)))
	if gk != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gl&64 == 0 {
		goto bj
	}
	J = cb
bk:
	if J == 0 {
		goto L
	}
	gp = *(*int32)(unsafe.Add(a, uint32(J)))
	cc = gp - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc == 0 {
		goto bl
	}
	gr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if gr&-1008 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4630(m, J)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
L:
	m.StepsLeft = b - 1
	Fn708(m, z)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	cd = c - 92
	U = *(*int32)(unsafe.Add(a, uint32(cd)))
	if U == 0 {
		goto M
	}
	gu = *(*int32)(unsafe.Add(a, uint32(U)))
	ce = gu - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce == 0 {
		goto bm
	}
	gw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if gw&-1008 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4630(m, U)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
M:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cf
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(z))) = cH
	m.StepsLeft = b - 1
	gy = Fn10168(m, cf, e, o, z)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy == 0 {
		goto bn
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ci&64 != 0 {
		goto N
	}
	gF = *(*int32)(unsafe.Add(a, uint32(o)))
	cj = gF - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto N
	}
	if ci&128 != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
N:
	gH = *(*int32)(unsafe.Add(a, uint32(z)))
	if gH == 12716880 {
		goto bp
	}
bq:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto br
	}
bs:
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ax == 0 {
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = gK + 1
l:
	A = c - 88
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if cm == 0 {
		goto m
	}
	ay = c - 76
	cn = *(*int32)(unsafe.Add(a, uint32(ay)))
	gL = *(*int32)(unsafe.Add(a, uint32(q)))
	if cn != gL {
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c-84)))
	if gM != 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if gN&64 == 0 {
		goto bt
	}
	K = cn
bu:
	if K == 0 {
		goto O
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(K)))
	co = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = co
	if co == 0 {
		goto bv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gS&-1008 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4630(m, K)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
O:
	m.StepsLeft = b - 1
	Fn708(m, A)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cp = c - 72
	V = *(*int32)(unsafe.Add(a, uint32(cp)))
	if V == 0 {
		goto P
	}
	gV = *(*int32)(unsafe.Add(a, uint32(V)))
	cq = gV - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq == 0 {
		goto bw
	}
	gX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if gX&-1008 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4630(m, V)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
P:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cr
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cI
	*(*int64)(unsafe.Add(a, uint32(A))) = cI
	m.StepsLeft = b - 1
	gZ = Fn10168(m, cr, e, p, A)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ == 0 {
		goto bx
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cu&64 != 0 {
		goto Q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	cv = g6 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto Q
	}
	if cu&128 != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
Q:
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if g8 == 12716880 {
		goto bz
	}
bA:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		goto bB
	}
bC:
	aA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if aA == 0 {
		goto m
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = hb + 1
m:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	hc = *(*int32)(unsafe.Add(a, uint32(W)))
	cy = hc - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy == 0 {
		goto bD
	}
	he = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if he&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, W)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	hg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hg + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 192
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
R:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cS + 1
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	B = cT
	goto S
T:
	m.StepsLeft = b - 1
	Fn4369(m, B)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto n
U:
	m.StepsLeft = b - 1
	Fn4369(m, L)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto o
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = c6
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = f
	m.StepsLeft = b - 1
	Fn679(m, 2, 8698815, d+144)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aI&64 != 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto b
	}
	if aI&128 != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
bE:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto p
X:
	m.StepsLeft = b - 1
	aM = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, aM, aN, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	goto Y
Z:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = de + 1
	goto aa
ab:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dj + 1
	dk = *(*int32)(unsafe.Add(a, uint32(aa)))
	C = dk
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4369(m, C)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto q
ae:
	m.StepsLeft = b - 1
	Fn4369(m, N)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto r
af:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = dx
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = g
	m.StepsLeft = b - 1
	Fn679(m, 2, 8698815, d+128)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aU&64 != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = dz - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto b
	}
	if aU&128 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto b
bF:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
ag:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto s
ah:
	m.StepsLeft = b - 1
	aY = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, aY, aZ, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	goto ai
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF + 1
	goto ak
al:
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dK + 1
	dL = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = dL
	goto am
an:
	m.StepsLeft = b - 1
	Fn4369(m, D)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto t
ao:
	m.StepsLeft = b - 1
	Fn4369(m, O)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto u
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dY
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = h
	m.StepsLeft = b - 1
	Fn679(m, 2, 8699829, d+112)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a6&64 != 0 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto b
	}
	if a6&128 != 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto b
bG:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
aq:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto v
ar:
	m.StepsLeft = b - 1
	ba = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, ba, bb, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	goto as
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = d6 + 1
	goto au
av:
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
	ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	E = ec
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4369(m, E)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto w
ay:
	m.StepsLeft = b - 1
	Fn4369(m, P)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto x
az:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ep
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = i
	m.StepsLeft = b - 1
	Fn679(m, 2, 8699051, d+96)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bi&64 != 0 {
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = er - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto b
	}
	if bi&128 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto b
bH:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto b
aA:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto y
aB:
	m.StepsLeft = b - 1
	bm = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, bm, bn, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	goto aC
aD:
	ex = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ex + 1
	goto aE
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eC + 1
	eD = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = eD
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4369(m, F)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto z
aI:
	m.StepsLeft = b - 1
	Fn4369(m, Q)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto A
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eQ
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = j
	m.StepsLeft = b - 1
	Fn679(m, 2, 8698933, d+80)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bu&64 != 0 {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = eS - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto b
	}
	if bu&128 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto b
bI:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto b
aK:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto B
aL:
	m.StepsLeft = b - 1
	by = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, by, bz, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	goto aM
aN:
	eY = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = eY + 1
	goto aO
aP:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e3 + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(am)))
	G = e4
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4369(m, G)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto C
aS:
	m.StepsLeft = b - 1
	Fn4369(m, R)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto D
aT:
	fg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = fh
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k
	m.StepsLeft = b - 1
	Fn679(m, 2, 8699184, d - -64)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bG&64 != 0 {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = fj - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto b
	}
	if bG&128 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto b
bJ:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
aU:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto E
aV:
	m.StepsLeft = b - 1
	bK = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	base.MemoryCopy(m, bK, bL, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	goto aW
aX:
	fp = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = fp + 1
	goto aY
aZ:
	fu = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = fu + 1
	fv = *(*int32)(unsafe.Add(a, uint32(ap)))
	H = fv
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4369(m, H)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto F
a2:
	m.StepsLeft = b - 1
	Fn4369(m, S)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto G
a3:
	fH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fI
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l
	m.StepsLeft = b - 1
	Fn679(m, 2, 8699315, d+48)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bS&64 != 0 {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = fK - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto b
	}
	if bS&128 != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto b
bK:
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
	goto b
a4:
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
	goto H
a5:
	m.StepsLeft = b - 1
	bW = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryCopy(m, bW, bX, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = bW
	goto a6
a7:
	fQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fQ + 1
	goto a8
a9:
	fV = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = fV + 1
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	I = fW
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4369(m, I)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto I
bc:
	m.StepsLeft = b - 1
	Fn4369(m, T)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto J
bd:
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f9
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	m.StepsLeft = b - 1
	Fn679(m, 2, 8699699, d+32)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b4&64 != 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(n)))
	b5 = gb - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto b
	}
	if b4&128 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto b
bL:
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
be:
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
	goto K
bf:
	m.StepsLeft = b - 1
	b8 = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, b8, b9, int32(156))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	goto bg
bh:
	gh = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = gh + 1
	goto bi
bj:
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = gm + 1
	gn = *(*int32)(unsafe.Add(a, uint32(av)))
	J = gn
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4369(m, J)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto L
bm:
	m.StepsLeft = b - 1
	Fn4369(m, U)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto M
bn:
	gA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gB
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	m.StepsLeft = b - 1
	Fn679(m, 2, 8699439, d+16)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cg&64 != 0 {
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = gD - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto b
	}
	if cg&128 != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto b
bM:
	m.StepsLeft = b - 1
	Fn10608(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
bo:
	m.StepsLeft = b - 1
	Fn10608(m, o)
	a = m.M
	b = m.StepsLeft
	goto N
bp:
	m.StepsLeft = b - 1
	ck = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, ck, cl, int32(156))
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	goto bq
br:
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = gJ + 1
	goto bs
bt:
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = gO + 1
	gP = *(*int32)(unsafe.Add(a, uint32(ay)))
	K = gP
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4369(m, K)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto O
bw:
	m.StepsLeft = b - 1
	Fn4369(m, V)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto P
bx:
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = g2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	m.StepsLeft = b - 1
	Fn679(m, 2, 8699570, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cs&64 != 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(p)))
	ct = g4 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ct
	if ct != 0 {
		goto b
	}
	if cs&128 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn4930(m, p)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b
bN:
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
by:
	m.StepsLeft = b - 1
	Fn10608(m, p)
	a = m.M
	b = m.StepsLeft
	goto Q
bz:
	m.StepsLeft = b - 1
	cw = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryCopy(m, cw, cx, int32(156))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	goto bA
bB:
	ha = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ha + 1
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4369(m, W)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bY, c, bZ, t, b0, b1, b2, aK, b3, aL, b4, b5, aM, j, b6 int32
	var b7, b8, ab, aN, b9, ac, ca, aO, aP, aQ, cb, ad, ae, aR, cc, af int32
	var cd, aS, aT, aU, ce, ag, O, cf, C, ah, aV, cg, aW, ch, aX, aY int32
	var ai, aZ, ci, a0, aj, k, l, u, cj, ck, d, P, a1, cl, Q, cm int32
	var cn, co, cp, a2, cq, ak, al, cr, e, n, cs, ct, cu, D, cv, cw int32
	var v, cx, a3, a4, a5, a6, cy, cz, cA, R, cB, cC, E, am, cD, cE int32
	var cF, a7, cG, a8, cH, a9, ba, S, cI, cJ, T, bb, cK, o, cL, F int32
	var an, bc, cM, bd, ao, be, U, V, cN, bf, cO, cP, bg, ap, bh, aq int32
	var ar, cQ, as, at, cR, f, p, cS, cT, cU, G, cV, cW, w, cX, bi int32
	var bj, bk, bl, cY, cZ, c0, x, au, c1, q, g, c2, bm, H, c3, bn int32
	var c4, bo, c5, c6, bp, h, bq, c7, c8, y, z, A, r, c9, da, br int32
	var db, dc, dd, I, bs, de, bt, bu, df, bv, av, bw, W, dg, dh, di int32
	var dj, dk, dl, dm, bx, aw, by, bz, dn, ax, do, J, dp, dq, dr, s int32
	var K, bA, ds, ay, dt, bB, bC, az, X, aA, aB, bD, bE, aC, bF, bG int32
	var bH, bI, bJ, bK, du, L, dv, bL, dw, bM, dx, aD, aE, dy, dz, Y int32
	var Z, aF, dA, dB, dC, dD, bN, dE, aG, bO, bP, bQ, dF, dG, dH, dI int32
	var dJ, dK, aH, aI, dL, dM, dN, dO, i, bR, dP, dQ, dR, bS, dS, bT int32
	var dT, dU, B, N, bU, dV, dW, dX, dY, dZ, d0, bV, aJ, d1, d2, d3 int32
	var d4, d5, d6, bW, d7, bX, d8 int32
	_ = dB
	aa = 0
	bY = m.G0
	c = bY - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8762000
	bZ = *(*int32)(unsafe.Add(a, _consts[67]))
	if bZ != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	t = Fn4446(m, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if b1 == 1 {
		goto I
	}
	j = t
J:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if b6 == 0 {
		goto K
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if b7 != 0 {
		goto L
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if b8 != 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, _consts[57]))
	if ab == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if aN == 0 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if b9 == 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto d
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if ca != 73 {
		goto d
	}
	aO = 8483349
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if base.I32_popcnt(aP) != 1 {
		h = aO
		goto b
	}
	aQ = base.I32_ctz(aP)
	if 5 <= uint32(aQ) {
		h = aO
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[130])))
	k = cb
	l = 8762000
N:
	u = 1
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if cj == u {
		goto O
	}
	g = aa
P:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = k
	if g != 0 {
		goto Q
	}
	bm = 8762000
R:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bm
	m.StepsLeft = b - 1
	H = Fn4445(m, c+148, 0, 8689479, c+128)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if g == 0 {
		y = k
		z = H
		A = l
		r = u
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bn&64 != 0 {
		y = k
		z = H
		A = l
		r = u
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		y = k
		z = H
		A = l
		r = u
		goto e
	}
	if bn&128 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	y = k
	z = H
	A = l
	r = u
e:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if c9 == 1 {
		goto T
	}
	I = 0
U:
	bs = 8762000
	if l0 != 0 {
		goto V
	}
	av = bs
W:
	if r == 0 {
		goto X
	}
	bw = y - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = bw + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dg == 95 {
		bw = W
		goto Y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+152))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if di == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = A
	m.StepsLeft = b - 1
	dl = Fn4445(m, c+156, 0, 8454958, c+112)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bx = dl
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+156))
	by = 95
	m.StepsLeft = b - 1
	bz = Fn10588(m, aw, by)
	a = m.M
	b = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dn == by {
		goto aa
	}
	ax = 0
ab:
	if ax != 0 {
		goto ac
	}
	J = aw
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) < uint32(aw+bx) {
		goto ae
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+156))
	s = dr
	K = av
q:
	bA = 0
	if base.B2i32(r == bA)|base.B2i32(s == bA) != 0 {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if ds&1 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[132]))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dt == 0 {
		goto i
	}
	bB = 8682348
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bC == 0 {
		goto af
	}
	az = s + 1
	X = bB
	aA = 6
	aB = bC
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 0
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(aA == bD)|(base.B2i32(aB != bE)|base.B2i32(bE == bD)) != 0 {
		bH = X
		bI = aB
		goto ah
	}
	aC = 1
	bF = X + aC
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bG != 0 {
		az = az + aC
		X = bF
		aA = aA - aC
		aB = bG
		goto ag
	}
	bH = bF
	bI = 0
ah:
	bJ = bH
	bK = bI
ai:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK-du == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	L = Fn4987(m, s)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bL != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = L
	bM = 0
	m.StepsLeft = b - 1
	dx = Fn10596(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn10584(m, L, 35, dx+1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		Y = bM
		Z = K
		goto r
	}
	m.StepsLeft = b - 1
	aE = Fn4987(m, aD)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if aE == 0 {
		Y = bM
		Z = K
		goto r
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dz)
	Y = aE
	Z = aE
r:
	aF = *(*int32)(unsafe.Add(a, _consts[133]))
	if aF == 0 {
		goto s
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dA == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = L
	m.StepsLeft = b - 1
	dB = Fn4445(m, c+156, 0, 8454672, c+80)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+156))
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if dE != 1 {
		goto am
	}
	aG = bN
	bO = Y
	bP = Z
	bQ = ay
an:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+36))) = j
	dF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bP
	m.StepsLeft = b - 1
	dG = Fn4447(m, 0, 8627830, c+16)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aH = bO
	aI = dG
ao:
	if aH == 0 {
		i = aI
		goto t
	}
	m.StepsLeft = b - 1
	Fn4930(m, aH)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	i = aI
t:
	if I != 0 {
		goto ap
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4930(m, dQ)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
j:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bS != 0 {
		goto aq
	}
ar:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bT&64 != 0 {
		goto u
	}
	if bT&128 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
u:
	dU = m.G0
	B = dU - 16
	m.G0 = B
	N = B + 12
	if base.I32_popcnt(l1) != 1 {
		goto k
	}
	bU = base.I32_ctz(l1)
	if base.B2i32(14 < uint32(bU))|base.B2i32(int32(1)<<(uint(bU)%32)&30671 == 0) != 0 {
		goto k
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if dV != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	dY = Fn3190(m)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dZ = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ
	m.StepsLeft = b - 1
	d0 = Fn3198(m)
	a = m.M
	b = m.StepsLeft
	aJ = d0
v:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = aJ
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if d1 == 0 {
		goto au
	}
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	Fn4459(m, l1, d4, d5, i)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.G0 = B + 16
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bW&64 != 0 {
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bX = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto g
	}
	if bW&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
g:
	m.G0 = c + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	aK = Fn10344(m, t+16, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL&64 != 0 {
		goto w
	}
	if aL&128 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
w:
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	if aK != 0 {
		goto ay
	}
	aM = b5
az:
	j = aM
	goto J
ax:
	m.StepsLeft = b - 1
	Fn10608(m, t)
	a = m.M
	b = m.StepsLeft
	goto w
ay:
	aM = aK
	goto az
b:
	m.StepsLeft = b - 1
	bq = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c7 = Fn4988(m, h, bq)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c7
	y = h
	z = bq
	A = 8762000
	r = aa
	goto e
K:
	h = 8478144
	goto b
L:
	h = 8483562
	goto b
M:
	h = 8478124
	goto b
x:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if c6&1 != 0 {
		goto aA
	}
	bp = 8483349
aB:
	h = bp
	goto b
d:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[57]))
	if ae == ad {
		ag = ad
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cc == 1 {
		aU = aR
		goto z
	}
	m.StepsLeft = b - 1
	af = Fn3189(m, ae)
	a = m.M
	b = m.StepsLeft
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	switch cd - 1 {
	case 0:
		aU = af
		goto z
	case 1:
		goto aC
	default:
		ag = ad
	}
y:
	O = ag
aD:
	if O == 0 {
		goto x
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cf == 0 {
		goto x
	}
	C = c + 152
	ah = *(*int32)(unsafe.Add(a, _consts[57]))
	if ah == 0 {
		goto aE
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cg != 1 {
		goto aF
	}
	aY = aV
aG:
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if C != 0 {
		goto aH
	}
aI:
	if ai == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = ci + 16
A:
	k = O
	l = aj
	goto N
z:
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ag = ce + 16
	goto y
aC:
	aS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if aS != 0 {
		goto aJ
	}
	aT = 8496529
aK:
	O = aT
	goto aD
aJ:
	aT = aS + 16
	goto aK
l:
	aj = 8762000
	goto A
B:
	a0 = 8762000
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	aj = a0
	goto A
aE:
	if C != 0 {
		goto B
	}
	goto l
aL:
	if C == 0 {
		goto l
	}
	goto B
aF:
	m.StepsLeft = b - 1
	aW = Fn3189(m, ah)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = 1
	if uint32(aX) < uint32((ch-aX)&255) {
		goto aL
	}
	aY = aW
	goto aG
aH:
	if ai != 0 {
		goto aM
	}
	aZ = 8762000
aN:
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	goto aI
aM:
	aZ = 8665129
	goto aN
O:
	ck = m.G0
	d = ck - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	if P == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if a1 == 0 {
		goto h
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cl == 1 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if cm != 73 {
		goto h
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+25)))
	if cn == 1 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = P + cp
aP:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn520(m, a2, d)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak != 0 {
		goto aQ
	}
	cA = *(*int32)(unsafe.Add(a, _consts[19]))
	q = cA
c:
	m.G0 = d + 16
	g = q
	goto P
h:
	R = 0
	m.StepsLeft = b - 1
	Fn491(m, d, R, R, 1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cC != 7 {
		au = R
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	am = 0
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cD&4 != 0 {
		goto aR
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a9 = a8 + (cH|am)<<2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == -1 {
		goto n
	}
	S = ba + a8
	cI = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if am == cI {
		goto aT
	}
aU:
	a9 = S + 12
	goto aS
aO:
	co = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = co
	goto aP
aQ:
	al = 0
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+cr)+16)) = uint8(al)
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == al {
		q = al
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(cs) <= uint32(n) {
		goto aV
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ct&64 != 0 {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if cu != 1 {
		goto C
	}
	m.StepsLeft = b - 1
	D = Fn4983(m, e, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cw & -513
	q = D
	goto c
aV:
	q = e
	goto c
C:
	m.StepsLeft = b - 1
	v = Fn4978(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(n) < uint32(a3) {
		goto aW
	}
	a4 = a3
aX:
	a5 = a4 + 1
	if a5 != 0 {
		goto aY
	}
aZ:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cy&64 != 0 {
		q = v
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cz - 1
	q = v
	goto c
aW:
	a4 = n
	goto aX
aY:
	a6 = 16
	base.MemoryCopy(m, v+a6, e+a6, a5)
	goto aZ
m:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	q = au
	goto c
a0:
	if T == 0 {
		au = R
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	cK = m.G0
	o = cK - 16
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	cL = *(*int32)(unsafe.Add(a, _consts[135]))
	F = *(*int32)(unsafe.Add(a, uint32(cL)+32))
	an = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(an+(bc|cM)<<2)))
	if bd == -1 {
		goto D
	}
	ao = bd + an
	be = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if be == F {
		aq = ao
		goto E
	}
	U = ao
	V = be
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(V == 0)|base.B2i32(cN != bc) != 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bf != cO {
		goto F
	}
	m.StepsLeft = b - 1
	cP = Fn10583(m, V+16, F+16, bf)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		aq = U
		goto E
	}
F:
	bg = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bg == -1 {
		goto D
	}
	ap = bg + an
	bh = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bh != F {
		U = ap
		V = bh
		goto a1
	}
	aq = ap
E:
	ar = aq
a2:
	if ar == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn519(m, ar, o+8)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if as == 0 {
		goto G
	}
	at = 0
	cR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*uint8)(unsafe.Add(a, uint32(as+cR)+16)) = uint8(at)
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f == at {
		x = at
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(cS) <= uint32(p) {
		goto a3
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cT&64 != 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU != 1 {
		goto H
	}
	m.StepsLeft = b - 1
	G = Fn4983(m, f, 1, p, 24)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = p
	cW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cW & -513
	x = G
f:
	m.G0 = o + 16
	au = x
	goto m
o:
	goto a0
n:
	T = 0
	goto o
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if uint32(cE) <= uint32(am) {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a7 = cF + 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if cG != 0 {
		T = a7
		goto o
	}
	goto n
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if cJ == 0 {
		T = S
		goto o
	}
	goto aU
G:
	c0 = *(*int32)(unsafe.Add(a, _consts[19]))
	x = c0
	goto f
D:
	ar = 0
	goto a2
a3:
	x = f
	goto f
H:
	m.StepsLeft = b - 1
	w = Fn4978(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(p) < uint32(bi) {
		goto a4
	}
	bj = bi
a5:
	bk = bj + 1
	if bk != 0 {
		goto a6
	}
a7:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cY&64 != 0 {
		x = w
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ - 1
	x = w
	goto f
a4:
	bj = p
	goto a5
a6:
	bl = 16
	base.MemoryCopy(m, w+bl, f+bl, bk)
	goto a7
Q:
	bm = g + 16
	goto R
S:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	y = k
	z = H
	A = l
	r = u
	goto e
aA:
	bp = 8483541
	goto aB
T:
	da = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	br = Fn10344(m, da, z)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4930(m, dc)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = br + 16
	I = br
	goto U
V:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if de != 35 {
		s = l0
		K = bs
		goto q
	}
	bt = 35
	m.StepsLeft = b - 1
	bu = Fn10588(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if df == bt {
		goto a8
	}
	bv = 0
a9:
	av = bv
	goto W
a8:
	bv = bu
	goto a9
X:
	s = 0
	K = av
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = W
	m.StepsLeft = b - 1
	dj = Fn4445(m, c+156, 0, 8454964, c+96)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bx = dj
	goto p
aa:
	ax = bz
	goto ab
ac:
	do = 45
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(do)
	goto p
ae:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(dq)
	J = J + 1
	goto ad
i:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	dN = Fn4447(m, 0, 8627807, c)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	i = dN
	goto t
am:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = j
	dI = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	m.StepsLeft = b - 1
	dJ = Fn4447(m, 0, 8627814, c+48)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aH = Y
	aI = dJ
	goto ao
af:
	bJ = bB
	bK = 0
	goto ai
aj:
	aG = s
	bO = 0
	bP = K
	bQ = 8762000
	goto an
ak:
	m.StepsLeft = b - 1
	Fn4930(m, bL)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto al
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bR&64 != 0 {
		goto j
	}
	if bR&128 != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn4930(m, I)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto j
ba:
	m.StepsLeft = b - 1
	Fn10608(m, I)
	a = m.M
	b = m.StepsLeft
	goto j
aq:
	m.StepsLeft = b - 1
	Fn4930(m, bS)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto u
k:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	aJ = bV
	goto v
at:
	dW = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(N))) = dW
	dX = *(*int32)(unsafe.Add(a, _consts[137]))
	aJ = dX
	goto v
au:
	d2 = *(*int32)(unsafe.Add(a, _consts[135]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+44))
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	goto av
aw:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn10344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, i, j, f, g, k, l, h int32
	d = 0
	e = 1
	m.StepsLeft = a - 1
	b = Fn1275(m, l0, l1, d, 2, d, e, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	f = 0
	g = 1
	m.StepsLeft = a - 1
	k = Fn1275(m, l0, l1, f, 10, f, g, g)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = k
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if j != 0 {
		h = b
		goto d
	}
	goto b
	goto b
}
func Fn10345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn10343(m, l0, l1, l2, l3)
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
